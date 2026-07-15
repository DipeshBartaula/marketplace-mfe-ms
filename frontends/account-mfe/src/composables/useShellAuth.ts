import { computed, reactive, readonly, ref } from 'vue'

export type ProfileForm = {
  username: string
  firstName: string
  lastName: string
  nickname: string
  displayName: string
  gender: string
  language: string
}

type ShellAuthSnapshot = {
  isAuthenticated: boolean
  isLoading: boolean
  displayName: string
  email: string | null
  userId?: string
  username?: string
  firstName?: string
  lastName?: string
  nickname?: string
  gender?: string
  language?: string
  avatarUrl?: string
  avatarPreviewUrl?: string | null
}

export type ShellAuthBridge = {
  getAuthSnapshot?: () => ShellAuthSnapshot
  login?: () => Promise<void>
  saveProfile?: (payload: ProfileForm, avatarFile?: File | null) => Promise<void>
  loadAvatar?: (avatarUrl: string) => Promise<string | null>
  subscribeToAuthChanges?: (listener: () => void) => (() => void) | void
}

type ShellAuthState = {
  isLoading: boolean
  isAuthenticated: boolean
  displayName: string
  email: string
  username: string
  firstName: string
  lastName: string
  nickname: string
  gender: string
  language: string
  avatarUrl: string
  error: string | null
  isSaving: boolean
}

const state = reactive<ShellAuthState>({
  isLoading: false,
  isAuthenticated: false,
  displayName: 'Guest',
  email: 'Not available',
  username: '',
  firstName: '',
  lastName: '',
  nickname: '',
  gender: '',
  language: '',
  avatarUrl: '',
  error: null,
  isSaving: false,
})

const form = reactive<ProfileForm>({
  username: '',
  firstName: '',
  lastName: '',
  nickname: '',
  displayName: '',
  gender: '',
  language: '',
})

const avatarPreviewUrl = ref<string | null>(null)
let pendingAvatarFile: File | null = null
let loadedAvatarSource = ''

let bridge: ShellAuthBridge = {}
let unsubscribeFromShellAuth: (() => void) | null = null

function normalizeAvatarPath(url?: string): string {
  const trimmed = url?.trim() ?? ''
  if (trimmed.length === 0) return ''
  return trimmed.split('?')[0]
}

function revokeAvatarPreview() {
  if (avatarPreviewUrl.value?.startsWith('blob:')) {
    URL.revokeObjectURL(avatarPreviewUrl.value)
  }
}

async function loadAvatarPreview(avatarUrl: string, force = false) {
  const nextSource = avatarUrl.trim()
  if (pendingAvatarFile) {
    return
  }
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
  if (!bridge.loadAvatar) {
    revokeAvatarPreview()
    avatarPreviewUrl.value = null
    loadedAvatarSource = ''
    return
  }

  try {
    const blobUrl = await bridge.loadAvatar(nextSource)
    revokeAvatarPreview()
    avatarPreviewUrl.value = blobUrl
    loadedAvatarSource = nextSource
  } catch {
    if (!avatarPreviewUrl.value) {
      loadedAvatarSource = ''
    }
  }
}

function applySnapshot(snapshot: ShellAuthSnapshot | null | undefined) {
  state.isAuthenticated = Boolean(snapshot?.isAuthenticated)
  state.isLoading = Boolean(snapshot?.isLoading)
  state.displayName = snapshot?.displayName?.trim() || 'Guest'
  state.email = snapshot?.email?.trim() || 'Not available'
  state.username = snapshot?.username?.trim() || ''
  state.firstName = snapshot?.firstName?.trim() || ''
  state.lastName = snapshot?.lastName?.trim() || ''
  state.nickname = snapshot?.nickname?.trim() || ''
  state.gender = snapshot?.gender?.trim() || ''
  state.language = snapshot?.language?.trim() || ''
  const nextAvatarUrl = snapshot?.avatarUrl?.trim() || ''
  state.avatarUrl = nextAvatarUrl

  form.username = state.username
  form.firstName = state.firstName
  form.lastName = state.lastName
  form.nickname = state.nickname
  form.displayName = state.displayName === 'Guest' ? '' : state.displayName
  form.gender = state.gender
  form.language = state.language

  if (avatarPreviewUrl.value && nextAvatarUrl && normalizeAvatarPath(loadedAvatarSource) === normalizeAvatarPath(nextAvatarUrl)) {
    loadedAvatarSource = nextAvatarUrl
    return
  }

  void loadAvatarPreview(nextAvatarUrl)
}

