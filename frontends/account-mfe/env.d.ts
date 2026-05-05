/// <reference types="webpack-env" />

declare module '*.vue' {
  import type { DefineComponent } from 'vue'
  const component: DefineComponent<object, object, unknown>
  export default component
}

declare module '*.css'

declare const __APP_CONFIG__: {
  OIDC_AUTHORITY: string
  OIDC_CLIENT_ID: string
  OIDC_REDIRECT_URI: string
  OIDC_POST_LOGOUT_REDIRECT_URI: string
  OIDC_SCOPE: string
  OIDC_CHANGE_PASSWORD_URL: string
}
