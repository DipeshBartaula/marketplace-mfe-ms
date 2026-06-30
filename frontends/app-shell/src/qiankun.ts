import { registerMicroApps, start } from 'qiankun'
import { watch } from 'vue'
import { fetchAvatarBlobUrl } from './auth/bff'
import { useAuth } from './composables/useAuth'

let qiankunRegistered = false
let qiankunStarted = false
const shellAuth = useAuth()
const authListeners = new Set<() => void>()

function notifyAuthListeners() {
  authListeners.forEach((listener) => {
    listener()
  })
}

function getAuthSnapshot() {
  const user = shellAuth.state.user
  return {
    isAuthenticated: shellAuth.state.isAuthenticated,
    isLoading: shellAuth.state.isLoading,
    displayName: shellAuth.displayName.value,
    email: shellAuth.email.value,
    username: user?.username ?? '',
    firstName: user?.firstName ?? '',
    lastName: user?.lastName ?? '',
    nickname: user?.nickname ?? '',
    gender: user?.gender ?? '',
    language: user?.language ?? '',
    avatarUrl: user?.avatarUrl ?? '',
    avatarPreviewUrl: shellAuth.avatarPreviewUrl.value ?? '',
  }
}

function registerApps() {
  watch(
    () => [
      shellAuth.state.isAuthenticated,
      shellAuth.state.isLoading,
      shellAuth.displayName.value,
      shellAuth.email.value,
      shellAuth.state.user?.username,
      shellAuth.email.value,
      shellAuth.state.user?.firstName,
      shellAuth.state.user?.lastName,
      shellAuth.state.user?.nickname,
      shellAuth.state.user?.gender,
      shellAuth.state.user?.language,
      shellAuth.state.user?.avatarUrl,
      shellAuth.avatarPreviewUrl.value,
    ],
    notifyAuthListeners,
  )

  registerMicroApps([
    {
      name: 'listings-mfe',
      entry: 'http://localhost:7001',
      container: '#subapp-viewport',
      activeRule: '/listings',
      props: {
        basePath: '/listings',
        getAuthSnapshot,
        login: () => shellAuth.login(),
        subscribeToAuthChanges: (listener: () => void) => {
          authListeners.add(listener)
          return () => {
            authListeners.delete(listener)
          }
        },
      },
    },
    {
      name: 'sell-mfe',
      entry: 'http://localhost:7002',
      container: '#subapp-viewport',
      activeRule: '/sell',
      props: {
        basePath: '/sell',
      },
    },
    {
      name: 'account-mfe',
      entry: 'http://localhost:7003',
      container: '#subapp-viewport',
      activeRule: '/account',
      props: {
        basePath: '/account',
        getAuthSnapshot,
        login: () => shellAuth.login(),
        saveProfile: (payload: Parameters<typeof shellAuth.saveProfile>[0], avatarFile?: File | null) =>
          shellAuth.saveProfile(payload, avatarFile),
        loadAvatar: (avatarUrl: string) => fetchAvatarBlobUrl(avatarUrl),
        subscribeToAuthChanges: (listener: () => void) => {
          authListeners.add(listener)
          return () => {
            authListeners.delete(listener)
          }
        },
      },
    },
  ])
}

export function ensureQiankunStarted() {
  void shellAuth.initialize()

  if (!qiankunRegistered) {
    registerApps()
    qiankunRegistered = true
  }

  if (!qiankunStarted) {
    start({
      prefetch: false,
      sandbox: true,
    })
    qiankunStarted = true
  }
}
