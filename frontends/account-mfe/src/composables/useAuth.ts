import type { User } from 'oidc-client-ts'
import { computed, readonly, reactive } from 'vue'
import { fetchUserInfo, getCurrentUser, isOidcConfigured, loginWithRedirect } from '../auth/oidc'

type UserProfile = {
  name: string
  email: string
}

type AuthState = {
  isLoading: boolean
  isAuthenticated: boolean
  user: User | null
  profile: UserProfile
  error: string | null
}

const state = reactive<AuthState>({
  isLoading: false,
  isAuthenticated: false,
  user: null,
  profile: {
    name: 'Guest',
    email: 'Not available',
  },
  error: null,
})

function setUser(user: User | null) {
  state.user = user
  state.isAuthenticated = Boolean(user && !user.expired)
}

function profileFromClaims(user: User | null): UserProfile {
  if (!user) {
    return { name: 'Guest', email: 'Not available' }
  }

  const profile = user.profile
  const name =
    (typeof profile.name === 'string' && profile.name) ||
    (typeof profile.preferred_username === 'string' && profile.preferred_username) ||
    (typeof profile.email === 'string' && profile.email) ||
    'Account'
  const email = typeof profile.email === 'string' && profile.email ? profile.email : 'Not available'

  return { name, email }
}

function toMessage(error: unknown) {
  return error instanceof Error ? error.message : 'Authentication failed'
}

async function initialize() {
  state.isLoading = true
  try {
    const user = await getCurrentUser()
    setUser(user)
    state.profile = profileFromClaims(user)

    if (user?.access_token) {
      const userInfo = await fetchUserInfo(user.access_token)
      const name =
        (typeof userInfo.name === 'string' && userInfo.name) ||
        (typeof userInfo.preferred_username === 'string' && userInfo.preferred_username) ||
        state.profile.name
      const email =
        (typeof userInfo.email === 'string' && userInfo.email) ||
        state.profile.email

      state.profile = { name, email }
    }

    state.error = null
  } catch (error) {
    state.error = toMessage(error)
    setUser(null)
    state.profile = { name: 'Guest', email: 'Not available' }
  } finally {
    state.isLoading = false
  }
}

async function login() {
  state.error = null
  const returnTo = `${window.location.pathname}${window.location.search}${window.location.hash}`
  await loginWithRedirect(returnTo || '/account')
}

const displayName = computed(() => {
  return state.profile.name
})

const email = computed(() => {
  return state.profile.email
})

export function useAuth() {
  return {
    state: readonly(state),
    isConfigured: isOidcConfigured,
    displayName,
    email,
    initialize,
    login,
  }
}
