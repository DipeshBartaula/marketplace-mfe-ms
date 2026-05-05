<script setup lang="ts">
import { RouterView } from 'vue-router'
import ChatWidgetShell from '@/components/shell/ChatWidgetShell.vue'
import OidcConfigNotice from '@/components/shell/OidcConfigNotice.vue'
import ShellHeader from '@/components/shell/ShellHeader.vue'
</script>

<template>
  <div class="min-h-screen bg-background text-foreground">
    <ShellHeader />

    <main id="slot-main-layout" class="mx-auto w-full max-w-7xl px-4 pb-28 pt-4 sm:px-6 lg:px-8">
      <OidcConfigNotice />
      <RouterView />
    </main>

    <ChatWidgetShell />
  </div>
</template>
