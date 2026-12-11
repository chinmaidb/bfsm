import { useEffect, useMemo, useState } from 'react'
import { ArrowDownToLine } from 'lucide-react'
import { Button } from './components/ui/button'
import { Select } from './components/ui/select'
import { api } from './lib/api'

type Row = Record<string, unknown>
type Translation = { key: string; english: string; kannada: string }
const englishFallback: Record<string, string> = {
  'document.receipt': 'RECEIPT', 'document.paymentVoucher': 'PAYMENT VOUCHER', 'document.recordTitle': 'Payment and contribution record', 'document.retain': 'Please retain this document for your records', 'document.receiptStatement': 'This receipt confirms the contribution recorded in the scheme ledger.', 'document.paymentStatement': 'This document records an immutable financial ledger entry.', 'description.schemeContribution': 'Scheme contribution', 'description.receiptFrom': 'Receipt from', 'description.paymentTo': 'Payment to',
  'field.receiptNumber': 'Receipt No.', 'field.voucherNumber': 'Voucher No.', 'field.datePaid': 'Date paid', 'field.member': 'Member', 'field.customer': 'Customer', 'field.supplier': 'Supplier', 'field.contact': 'Contact', 'field.memberNumber': 'Member No.', 'field.collectedBy': 'Collected by', 'field.scheme': 'Scheme', 'field.paymentFrequency': 'Payment frequency', 'field.schemePeriod': 'Scheme period', 'field.serial': 'Sr.', 'field.description': 'Description', 'field.quantity': 'Qty', 'field.unitPrice': 'Unit Price', 'field.amount': 'Amount', 'field.totalPaid': 'Total paid', 'field.totalReceived': 'Total received', 'field.paymentMode': 'Payment mode', 'field.reference': 'Reference', 'field.notes': 'Notes', 'field.phone': 'Phone', 'field.email': 'Email', 'field.gstin': 'GSTIN', 'field.pan': 'PAN', 'field.cin': 'CIN', 'field.authorizedSignatory': 'Authorized Signatory', 'field.developedBy': 'Developed by', 'field.with': 'With', 'field.customFooter': '',
  'payment.cash': 'Cash', 'payment.upi': 'UPI', 'payment.bankTransfer': 'Bank transfer', 'payment.card': 'Card', 'payment.cheque': 'Cheque', 'payment.other': 'Other', 'frequency.daily': 'Daily', 'frequency.weekly': 'Weekly', 'frequency.biweekly': 'Every two weeks', 'frequency.monthly': 'Monthly', 'frequency.quarterly': 'Quarterly',
}
const safe = (value: unknown) => value == null || value === '' ? '—' : String(value)
const dateText = (value: unknown, locale: string) => {
  if (!value) return '—'
  const date = new Date(String(value))
  return Number.isNaN(date.getTime()) ? String(value) : new Intl.DateTimeFormat(locale, { dateStyle: 'medium', timeZone: 'Asia/Kolkata' }).format(date)
}
const dateTimeText = (value: unknown, locale: string) => {
  if (!value) return '—'
  const date = new Date(String(value))
  return Number.isNaN(date.getTime()) ? String(value) : new Intl.DateTimeFormat(locale, { dateStyle: 'medium', timeStyle: 'short', timeZone: 'Asia/Kolkata' }).format(date)
}
const money = (minor: unknown, currency: string, locale: string) => new Intl.NumberFormat(locale, { style: 'currency', currency, minimumFractionDigits: 2 }).format(Number(minor || 0) / 100)

