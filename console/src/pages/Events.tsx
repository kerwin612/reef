import { useEffect, useState, useCallback } from 'react'
import { Link } from 'react-router-dom'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Button } from '@/components/ui/button'
import { Badge } from '@/components/ui/badge'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { Download, Trash2, ChevronDown, ChevronRight, Activity, AlertTriangle } from 'lucide-react'
import { Skeleton } from '@/components/ui/skeleton'
import { api } from '../api'
import type { EnhancementEvent, EnhancementStatusResponse } from '../api'
import { useI18n } from '@/lib/i18n'

type EventFilter = '' | 'diagnostic' | 'message'

export function Events() {
  const { t } = useI18n()
  const [status, setStatus] = useState<EnhancementStatusResponse | null>(null)
  const [events, setEvents] = useState<EnhancementEvent[]>([])
  const [loading, setLoading] = useState(true)
  const [filter, setFilter] = useState<EventFilter>('')
  const [expandedRows, setExpandedRows] = useState<Set<number>>(new Set())
  const [actionLoading, setActionLoading] = useState(false)

  const fetchStatus = useCallback(() => {
    api.enhancementStatus().then(setStatus).catch(() => {})
  }, [])

  const fetchEvents = useCallback(() => {
    const params: { type?: string; limit?: number } = { limit: 100 }
    if (filter) params.type = filter
    api
      .events(params)
      .then((data) => {
        setEvents(data.events || [])
        setLoading(false)
      })
      .catch(() => setLoading(false))
  }, [filter])

  useEffect(() => {
    fetchStatus()
    fetchEvents()
    const interval = setInterval(() => {
      fetchStatus()
      fetchEvents()
    }, 10000)
    return () => clearInterval(interval)
  }, [fetchStatus, fetchEvents])

  const [actionError, setActionError] = useState<string | null>(null)

  const handleInstall = async () => {
    setActionLoading(true)
    setActionError(null)
    try {
      await api.enhancementInstall()
      fetchStatus()
    } catch (err: any) {
      setActionError(err?.message || 'Install failed')
    }
    setActionLoading(false)
  }

  const handleUninstall = async () => {
    setActionLoading(true)
    setActionError(null)
    try {
      await api.enhancementUninstall()
      fetchStatus()
    } catch (err: any) {
      setActionError(err?.message || 'Uninstall failed')
    }
    setActionLoading(false)
  }

  const toggleRow = (idx: number) => {
    setExpandedRows((prev) => {
      const next = new Set(prev)
      if (next.has(idx)) next.delete(idx)
      else next.add(idx)
      return next
    })
  }

  const formatTimestamp = (ts: number) => {
    return new Date(ts).toLocaleString()
  }

  const filterButtons: { key: EventFilter; labelKey: string }[] = [
    { key: '', labelKey: 'events.all' },
    { key: 'diagnostic', labelKey: 'events.diagnostic' },
    { key: 'message', labelKey: 'events.message' },
  ]

  // Show loading indicator until both status and events have been fetched
  if (loading || !status) {
    return (
      <div className="space-y-6">
        <Skeleton className="h-8 w-32" />
        <div className="rounded-lg border p-4 space-y-3">
          <Skeleton className="h-5 w-24" />
          <div className="flex flex-wrap items-center gap-6">
            <Skeleton className="h-5 w-28" />
            <Skeleton className="h-5 w-24" />
            <Skeleton className="h-4 w-32" />
          </div>
        </div>
        <div className="flex gap-2">
          {[...Array(3)].map((_, i) => (
            <Skeleton key={i} className="h-8 w-24 rounded-md" />
          ))}
        </div>
        <div className="rounded-lg border p-4 space-y-3">
          {[...Array(6)].map((_, i) => (
            <div key={i} className="flex items-center gap-4">
              <Skeleton className="h-4 w-6" />
              <Skeleton className="h-4 w-36" />
              <Skeleton className="h-5 w-20 rounded-full" />
              <Skeleton className="h-4 w-32" />
              <Skeleton className="h-4 w-20" />
            </div>
          ))}
        </div>
      </div>
    )
  }

  // Not installed prompt
  if (!status.installed) {
    return (
      <div className="space-y-6">
        <h2 className="text-2xl font-bold tracking-tight">{t('events.title')}</h2>
        <Card>
          <CardContent className="flex flex-col items-center justify-center gap-4 py-12">
            <AlertTriangle className="size-12 text-muted-foreground" />
            <p className="text-lg font-medium text-muted-foreground">{t('events.installPrompt')}</p>
            <Link
              to="/settings#probe"
              className="text-sm text-primary hover:underline"
            >
              {t('events.goToSettings')}
            </Link>
          </CardContent>
        </Card>
      </div>
    )
  }

  return (
    <div className="space-y-6">
      <h2 className="text-2xl font-bold tracking-tight">{t('events.title')}</h2>

      {/* Enhancement status card */}
      <Card>
        <CardHeader className="pb-3">
          <CardTitle className="text-base">{t('events.status')}</CardTitle>
        </CardHeader>
        <CardContent>
          <div className="flex flex-wrap items-center gap-6">
            <div className="flex items-center gap-2">
              <span className="text-sm text-muted-foreground">{t('events.installed')}:</span>
              <Badge variant={status?.installed ? 'default' : 'secondary'}>
                {status?.installed ? t('events.installed') : t('events.notInstalled')}
              </Badge>
            </div>
            <div className="flex items-center gap-2">
              <span className="text-sm text-muted-foreground">{t('events.active')}:</span>
              <Badge variant={status?.active ? 'default' : 'outline'}>
                {status?.active ? t('events.active') : t('events.inactive')}
              </Badge>
            </div>
            <div className="flex items-center gap-2">
              <Activity className="size-4 text-muted-foreground" />
              <span className="text-sm">{t('events.eventCount')}: {status?.eventCount ?? 0}</span>
            </div>
            <div className="text-sm text-muted-foreground">
              {t('events.lastReceived')}: {status?.lastReceived || '-'}
            </div>
            <div className="ml-auto flex items-center gap-2">
              {actionError && (
                <span className="text-sm text-destructive">{actionError}</span>
              )}
              {status?.installed ? (
                <Button variant="outline" size="sm" onClick={handleUninstall} disabled={actionLoading}>
                  <Trash2 className="mr-2 size-3.5" />
                  {actionLoading ? t('events.uninstalling') : t('events.uninstall')}
                </Button>
              ) : (
                <Button size="sm" onClick={handleInstall} disabled={actionLoading}>
                  <Download className="mr-2 size-3.5" />
                  {actionLoading ? t('events.installing') : t('events.install')}
                </Button>
              )}
            </div>
          </div>
        </CardContent>
      </Card>

      {/* Filter buttons */}
      <div className="flex gap-2">
        {filterButtons.map((btn) => (
          <Button
            key={btn.key}
            variant={filter === btn.key ? 'default' : 'outline'}
            size="sm"
            onClick={() => setFilter(btn.key)}
          >
            {t(btn.labelKey)}
          </Button>
        ))}
      </div>

      {/* Events table */}
      <Card>
        <CardContent className="p-0">
          {loading ? (
            <div className="flex items-center justify-center py-12 text-muted-foreground">
              {t('common.loading')}
            </div>
          ) : events.length === 0 ? (
            <div className="flex items-center justify-center py-12 text-muted-foreground">
              {t('events.noEvents')}
            </div>
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead className="w-8" />
                  <TableHead>{t('events.timestamp')}</TableHead>
                  <TableHead>{t('events.type')}</TableHead>
                  <TableHead>{t('events.sessionKey')}</TableHead>
                  <TableHead>{t('events.category')}</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {events.map((evt, idx) => (
                  <>
                    <TableRow
                      key={`row-${idx}`}
                      className="cursor-pointer"
                      onClick={() => toggleRow(idx)}
                    >
                      <TableCell className="w-8 px-2">
                        {expandedRows.has(idx) ? (
                          <ChevronDown className="size-4" />
                        ) : (
                          <ChevronRight className="size-4" />
                        )}
                      </TableCell>
                      <TableCell className="font-mono text-xs">
                        {formatTimestamp(evt.ts)}
                      </TableCell>
                      <TableCell>
                        <Badge variant={evt.type === 'diagnostic' ? 'destructive' : 'secondary'}>
                          {evt.type}
                        </Badge>
                      </TableCell>
                      <TableCell className="font-mono text-xs max-w-[180px] truncate">
                        {evt.sessionKey}
                      </TableCell>
                      <TableCell>{evt.category}</TableCell>
                    </TableRow>
                    {expandedRows.has(idx) && (
                      <TableRow key={`detail-${idx}`}>
                        <TableCell colSpan={5} className="bg-muted/50 p-4">
                          <div className="text-xs font-medium mb-1 text-muted-foreground">
                            {t('events.payload')}
                          </div>
                          <pre className="text-xs font-mono whitespace-pre-wrap break-all rounded bg-muted p-3">
                            {JSON.stringify(evt.payload, null, 2)}
                          </pre>
                        </TableCell>
                      </TableRow>
                    )}
                  </>
                ))}
              </TableBody>
            </Table>
          )}
        </CardContent>
      </Card>
    </div>
  )
}
