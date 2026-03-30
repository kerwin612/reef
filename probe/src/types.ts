export interface ProbeEvent {
  category: 'diagnostic' | 'message'
  type: string
  ts: number
  seq?: number
  sessionKey: string
  payload?: Record<string, unknown>
}
