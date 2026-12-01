<template>
  <aside class="w-64 bg-gray-900 text-gray-200 min-h-screen flex flex-col justify-between shadow-xl flex-shrink-0">
    <div>
      <!-- Brand Logo Admin -->
      <div class="p-5 border-b border-gray-800 flex items-center gap-3">
        <div class="w-9 h-9 bg-[#233a95] rounded-lg flex items-center justify-center text-white font-black text-xl shadow border border-blue-400">
          D
        </div>
        <div>
          <h1 class="font-bold text-white tracking-wide text-sm">DukaMarket Admin</h1>
          <p class="text-[10px] text-[#fcbe00] font-semibold">Store Management Portal</p>
        </div>
      </div>

      <!-- Navigation Links -->
      <nav class="p-3 space-y-1 text-sm">
        <div class="px-3 pt-3 pb-1 text-[10px] font-bold uppercase tracking-wider text-gray-400">
          Main
        </div>

        <NuxtLink
          to="/admin"
          exact-active-class="bg-[#233a95] text-white font-semibold"
          class="flex items-center gap-3 px-3 py-2.5 rounded-lg hover:bg-gray-800 transition text-gray-300"
        >
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 12l2-2m0 0l7-7 7 7M5 10v10a1 1 0 001 1h3m10-11l2 2m-2-2v10a1 1 0 01-1 1h-3m-6 0a1 1 0 001-1v-4a1 1 0 011-1h2a1 1 0 011 1v4a1 1 0 001 1m-6 0h6"></path>
          </svg>
          Dashboard
        </NuxtLink>

        <NuxtLink
          to="/admin/transaksi"
          active-class="bg-[#233a95] text-white font-semibold"
          class="flex items-center gap-3 px-3 py-2.5 rounded-lg hover:bg-gray-800 transition text-gray-300"
        >
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5H7a2 2 0 00-2 2v12a2 2 0 002 2h10a2 2 0 002-2V7a2 2 0 00-2-2h-2M9 5a2 2 0 002 2h2a2 2 0 002-2M9 5a2 2 0 012-2h2a2 2 0 012 2m-3 7h3m-3 4h3m-6-4h.01M9 16h.01"></path>
          </svg>
          Transactions
        </NuxtLink>

        <NuxtLink
          to="/admin/user"
          active-class="bg-[#233a95] text-white font-semibold"
          class="flex items-center gap-3 px-3 py-2.5 rounded-lg hover:bg-gray-800 transition text-gray-300"
        >
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4.354a4 4 0 110 5.292M15 21H3v-1a6 6 0 0112 0v1zm0 0h6v-1a6 6 0 00-9-5.197M13 7a4 4 0 11-8 0 4 4 0 018 0z"></path>
          </svg>
          Users
        </NuxtLink>

        <div class="px-3 pt-5 pb-1 text-[10px] font-bold uppercase tracking-wider text-gray-400">
          Master Data
        </div>

        <NuxtLink
          to="/admin/slides"
          active-class="bg-[#233a95] text-white font-semibold"
          class="flex items-center gap-3 px-3 py-2.5 rounded-lg hover:bg-gray-800 transition text-gray-300"
        >
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 16l4.586-4.586a2 2 0 012.828 0L16 16m-2-2l1.586-1.586a2 2 0 012.828 0L20 14m-6-6h.01M6 20h12a2 2 0 002-2V6a2 2 0 00-2-2H6a2 2 0 00-2 2v12a2 2 0 002 2z"></path>
          </svg>
          Promo Slides
        </NuxtLink>

        <NuxtLink
          to="/admin/kategori"
          active-class="bg-[#233a95] text-white font-semibold"
          class="flex items-center gap-3 px-3 py-2.5 rounded-lg hover:bg-gray-800 transition text-gray-300"
        >
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M7 7h.01M7 3h5c.512 0 1.024.195 1.414.586l7 7a2 2 0 010 2.828l-7 7a2 2 0 01-2.828 0l-7-7A1.994 1.994 0 013 12V7a4 4 0 014-4z"></path>
          </svg>
          Categories
        </NuxtLink>

        <NuxtLink
          to="/admin/product"
          active-class="bg-[#233a95] text-white font-semibold"
          class="flex items-center gap-3 px-3 py-2.5 rounded-lg hover:bg-gray-800 transition text-gray-300"
        >
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M20 7l-8-4-8 4m16 0l-8 4m8-4v10l-8 4m0-10L4 7m8 4v10M4 7v10l8 4"></path>
          </svg>
          Products
        </NuxtLink>
      </nav>
    </div>

    <!-- Admin Footer Actions -->
    <div class="p-4 border-t border-gray-800 space-y-2 text-xs">
      <NuxtLink
        to="/"
        class="w-full flex items-center justify-center gap-2 py-2 px-3 bg-gray-800 hover:bg-gray-700 rounded-md transition text-white font-medium"
      >
        <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10 19l-7-7m0 0l7-7m-7 7h18"></path>
        </svg>
        Visit DukaMarket Store
      </NuxtLink>

      <button
        @click="logout"
        class="w-full flex items-center justify-center gap-2 py-2 px-3 bg-red-950/40 hover:bg-red-900/60 text-red-400 rounded-md transition font-medium"
      >
        <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17 16l4-4m0 0l-4-4m4 4H7m6 4v1a3 3 0 01-3 3H6a3 3 0 01-3-3V7a3 3 0 013-3h4a3 3 0 013 3v1"></path>
        </svg>
        Keluar
      </button>
    </div>
  </aside>
</template>

<script setup lang="ts">
import { useAuthStore } from '~/stores/auth'

const authStore = useAuthStore()

const logout = () => {
  authStore.logout()
}
</script>
