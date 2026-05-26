import { createRouter, createWebHistory } from 'vue-router'
import MicroAppHostView from '../views/MicroAppHostView.vue'

const router = createRouter({
  history: createWebHistory('/'),
  routes: [
    {
      path: '/',
      redirect: '/listings',
    },
    {
      path: '/listings/:pathMatch(.*)*',
      name: 'listings-mfe',
      component: MicroAppHostView,
    },
    {
      path: '/sell/:pathMatch(.*)*',
      name: 'sell-mfe',
      component: MicroAppHostView,
    },
    {
      path: '/account/:pathMatch(.*)*',
      name: 'account-mfe',
      component: MicroAppHostView,
    },
  ],
})

export default router
