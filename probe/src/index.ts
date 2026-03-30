import { definePluginEntry } from "openclaw/plugin-sdk/plugin-entry";
import { onDiagnosticEvent } from "openclaw/plugin-sdk/diagnostics-otel";
import { createProbeService } from "./service.js";

export default definePluginEntry({
  id: "reef-probe",
  name: "Reef Probe",
  description: "Captures OpenClaw runtime diagnostic events and forwards them to the local Reef service",
  register(api) {
    api.registerService(createProbeService());
  },
});
