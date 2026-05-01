<script setup lang="ts">
import { onMounted } from 'vue'
import { ensureQiankunStarted } from '../qiankun'

onMounted(() => {
  ensureQiankunStarted()
})
</script>

<template>
  <main class="micro-app-host">
    <div id="subapp-viewport"></div>
  </main>
</template>

<style scoped>
.micro-app-host {
  min-height: 60vh;
  padding: 1rem 0;
}

#subapp-viewport {
  min-height: 50vh;
}
</style>
