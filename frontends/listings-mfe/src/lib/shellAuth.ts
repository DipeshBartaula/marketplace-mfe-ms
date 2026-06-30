import { useEffect, useState } from 'react'

export type ShellProps = {
  getAuthSnapshot?: () => { isAuthenticated: boolean; isLoading?: boolean; userId?: string }
  login?: () => Promise<void> | void
  subscribeToAuthChanges?: (listener: () => void) => () => void
  openChatWidget?: (options?: { listingId?: string; conversationId?: string | null }) => void
}

export async function signInWithShell(shellProps?: ShellProps): Promise<void> {
  if (shellProps?.login) {
    await shellProps.login()
    return
  }

  window.location.assign('/account')
}

export function useShellAuth(shellProps?: ShellProps) {
  const [, setAuthVersion] = useState(0)

  useEffect(() => {
    if (!shellProps?.subscribeToAuthChanges) return
    return shellProps.subscribeToAuthChanges(() => {
      setAuthVersion((value) => value + 1)
    })
  }, [shellProps])

  const authSnapshot = shellProps?.getAuthSnapshot?.()

  return {
    authSnapshot,
    isAuthenticated: authSnapshot?.isAuthenticated ?? false,
    isAuthLoading: authSnapshot?.isLoading ?? false,
  }
}
