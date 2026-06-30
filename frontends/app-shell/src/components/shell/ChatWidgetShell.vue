<script setup lang="ts">
import { computed } from 'vue'
import { MessageCircle, X } from 'lucide-vue-next'
import { Button } from '@/components/ui/button'
import { useAuth } from '@/composables/useAuth'
import { useChatWidgetHost } from '@/composables/useChatWidgetHost'

const auth = useAuth()
const chatWidgetHost = useChatWidgetHost()
const isChatOpen = computed(() => chatWidgetHost.state.isOpen)
const unreadCount = computed(() => chatWidgetHost.state.unreadCount)

async function onAuthClick() {
  if (!auth.isConfigured || auth.state.isLoading) return
  await auth.login()
}

function toggleChatWidget() {
  if (isChatOpen.value) {
    chatWidgetHost.closeChatWidget()
    return
  }
  chatWidgetHost.openChatWidget()
}

function closeChatWidget() {
  chatWidgetHost.closeChatWidget()
}
</script>

<template>
  <aside id="slot-chat-widget" aria-label="Chat widget slot">
    <section
      :class="[
        'fixed bottom-24 right-4 z-50 h-[min(70vh,36rem)] w-[min(94vw,30rem)] overflow-hidden rounded-2xl border border-border bg-card shadow-2xl transition-all duration-200 sm:bottom-28 sm:right-6',
        isChatOpen ? 'pointer-events-auto translate-y-0 opacity-100' : 'pointer-events-none translate-y-4 opacity-0',
      ]"
    >
      <header class="flex items-center justify-between border-b border-border px-3 py-2">
        <div class="flex items-center gap-3">
          <span class="inline-flex size-8 items-center justify-center rounded-full bg-primary/10 text-primary">
            <MessageCircle class="size-4" />
          </span>
          <div>
            <p class="text-sm font-semibold text-foreground">Messages</p>
            <p class="text-xs text-muted-foreground">Chat about listings</p>
          </div>
        </div>
        <Button variant="ghost" size="icon-sm" aria-label="Close chat" @click="closeChatWidget">
          <X class="size-4" />
        </Button>
      </header>
      <div id="slot-chat-messages" class="h-[calc(100%-3.25rem)] bg-background">
        <div id="messages-mfe-viewport" class="relative h-full w-full" :class="auth.state.isAuthenticated ? '' : 'hidden'" />
        <div v-if="!auth.state.isAuthenticated" class="flex h-full items-center justify-center px-6 text-center">
          <div class="space-y-3">
            <p class="text-sm text-muted-foreground">Please login to view your chat.</p>
            <Button
              size="sm"
              :disabled="!auth.isConfigured || auth.state.isLoading"
              @click="onAuthClick"
            >
              Login
            </Button>
          </div>
        </div>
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
      <span
        v-if="unreadCount > 0"
        class="absolute -right-1 -top-1 min-w-5 rounded-full bg-[#8C2323] px-1.5 py-0.5 text-[11px] font-semibold leading-none text-white"
      >
        {{ unreadCount > 99 ? '99+' : unreadCount }}
      </span>
    </Button>
  </aside>
</template>