export function ReceiptPage({ accountType }: { accountType: string }) {
  const params = new URLSearchParams(window.location.search)
  const id = params.get('id') || ''
  const financial = params.get('kind') === 'financial'
  const [language, setLanguage] = useState<'en' | 'kn'>(params.get('lang') === 'kn' ? 'kn' : 'en')
  const [data, setData] = useState<Row | null>(null)
  const [firm, setFirm] = useState<Row>({})
  const [translations, setTranslations] = useState<Translation[]>([])
  const [loading, setLoading] = useState(Boolean(id))
  const [error, setError] = useState('')

  useEffect(() => {
    let active = true
    const endpoint = financial ? `/financial-entries/${id}/receipt` : accountType === 'member' ? `/member/payments/${id}/receipt` : `/payments/${id}/receipt`
    Promise.all([
      api<Row>(endpoint), api<Row>('/firm-profile').catch(() => ({} as Row)), api<Translation[]>('/print-translations').catch(() => []),
    ]).then(([entry, profile, labels]) => { if (active) { setData(entry); setFirm(profile); setTranslations(labels) } })
      .catch(err => { if (active) setError(err instanceof Error ? err.message : 'Could not load receipt') })
      .finally(() => { if (active) setLoading(false) })
    return () => { active = false }
  }, [accountType, financial, id])

  const labels = useMemo(() => new Map(translations.map(item => [item.key, item])), [translations])
  const locale = language === 'kn' ? 'kn-IN' : 'en-IN'
  const t = (key: string) => {
    const item = labels.get(key)
    const english = item?.english ?? englishFallback[key] ?? key
    if (language === 'en') return english
    return item?.kannada.trim() ? item.kannada : english
  }
  useEffect(() => {
    document.documentElement.lang = language === 'kn' ? 'kn' : 'en'
    if (language === 'kn') void document.fonts?.ready
  }, [language])

  const supplierPayment = financial && data?.direction === 'payment'
  const partyLabel = supplierPayment ? t('field.supplier') : financial ? t('field.customer') : t('field.member')
  const partyName = financial ? data?.partyName : data?.memberName
  const recordNumber = financial ? data?.entryNumber : data?.receiptNumber
  const recordedAt = financial ? data?.occurredAt : data?.paidAt
  const amount = money(data?.amountMinor, String(data?.currency || 'INR'), locale)
  const rawDescription = typeof data?.description === 'string' ? data.description : ''
  const description = financial ? rawDescription || `${t(supplierPayment ? 'description.paymentTo' : 'description.receiptFrom')} ${safe(partyName)}` : `${t('description.schemeContribution')}${data?.schemeName ? ` — ${String(data.schemeName)}` : ''}`
  const reference = data?.reference == null ? '' : String(data.reference)
  const firmAddress = [firm.address, firm.city, firm.district, firm.state, firm.pinCode].filter(Boolean).map(String).join(', ')
  const methodKey = ({ cash: 'payment.cash', upi: 'payment.upi', bank_transfer: 'payment.bankTransfer', card: 'payment.card', cheque: 'payment.cheque' } as Record<string, string>)[String(data?.paymentMethod || '').toLowerCase()]
  const frequencyKey = ({ daily: 'frequency.daily', weekly: 'frequency.weekly', biweekly: 'frequency.biweekly', monthly: 'frequency.monthly', quarterly: 'frequency.quarterly' } as Record<string, string>)[String(data?.paymentFrequency || '').toLowerCase()]
  const customFooter = language === 'kn' ? t('field.customFooter') : ''

  async function print() {
    await document.fonts?.ready
    window.print()
  }

  return <main className={`receipt-page mx-auto min-h-screen max-w-225 bg-white px-5 py-8 text-slate-900 sm:px-10 print:min-h-0 print:max-w-none print:px-0 print:py-0 ${language === 'kn' ? 'font-kannada' : ''}`}>
    <div className="mb-8 flex flex-wrap items-center justify-between gap-3 border-b border-slate-200 pb-5 print:hidden"><a href="/" className="text-sm font-bold text-indigo-700">← {safe(firm.companyName)}</a><div className="flex items-center gap-2"><label className="sr-only" htmlFor="receipt-language">Print language</label><Select id="receipt-language" aria-label="Print language" value={language} onChange={event => setLanguage(event.target.value as 'en' | 'kn')}><option value="en">English</option><option value="kn">ಕನ್ನಡ</option></Select><Button onClick={() => void print()}><ArrowDownToLine size={15}/>{language === 'kn' ? 'ಮುದ್ರಿಸಿ / PDF ಉಳಿಸಿ' : 'Print / Save PDF'}</Button></div></div>
    {error && <p role="alert" className="mb-5 rounded-xl bg-rose-50 p-4 text-sm text-rose-700">{error}</p>}
    {!id ? <p className="text-sm text-rose-600">Entry ID is missing.</p> : loading ? <p className="py-16 text-center text-sm text-slate-500">Loading…</p> : !data ? <p className="text-sm text-slate-500">Entry not found.</p> : <article className="mx-auto max-w-195 bg-white px-2 py-4 sm:px-0 print:max-w-none print:px-0 print:py-0">
      <header className="mb-9 text-center"><div className="mx-auto mb-5 flex size-16 items-center justify-center rounded-2xl bg-slate-950 text-2xl font-black tracking-tight text-lime-400">BS</div><h1 className="text-2xl font-extrabold tracking-wide">{t(supplierPayment ? 'document.paymentVoucher' : 'document.receipt')}</h1><h2 className="mt-4 text-lg font-bold">{safe(firm.companyName || 'BIG DEAL VENTURES PRIVATE LIMITED')}</h2>{firmAddress && <p className="mt-1 text-sm text-slate-600">{firmAddress}</p>}{firm.phone && <p className="text-sm text-slate-600">{t('field.phone')}: {String(firm.phone)}</p>}{firm.email && <p className="text-sm text-slate-600">{t('field.email')}: {String(firm.email)}</p>}{firm.gstin && <p className="text-sm text-slate-600">{t('field.gstin')}: {String(firm.gstin)}</p>}{(firm.pan || firm.cin) && <p className="text-sm text-slate-600">{firm.pan && `${t('field.pan')}: ${String(firm.pan)}`}{firm.pan && firm.cin && ' · '}{firm.cin && `${t('field.cin')}: ${String(firm.cin)}`}</p>}<p className="mt-1 text-sm text-slate-600">{t('document.recordTitle')}</p><p className="text-sm text-slate-600">{t('document.retain')}</p></header>
      <div className="mb-6 grid gap-x-8 gap-y-2 text-sm sm:grid-cols-2"><p><strong>{t(supplierPayment ? 'field.voucherNumber' : 'field.receiptNumber')}:</strong> {safe(recordNumber)}</p><p><strong>{t('field.datePaid')}:</strong> {dateTimeText(recordedAt, locale)}</p><p><strong>{partyLabel}:</strong> {safe(partyName)}</p><p><strong>{t('field.contact')}:</strong> {safe(financial ? data.partyPhone : data.memberPhone)}</p>{!financial && <><p><strong>{t('field.memberNumber')}:</strong> {safe(data.memberNumber)}</p><p><strong>{t('field.collectedBy')}:</strong> {safe(data.promoterName)}</p><p><strong>{t('field.scheme')}:</strong> {safe(data.schemeName)}</p><p><strong>{t('field.paymentFrequency')}:</strong> {frequencyKey ? t(frequencyKey) : safe(data.paymentFrequency)}</p><p><strong>{t('field.schemePeriod')}:</strong> {dateText(data.startMonth, locale)} – {dateText(data.endsOn, locale)}</p></>}</div>
      <div className="overflow-x-auto"><table className="w-full border-collapse text-sm"><thead><tr className="bg-slate-100"><th className="w-12 border border-slate-500 px-2 py-2 text-left">{t('field.serial')}</th><th className="border border-slate-500 px-2 py-2 text-left">{t('field.description')}</th><th className="w-16 border border-slate-500 px-2 py-2 text-center">{t('field.quantity')}</th><th className="w-32 border border-slate-500 px-2 py-2 text-right">{t('field.unitPrice')}</th><th className="w-32 border border-slate-500 px-2 py-2 text-right">{t('field.amount')}</th></tr></thead><tbody><tr><td className="border border-slate-500 px-2 py-3">1</td><td className="border border-slate-500 px-2 py-3">{description}</td><td className="border border-slate-500 px-2 py-3 text-center">1</td><td className="border border-slate-500 px-2 py-3 text-right">{amount}</td><td className="border border-slate-500 px-2 py-3 text-right">{amount}</td></tr><tr className="font-bold"><td colSpan={4} className="border border-slate-500 px-2 py-2 text-right">{t(supplierPayment ? 'field.totalPaid' : 'field.totalReceived')}</td><td className="border border-slate-500 px-2 py-2 text-right">{amount}</td></tr></tbody></table></div>
      <div className="mt-6 space-y-1 text-sm italic"><p><strong>{t('field.paymentMode')}:</strong> {methodKey ? t(methodKey) : safe(data.paymentMethod)}</p>{reference && <p><strong>{t('field.reference')}:</strong> {reference}</p>}{financial && rawDescription && <p><strong>{t('field.notes')}:</strong> {rawDescription}</p>}</div>
      {customFooter && <p className="mt-6 text-sm italic">{customFooter}</p>}
      <footer className="mt-14 flex justify-end"><div className="min-w-56 text-center text-sm"><div className="mb-2 h-12 border-b border-slate-400"/><p className="font-semibold">{t('field.authorizedSignatory')}</p><p className="mt-1 text-slate-600">{safe(firm.companyName || 'BIG DEAL VENTURES PRIVATE LIMITED')}</p></div></footer>
      <p className="mt-8 text-xs text-slate-500">{t(supplierPayment ? 'document.paymentStatement' : 'document.receiptStatement')}</p><div className="mt-4 border-t border-slate-200 pt-3 text-center text-[10px] text-slate-500">{t('field.developedBy')} <a className="font-semibold text-indigo-700 underline" href="https://chinmaidb.github.io/portfolio-v1/">Chinmaidb</a><span className="mx-2">·</span>{t('field.with')} <a className="font-semibold text-indigo-700 underline" href="https://shreshtasmg.in">ShreshtaSMG</a></div>
    </article>}
  </main>
}
