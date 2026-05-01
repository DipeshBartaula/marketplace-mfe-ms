<script setup lang="ts">
import { RouterLink, RouterView } from 'vue-router'
</script>

<template>
  <div class="shell">
    <header class="top-nav">
      <nav>
        <RouterLink to="/listings">Listings</RouterLink>
        <RouterLink to="/sell">Sell</RouterLink>
        <RouterLink to="/account">Account</RouterLink>
      </nav>
    </header>
    <RouterView />
  </div>
</template>

<style scoped>
.shell {
  max-width: 1200px;
  margin: 0 auto;
  padding: 1rem;
}

.top-nav {
  margin-bottom: 1.5rem;
}

nav {
  display: flex;
  flex-wrap: wrap;
  gap: 0.75rem;
}

nav a.router-link-exact-active {
  color: #111827;
}

nav a {
  color: #4b5563;
  text-decoration: none;
  padding: 0.35rem 0.5rem;
  border-radius: 0.375rem;
  border: 1px solid #e5e7eb;
}
</style>
