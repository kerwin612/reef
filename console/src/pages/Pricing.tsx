import { useEffect, useState } from 'react'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Loader2, Search, RotateCcw, Pencil, Trash2, Plus, Check, X } from 'lucide-react'
import { Skeleton } from '@/components/ui/skeleton'
import { api } from '../api'
import type { PricingModel } from '../api'
import { useI18n } from '@/lib/i18n'

export function Pricing() {
  const { t } = useI18n()
  const [models, setModels] = useState<Record<string, PricingModel>>({})
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [search, setSearch] = useState('')
  const [resetting, setResetting] = useState(false)

  // Inline editing state
  const [editingName, setEditingName] = useState<string | null>(null)
  const [editForm, setEditForm] = useState<PricingModel>({ input: 0, output: 0 })

  // Add new model state
  const [showAdd, setShowAdd] = useState(false)
  const [newName, setNewName] = useState('')
  const [newForm, setNewForm] = useState<PricingModel>({ input: 0, output: 0, cacheRead: 0, cacheWrite: 0 })

  const load = () => {
    setLoading(true)
    api
      .pricing()
      .then((data) => {
        setModels(data.models || {})
        setError(null)
        setLoading(false)
      })
      .catch((err) => {
        setError(err.message)
        setLoading(false)
      })
  }

  useEffect(() => {
    load()
  }, [])

  const handleReset = async () => {
    if (!confirm(t('pricing.resetConfirm'))) return
    setResetting(true)
    try {
      await api.resetPricing()
      setEditingName(null)
      load()
    } catch (err) {
      setError(err instanceof Error ? err.message : t('common.error'))
    } finally {
      setResetting(false)
    }
  }

  const startEdit = (name: string, pricing: PricingModel) => {
    setEditingName(name)
    setEditForm({
      input: pricing.input ?? 0,
      output: pricing.output ?? 0,
      cacheRead: pricing.cacheRead ?? 0,
      cacheWrite: pricing.cacheWrite ?? 0,
    })
  }

  const cancelEdit = () => {
    setEditingName(null)
  }

  const saveEdit = async () => {
    if (!editingName) return
    try {
      await api.setModelPrice(editingName, editForm)
      setEditingName(null)
      load()
    } catch (err) {
      setError(err instanceof Error ? err.message : t('common.error'))
    }
  }

  const handleDelete = async (name: string) => {
    if (!confirm(t('pricing.deleteConfirm'))) return
    try {
      await api.deleteModelPrice(name)
      load()
    } catch (err) {
      setError(err instanceof Error ? err.message : t('common.error'))
    }
  }

  const handleAdd = async () => {
    if (!newName.trim()) return
    try {
      await api.setModelPrice(newName.trim(), newForm)
      setNewName('')
      setNewForm({ input: 0, output: 0, cacheRead: 0, cacheWrite: 0 })
      setShowAdd(false)
      load()
    } catch (err) {
      setError(err instanceof Error ? err.message : t('common.error'))
    }
  }

  const entries = Object.entries(models)
    .filter(([name]) => !search || name.toLowerCase().includes(search.toLowerCase()))
    .sort(([a], [b]) => a.localeCompare(b))

  if (loading) {
    return (
      <div className="space-y-6">
        <div className="flex items-center justify-between">
          <Skeleton className="h-8 w-40" />
          <div className="flex gap-2">
            <Skeleton className="h-8 w-28 rounded-md" />
            <Skeleton className="h-8 w-32 rounded-md" />
          </div>
        </div>
        <Skeleton className="h-9 w-64 rounded-md" />
        <div className="rounded-lg border p-4 space-y-3">
          <Skeleton className="h-4 w-28" />
          {[...Array(8)].map((_, i) => (
            <div key={i} className="flex items-center gap-4">
              <Skeleton className="h-4 w-40" />
              <Skeleton className="h-4 w-16" />
              <Skeleton className="h-4 w-16" />
              <Skeleton className="h-4 w-16" />
              <Skeleton className="h-4 w-16" />
              <Skeleton className="h-4 w-12" />
            </div>
          ))}
        </div>
      </div>
    )
  }

  if (error) {
    return (
      <div className="py-12 text-center text-destructive">
        {t('pricing.loadError')}: {error}
      </div>
    )
  }

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <h2 className="text-2xl font-bold">{t('pricing.title')}</h2>
        <div className="flex gap-2">
          <Button variant="outline" size="sm" onClick={() => setShowAdd(!showAdd)}>
            <Plus className="size-4" />
            {t('pricing.addModel')}
          </Button>
          <Button variant="outline" size="sm" onClick={handleReset} disabled={resetting}>
            {resetting ? <Loader2 className="size-4 animate-spin" /> : <RotateCcw className="size-4" />}
            {t('pricing.resetDefaults')}
          </Button>
        </div>
      </div>

      {/* Add new model form */}
      {showAdd && (
        <Card>
          <CardContent className="pt-6">
            <div className="flex items-end gap-3">
              <div className="flex-1">
                <label className="mb-1 block text-xs text-muted-foreground">{t('pricing.modelName')}</label>
                <Input
                  placeholder={t('pricing.addPlaceholder')}
                  value={newName}
                  onChange={(e) => setNewName(e.target.value)}
                />
              </div>
              <div>
                <label className="mb-1 block text-xs text-muted-foreground">{t('pricing.inputRate')}</label>
                <Input
                  type="number"
                  step="0.01"
                  min="0"
                  className="w-28"
                  value={newForm.input}
                  onChange={(e) => setNewForm({ ...newForm, input: parseFloat(e.target.value) || 0 })}
                />
              </div>
              <div>
                <label className="mb-1 block text-xs text-muted-foreground">{t('pricing.outputRate')}</label>
                <Input
                  type="number"
                  step="0.01"
                  min="0"
                  className="w-28"
                  value={newForm.output}
                  onChange={(e) => setNewForm({ ...newForm, output: parseFloat(e.target.value) || 0 })}
                />
              </div>
              <div>
                <label className="mb-1 block text-xs text-muted-foreground">{t('pricing.cacheRead')}</label>
                <Input
                  type="number"
                  step="0.01"
                  min="0"
                  className="w-28"
                  value={newForm.cacheRead ?? 0}
                  onChange={(e) => setNewForm({ ...newForm, cacheRead: parseFloat(e.target.value) || 0 })}
                />
              </div>
              <div>
                <label className="mb-1 block text-xs text-muted-foreground">{t('pricing.cacheWrite')}</label>
                <Input
                  type="number"
                  step="0.01"
                  min="0"
                  className="w-28"
                  value={newForm.cacheWrite ?? 0}
                  onChange={(e) => setNewForm({ ...newForm, cacheWrite: parseFloat(e.target.value) || 0 })}
                />
              </div>
              <Button size="sm" onClick={handleAdd} disabled={!newName.trim()}>
                <Plus className="size-4" />
                {t('pricing.add')}
              </Button>
              <Button variant="ghost" size="sm" onClick={() => setShowAdd(false)}>
                <X className="size-4" />
              </Button>
            </div>
          </CardContent>
        </Card>
      )}

      {/* Search */}
      <div className="relative max-w-sm">
        <Search className="absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
        <Input
          placeholder={t('pricing.search')}
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          className="pl-9"
        />
      </div>

      <Card>
        <CardHeader>
          <CardTitle className="text-sm">
            {t('pricing.models').replace('{n}', String(entries.length))}
          </CardTitle>
        </CardHeader>
        <CardContent>
          {entries.length === 0 ? (
            <p className="py-8 text-center text-muted-foreground">
              {search ? t('pricing.noMatch') : t('pricing.noModels')}
            </p>
          ) : (
            <div className="overflow-x-auto">
              <table className="w-full text-sm">
                <thead>
                  <tr className="border-b text-left text-muted-foreground">
                    <th className="pb-2 pr-4">{t('pricing.model')}</th>
                    <th className="pb-2 pr-4">{t('pricing.inputRate')}</th>
                    <th className="pb-2 pr-4">{t('pricing.outputRate')}</th>
                    <th className="pb-2 pr-4">{t('pricing.cacheRead')}</th>
                    <th className="pb-2 pr-4">{t('pricing.cacheWrite')}</th>
                    <th className="pb-2">{t('pricing.actions')}</th>
                  </tr>
                </thead>
                <tbody>
                  {entries.map(([name, pricing]) => (
                    <tr key={name} className="border-b">
                      <td className="py-2 pr-4 font-mono text-xs font-medium">{name}</td>
                      {editingName === name ? (
                        <>
                          <td className="py-2 pr-4">
                            <Input
                              type="number"
                              step="0.01"
                              min="0"
                              className="h-7 w-24 text-xs"
                              value={editForm.input}
                              onChange={(e) => setEditForm({ ...editForm, input: parseFloat(e.target.value) || 0 })}
                            />
                          </td>
                          <td className="py-2 pr-4">
                            <Input
                              type="number"
                              step="0.01"
                              min="0"
                              className="h-7 w-24 text-xs"
                              value={editForm.output}
                              onChange={(e) => setEditForm({ ...editForm, output: parseFloat(e.target.value) || 0 })}
                            />
                          </td>
                          <td className="py-2 pr-4">
                            <Input
                              type="number"
                              step="0.01"
                              min="0"
                              className="h-7 w-24 text-xs"
                              value={editForm.cacheRead ?? 0}
                              onChange={(e) => setEditForm({ ...editForm, cacheRead: parseFloat(e.target.value) || 0 })}
                            />
                          </td>
                          <td className="py-2 pr-4">
                            <Input
                              type="number"
                              step="0.01"
                              min="0"
                              className="h-7 w-24 text-xs"
                              value={editForm.cacheWrite ?? 0}
                              onChange={(e) => setEditForm({ ...editForm, cacheWrite: parseFloat(e.target.value) || 0 })}
                            />
                          </td>
                          <td className="py-2">
                            <div className="flex gap-1">
                              <Button variant="ghost" size="sm" className="h-7 w-7 p-0" onClick={saveEdit}>
                                <Check className="size-3.5 text-green-600" />
                              </Button>
                              <Button variant="ghost" size="sm" className="h-7 w-7 p-0" onClick={cancelEdit}>
                                <X className="size-3.5 text-muted-foreground" />
                              </Button>
                            </div>
                          </td>
                        </>
                      ) : (
                        <>
                          <td className="py-2 pr-4">${pricing.input?.toFixed(2) ?? '-'}</td>
                          <td className="py-2 pr-4">${pricing.output?.toFixed(2) ?? '-'}</td>
                          <td className="py-2 pr-4">
                            {pricing.cacheRead != null ? `$${pricing.cacheRead.toFixed(2)}` : '-'}
                          </td>
                          <td className="py-2 pr-4">
                            {pricing.cacheWrite != null ? `$${pricing.cacheWrite.toFixed(2)}` : '-'}
                          </td>
                          <td className="py-2">
                            <div className="flex gap-1">
                              <Button
                                variant="ghost"
                                size="sm"
                                className="h-7 w-7 p-0"
                                onClick={() => startEdit(name, pricing)}
                              >
                                <Pencil className="size-3.5" />
                              </Button>
                              <Button
                                variant="ghost"
                                size="sm"
                                className="h-7 w-7 p-0"
                                onClick={() => handleDelete(name)}
                              >
                                <Trash2 className="size-3.5 text-destructive" />
                              </Button>
                            </div>
                          </td>
                        </>
                      )}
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
