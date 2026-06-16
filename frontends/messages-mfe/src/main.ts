import { mount as svelteMount, unmount as svelteUnmount } from 'svelte'
import './app.css'
import App from './App.svelte'

let app: ReturnType<typeof svelteMount> | null = null

type QiankunWindow = Window & {
  __POWERED_BY_QIANKUN__?: boolean
}
const qiankunWindow = window as QiankunWindow

// Use a simple object to hold props. Svelte 5 props are not deeply reactive by default 
// unless we use runes. But we can trigger a re-render by replacing the whole object if we use a store,
// OR since it's just authProps, we can expose a global setter.
import { writable } from 'svelte/store';
export const globalAuthProps = writable<any>({});

let savedMountElement: Element | null = null;

function render(props: any = {}) {
  if (!savedMountElement) {
    const container = props.container
    savedMountElement = (container?.querySelector('#app') as Element | null) ?? document.querySelector('#app')
  }
  
  if (!savedMountElement) return;

  globalAuthProps.set(props);

  app = svelteMount(App, {
    target: savedMountElement,
    props: {
      authPropsStore: globalAuthProps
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

export async function update(props: any) {
  if (app) {
    globalAuthProps.set(props);
  }
}

export async function unmount() {
  if (app) {
    svelteUnmount(app)
    app = null
  }
  savedMountElement = null
}
