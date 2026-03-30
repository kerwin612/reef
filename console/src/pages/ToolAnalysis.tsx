import { useEffect, useState } from 'react'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import { Skeleton } from '@/components/ui/skeleton'
import { api } from '../api'
import type { ToolMetrics } from '../api'
import { useI18n } from '@/lib/i18n'

export function ToolAnalysis() {
  const { t } = useI18n()
  const [data, setData] = useState<ToolMetrics | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    api
      .toolMetrics()
      .then((d) => {
        setData(d)
        setLoading(false)
      })
      .catch((err) => {
        setError(err.message)
        setLoading(false)
      })
  }, [])

  if (loading) {
    return (
      <div className="space-y-6">
        <Skeleton className="h-8 w-40" />
        <div className="grid gap-4 md:grid-cols-3">
          {[...Array(3)].map((_, i) => (
            <div key={i} className="rounded-lg border p-4 space-y-2">
              <Skeleton className="h-3 w-20" />
              <Skeleton className="h-7 w-16" />
            </div>
          ))}
        </div>
        <div className="rounded-lg border p-4 space-y-3">
          <Skeleton className="h-5 w-28" />
          {[...Array(6)].map((_, i) => (
            <div key={i} className="flex items-center gap-4">
              <Skeleton className="h-4 w-32" />
              <Skeleton className="h-4 w-12" />
              <Skeleton className="h-4 w-12" />
              <Skeleton className="h-5 w-14 rounded-full" />
            </div>
          ))}
        </div>
      </div>
    )
  }

  if (error) {
    return (
      <div className="py-12 text-center text-destructive">
        {t('tools.loadError')}: {error}
      </div>
    )
  }

  const tools = data?.tools || []
  const totalCalls = data?.totalCalls || 0
  const totalErrors = data?.totalErrors || 0

  return (
    <div className="space-y-6">
      <h2 className="text-2xl font-bold">{t('tools.title')}</h2>

      <div className="grid gap-4 md:grid-cols-3">
        <Card size="sm">
          <CardHeader className="pb-1">
            <CardTitle className="text-xs font-medium text-muted-foreground">{t('tools.uniqueTools')}</CardTitle>
          </CardHeader>
          <CardContent>
            <span className="text-2xl font-bold">{tools.length}</span>
          </CardContent>
        </Card>
        <Card size="sm">
          <CardHeader className="pb-1">
            <CardTitle className="text-xs font-medium text-muted-foreground">{t('tools.totalCalls')}</CardTitle>
          </CardHeader>
          <CardContent>
            <span className="text-2xl font-bold">{totalCalls}</span>
          </CardContent>
        </Card>
        <Card size="sm">
          <CardHeader className="pb-1">
            <CardTitle className="text-xs font-medium text-muted-foreground">{t('tools.totalErrors')}</CardTitle>
          </CardHeader>
          <CardContent>
            <span className={`text-2xl font-bold ${totalErrors > 0 ? 'text-destructive' : ''}`}>
              {totalErrors}
            </span>
          </CardContent>
        </Card>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>{t('tools.usage')}</CardTitle>
        </CardHeader>
        <CardContent>
          {tools.length === 0 ? (
            <p className="py-8 text-center text-muted-foreground">{t('tools.noData')}</p>
          ) : (
            <div className="overflow-x-auto">
              <table className="w-full text-sm">
                <thead>
                  <tr className="border-b text-left text-muted-foreground">
                    <th className="pb-2 pr-4">{t('tools.name')}</th>
                    <th className="pb-2 pr-4">{t('tools.calls')}</th>
                    <th className="pb-2 pr-4">{t('tools.errors')}</th>
                    <th className="pb-2">{t('tools.successRate')}</th>
                  </tr>
                </thead>
                <tbody>
                  {tools.map((tl) => (
                    <tr key={tl.name} className="border-b">
                      <td className="py-2 pr-4 font-mono text-xs font-medium">{tl.name}</td>
                      <td className="py-2 pr-4">{tl.calls}</td>
                      <td className="py-2 pr-4">
                        {tl.errors > 0 ? (
                          <span className="text-destructive">{tl.errors}</span>
                        ) : (
                          <span className="text-muted-foreground">0</span>
                        )}
                      </td>
                      <td className="py-2">
                        <Badge
                          variant={
                            tl.successRate >= 1
                              ? 'default'
                              : tl.successRate >= 0.8
                                ? 'secondary'
                                : 'destructive'
                          }
                          className="text-xs"
                        >
                          {(tl.successRate * 100).toFixed(0)}%
                        </Badge>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </CardContent>
      </Card>
    </div>
  )
}
