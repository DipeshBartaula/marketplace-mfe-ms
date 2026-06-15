import './assets/main.css'

import { createApp } from 'vue'
import App from './App.vue'
import router from './router'

;(window as any).__APP_CONFIG__ = __APP_CONFIG__

const app = createApp(App)

app.use(router)

app.mount('#app')
