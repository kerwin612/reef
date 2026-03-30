import { useEffect, useState, useCallback } from 'react'
import { Link } from 'react-router-dom'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { ChevronLeft, ChevronRight, ArrowUpDown } from 'lucide-react'
import { Skeleton } from '@/components/ui/skeleton'
import { api } from '../api'
import type { Session, SessionsResponse } from '../api'
import { formatNumber, formatCost, formatDuration, timeAgo, formatBytes } from '@/lib/format'
import { useI18n } from '@/lib/i18n'

const PAGE_SIZE = 20

type SortField = 'lastActiveAt' | 'startedAt' | 'messageCount' | 'tokenUsage' | 'cost' | 'duration'

export function SessionList() {
  const { t } = useI18n()
  const [data, setData] = useState<SessionsResponse | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [page, setPage] = useState(1)
  const [filter, setFilter] = useState<string>('')
  const [sort, setSort] = useState<SortField>('lastActiveAt')
  const [order, setOrder] = useState<'asc' | 'desc'>('desc')

  const load = useCallback(() => {
    setLoading(true)
    api
      .sessions({
        page,
        pageSize: PAGE_SIZE,
        filter: filter || undefined,
        sort,
        order,
      })
      .then((d) => {
        setData(d)
        setError(null)
        setLoading(false)
      })
      .catch((err) => {
        setError(err.message)
        setLoading(false)
      })
  }, [page, filter, sort, order])

  useEffect(() => {
    load()
  }, [load])

  const toggleSort = (field: SortField) => {
    if (sort === field) {
      setOrder(order === 'asc' ? 'desc' : 'asc')
    } else {
      setSort(field)
      setOrder('desc')
    }
    setPage(1)
  }

  const sessions: Session[] = data?.sessions || []
  const total = data?.total || 0
  const totalPages = Math.max(1, Math.ceil(total / PAGE_SIZE))

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <h2 className="text-2xl font-bold">{t('sessions.title')}</h2>
        <span className="text-sm text-muted-foreground">{t('sessions.total').replace('{n}', String(total))}</span>
      </div>

      {/* Filter tabs */}
      <div className="flex gap-2">
        {[
          { label: t('sessions.all'), value: '' },
          { label: t('sessions.active'), value: 'active' },
          { label: t('sessions.idle'), value: 'idle' },
          { label: t('sessions.completed'), value: 'completed' },
        ].map((tab) => (
          <Button
            key={tab.value}
            variant={filter === tab.value ? 'default' : 'outline'}
            size="sm"
            onClick={() => { setFilter(tab.value); setPage(1) }}
          >
            {tab.label}
          </Button>
        ))}
      </div>

      {error && (
        <div className="py-4 text-center text-destructive text-sm">
          {t('sessions.loadError')}: {error}
        </div>
      )}

      <Card>
        <CardHeader>
          <CardTitle>{t('sessions.title')}</CardTitle>
        </CardHeader>
        <CardContent>
          {loading && !data ? (
            <div className="space-y-3 p-4">
              {[...Array(8)].map((_, i) => (
                <div key={i} className="flex items-center gap-4">
                  <Skeleton className="h-4 w-32" />
                  <Skeleton className="h-5 w-16 rounded-full" />
                  <Skeleton className="h-4 w-20" />
                  <Skeleton className="h-4 w-24" />
                  <Skeleton className="h-4 w-16" />
                  <Skeleton className="h-4 w-16" />
                  <Skeleton className="h-4 w-20" />
                </div>
              ))}
            </div>
          ) : sessions.length === 0 ? (
            <p className="py-12 text-center text-muted-foreground">{t('sessions.noSessions')}</p>
          ) : (
            <div className="overflow-x-auto">
              <table className="w-full text-sm">
                <thead>
                  <tr className="border-b text-left text-muted-foreground">
                    <th className="pb-2 pr-4">{t('sessions.participant')}</th>
                    <th className="pb-2 pr-4">{t('sessions.status')}</th>
                    <th className="pb-2 pr-4">{t('sessions.type')}</th>
                    <th className="pb-2 pr-4">{t('sessions.model')}</th>
                    <th className="pb-2 pr-4">
                      <SortHeader label={t('sessions.messages')} field="messageCount" current={sort} order={order} onSort={toggleSort} />
                    </th>
                    <th className="pb-2 pr-4">
                      <SortHeader label={t('sessions.tokens')} field="tokenUsage" current={sort} order={order} onSort={toggleSort} />
                    </th>
                    <th className="pb-2 pr-4">
                      <SortHeader label={t('sessions.cost')} field="cost" current={sort} order={order} onSort={toggleSort} />
                    </th>
                    <th className="pb-2 pr-4">
                      <SortHeader label={t('sessions.duration')} field="duration" current={sort} order={order} onSort={toggleSort} />
                    </th>
                    <th className="pb-2 pr-4">{t('sessions.fileSize')}</th>
                    <th className="pb-2 pr-4">{t('sessions.estimatedTokens')}</th>
                    <th className="pb-2">
                      <SortHeader label={t('sessions.lastActive')} field="lastActiveAt" current={sort} order={order} onSort={toggleSort} />
                    </th>
                  </tr>
                </thead>
                <tbody>
                  {sessions.map((s) => (
                    <tr
                      key={s.sessionKey}
                      className="border-b transition-colors hover:bg-muted/50"
                    >
                      <td className="py-3 pr-4">
                        <Link
                          to={`/sessions/${encodeURIComponent(s.sessionKey)}`}
                          className="block hover:underline"
                        >
                          <div className="font-medium">
                            {s.participantSummary || s.participants?.map((p) => p.name).join(', ') || 'Unknown'}
                          </div>
                          <div className="mt-0.5 font-mono text-xs text-muted-foreground">
                            {s.sessionKey}
                          </div>
                        </Link>
                      </td>
                      <td className="py-3 pr-4">
                        <Badge
                          variant={s.status === 'active' ? 'default' : 'secondary'}
                          className="text-xs"
                        >
                          {s.status}
                        </Badge>
                      </td>
                      <td className="py-3 pr-4">
                        <div className="flex gap-1 flex-wrap">
                          {s.typeLabel && (
                            <Badge variant="outline" className="text-xs">
                              {s.typeLabel}
                            </Badge>
                          )}
                          {s.chatKind && (
                            <Badge variant="outline" className="text-xs">
                              {s.chatKind}
                            </Badge>
                          )}
                        </div>
                      </td>
                      <td className="py-3 pr-4 font-mono text-xs">{s.model || '-'}</td>
                      <td className="py-3 pr-4">{s.messageCount}</td>
                      <td className="py-3 pr-4">
                        <div>{formatNumber(s.tokenUsage?.total || 0)}</div>
                        {s.contextUtilization > 0 && (
                          <div className="mt-1 h-1.5 w-full rounded-full bg-muted">
                            <div
                              className={`h-1.5 rounded-full ${
                                s.contextUtilization > 80 ? 'bg-destructive' :
                                s.contextUtilization > 50 ? 'bg-yellow-500' : 'bg-primary'
                              }`}
                              style={{ width: `${Math.min(s.contextUtilization, 100)}%` }}
                            />
                          </div>
                        )}
                      </td>
                      <td className="py-3 pr-4">{formatCost(s.cost?.total || 0)}</td>
                      <td className="py-3 pr-4 text-muted-foreground">
                        {formatDuration(s.duration || 0)}
                      </td>
                      <td className="py-3 pr-4 text-muted-foreground">
                        {s.fileSize ? formatBytes(s.fileSize) : '-'}
                      </td>
                      <td className="py-3 pr-4 text-muted-foreground">
                        {s.estimatedTokens > 0 && s.tokenUsage?.source !== 'estimated'
                          ? formatNumber(s.estimatedTokens)
                          : '-'}
                      </td>
                      <td className="py-3 text-muted-foreground">
                        {timeAgo(s.lastActiveAt)}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}

          {/* Pagination */}
          {totalPages > 1 && (
            <div className="mt-4 flex items-center justify-between">
              <span className="text-sm text-muted-foreground">
                {t('sessions.page').replace('{page}', String(page)).replace('{total}', String(totalPages))}
              </span>
              <div className="flex gap-2">
                <Button
                  variant="outline"
                  size="sm"
                  onClick={() => setPage(Math.max(1, page - 1))}
                  disabled={page <= 1}
                >
                  <ChevronLeft className="size-4" />
                  {t('sessions.prev')}
                </Button>
                <Button
                  variant="outline"
                  size="sm"
                  onClick={() => setPage(Math.min(totalPages, page + 1))}
                  disabled={page >= totalPages}
                >
                  {t('sessions.next')}
                  <ChevronRight className="size-4" />
                </Button>
              </div>
            </div>
          )}
        </CardContent>
      </Card>
    </div>
  )
}

function SortHeader({
  label,
  field,
  current,
  order,
  onSort,
}: {
  label: string
  field: SortField
  current: SortField
  order: 'asc' | 'desc'
  onSort: (f: SortField) => void
}) {
  const active = current === field
  return (
    <button
      className="inline-flex items-center gap-1 hover:text-foreground"
      onClick={() => onSort(field)}
    >
      {label}
      <ArrowUpDown className={`size-3 ${active ? 'text-foreground' : 'text-muted-foreground/50'}`} />
      {active && <span className="text-xs">{order === 'asc' ? '\u2191' : '\u2193'}</span>}
    </button>
  )
}
