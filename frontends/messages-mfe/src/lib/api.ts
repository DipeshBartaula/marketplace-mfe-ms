export type ConversationSummary = {
  id: string
  listingId: string
  buyerId: string
  sellerId: string
  listingTitle: string
  listingPrice: number
  listingImageUrl: string
  counterpartDisplayName: string
  lastMessageText: string
  lastMessageAt: string
  lastMessageSenderId: string
  unreadCount: number
}

export type ListingState = {
  id: string
  deleted_at?: string | null
}

export type Message = {
  id: string
  conversationId: string
  senderId: string
  text: string
  createdAt: string
}

export type StreamEvent = {
  type: string
  conversation: ConversationSummary
  message?: Message
  totalUnreadCount: number
}

const ASSET_BASE_URL = 'http://localhost:8000'

const getCookieValue = (name: string): string => {
  const needle = `${name}=`
  return (
    document.cookie
      .split(';')
      .map((part) => part.trim())
      .find((part) => part.startsWith(needle))
      ?.slice(needle.length) ?? ''
  )
}

const requestJson = async <T>(input: string, init: RequestInit = {}, includeCsrf = false): Promise<T> => {
  const headers = new Headers(init.headers)
  if (includeCsrf) {
    const csrfToken = getCookieValue('csrf')
    if (csrfToken) {
      headers.set('X-CSRF-Token', csrfToken)
    }
  }

  const response = await fetch(input, {
    credentials: 'include',
    ...init,
    headers,
  })

  if (!response.ok) {
    const contentType = response.headers.get('content-type') ?? ''
    if (contentType.includes('application/json')) {
      try {
        const data = await response.json()
        if (typeof data?.message === 'string') {
          throw new Error(data.message)
        }
      } catch {
        // fall through
      }
    }
    throw new Error(`${response.status} ${response.statusText}`.trim())
  }

  return (await response.json()) as T
}

function normalizeAssetUrl(url: string) {
  if (!url) return ''
  if (/^(?:https?:|data:|blob:)/.test(url)) return url
  return new URL(url, ASSET_BASE_URL).toString()
}

export function normalizeConversationSummary(conversation: ConversationSummary): ConversationSummary {
  return {
    ...conversation,
    listingImageUrl: normalizeAssetUrl(conversation.listingImageUrl),
  }
}

export function fetchConversations() {
  return requestJson<ConversationSummary[]>('/api/v1/messages/conversations').then((conversations) =>
    Array.isArray(conversations) ? conversations.map(normalizeConversationSummary) : [],
  )
}

export function createConversation(listingId: string) {
  return requestJson<ConversationSummary>(
    '/api/v1/messages/conversations',
    {
      method: 'POST',
      body: JSON.stringify({ listingId }),
      headers: {
        'Content-Type': 'application/json',
      },
    },
    true,
  ).then(normalizeConversationSummary)
}

export function fetchMessages(conversationId: string, limit = 50, before = '') {
  const query = new URLSearchParams()
  query.set('limit', String(limit))
  if (before) query.set('before', before)
  return requestJson<Message[]>(`/api/v1/messages/conversations/${conversationId}/messages?${query.toString()}`).then(
    (messages) => (Array.isArray(messages) ? messages : []),
  )
}

export function postMessage(conversationId: string, text: string) {
  return requestJson<Message>(
    `/api/v1/messages/conversations/${conversationId}/messages`,
    {
      method: 'POST',
      body: JSON.stringify({ text }),
      headers: {
        'Content-Type': 'application/json',
      },
    },
    true,
  )
}

export function markConversationRead(conversationId: string) {
  return requestJson<ConversationSummary>(
    `/api/v1/messages/conversations/${conversationId}/read`,
    {
      method: 'POST',
      body: JSON.stringify({}),
      headers: {
        'Content-Type': 'application/json',
      },
    },
    true,
  ).then(normalizeConversationSummary)
}

export function fetchListingState(listingId: string) {
  return requestJson<ListingState>(`/api/v1/listings/${listingId}`)
}
