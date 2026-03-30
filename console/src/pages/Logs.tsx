import { useEffect, useState, useRef, useCallback } from 'react'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Button } from '@/components/ui/button'
import { Badge } from '@/components/ui/badge'
import { Trash2, ArrowDown, Wifi, WifiOff } from 'lucide-react'
import { Skeleton } from '@/components/ui/skeleton'
import { api } from '../api'
import type { LogEntry } from '../api'
import { useI18n } from '@/lib/i18n'

type LogLevel = '' | 'info' | 'warn' | 'error' | 'debug'

export function Logs() {
  const { t } = useI18n()
  const [logs, setLogs] = useState<LogEntry[]>([])
  const [loading, setLoading] = useState(true)
  const [filter, setFilter] = useState<LogLevel>('')
  const [connected, setConnected] = useState(false)
  const [autoScroll, setAutoScroll] = useState(true)
  const scrollRef = useRef<HTMLDivElement>(null)
  const eventSourceRef = useRef<EventSource | null>(null)

  // Initial fetch
  useEffect(() => {
    api
      .logs(200)
      .then((data) => {
        setLogs(data || [])
        setLoading(false)
      })
      .catch(() => {
        setLoading(false)
      })
  }, [])

  // SSE connection
  useEffect(() => {
    const es = new EventSource('/api/observer/logs/stream')
    eventSourceRef.current = es

    es.onopen = () => setConnected(true)

    es.onmessage = (event) => {
      try {
        const entry: LogEntry = JSON.parse(event.data)
        setLogs((prev) => [...prev, entry])
      } catch {
        // ignore parse errors
      }
    }

    es.onerror = () => {
      setConnected(false)
    }

    return () => {
      es.close()
      eventSourceRef.current = null
    }
  }, [])

  // Auto-scroll
  useEffect(() => {
    if (autoScroll && scrollRef.current) {
      scrollRef.current.scrollTop = scrollRef.current.scrollHeight
    }
  }, [logs, autoScroll])

  const clearLogs = useCallback(() => {
    setLogs([])
  }, [])

  const filtered = filter
    ? logs.filter((l) => l.level?.toLowerCase() === filter)
    : logs

  if (loading) {
    return (
      <div className="space-y-6">
        <div className="flex items-center justify-between">
          <Skeleton className="h-8 w-24" />
          <Skeleton className="h-5 w-28 rounded-full" />
        </div>
        <div className="flex items-center gap-2">
          {[...Array(5)].map((_, i) => (
            <Skeleton key={i} className="h-8 w-16 rounded-md" />
          ))}
        </div>
        <div className="rounded-lg border p-4 space-y-2">
          {[...Array(12)].map((_, i) => (
            <div key={i} className="flex gap-2">
              <Skeleton className="h-4 w-36" />
              <Skeleton className="h-4 w-14" />
              <Skeleton className="h-4 flex-1" />
            </div>
          ))}
        </div>
      </div>
    )
  }

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <h2 className="text-2xl font-bold">{t('logs.title')}</h2>
        <div className="flex items-center gap-2">
          {connected ? (
            <Badge variant="default" className="text-xs gap-1">
              <Wifi className="size-3" /> {t('logs.connected')}
            </Badge>
          ) : (
            <Badge variant="secondary" className="text-xs gap-1">
              <WifiOff className="size-3" /> {t('logs.disconnected')}
            </Badge>
          )}
        </div>
      </div>

      {/* Filters */}
      <div className="flex items-center gap-2 flex-wrap">
        {([
          { label: t('logs.all'), value: '' as LogLevel },
          { label: 'Info', value: 'info' as LogLevel },
          { label: 'Warn', value: 'warn' as LogLevel },
          { label: 'Error', value: 'error' as LogLevel },
          { label: 'Debug', value: 'debug' as LogLevel },
        ]).map((tab) => (
          <Button
            key={tab.value}
            variant={filter === tab.value ? 'default' : 'outline'}
            size="sm"
            onClick={() => setFilter(tab.value)}
          >
            {tab.label}
          </Button>
        ))}

        <div className="ml-auto flex gap-2">
          <Button
            variant="outline"
            size="sm"
            onClick={() => setAutoScroll(!autoScroll)}
          >
            <ArrowDown className={`size-4 ${autoScroll ? 'text-foreground' : 'text-muted-foreground'}`} />
            {t('logs.autoScroll')}
          </Button>
          <Button variant="outline" size="sm" onClick={clearLogs}>
            <Trash2 className="size-4" />
            {t('logs.clear')}
          </Button>
        </div>
      </div>

      <Card>
        <CardHeader>
          <CardTitle className="text-sm">
            {t('logs.entries').replace('{n}', String(filtered.length))}
          </CardTitle>
        </CardHeader>
        <CardContent>
          <div
            ref={scrollRef}
            className="h-[600px] overflow-y-auto rounded bg-muted/30 p-3 font-mono text-xs"
          >
            {filtered.length === 0 ? (
              <p className="text-center text-muted-foreground py-8">{t('logs.noLogs')}</p>
            ) : (
              filtered.map((log, i) => (
                <div key={i} className="flex gap-2 py-0.5 leading-5">
                  <span className="shrink-0 text-muted-foreground">{log.timestamp}</span>
                  <LogLevelLabel level={log.level} />
                  <span className="break-all">{log.content}</span>
                </div>
              ))
            )}
          </div>
        </CardContent>
      </Card>
    </div>
  )
}

function LogLevelLabel({ level }: { level: string }) {
  const l = level?.toLowerCase()
  let cls = 'text-muted-foreground'
  if (l === 'error') cls = 'text-red-600 font-semibold'
  else if (l === 'warn' || l === 'warning') cls = 'text-yellow-600 font-semibold'
  else if (l === 'info') cls = 'text-green-600'
  else if (l === 'debug') cls = 'text-gray-400'

  return (
    <span className={`shrink-0 w-14 uppercase ${cls}`}>
      [{level}]
    </span>
  )
}
