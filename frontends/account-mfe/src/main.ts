import "./styles/main.css"
import './public-path'

import { createApp } from 'vue'
import type { App as VueApp } from 'vue'
import App from './App.vue'
import createAppRouter from './router'
import { setShellAuthBridge, type ShellAuthBridge } from './composables/useShellAuth'

type QiankunWindow = Window & {
  __POWERED_BY_QIANKUN__?: boolean
}

type QiankunProps = {
  container?: Element
  basePath?: string
  getAuthSnapshot?: ShellAuthBridge['getAuthSnapshot']
  login?: ShellAuthBridge['login']
  saveProfile?: ShellAuthBridge['saveProfile']
  loadAvatar?: ShellAuthBridge['loadAvatar']
  subscribeToAuthChanges?: ShellAuthBridge['subscribeToAuthChanges']
}

let app: VueApp<Element> | null = null

function render(props: QiankunProps = {}) {
  const container = props.container
  const mountElement = (container?.querySelector('#app') as Element | null) ?? document.querySelector('#app')
  const router = createAppRouter(props.basePath ?? '/')
  setShellAuthBridge({
    getAuthSnapshot: props.getAuthSnapshot,
    login: props.login,
    saveProfile: props.saveProfile,
    loadAvatar: props.loadAvatar,
    subscribeToAuthChanges: props.subscribeToAuthChanges,
  })

  app = createApp(App)
  app.use(router)
  app.mount(mountElement as Element)
}

const qiankunWindow = window as QiankunWindow

if (!qiankunWindow.__POWERED_BY_QIANKUN__) {
  render()
}

export async function bootstrap() { }

export async function mount(props: QiankunProps) {
  render(props)
}

export async function unmount() {
  app?.unmount()
  app = null
}
