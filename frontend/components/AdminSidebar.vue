<template>
  <aside class="gs-sidebar w-64 min-h-screen flex flex-col justify-between flex-shrink-0 bg-[var(--gs-color-surface-raised)] text-[var(--gs-color-text)] border-r border-[var(--gs-color-border)]" :class="{ expanded }" @keydown.esc="expanded = false">
    <button class="gs-menu-toggle" type="button" :aria-expanded="expanded" @click="expanded = !expanded">
      <span>[GS] {{ t('admin.controlPanel') }}</span><span aria-hidden="true">{{ expanded ? '×' : '☰' }}</span>
    </button>
    <div>
      <div class="px-5 py-6 bg-[var(--gs-color-surface-raised)] border-b-[4px] border-[var(--gs-color-secondary)] shadow-[0_5px_0_var(--gs-color-accent)]">
        <div class="flex items-center gap-3">
          <div>
            <div class="whitespace-nowrap">
  <span class="text-2xl font-black text-[var(--gs-color-text)] tracking-tight uppercase">
    <span class="text-[var(--gs-color-accent)]">[GS]</span> <span class="text-[var(--gs-color-primary)]">Game Store</span>
  </span>
</div>
            <p class="text-[10px] uppercase tracking-[1.7px] text-[var(--gs-color-accent)] font-extrabold mt-1">{{ t('admin.brand') }}</p>
          </div>
        </div>
      </div>

      <nav class="px-3 py-4 space-y-1 text-[11px] font-sans">
        <p class="px-3 pt-2 pb-2 text-[10px] font-extrabold uppercase tracking-[1.7px] text-[var(--gs-color-text-muted)]">
          {{ t('admin.overview') }}
        </p>

        <NuxtLink
          to="/admin"
          exact-active-class="!bg-[var(--gs-color-accent)] !text-[var(--gs-color-text-on-accent)] !border-[var(--gs-color-accent-hover)]"
          class="flex items-center gap-3 px-3 py-3 rounded-none border-l-2 border-transparent text-[var(--gs-color-text)] bg-transparent border-2 border-transparent relative before:content-[''] before:absolute before:inset-0 before:translate-x-0 before:translate-y-2 before:bg-[repeating-linear-gradient(135deg,var(--gs-color-accent)_0px,var(--gs-color-accent)_4px,transparent_4px,transparent_8px)] before:[clip-path:inset(92%_0_0_0)] before:opacity-0 before:pointer-events-none hover:before:opacity-100 hover:border-[var(--gs-color-primary)] hover:bg-[var(--gs-color-surface-muted)] hover:shadow-none hover:-translate-y-1 hover:-translate-x-0.5 active:bg-[var(--gs-color-accent-hover)] active:text-[var(--gs-color-text-on-accent)] active:translate-x-1 active:translate-y-1 active:shadow-none transition-all duration-150 font-bold font-sans"
        >
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.8" d="M3 12l9-9 9 9M5 10v10h14V10M9 20v-6h6v6"/>
          </svg>
          {{ t('admin.dashboard') }}
        </NuxtLink>

        <NuxtLink
          to="/admin/transaksi"
          active-class="!bg-[var(--gs-color-accent)] !text-[var(--gs-color-text-on-accent)] !border-[var(--gs-color-accent-hover)]"
          class="flex items-center gap-3 px-3 py-3 rounded-none border-l-2 border-transparent text-[var(--gs-color-text)] bg-transparent border-2 border-transparent relative before:content-[''] before:absolute before:inset-0 before:translate-x-0 before:translate-y-2 before:bg-[repeating-linear-gradient(135deg,var(--gs-color-accent)_0px,var(--gs-color-accent)_4px,transparent_4px,transparent_8px)] before:[clip-path:inset(92%_0_0_0)] before:opacity-0 before:pointer-events-none hover:before:opacity-100 hover:border-[var(--gs-color-primary)] hover:bg-[var(--gs-color-surface-muted)] hover:shadow-none hover:-translate-y-1 hover:-translate-x-0.5 active:bg-[var(--gs-color-accent-hover)] active:text-[var(--gs-color-text-on-accent)] active:translate-x-1 active:translate-y-1 active:shadow-none transition-all duration-150 font-bold font-sans"
        >
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.8" d="M8 5h8M8 9h8M8 13h5m-8-9h14a2 2 0 012 2v12a2 2 0 01-2 2H5a2 2 0 01-2-2V6a2 2 0 012-2z"/>
          </svg>
          {{ t('admin.transactions') }}
        </NuxtLink>

        <NuxtLink
          to="/admin/game-transaksi"
          active-class="!bg-[var(--gs-color-accent)] !text-[var(--gs-color-text-on-accent)] !border-[var(--gs-color-accent-hover)]"
          class="flex items-center gap-3 px-3 py-3 rounded-none border-l-2 border-transparent text-[var(--gs-color-text)] bg-transparent border-2 border-transparent relative before:content-[''] before:absolute before:inset-0 before:translate-x-0 before:translate-y-2 before:bg-[repeating-linear-gradient(135deg,var(--gs-color-accent)_0px,var(--gs-color-accent)_4px,transparent_4px,transparent_8px)] before:[clip-path:inset(92%_0_0_0)] before:opacity-0 before:pointer-events-none hover:before:opacity-100 hover:border-[var(--gs-color-primary)] hover:bg-[var(--gs-color-surface-muted)] hover:shadow-none hover:-translate-y-1 hover:-translate-x-0.5 active:bg-[var(--gs-color-accent-hover)] active:text-[var(--gs-color-text-on-accent)] active:translate-x-1 active:translate-y-1 active:shadow-none transition-all duration-150 font-bold font-sans"
        >
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.8" d="M4 5h16v14H4zM8 9h8M8 13h5"/>
          </svg>
          {{ t('admin.gameOrders') }}
        </NuxtLink>

        <NuxtLink
          to="/admin/refund"
          active-class="!bg-[var(--gs-color-accent)] !text-[var(--gs-color-text-on-accent)] !border-[var(--gs-color-accent-hover)]"
          class="flex items-center gap-3 px-3 py-3 rounded-none border-l-2 border-transparent text-[var(--gs-color-text)] bg-transparent border-2 border-transparent relative before:content-[''] before:absolute before:inset-0 before:translate-x-0 before:translate-y-2 before:bg-[repeating-linear-gradient(135deg,var(--gs-color-accent)_0px,var(--gs-color-accent)_4px,transparent_4px,transparent_8px)] before:[clip-path:inset(92%_0_0_0)] before:opacity-0 before:pointer-events-none hover:before:opacity-100 hover:border-[var(--gs-color-primary)] hover:bg-[var(--gs-color-surface-muted)] hover:shadow-none hover:-translate-y-1 hover:-translate-x-0.5 active:bg-[var(--gs-color-accent-hover)] active:text-[var(--gs-color-text-on-accent)] active:translate-x-1 active:translate-y-1 active:shadow-none transition-all duration-150 font-bold font-sans"
        >
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.8" d="M9 14 4 9l5-5M4 9h10a6 6 0 0 1 0 12h-3"/>
          </svg>
          {{ t('refund.adminTitle') }}
        </NuxtLink>

        <NuxtLink
          to="/admin/vouchers"
          active-class="!bg-[var(--gs-color-accent)] !text-[var(--gs-color-text-on-accent)] !border-[var(--gs-color-accent-hover)]"
          class="flex items-center gap-3 px-3 py-3 rounded-none border-l-2 border-transparent text-[var(--gs-color-text)] bg-transparent border-2 border-transparent relative before:content-[''] before:absolute before:inset-0 before:translate-x-0 before:translate-y-2 before:bg-[repeating-linear-gradient(135deg,var(--gs-color-accent)_0px,var(--gs-color-accent)_4px,transparent_4px,transparent_8px)] before:[clip-path:inset(92%_0_0_0)] before:opacity-0 before:pointer-events-none hover:before:opacity-100 hover:border-[var(--gs-color-primary)] hover:bg-[var(--gs-color-surface-muted)] hover:shadow-none hover:-translate-y-1 hover:-translate-x-0.5 active:bg-[var(--gs-color-accent-hover)] active:text-[var(--gs-color-text-on-accent)] active:translate-x-1 active:translate-y-1 active:shadow-none transition-all duration-150 font-bold font-sans"
        >
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.8" d="M3 9V7a2 2 0 012-2h14a2 2 0 012 2v2a3 3 0 000 6v2a2 2 0 01-2 2H5a2 2 0 01-2-2v-2a3 3 0 000-6zM13 5v2m0 4v2m0 4v2"/>
          </svg>
          {{ t('admin.vouchers') }}
        </NuxtLink>

        <NuxtLink
          to="/admin/rewards"
          active-class="!bg-[var(--gs-color-accent)] !text-[var(--gs-color-text-on-accent)] !border-[var(--gs-color-accent-hover)]"
          class="flex items-center gap-3 px-3 py-3 rounded-none border-l-2 border-transparent text-[var(--gs-color-text)] bg-transparent border-2 border-transparent relative before:content-[''] before:absolute before:inset-0 before:translate-x-0 before:translate-y-2 before:bg-[repeating-linear-gradient(135deg,var(--gs-color-accent)_0px,var(--gs-color-accent)_4px,transparent_4px,transparent_8px)] before:[clip-path:inset(92%_0_0_0)] before:opacity-0 before:pointer-events-none hover:before:opacity-100 hover:border-[var(--gs-color-primary)] hover:bg-[var(--gs-color-surface-muted)] hover:shadow-none hover:-translate-y-1 hover:-translate-x-0.5 active:bg-[var(--gs-color-accent-hover)] active:text-[var(--gs-color-text-on-accent)] active:translate-x-1 active:translate-y-1 active:shadow-none transition-all duration-150 font-bold font-sans"
        >
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.8" d="M11.049 2.927c.3-.921 1.603-.921 1.902 0l1.519 4.674a1 1 0 00.95.69h4.915c.969 0 1.371 1.24.588 1.81l-3.976 2.888a1 1 0 00-.363 1.118l1.518 4.674c.3.922-.755 1.688-1.538 1.118l-3.976-2.888a1 1 0 00-1.176 0l-3.976 2.888c-.783.57-1.838-.197-1.538-1.118l1.518-4.674a1 1 0 00-.363-1.118l-3.976-2.888c-.784-.57-.38-1.81.588-1.81h4.914a1 1 0 00.951-.69l1.519-4.674z"/>
          </svg>
          {{ t('admin.rewards') }}
        </NuxtLink>

        <NuxtLink
          to="/admin/bug-reports"
          active-class="!bg-[var(--gs-color-accent)] !text-[var(--gs-color-text-on-accent)] !border-[var(--gs-color-accent-hover)]"
          class="flex items-center gap-3 px-3 py-3 rounded-none border-l-2 border-transparent text-[var(--gs-color-text)] bg-transparent border-2 border-transparent relative before:content-[''] before:absolute before:inset-0 before:translate-x-0 before:translate-y-2 before:bg-[repeating-linear-gradient(135deg,var(--gs-color-accent)_0px,var(--gs-color-accent)_4px,transparent_4px,transparent_8px)] before:[clip-path:inset(92%_0_0_0)] before:opacity-0 before:pointer-events-none hover:before:opacity-100 hover:border-[var(--gs-color-primary)] hover:bg-[var(--gs-color-surface-muted)] hover:shadow-none hover:-translate-y-1 hover:-translate-x-0.5 active:bg-[var(--gs-color-accent-hover)] active:text-[var(--gs-color-text-on-accent)] active:translate-x-1 active:translate-y-1 active:shadow-none transition-all duration-150 font-bold font-sans"
        >
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.8" d="M12 9v4m0 4h.01M10.29 3.86L1.82 18a2 2 0 001.71 3h16.94a2 2 0 001.71-3L13.71 3.86a2 2 0 00-3.42 0z"/>
          </svg>
          {{ t('admin.bugReports') }}
        </NuxtLink>

        <NuxtLink
          to="/admin/user"
          active-class="!bg-[var(--gs-color-accent)] !text-[var(--gs-color-text-on-accent)] !border-[var(--gs-color-accent-hover)]"
          class="flex items-center gap-3 px-3 py-3 rounded-none border-l-2 border-transparent text-[var(--gs-color-text)] bg-transparent border-2 border-transparent relative before:content-[''] before:absolute before:inset-0 before:translate-x-0 before:translate-y-2 before:bg-[repeating-linear-gradient(135deg,var(--gs-color-accent)_0px,var(--gs-color-accent)_4px,transparent_4px,transparent_8px)] before:[clip-path:inset(92%_0_0_0)] before:opacity-0 before:pointer-events-none hover:before:opacity-100 hover:border-[var(--gs-color-primary)] hover:bg-[var(--gs-color-surface-muted)] hover:shadow-none hover:-translate-y-1 hover:-translate-x-0.5 active:bg-[var(--gs-color-accent-hover)] active:text-[var(--gs-color-text-on-accent)] active:translate-x-1 active:translate-y-1 active:shadow-none transition-all duration-150 font-bold font-sans"
        >
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.8" d="M16 20H4v-1a6 6 0 0112 0v1zm-6-10a4 4 0 100-8 4 4 0 000 8zm8-1a4 4 0 10-2-7.46M20 20h-2v-1a6 6 0 00-3-5.2"/>
          </svg>
          {{ t('admin.customers') }}
        </NuxtLink>

        <p class="px-3 pt-6 pb-2 text-[10px] font-extrabold uppercase tracking-[1.7px] text-[var(--gs-color-text-muted)]">
          {{ t('admin.catalog') }}
        </p>

        <NuxtLink
          to="/admin/product"
          active-class="!bg-[var(--gs-color-accent)] !text-[var(--gs-color-text-on-accent)] !border-[var(--gs-color-accent-hover)]"
          class="flex items-center gap-3 px-3 py-3 rounded-none border-l-2 border-transparent text-[var(--gs-color-text)] bg-transparent border-2 border-transparent relative before:content-[''] before:absolute before:inset-0 before:translate-x-0 before:translate-y-2 before:bg-[repeating-linear-gradient(135deg,var(--gs-color-accent)_0px,var(--gs-color-accent)_4px,transparent_4px,transparent_8px)] before:[clip-path:inset(92%_0_0_0)] before:opacity-0 before:pointer-events-none hover:before:opacity-100 hover:border-[var(--gs-color-primary)] hover:bg-[var(--gs-color-surface-muted)] hover:shadow-none hover:-translate-y-1 hover:-translate-x-0.5 active:bg-[var(--gs-color-accent-hover)] active:text-[var(--gs-color-text-on-accent)] active:translate-x-1 active:translate-y-1 active:shadow-none transition-all duration-150 font-bold font-sans"
        >
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.8" d="M4 7l8-4 8 4v10l-8 4-8-4V7zm0 0l8 4m8-4l-8 4m0 0v10m-4-12l8-4"/>
          </svg>
          {{ t('admin.games') }}
        </NuxtLink>

        <NuxtLink
          to="/admin/kategori"
          active-class="!bg-[var(--gs-color-accent)] !text-[var(--gs-color-text-on-accent)] !border-[var(--gs-color-accent-hover)]"
          class="flex items-center gap-3 px-3 py-3 rounded-none border-l-2 border-transparent text-[var(--gs-color-text)] bg-transparent border-2 border-transparent relative before:content-[''] before:absolute before:inset-0 before:translate-x-0 before:translate-y-2 before:bg-[repeating-linear-gradient(135deg,var(--gs-color-accent)_0px,var(--gs-color-accent)_4px,transparent_4px,transparent_8px)] before:[clip-path:inset(92%_0_0_0)] before:opacity-0 before:pointer-events-none hover:before:opacity-100 hover:border-[var(--gs-color-primary)] hover:bg-[var(--gs-color-surface-muted)] hover:shadow-none hover:-translate-y-1 hover:-translate-x-0.5 active:bg-[var(--gs-color-accent-hover)] active:text-[var(--gs-color-text-on-accent)] active:translate-x-1 active:translate-y-1 active:shadow-none transition-all duration-150 font-bold font-sans"
        >
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.8" d="M20 13l-7 7-10-10V3h7l10 10zM7 7h.01"/>
          </svg>
          {{ t('admin.genres') }}
        </NuxtLink>

        <NuxtLink
          to="/admin/game-events"
          active-class="!bg-[var(--gs-color-accent)] !text-[var(--gs-color-text-on-accent)] !border-[var(--gs-color-accent-hover)]"
          class="flex items-center gap-3 px-3 py-3 rounded-none border-l-2 border-transparent text-[var(--gs-color-text)] bg-transparent border-2 border-transparent relative before:content-[''] before:absolute before:inset-0 before:translate-x-0 before:translate-y-2 before:bg-[repeating-linear-gradient(135deg,var(--gs-color-accent)_0px,var(--gs-color-accent)_4px,transparent_4px,transparent_8px)] before:[clip-path:inset(92%_0_0_0)] before:opacity-0 before:pointer-events-none hover:before:opacity-100 hover:border-[var(--gs-color-primary)] hover:bg-[var(--gs-color-surface-muted)] hover:shadow-none hover:-translate-y-1 hover:-translate-x-0.5 active:bg-[var(--gs-color-accent-hover)] active:text-[var(--gs-color-text-on-accent)] active:translate-x-1 active:translate-y-1 active:shadow-none transition-all duration-150 font-bold font-sans"
        >
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.8" d="M13 10V3L4 14h7v7l9-11h-7z"/>
          </svg>
          {{ t('admin.gameEvents') }}
        </NuxtLink>

        <NuxtLink
          to="/admin/seasonal-sales"
          active-class="!bg-[var(--gs-color-accent)] !text-[var(--gs-color-text-on-accent)] !border-[var(--gs-color-accent-hover)]"
          class="flex items-center gap-3 px-3 py-3 rounded-none border-l-2 border-transparent text-[var(--gs-color-text)] bg-transparent border-2 border-transparent relative before:content-[''] before:absolute before:inset-0 before:translate-x-0 before:translate-y-2 before:bg-[repeating-linear-gradient(135deg,var(--gs-color-accent)_0px,var(--gs-color-accent)_4px,transparent_4px,transparent_8px)] before:[clip-path:inset(92%_0_0_0)] before:opacity-0 before:pointer-events-none hover:before:opacity-100 hover:border-[var(--gs-color-primary)] hover:bg-[var(--gs-color-surface-muted)] hover:shadow-none hover:-translate-y-1 hover:-translate-x-0.5 active:bg-[var(--gs-color-accent-hover)] active:text-[var(--gs-color-text-on-accent)] active:translate-x-1 active:translate-y-1 active:shadow-none transition-all duration-150 font-bold font-sans"
        >
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.8" d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z"/>
          </svg>
          {{ t('admin.seasonalSales') }}
        </NuxtLink>

        <p class="px-3 pt-6 pb-2 text-[10px] font-extrabold uppercase tracking-[1.7px] text-[var(--gs-color-text-muted)]">
          {{ t('admin.content') }}
        </p>

        <NuxtLink
          to="/admin/slides"
          active-class="!bg-[var(--gs-color-accent)] !text-[var(--gs-color-text-on-accent)] !border-[var(--gs-color-accent-hover)]"
          class="flex items-center gap-3 px-3 py-3 rounded-none border-l-2 border-transparent text-[var(--gs-color-text)] bg-transparent border-2 border-transparent relative before:content-[''] before:absolute before:inset-0 before:translate-x-0 before:translate-y-2 before:bg-[repeating-linear-gradient(135deg,var(--gs-color-accent)_0px,var(--gs-color-accent)_4px,transparent_4px,transparent_8px)] before:[clip-path:inset(92%_0_0_0)] before:opacity-0 before:pointer-events-none hover:before:opacity-100 hover:border-[var(--gs-color-primary)] hover:bg-[var(--gs-color-surface-muted)] hover:shadow-none hover:-translate-y-1 hover:-translate-x-0.5 active:bg-[var(--gs-color-accent-hover)] active:text-[var(--gs-color-text-on-accent)] active:translate-x-1 active:translate-y-1 active:shadow-none transition-all duration-150 font-bold font-sans"
        >
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.8" d="M4 5h16v14H4zM4 15l5-5 4 4 3-3 4 4M9 9h.01"/>
          </svg>
          {{ t('admin.featured') }}
        </NuxtLink>
      </nav>
    </div>

    <div class="p-4 border-t border-[var(--gs-color-border)] space-y-2 text-[11px] font-sans">
      <NuxtLink
          to="/games"
        class="w-full flex items-center gap-3 py-3 px-3 bg-[var(--gs-color-surface-muted)] hover:bg-[var(--gs-color-secondary)] rounded-none transition text-[var(--gs-color-text)] hover:text-[var(--gs-color-primary)] font-semibold font-sans"
      >
        <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.8" d="M10 19l-7-7m0 0l7-7m-7 7h18"/>
        </svg>
        {{ t('admin.viewStore') }}
      </NuxtLink>

      <button style="font-family: Arial, 'Plus Jakarta Sans', sans-serif; font-size: 11px; font-weight: 700;"
        @click="logout"
        class="w-full flex items-center gap-3 py-3 px-3 rounded-none bg-[var(--gs-color-accent)] text-[var(--gs-color-text-on-accent)] hover:bg-[var(--gs-color-accent-hover)] hover:-translate-y-1 transition font-semibold font-sans"
      >
        <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.8" d="M17 16l4-4m0 0l-4-4m4 4H7m6 4v1a3 3 0 01-3 3H6a3 3 0 01-3-3V7a3 3 0 013-3h4a3 3 0 013 3v1"/>
        </svg>
        {{ t('admin.signOut') }}
      </button>
    </div>
  </aside>
</template>

<script setup lang="ts">
import { useAuthStore } from '~/stores/auth'

// Mengambil terjemahan sesuai bahasa aktif.
const { t } = useLanguage()

const authStore = useAuthStore()
const expanded = ref(false)

const logout = () => {
  authStore.logout('/admin/login')
}
</script>

<style scoped>
.gs-sidebar :focus-visible { outline: 2px solid var(--gs-color-focus); outline-offset: 2px; }
.gs-menu-toggle { display: none; }
.gs-sidebar nav { font-size: 13px; }
@media (max-width: 960px) {
  .gs-sidebar { width: 100%; min-height: 0; border: 0; border-bottom: 2px solid var(--gs-color-secondary); }
  .gs-sidebar:not(.expanded) > div { display: none; }
  .gs-menu-toggle { display: flex; justify-content: space-between; align-items: center; padding: 14px 18px; background: var(--gs-color-surface-muted); color: var(--gs-color-text); }
}
</style>

