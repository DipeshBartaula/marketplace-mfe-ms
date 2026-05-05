import './public-path'
import '@/styles/globals.css'

import { createApp } from 'vue'
import type { App as VueApp } from 'vue'
import App from './App.vue'
import createAppRouter from './router'

type QiankunProps = {
  container?: Element
  basePath?: string
}

let app: VueApp<Element> | null = null

function render(props: QiankunProps = {}) {
  const container = props.container
  const mountElement = (container?.querySelector('#app') as Element | null) ?? document.querySelector('#app')
  const router = createAppRouter(props.basePath ?? '/')

  app = createApp(App)
  app.use(router)
  app.mount(mountElement as Element)
}

if (!(window as any).__POWERED_BY_QIANKUN__) {
  render()
}

export async function bootstrap() {}

export async function mount(props: QiankunProps) {
  render(props)
}

export async function unmount() {
  app?.unmount()
  app = null
}
