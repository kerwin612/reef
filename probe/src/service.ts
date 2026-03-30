import { onDiagnosticEvent } from "openclaw/plugin-sdk/diagnostics-otel";
import type { ProbeEvent } from "./types.js";

const DEFAULT_REEF_URL = "http://127.0.0.1:9521/enhancement/events";
const BATCH_SIZE = 20;
const FLUSH_INTERVAL_MS = 3000;

/**
 * Creates an OpenClawPluginService that captures diagnostic events
 * and forwards them to the local Reef service via HTTP POST.
 */
export function createProbeService() {
  let buffer: ProbeEvent[] = [];
  let seq = 0;
  let timer: ReturnType<typeof setInterval> | null = null;
  let unsubDiagnostics: (() => void) | null = null;
  let reefUrl = DEFAULT_REEF_URL;

  function pushEvent(
    category: ProbeEvent["category"],
    type: string,
    sessionKey: string,
    payload?: Record<string, unknown>,
  ) {
    buffer.push({ category, type, ts: Date.now(), seq: ++seq, sessionKey, payload });
    if (buffer.length >= BATCH_SIZE) flush();
  }

  function flush() {
    if (buffer.length === 0) return;
    const batch = buffer.splice(0);
    fetch(reefUrl, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ events: batch }),
    }).catch(() => {
      // Fire-and-forget: silently discard on failure (localhost, expected reliable)
    });
  }

  return {
    id: "reef-probe-service",

    start(ctx: { config: Record<string, unknown>; stateDir: string; logger: { info: (msg: string) => void } }) {
      // Read reef URL from plugin config if provided.
      const configUrl = (ctx.config as Record<string, unknown>)?.reefUrl;
      if (typeof configUrl === "string" && configUrl) {
        reefUrl = configUrl.replace(/\/$/, "") + "/enhancement/events";
      }

      ctx.logger.info(`Reef Probe starting, forwarding events to ${reefUrl}`);

      // Subscribe to diagnostic events via OC plugin SDK.
      unsubDiagnostics = onDiagnosticEvent((event: { type: string; sessionKey?: string; payload?: Record<string, unknown> }) => {
        pushEvent("diagnostic", event.type || "unknown", event.sessionKey || "", event.payload);
      });

      // Start periodic flush.
      timer = setInterval(() => flush(), FLUSH_INTERVAL_MS);
    },

    stop() {
      if (timer) {
        clearInterval(timer);
        timer = null;
      }
      if (unsubDiagnostics) {
        unsubDiagnostics();
        unsubDiagnostics = null;
      }
      flush(); // Final flush
    },
  };
}
