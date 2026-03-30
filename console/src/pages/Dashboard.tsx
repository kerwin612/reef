import { useEffect, useState, useCallback } from 'react'
import { Link } from 'react-router-dom'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import { Activity, MessageSquare, Cpu, DollarSign, Heart, Server, Radio } from 'lucide-react'
import { Skeleton } from '@/components/ui/skeleton'
import { api } from '../api'
import type { DashboardOverview, EnhancementStatusResponse } from '../api'
import { formatNumber, formatCost, timeAgo, formatDuration } from '@/lib/format'
import { useI18n } from '@/lib/i18n'

export function Dashboard() {
  const { t } = useI18n()
  const [data, setData] = useState<DashboardOverview | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [probeStatus, setProbeStatus] = useState<EnhancementStatusResponse | null>(null)

  const load = useCallback(() => {
    api
      .overview()
      .then((d) => {
        setData(d)
        setError(null)
        setLoading(false)
      })
      .catch((err) => {
        setError(err.message)
        setLoading(false)
      })
    api.enhancementStatus().then(setProbeStatus).catch(() => {})
  }, [])

  useEffect(() => {
    load()
    const timer = setInterval(load, 10000)
    return () => clearInterval(timer)
  }, [load])

  if (loading && !data) {
    return (
      <div className="space-y-6">
        <Skeleton className="h-8 w-32" />
        <div className="grid gap-4 md:grid-cols-4">
          {[...Array(4)].map((_, i) => (
            <div key={i} className="rounded-lg border p-4 space-y-2">
              <Skeleton className="h-4 w-16" />
              <Skeleton className="h-7 w-24" />
            </div>
          ))}
        </div>
        <div className="grid gap-4 md:grid-cols-2">
          <div className="rounded-lg border p-4 space-y-3">
            <Skeleton className="h-5 w-24" />
            <Skeleton className="h-4 w-full" />
            <Skeleton className="h-4 w-3/4" />
          </div>
          <div className="rounded-lg border p-4 space-y-3">
            <Skeleton className="h-5 w-24" />
            <Skeleton className="h-4 w-full" />
            <Skeleton className="h-4 w-full" />
            <Skeleton className="h-4 w-2/3" />
          </div>
        </div>
        <div className="rounded-lg border p-4 space-y-3">
          <Skeleton className="h-5 w-32" />
          {[...Array(5)].map((_, i) => (
            <Skeleton key={i} className="h-10 w-full" />
          ))}
        </div>
      </div>
    )
  }

  if (error && !data) {
    return (
      <div className="py-12 text-center text-destructive">
        {t('common.error')}: {error}
      </div>
    )
  }

  if (!data) return null

  const { metrics, health, recentLogs, sessions, toolStats } = data

  // Aggregate top skills across all sessions
  const skillMap = new Map<string, number>()
  for (const s of sessions || []) {
    for (const sk of s.invokedSkills || []) {
      skillMap.set(sk.name, (skillMap.get(sk.name) || 0) + sk.readCount)
    }
  }
  const topSkills = Array.from(skillMap.entries())
    .sort((a, b) => b[1] - a[1])
    .slice(0, 10)

  return (
    <div className="space-y-6">
      <h2 className="text-2xl font-bold">{t('dashboard.title')}</h2>

      {/* Stat cards */}
      <div className="grid gap-4 md:grid-cols-4">
        <StatCard
          title={t('dashboard.sessions')}
          value={metrics?.totalSessions ?? 0}
          icon={<Activity className="size-4 text-muted-foreground" />}
        />
        <StatCard
          title={t('dashboard.messages')}
          value={formatNumber(metrics?.totalMessages ?? 0)}
          icon={<MessageSquare className="size-4 text-muted-foreground" />}
        />
        <StatCard
          title={t('dashboard.tokens')}
          value={formatNumber(metrics?.totalTokens?.total ?? 0)}
          detail={`in: ${formatNumber(metrics?.totalTokens?.input ?? 0)} / out: ${formatNumber(metrics?.totalTokens?.output ?? 0)}`}
          icon={<Cpu className="size-4 text-muted-foreground" />}
        />
        <StatCard
          title={t('dashboard.cost')}
          value={formatCost(metrics?.totalCost?.total ?? 0)}
          icon={<DollarSign className="size-4 text-muted-foreground" />}
        />
      </div>

      {/* Health + Logs row */}
      <div className="grid gap-4 md:grid-cols-2">
        {/* Health */}
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <Heart className="size-4" />
              {t('dashboard.health')}
            </CardTitle>
          </CardHeader>
          <CardContent className="space-y-3">
            <div className="flex items-center justify-between">
              <div className="flex items-center gap-2">
                <Server className="size-4 text-muted-foreground" />
                <span className="text-sm font-medium">Reef</span>
              </div>
              <div className="text-sm text-muted-foreground">
                {health?.reef ? (
                  <>
                    {t('dashboard.memory')}: {health.reef.memoryMb?.toFixed(1)} MB | {t('dashboard.uptime')}: {formatDuration((health.reef.uptimeSec ?? 0) * 1000)}
                  </>
                ) : '-'}
              </div>
            </div>
            <div className="flex items-center justify-between">
              <div className="flex items-center gap-2">
                <Server className="size-4 text-muted-foreground" />
                <span className="text-sm font-medium">Gateway</span>
              </div>
              <Badge variant={health?.gateway?.running ? 'default' : 'secondary'} className="text-xs">
                {health?.gateway?.running ? t('dashboard.connected') : t('dashboard.notConnected')}
              </Badge>
            </div>
            <div className="flex items-center justify-between">
              <div className="flex items-center gap-2">
                <Radio className="size-4 text-muted-foreground" />
                <span className="text-sm font-medium">Probe</span>
              </div>
              <Badge variant={probeStatus?.installed && probeStatus?.active ? 'default' : 'secondary'} className="text-xs">
                {probeStatus?.installed 
                  ? (probeStatus?.active ? t('dashboard.probeActive') : t('settings.probeInactive'))
                  : t('dashboard.probeNotInstalled')}
              </Badge>
            </div>
          </CardContent>
        </Card>

        {/* Recent Logs */}
        <Card>
          <CardHeader>
            <CardTitle>{t('dashboard.recentLogs')}</CardTitle>
          </CardHeader>
          <CardContent>
            {(!recentLogs || recentLogs.length === 0) ? (
              <p className="text-sm text-muted-foreground">{t('dashboard.noLogs')}</p>
            ) : (
              <div className="max-h-48 space-y-1 overflow-y-auto">
                {recentLogs.slice(0, 10).map((log, i) => (
                  <div key={i} className="flex items-start gap-2 text-xs">
                    <LogLevelBadge level={log.level} />
                    <span className="text-muted-foreground shrink-0">{log.timestamp}</span>
                    <span className="truncate">{log.content}</span>
                  </div>
                ))}
              </div>
            )}
          </CardContent>
        </Card>
      </div>

      {/* Skills + Model distribution row */}
      <div className="grid gap-4 md:grid-cols-2">
        {/* Top Skills */}
        <Card>
          <CardHeader>
            <CardTitle>{t('dashboard.topSkills')}</CardTitle>
          </CardHeader>
          <CardContent>
            {topSkills.length === 0 ? (
              <p className="text-sm text-muted-foreground">{t('dashboard.noSkills')}</p>
            ) : (
              <div className="space-y-2">
                {topSkills.map(([name, count]) => (
                  <div key={name} className="flex items-center justify-between text-sm">
                    <span className="font-mono text-xs">{name}</span>
                    <Badge variant="secondary" className="text-xs">{count}</Badge>
                  </div>
                ))}
              </div>
            )}
          </CardContent>
        </Card>

        {/* Model Distribution */}
        <Card>
          <CardHeader>
            <CardTitle>{t('dashboard.modelDistribution')}</CardTitle>
          </CardHeader>
          <CardContent>
            {(!metrics?.models || metrics.models.length === 0) ? (
              <p className="text-sm text-muted-foreground">{t('dashboard.noModelData')}</p>
            ) : (
              <div className="space-y-2">
                {metrics.models.map((m) => (
                  <div key={m.model} className="flex items-center justify-between text-sm">
                    <span className="font-mono text-xs truncate max-w-[200px]">{m.model}</span>
                    <div className="flex items-center gap-3 text-xs text-muted-foreground">
                      <span>{m.sessions} sessions</span>
                      <span>{formatNumber(m.tokens)} tokens</span>
                      <span>{formatCost(m.cost)}</span>
                    </div>
                  </div>
                ))}
              </div>
            )}
            {metrics?.models && metrics.models.length > 0 && (
              <p className="mt-3 text-xs text-muted-foreground">
                {t('dashboard.tokenNote')}
              </p>
            )}
          </CardContent>
        </Card>
      </div>

      {/* Tool Stats */}
      {toolStats && toolStats.tools && toolStats.tools.length > 0 && (
        <Card>
          <CardHeader>
            <CardTitle>{t('dashboard.toolStats')}</CardTitle>
          </CardHeader>
          <CardContent>
            <div className="text-sm text-muted-foreground mb-2">
              {t('dashboard.totalCallsErrors').replace('{calls}', String(toolStats.totalCalls)).replace('{errors}', String(toolStats.totalErrors))}
            </div>
          </CardContent>
        </Card>
      )}

      {/* Recent Sessions */}
      <Card>
        <CardHeader>
          <CardTitle>{t('dashboard.recentSessions')}</CardTitle>
        </CardHeader>
        <CardContent>
          {(!sessions || sessions.length === 0) ? (
            <p className="text-muted-foreground">{t('dashboard.noSessions')}</p>
          ) : (
            <div className="overflow-x-auto">
              <table className="w-full text-sm">
                <thead>
                  <tr className="border-b text-left text-muted-foreground">
                    <th className="pb-2 pr-4">{t('dashboard.session')}</th>
                    <th className="pb-2 pr-4">{t('dashboard.status')}</th>
                    <th className="pb-2 pr-4">{t('dashboard.model')}</th>
                    <th className="pb-2 pr-4">{t('dashboard.messagesCol')}</th>
                    <th className="pb-2 pr-4">{t('dashboard.tokensCol')}</th>
                    <th className="pb-2 pr-4">{t('dashboard.costCol')}</th>
                    <th className="pb-2">{t('dashboard.lastActive')}</th>
                  </tr>
                </thead>
                <tbody>
                  {sessions.slice(0, 10).map((s) => (
                    <tr key={s.sessionKey} className="border-b hover:bg-muted/50">
                      <td className="py-2 pr-4">
                        <Link
                          to={`/sessions/${encodeURIComponent(s.sessionKey)}`}
                          className="font-mono text-xs text-primary hover:underline"
                        >
                          {s.participantSummary || s.sessionKey}
                        </Link>
                      </td>
                      <td className="py-2 pr-4">
                        <Badge variant={s.status === 'active' ? 'default' : 'secondary'} className="text-xs">
                          {s.status}
                        </Badge>
                      </td>
                      <td className="py-2 pr-4 font-mono text-xs">{s.model || '-'}</td>
                      <td className="py-2 pr-4">{s.messageCount}</td>
                      <td className="py-2 pr-4">{formatNumber(s.tokenUsage?.total || 0)}</td>
                      <td className="py-2 pr-4">{formatCost(s.cost?.total || 0)}</td>
                      <td className="py-2 text-muted-foreground">{timeAgo(s.lastActiveAt)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
          {sessions && sessions.length > 10 && (
            <div className="mt-3 text-center">
              <Link to="/sessions" className="text-sm text-primary hover:underline">
                {t('dashboard.viewAll')}
              </Link>
            </div>
          )}
        </CardContent>
      </Card>
    </div>
  )
}

function StatCard({
  title,
  value,
  detail,
  icon,
}: {
  title: string
  value: string | number
  detail?: string
  icon?: React.ReactNode
}) {
  return (
    <Card>
      <CardHeader className="pb-2">
        <CardTitle className="flex items-center justify-between text-sm font-medium text-muted-foreground">
          {title}
          {icon}
        </CardTitle>
      </CardHeader>
      <CardContent>
        <div className="text-2xl font-bold">{value}</div>
        {detail && <p className="mt-1 text-xs text-muted-foreground">{detail}</p>}
      </CardContent>
    </Card>
  )
}

function LogLevelBadge({ level }: { level: string }) {
  const l = level?.toLowerCase()
  let cls = 'text-muted-foreground'
  if (l === 'error') cls = 'text-red-600'
  else if (l === 'warn' || l === 'warning') cls = 'text-yellow-600'
  else if (l === 'info') cls = 'text-green-600'
  else if (l === 'debug') cls = 'text-gray-400'

  return (
    <span className={`shrink-0 w-12 font-mono text-xs font-medium uppercase ${cls}`}>
      {level}
    </span>
  )
}
