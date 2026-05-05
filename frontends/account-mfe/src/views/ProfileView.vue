<script setup lang="ts">
import { onMounted } from 'vue'
import { Button } from '../components/ui/button'
import { useAuth } from '../composables/useAuth'

const auth = useAuth()

const passwordMask = '********'

onMounted(async () => {
  await auth.initialize()
})

async function openLoginOrSignupPage() {
  await auth.login()
}

function goToListings() {
  window.location.assign('/listings')
}

</script>

<template>
  <section class="mx-auto max-w-xl rounded-xl border border-border bg-card p-6 shadow-sm">
    <div class="flex items-center justify-between">
      <h1 class="text-xl font-semibold text-card-foreground">User Profile</h1>
    </div>

    <div v-if="!auth.state.isAuthenticated" class="mt-4 space-y-4">
      <p class="text-sm text-muted-foreground">User is not logged in.</p>
      <Button :disabled="!auth.isConfigured || auth.state.isLoading" @click="openLoginOrSignupPage">
        Login / Signup with ZITADEL
      </Button>
    </div>
    <p v-else class="mt-2 text-sm text-muted-foreground">Profile details.</p>

    <div v-if="auth.state.isAuthenticated" class="mt-6 space-y-4">
      <div class="rounded-md border border-border p-4">
        <p class="text-xs font-medium uppercase tracking-wide text-muted-foreground">Name</p>
        <p class="mt-1 text-sm text-card-foreground">{{ auth.displayName }}</p>
      </div>

      <div class="rounded-md border border-border p-4">
        <p class="text-xs font-medium uppercase tracking-wide text-muted-foreground">Email</p>
        <p class="mt-1 text-sm text-card-foreground">{{ auth.email }}</p>
      </div>

      <div class="rounded-md border border-border p-4">
        <p class="text-xs font-medium uppercase tracking-wide text-muted-foreground">Password</p>
        <p class="mt-1 text-sm text-card-foreground">{{ passwordMask }}</p>
        <p class="mt-1 text-xs text-muted-foreground">Passwords are managed by ZITADEL and cannot be shown.</p>
      </div>
    </div>

    <div v-if="auth.state.isAuthenticated" class="mt-6 flex gap-3">
      <button type="button" class="inline-flex items-center text-sm text-primary hover:underline" @click="goToListings">
        Back to home
      </button>
    </div>
  </section>
</template>
