import { computed, readonly, reactive, ref } from 'vue'
import { fetchAvatarBlobUrl, fetchMe, getCookieValue, loginWithRedirect, logoutWithRedirect, normalizeAvatarPath, patchMe, uploadAvatar, type AuthMeResponse, type UpdateAccountRequest } from '@/auth/bff'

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
let refreshPromise: Promise<void> | null = null
let visibilityListenerRegistered = false
const avatarPreviewUrl = ref<string | null>(null)
let loadedAvatarSource = ''

function revokeAvatarPreview() {
  if (avatarPreviewUrl.value?.startsWith('blob:')) {
    URL.revokeObjectURL(avatarPreviewUrl.value)
  }
}

async function syncAvatarPreview(avatarUrl?: string, force = false) {
  const nextSource = avatarUrl?.trim() ?? ''
  if (nextSource.length === 0) {
    return
  }
  if (
    !force &&
    normalizeAvatarPath(nextSource) === normalizeAvatarPath(loadedAvatarSource) &&
    avatarPreviewUrl.value
  ) {
    loadedAvatarSource = nextSource
    return
  }

  try {
    const blobUrl = await fetchAvatarBlobUrl(nextSource)
    revokeAvatarPreview()
    avatarPreviewUrl.value = blobUrl
    loadedAvatarSource = nextSource
  } catch {
    if (!avatarPreviewUrl.value) {
      loadedAvatarSource = ''
    }
  }
}

function setUser(user: AuthMeResponse | null, options?: { awaitAvatar?: boolean }) {
  state.user = user
  state.isAuthenticated = Boolean(user?.isAuthenticated)
  if (!user) {
    revokeAvatarPreview()
    avatarPreviewUrl.value = null
    loadedAvatarSource = ''
    return
  }
  if (options?.awaitAvatar) {
    return syncAvatarPreview(user.avatarUrl)
  }
  void syncAvatarPreview(user.avatarUrl)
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
      await setUser(user, { awaitAvatar: true })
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

async function saveProfile(payload: UpdateAccountRequest, avatarFile?: File | null) {
  state.error = null
  const csrf = getCookieValue('csrf')
  const previousAvatarUrl = state.user?.avatarUrl?.trim() || ''

  let user = await patchMe(payload, csrf)
  if (!avatarFile && previousAvatarUrl) {
    if (!user.avatarUrl?.trim() || normalizeAvatarPath(user.avatarUrl) === normalizeAvatarPath(previousAvatarUrl)) {
      user = { ...user, avatarUrl: previousAvatarUrl }
    }
  }

  if (avatarFile) {
    user = await uploadAvatar(avatarFile, csrf)
    loadedAvatarSource = ''
    await setUser(user, { awaitAvatar: true })
    await syncAvatarPreview(user.avatarUrl, true)
    return user
  }

  state.user = user
  state.isAuthenticated = Boolean(user?.isAuthenticated)
  return user
}

async function refresh(options?: { silent?: boolean }) {
  if (refreshPromise) return refreshPromise

  refreshPromise = (async () => {
    if (!options?.silent) {
      state.isLoading = true
    }
    try {
      const user = await fetchMe()
      await setUser(user, { awaitAvatar: true })
      state.error = null
    } catch (error) {
      if (options?.silent) {
        return
      }
      state.error = toMessage(error)
      setUser(null)
    } finally {
      if (!options?.silent) {
        state.isLoading = false
      }
      refreshPromise = null
    }
  })()

  return refreshPromise
}

function setupVisibilityRefresh() {
  if (visibilityListenerRegistered || typeof document === 'undefined') {
    return
  }
  visibilityListenerRegistered = true

  document.addEventListener('visibilitychange', () => {
    if (document.visibilityState !== 'visible') {
      return
    }
    if (!state.isAuthenticated || initializePromise) {
      return
    }
    void refresh({ silent: true })
  })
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
const initials = computed(() => displayName.value.trim().charAt(0).toUpperCase() || 'U')

export function useAuth() {
  setupVisibilityRefresh()

  return {
    state: readonly(state),
    isConfigured: true,
    displayName,
    email,
    initials,
    avatarPreviewUrl,
    initialize,
    refresh,
    login,
    logout,
    saveProfile,
  }
}
