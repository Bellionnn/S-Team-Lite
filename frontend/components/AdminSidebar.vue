<template>
  <aside style="font-family: Arial, 'Plus Jakarta Sans', sans-serif; font-size: 11px;" class="w-64 min-h-screen flex flex-col justify-between flex-shrink-0 bg-[#F5F4EE] text-[#121212] border-r border-[#121212]">
    <div>
      <div class="px-5 py-6 bg-white border-b-[4px] border-[#121212] shadow-[0_5px_0_#DC143C]">
        <div class="flex items-center gap-3">
          <div>
            <div class="whitespace-nowrap">
  <span class="text-2xl font-black text-[#121212] tracking-tight uppercase">
    <span class="text-[#DC143C]">[GS]</span> <span class="text-[#121212]">Game Store</span>
  </span>
</div>
            <p class="text-[10px] uppercase tracking-[1.7px] text-[#E60012] font-extrabold mt-1">Game Store Admin</p>
          </div>
        </div>
      </div>

      <nav class="px-3 py-4 space-y-1 text-[11px] font-sans">
        <p class="px-3 pt-2 pb-2 text-[10px] font-extrabold uppercase tracking-[1.7px] text-[#777777]">
          Store Overview
        </p>

        <NuxtLink
          to="/admin"
          exact-active-class="!bg-[#E60012] !text-[#FFFFFF] !border-[#121212]"
          class="flex items-center gap-3 px-3 py-3 rounded-none border-l-2 border-transparent text-[#333333] bg-white text-[#121212] border-2 border-transparent relative before:content-[''] before:absolute before:inset-0 before:translate-x-0 before:translate-y-2 before:bg-[repeating-linear-gradient(135deg,#121212_0px,#121212_4px,#FFFFFF_4px,#FFFFFF_8px)] before:[clip-path:inset(92%_0_0_0)] before:opacity-0 before:pointer-events-none hover:before:opacity-100 hover:border-[#121212] hover:shadow-none hover:-translate-y-1 hover:-translate-x-0.5 active:bg-[#E60012] active:text-white active:translate-x-1 active:translate-y-1 active:shadow-none transition-all duration-150 font-bold font-sans"
        >
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.8" d="M3 12l9-9 9 9M5 10v10h14V10M9 20v-6h6v6"/>
          </svg>
          Dashboard
        </NuxtLink>

        <NuxtLink
          to="/admin/transaksi"
          active-class="!bg-[#E60012] !text-[#FFFFFF] !border-[#121212]"
          class="flex items-center gap-3 px-3 py-3 rounded-none border-l-2 border-transparent text-[#333333] bg-white text-[#121212] border-2 border-transparent relative before:content-[''] before:absolute before:inset-0 before:translate-x-0 before:translate-y-2 before:bg-[repeating-linear-gradient(135deg,#121212_0px,#121212_4px,#FFFFFF_4px,#FFFFFF_8px)] before:[clip-path:inset(92%_0_0_0)] before:opacity-0 before:pointer-events-none hover:before:opacity-100 hover:border-[#121212] hover:shadow-none hover:-translate-y-1 hover:-translate-x-0.5 active:bg-[#E60012] active:text-white active:translate-x-1 active:translate-y-1 active:shadow-none transition-all duration-150 font-bold font-sans"
        >
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.8" d="M8 5h8M8 9h8M8 13h5m-8-9h14a2 2 0 012 2v12a2 2 0 01-2 2H5a2 2 0 01-2-2V6a2 2 0 012-2z"/>
          </svg>
          Transactions
        </NuxtLink>

        <NuxtLink
          to="/admin/game-transaksi"
          active-class="!bg-[#E60012] !text-[#FFFFFF] !border-[#121212]"
          class="flex items-center gap-3 px-3 py-3 rounded-none border-l-2 border-transparent text-[#333333] bg-white text-[#121212] border-2 border-transparent relative before:content-[''] before:absolute before:inset-0 before:translate-x-0 before:translate-y-2 before:bg-[repeating-linear-gradient(135deg,#121212_0px,#121212_4px,#FFFFFF_4px,#FFFFFF_8px)] before:[clip-path:inset(92%_0_0_0)] before:opacity-0 before:pointer-events-none hover:before:opacity-100 hover:border-[#121212] hover:shadow-none hover:-translate-y-1 hover:-translate-x-0.5 active:bg-[#E60012] active:text-white active:translate-x-1 active:translate-y-1 active:shadow-none transition-all duration-150 font-bold font-sans"
        >
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.8" d="M4 5h16v14H4zM8 9h8M8 13h5"/>
          </svg>
          Game Orders
        </NuxtLink>

        <NuxtLink
          to="/admin/user"
          active-class="!bg-[#E60012] !text-[#FFFFFF] !border-[#121212]"
          class="flex items-center gap-3 px-3 py-3 rounded-none border-l-2 border-transparent text-[#333333] bg-white text-[#121212] border-2 border-transparent relative before:content-[''] before:absolute before:inset-0 before:translate-x-0 before:translate-y-2 before:bg-[repeating-linear-gradient(135deg,#121212_0px,#121212_4px,#FFFFFF_4px,#FFFFFF_8px)] before:[clip-path:inset(92%_0_0_0)] before:opacity-0 before:pointer-events-none hover:before:opacity-100 hover:border-[#121212] hover:shadow-none hover:-translate-y-1 hover:-translate-x-0.5 active:bg-[#E60012] active:text-white active:translate-x-1 active:translate-y-1 active:shadow-none transition-all duration-150 font-bold font-sans"
        >
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.8" d="M16 20H4v-1a6 6 0 0112 0v1zm-6-10a4 4 0 100-8 4 4 0 000 8zm8-1a4 4 0 10-2-7.46M20 20h-2v-1a6 6 0 00-3-5.2"/>
          </svg>
          Customers
        </NuxtLink>

        <p class="px-3 pt-6 pb-2 text-[10px] font-extrabold uppercase tracking-[1.7px] text-[#777777]">
          Game Catalog
        </p>

        <NuxtLink
          to="/admin/product"
          active-class="!bg-[#E60012] !text-[#FFFFFF] !border-[#121212]"
          class="flex items-center gap-3 px-3 py-3 rounded-none border-l-2 border-transparent text-[#333333] bg-white text-[#121212] border-2 border-transparent relative before:content-[''] before:absolute before:inset-0 before:translate-x-0 before:translate-y-2 before:bg-[repeating-linear-gradient(135deg,#121212_0px,#121212_4px,#FFFFFF_4px,#FFFFFF_8px)] before:[clip-path:inset(92%_0_0_0)] before:opacity-0 before:pointer-events-none hover:before:opacity-100 hover:border-[#121212] hover:shadow-none hover:-translate-y-1 hover:-translate-x-0.5 active:bg-[#E60012] active:text-white active:translate-x-1 active:translate-y-1 active:shadow-none transition-all duration-150 font-bold font-sans"
        >
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.8" d="M4 7l8-4 8 4v10l-8 4-8-4V7zm0 0l8 4m8-4l-8 4m0 0v10m-4-12l8-4"/>
          </svg>
          Games
        </NuxtLink>

        <NuxtLink
          to="/admin/kategori"
          active-class="!bg-[#E60012] !text-[#FFFFFF] !border-[#121212]"
          class="flex items-center gap-3 px-3 py-3 rounded-none border-l-2 border-transparent text-[#333333] bg-white text-[#121212] border-2 border-transparent relative before:content-[''] before:absolute before:inset-0 before:translate-x-0 before:translate-y-2 before:bg-[repeating-linear-gradient(135deg,#121212_0px,#121212_4px,#FFFFFF_4px,#FFFFFF_8px)] before:[clip-path:inset(92%_0_0_0)] before:opacity-0 before:pointer-events-none hover:before:opacity-100 hover:border-[#121212] hover:shadow-none hover:-translate-y-1 hover:-translate-x-0.5 active:bg-[#E60012] active:text-white active:translate-x-1 active:translate-y-1 active:shadow-none transition-all duration-150 font-bold font-sans"
        >
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.8" d="M20 13l-7 7-10-10V3h7l10 10zM7 7h.01"/>
          </svg>
          Genres
        </NuxtLink>

        <p class="px-3 pt-6 pb-2 text-[10px] font-extrabold uppercase tracking-[1.7px] text-[#777777]">
          Store Content
        </p>

        <NuxtLink
          to="/admin/slides"
          active-class="!bg-[#E60012] !text-[#FFFFFF] !border-[#121212]"
          class="flex items-center gap-3 px-3 py-3 rounded-none border-l-2 border-transparent text-[#333333] bg-white text-[#121212] border-2 border-transparent relative before:content-[''] before:absolute before:inset-0 before:translate-x-0 before:translate-y-2 before:bg-[repeating-linear-gradient(135deg,#121212_0px,#121212_4px,#FFFFFF_4px,#FFFFFF_8px)] before:[clip-path:inset(92%_0_0_0)] before:opacity-0 before:pointer-events-none hover:before:opacity-100 hover:border-[#121212] hover:shadow-none hover:-translate-y-1 hover:-translate-x-0.5 active:bg-[#E60012] active:text-white active:translate-x-1 active:translate-y-1 active:shadow-none transition-all duration-150 font-bold font-sans"
        >
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.8" d="M4 5h16v14H4zM4 15l5-5 4 4 3-3 4 4M9 9h.01"/>
          </svg>
          Featured Content
        </NuxtLink>
      </nav>
    </div>

    <div class="p-4 border-t border-[#121212] space-y-2 text-[11px] font-sans">
      <NuxtLink
        to="/"
        class="w-full flex items-center gap-3 py-3 px-3 bg-[#FFFFFF] hover:bg-[#E8E6DE] rounded-none transition text-[#121212] hover:text-[#FFFFFF] font-semibold font-sans"
      >
        <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.8" d="M10 19l-7-7m0 0l7-7m-7 7h18"/>
        </svg>
        View Game Store
      </NuxtLink>

      <button style="font-family: Arial, 'Plus Jakarta Sans', sans-serif; font-size: 11px; font-weight: 700;"
        @click="logout"
        class="w-full flex items-center gap-3 py-3 px-3 rounded-none text-[#E60012] hover:text-[#FFFFFF] hover:bg-[#F5DADB] transition font-semibold font-sans"
      >
        <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.8" d="M17 16l4-4m0 0l-4-4m4 4H7m6 4v1a3 3 0 01-3 3H6a3 3 0 01-3-3V7a3 3 0 013-3h4a3 3 0 013 3v1"/>
        </svg>
        Sign Out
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