<template>
  <div class='gs-light min-h-screen flex flex-col justify-between font-sans'>
    <NuxtPage />
    <TheToast />
  </div>
</template>

<script setup lang='ts'>
import { useAuthStore } from '~/stores/auth'
import { useCartStore } from '~/stores/cart'

const authStore = useAuthStore()
const cartStore = useCartStore()

onMounted(async () => {
  if (authStore.token) {
    await authStore.fetchMe()
    await cartStore.fetchCart()
  }
})
</script>
