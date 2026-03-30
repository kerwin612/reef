const BASE = '/api/observer'

async function fetchJSON<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`${BASE}${path}`, init)
  if (!res.ok) {
    let msg = `API error: ${res.status} ${res.statusText}`
    try {
      const body = await res.json()
      if (body.error) msg = body.error
    } catch {
      // ignore
    }
    throw new Error(msg)
  }
  return res.json()
}

export interface Session {
  sessionKey: string
  sessionId: string
  status: string
  model: string
  typeLabel: string
  chatKind: string
  participants: { id: string; name: string; source: string }[]
  participantSummary: string
  messageCount: number
  tokenUsage: { input: number; output: number; total: number; source: string }
  cost: { input: number; output: number; cacheRead: number; cacheWrite: number; total: number }
  startedAt: number
  lastActiveAt: number
  duration: number
  fileSize: number
  estimatedTokens: number
  contextTokens: number
  contextUtilization: number
  invokedSkills: { name: string; readCount: number }[]
  channelId: string
  isGroup: boolean | null
  enhancementData: { available: boolean; anomalyCount: number } | null
}

export interface SessionsResponse {
  sessions: Session[]
  total: number
  page: number
  pageSize: number
  enhancementInstalled?: boolean
}

export interface ToolCall {
  id: string
  name: string
  input: Record<string, unknown>
  result: string
  isError: boolean
  durationMs: number
}

export interface MessageUsage {
  input: number
  output: number
  totalTokens: number
  cost: { input?: number; output?: number; cacheRead?: number; cacheWrite?: number; total: number }
}

export interface Message {
  role: string
  content: string
  sender: string
  senderLabel: string
  timestamp: number
  messageKind: string
  usage: MessageUsage | null
  toolCalls: ToolCall[] | null
}

export interface Archive {
  ResetTimestamp: string
  TotalTokens: number
  InputTokens: number
  OutputTokens: number
}

export interface SessionDetail extends Session {
  messages: Message[]
  toolCalls: ToolCall[]
  archives: Archive[]
  enhancementEvents: EnhancementEvent[]
  transcriptParseMode: string
}

export interface LogEntry {
  timestamp: string
  level: string
  content: string
}

export interface DashboardOverview {
  health: {
    reef: { memoryMb: number; uptimeSec: number }
    gateway: { running: boolean; error?: string } | null
  }
  sessions: Session[]
  recentLogs: LogEntry[]
  metrics: {
    totalSessions: number
    totalMessages: number
    totalTokens: { input: number; output: number; total: number }
    totalCost: { total: number }
    models: { model: string; sessions: number; tokens: number; cost: number }[]
  }
  toolStats: {
    tools: { name: string; calls: number; errors: number; successRate: number }[]
    totalCalls: number
    totalErrors: number
  } | null
}

export interface ToolMetrics {
  tools: { name: string; calls: number; errors: number; successRate: number }[]
  totalCalls: number
  totalErrors: number
}

export interface PricingModel {
  input: number
  output: number
  cacheRead?: number
  cacheWrite?: number
}

export interface PricingResponse {
  models: Record<string, PricingModel>
}

export interface SetupStatus {
  isSetup: boolean
  config: {
    openclaw: {
      stateDir: string
      gateway: { url: string }
    }
    accessMode: string
    scan: { intervalSeconds: number }
  }
  gatewayConnected: boolean
  gatewayError?: string
}

export interface HealthResponse {
  status: string
  module: string
}

export interface EnhancementEvent {
  category: string
  type: string
  ts: number
  seq: number
  sessionKey: string
  payload: Record<string, unknown>
}

export interface EnhancementStatusResponse {
  installed: boolean
  active: boolean
  eventCount: number
  lastReceived: string
  ocStatus?: string   // "loaded", "disabled", "error", "not_recognized", "oc_not_found", etc.
  ocError?: string    // OC CLI error message
  isLoaded?: boolean  // true if OC confirms plugin is loaded
  ocWarning?: string  // warning when OC state dir is invalid
}

export interface SessionsParams {
  page?: number
  pageSize?: number
  filter?: string
  sort?: string
  order?: string
}

