<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { Moon, Sun, Plus } from 'lucide-vue-next'
import { RouterLink } from 'vue-router'
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { useAuth } from '@/composables/useAuth'
import { useTheme } from '@/composables/useTheme'

const auth = useAuth()
const { avatarPreviewUrl } = auth
const theme = useTheme()
const isDarkTheme = computed(() => theme.isDark.value)
const isProfileMenuOpen = ref(false)
const profileMenuRoot = ref<HTMLElement | null>(null)

function navigateTo(path: string) {
  window.location.assign(path)
}

onMounted(() => {
  void auth.initialize()
  theme.initializeThemeMode()
  document.addEventListener('click', handleOutsideProfileMenuClick)
})

onBeforeUnmount(() => {
  document.removeEventListener('click', handleOutsideProfileMenuClick)
})

const authButtonText = computed(() => {
  if (!auth.isConfigured) return 'Auth Setup'
  if (auth.state.isLoading) return 'Loading...'
  return auth.state.isAuthenticated ? auth.displayName.value : 'Sign in'
})

const profileEmail = computed(() => {
  const maybeEmail = auth.state.user?.email
  return typeof maybeEmail === 'string' && maybeEmail.length > 0 ? maybeEmail : ''
})

async function onAuthClick() {
  if (!auth.isConfigured || auth.state.isLoading) return

  if (auth.state.isAuthenticated) {
    isProfileMenuOpen.value = !isProfileMenuOpen.value
    return
  }
  await auth.login()
}

function handleOutsideProfileMenuClick(event: MouseEvent) {
  if (!isProfileMenuOpen.value) return
  const target = event.target as Node | null
  if (target && profileMenuRoot.value?.contains(target)) return
  isProfileMenuOpen.value = false
}

async function goToAccount() {
  isProfileMenuOpen.value = false
  navigateTo('/account')
}

async function goToAddProduct() {
  isProfileMenuOpen.value = false
  if (!auth.isConfigured || auth.state.isLoading) return

  if (auth.state.isAuthenticated) {
    navigateTo('/listings/add')
    return
  }

  await auth.login()
}

async function goToMyListings() {
  isProfileMenuOpen.value = false
  navigateTo('/listings/my-listings')
}

async function goToFavorites() {
  isProfileMenuOpen.value = false
  navigateTo('/listings/favorites')
}

async function onLogoutClick() {
  isProfileMenuOpen.value = false
  await auth.logout()
}

function toggleThemeMode() {
  theme.setThemeMode(isDarkTheme.value ? 'light' : 'dark')
}
</script>

<template>
  <header
    class="sticky top-0 z-40 border-b border-border/80 bg-background/95 backdrop-blur supports-[backdrop-filter]:bg-background/80"
  >
    <div class="mx-auto flex h-16 w-full max-w-7xl items-center gap-3 px-4 sm:px-6 lg:px-8">
      <RouterLink to="/listings" class="shrink-0 text-lg font-semibold tracking-tight text-foreground">
        2ndMarket
      </RouterLink>

      <div class="min-w-0 flex-1">
        <label for="shell-search" class="sr-only">Search</label>
        <Input
          id="shell-search"
          type="search"
          placeholder="Search for thrifting..."
          class="h-10 bg-background text-sm"
        />
      </div>

      <Button
        variant="secondary"
        class="h-10 gap-2 bg-card text-card-foreground inline-flex"
        @click="goToAddProduct"
        aria-label="Create a listing"
      >
        <Plus class="size-4" />
        <span>Create</span>
      </Button>

      <Button
        variant="outline"
        size="icon"
        class="h-10 w-10 bg-card text-card-foreground"
        :aria-label="isDarkTheme ? 'Switch to light mode' : 'Switch to dark mode'"
        @click="toggleThemeMode"
      >
        <Sun v-if="isDarkTheme" class="size-4" />
        <Moon v-else class="size-4" />
      </Button>

      <div ref="profileMenuRoot" class="relative">
        <Button
          variant="outline"
          class="h-10 gap-2 bg-card text-card-foreground"
          :disabled="!auth.isConfigured || auth.state.isLoading"
          @click="onAuthClick"
        >
          <Avatar v-if="auth.state.isAuthenticated" class="size-6">
            <AvatarImage v-if="avatarPreviewUrl" :src="avatarPreviewUrl" alt="Profile photo" />
            <AvatarFallback class="text-xs font-semibold text-muted-foreground">
              {{ auth.initials }}
            </AvatarFallback>
          </Avatar>
          <span :class="auth.state.isAuthenticated ? 'max-w-36 truncate' : ''">{{ authButtonText }}</span>
        </Button>

        <div
          v-if="auth.state.isAuthenticated && isProfileMenuOpen"
          class="absolute right-0 z-50 mt-2 w-72 overflow-hidden rounded-xl border border-border bg-popover text-popover-foreground shadow-lg"
        >
          <div class="flex items-center gap-3 border-b border-border bg-muted/30 px-4 py-4">
            <Avatar class="size-10 shrink-0">
              <AvatarImage v-if="avatarPreviewUrl" :src="avatarPreviewUrl" alt="Profile photo" />
              <AvatarFallback class="text-sm font-semibold text-muted-foreground">
                {{ auth.initials }}
              </AvatarFallback>
            </Avatar>
            <div class="min-w-0">
              <p class="truncate text-sm font-semibold text-foreground">{{ auth.displayName }}</p>
              <p v-if="profileEmail" class="truncate text-xs text-muted-foreground">{{ profileEmail }}</p>
            </div>
          </div>
          <div class="space-y-1 p-2">
            <Button
              size="sm"
              variant="ghost"
              class="w-full justify-start rounded-lg px-3 py-2 text-left text-sm text-foreground hover:bg-accent"
              @click="goToMyListings"
            >
              My listings
            </Button>
            <Button
              size="sm"
              variant="ghost"
              class="w-full justify-start rounded-md px-2 py-2 text-left text-sm text-foreground hover:bg-accent/10"
              @click="goToFavorites"
            >
              Favorites
            </Button>
            <Button
              size="sm"
              variant="ghost"
              class="w-full justify-start rounded-md px-2 py-2 text-left text-sm text-foreground hover:bg-accent/10"
              @click="goToAccount"
            >
              Account settings
            </Button>
            <Button size="sm" variant="outline" class="mt-1 w-full" @click="onLogoutClick">Sign out</Button>
          </div>
        </div>
      </div>
    </div>
  </header>
</template>
