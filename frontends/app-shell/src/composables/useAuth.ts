import type { User } from 'oidc-client-ts'
import { computed, readonly, reactive } from 'vue'
import {
  completeLoginRedirect,
  getCurrentUser,
  isOidcConfigured,
  loginWithRedirect,
  logoutWithRedirect,
} from '@/auth/oidc'

type AuthState = {
  isLoading: boolean
  isAuthenticated: boolean
  user: User | null
  error: string | null
}

const state = reactive<AuthState>({
  isLoading: false,
  isAuthenticated: false,
  user: null,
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

async function initialize() {
  state.isLoading = true
  try {
    const user = await getCurrentUser()
    setUser(user)
    state.error = null
  } catch (error) {
    state.error = toMessage(error)
    setUser(null)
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

  const profile = state.user.profile
  if (typeof profile.preferred_username === 'string' && profile.preferred_username.length > 0) {
    return profile.preferred_username
  }
  if (typeof profile.name === 'string' && profile.name.length > 0) {
    return profile.name
  }
  if (typeof profile.email === 'string' && profile.email.length > 0) {
    return profile.email
  }
  return 'Account'
})

const initials = computed(() => displayName.value.trim().charAt(0).toUpperCase() || 'U')

export function useAuth() {
  return {
    state: readonly(state),
    isConfigured: isOidcConfigured,
    displayName,
    initials,
    initialize,
    login,
    completeLogin,
    logout,
  }
}

