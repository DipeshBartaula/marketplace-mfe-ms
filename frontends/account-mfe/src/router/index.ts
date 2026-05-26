import { createRouter, createWebHistory } from 'vue-router'
import ProfileView from '../views/ProfileView.vue'

export default function createAppRouter(basePath = '/') {
  const router = createRouter({
    history: createWebHistory(basePath),
    routes: [
      { path: '/', name: 'profile', component: ProfileView },
    ],
  })

  return router
}
