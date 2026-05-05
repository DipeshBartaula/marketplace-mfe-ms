import { UserManager, WebStorageStateStore, type User } from 'oidc-client-ts'

const authority = __APP_CONFIG__.OIDC_AUTHORITY.trim()
const clientId = __APP_CONFIG__.OIDC_CLIENT_ID.trim()
const redirectUri = __APP_CONFIG__.OIDC_REDIRECT_URI.trim()
const scope = __APP_CONFIG__.OIDC_SCOPE.trim()

export const isOidcConfigured = authority.length > 0 && clientId.length > 0

const userManager = isOidcConfigured
  ? new UserManager({
      authority,
      client_id: clientId,
      redirect_uri: redirectUri,
      response_type: 'code',
      scope,
      userStore: new WebStorageStateStore({ store: window.localStorage }),
    })
  : null

type LoginState = {
  returnTo?: string
}

export async function getCurrentUser(): Promise<User | null> {
  if (!userManager) return null
  return userManager.getUser()
}

export async function loginWithRedirect(returnTo: string) {
  if (!userManager) {
    throw new Error('OIDC is not configured. Set OIDC_AUTHORITY and OIDC_CLIENT_ID.')
  }
  await userManager.signinRedirect({ state: { returnTo } satisfies LoginState })
}

export async function fetchUserInfo(accessToken: string) {
  const userInfoUrl = `${authority}/oidc/v1/userinfo`
  const response = await fetch(userInfoUrl, {
    headers: {
      Authorization: `Bearer ${accessToken}`,
    },
  })

  if (!response.ok) {
    throw new Error(`Failed to fetch userinfo (${response.status})`)
  }

  return (await response.json()) as Record<string, unknown>
}
