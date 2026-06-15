<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { Button } from '@/components/ui/button'
import { useShellAuth } from '@/composables/useShellAuth'
import { ChevronUp } from 'lucide-vue-next'

const auth = useShellAuth()
let unsubscribeFromShellAuth: (() => void) | null = null

const isEditing = ref(false)
const isLoading = ref(false)
const error = ref<string | null>(null)
const successMessage = ref<string | null>(null)

// Form fields
const displayName = ref('')
const firstName = ref('')
const lastName = ref('')
const nickname = ref('')
const gender = ref('')
const language = ref('')

onMounted(async () => {
  await auth.refresh()
  unsubscribeFromShellAuth = auth.subscribeToShellAuthChanges()
})

onBeforeUnmount(() => {
  unsubscribeFromShellAuth?.()
  unsubscribeFromShellAuth = null
})

async function openLoginOrSignupPage() {
  await auth.loginWithShell()
}

function goToListings() {
  window.location.assign('/listings')
}

function startEditing() {
  displayName.value = auth.state.displayName || ''
  firstName.value = auth.state.firstName || ''
  lastName.value = auth.state.lastName || ''
  nickname.value = auth.state.nickname || ''
  gender.value = auth.state.gender || ''
  language.value = auth.state.language || ''
  isEditing.value = true
  error.value = null
  successMessage.value = null
}

function cancelEditing() {
  isEditing.value = false
  error.value = null
}

function getCookie(name: string): string {
  const needle = `${name}=`
  const parts = document.cookie.split(';')
  for (const part of parts) {
    const normalized = part.trim()
    if (normalized.startsWith(needle)) {
      return decodeURIComponent(normalized.slice(needle.length))
    }
  }
  return ''
}

async function saveProfile() {
  isLoading.value = true
  error.value = null
  successMessage.value = null

  const bffBaseUrl = ((window as any).__APP_CONFIG__?.BFF_BASE_URL || 'http://localhost:8080').trim().replace(/\/$/, '')
  const csrfToken = getCookie('csrf')

  try {
    const response = await fetch(`${bffBaseUrl}/api/v1/account/me`, {
      method: 'PATCH',
      headers: {
        'Content-Type': 'application/json',
        'X-CSRF-Token': csrfToken,
      },
      body: JSON.stringify({
        displayName: displayName.value,
        firstName: firstName.value,
        lastName: lastName.value,
        nickname: nickname.value,
        gender: gender.value,
        language: language.value,
      }),
      credentials: 'include',
    })

    if (!response.ok) {
      let message = 'Failed to update profile'
      try {
        const errJson = await response.json()
        if (errJson.message) message = errJson.message
      } catch {}
      throw new Error(message)
    }

    successMessage.value = 'Profile updated successfully!'
    isEditing.value = false
    
    // Refresh the auth state in the shell
    await auth.refresh()
  } catch (err: any) {
    error.value = err.message || 'An error occurred while saving.'
  } finally {
    isLoading.value = false
  }
}
</script>