export function setShellAuthBridge(nextBridge: ShellAuthBridge) {
  unsubscribeFromShellAuth?.()
  unsubscribeFromShellAuth = null
  bridge = nextBridge
}

function toMessage(error: unknown) {
  return error instanceof Error ? error.message : 'Failed to load authentication state'
}

async function refresh() {
  if (!bridge.getAuthSnapshot) {
    applySnapshot(null)
    return
  }

  try {
    state.error = null
    applySnapshot(bridge.getAuthSnapshot())
  } catch (error) {
    state.error = toMessage(error)
    applySnapshot(null)
  }
}

async function loginWithShell() {
  if (!bridge.login) return
  state.error = null
  await bridge.login()
}

const MAX_AVATAR_BYTES = 500 * 1024

function avatarTooLargeMessage() {
  return 'Profile photo must be 500 KB or smaller.'
}

function setPendingAvatar(file: File | null) {
  if (file && file.size > MAX_AVATAR_BYTES) {
    pendingAvatarFile = null
    revokeAvatarPreview()
    avatarPreviewUrl.value = null
    loadedAvatarSource = ''
    void loadAvatarPreview(state.avatarUrl)
    state.error = avatarTooLargeMessage()
    return
  }

  pendingAvatarFile = file
  revokeAvatarPreview()
  if (file) {
    avatarPreviewUrl.value = URL.createObjectURL(file)
    loadedAvatarSource = 'pending'
    return
  }
  avatarPreviewUrl.value = null
  loadedAvatarSource = ''
  void loadAvatarPreview(state.avatarUrl)
}

async function saveProfile() {
  if (!bridge.saveProfile) {
    state.error = 'Profile saving is not available from the app shell.'
    return
  }

  state.isSaving = true
  state.error = null
  const hadPendingAvatar = Boolean(pendingAvatarFile)
  try {
    await bridge.saveProfile(
      {
        username: form.username.trim(),
        firstName: form.firstName.trim(),
        lastName: form.lastName.trim(),
        nickname: form.nickname.trim(),
        displayName: form.displayName.trim(),
        gender: form.gender.trim(),
        language: form.language.trim(),
      },
      pendingAvatarFile,
    )
    pendingAvatarFile = null
    if (hadPendingAvatar) {
      loadedAvatarSource = ''
    }
    await refresh()
  } catch (error) {
    state.error = toMessage(error)
  } finally {
    state.isSaving = false
  }
}

const canLogin = computed(() => typeof bridge.login === 'function')
const canSave = computed(() => typeof bridge.saveProfile === 'function')

const initials = computed(() => {
  const first = form.firstName.trim().charAt(0)
  const last = form.lastName.trim().charAt(0)
  if (first && last) return `${first}${last}`.toUpperCase()
  if (first) return first.toUpperCase()
  const fromDisplay = form.displayName.trim().charAt(0)
  return fromDisplay ? fromDisplay.toUpperCase() : 'U'
})

function subscribeToShellAuthChanges() {
  unsubscribeFromShellAuth?.()
  unsubscribeFromShellAuth = null

  if (!bridge.subscribeToAuthChanges) return () => {}

  const maybeUnsubscribe = bridge.subscribeToAuthChanges(() => {
    void refresh()
  })
  unsubscribeFromShellAuth = typeof maybeUnsubscribe === 'function' ? maybeUnsubscribe : null

  return () => {
    unsubscribeFromShellAuth?.()
    unsubscribeFromShellAuth = null
  }
}

export function useShellAuth() {
  return {
    state: readonly(state),
    form,
    initials,
    avatarPreviewUrl,
    canLogin,
    canSave,
    refresh,
    loginWithShell,
    saveProfile,
    setPendingAvatar,
    subscribeToShellAuthChanges,
  }
}
