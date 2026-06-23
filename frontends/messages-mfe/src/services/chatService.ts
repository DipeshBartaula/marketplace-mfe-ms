const API_BASE_URL = 'http://localhost:8080/api/v1/chat'

const getCookieValue = (name: string): string => {
  const needle = `${name}=`
  return document.cookie
    .split(';')
    .map((part) => part.trim())
    .find((part) => part.startsWith(needle))
    ?.slice(needle.length) ?? ''
}

const extractErrorMessage = async (response: Response): Promise<string> => {
  const contentType = response.headers.get('content-type') ?? ''
  if (contentType.includes('text/html')) {
    return `Received HTML instead of JSON from ${response.url || 'the chat API'}`
  }

  try {
    const data = await response.json()
    if (typeof data?.message === 'string' && data.message.length > 0) return data.message
    if (typeof data?.detail === 'string' && data.detail.length > 0) return data.detail
    if (typeof data?.error === 'string' && data.error.length > 0) return data.error
  } catch {
    // Ignore JSON parsing errors and fall back to the status text.
  }

  return `${response.status} ${response.statusText}`.trim()
}

type RequestJsonOptions = RequestInit & {
  includeCsrf?: boolean
}

const requestJson = async <T>(input: RequestInfo | URL, options: RequestJsonOptions = {}): Promise<T> => {
  const { includeCsrf = false, headers, ...init } = options
  const requestHeaders = new Headers(headers)

  if (includeCsrf) {
    const csrfToken = getCookieValue('csrf')
    if (csrfToken) {
      requestHeaders.set('X-CSRF-Token', csrfToken)
    }
  }

  const response = await fetch(typeof input === 'string' && !input.startsWith('http') ? `${API_BASE_URL}${input}` : input, {
    credentials: 'include',
    headers: requestHeaders,
    ...init,
  })

  const contentType = response.headers.get('content-type') ?? ''

  if (!response.ok) {
    throw new Error(await extractErrorMessage(response))
  }

  if (contentType.includes('text/html')) {
    throw new Error(`Received HTML instead of JSON from ${response.url || 'the chat API'}`)
  }

  return (await response.json()) as T
}

export const chatService = {
  async getConversations(): Promise<any[]> {
    return requestJson<any[]>('/api/conversations')
  },

  async joinConversation(listingId: string, sellerId: string): Promise<any> {
    return requestJson<any>('/api/conversations', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ listing_id: listingId, seller_id: sellerId }),
      includeCsrf: true,
    })
  },

  async getMessages(conversationId: string): Promise<any[]> {
    return requestJson<any[]>(`/api/conversations/${conversationId}/messages`)
  },

  getWebSocketUrl(conversationId: string): string {
    return `ws://localhost:8080/api/v1/chat/api/ws?conversation_id=${conversationId}`
  },

  async getUserProfile(userId: string): Promise<any> {
    return requestJson<any>(`http://localhost:8080/api/v1/profile/${userId}`)
  }
}
