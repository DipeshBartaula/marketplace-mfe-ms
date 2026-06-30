<script setup lang="ts">
import { onBeforeUnmount, onMounted, useTemplateRef } from 'vue'
import { Button } from '@/components/ui/button'
import { useShellAuth } from '@/composables/useShellAuth'

const {
  state: authState,
  form,
  initials,
  avatarPreviewUrl,
  canLogin,
  canSave,
  refresh,
  loginWithShell,
  saveProfile,
  setPendingAvatar,
  subscribeToShellAuthChanges,
} = useShellAuth()

const photoInput = useTemplateRef<HTMLInputElement>('photoInput')
let unsubscribeFromShellAuth: (() => void) | null = null

onMounted(async () => {
  await refresh()
  unsubscribeFromShellAuth = subscribeToShellAuthChanges()
})

onBeforeUnmount(() => {
  unsubscribeFromShellAuth?.()
  unsubscribeFromShellAuth = null
})

async function openLoginOrSignupPage() {
  await loginWithShell()
}

async function handleSave() {
  await saveProfile()
}

function goToListings() {
  window.location.assign('/listings')
}

function openPhotoPicker() {
  photoInput.value?.click()
}

function handlePhotoSelected(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0] ?? null
  setPendingAvatar(file)
  input.value = ''
}
</script>

<template>
  <section class="mx-auto max-w-2xl rounded-xl border border-border bg-card p-6 shadow-sm">
    <h1 class="text-lg font-semibold text-foreground">Profile</h1>
    <p class="mt-1 text-sm text-muted-foreground">Update your photo and account details.</p>

    <div v-if="!authState.isAuthenticated" class="mt-6 space-y-4">
      <p class="text-sm text-muted-foreground">Sign in to view and edit your profile.</p>
      <Button :disabled="!canLogin || authState.isLoading" @click="openLoginOrSignupPage">
        {{ authState.isLoading ? 'Loading…' : 'Sign in' }}
      </Button>
    </div>

    <div v-else class="mt-6 space-y-6">
      <div class="flex items-start gap-4">
        <div class="shrink-0">
          <label class="text-sm font-medium text-card-foreground">Photo</label>
          <button
            type="button"
            aria-label="Upload profile photo"
            class="group relative mt-1 flex h-16 w-16 items-center justify-center overflow-hidden rounded-full bg-emerald-600 text-lg font-semibold text-white"
            @click="openPhotoPicker"
          >
            <img
              v-if="avatarPreviewUrl"
              :src="avatarPreviewUrl"
              alt=""
              class="h-full w-full object-cover"
            />
            <span v-else aria-hidden="true">{{ initials }}</span>
            <span
              class="absolute inset-0 flex items-center justify-center bg-black/45 text-xs font-medium text-white opacity-0 transition-opacity group-hover:opacity-100"
            >
              Upload
            </span>
          </button>
          <input
            ref="photoInput"
            type="file"
            accept="image/*"
            class="hidden"
            @change="handlePhotoSelected"
          />
          <p class="mt-1.5 max-w-[4.5rem] text-xs leading-snug text-muted-foreground">JPG or PNG, max 500 KB</p>
        </div>

        <div class="min-w-0 flex-1 space-y-4">
          <div>
            <label class="text-sm font-medium text-card-foreground">Username</label>
            <input
              v-model="form.username"
              type="text"
              autocomplete="username"
              class="mt-1 w-full rounded-md border border-input bg-background px-3 py-2 text-sm text-card-foreground"
            />
          </div>
          <div>
            <label class="text-sm font-medium text-card-foreground">Email</label>
            <input
              :value="authState.email"
              type="email"
              readonly
              class="mt-1 w-full cursor-not-allowed rounded-md border border-input bg-muted px-3 py-2 text-sm text-muted-foreground"
            />
          </div>
        </div>
      </div>

      <div class="grid gap-4 sm:grid-cols-2">
        <div>
          <label class="text-sm font-medium text-card-foreground">First name</label>
          <input
            v-model="form.firstName"
            type="text"
            class="mt-1 w-full rounded-md border border-input bg-background px-3 py-2 text-sm text-card-foreground"
          />
        </div>
        <div>
          <label class="text-sm font-medium text-card-foreground">Last name</label>
          <input
            v-model="form.lastName"
            type="text"
            class="mt-1 w-full rounded-md border border-input bg-background px-3 py-2 text-sm text-card-foreground"
          />
        </div>
      </div>

      <div class="grid gap-4 sm:grid-cols-2">
        <div>
          <label class="text-sm font-medium text-card-foreground">Nickname</label>
          <input
            v-model="form.nickname"
            type="text"
            class="mt-1 w-full rounded-md border border-input bg-background px-3 py-2 text-sm text-card-foreground"
          />
        </div>
        <div>
          <label class="text-sm font-medium text-card-foreground">Display name</label>
          <input
            v-model="form.displayName"
            type="text"
            class="mt-1 w-full rounded-md border border-input bg-background px-3 py-2 text-sm text-card-foreground"
          />
        </div>
      </div>

      <div class="grid gap-4 sm:grid-cols-2">
        <div>
          <label class="text-sm font-medium text-card-foreground">Gender</label>
          <select
            v-model="form.gender"
            class="mt-1 w-full rounded-md border border-input bg-background px-3 py-2 text-sm text-card-foreground"
          >
            <option value="">Select gender</option>
            <option value="male">Male</option>
            <option value="female">Female</option>
            <option value="diverse">Diverse</option>
          </select>
        </div>
        <div>
          <label class="text-sm font-medium text-card-foreground">Language</label>
          <select
            v-model="form.language"
            class="mt-1 w-full rounded-md border border-input bg-background px-3 py-2 text-sm text-card-foreground"
          >
            <option value="">Select language</option>
            <option value="en">English</option>
            <option value="de">German</option>
            <option value="fr">French</option>
          </select>
        </div>
      </div>

      <p v-if="authState.error" class="text-sm text-destructive">{{ authState.error }}</p>

      <div class="flex items-center justify-between gap-3">
        <button type="button" class="inline-flex items-center text-sm text-primary hover:underline" @click="goToListings">
          Back to home
        </button>
        <Button :disabled="!canSave || authState.isSaving" @click="handleSave">
          {{ authState.isSaving ? 'Saving…' : 'Save' }}
        </Button>
      </div>
    </div>
  </section>
</template>
