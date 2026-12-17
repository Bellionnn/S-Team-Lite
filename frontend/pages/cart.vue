<template>
  <div class="min-h-screen bg-gs-background flex flex-col justify-between">
    <TheHeader />

    <main class="w-full px-4 sm:px-6 lg:px-10 py-8 flex-1">
      <!-- Breadcrumb -->
      <nav class="flex items-center space-x-2 text-xs text-gs-text-muted mb-6">
          <NuxtLink to="/" class="hover:text-gs-accent">{{ t('footer.home') }}</NuxtLink>
        <span>/</span>
          <span class="text-gs-text font-medium">{{ t('checkout.breadcrumbCart') }}</span>
      </nav>

      <!-- Cart Empty States -->
      <div v-if="!authStore.isAuthenticated" class="bg-gs-surface-raised rounded-none p-12 text-center shadow-gs-card border border-gs-border">
        <svg class="w-16 h-16 text-gs-text-muted mx-auto mb-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M16 11V7a4 4 0 00-8 0v4M5 9h14l1 12H4L5 9z"></path>
        </svg>
        <h2 class="text-lg font-bold text-gs-text mb-2">{{ t('cart.signedOut') }}</h2>
        <p class="text-xs text-gs-text-muted mb-6">{{ t('cart.signInHint') }}</p>
        <ComicButton to="/login" variant="primary">
          {{ t('cart.signInNow') }}
        </ComicButton>
      </div>

      <div v-else-if="cartStore.items.length === 0" class="bg-gs-surface-raised rounded-none p-12 text-center shadow-gs-card border border-gs-border">
        <div class="w-20 h-20 rounded-none bg-gs-surface-muted text-gs-accent flex items-center justify-center mx-auto mb-4">
          <svg class="w-10 h-10" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M16 11V7a4 4 0 00-8 0v4M5 9h14l1 12H4L5 9z"></path>
          </svg>
        </div>
        <h2 class="text-lg font-bold text-gs-text mb-2">{{ t('cart.empty') }}</h2>
        <p class="text-xs text-gs-text-muted mb-6">{{ t('cart.emptyHint') }}</p>
        <ComicButton to="/products" variant="primary">
          {{ t('gameCart.continueShopping') }}
        </ComicButton>
      </div>

      <!-- Cart Items Table -->
      <div v-else class="space-y-6">
        <div class="bg-gs-surface-raised rounded-none shadow-gs-card border border-gs-text overflow-hidden">
          <!-- Table Header -->
          <div class="bg-gs-primary p-4 border-b border-gs-primary grid grid-cols-2 md:grid-cols-12 text-xs font-bold uppercase tracking-wider text-gs-text-on-accent items-center gap-2">
            <div class="col-span-2 md:col-span-6">{{ t('cart.product') }}</div>
            <div class="hidden md:block md:col-span-2 text-center">{{ t('cart.unitPrice') }}</div>
            <div class="hidden md:block md:col-span-2 text-center">{{ t('cart.quantity') }}</div>
            <div class="hidden md:block md:col-span-1 text-center">{{ t('cart.subtotal') }}</div>
            <div class="hidden md:block md:col-span-1 text-right">{{ t('common.action') }}</div>
          </div>

          <!-- Items Row -->
          <div class="divide-y divide-gs-border">
            <div
              v-for="item in cartStore.items"
              :key="item.id"
              class="p-4 grid grid-cols-2 md:grid-cols-12 items-center text-xs gap-3 hover:bg-gs-surface-muted/50 transition"
            >
              <!-- Product info -->
              <div class="col-span-2 md:col-span-6 flex items-center gap-4">
                <div class="w-16 h-16 rounded-none border border-gs-border bg-gs-surface-raised p-1 flex-shrink-0 flex items-center justify-center">
                  <img
                    :src="item.product.image_url"
                    :alt="item.product.name"
                    class="w-full h-full object-contain"
                    @error="(e: any) => e.target.src = 'https://images.unsplash.com/photo-1507473885765-e6ed057f782c?w=600&auto=format&fit=crop&q=80'"
                  />
                </div>
                <div>
                  <div class="text-[10px] text-gs-text-muted uppercase font-semibold">{{ item.product.category?.name }}</div>
                  <NuxtLink :to="`/products/${item.product.id}`" class="font-bold text-gs-text hover:text-gs-accent transition line-clamp-1 text-sm">
                    {{ item.product.name }}
                  </NuxtLink>
                  <span class="text-[11px] text-gs-text font-medium">{{ t('cart.inStock') }}</span>
                </div>
              </div>

              <!-- Price -->
              <div class="col-span-1 md:col-span-2 text-left md:text-center font-semibold text-gs-text">
                {{ formatRupiah(item.product.discount_price > 0 ? item.product.discount_price : item.product.price) }}
              </div>

              <!-- Quantity selector -->
              <div class="col-span-1 md:col-span-2 flex items-center justify-end md:justify-center">
                <div class="flex items-center border border-gs-border rounded-none overflow-hidden">
                  <button
                    @click="cartStore.updateQuantity(item.id, item.quantity - 1)"
                    :disabled="item.quantity <= 1"
                    class="px-2.5 py-1 bg-gs-surface hover:bg-gs-accent hover:text-gs-text-on-accent text-gs-text font-bold transition disabled:opacity-40"
                  >
                    -
                  </button>
                  <span class="w-10 text-center font-bold text-gs-text">{{ item.quantity }}</span>
                  <button
                    @click="cartStore.updateQuantity(item.id, item.quantity + 1)"
                    :disabled="item.quantity >= item.product.stock"
                    class="px-2.5 py-1 bg-gs-surface hover:bg-gs-accent hover:text-gs-text-on-accent text-gs-text font-bold transition disabled:opacity-40"
                  >
                    +
                  </button>
                </div>
              </div>

              <!-- Subtotal -->
              <div class="col-span-1 md:col-span-1 text-left md:text-center font-bold text-gs-text">
                {{ formatRupiah((item.product.discount_price > 0 ? item.product.discount_price : item.product.price) * item.quantity) }}
              </div>

              <!-- Delete Action -->
              <div class="col-span-1 md:col-span-1 text-right">
                <button
                  @click="cartStore.removeItem(item.id)"
                  class="text-gs-text-muted hover:text-gs-accent transition p-1"
                  :title="t('cart.removeItem')"
                >
                  <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16"></path>
                  </svg>
                </button>
              </div>
            </div>
          </div>
        </div>

        <!-- Checkout Bottom Summary Bar -->
        <div class="bg-gs-surface-raised rounded-none shadow-gs-card border border-gs-text p-6 flex flex-col sm:flex-row items-center justify-between gap-4">
          <div class="flex items-center gap-4 text-xs text-gs-text-muted">
              <span>{{ t('cart.totalItems') }} <strong class="text-gs-text font-bold">{{ cartStore.totalCount }} {{ cartStore.totalCount === 1 ? t('cart.item') : t('cart.items') }}</strong></span>
            <span>|</span>
            <NuxtLink to="/products" class="text-gs-accent hover:underline font-bold">
                + {{ t('cart.addMore') }}
            </NuxtLink>
          </div>

          <div class="flex items-center gap-6">
            <div class="text-right">
                <span class="text-xs text-gs-text-muted block">{{ t('cart.totalPrice') }}</span>
              <span class="text-2xl font-black text-gs-text block">
                {{ formatRupiah(cartStore.totalAmount) }}
              </span>
            </div>

            <ComicButton variant="primary" @click="proceedToCheckout">
                <span>{{ t('gameCart.continueCheckout').toUpperCase() }}</span>
              <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2.5" d="M14 5l7 7m0 0l-7 7m7-7H3"></path>
              </svg>
            </ComicButton>
          </div>
        </div>
      </div>
    </main>

    <TheFooter />
  </div>
</template>

<script setup lang="ts">
import { useAuthStore } from '~/stores/auth'
import ComicButton from '~/components/comic/ComicButton.vue'
import { useCartStore } from '~/stores/cart'
import { useFormat } from '~/composables/useFormat'
import { useToast } from '~/composables/useToast'

const authStore = useAuthStore()
const cartStore = useCartStore()
const { formatRupiah } = useFormat()
const { showToast } = useToast()
const { t } = useLanguage()

onMounted(async () => {
  if (authStore.isAuthenticated) {
    await cartStore.fetchCart()
  }
})

const proceedToCheckout = () => {
  if (cartStore.items.length === 0) {
    showToast(t('checkout.cartEmpty'), 'warning')
    return
  }
  navigateTo('/checkout')
}
</script>

