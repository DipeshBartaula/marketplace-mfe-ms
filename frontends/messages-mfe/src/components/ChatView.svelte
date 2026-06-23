<script lang="ts">
  import { onMount, onDestroy } from 'svelte';
  import ChatRoom from './ChatRoom.svelte';
  import { chatService } from '../services/chatService';
  
  let { authProps = {} } = $props();

  let isAuthenticated = $state(false);
  let isLoading = $state(true);
  let userId = $state<string | undefined>(undefined);
  let chats = $state<any[]>([]);
  let error = $state("");
  let activeListingId = $state<string | null>(null);
  let activeSellerId = $state<string | null>(null);

  let unsubscribe: (() => void) | null = null;

  function updateAuthState() {
    if (authProps && authProps.getAuthSnapshot) {
      const snapshot = authProps.getAuthSnapshot();
      isAuthenticated = snapshot.isAuthenticated;
      isLoading = snapshot.isLoading;
      userId = snapshot.userId;
    }
    if (authProps && authProps.initialChatListingId) {
      activeListingId = authProps.initialChatListingId;
      activeSellerId = authProps.initialChatSellerId || null;
    }
  }

  $effect(() => {
    if (authProps.initialChatListingId) {
      activeListingId = authProps.initialChatListingId;
      activeSellerId = authProps.initialChatSellerId || null;
    } else {
      // If the props were cleared (e.g. widget was closed and re-opened), reset the view
      activeListingId = null;
      activeSellerId = null;
    }
  });

  onMount(() => {
    updateAuthState();
    if (authProps && authProps.subscribeToAuthChanges) {
      unsubscribe = authProps.subscribeToAuthChanges(() => {
        updateAuthState();
        if (isAuthenticated && !activeListingId) {
          fetchChats();
        }
      });
    }

    if (isAuthenticated && !activeListingId) {
      fetchChats();
    }
  });

  onDestroy(() => {
    if (unsubscribe) {
      unsubscribe();
    }
  });

  async function fetchChats() {
    if (!userId) return;
    isLoading = true;
    error = "";
    try {
      const chatsList = await chatService.getConversations();
      
      // Fetch listing details for each chat to show images and titles
      chats = await Promise.all(chatsList.map(async (chat: any) => {
        try {
          const lRes = await fetch(`http://localhost:8080/api/v1/listings/${chat.listing_id}`);
          if (lRes.ok) {
            const lData = await lRes.json();
            chat.listingTitle = lData.title;
            if (lData.images && lData.images.length > 0) {
              const url = lData.images[0].url || lData.images[0];
              chat.listingImage = typeof url === 'string' && !url.startsWith('http') 
                ? 'http://localhost:8000' + url 
                : url;
            }
          }
        } catch (e) {
          console.error("Failed to fetch listing details for chat", e);
        }

        const otherUserId = chat.buyer_id === userId ? chat.seller_id : chat.buyer_id;
        try {
          const profile = await chatService.getUserProfile(otherUserId);
          chat.otherUserName = profile.displayName || otherUserId;
        } catch (e) {
          chat.otherUserName = otherUserId;
        }

        return chat;
      }));
    } catch (err: any) {
      error = err.message || "Failed to load chats";
      chats = [];
    } finally {
      isLoading = false;
    }
  }

  function openChat(listingId: string, sellerId: string) {
    activeListingId = listingId;
    activeSellerId = sellerId;
  }

  function closeChat() {
    activeListingId = null;
    activeSellerId = null;
    fetchChats();
  }

</script>

{#if activeListingId && userId}
  <ChatRoom 
    listingId={activeListingId} 
    sellerId={activeSellerId || ''}
    userId={userId}
    onBack={closeChat}
  />
{:else}
  <div class="flex h-full flex-col overflow-hidden">
    <div class="border-b border-border/50 bg-card/50 p-4 backdrop-blur-sm">
      <h2 class="text-lg font-medium tracking-tight">Messages</h2>
    </div>

    <div class="flex-1 overflow-y-auto p-2">
      {#if isLoading}
        <div class="flex h-full items-center justify-center">
          <div class="h-5 w-5 animate-spin rounded-full border-2 border-primary border-t-transparent"></div>
        </div>
      {:else if !isAuthenticated}
        <div class="flex h-full flex-col items-center justify-center p-6 text-center space-y-4">
          <p class="text-sm text-muted-foreground">Please login to view your messages.</p>
          <button 
            class="inline-flex h-9 items-center justify-center whitespace-nowrap rounded-md bg-primary px-4 py-2 text-sm font-medium text-primary-foreground shadow transition-colors hover:bg-primary/90"
            onclick={() => authProps.login?.()}
          >
            Login
          </button>
        </div>
      {:else if error}
        <div class="p-4 text-sm text-destructive">{error}</div>
      {:else if chats.length === 0}
        <div class="flex h-full flex-col items-center justify-center p-6 text-center">
          <div class="rounded-full bg-muted p-3 mb-3">
            <svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="text-muted-foreground"><path d="m3 21 1.9-5.7a8.5 8.5 0 1 1 3.8 3.8z"/></svg>
          </div>
          <p class="text-sm font-medium">No messages yet</p>
          <p class="text-xs text-muted-foreground mt-1">When you contact a seller, your chat will appear here.</p>
        </div>
      {:else}
        <div class="space-y-1">
          {#each chats as chat}
            <button 
              class="w-full flex items-start gap-3 rounded-xl p-3 text-left transition-colors hover:bg-accent/50 cursor-pointer"
              onclick={() => openChat(chat.listing_id, chat.buyer_id === userId ? chat.seller_id : chat.buyer_id)}
            >
              <div class="relative mt-1 flex h-10 w-10 shrink-0 items-center justify-center rounded-full bg-primary/10 text-primary">
                {#if chat.listingImage}
                  <img src={chat.listingImage} alt="Listing" class="h-full w-full object-cover" />
                {:else}
                  <span class="text-sm font-medium">{(chat.listingTitle || chat.listing_id || 'U').charAt(0).toUpperCase()}</span>
                {/if}
              </div>
              <div class="flex flex-1 flex-col overflow-hidden">
                <div class="flex items-center justify-between">
                  <span class="truncate font-medium text-sm">{chat.listingTitle || `Listing: ${chat.listing_id}`}</span>
                  <span class="shrink-0 text-[10px] text-muted-foreground">{chat.last_message_at ? new Date(chat.last_message_at).toLocaleDateString() : ''}</span>
                </div>
                <span class="truncate text-xs text-muted-foreground mt-0.5">{chat.otherUserName}</span>
              </div>
            </button>
          {/each}
        </div>
      {/if}
    </div>
  </div>
{/if}
