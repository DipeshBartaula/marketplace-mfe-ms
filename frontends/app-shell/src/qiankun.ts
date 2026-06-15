import { registerMicroApps, start } from 'qiankun'
import { watch } from 'vue'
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
  return {
    isAuthenticated: shellAuth.state.isAuthenticated,
    isLoading: shellAuth.state.isLoading,
    displayName: shellAuth.displayName.value,
    email: shellAuth.email.value,
    firstName: shellAuth.firstName.value,
    lastName: shellAuth.lastName.value,
    nickname: shellAuth.nickname.value,
    gender: shellAuth.gender.value,
    language: shellAuth.language.value,
    initials: shellAuth.initials.value,
  }
}

function registerApps() {
  watch(
    () => [
      shellAuth.state.isAuthenticated,
      shellAuth.state.isLoading,
      shellAuth.displayName.value,
      shellAuth.email.value,
      shellAuth.firstName.value,
      shellAuth.lastName.value,
      shellAuth.nickname.value,
      shellAuth.gender.value,
      shellAuth.language.value,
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
        refreshAuth: () => shellAuth.refresh(),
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
        refreshAuth: () => shellAuth.refresh(),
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
