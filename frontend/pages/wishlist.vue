<template>
  <div class="min-h-screen bg-[#f4f5f8] flex flex-col justify-between">
    <TheHeader />

    <main class="w-full px-4 sm:px-6 lg:px-10 py-8 flex-1">
      <!-- Breadcrumb -->
      <nav class="flex items-center space-x-2 text-xs text-gray-500 mb-6">
        <NuxtLink to="/" class="hover:text-[#233a95]">Home</NuxtLink>
        <span>/</span>
        <span class="text-gray-900 font-medium">My Wishlist</span>
      </nav>

      <!-- Wishlist Title Bar -->
      <div class="flex flex-col sm:flex-row sm:items-center justify-between pb-6 gap-4">
        <div>
          <h1 class="text-xl sm:text-2xl font-black text-gray-900 flex items-center gap-2">
            <span>My Wishlist</span>
            <span class="text-xs font-bold bg-[#233a95] text-white px-2.5 py-0.5 rounded-full">
              {{ wishlistStore.totalCount }} items
            </span>
          </h1>
          <p class="text-xs text-gray-500 mt-1">
            Keep track of your favorite products and add them to your cart anytime.
          </p>
        </div>

        <div v-if="wishlistStore.items.length > 0" class="flex items-center gap-3">
          <button
            @click="wishlistStore.clearWishlist"
            class="text-xs text-gray-500 hover:text-red-600 font-semibold flex items-center gap-1.5 transition"
          >
            <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16"></path>
            </svg>
            <span>Clear Wishlist</span>
          </button>
          <NuxtLink
            to="/products"
            class="bg-white hover:bg-gray-50 border border-gray-300 text-gray-800 px-4 py-2 rounded text-xs font-bold transition shadow-sm"
          >
            Continue Shopping
          </NuxtLink>
        </div>
      </div>

      <!-- Empty State -->
      <div
        v-if="wishlistStore.items.length === 0"
        class="bg-white rounded-lg p-12 sm:p-16 text-center shadow-sm border border-gray-200"
      >
        <div class="w-20 h-20 rounded-full bg-red-50 text-red-500 flex items-center justify-center mx-auto mb-4">
          <svg class="w-10 h-10" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.8" d="M4.318 6.318a4.5 4.5 0 000 6.364L12 20.364l7.682-7.682a4.5 4.5 0 00-6.364-6.364L12 7.636l-1.318-1.318a4.5 4.5 0 00-6.364 0z"></path>
          </svg>
        </div>
        <h2 class="text-lg font-bold text-gray-800 mb-2">Your Wishlist is Empty</h2>
        <p class="text-xs text-gray-500 mb-6 max-w-sm mx-auto">
          You haven't saved any items to your wishlist yet. Browse our store and tap the heart icon on products you love!
        </p>
        <NuxtLink
          to="/products"
          class="inline-block bg-[#fcbe00] hover:bg-[#e0a800] text-gray-950 px-8 py-3 rounded font-black text-xs uppercase tracking-wider shadow-sm transition"
        >
          Discover Products
        </NuxtLink>
      </div>

      <!-- Wishlist Items Table -->
      <div v-else class="space-y-6">
        <div class="bg-white rounded-lg shadow-sm border border-gray-200 overflow-hidden">
          <!-- Table Header -->
          <div class="hidden md:grid bg-gray-50 p-4 border-b border-gray-200 grid-cols-12 text-xs font-bold uppercase tracking-wider text-gray-600 items-center">
            <div class="col-span-5">Product</div>
            <div class="col-span-2 text-center">Price</div>
            <div class="col-span-2 text-center">Stock Status</div>
            <div class="col-span-3 text-right">Actions</div>
          </div>

          <!-- Items Rows -->
          <div class="divide-y divide-gray-100">
            <div
              v-for="item in wishlistStore.items"
              :key="item.id"
              class="p-4 flex flex-col md:grid md:grid-cols-12 items-center text-xs gap-4 hover:bg-gray-50/50 transition"
            >
              <!-- Product info -->
              <div class="w-full md:col-span-5 flex items-center gap-4">
                <NuxtLink
                  :to="`/products/${item.id}`"
                  class="w-16 h-16 rounded border border-gray-200 bg-white p-1 flex-shrink-0 flex items-center justify-center group"
                >
                  <img
                    :src="item.image_url"
                    :alt="item.name"
                    class="w-full h-full object-contain group-hover:scale-105 transition-transform"
                    @error="(e: any) => e.target.src = 'https://images.unsplash.com/photo-1507473885765-e6ed057f782c?w=600&auto=format&fit=crop&q=80'"
                  />
                </NuxtLink>
                <div>
                  <div class="text-[10px] text-gray-400 uppercase font-bold tracking-wider">
                    {{ item.category?.name || 'Department' }}
                  </div>
                  <NuxtLink
                    :to="`/products/${item.id}`"
                    class="font-bold text-gray-900 hover:text-[#233a95] transition line-clamp-1 text-sm"
                  >
                    {{ item.name }}
                  </NuxtLink>
                  <div class="flex items-center gap-1 text-[11px] text-gray-400 mt-0.5">
                    <span class="text-[#fcbe00]">★</span>
                    <span>{{ item.rating ? item.rating.toFixed(1) : '5.0' }}</span>
                    <span>•</span>
                    <span>{{ item.sold_count || 0 }} sold</span>
                  </div>
                </div>
              </div>

              <!-- Price -->
              <div class="w-full md:col-span-2 text-left md:text-center">
                <div class="font-extrabold text-sm text-[#233a95]">
                  {{ formatRupiah(item.discount_price > 0 ? item.discount_price : item.price) }}
                </div>
                <div
                  v-if="item.discount_price > 0 && item.discount_price < item.price"
                  class="text-[11px] text-gray-400 line-through"
                >
                  {{ formatRupiah(item.price) }}
                </div>
              </div>

              <!-- Stock Status -->
              <div class="w-full md:col-span-2 text-left md:text-center">
                <span
                  v-if="item.stock > 0"
                  class="inline-flex items-center gap-1 text-[11px] font-bold text-emerald-700 bg-emerald-50 px-2.5 py-1 rounded"
                >
                  <span class="w-1.5 h-1.5 rounded-full bg-emerald-500"></span>
                  In Stock ({{ item.stock }})
                </span>
                <span
                  v-else
                  class="inline-flex items-center gap-1 text-[11px] font-bold text-rose-700 bg-rose-50 px-2.5 py-1 rounded"
                >
                  <span class="w-1.5 h-1.5 rounded-full bg-rose-500"></span>
                  Out of Stock
                </span>
              </div>

              <!-- Actions -->
              <div class="w-full md:col-span-3 flex items-center justify-end gap-3">
                <button
                  @click="addToCart(item)"
                  :disabled="item.stock <= 0"
                  class="bg-[#fcbe00] hover:bg-[#e0a800] text-gray-950 font-bold px-4 py-2 rounded text-xs uppercase tracking-wider transition shadow-sm disabled:opacity-50 flex items-center gap-1.5"
                >
                  <svg class="w-3.5 h-3.5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2.5" d="M16 11V7a4 4 0 00-8 0v4M5 9h14l1 12H4L5 9z"></path>
                  </svg>
                  <span>Add to Cart</span>
                </button>

                <button
                  @click="wishlistStore.removeFromWishlist(item.id)"
                  class="p-2 text-gray-400 hover:text-red-600 hover:bg-red-50 rounded transition"
                  title="Remove from wishlist"
                >
                  <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16"></path>
                  </svg>
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>
    </main>

    <TheFooter />
  </div>
</template>

<script setup lang="ts">
import { useWishlistStore, type WishlistProduct } from '~/stores/wishlist'
import { useCartStore } from '~/stores/cart'
import { useAuthStore } from '~/stores/auth'
import { useFormat } from '~/composables/useFormat'
import { useToast } from '~/composables/useToast'

const wishlistStore = useWishlistStore()
const cartStore = useCartStore()
const authStore = useAuthStore()
const { formatRupiah } = useFormat()
const { showToast } = useToast()

const addToCart = async (item: WishlistProduct) => {
  if (!authStore.isAuthenticated) {
    showToast('Please sign in to add products to your cart', 'warning', 'Authentication')
    navigateTo('/login')
    return
  }

  const success = await cartStore.addToCart(item.id, 1)
  if (success) {
    showToast(`Added ${item.name} to cart!`, 'success', 'Cart Updated')
  } else {
    showToast('Failed to add product to cart', 'error')
  }
}
</script>
