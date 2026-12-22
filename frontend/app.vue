<template>
  <div class='gs-light min-h-screen flex flex-col justify-between font-sans'>
    <a href="#main-content" class="skip-to-content">Langsung ke konten utama</a>
    <div id="main-content" tabindex="-1" class="relative flex-1"><NuxtPage :transition="{ name: 'page', mode: 'in-out' }" /></div>
    <TheToast />
  </div>
</template>

<script setup lang='ts'>
import { useAuthStore } from '~/stores/auth'
import { useCartStore } from '~/stores/cart'

const authStore = useAuthStore()
const cartStore = useCartStore()

await callOnce('app-session-init', async () => {
  if (!authStore.initialized) {
    await authStore.fetchMe()
  }
  if (authStore.isAuthenticated) {
    await cartStore.fetchCart()
  }
})
</script>

<style scoped>
.skip-to-content {
  position: absolute;
  left: -9999px;
  top: auto;
  width: 1px;
  height: 1px;
  overflow: hidden;
  z-index: -1;
}
.skip-to-content:focus {
  position: fixed;
  top: 1rem;
  left: 1rem;
  width: auto;
  height: auto;
  overflow: visible;
  z-index: 10000;
  padding: 0.75rem 1.5rem;
  background: var(--gs-color-accent);
  color: var(--gs-color-text-on-accent);
  border: 2px solid var(--gs-color-text);
  font-weight: 900;
  font-size: 14px;
  text-decoration: none;
  box-shadow: 4px 4px 0 var(--gs-color-text);
}
</style>
