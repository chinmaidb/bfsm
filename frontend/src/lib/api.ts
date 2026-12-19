export type Session = {
  accessToken: string
  userId: string
  username: string
  accountType: 'company' | 'promoter' | 'member'
  permissions: string[]
  isSuperAdmin: boolean
}

export const API_BASE = (import.meta.env.VITE_API_BASE_URL || '/api/v1').replace(/\/$/, '')
const SESSION_KEY = 'schemeapp.session'

export function getSession(): Session | null {
  try {
    const value = localStorage.getItem(SESSION_KEY)
    if (!value) return null
    const parsed = JSON.parse(value) as Partial<Session> & { role?: string }
    const accountType = parsed.accountType || (parsed.role === 'admin' || parsed.role === 'staff' ? 'company' : parsed.role)
    if (accountType !== 'company' && accountType !== 'promoter' && accountType !== 'member') return null
    return { ...parsed, accountType, permissions: parsed.permissions || [], isSuperAdmin: Boolean(parsed.isSuperAdmin) } as Session
  } catch {
    return null
  }
}

export function saveSession(session: Session | null) {
  if (session) localStorage.setItem(SESSION_KEY, JSON.stringify(session))
  else localStorage.removeItem(SESSION_KEY)
}

export function hasPermission(permission: string): boolean {
  const session = getSession()
  return Boolean(session?.isSuperAdmin || session?.permissions?.includes(permission))
}

async function request(path: string, init: RequestInit = {}): Promise<Response> {
  const session = getSession()
  const headers = new Headers(init.headers)
  if (init.body && !(init.body instanceof FormData) && !headers.has('Content-Type')) headers.set('Content-Type', 'application/json')
  if (session?.accessToken) headers.set('Authorization', `Bearer ${session.accessToken}`)
  const response = await fetch(`${API_BASE}${path}`, { ...init, headers, credentials: 'include' })
  if (response.status === 401) {
    saveSession(null)
    window.dispatchEvent(new Event('schemeapp:unauthorized'))
  }
  if (!response.ok) {
    const body = await response.json().catch(() => ({})) as { message?: string }
    throw new Error(body.message || `Request failed (${response.status})`)
  }
  return response
}

export async function api<T>(path: string, init: RequestInit = {}): Promise<T> {
  const response = await request(path, init)
  if (response.status === 204) return undefined as T
  return response.json() as Promise<T>
}

export async function apiBlob(path: string, init: RequestInit = {}): Promise<{ blob: Blob; filename?: string }> {
  const response = await request(path, init)
  const disposition = response.headers.get('Content-Disposition') || ''
  const match = /filename="?([^";]+)"?/i.exec(disposition)
  return { blob: await response.blob(), filename: match?.[1] }
}

export async function login(username: string, password: string): Promise<Session> {
  const result = await api<{ userId: string; username: string; accountType: Session['accountType']; permissions: string[]; isSuperAdmin: boolean; accessToken: string }>(
    '/auth/login', { method: 'POST', body: JSON.stringify({ username, password }) },
  )
  const session: Session = result
  saveSession(session)
  return session
}

export async function registerCustomer(payload: {
  name: string
  phone: string
  email: string
  username: string
  password: string
}): Promise<Session> {
  const result = await api<{ userId: string; username: string; accountType: Session['accountType']; permissions: string[]; isSuperAdmin: boolean; accessToken: string }>(
    '/auth/register', { method: 'POST', body: JSON.stringify(payload) },
  )
  const session: Session = result
  saveSession(session)
  return session
}
