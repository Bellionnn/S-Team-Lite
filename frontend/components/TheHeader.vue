
<template>
  <header class="sticky top-0 z-50 text-white shadow-xl">
    <div class="bg-[#171a21] border-b border-white/10">
      <div
        class="max-w-[1280px] mx-auto px-4 sm:px-6 min-h-[68px] flex items-center justify-between gap-5"
      >
        <!-- Brand -->
        <NuxtLink to="/" class="flex items-center gap-3 shrink-0 group">
          <div
            class="w-11 h-11 rounded-lg bg-gradient-to-br from-cyan-400 to-blue-700 flex items-center justify-center shadow-lg group-hover:brightness-110 transition"
          >
            <svg
              viewBox="0 0 24 24"
              class="w-7 h-7"
              fill="none"
              stroke="white"
              stroke-width="1.8"
              stroke-linecap="round"
              stroke-linejoin="round"
            >
              <path d="M5 7h14l-1.5 11h-11L5 7Z" />
              <path d="M9 7V5a3 3 0 0 1 6 0v2" />
              <path d="M9 12h6M12 9v6" />
            </svg>
          </div>

          <div>
            <div class="text-xl sm:text-2xl font-black tracking-tight leading-none">
              DUKA<span class="text-cyan-400">MARKET</span>
            </div>
            <div class="text-[9px] tracking-[0.22em] text-gray-400 uppercase mt-1">
              Digital Game Store
            </div>
          </div>
        </NuxtLink>

        <!-- Global navigation -->
        <nav class="hidden md:flex items-center gap-7 text-sm font-semibold">
          <NuxtLink
            to="/"
            :class="route.path === '/' ? 'text-cyan-300' : 'text-gray-300 hover:text-white'"
            class="uppercase tracking-wide transition"
          >
            Store
          </NuxtLink>

          <NuxtLink
            to="/wishlist"
            :class="route.path === '/wishlist' ? 'text-cyan-300' : 'text-gray-300 hover:text-white'"
            class="uppercase tracking-wide transition"
          >
            Wishlist
          </NuxtLink>
        </nav>

        <!-- Account actions -->
        <div class="flex items-center gap-3 sm:gap-4 text-xs sm:text-sm shrink-0">
          <NuxtLink
            v-if="authStore.isAdmin"
            to="/admin"
            class="hidden sm:inline-flex items-center gap-1 text-yellow-400 hover:text-yellow-300 transition"
          >
            <span>Admin Panel</span>
          </NuxtLink>

          <NuxtLink
            to="/cart"
            class="text-gray-300 hover:text-cyan-300 transition"
          >
            Cart
          </NuxtLink>

          <div class="h-5 w-px bg-white/20 hidden sm:block"></div>

          <NuxtLink
            v-if="!authStore.isAuthenticated"
            to="/login"
            class="text-gray-300 hover:text-white transition"
          >
            Sign in
          </NuxtLink>

          <template v-else>
            <span class="hidden lg:block max-w-[130px] truncate text-gray-400">
              {{ authStore.user?.name }}
            </span>

            <button
              @click="authStore.logout"
              class="text-gray-300 hover:text-white transition"
            >
              Logout
            </button>
          </template>

          <NuxtLink
            v-if="!authStore.isAuthenticated"
            to="/register"
            class="hidden sm:inline-flex px-3 py-2 rounded-sm bg-[#5c7e10] hover:bg-[#6b9414] text-white font-semibold transition"
          >
            Join
          </NuxtLink>
        </div>
      </div>

      <!-- Mobile navigation -->
      <div class="md:hidden border-t border-white/10">
        <nav class="max-w-[1280px] mx-auto px-4 flex items-center gap-6 overflow-x-auto whitespace-nowrap text-xs font-semibold">
          <NuxtLink
            to="/"
            class="py-3 uppercase tracking-wide"
            :class="route.path === '/' ? 'text-cyan-300' : 'text-gray-400'"
          >
            Store
          </NuxtLink>

          <NuxtLink
            to="/wishlist"
            class="py-3 uppercase tracking-wide"
            :class="route.path === '/wishlist' ? 'text-cyan-300' : 'text-gray-400'"
          >
            Wishlist
          </NuxtLink>

          <NuxtLink
            v-if="authStore.isAdmin"
            to="/admin"
            class="py-3 text-yellow-400 uppercase tracking-wide"
          >
            Admin
          </NuxtLink>
        </nav>
      </div>
    </div>
  </header>
</template>

<script setup lang="ts">
import { useAuthStore } from '~/stores/auth'

const authStore = useAuthStore()
const route = useRoute()
</script>
