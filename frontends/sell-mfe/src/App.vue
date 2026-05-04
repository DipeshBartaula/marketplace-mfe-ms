<script setup lang="ts">
import { Button } from '@/components/ui/button'
</script>

<template>
  <div class="flex flex-col gap-4 rounded-lg border border-border bg-card p-6 text-card-foreground shadow-sm">
    <p class="text-lg font-medium text-foreground">This is sell Vue MFE.</p>
    <p class="text-sm text-muted-foreground">shadcn-vue UI is wired through Tailwind CSS v4 and PostCSS.</p>
    <div class="flex flex-wrap gap-2">
      <Button>Primary</Button>
      <Button variant="outline">Outline</Button>
    </div>
  </div>
</template>
