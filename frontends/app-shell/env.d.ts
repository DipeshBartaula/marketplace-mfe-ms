/// <reference types="webpack-env" />

declare module '*.vue' {
  import type { DefineComponent } from 'vue'
  const component: DefineComponent<object, object, unknown>
  export default component
}

declare module '*.css'

declare const __APP_CONFIG__: {
  BFF_BASE_URL: string
}
