<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuth } from '@/composables/useAuth'

const auth = useAuth()
const router = useRouter()
const error = ref<string | null>(null)

onMounted(async () => {
  try {
    const returnTo = await auth.completeLogin()
    await router.replace(returnTo)
  } catch (callbackError) {
    error.value = callbackError instanceof Error ? callbackError.message : 'Login callback failed'
  }
})
</script>

<template>
  <section class="mx-auto max-w-xl rounded-xl border border-border bg-card p-6 shadow-sm">
    <h1 class="text-base font-semibold text-card-foreground">Signing you in...</h1>
    <p class="mt-2 text-sm text-muted-foreground">Completing ZITADEL authentication.</p>
    <p v-if="error" class="mt-3 text-sm text-destructive">{{ error }}</p>
    <RouterLink v-if="error" to="/listings" class="mt-4 inline-block text-sm text-primary hover:underline">
      Return to listings
    </RouterLink>
  </section>
</template>
