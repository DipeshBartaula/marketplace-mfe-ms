import './public-path'
import './app.css'

import { mount as mountComponent, unmount as unmountComponent } from 'svelte'
import type { Component } from 'svelte'
import App from './App.svelte'

type AuthSnapshot = {
  isAuthenticated: boolean
  isLoading?: boolean
  userId?: string
  displayName?: string
  email?: string
}

type ChatHostSnapshot = {
  isOpen: boolean
  pendingListingId: string | null
  activeConversationId: string | null
  unreadCount: number
}

type QiankunProps = {
  container?: Element
  getAuthSnapshot?: () => AuthSnapshot
  login?: () => Promise<void> | void
  subscribeToAuthChanges?: (listener: () => void) => (() => void) | void
  getChatHostSnapshot?: () => ChatHostSnapshot
  subscribeToChatHostChanges?: (listener: () => void) => (() => void) | void
  closeChatWidget?: () => void
  clearPendingListingId?: () => void
  setActiveConversationId?: (conversationId: string | null) => void
  setUnreadCount?: (unreadCount: number) => void
  navigateToListing?: (listingId: string) => void
}

type QiankunWindow = Window & {
  __POWERED_BY_QIANKUN__?: boolean
}

let app: ReturnType<typeof mountComponent> | null = null

function render(props: QiankunProps = {}) {
  const target = (props.container as HTMLElement | null) ?? document.getElementById('app')
  if (!target) return

  app = mountComponent(App as Component<any>, {
    target,
    props,
  })
}

const qiankunWindow = window as QiankunWindow
if (!qiankunWindow.__POWERED_BY_QIANKUN__) {
  render()
}

export async function bootstrap() {}

export async function mountApp(props: QiankunProps) {
  render(props)
}

export async function mount(props: QiankunProps) {
  await mountApp(props)
}

export async function unmountApp() {
  if (app) {
    unmountComponent(app)
    app = null
  }
}

export async function unmount() {
  await unmountApp()
}
