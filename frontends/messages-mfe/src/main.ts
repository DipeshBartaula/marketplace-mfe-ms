import { mount as svelteMount, unmount as svelteUnmount } from 'svelte'
import './app.css'
import App from './App.svelte'

let app: ReturnType<typeof svelteMount> | null = null

type QiankunWindow = Window & {
  __POWERED_BY_QIANKUN__?: boolean
}
const qiankunWindow = window as QiankunWindow

function render(props: any = {}) {
  const container = props.container
  const mountElement = (container?.querySelector('#app') as Element | null) ?? document.querySelector('#app')
  
  app = svelteMount(App, {
    target: mountElement!,
    props: {
      authProps: props
    }
  })
}

if (!qiankunWindow.__POWERED_BY_QIANKUN__) {
  render()
}

export async function bootstrap() { }

export async function mount(props: any) {
  render(props)
}

export async function unmount() {
  if (app) {
    svelteUnmount(app)
    app = null
  }
}
