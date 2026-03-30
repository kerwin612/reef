// Type declarations for OpenClaw plugin SDK.
// These are stubs for standalone compilation. At runtime, OC provides the real modules.

declare module "openclaw/plugin-sdk/plugin-entry" {
  export interface PluginEntryOptions {
    id: string;
    name: string;
    description: string;
    register: (api: any) => void;
  }
  export function definePluginEntry(options: PluginEntryOptions): any;
}

declare module "openclaw/plugin-sdk/diagnostics-otel" {
  export function onDiagnosticEvent(
    listener: (event: { type: string; sessionKey?: string; payload?: Record<string, unknown> }) => void,
  ): () => void;
}
