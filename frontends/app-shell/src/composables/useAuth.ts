import type { User } from 'oidc-client-ts'
import { computed, readonly, reactive } from 'vue'
import {
  completeLoginRedirect,
  fetchUserInfo,
  getCurrentUser,
  isOidcConfigured,
  loginWithRedirect,
  logoutWithRedirect,
} from '@/auth/oidc'

type AuthState = {
  isLoading: boolean
  isAuthenticated: boolean
  user: User | null
  userInfoName: string | null
  userInfoEmail: string | null
  error: string | null
}

const state = reactive<AuthState>({
  isLoading: false,
  isAuthenticated: false,
  user: null,
  userInfoName: null,
  userInfoEmail: null,
  error: null,
})

function setUser(user: User | null) {
  state.user = user
  state.isAuthenticated = Boolean(user && !user.expired)
}

function currentReturnPath() {
  return `${window.location.pathname}${window.location.search}${window.location.hash}`
}

function toMessage(error: unknown) {
  return error instanceof Error ? error.message : 'Authentication failed'
}

async function enrichFromUserInfo(user: User | null) {
  if (!user?.access_token) {
    state.userInfoName = null
    state.userInfoEmail = null
    return
  }

  try {
    const info = await fetchUserInfo(user.access_token)
    const givenName = typeof info.given_name === 'string' ? info.given_name.trim() : ''
    const preferredUsername = typeof info.preferred_username === 'string' ? info.preferred_username.trim() : ''
    const name = typeof info.name === 'string' ? info.name.trim() : ''
    const email = typeof info.email === 'string' ? info.email.trim() : ''
    state.userInfoName = givenName || preferredUsername || name || email || null
    state.userInfoEmail = email || null
  } catch {
    state.userInfoName = null
    state.userInfoEmail = null
  }
}

async function initialize() {
  state.isLoading = true
  try {
    const user = await getCurrentUser()
    setUser(user)
    await enrichFromUserInfo(user)
    state.error = null
  } catch (error) {
    state.error = toMessage(error)
    setUser(null)
    state.userInfoName = null
    state.userInfoEmail = null
  } finally {
    state.isLoading = false
  }
}

async function login() {
  state.error = null
  await loginWithRedirect(currentReturnPath())
}

async function completeLogin() {
  state.error = null
  const user = await completeLoginRedirect()
  setUser(user)
  await enrichFromUserInfo(user)

  const maybeState = user.state as { returnTo?: unknown } | undefined
  return typeof maybeState?.returnTo === 'string' && maybeState.returnTo.length > 0
    ? maybeState.returnTo
    : '/listings'
}

async function logout() {
  state.error = null
  await logoutWithRedirect()
}

const displayName = computed(() => {
  if (!state.user) return 'Guest'
  if (state.userInfoName) return state.userInfoName

  const profile = state.user.profile
  if (typeof profile.given_name === 'string' && profile.given_name.trim().length > 0) {
    return profile.given_name.trim()
  }
  if (typeof profile.preferred_username === 'string' && profile.preferred_username.length > 0) {
    return profile.preferred_username
  }
  if (typeof profile.name === 'string' && profile.name.length > 0) {
    return profile.name
  }
  const givenName = typeof profile.given_name === 'string' ? profile.given_name.trim() : ''
  const familyName = typeof profile.family_name === 'string' ? profile.family_name.trim() : ''
  const fullName = `${givenName} ${familyName}`.trim()
  if (fullName.length > 0) {
    return fullName
  }
  if (typeof profile.email === 'string' && profile.email.length > 0) {
    return profile.email
  }
  return 'Account'
})

const initials = computed(() => displayName.value.trim().charAt(0).toUpperCase() || 'U')

const email = computed(() => {
  if (state.userInfoEmail && state.userInfoEmail.length > 0) return state.userInfoEmail
  const profileEmail = state.user?.profile.email
  return typeof profileEmail === 'string' && profileEmail.length > 0 ? profileEmail : null
})

export function useAuth() {
  return {
    state: readonly(state),
    isConfigured: isOidcConfigured,
    displayName,
    email,
    initials,
    initialize,
    login,
    completeLogin,
    logout,
  }
}

