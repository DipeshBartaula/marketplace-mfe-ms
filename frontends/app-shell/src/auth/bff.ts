export type AuthMeResponse = {
  isAuthenticated: boolean
  userId: string
  email?: string
  displayName?: string
  firstName?: string
  lastName?: string
  nickname?: string
  gender?: string
  language?: string
  scope?: string
}

type LogoutResponse = {
  status: string
  logoutUrl?: string
}

const bffBaseUrl = __APP_CONFIG__.BFF_BASE_URL.trim().replace(/\/$/, '')

function withBase(path: string) {
  if (bffBaseUrl.length === 0) return path
  return `${bffBaseUrl}${path}`
}

function toAbsoluteReturnTo(returnTo: string) {
  const next = returnTo.trim()
  if (next.length === 0) {
    return `${window.location.origin}/listings`
  }
  if (/^https?:\/\//i.test(next)) {
    return next
  }
  return `${window.location.origin}${next.startsWith('/') ? next : `/${next}`}`
}

export async function fetchMe(): Promise<AuthMeResponse | null> {
  const response = await fetch(withBase('/api/v1/account/me'), {
    method: 'GET',
    credentials: 'include',
  })

  if (response.status === 401) {
    return null
  }
  if (!response.ok) {
    throw new Error(`Failed to load user snapshot: ${response.status}`)
  }
  return (await response.json()) as AuthMeResponse
}

export function loginWithRedirect(returnTo: string) {
  const next = toAbsoluteReturnTo(returnTo)
  window.location.href = withBase(`/auth/login?returnTo=${encodeURIComponent(next)}`)
}

export async function logoutWithRedirect(csrfToken: string): Promise<LogoutResponse> {
  const response = await fetch(withBase('/auth/logout'), {
    method: 'POST',
    credentials: 'include',
    headers: {
      'X-CSRF-Token': csrfToken,
    },
  })

  if (!response.ok) {
    throw new Error(`Failed to logout: ${response.status}`)
  }

  return (await response.json()) as LogoutResponse
}

export function getCookieValue(name: string): string {
  const needle = `${name}=`
  const parts = document.cookie.split(';')
  for (const part of parts) {
    const normalized = part.trim()
    if (normalized.startsWith(needle)) {
      return decodeURIComponent(normalized.slice(needle.length))
    }
  }
  return ''
}
