<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { Moon, Sun } from 'lucide-vue-next'
import { RouterLink } from 'vue-router'
import { Avatar, AvatarFallback } from '@/components/ui/avatar'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { useAuth } from '@/composables/useAuth'
import { useTheme } from '@/composables/useTheme'

const auth = useAuth()
const theme = useTheme()
const isDarkTheme = computed(() => theme.isDark.value)

onMounted(() => {
  void auth.initialize()
  theme.initializeThemeMode()
})

const authButtonText = computed(() => {
  if (!auth.isConfigured) return 'Auth Setup'
  if (auth.state.isLoading) return 'Loading...'
  return auth.state.isAuthenticated ? 'Logout' : 'Login'
})

async function onAuthClick() {
  if (!auth.isConfigured || auth.state.isLoading) return

  if (auth.state.isAuthenticated) {
    await auth.logout()
    return
  }
  await auth.login()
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
        variant="outline"
        size="icon"
        class="h-10 w-10 bg-card text-card-foreground"
        :aria-label="isDarkTheme ? 'Switch to light mode' : 'Switch to dark mode'"
        @click="toggleThemeMode"
      >
        <Sun v-if="isDarkTheme" class="size-4" />
        <Moon v-else class="size-4" />
      </Button>

      <Button
        variant="outline"
        class="h-10 gap-2 bg-card text-card-foreground"
        :disabled="!auth.isConfigured || auth.state.isLoading"
        @click="onAuthClick"
      >
        <Avatar v-if="auth.state.isAuthenticated" class="size-6">
          <AvatarFallback class="text-xs font-semibold text-muted-foreground">
            {{ auth.initials }}
          </AvatarFallback>
        </Avatar>
        <span :class="auth.state.isAuthenticated ? 'hidden sm:inline' : ''">{{ authButtonText }}</span>
      </Button>
    </div>
  </header>
</template>

