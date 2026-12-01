<template>
  <div class="min-h-screen bg-[#f4f5f8] flex flex-col justify-between">
    <TheHeader />

    <main class="w-full px-4 sm:px-6 lg:px-10 py-8 flex-1">
      <!-- Breadcrumb -->
      <nav class="flex items-center space-x-2 text-xs text-gray-500 mb-6">
        <NuxtLink to="/" class="hover:text-[#233a95]">Home</NuxtLink>
        <span>/</span>
        <span class="text-gray-900 font-medium">Shopping Cart</span>
      </nav>

      <!-- Cart Empty States -->
      <div v-if="!authStore.isAuthenticated" class="bg-white rounded-lg p-12 text-center shadow-sm border border-gray-200">
        <svg class="w-16 h-16 text-gray-300 mx-auto mb-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M16 11V7a4 4 0 00-8 0v4M5 9h14l1 12H4L5 9z"></path>
        </svg>
        <h2 class="text-lg font-bold text-gray-800 mb-2">You are not logged in</h2>
        <p class="text-xs text-gray-500 mb-6">Please log in to your DukaMarket account to view items in your cart.</p>
        <NuxtLink to="/login" class="bg-[#233a95] hover:bg-[#1a2b6b] text-white px-8 py-2.5 rounded font-bold text-xs uppercase tracking-wider transition shadow-sm">
          Sign In Now
        </NuxtLink>
      </div>

      <div v-else-if="cartStore.items.length === 0" class="bg-white rounded-lg p-12 text-center shadow-sm border border-gray-200">
        <div class="w-20 h-20 rounded-full bg-blue-50 text-[#233a95] flex items-center justify-center mx-auto mb-4">
          <svg class="w-10 h-10" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M16 11V7a4 4 0 00-8 0v4M5 9h14l1 12H4L5 9z"></path>
          </svg>
        </div>
        <h2 class="text-lg font-bold text-gray-800 mb-2">Your Shopping Cart is Empty</h2>
        <p class="text-xs text-gray-500 mb-6">Explore our curated catalog and discover exciting deals!</p>
        <NuxtLink to="/products" class="bg-[#fcbe00] hover:bg-[#e0a800] text-gray-950 px-8 py-2.5 rounded font-bold text-xs uppercase tracking-wider shadow-sm transition">
          Continue Shopping
        </NuxtLink>
      </div>

      <!-- Cart Items Table -->
      <div v-else class="space-y-6">
        <div class="bg-white rounded-lg shadow-sm border border-gray-200 overflow-hidden">
          <!-- Table Header -->
          <div class="bg-gray-50 p-4 border-b border-gray-200 grid grid-cols-12 text-xs font-bold uppercase tracking-wider text-gray-600 items-center">
            <div class="col-span-6">Product</div>
            <div class="col-span-2 text-center">Unit Price</div>
            <div class="col-span-2 text-center">Quantity</div>
            <div class="col-span-1 text-center">Subtotal</div>
            <div class="col-span-1 text-right">Action</div>
          </div>

          <!-- Items Row -->
          <div class="divide-y divide-gray-100">
            <div
              v-for="item in cartStore.items"
              :key="item.id"
              class="p-4 grid grid-cols-12 items-center text-xs gap-3 hover:bg-gray-50/50 transition"
            >
              <!-- Product info -->
              <div class="col-span-6 flex items-center gap-4">
                <div class="w-16 h-16 rounded border border-gray-200 bg-white p-1 flex-shrink-0 flex items-center justify-center">
                  <img
                    :src="item.product.image_url"
                    :alt="item.product.name"
                    class="w-full h-full object-contain"
                    @error="(e: any) => e.target.src = 'https://images.unsplash.com/photo-1507473885765-e6ed057f782c?w=600&auto=format&fit=crop&q=80'"
                  />
                </div>
                <div>
                  <div class="text-[10px] text-gray-400 uppercase font-semibold">{{ item.product.category?.name }}</div>
                  <NuxtLink :to="`/products/${item.product.id}`" class="font-bold text-gray-800 hover:text-[#233a95] transition line-clamp-1 text-sm">
                    {{ item.product.name }}
                  </NuxtLink>
                  <span class="text-[11px] text-emerald-600 font-medium">In Stock</span>
                </div>
              </div>

              <!-- Price -->
              <div class="col-span-2 text-center font-semibold text-gray-800">
                {{ formatRupiah(item.product.discount_price > 0 ? item.product.discount_price : item.product.price) }}
              </div>

              <!-- Quantity selector -->
              <div class="col-span-2 flex items-center justify-center">
                <div class="flex items-center border border-gray-300 rounded overflow-hidden">
                  <button
                    @click="cartStore.updateQuantity(item.id, item.quantity - 1)"
                    :disabled="item.quantity <= 1"
                    class="px-2.5 py-1 bg-gray-100 hover:bg-gray-200 text-gray-700 font-bold transition disabled:opacity-40"
                  >
                    -
                  </button>
                  <span class="w-10 text-center font-bold text-gray-800">{{ item.quantity }}</span>
                  <button
                    @click="cartStore.updateQuantity(item.id, item.quantity + 1)"
                    :disabled="item.quantity >= item.product.stock"
                    class="px-2.5 py-1 bg-gray-100 hover:bg-gray-200 text-gray-700 font-bold transition disabled:opacity-40"
                  >
                    +
                  </button>
                </div>
              </div>

              <!-- Subtotal -->
              <div class="col-span-1 text-center font-bold text-gray-900">
                {{ formatRupiah((item.product.discount_price > 0 ? item.product.discount_price : item.product.price) * item.quantity) }}
              </div>

              <!-- Delete Action -->
              <div class="col-span-1 text-right">
                <button
                  @click="cartStore.removeItem(item.id)"
                  class="text-gray-400 hover:text-red-600 transition p-1"
                  title="Remove Item"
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
        <div class="bg-white rounded-lg shadow-sm border border-gray-200 p-6 flex flex-col sm:flex-row items-center justify-between gap-4">
          <div class="flex items-center gap-4 text-xs text-gray-600">
            <span>Total Items: <strong class="text-gray-900 font-bold">{{ cartStore.totalCount }} items</strong></span>
            <span>|</span>
            <NuxtLink to="/products" class="text-[#233a95] hover:underline font-bold">
              + Add More Products
            </NuxtLink>
          </div>

          <div class="flex items-center gap-6">
            <div class="text-right">
              <span class="text-xs text-gray-500 block">Total Cart Price:</span>
              <span class="text-2xl font-black text-gray-900 block">
                {{ formatRupiah(cartStore.totalAmount) }}
              </span>
            </div>

            <button
              @click="proceedToCheckout"
              class="bg-[#fcbe00] hover:bg-[#e0a800] text-gray-950 px-8 py-3 rounded-sm font-black text-xs uppercase tracking-wider shadow-md transition flex items-center gap-2"
            >
              <span>PROCEED TO CHECKOUT</span>
              <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2.5" d="M14 5l7 7m0 0l-7 7m7-7H3"></path>
              </svg>
            </button>
          </div>
        </div>
      </div>
    </main>

    <TheFooter />
  </div>
</template>

<script setup lang="ts">
import { useAuthStore } from '~/stores/auth'
import { useCartStore } from '~/stores/cart'
import { useFormat } from '~/composables/useFormat'
import { useToast } from '~/composables/useToast'

const authStore = useAuthStore()
const cartStore = useCartStore()
const { formatRupiah } = useFormat()
const { showToast } = useToast()

onMounted(async () => {
  if (authStore.isAuthenticated) {
    await cartStore.fetchCart()
  }
})

const proceedToCheckout = () => {
  if (cartStore.items.length === 0) {
    showToast('Your cart is empty. Please select products first.', 'warning')
    return
  }
  navigateTo('/checkout')
}
</script>
