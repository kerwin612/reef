import { useEffect, useState } from 'react'
import { useParams, useSearchParams, Link } from 'react-router-dom'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Badge } from '@/components/ui/badge'
import { Tabs, TabsList, TabsTrigger, TabsContent } from '@/components/ui/tabs'
import { Input } from '@/components/ui/input'
import { Button } from '@/components/ui/button'
import { ArrowLeft, Bot, User, ChevronDown, ChevronRight, AlertCircle, Search, XCircle } from 'lucide-react'
import { Skeleton } from '@/components/ui/skeleton'
import { api } from '../api'
import type { SessionDetail as SessionDetailType, Message, ToolCall } from '../api'
import { formatNumber, formatCost, formatTimestampFull, formatDuration } from '@/lib/format'
import { useI18n } from '@/lib/i18n'

export function SessionDetail() {
  const { t } = useI18n()
  const { key } = useParams<{ key: string }>()
  const [searchParams, setSearchParams] = useSearchParams()
  const resetTimestamp = searchParams.get('resetTimestamp') || ''
  const [session, setSession] = useState<SessionDetailType | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [search, setSearch] = useState('')

  useEffect(() => {
    if (!key) return
    setLoading(true)
    api
      .session(key, resetTimestamp || undefined)
      .then((data) => {
        setSession(data)
        setLoading(false)
      })
      .catch((err) => {
        setError(err.message)
        setLoading(false)
      })
  }, [key, resetTimestamp])

  if (loading) {
    return (
      <div className="space-y-6">
        <Skeleton className="h-4 w-32" />
        <div className="space-y-2">
          <div className="flex items-center gap-3">
            <Skeleton className="h-8 w-48" />
            <Skeleton className="h-5 w-16 rounded-full" />
          </div>
          <Skeleton className="h-4 w-64" />
        </div>
        <div className="grid gap-4 md:grid-cols-5">
          {[...Array(5)].map((_, i) => (
            <div key={i} className="rounded-lg border p-4 space-y-2">
              <Skeleton className="h-3 w-12" />
              <Skeleton className="h-5 w-20" />
            </div>
          ))}
        </div>
        <div className="space-y-4">
          <Skeleton className="h-9 w-64" />
          {[...Array(4)].map((_, i) => (
            <div key={i} className="flex gap-3">
              <Skeleton className="size-8 rounded-full" />
              <div className="flex-1 space-y-2">
                <Skeleton className="h-4 w-32" />
                <Skeleton className="h-16 w-full rounded-lg" />
              </div>
            </div>
          ))}
        </div>
      </div>
    )
  }

  if (error || !session) {
    return (
      <div className="space-y-4">
        <Link to="/sessions" className="inline-flex items-center gap-1 text-sm text-primary hover:underline">
          <ArrowLeft className="size-4" />
          {t('detail.back')}
        </Link>
        <div className="py-12 text-center text-destructive">
          {error || t('detail.notFound')}
        </div>
      </div>
    )
  }

  const filteredMessages = search
    ? (session.messages || []).filter((m) =>
        m.content?.toLowerCase().includes(search.toLowerCase()) ||
        m.senderLabel?.toLowerCase().includes(search.toLowerCase())
      )
    : session.messages || []

  return (
    <div className="space-y-6">
      <Link to="/sessions" className="inline-flex items-center gap-1 text-sm text-primary hover:underline">
        <ArrowLeft className="size-4" />
        {t('detail.back')}
      </Link>

      {/* Header */}
      <div className="space-y-2">
        <div className="flex items-center gap-3 flex-wrap">
          <h2 className="text-2xl font-bold">{t('detail.title')}</h2>
          {session.status === 'active' && (
            <Button
              variant="destructive"
              size="sm"
              onClick={() => {
                if (key && confirm(t('detail.killConfirm'))) {
                  api.killSession(key).then(() => window.location.reload())
                }
              }}
            >
              <XCircle className="mr-1 size-3.5" />
              {t('detail.kill')}
            </Button>
          )}
          <Badge variant={session.status === 'active' ? 'default' : 'secondary'} className="text-xs">
            {session.status}
          </Badge>
          {session.typeLabel && (
            <Badge variant="outline" className="text-xs">{session.typeLabel}</Badge>
          )}
          {session.chatKind && (
            <Badge variant="outline" className="text-xs">{session.chatKind}</Badge>
          )}
          {session.transcriptParseMode === 'head_tail' && (
            <Badge variant="destructive" className="text-xs">{t('detail.headTailMode')}</Badge>
          )}
          {resetTimestamp && (
            <Badge variant="destructive" className="text-xs">
              {t('detail.viewingArchive')}: {resetTimestamp}
              <button className="ml-1 underline" onClick={() => setSearchParams({})}>x</button>
            </Badge>
          )}
        </div>
        <p className="font-mono text-sm text-muted-foreground">{session.sessionKey}</p>
      </div>

      {/* Stat cards */}
      <div className="grid gap-4 md:grid-cols-5">
        <Card size="sm">
          <CardHeader className="pb-1">
            <CardTitle className="text-xs font-medium text-muted-foreground">{t('detail.model')}</CardTitle>
          </CardHeader>
          <CardContent>
            <span className="font-mono text-sm font-semibold">{session.model || '-'}</span>
          </CardContent>
        </Card>
        <Card size="sm">
          <CardHeader className="pb-1">
            <CardTitle className="text-xs font-medium text-muted-foreground">{t('detail.messages')}</CardTitle>
          </CardHeader>
          <CardContent>
            <span className="text-sm font-semibold">{session.messageCount}</span>
          </CardContent>
        </Card>
        <Card size="sm">
          <CardHeader className="pb-1">
            <CardTitle className="text-xs font-medium text-muted-foreground">Tokens</CardTitle>
          </CardHeader>
          <CardContent>
            <span className="text-sm font-semibold">{formatNumber(session.tokenUsage?.total || 0)}</span>
            <span className="ml-1.5 text-xs text-muted-foreground">
              (in: {formatNumber(session.tokenUsage?.input || 0)}, out: {formatNumber(session.tokenUsage?.output || 0)})
            </span>
            {session.tokenUsage?.source && (
              <Badge variant="outline" className="ml-2 text-xs">{session.tokenUsage.source}</Badge>
            )}
            {session.estimatedTokens > 0 && session.tokenUsage?.source !== 'estimated' && (
              <div className="mt-1 text-xs text-muted-foreground">
                {t('detail.estFromFile')}: {formatNumber(session.estimatedTokens)}
              </div>
            )}
            {session.contextUtilization > 0 && (
              <div className="mt-1">
                <div className="flex items-center gap-2">
                  <div className="h-1.5 flex-1 rounded-full bg-muted">
                    <div
                      className={`h-1.5 rounded-full ${
                        session.contextUtilization > 80 ? 'bg-destructive' :
                        session.contextUtilization > 50 ? 'bg-yellow-500' : 'bg-primary'
                      }`}
                      style={{ width: `${Math.min(session.contextUtilization, 100)}%` }}
                    />
                  </div>
                  <span className="text-xs text-muted-foreground">{session.contextUtilization.toFixed(0)}%</span>
                </div>
              </div>
            )}
          </CardContent>
        </Card>
        <Card size="sm">
          <CardHeader className="pb-1">
            <CardTitle className="text-xs font-medium text-muted-foreground">{t('detail.cost')}</CardTitle>
          </CardHeader>
          <CardContent>
            <span className="text-sm font-semibold">{formatCost(session.cost?.total || 0)}</span>
          </CardContent>
        </Card>
        <Card size="sm">
          <CardHeader className="pb-1">
            <CardTitle className="text-xs font-medium text-muted-foreground">{t('detail.duration')}</CardTitle>
          </CardHeader>
          <CardContent>
            <span className="text-sm font-semibold">{formatDuration(session.duration || 0)}</span>
          </CardContent>
        </Card>
      </div>

      {/* Participants */}
      {session.participants && session.participants.length > 0 && (
        <div className="flex flex-wrap items-center gap-2">
          <span className="text-sm text-muted-foreground">{t('detail.participants')}:</span>
          {session.participants.map((p) => (
            <Badge key={p.id} variant="secondary" className="text-xs">
              {p.name || p.id} ({p.source})
            </Badge>
          ))}
        </div>
      )}

      {/* Tabs */}
      <Tabs defaultValue="messages">
        <TabsList>
          <TabsTrigger value="messages">{t('detail.messages')}</TabsTrigger>
          <TabsTrigger value="tools">{t('detail.tools')} ({session.toolCalls?.length || 0})</TabsTrigger>
          <TabsTrigger value="skills">{t('detail.skills')} ({session.invokedSkills?.length || 0})</TabsTrigger>
          <TabsTrigger value="archives">{t('detail.archives')} ({session.archives?.length || 0})</TabsTrigger>
        </TabsList>

        {/* Messages tab */}
        <TabsContent value="messages">
          <div className="space-y-4">
            <div className="relative">
              <Search className="absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
              <Input
                placeholder={t('detail.searchMessages')}
                value={search}
                onChange={(e) => setSearch(e.target.value)}
                className="pl-9"
              />
            </div>

            {filteredMessages.length === 0 ? (
              <p className="py-8 text-center text-muted-foreground">
                {search ? t('detail.noMatchingMessages') : t('detail.noMessages')}
              </p>
            ) : (
              <div className="space-y-4">
                {filteredMessages.map((msg, i) => (
                  <MessageBubble key={i} message={msg} />
                ))}
              </div>
            )}
          </div>
        </TabsContent>

        {/* Tools tab */}
        <TabsContent value="tools">
          {(!session.toolCalls || session.toolCalls.length === 0) ? (
            <p className="py-8 text-center text-muted-foreground">{t('detail.noToolCalls')}</p>
          ) : (
            <div className="space-y-2">
              {session.toolCalls.map((tc, i) => (
                <ToolCallCard key={tc.id || i} toolCall={tc} />
              ))}
            </div>
          )}
        </TabsContent>

        {/* Skills tab */}
        <TabsContent value="skills">
          {(!session.invokedSkills || session.invokedSkills.length === 0) ? (
            <p className="py-8 text-center text-muted-foreground">{t('detail.noSkills')}</p>
          ) : (
            <Card>
              <CardContent className="pt-4">
                <table className="w-full text-sm">
                  <thead>
                    <tr className="border-b text-left text-muted-foreground">
                      <th className="pb-2 pr-4">{t('detail.skill')}</th>
                      <th className="pb-2">{t('detail.readCount')}</th>
                    </tr>
                  </thead>
                  <tbody>
                    {session.invokedSkills.map((sk) => (
                      <tr key={sk.name} className="border-b">
                        <td className="py-2 pr-4 font-mono text-xs">{sk.name}</td>
                        <td className="py-2">{sk.readCount}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </CardContent>
            </Card>
          )}
        </TabsContent>

        {/* Archives tab */}
        <TabsContent value="archives">
          {(!session.archives || session.archives.length === 0) ? (
            <p className="py-8 text-center text-muted-foreground">{t('detail.noArchives')}</p>
          ) : (
            <Card>
              <CardContent className="pt-4">
                <table className="w-full text-sm">
                  <thead>
                    <tr className="border-b text-left text-muted-foreground">
                      <th className="pb-2 pr-4">{t('detail.resetTimestamp')}</th>
                      <th className="pb-2 pr-4">{t('detail.totalTokens')}</th>
                      <th className="pb-2 pr-4">{t('detail.inputTokens')}</th>
                      <th className="pb-2 pr-4">{t('detail.outputTokens')}</th>
                      <th className="pb-2"></th>
                    </tr>
                  </thead>
                  <tbody>
                    {session.archives.map((a, i) => (
                      <tr key={i} className="border-b">
                        <td className="py-2 pr-4 font-mono text-xs">{a.ResetTimestamp}</td>
                        <td className="py-2 pr-4">{formatNumber(a.TotalTokens)}</td>
                        <td className="py-2 pr-4">{formatNumber(a.InputTokens)}</td>
                        <td className="py-2 pr-4">{formatNumber(a.OutputTokens)}</td>
                        <td className="py-2">
                          <button
                            className="text-xs text-primary hover:underline"
                            onClick={() => setSearchParams({ resetTimestamp: a.ResetTimestamp })}
                          >
                            {t('detail.view')}
                          </button>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </CardContent>
            </Card>
          )}
        </TabsContent>
      </Tabs>
    </div>
  )
}

function MessageBubble({ message }: { message: Message }) {
  const { t } = useI18n()
  const isUser = message.role === 'user'
  const isAssistant = message.role === 'assistant'
  const isSystem = message.role === 'system'
  const hasToolCalls = message.toolCalls && message.toolCalls.length > 0

  const roleBadgeVariant = isUser ? 'default' : isAssistant ? 'default' : 'secondary'
  const roleBadgeClass = isUser
    ? 'bg-blue-100 text-blue-700 hover:bg-blue-100'
    : isAssistant
      ? 'bg-green-100 text-green-700 hover:bg-green-100'
      : 'bg-gray-100 text-gray-700 hover:bg-gray-100'
  const roleBadgeLabel = isUser ? t('detail.user') : isAssistant ? t('detail.assistant') : t('detail.system')

  const kindBadgeMap: Record<string, string> = {
    heartbeat: 'border-orange-300 text-orange-600',
    cron: 'border-purple-300 text-purple-600',
    boot: 'border-yellow-300 text-yellow-600',
    greeting: 'border-gray-300 text-gray-600',
  }

  return (
    <div className="flex gap-3">
      <div className={`flex size-8 shrink-0 items-center justify-center rounded-full ${
        isUser ? 'bg-primary text-primary-foreground' : isSystem ? 'bg-gray-200 text-gray-600' : 'bg-muted text-muted-foreground'
      }`}>
        {isUser ? <User className="size-4" /> : <Bot className="size-4" />}
      </div>

      <div className="min-w-0 flex-1 space-y-2">
        <div className="flex items-center gap-2 flex-wrap">
          <span className="text-sm font-medium">
            {isUser
              ? (message.senderLabel || message.sender || 'User')
              : isAssistant ? 'Assistant' : message.role}
          </span>
          <Badge className={`text-xs ${roleBadgeClass}`} variant={roleBadgeVariant}>
            {roleBadgeLabel}
          </Badge>
          {message.messageKind && kindBadgeMap[message.messageKind] && (
            <Badge variant="outline" className={`text-xs ${kindBadgeMap[message.messageKind]}`}>
              {message.messageKind}
            </Badge>
          )}
          <span className="text-xs text-muted-foreground">
            {formatTimestampFull(message.timestamp)}
          </span>
          {message.usage && (
            <span className="text-xs text-muted-foreground">
              {formatNumber(message.usage.totalTokens)} tokens
              {message.usage.cost?.total ? ` / ${formatCost(message.usage.cost.total)}` : ''}
            </span>
          )}
        </div>

        {message.content && (
          <div className={`rounded-lg px-4 py-3 text-sm ${
            isUser
              ? 'bg-primary/5 ring-1 ring-primary/10'
              : 'bg-muted/50 ring-1 ring-border'
          }`}>
            <div className="whitespace-pre-wrap break-words">{message.content}</div>
          </div>
        )}

        {hasToolCalls && (
          <div className="space-y-2">
            {message.toolCalls!.map((tc) => (
              <ToolCallCard key={tc.id} toolCall={tc} />
            ))}
          </div>
        )}
      </div>
    </div>
  )
}

function ToolCallCard({ toolCall }: { toolCall: ToolCall }) {
  const { t } = useI18n()
  const [expanded, setExpanded] = useState(false)

  return (
    <div className={`rounded-lg ring-1 ${
      toolCall.isError ? 'bg-destructive/5 ring-destructive/20' : 'bg-muted/30 ring-border'
    }`}>
      <button
        onClick={() => setExpanded(!expanded)}
        className="flex w-full items-center gap-2 px-3 py-2 text-left text-sm hover:bg-muted/50"
      >
        {expanded ? <ChevronDown className="size-3.5" /> : <ChevronRight className="size-3.5" />}
        <span className="font-mono text-xs font-medium">{toolCall.name}</span>
        {toolCall.isError && (
          <AlertCircle className="size-3.5 text-destructive" />
        )}
        {toolCall.durationMs > 0 && (
          <span className="text-xs text-muted-foreground">{(toolCall.durationMs / 1000).toFixed(1)}s</span>
        )}
        <Badge variant={toolCall.isError ? 'destructive' : 'secondary'} className="ml-auto text-xs">
          {toolCall.isError ? 'error' : 'ok'}
        </Badge>
      </button>
      {expanded && (
        <div className="space-y-2 border-t px-3 py-2">
          <div>
            <div className="mb-1 text-xs font-medium text-muted-foreground">{t('detail.input')}</div>
            <pre className="overflow-x-auto rounded bg-muted/50 p-2 font-mono text-xs">
              {JSON.stringify(toolCall.input, null, 2)}
            </pre>
          </div>
          <div>
            <div className="mb-1 text-xs font-medium text-muted-foreground">{t('detail.result')}</div>
            <pre className={`overflow-x-auto rounded p-2 font-mono text-xs ${
              toolCall.isError ? 'bg-destructive/10 text-destructive' : 'bg-muted/50'
            }`}>
              {toolCall.result}
            </pre>
          </div>
        </div>
      )}
    </div>
  )
}
