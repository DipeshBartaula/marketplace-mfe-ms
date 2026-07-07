<script lang="ts">
  import { onMount, tick } from 'svelte'
  import {
    createConversation,
    fetchListingState,
    fetchConversations,
    fetchMessages,
    markConversationRead,
    normalizeConversationSummary,
    postMessage,
    type ConversationSummary,
    type Message,
    type StreamEvent,
  } from '$lib/api'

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

  type AppProps = {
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

  let {
    getAuthSnapshot,
    login,
    subscribeToAuthChanges,
    getChatHostSnapshot,
    subscribeToChatHostChanges,
    closeChatWidget,
    clearPendingListingId,
    setActiveConversationId,
    setUnreadCount,
    navigateToListing,
  }: AppProps = $props()

  let authSnapshot = $state<AuthSnapshot>({
    isAuthenticated: false,
    isLoading: false,
    userId: '',
    displayName: '',
    email: '',
  })

  let hostSnapshot = $state<ChatHostSnapshot>({
    isOpen: false,
    pendingListingId: null,
    activeConversationId: null,
    unreadCount: 0,
  })

  let conversations = $state<ConversationSummary[]>([])
  let activeConversation = $state<ConversationSummary | null>(null)
  let activeMessages = $state<Message[]>([])
  let isLoadingConversations = $state(false)
  let isLoadingMessages = $state(false)
  let isCreatingConversation = $state(false)
  let isSendingMessage = $state(false)
  let isListingSold = $state(false)
  let currentView = $state<'inbox' | 'thread'>('inbox')
  let composerText = $state('')
  let errorMessage = $state('')
  let messageViewport = $state<HTMLDivElement | null>(null)
  let stream = $state<WebSocket | null>(null)
  let streamReconnectHandle = $state<number | null>(null)

  const currentUserId = () => authSnapshot.userId ?? ''

  function refreshSnapshots() {
    authSnapshot = getAuthSnapshot?.() ?? authSnapshot
    hostSnapshot = getChatHostSnapshot?.() ?? hostSnapshot
  }

  onMount(() => {
    refreshSnapshots()

    const unsubscribeAuth = subscribeToAuthChanges?.(() => {
      refreshSnapshots()
      if (authSnapshot.isAuthenticated) {
        void initializeData()
      } else {
        resetState()
      }
    })

    const unsubscribeHost = subscribeToChatHostChanges?.(() => {
      refreshSnapshots()
      void syncWithHostSnapshot()
    })

    if (authSnapshot.isAuthenticated) {
      void initializeData()
    }

    return () => {
      unsubscribeAuth?.()
      unsubscribeHost?.()
      clearReconnectTimer()
      stream?.close()
    }
  })

  async function initializeData() {
    if (!authSnapshot.isAuthenticated) return
    await loadConversations()
    connectStream()
    await syncWithHostSnapshot()
  }

  function resetState() {
    conversations = []
    activeConversation = null
    activeMessages = []
    isListingSold = false
    currentView = 'inbox'
    composerText = ''
    updateUnreadCount()
  }

  async function loadConversations() {
    if (!authSnapshot.isAuthenticated) return
    isLoadingConversations = true
    errorMessage = ''
    try {
      conversations = await fetchConversations()
      syncActiveConversationFromList()
      updateUnreadCount()
    } catch (error) {
      errorMessage = toMessage(error)
    } finally {
      isLoadingConversations = false
    }
  }

  async function syncWithHostSnapshot() {
    if (!authSnapshot.isAuthenticated) return

    if (hostSnapshot.pendingListingId && !isCreatingConversation) {
      await openListingConversation(hostSnapshot.pendingListingId)
      return
    }

    if (hostSnapshot.isOpen && hostSnapshot.activeConversationId) {
      const target = conversations.find((conversation) => conversation.id === hostSnapshot.activeConversationId)
      if (target) {
        await openConversation(target)
      }
    } else if (!hostSnapshot.isOpen) {
      currentView = 'inbox'
    }
  }

  async function openListingConversation(listingId: string) {
    isCreatingConversation = true
    errorMessage = ''
    try {
      const summary = await createConversation(listingId)
      upsertConversation(summary, true)
      clearPendingListingId?.()
      await openConversation(summary)
    } catch (error) {
      errorMessage = toMessage(error)
    } finally {
      isCreatingConversation = false
    }
  }

  async function openConversation(conversation: ConversationSummary) {
    activeConversation = conversation
    currentView = 'thread'
    setActiveConversationId?.(conversation.id)
    hostSnapshot = {
      ...hostSnapshot,
      activeConversationId: conversation.id,
    }
    
    // Setting it true immediately prevents any rendering gaps
    isLoadingMessages = true;

    await Promise.all([
      loadListingState(conversation.listingId),
      loadMessages(conversation.id),
      acknowledgeRead(conversation.id)
    ])
  }

  function goBackToInbox() {
    currentView = 'inbox'
    activeConversation = null
    activeMessages = []
    isListingSold = false
    setActiveConversationId?.(null)
  }

  async function loadListingState(listingId: string) {
    try {
      const listing = await fetchListingState(listingId)
      isListingSold = Boolean(listing.deleted_at)
    } catch {
      isListingSold = false
    }
  }

  async function loadMessages(conversationId: string) {
    isLoadingMessages = true
    errorMessage = ''
    try {
      activeMessages = await fetchMessages(conversationId)
      syncActiveConversationFromList()
      await scrollMessagesToBottom(false)
    } catch (error) {
      errorMessage = toMessage(error)
    } finally {
      isLoadingMessages = false
    }
  }

  async function sendMessage() {
    if (!activeConversation || !composerText.trim() || isSendingMessage) return
    isSendingMessage = true
    errorMessage = ''
    const text = composerText.trim()
    composerText = ''
    try {
      const message = await postMessage(activeConversation.id, text)
      appendActiveMessage(message)
      updateConversationPreview(activeConversation.id, message)
      await scrollMessagesToBottom()
    } catch (error) {
      errorMessage = toMessage(error)
      composerText = text
    } finally {
      isSendingMessage = false
    }
  }

  async function acknowledgeRead(conversationId: string) {
    try {
      const summary = await markConversationRead(conversationId)
      upsertConversation(summary)
    } catch {
      // Keep chat usable even if read acknowledgement fails.
    }
  }

  function connectStream() {
    if (!authSnapshot.isAuthenticated || stream) return

    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
    const streamUrl = `${protocol}//${window.location.host}/api/v1/messages/stream`

    stream = new WebSocket(streamUrl)
    stream.onmessage = async (event) => {
      const payload = JSON.parse(event.data) as StreamEvent
      handleStreamEvent(payload)
    }
    stream.onclose = () => {
      stream = null
      scheduleReconnect()
    }
    stream.onerror = () => {
      stream?.close()
    }
  }

  function handleStreamEvent(event: StreamEvent) {
    const isActivelyViewingThread =
      currentView === 'thread' &&
      hostSnapshot.isOpen &&
      activeConversation?.id === event.conversation.id

    upsertConversation(normalizeConversationSummary(event.conversation), true)

    if (typeof event.totalUnreadCount === 'number') {
      setUnreadCount?.(event.totalUnreadCount)
      hostSnapshot = { ...hostSnapshot, unreadCount: event.totalUnreadCount }
    }

    if (event.type === 'message.created' && event.message && isActivelyViewingThread) {
      appendActiveMessage(event.message)
      void scrollMessagesToBottom()

      if (event.message.senderId !== currentUserId()) {
        void acknowledgeRead(activeConversation!.id)
      }
    }
  }

  function clearReconnectTimer() {
    if (streamReconnectHandle !== null) {
      window.clearTimeout(streamReconnectHandle)
      streamReconnectHandle = null
    }
  }

  function scheduleReconnect() {
    clearReconnectTimer()
    streamReconnectHandle = window.setTimeout(() => {
      connectStream()
    }, 3000)
  }

  function appendActiveMessage(message: Message) {
    if (activeMessages.some((entry) => entry.id === message.id)) return
    activeMessages = [...activeMessages, message]
  }

  function syncActiveConversationFromList() {
    if (!activeConversation) return
    const next = conversations.find((conversation) => conversation.id === activeConversation?.id)
    if (next) {
      activeConversation = next
    }
  }

  function upsertConversation(summary: ConversationSummary, moveToFront = false) {
    const existing = conversations.filter((conversation) => conversation.id !== summary.id)
    conversations = moveToFront ? [summary, ...existing] : [summary, ...existing].sort(compareConversationDates)

    if (activeConversation?.id === summary.id) {
      activeConversation = summary
    }
    updateUnreadCount()
  }

  function updateConversationPreview(conversationId: string, message: Message) {
    const conversation = conversations.find((entry) => entry.id === conversationId)
    if (!conversation) return

    upsertConversation(
      {
        ...conversation,
        lastMessageText: message.text,
        lastMessageAt: message.createdAt,
        lastMessageSenderId: message.senderId,
      },
      true,
    )
  }

  function updateUnreadCount() {
    const total = conversations.reduce((count, conversation) => count + conversation.unreadCount, 0)
    setUnreadCount?.(total)
    hostSnapshot = { ...hostSnapshot, unreadCount: total }
  }

  function compareConversationDates(a: ConversationSummary, b: ConversationSummary) {
    return new Date(b.lastMessageAt || 0).getTime() - new Date(a.lastMessageAt || 0).getTime()
  }

  async function scrollMessagesToBottom(smooth = true) {
    await tick()
    if (!messageViewport) return
    messageViewport.scrollTo({
      top: messageViewport.scrollHeight,
      behavior: smooth ? 'smooth' : 'auto',
    })
  }

  function closeWidget() {
    closeChatWidget?.()
  }

  function showInbox() {
    currentView = 'inbox'
    activeConversation = null
    activeMessages = []
    setActiveConversationId?.(null)
  }

  function jumpToListing(listingId: string) {
    navigateToListing?.(listingId)
  }

  function formatTimestamp(value: string) {
    if (!value) return ''
    const date = new Date(value)
    if (Number.isNaN(date.getTime())) return ''
    return new Intl.DateTimeFormat(undefined, {
      month: 'short',
      day: 'numeric',
      hour: 'numeric',
      minute: '2-digit',
    }).format(date)
  }

  function getInitials(name: string) {
    return name
      .split(/\s+/)
      .filter(Boolean)
      .slice(0, 2)
      .map((part) => part[0]?.toUpperCase() ?? '')
      .join('') || '?'
  }

  function isOwnMessage(message: Message) {
    return message.senderId === currentUserId()
  }

  function toMessage(error: unknown) {
    return error instanceof Error ? error.message : 'Something went wrong'
  }
</script>

<div class="widget-shell">
  {#if !authSnapshot.isAuthenticated}
    <div class="login-state">
      <p>Sign in to chat about listings.</p>
      <button class="primary" onclick={() => login?.()}>Login</button>
    </div>
  {:else if currentView === 'thread' && activeConversation}
    <div class="widget-body">
      <button class="listing-card" onclick={() => activeConversation && jumpToListing(activeConversation.listingId)}>
        {#if activeConversation.listingImageUrl}
          <img src={activeConversation.listingImageUrl} alt={activeConversation.listingTitle} />
        {:else}
          <div class="listing-placeholder">Listing</div>
        {/if}
        <div class="listing-meta">
          <span class="eyebrow">Listing</span>
          <strong>{activeConversation.listingTitle}</strong>
          <span>${activeConversation.listingPrice.toFixed(2)}</span>
        </div>
      </button>

      <div class="messages" bind:this={messageViewport}>
        {#if isLoadingMessages}
          <div class="empty-state">Loading messages...</div>
        {:else if activeMessages.length === 0}
          <div class="empty-state">Start the conversation about this listing.</div>
        {:else}
          {#each activeMessages as message (message.id)}
            <div class:own={isOwnMessage(message)} class="message-row">
              <div class="avatar">{getInitials(isOwnMessage(message) ? authSnapshot.displayName || 'Me' : activeConversation.counterpartDisplayName)}</div>
              <div class="bubble">
                <p>{message.text}</p>
                <span>{formatTimestamp(message.createdAt)}</span>
              </div>
            </div>
          {/each}
        {/if}
      </div>

      {#if !isLoadingMessages}
        {#if isListingSold}
          <div class="sold-banner">
            <span>Item is sold.</span>
            <button class="ghost small" type="button" onclick={showInbox}>Back</button>
          </div>
        {:else}
          <form
            class="composer"
            onsubmit={(event) => {
              event.preventDefault()
              void sendMessage()
            }}
          >
            <textarea bind:value={composerText} rows="2" placeholder="Write a message..."></textarea>
            <div class="composer-actions">
              <button class="ghost small" type="button" onclick={showInbox}>Back</button>
              <button class="primary" type="submit" disabled={isSendingMessage || !composerText.trim()}>
                {isSendingMessage ? 'Sending...' : 'Send'}
              </button>
            </div>
          </form>
        {/if}
      {/if}
    </div>
  {:else}
    <div class="widget-body">
      {#if errorMessage}
        <div class="error-banner">{errorMessage}</div>
      {/if}

      {#if isLoadingConversations}
        <div class="empty-state">Loading conversations...</div>
      {:else if conversations.length === 0}
        <div class="empty-state">No conversations yet. Open chat from a listing to start one.</div>
      {:else}
        <div class="conversation-list">
          {#each conversations as conversation (conversation.id)}
            <button class="conversation-item" onclick={() => void openConversation(conversation)}>
              <div class="conversation-media">
                {#if conversation.listingImageUrl}
                  <img src={conversation.listingImageUrl} alt={conversation.listingTitle} />
                {:else}
                  <div class="listing-placeholder small">Item</div>
                {/if}
              </div>
              <div class="conversation-content">
                <div class="conversation-topline">
                  <strong>{conversation.listingTitle}</strong>
                  <span>{formatTimestamp(conversation.lastMessageAt)}</span>
                </div>
                <div class="conversation-subline">${conversation.listingPrice.toFixed(2)}</div>
                <p>{conversation.lastMessageText || 'No messages yet'}</p>
              </div>
              {#if conversation.unreadCount > 0}
                <span class="unread-pill">{conversation.unreadCount}</span>
              {/if}
            </button>
          {/each}
        </div>
      {/if}
    </div>
  {/if}
</div>
