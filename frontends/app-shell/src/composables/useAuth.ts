import { computed, readonly, reactive } from 'vue'
import { fetchMe, getCookieValue, loginWithRedirect, logoutWithRedirect, type AuthMeResponse } from '@/auth/bff'

type AuthState = {
  isLoading: boolean
  isAuthenticated: boolean
  user: AuthMeResponse | null
  error: string | null
}

const state = reactive<AuthState>({
  isLoading: false,
  isAuthenticated: false,
  user: null,
  error: null,
})
let initializePromise: Promise<void> | null = null

function setUser(user: AuthMeResponse | null) {
  state.user = user
  state.isAuthenticated = Boolean(user?.isAuthenticated)
}

function currentReturnPath() {
  return `${window.location.pathname}${window.location.search}${window.location.hash}`
}

function toMessage(error: unknown) {
  return error instanceof Error ? error.message : 'Authentication failed'
}

async function initialize() {
  if (initializePromise) return initializePromise

  initializePromise = (async () => {
    state.isLoading = true
    try {
      const user = await fetchMe()
      setUser(user)
      state.error = null
    } catch (error) {
      state.error = toMessage(error)
      setUser(null)
    } finally {
      state.isLoading = false
      initializePromise = null
    }
  })()

  return initializePromise
}

// Force re-fetch from BFF (use after profile updates)
async function refresh() {
  state.isLoading = true
  try {
    const user = await fetchMe()
    setUser(user)
    state.error = null
  } catch (error) {
    state.error = toMessage(error)
  } finally {
    state.isLoading = false
  }
}

async function login() {
  state.error = null
  loginWithRedirect(currentReturnPath())
}

async function logout() {
  state.error = null
  const csrf = getCookieValue('csrf')
  const response = await logoutWithRedirect(csrf)
  if (response.logoutUrl && response.logoutUrl.length > 0) {
    window.location.href = response.logoutUrl
    return
  }
  window.location.href = '/'
}

const displayName = computed(() => {
  if (!state.user) return 'Guest'
  if (state.user.displayName && state.user.displayName.length > 0) {
    return state.user.displayName
  }
  if (state.user.email && state.user.email.length > 0) {
    return state.user.email
  }
  return 'Account'
})

const email = computed(() => state.user?.email ?? '')
const firstName = computed(() => state.user?.firstName ?? '')
const lastName = computed(() => state.user?.lastName ?? '')
const nickname = computed(() => state.user?.nickname ?? '')
const gender = computed(() => state.user?.gender ?? '')
const language = computed(() => state.user?.language ?? '')
const initials = computed(() => {
  if (firstName.value && lastName.value) {
    return (firstName.value.charAt(0) + lastName.value.charAt(0)).toUpperCase()
  }
  return displayName.value.trim().charAt(0).toUpperCase() || 'U'
})

export function useAuth() {
  return {
    state: readonly(state),
    isConfigured: true,
    displayName,
    email,
    firstName,
    lastName,
    nickname,
    gender,
    language,
    initials,
    initialize,
    refresh,
    login,
    logout,
  }
}
