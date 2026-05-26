<script setup lang="ts">
import { onMounted } from 'vue'
import { ensureQiankunStarted } from '../qiankun'

onMounted(() => {
  ensureQiankunStarted()
})
</script>

<template>
  <main id="slot-main-mfe" class="min-h-[calc(100vh-12rem)]">
    <section class="container mx-auto mt-8">
      <div id="subapp-viewport" class="min-h-[55vh] rounded-lg bg-background"></div>
    </section>
  </main>
</template>
