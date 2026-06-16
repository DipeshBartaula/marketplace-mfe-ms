<script setup lang="ts">
import { ref, watch, onUnmounted, nextTick } from 'vue'
import { MessageCircle, X } from 'lucide-vue-next'
import { Button } from '@/components/ui/button'
import { useAuth } from '@/composables/useAuth'
import { loadMessagesMicroApp } from '@/qiankun'

const auth = useAuth()
const isChatOpen = ref(false)
const messagesContainer = ref<HTMLElement | null>(null)
let microApp: any = null

let initialChatListingId = ref<string | undefined>(undefined)
let initialChatSellerId = ref<string | undefined>(undefined)

function toggleChatWidget() {
  if (!auth.state.isAuthenticated) {
    if (!auth.isConfigured || auth.state.isLoading) return
    void auth.login()
    return
  }
  isChatOpen.value = !isChatOpen.value
}

function closeChatWidget() {
  isChatOpen.value = false
  initialChatListingId.value = undefined
  initialChatSellerId.value = undefined
  if (microApp && microApp.update) {
    microApp.update({ initialChatListingId: undefined, initialChatSellerId: undefined })
  }
}

watch(isChatOpen, async (isOpen) => {
  if (isOpen && auth.state.isAuthenticated) {
    await nextTick()
    if (messagesContainer.value) {
      if (!microApp) {
        microApp = loadMessagesMicroApp(messagesContainer.value, initialChatListingId.value, initialChatSellerId.value)
      } else if (microApp.update) {
        microApp.update({ initialChatListingId: initialChatListingId.value, initialChatSellerId: initialChatSellerId.value })
      }
    }
  }
})

watch(() => auth.state.isAuthenticated, (isAuthenticated) => {
  if (!isAuthenticated && isChatOpen.value) {
    isChatOpen.value = false
  }
})

const handleOpenChat = (event: Event) => {
  const customEvent = event as CustomEvent
  initialChatListingId.value = customEvent.detail?.listingId
  initialChatSellerId.value = customEvent.detail?.sellerId
  if (!auth.state.isAuthenticated) {
    void auth.login()
    return
  }
  isChatOpen.value = true
}

import { onMounted } from 'vue'

onMounted(() => {
  window.addEventListener('open-chat', handleOpenChat)
})

onUnmounted(() => {
  window.removeEventListener('open-chat', handleOpenChat)
  if (microApp) {
    microApp.unmount()
  }
})
</script>

<template>
  <aside id="slot-chat-widget" aria-label="Chat widget slot">
    <section
      v-show="isChatOpen"
      class="fixed bottom-24 right-4 z-50 h-[min(70vh,34rem)] w-[min(92vw,24rem)] overflow-hidden rounded-2xl border border-border bg-card shadow-2xl sm:bottom-28 sm:right-6"
    >
      <header class="flex items-center justify-between border-b border-border px-3 py-2">
        <span class="inline-flex size-8 items-center justify-center rounded-full bg-primary/10 text-primary">
          <MessageCircle class="size-4" />
        </span>
        <Button variant="ghost" size="icon-sm" aria-label="Close chat" @click="closeChatWidget">
          <X class="size-4" />
        </Button>
      </header>
      <div id="slot-chat-messages" class="h-[calc(100%-3.25rem)] bg-background relative">
        <div
          ref="messagesContainer"
          id="messages-mfe-viewport"
          class="absolute inset-0"
        />
      </div>
    </section>

    <Button
      class="fixed bottom-4 right-4 z-50 rounded-full shadow-lg sm:bottom-6 sm:right-6"
      size="icon-lg"
      aria-label="Open chat"
      :aria-expanded="isChatOpen"
      aria-controls="slot-chat-messages"
      @click="toggleChatWidget"
    >
      <MessageCircle class="size-5" />
    </Button>
  </aside>
</template>

