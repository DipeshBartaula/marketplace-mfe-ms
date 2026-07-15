import { reactive, readonly } from 'vue'

export type ChatWidgetSnapshot = {
  isOpen: boolean
  pendingListingId: string | null
  activeConversationId: string | null
  unreadCount: number
}

type ChatWidgetState = ChatWidgetSnapshot

const state = reactive<ChatWidgetState>({
  isOpen: false,
  pendingListingId: null,
  activeConversationId: null,
  unreadCount: 0,
})

const listeners = new Set<() => void>()

function notify() {
  listeners.forEach((listener) => listener())
}

function getSnapshot(): ChatWidgetSnapshot {
  return {
    isOpen: state.isOpen,
    pendingListingId: state.pendingListingId,
    activeConversationId: state.activeConversationId,
    unreadCount: state.unreadCount,
  }
}

function subscribe(listener: () => void) {
  listeners.add(listener)
  return () => {
    listeners.delete(listener)
  }
}

function openChatWidget(options?: { listingId?: string; conversationId?: string | null }) {
  state.isOpen = true
  if (options?.listingId) {
    state.pendingListingId = options.listingId
  }
  if (options?.conversationId !== undefined) {
    state.activeConversationId = options.conversationId
  }
  notify()
}

function closeChatWidget() {
  state.isOpen = false
  notify()
}

function clearPendingListingId() {
  state.pendingListingId = null
  notify()
}

function setActiveConversationId(conversationId: string | null) {
  state.activeConversationId = conversationId
  notify()
}

function setUnreadCount(unreadCount: number) {
  state.unreadCount = Math.max(0, unreadCount)
}

export function useChatWidgetHost() {
  return {
    state: readonly(state),
    getSnapshot,
    subscribe,
    openChatWidget,
    closeChatWidget,
    clearPendingListingId,
    setActiveConversationId,
    setUnreadCount,
  }
}
