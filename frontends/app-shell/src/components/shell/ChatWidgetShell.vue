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
}

watch(isChatOpen, async (isOpen) => {
  if (isOpen && auth.state.isAuthenticated && !microApp) {
    await nextTick()
    if (messagesContainer.value) {
      microApp = loadMessagesMicroApp(messagesContainer.value)
    }
  }
})

watch(() => auth.state.isAuthenticated, (isAuthenticated) => {
  if (!isAuthenticated && isChatOpen.value) {
    isChatOpen.value = false
  }
})

onUnmounted(() => {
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
      <div id="slot-chat-messages" class="h-[calc(100%-3.25rem)] bg-background">
        <div
          ref="messagesContainer"
          id="messages-mfe-viewport"
          class="h-full w-full"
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

