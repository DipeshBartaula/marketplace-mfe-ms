<script setup lang="ts">
import { useAuth } from '@/composables/useAuth'

const auth = useAuth()
</script>

<template>
  <p
    v-if="!auth.isConfigured"
    class="mb-3 rounded-md border border-border bg-card px-3 py-2 text-xs text-muted-foreground"
  >
    OIDC not configured. Set `OIDC_AUTHORITY` and `OIDC_CLIENT_ID` in environment.
  </p>
</template>