<template>
  <section class="mx-auto max-w-xl rounded-xl border border-border bg-card p-6 shadow-sm">
    <div class="flex items-center justify-between mb-6">
      <h1 class="text-xl font-semibold text-card-foreground">User Profile</h1>
      <div class="flex items-center space-x-2">
        <Button 
          v-if="auth.state.isAuthenticated && !isEditing" 
          variant="outline" 
          size="sm" 
          @click="startEditing"
        >
          Edit Profile
        </Button>
        <button class="text-muted-foreground hover:text-foreground transition-colors p-1" @click="goToListings">
          <ChevronUp class="w-5 h-5" />
        </button>
      </div>
    </div>

    <!-- Loading / Info messages -->
    <div v-if="successMessage" class="mb-4 p-3 rounded-md bg-emerald-500/10 border border-emerald-500/20 text-emerald-500 text-sm">
      {{ successMessage }}
    </div>
    <div v-if="error" class="mb-4 p-3 rounded-md bg-destructive/10 border border-destructive/20 text-destructive text-sm">
      {{ error }}
    </div>

    <div v-if="!auth.state.isAuthenticated" class="mt-4 space-y-4">
      <p class="text-sm text-muted-foreground">User is not logged in.</p>
      <Button :disabled="!auth.canLogin || auth.state.isLoading" @click="openLoginOrSignupPage">
        Login from app shell
      </Button>
    </div>
    <p v-else class="text-sm text-muted-foreground mb-6">Profile details loaded directly from Zitadel UserInfo.</p>

    <!-- VIEW MODE -->
    <div v-if="auth.state.isAuthenticated && !isEditing" class="space-y-4">
      <div class="flex h-20 w-20 items-center justify-center rounded-full bg-primary/10 mb-6 mx-auto">
        <span class="text-2xl font-medium text-primary">{{ auth.state.initials }}</span>
      </div>

      <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
        <!-- Display Name -->
        <div class="rounded-md border border-border bg-background p-4 md:col-span-2">
          <p class="text-xs font-medium uppercase tracking-wide text-muted-foreground">Display Name</p>
          <p class="mt-1 text-sm font-medium text-card-foreground">{{ auth.state.displayName || 'Not provided' }}</p>
        </div>

        <!-- Email -->
        <div class="rounded-md border border-border bg-background p-4 md:col-span-2">
          <p class="text-xs font-medium uppercase tracking-wide text-muted-foreground">Email</p>
          <p class="mt-1 text-sm font-medium text-card-foreground">{{ auth.state.email || 'Not provided' }}</p>
        </div>

        <!-- First Name -->
        <div class="rounded-md border border-border bg-background p-4">
          <p class="text-xs font-medium uppercase tracking-wide text-muted-foreground">First Name</p>
          <p class="mt-1 text-sm font-medium text-card-foreground">{{ auth.state.firstName || 'Not provided' }}</p>
        </div>

        <!-- Last Name -->
        <div class="rounded-md border border-border bg-background p-4">
          <p class="text-xs font-medium uppercase tracking-wide text-muted-foreground">Last Name</p>
          <p class="mt-1 text-sm font-medium text-card-foreground">{{ auth.state.lastName || 'Not provided' }}</p>
        </div>

        <!-- Nickname -->
        <div class="rounded-md border border-border bg-background p-4">
          <p class="text-xs font-medium uppercase tracking-wide text-muted-foreground">Nickname</p>
          <p class="mt-1 text-sm font-medium text-card-foreground">{{ auth.state.nickname || 'Not provided' }}</p>
        </div>

        <!-- Gender -->
        <div class="rounded-md border border-border bg-background p-4">
          <p class="text-xs font-medium uppercase tracking-wide text-muted-foreground">Gender</p>
          <p class="mt-1 text-sm font-medium text-card-foreground capitalize">{{ auth.state.gender || 'Not provided' }}</p>
        </div>

        <!-- Language -->
        <div class="rounded-md border border-border bg-background p-4 md:col-span-2">
          <p class="text-xs font-medium uppercase tracking-wide text-muted-foreground">Language / Locale</p>
          <p class="mt-1 text-sm font-medium text-card-foreground uppercase">{{ auth.state.language || 'Not provided' }}</p>
        </div>
      </div>
    </div>

    <!-- EDIT MODE -->
    <form v-if="auth.state.isAuthenticated && isEditing" @submit.prevent="saveProfile" class="space-y-4">
      <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
        <!-- Display Name -->
        <div class="rounded-md border border-border bg-background p-4 md:col-span-2">
          <label for="display-name" class="text-xs font-medium uppercase tracking-wide text-muted-foreground">Display Name</label>
          <input 
            id="display-name" 
            v-model="displayName" 
            type="text" 
            required
            class="w-full mt-1 px-3 py-2 border border-border rounded-md bg-background text-card-foreground text-sm focus:outline-none focus:ring-1 focus:ring-ring focus:border-ring transition-all"
          />
        </div>

        <!-- Email (Disabled) -->
        <div class="rounded-md border border-border bg-background/50 p-4 md:col-span-2 opacity-80 cursor-not-allowed">
          <p class="text-xs font-medium uppercase tracking-wide text-muted-foreground">Email (Managed by Identity Provider)</p>
          <p class="mt-1 text-sm font-medium text-muted-foreground">{{ auth.state.email || 'Not provided' }}</p>
        </div>

        <!-- First Name -->
        <div class="rounded-md border border-border bg-background p-4">
          <label for="first-name" class="text-xs font-medium uppercase tracking-wide text-muted-foreground">First Name</label>
          <input 
            id="first-name" 
            v-model="firstName" 
            type="text" 
            required
            class="w-full mt-1 px-3 py-2 border border-border rounded-md bg-background text-card-foreground text-sm focus:outline-none focus:ring-1 focus:ring-ring focus:border-ring transition-all"
          />
        </div>

        <!-- Last Name -->
        <div class="rounded-md border border-border bg-background p-4">
          <label for="last-name" class="text-xs font-medium uppercase tracking-wide text-muted-foreground">Last Name</label>
          <input 
            id="last-name" 
            v-model="lastName" 
            type="text" 
            required
            class="w-full mt-1 px-3 py-2 border border-border rounded-md bg-background text-card-foreground text-sm focus:outline-none focus:ring-1 focus:ring-ring focus:border-ring transition-all"
          />
        </div>

        <!-- Nickname -->
        <div class="rounded-md border border-border bg-background p-4">
          <label for="nickname" class="text-xs font-medium uppercase tracking-wide text-muted-foreground">Nickname</label>
          <input 
            id="nickname" 
            v-model="nickname" 
            type="text" 
            class="w-full mt-1 px-3 py-2 border border-border rounded-md bg-background text-card-foreground text-sm focus:outline-none focus:ring-1 focus:ring-ring focus:border-ring transition-all"
          />
        </div>

        <!-- Gender -->
        <div class="rounded-md border border-border bg-background p-4">
          <label for="gender" class="text-xs font-medium uppercase tracking-wide text-muted-foreground">Gender</label>
          <select 
            id="gender" 
            v-model="gender" 
            class="w-full mt-1 px-3 py-2 border border-border rounded-md bg-background text-card-foreground text-sm focus:outline-none focus:ring-1 focus:ring-ring focus:border-ring transition-all"
          >
            <option value="">Not specified</option>
            <option value="male">Male</option>
            <option value="female">Female</option>
            <option value="diverse">Diverse</option>
          </select>
        </div>

        <!-- Language -->
        <div class="rounded-md border border-border bg-background p-4 md:col-span-2">
          <label for="language" class="text-xs font-medium uppercase tracking-wide text-muted-foreground">Language / Locale</label>
          <select 
            id="language" 
            v-model="language" 
            class="w-full mt-1 px-3 py-2 border border-border rounded-md bg-background text-card-foreground text-sm focus:outline-none focus:ring-1 focus:ring-ring focus:border-ring transition-all"
          >
            <option value="">Not specified</option>
            <option value="en">English (en)</option>
            <option value="de">Deutsch (de)</option>
            <option value="fr">Français (fr)</option>
            <option value="es">Español (es)</option>
            <option value="it">Italiano (it)</option>
          </select>
        </div>
      </div>

      <!-- Action buttons -->
      <div class="flex items-center justify-end space-x-2 pt-4 border-t border-border">
        <Button type="button" variant="outline" :disabled="isLoading" @click="cancelEditing">
          Cancel
        </Button>
        <Button type="submit" :disabled="isLoading">
          {{ isLoading ? 'Saving...' : 'Save Changes' }}
        </Button>
      </div>
    </form>
  </section>
</template>
