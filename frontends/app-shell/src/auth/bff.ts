export type AuthMeResponse = {
  isAuthenticated: boolean
  userId: string
  username?: string
  email?: string
  firstName?: string
  lastName?: string
  nickname?: string
  displayName?: string
  gender?: string
  language?: string
  scope?: string
  avatarUrl?: string
}

export type UpdateAccountRequest = {
  username: string
  firstName: string
  lastName: string
  nickname: string
  displayName: string
  gender: string
  language: string
}

/** ZITADEL Assets API limit for user avatar uploads (500 KiB). */
export const MAX_AVATAR_BYTES = 500 * 1024

export function avatarTooLargeMessage(): string {
  return 'Profile photo must be 500 KB or smaller.'
}

export function isAvatarTooLarge(file: File): boolean {
  return file.size > MAX_AVATAR_BYTES
}

function parseApiErrorMessage(raw: string): string {
  const trimmed = raw.trim()
  if (trimmed.length === 0) return trimmed
  try {
    const body = JSON.parse(trimmed) as { message?: string }
    if (body.message && body.message.trim().length > 0) {
      return body.message.trim()
    }
  } catch {
    // Response was plain text, not JSON.
  }
  return trimmed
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

export function normalizeAvatarPath(url?: string): string {
  const trimmed = url?.trim() ?? ''
  if (trimmed.length === 0) return ''
  return trimmed.split('?')[0]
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

export async function patchMe(payload: UpdateAccountRequest, csrfToken: string): Promise<AuthMeResponse> {
  const response = await fetch(withBase('/api/v1/account/me'), {
    method: 'PATCH',
    credentials: 'include',
    headers: {
      'Content-Type': 'application/json',
      'X-CSRF-Token': csrfToken,
    },
    body: JSON.stringify(payload),
  })

  if (!response.ok) {
    const message = await response.text()
    throw new Error(message || `Failed to update profile: ${response.status}`)
  }

  return (await response.json()) as AuthMeResponse
}

export async function uploadAvatar(file: File, csrfToken: string): Promise<AuthMeResponse> {
  if (isAvatarTooLarge(file)) {
    throw new Error(avatarTooLargeMessage())
  }

  const form = new FormData()
  form.append('file', file)

  const response = await fetch(withBase('/api/v1/account/me/avatar'), {
    method: 'PUT',
    credentials: 'include',
    headers: {
      'X-CSRF-Token': csrfToken,
    },
    body: form,
  })

  if (!response.ok) {
    const message = parseApiErrorMessage(await response.text())
    throw new Error(message || `Failed to upload profile photo: ${response.status}`)
  }

  return (await response.json()) as AuthMeResponse
}

export async function fetchAvatarBlobUrl(avatarPath: string): Promise<string | null> {
  const path = avatarPath.trim()
  if (path.length === 0) return null

  const response = await fetch(withBase(path), {
    method: 'GET',
    credentials: 'include',
  })

  if (response.status === 404) {
    return null
  }
  if (!response.ok) {
    throw new Error(`Failed to load profile photo: ${response.status}`)
  }

  const blob = await response.blob()
  return URL.createObjectURL(blob)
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
