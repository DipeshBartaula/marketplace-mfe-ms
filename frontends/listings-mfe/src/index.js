import './public-path'
import React from 'react'
import ReactDOM from 'react-dom/client'
import { BrowserRouter } from 'react-router-dom'
import './index.css'
import App from './App'

let root = null

function render(props = {}) {
  const { container, basePath = '/listings' } = props
  const mountNode = container ? container.querySelector('#root') : document.getElementById('root')

  root = ReactDOM.createRoot(mountNode)
  root.render(
    <React.StrictMode>
      <BrowserRouter basename={basePath}>
        <App />
      </BrowserRouter>
    </React.StrictMode>,
  )
}

if (!window.__POWERED_BY_QIANKUN__) {
  render({ basePath: '/' })
}

export async function bootstrap() {}

export async function mount(props) {
  render(props)
}

export async function unmount() {
  root?.unmount()
  root = null
}
