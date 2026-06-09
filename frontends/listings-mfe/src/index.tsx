import './public-path'
import React from 'react'
import ReactDOM from 'react-dom/client'
import { BrowserRouter } from 'react-router-dom'
import './index.css'
import App from './App'

let root: ReactDOM.Root | null = null

function render(props = {}) {
  const { container, basePath = '/listings' } = props as { container?: HTMLElement; basePath?: string }
  const mountNode = container ? container.querySelector('#root') : document.getElementById('root')

  if (!mountNode) return

  root = ReactDOM.createRoot(mountNode)
  root.render(
    <React.StrictMode>
      <BrowserRouter basename={basePath}>
        <App shellProps={props} />
      </BrowserRouter>
    </React.StrictMode>,
  )
}

if (!(window as any).__POWERED_BY_QIANKUN__) {
  render({ basePath: '/' })
}

export async function bootstrap() {}

export async function mount(props: any) {
  render(props)
}

export async function unmount() {
  root?.unmount()
  root = null
}
