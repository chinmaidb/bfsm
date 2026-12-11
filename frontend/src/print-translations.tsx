import { useEffect, useMemo, useState, type ChangeEvent } from 'react'
import { Check, RotateCcw, Save, Search } from 'lucide-react'
import { Button } from './components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from './components/ui/card'
import { Input } from './components/ui/input'
import { api } from './lib/api'

type Translation = { key: string; english: string; defaultKannada: string; kannada: string }

export function PrintTranslationsPage() {
  const [items, setItems] = useState<Translation[]>([])
  const [drafts, setDrafts] = useState<Record<string, string>>({})
  const [query, setQuery] = useState('')
  const [loading, setLoading] = useState(true)
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState('')
  const [message, setMessage] = useState('')

  async function load() {
    setLoading(true); setError('')
    try {
      const values = await api<Translation[]>('/print-translations')
      setItems(values); setDrafts(Object.fromEntries(values.map(item => [item.key, item.kannada])))
    } catch (err) { setError(err instanceof Error ? err.message : 'Could not load translations') }
    finally { setLoading(false) }
  }
  useEffect(() => { void load() }, [])

  const shown = useMemo(() => items.filter(item => `${item.key} ${item.english} ${drafts[item.key] || ''}`.toLowerCase().includes(query.toLowerCase())), [items, drafts, query])
  const dirty = items.some(item => (drafts[item.key] ?? item.kannada) !== item.kannada)
  function edit(key: string, event: ChangeEvent<HTMLTextAreaElement>) { setDrafts(current => ({ ...current, [key]: event.target.value })); setMessage('') }
  async function save(values = drafts) {
    setSaving(true); setError(''); setMessage('')
    try {
      const result = await api<Translation[]>('/print-translations', { method: 'PUT', body: JSON.stringify(items.map(item => ({ key: item.key, kannada: values[item.key] ?? item.kannada }))) })
      setItems(result); setDrafts(Object.fromEntries(result.map(item => [item.key, item.kannada]))); setMessage('Print translations saved and added to the audit trail.')
    } catch (err) { setError(err instanceof Error ? err.message : 'Could not save translations') }
    finally { setSaving(false) }
  }
  function restoreDefaults() {
    const values = Object.fromEntries(items.map(item => [item.key, item.defaultKannada]))
    setDrafts(values); void save(values)
  }

  return <div className="page-enter space-y-5">
    <div><p className="text-[10px] font-extrabold uppercase tracking-[.18em] text-indigo-600">Configuration</p><h1 className="mt-1 font-display text-2xl font-extrabold tracking-tight text-slate-950">Print translations</h1><p className="mt-1 max-w-3xl text-sm leading-6 text-slate-500">Customize the Kannada labels used on receipts and payment vouchers. Registered company details and user-entered descriptions remain exactly as recorded.</p></div>
    <Card><CardHeader className="flex-wrap items-center"><div><CardTitle>English and Kannada print text</CardTitle><p className="mt-1 text-xs text-slate-400">Leave a phrase blank to use its default Kannada wording. Changes are audited.</p></div><div className="flex flex-wrap gap-2"><Button variant="outline" disabled={loading || saving} onClick={restoreDefaults}><RotateCcw size={14}/>Restore defaults</Button><Button disabled={loading || saving || !dirty} onClick={() => void save()}><Save size={14}/>{saving ? 'Saving…' : 'Save changes'}</Button></div></CardHeader>
      <CardContent><div className="mb-4 flex flex-col justify-between gap-3 sm:flex-row sm:items-center"><label className="relative block w-full sm:max-w-sm"><Search size={15} className="absolute left-3 top-3 text-slate-400"/><Input value={query} onChange={event => setQuery(event.target.value)} className="pl-9" placeholder="Search labels" aria-label="Search labels"/></label>{message && <p role="status" className="flex items-center gap-1.5 text-xs font-medium text-emerald-700"><Check size={14}/>{message}</p>}</div>
        {error && <p role="alert" className="mb-4 rounded-xl border border-rose-200 bg-rose-50 p-3 text-sm text-rose-700">{error}</p>}
        {loading ? <p className="py-10 text-center text-sm text-slate-400">Loading print phrases…</p> : <div className="space-y-3">{shown.map(item => <div key={item.key} className="grid gap-3 rounded-xl border border-slate-100 p-4 lg:grid-cols-[minmax(0,1fr)_minmax(0,1fr)]"><div><p className="text-[10px] font-bold uppercase tracking-wide text-slate-400">{item.key}</p><p className="mt-1 text-sm font-semibold text-slate-800">{item.english}</p><p className="mt-1 text-xs text-slate-400">Default: {item.defaultKannada || 'Not shown unless customized'}</p></div><label className="text-xs font-semibold text-slate-600">Kannada text<textarea value={drafts[item.key] ?? ''} onChange={event => edit(item.key, event)} maxLength={500} rows={2} lang="kn" className="mt-1.5 min-h-16 w-full resize-y rounded-xl border border-slate-200 bg-white px-3 py-2 text-sm text-slate-900 outline-none focus:border-indigo-400 focus:ring-4 focus:ring-indigo-50" placeholder={item.defaultKannada || 'Optional footer note'}/><span className="mt-1 block text-right text-[10px] font-normal text-slate-400">{(drafts[item.key] || '').length}/500</span></label></div>)}{shown.length === 0 && <p className="py-10 text-center text-sm text-slate-400">No print phrases match this search.</p>}</div>}
      </CardContent>
    </Card>
  </div>
}
