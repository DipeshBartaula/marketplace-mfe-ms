import { computed, reactive, readonly } from 'vue'

type ShellAuthSnapshot = {
  isAuthenticated: boolean
  isLoading: boolean
  displayName: string
  email: string | null
  firstName: string | null
  lastName: string | null
  nickname: string | null
  gender: string | null
  language: string | null
  initials: string | null
}

export type ShellAuthBridge = {
  getAuthSnapshot?: () => ShellAuthSnapshot
  login?: () => Promise<void>
  refreshAuth?: () => Promise<void>
  subscribeToAuthChanges?: (listener: () => void) => (() => void) | void
}

type ShellAuthState = {
  isLoading: boolean
  isAuthenticated: boolean
  displayName: string
  email: string
  firstName: string
  lastName: string
  nickname: string
  gender: string
  language: string
  initials: string
  error: string | null
}

const state = reactive<ShellAuthState>({
  isLoading: false,
  isAuthenticated: false,
  displayName: 'Guest',
  email: 'Not available',
  firstName: '',
  lastName: '',
  nickname: '',
  gender: '',
  language: '',
  initials: 'U',
  error: null,
})

let bridge: ShellAuthBridge = {}
let unsubscribeFromShellAuth: (() => void) | null = null

function applySnapshot(snapshot: ShellAuthSnapshot | null | undefined) {
  state.isAuthenticated = Boolean(snapshot?.isAuthenticated)
  state.isLoading = Boolean(snapshot?.isLoading)
  state.displayName = snapshot?.displayName?.trim() || 'Guest'
  state.email = snapshot?.email?.trim() || 'Not available'
  state.firstName = snapshot?.firstName?.trim() || ''
  state.lastName = snapshot?.lastName?.trim() || ''
  state.nickname = snapshot?.nickname?.trim() || ''
  state.gender = snapshot?.gender?.trim() || ''
  state.language = snapshot?.language?.trim() || ''
  state.initials = snapshot?.initials?.trim() || 'U'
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
    // If the shell exposes a server-side refresh, call it first so the
    // snapshot reflects the latest data from Zitadel / BFF.
    if (typeof bridge.refreshAuth === 'function') {
      await bridge.refreshAuth()
    }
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

const canLogin = computed(() => typeof bridge.login === 'function')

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
    canLogin,
    refresh,
    loginWithShell,
    subscribeToShellAuthChanges,
  }
}
