<script setup lang="ts">
import { onMounted } from 'vue'
import { ensureQiankunStarted } from '../qiankun'

onMounted(() => {
  ensureQiankunStarted()
})
</script>

<template>
  <main id="slot-main-mfe" class="min-h-[calc(100vh-12rem)]">
    <section class="rounded-xl border border-border bg-card p-3 shadow-sm sm:p-4">
      <div id="subapp-viewport" class="min-h-[55vh] rounded-lg bg-background"></div>
    </section>
  </main>
</template>
