import { useEffect, useState, useCallback } from 'react'
import { useLocation } from 'react-router-dom'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Badge } from '@/components/ui/badge'
import { Loader2, CheckCircle2, XCircle, Download, Trash2, Activity, AlertCircle } from 'lucide-react'
import { Skeleton } from '@/components/ui/skeleton'
import { api } from '../api'
import type { SetupStatus, EnhancementStatusResponse } from '../api'
import { useI18n } from '@/lib/i18n'

export function Settings() {
  const { t } = useI18n()
  const [status, setStatus] = useState<SetupStatus | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [gatewayUrl, setGatewayUrl] = useState('')
  const [gatewayToken, setGatewayToken] = useState('')
  const [gatewayPassword, setGatewayPassword] = useState('')
  const [stateDir, setStateDir] = useState('')
  const [accessMode, setAccessMode] = useState('none')
  const [accessToken, setAccessToken] = useState('')
  const [saving, setSaving] = useState(false)
  const [testing, setTesting] = useState(false)
  const [restarting, setRestarting] = useState(false)
  const [testResult, setTestResult] = useState<{ success: boolean; message?: string } | null>(null)
  const [saveMessage, setSaveMessage] = useState<string | null>(null)

  // Hash anchor scrolling — wait for loading to finish so DOM is rendered
  const location = useLocation()
  useEffect(() => {
    if (location.hash && !loading) {
      const id = location.hash.slice(1)
      // Retry a few times since the target card might render after state updates
      let attempts = 0
      const tryScroll = () => {
        const el = document.getElementById(id)
        if (el) {
          el.scrollIntoView({ behavior: 'smooth', block: 'start' })
        } else if (attempts < 5) {
          attempts++
          setTimeout(tryScroll, 200)
        }
      }
      setTimeout(tryScroll, 50)
    }
  }, [location.hash, loading])

  // Probe management state
  const [probeStatus, setProbeStatus] = useState<EnhancementStatusResponse | null>(null)
  const [probeActionLoading, setProbeActionLoading] = useState(false)
  const [probeActionError, setProbeActionError] = useState<string | null>(null)

  const fetchProbeStatus = useCallback(() => {
    api.enhancementStatus().then(setProbeStatus).catch(() => {})
  }, [])

  useEffect(() => {
    fetchProbeStatus()
  }, [fetchProbeStatus])

  const handleProbeInstall = async () => {
    setProbeActionLoading(true)
    setProbeActionError(null)
    try {
      // Artificial delay to make the process visible to the user
      await new Promise(resolve => setTimeout(resolve, 800))
      await api.enhancementInstall()
      fetchProbeStatus()
    } catch (err: any) {
      setProbeActionError(err?.message || 'Install failed')
    }
    setProbeActionLoading(false)
  }

  const handleProbeUninstall = async () => {
    setProbeActionLoading(true)
    setProbeActionError(null)
    try {
      await new Promise(resolve => setTimeout(resolve, 500))
      await api.enhancementUninstall()
      fetchProbeStatus()
    } catch (err: any) {
      setProbeActionError(err?.message || 'Uninstall failed')
    }
    setProbeActionLoading(false)
  }

  useEffect(() => {
    api
      .setupStatus()
      .then((data) => {
        setStatus(data)
        setGatewayUrl(data.config?.openclaw?.gateway?.url || '')
        setStateDir(data.config?.openclaw?.stateDir || '')
        setAccessMode(data.config?.accessMode || 'none')
        setLoading(false)
      })
      .catch((err) => {
        setError(err.message)
        setLoading(false)
      })
  }, [])

  const handleTestConnection = async () => {
    setTesting(true)
    setTestResult(null)
    try {
      const result = await api.testConnection()
      // Backend returns {connected, error}, map to {success, message}
      setTestResult({ success: result.connected, message: result.error })
    } catch (err) {
      setTestResult({ success: false, message: err instanceof Error ? err.message : t('settings.connectionFailed') })
    } finally {
      setTesting(false)
    }
  }

  const handleRestartGateway = async () => {
    setRestarting(true)
    try {
      const result = await api.restartGateway()
      if (result.status === 'not_supported') {
        setTestResult({ success: false, message: result.message || t('settings.restartNotSupported') })
      } else {
        setTestResult({ success: true, message: t('settings.restartSuccess') })
      }
    } catch (err) {
      setTestResult({ success: false, message: err instanceof Error ? err.message : t('common.error') })
    } finally {
      setRestarting(false)
    }
  }

  const handleGenerateToken = async () => {
    try {
      const result = await api.generateToken()
      setAccessToken(result.token)
    } catch (err) {
      setSaveMessage(err instanceof Error ? err.message : t('common.error'))
    }
  }

  const handleSave = async () => {
    setSaving(true)
    setSaveMessage(null)
    try {
      await api.configure({ gatewayUrl, gatewayToken, gatewayPassword, stateDir, accessMode, accessToken })
      setSaveMessage(t('settings.saved'))
      // Refresh status
      const data = await api.setupStatus()
      setStatus(data)
    } catch (err) {
      setSaveMessage(err instanceof Error ? err.message : t('common.error'))
    } finally {
      setSaving(false)
    }
  }

  if (loading) {
    return (
      <div className="space-y-6">
        <Skeleton className="h-8 w-32" />
        {[...Array(3)].map((_, i) => (
          <div key={i} className="rounded-lg border p-6 space-y-4">
            <div className="flex items-center justify-between">
              <Skeleton className="h-6 w-48" />
              <Skeleton className="h-5 w-20 rounded-full" />
            </div>
            <div className="space-y-3">
              <Skeleton className="h-4 w-24" />
              <Skeleton className="h-9 w-full rounded-md" />
            </div>
            <div className="space-y-3">
              <Skeleton className="h-4 w-32" />
              <Skeleton className="h-9 w-full rounded-md" />
            </div>
            <Skeleton className="h-9 w-20 rounded-md" />
          </div>
        ))}
      </div>
    )
  }

  if (error) {
    return (
      <div className="py-12 text-center text-destructive">
        {t('settings.loadError')}: {error}
      </div>
    )
  }

  return (
    <div className="space-y-6">
      <h2 className="text-2xl font-bold">{t('settings.title')}</h2>

      {/* Reef Service Configuration */}
      <Card>
        <CardHeader className="flex flex-row items-center justify-between">
          <CardTitle>{t('settings.reefConfig')}</CardTitle>
          <Badge variant={status?.isSetup ? 'default' : 'secondary'} className="text-xs">
            {status?.isSetup ? t('settings.configured') : t('settings.notConfigured')}
          </Badge>
        </CardHeader>
        <CardContent className="space-y-4">
          <div className="space-y-2">
            <Label htmlFor="state-dir">{t('settings.stateDir')}</Label>
            <Input
              id="state-dir"
              value={stateDir}
              onChange={(e) => setStateDir(e.target.value)}
              placeholder="~/.openclaw"
            />
          </div>

          <div className="space-y-2">
            <Label>{t('settings.accessMode')}</Label>
            <div className="flex gap-4">
              {([
                { value: 'none', label: t('settings.accessModeNone') },
                { value: 'token', label: t('settings.accessModeToken') },
                { value: 'local-only', label: t('settings.accessModeLocal') },
              ] as const).map((opt) => (
                <label key={opt.value} className="flex items-center gap-2 text-sm cursor-pointer">
                  <input
                    type="radio"
                    name="accessMode"
                    value={opt.value}
                    checked={accessMode === opt.value}
                    onChange={(e) => setAccessMode(e.target.value)}
                    className="accent-primary"
                  />
                  {opt.label}
                </label>
              ))}
            </div>
          </div>

          {accessMode === 'token' && (
            <div className="space-y-2">
              <Label htmlFor="access-token">{t('settings.accessToken')}</Label>
              <div className="flex gap-2">
                <Input
                  id="access-token"
                  value={accessToken}
                  onChange={(e) => setAccessToken(e.target.value)}
                  placeholder="Access Token"
                  className="flex-1"
                />
                <Button variant="outline" onClick={handleGenerateToken}>
                  {t('settings.generateToken')}
                </Button>
              </div>
            </div>
          )}

          <div className="flex items-center gap-3">
            <Button onClick={handleSave} disabled={saving}>
              {saving && <Loader2 className="size-4 animate-spin" />}
              {t('settings.save')}
            </Button>
            {saveMessage && (
              <span className="text-sm text-muted-foreground">{saveMessage}</span>
            )}
          </div>
        </CardContent>
      </Card>

      {/* OpenClaw Gateway Connection */}
      <Card>
        <CardHeader className="flex flex-row items-center justify-between">
          <CardTitle>{t('settings.gateway')}</CardTitle>
          <Badge variant={status?.gatewayConnected ? 'default' : 'destructive'} className="text-xs">
            {status?.gatewayConnected ? t('settings.connected') : t('settings.disconnected')}
          </Badge>
        </CardHeader>
        <CardContent className="space-y-4">
          <div className="space-y-2">
            <Label htmlFor="gateway-url">{t('settings.gatewayUrl')}</Label>
            <Input
              id="gateway-url"
              value={gatewayUrl}
              onChange={(e) => setGatewayUrl(e.target.value)}
              placeholder="http://localhost:18789"
            />
          </div>

          <div className="space-y-2">
            <Label htmlFor="gateway-token">{t('settings.gatewayToken')}</Label>
            <Input
              id="gateway-token"
              type="password"
              value={gatewayToken}
              onChange={(e) => setGatewayToken(e.target.value)}
              placeholder="Gateway Token"
            />
          </div>

          <div className="space-y-2">
            <Label htmlFor="gateway-password">{t('settings.gatewayPassword')}</Label>
            <Input
              id="gateway-password"
              type="password"
              value={gatewayPassword}
              onChange={(e) => setGatewayPassword(e.target.value)}
              placeholder="Gateway Password"
            />
          </div>

          <div className="flex gap-2">
            <Button variant="outline" onClick={handleTestConnection} disabled={testing}>
              {testing && <Loader2 className="size-4 animate-spin" />}
              {t('settings.testConnection')}
            </Button>
            <Button variant="outline" onClick={handleRestartGateway} disabled={restarting}>
              {restarting && <Loader2 className="size-4 animate-spin" />}
              {t('settings.restartGateway')}
            </Button>
          </div>

          {testResult && (
            <div className={`flex items-center gap-2 rounded-lg p-3 text-sm ${
              testResult.success
                ? 'bg-green-50 text-green-700 ring-1 ring-green-200 dark:bg-green-950/30 dark:text-green-400 dark:ring-green-800'
                : 'bg-red-50 text-red-700 ring-1 ring-red-200 dark:bg-red-950/30 dark:text-red-400 dark:ring-red-800'
            }`}>
              {testResult.success ? (
                <CheckCircle2 className="size-4" />
              ) : (
                <XCircle className="size-4" />
              )}
              {testResult.success ? t('settings.connected') : (testResult.message || t('settings.connectionFailed'))}
            </div>
          )}

          <div className="flex items-center gap-3">
            <Button onClick={handleSave} disabled={saving}>
              {saving && <Loader2 className="size-4 animate-spin" />}
              {t('settings.save')}
            </Button>
            {saveMessage && (
              <span className="text-sm text-muted-foreground">{saveMessage}</span>
            )}
          </div>
        </CardContent>
      </Card>

      {/* Probe Management */}
      <Card id="probe">
        <CardHeader>
          <CardTitle>{t('settings.probe')}</CardTitle>
        </CardHeader>
        <CardContent className="space-y-4">
          {/* Status indicators */}
          <div className="flex flex-wrap items-center gap-6">
            <div className="flex items-center gap-2">
              <span className="text-sm text-muted-foreground">{t('settings.probeInstalled')}:</span>
              <Badge variant={probeStatus?.installed ? 'default' : 'secondary'}>
                {probeStatus?.installed ? t('settings.probeInstalled') : t('settings.probeNotInstalled')}
              </Badge>
            </div>
            {probeStatus?.installed && probeStatus.ocStatus && (
              <div className="flex items-center gap-2">
                <span className="text-sm text-muted-foreground">OpenClaw:</span>
                <Badge variant={probeStatus.isLoaded ? 'default' : 'outline'}>
                  {probeStatus.ocStatus === 'loaded' ? 'Loaded' :
                   probeStatus.ocStatus === 'disabled' ? 'Disabled' :
                   probeStatus.ocStatus === 'not_recognized' ? 'Not Recognized' :
                   probeStatus.ocStatus === 'oc_not_found' ? 'OC CLI Not Found' :
                   probeStatus.ocStatus}
                </Badge>
              </div>
            )}
            <div className="flex items-center gap-2">
              <span className="text-sm text-muted-foreground">{t('settings.probeActive')}:</span>
              <Badge variant={probeStatus?.active ? 'default' : 'outline'}>
                {probeStatus?.active ? t('settings.probeActive') : t('settings.probeInactive')}
              </Badge>
            </div>
            <div className="flex items-center gap-2">
              <Activity className="size-4 text-muted-foreground" />
              <span className="text-sm">{t('settings.probeEventCount')}: {probeStatus?.eventCount ?? 0}</span>
            </div>
          </div>

          {(probeStatus?.ocError || probeStatus?.ocWarning) && (
            <div className="flex items-start gap-2 rounded bg-yellow-50 dark:bg-yellow-950/30 p-3 text-xs text-yellow-700 dark:text-yellow-400 ring-1 ring-yellow-200 dark:ring-yellow-800">
              <AlertCircle className="size-4 shrink-0" />
              <span>{probeStatus.ocError || probeStatus.ocWarning}</span>
            </div>
          )}

          {/* Description */}
          <div className="rounded-lg bg-muted/50 p-4">
            <p className="text-sm text-muted-foreground whitespace-pre-line">{t('settings.probeDesc')}</p>
          </div>

          {/* Action button */}
          <div className="flex items-center gap-3">
            {probeStatus?.installed ? (
              <Button variant="outline" onClick={handleProbeUninstall} disabled={probeActionLoading}>
                {probeActionLoading ? (
                  <Loader2 className="mr-2 size-4 animate-spin" />
                ) : (
                  <Trash2 className="mr-2 size-4" />
                )}
                {probeActionLoading ? t('settings.probeUninstalling') : t('settings.probeUninstall')}
              </Button>
            ) : (
              <Button onClick={handleProbeInstall} disabled={probeActionLoading}>
                {probeActionLoading ? (
                  <Loader2 className="mr-2 size-4 animate-spin" />
                ) : (
                  <Download className="mr-2 size-4" />
                )}
                {probeActionLoading ? t('settings.probeInstalling') : t('settings.probeInstall')}
              </Button>
            )}
            {probeActionError && (
              <div className="flex items-center gap-2 text-sm text-destructive">
                <XCircle className="size-4" />
                {probeActionError}
              </div>
            )}
          </div>
        </CardContent>
      </Card>
    </div>
  )
}
