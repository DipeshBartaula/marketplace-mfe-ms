<script lang="ts">
  import { onMount, onDestroy, tick } from 'svelte';
  import { chatService } from '../services/chatService';
  
  let { listingId, sellerId, userId, onBack } = $props<{
    listingId: string;
    sellerId: string;
    userId: string;
    onBack: () => void;
  }>();

  let conversationId = $state<string | null>(null);
  let messages = $state<any[]>([]);
  let isLoading = $state(true);
  let error = $state("");
  let inputMessage = $state("");
  let otherUserName = $state("");
  let ws = $state<WebSocket | null>(null);
  let messagesEndRef = $state<HTMLElement | null>(null);
  let listingData = $state<any>(null);

  async function scrollToBottom(behavior: ScrollBehavior = 'smooth') {
    await tick();
    if (messagesEndRef) {
      messagesEndRef.scrollIntoView({ behavior });
    }
  }

  async function initializeChat() {
    isLoading = true;
    error = "";
    try {
      // 0. Fetch Listing Details for UI
      try {
        const lRes = await fetch(`http://localhost:8080/api/v1/listings/${listingId}`);
        if (lRes.ok) {
          const lData = await lRes.json();
          let image = null;
          if (lData.images && lData.images.length > 0) {
            const url = lData.images[0].url || lData.images[0];
            image = typeof url === 'string' && !url.startsWith('http') 
              ? 'http://localhost:8000' + url 
              : url;
          }
          listingData = { title: lData.title, image };
        }
      } catch (e) {
        console.error("Failed to fetch listing details", e);
      }

      // 0.5. Fetch Other Participant Details
      try {
        const profile = await chatService.getUserProfile(sellerId);
        otherUserName = profile.displayName || sellerId;
      } catch (e) {
        otherUserName = sellerId;
      }

      // 1. Create or get conversation
      const conv = await chatService.joinConversation(listingId, sellerId);
      conversationId = conv.id;

      // 2. Fetch history
      try {
        messages = await chatService.getMessages(conversationId) || [];
      } catch (e) {
        messages = [];
      }

      // 3. Connect WebSocket
      const wsUrl = chatService.getWebSocketUrl(conversationId);
      ws = new WebSocket(wsUrl);

      ws.onmessage = async (event) => {
        try {
          const msg = JSON.parse(event.data);
          messages = [...messages, msg];
          await scrollToBottom();
        } catch (e) {
          console.error("Failed to parse websocket message", e);
        }
      };

      ws.onerror = (e) => {
        console.error("WebSocket error", e);
      };

      ws.onclose = () => {
        console.log("WebSocket closed");
      };

    } catch (err: any) {
      error = err.message || "Failed to load chat";
    } finally {
      isLoading = false;
      await scrollToBottom('auto');
    }
  }

  onMount(() => {
    initializeChat();
  });

  onDestroy(() => {
    if (ws) {
      ws.close();
    }
  });

  async function sendMessage() {
    const text = inputMessage.trim();
    if (!text || !ws || ws.readyState !== WebSocket.OPEN) return;
    
    const payload = { type: "message", text };
    ws.send(JSON.stringify(payload));
    inputMessage = "";
  }

  function handleKeydown(e: KeyboardEvent) {
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault();
      sendMessage();
    }
  }
</script>

<div class="flex h-full flex-col overflow-hidden bg-background">
  <!-- Header -->
  <div class="flex items-center gap-2 border-b border-border/50 bg-card/50 p-3 backdrop-blur-sm">
    <button 
      class="inline-flex h-8 w-8 items-center justify-center rounded-md text-muted-foreground hover:bg-muted hover:text-foreground transition-colors"
      onclick={onBack}
      aria-label="Go back"
    >
      <svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m15 18-6-6 6-6"/></svg>
    </button>
    
    {#if listingData?.image}
      <div class="h-8 w-8 shrink-0 overflow-hidden rounded-md bg-muted">
        <img src={listingData.image} alt="Listing" class="h-full w-full object-cover" />
      </div>
    {/if}

    <div class="flex flex-col ml-1">
      <h2 class="text-sm font-medium tracking-tight leading-none truncate w-48">{listingData?.title || `Listing: ${listingId}`}</h2>
      {#if !isLoading && conversationId}
        <span class="text-[10px] text-muted-foreground mt-1">Live Chat with {otherUserName}</span>
      {/if}
    </div>
  </div>

  <!-- Messages -->
  <div class="flex-1 overflow-y-auto p-4 space-y-4 flex flex-col bg-muted/20">
    {#if isLoading}
      <div class="flex h-full items-center justify-center">
        <div class="h-5 w-5 animate-spin rounded-full border-2 border-primary border-t-transparent"></div>
      </div>
    {:else if error}
      <div class="flex h-full items-center justify-center">
        <div class="text-sm text-destructive">{error}</div>
      </div>
    {:else if messages.length === 0}
      <div class="flex h-full flex-col items-center justify-center text-center">
        <p class="text-sm font-medium text-foreground">Say hello!</p>
        <p class="text-xs text-muted-foreground mt-1">Messages are end-to-end encrypted in real time.</p>
      </div>
    {:else}
      {#each messages as msg}
        {@const isMe = msg.sender_id === userId}
        <div class={`flex w-full ${isMe ? 'justify-end' : 'justify-start'}`}>
          <div class="flex flex-col gap-1 max-w-[80%]">
            {#if !isMe}
              <span class="text-[10px] text-muted-foreground ml-1">{otherUserName}</span>
            {/if}
            <div class={`rounded-2xl px-4 py-2 text-sm ${isMe ? 'bg-primary text-primary-foreground rounded-br-sm' : 'bg-card border border-border text-foreground rounded-bl-sm'}`}>
              <p class="break-words">{msg.message_text}</p>
              <span class={`text-[9px] block mt-1 ${isMe ? 'text-primary-foreground/70' : 'text-muted-foreground'}`}>
                {new Date(msg.created_at).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })}
              </span>
            </div>
          </div>
        </div>
      {/each}
      <div bind:this={messagesEndRef}></div>
    {/if}
  </div>

  <!-- Input -->
  <div class="p-3 border-t border-border bg-card">
    <div class="flex items-end gap-2">
      <textarea
        bind:value={inputMessage}
        onkeydown={handleKeydown}
        disabled={isLoading || !!error}
        placeholder="Type a message..."
        class="flex min-h-[40px] w-full resize-none rounded-xl border border-input bg-transparent px-3 py-2.5 text-sm ring-offset-background placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50"
        rows="1"
      ></textarea>
      <button 
        onclick={sendMessage}
        disabled={!inputMessage.trim() || isLoading || !!error}
        aria-label="Send message"
        class="inline-flex h-[40px] shrink-0 items-center justify-center rounded-xl bg-primary px-4 text-sm font-medium text-primary-foreground transition-colors hover:bg-primary/90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring disabled:pointer-events-none disabled:opacity-50"
      >
        <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m22 2-7 20-4-9-9-4Z"/><path d="M22 2 11 13"/></svg>
      </button>
    </div>
  </div>
</div>