export const api = {
  sessions: (params?: SessionsParams) => {
    const q = new URLSearchParams()
    if (params?.page) q.set('page', String(params.page))
    if (params?.pageSize) q.set('pageSize', String(params.pageSize))
    if (params?.filter) q.set('filter', params.filter)
    if (params?.sort) q.set('sort', params.sort)
    if (params?.order) q.set('order', params.order)
    const qs = q.toString()
    return fetchJSON<SessionsResponse>(`/sessions${qs ? `?${qs}` : ''}`)
  },
  session: (key: string, resetTimestamp?: string) =>
    fetchJSON<SessionDetail>(`/sessions/${encodeURIComponent(key)}${resetTimestamp ? `?resetTimestamp=${encodeURIComponent(resetTimestamp)}` : ''}`),
  archives: (key: string) =>
    fetchJSON<Archive[]>(`/sessions/${encodeURIComponent(key)}/archives`),
  systemPrompt: (key: string) =>
    fetchJSON<{ sessionKey: string; content: string; totalChars: number; sections: { title: string; chars: number; level: number }[] }>(
      `/sessions/${encodeURIComponent(key)}/system-prompt`
    ),
  killSession: (key: string) =>
    fetchJSON<{ status: string }>(`/sessions/${encodeURIComponent(key)}/kill`, { method: 'POST' }),
  overview: () => fetchJSON<DashboardOverview>('/dashboard/overview'),
  usageMetrics: () => fetchJSON<unknown>('/metrics/usage'),
  toolMetrics: () => fetchJSON<ToolMetrics>('/metrics/tools'),
  logs: (limit?: number) =>
    fetchJSON<LogEntry[]>(`/logs${limit ? `?limit=${limit}` : ''}`),
  health: () => fetchJSON<HealthResponse>('/health'),
  pricing: () => fetchJSON<PricingResponse>('/pricing'),
  setModelPrice: (name: string, pricing: PricingModel) =>
    fetchJSON<unknown>(`/pricing/model/${encodeURIComponent(name)}`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(pricing),
    }),
  deleteModelPrice: (name: string) =>
    fetchJSON<unknown>(`/pricing/model/${encodeURIComponent(name)}`, {
      method: 'DELETE',
    }),
  resetPricing: () =>
    fetchJSON<unknown>('/pricing/reset', { method: 'POST' }),
  setupStatus: () => fetchJSON<SetupStatus>('/setup/status'),
  configure: (config: { gatewayUrl: string; gatewayToken?: string; gatewayPassword?: string; stateDir?: string; accessMode?: string; accessToken?: string }) =>
    fetchJSON<unknown>('/setup/configure', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(config),
    }),
  testConnection: () =>
    fetchJSON<{ connected: boolean; error?: string }>('/setup/test-connection', {
      method: 'POST',
    }),
  configuredModels: () => fetchJSON<{ models: string[]; source: string }>('/sessions/config/models'),
  pricingConfig: () => fetchJSON<{ builtin: Record<string, PricingModel>; custom: Record<string, PricingModel>; merged: Record<string, PricingModel> }>('/pricing/config'),
  restartGateway: () => fetchJSON<{ status: string; message: string }>('/actions/restart', { method: 'POST' }),
  generateToken: () => fetchJSON<{ token: string }>('/setup/generate-token'),
  events: (params?: { type?: string; limit?: number }) => {
    const q = new URLSearchParams()
    if (params?.type) q.set('type', params.type)
    if (params?.limit) q.set('limit', String(params.limit))
    const qs = q.toString()
    return fetchJSON<{ events: EnhancementEvent[]; total: number }>(`/events${qs ? '?' + qs : ''}`)
  },
  enhancementStatus: () => fetchJSON<EnhancementStatusResponse>('/enhancement/status'),
  enhancementInstall: () => fetchJSON<{ status: string }>('/enhancement/install', { method: 'POST' }),
  enhancementUninstall: () => fetchJSON<{ status: string }>('/enhancement/uninstall', { method: 'POST' }),
}
