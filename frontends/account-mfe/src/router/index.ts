import { createRouter, createWebHistory } from 'vue-router'

export default function createAppRouter(basePath = '/') {
  return createRouter({
    history: createWebHistory(basePath),
    routes: [],
  })
}
