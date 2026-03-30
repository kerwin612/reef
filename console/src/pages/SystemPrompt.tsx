import { useEffect, useState } from 'react'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { Label } from '@/components/ui/label'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { api } from '../api'
import type { Session } from '../api'
import { useI18n } from '@/lib/i18n'

interface PromptSection {
  title: string
  chars: number
  level: number
}

interface SystemPromptData {
  sessionKey: string
  content: string
  totalChars: number
  sections: PromptSection[]
}

function formatSessionOption(session: Session) {
  return `${session.sessionKey.slice(0, 12)}... - ${session.model} (${session.messageCount} msgs)`
}

export function SystemPrompt() {
  const { t } = useI18n()
  const [sessions, setSessions] = useState<Session[]>([])
  const [selectedKey, setSelectedKey] = useState('')
  const [data, setData] = useState<SystemPromptData | null>(null)
  const [loading, setLoading] = useState(false)
  const [loadingSessions, setLoadingSessions] = useState(true)

  useEffect(() => {
    api
      .sessions({ pageSize: 200 })
      .then((res) => {
        setSessions(res.sessions || [])
        setLoadingSessions(false)
      })
      .catch(() => setLoadingSessions(false))
  }, [])

  useEffect(() => {
    if (!selectedKey) {
      setData(null)
      return
    }
    setLoading(true)
    api
      .systemPrompt(selectedKey)
      .then((res) => {
        setData(res)
        setLoading(false)
      })
      .catch(() => {
        setData(null)
        setLoading(false)
      })
  }, [selectedKey])

  if (loadingSessions) {
    return (
      <div className="space-y-6">
        <Skeleton className="h-8 w-44" />
        <div className="flex items-center gap-3">
          <Skeleton className="h-4 w-16" />
          <Skeleton className="h-9 w-72 rounded-md" />
        </div>
        <div className="rounded-lg border p-4 space-y-3">
          <Skeleton className="h-5 w-24" />
          <Skeleton className="h-4 w-full" />
          <Skeleton className="h-4 w-2/3" />
        </div>
        <div className="rounded-lg border p-4 space-y-3">
          <Skeleton className="h-5 w-28" />
          <Skeleton className="h-32 w-full rounded-md" />
        </div>
      </div>
    )
  }

  return (
    <div className="space-y-6">
      <h2 className="text-2xl font-bold">{t('systemPrompt.title')}</h2>

      <div className="flex flex-col items-start gap-2 sm:flex-row sm:items-center sm:gap-3">
        <Label className="shrink-0">
          {t('systemPrompt.session')}
        </Label>
        <Select
          value={selectedKey || null}
          onValueChange={(value) => setSelectedKey(value ?? '')}
        >
          <SelectTrigger
            aria-label={t('systemPrompt.session')}
            className="h-10 w-[26rem] max-w-full justify-between gap-2 rounded-md bg-background pr-3 pl-3"
          >
            <SelectValue placeholder={t('systemPrompt.selectSession')} />
          </SelectTrigger>
          <SelectContent align="start" alignItemWithTrigger={false} sideOffset={6}>
            {sessions.map((session) => (
              <SelectItem key={session.sessionKey} value={session.sessionKey}>
                {formatSessionOption(session)}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>

      {loading && (
        <div className="space-y-3">
          <Skeleton className="h-4 w-full" />
          <Skeleton className="h-4 w-3/4" />
          <Skeleton className="h-4 w-5/6" />
        </div>
      )}

      {data && !loading && (
        <>
          {/* Stats */}
          <Card>
            <CardHeader>
              <CardTitle className="text-sm">{t('systemPrompt.overview')}</CardTitle>
            </CardHeader>
            <CardContent>
              <div className="flex gap-6 text-sm">
                <div>
                  <span className="text-muted-foreground">{t('systemPrompt.totalChars')}: </span>
                  <span className="font-semibold">{data.totalChars.toLocaleString()}</span>
                </div>
                <div>
                  <span className="text-muted-foreground">{t('systemPrompt.sections')}: </span>
                  <span className="font-semibold">{data.sections.length}</span>
                </div>
              </div>
            </CardContent>
          </Card>

          {/* Section breakdown */}
          {data.sections.length > 0 && (
            <Card>
              <CardHeader>
                <CardTitle className="text-sm">{t('systemPrompt.breakdown')}</CardTitle>
              </CardHeader>
              <CardContent>
                <div className="overflow-x-auto">
                  <table className="w-full text-sm">
                    <thead>
                      <tr className="border-b text-left text-muted-foreground">
                        <th className="pb-2 pr-4">{t('systemPrompt.section')}</th>
                        <th className="pb-2 pr-4 text-right">{t('systemPrompt.chars')}</th>
                        <th className="pb-2 pr-4 text-right">{t('systemPrompt.percentage')}</th>
                        <th className="pb-2">{t('systemPrompt.bar')}</th>
                      </tr>
                    </thead>
                    <tbody>
                      {data.sections.map((section, i) => {
                        const pct =
                          data.totalChars > 0
                            ? (section.chars / data.totalChars) * 100
                            : 0
                        return (
                          <tr key={i} className="border-b last:border-0">
                            <td className="py-2 pr-4">
                              <span
                                style={{ paddingLeft: `${(section.level - 1) * 12}px` }}
                                className="font-medium"
                              >
                                {section.title}
                              </span>
                            </td>
                            <td className="py-2 pr-4 text-right tabular-nums">
                              {section.chars.toLocaleString()}
                            </td>
                            <td className="py-2 pr-4 text-right tabular-nums">
                              {pct.toFixed(1)}%
                            </td>
                            <td className="py-2">
                              <div className="h-3 w-32 rounded bg-muted overflow-hidden">
                                <div
                                  className="h-full rounded bg-primary/60"
                                  style={{ width: `${Math.min(pct, 100)}%` }}
                                />
                              </div>
                            </td>
                          </tr>
                        )
                      })}
                    </tbody>
                  </table>
                </div>
              </CardContent>
            </Card>
          )}

          {/* Full content */}
          <Card>
            <CardHeader>
              <CardTitle className="text-sm">{t('systemPrompt.fullContent')}</CardTitle>
            </CardHeader>
            <CardContent>
              {data.content ? (
                <pre className="max-h-[500px] overflow-auto rounded bg-muted/30 p-4 text-xs font-mono whitespace-pre-wrap break-words">
                  {data.content}
                </pre>
              ) : (
                <p className="text-muted-foreground text-sm">
                  {t('systemPrompt.noContent')}
                </p>
              )}
            </CardContent>
          </Card>
        </>
      )}

      {!selectedKey && (
        <p className="text-muted-foreground text-sm">
          {t('systemPrompt.selectHint')}
        </p>
      )}
    </div>
  )
}
