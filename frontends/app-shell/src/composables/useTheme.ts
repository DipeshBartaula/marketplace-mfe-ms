import { readonly, ref } from 'vue'

export type ThemeMode = 'light' | 'dark' | 'system'

const STORAGE_KEY = 'app-shell-theme-mode'
const mode = ref<ThemeMode>('system')
const isDark = ref(false)

let mediaQuery: MediaQueryList | null = null
let mediaQueryListener: (() => void) | null = null
let initialized = false

function applyResolvedTheme(targetMode: ThemeMode) {
  const root = document.documentElement
  const prefersDark = window.matchMedia('(prefers-color-scheme: dark)').matches
  const useDark = targetMode === 'dark' || (targetMode === 'system' && prefersDark)
  isDark.value = useDark
  root.classList.toggle('dark', useDark)
}

function cleanupSystemListener() {
  if (!mediaQuery || !mediaQueryListener) return
  mediaQuery.removeEventListener('change', mediaQueryListener)
  mediaQuery = null
  mediaQueryListener = null
}

function attachSystemListener() {
  cleanupSystemListener()
  mediaQuery = window.matchMedia('(prefers-color-scheme: dark)')
  mediaQueryListener = () => {
    if (mode.value === 'system') applyResolvedTheme('system')
  }
  mediaQuery.addEventListener('change', mediaQueryListener)
}

function setThemeMode(nextMode: ThemeMode) {
  mode.value = nextMode
  window.localStorage.setItem(STORAGE_KEY, nextMode)
  applyResolvedTheme(nextMode)

  if (nextMode === 'system') {
    attachSystemListener()
    return
  }
  cleanupSystemListener()
}

function initializeThemeMode() {
  if (initialized) return
  initialized = true

  const stored = window.localStorage.getItem(STORAGE_KEY)
  const validMode: ThemeMode =
    stored === 'light' || stored === 'dark' || stored === 'system' ? stored : 'system'

  setThemeMode(validMode)
}

export function useTheme() {
  return {
    mode: readonly(mode),
    isDark: readonly(isDark),
    initializeThemeMode,
    setThemeMode,
  }
}
