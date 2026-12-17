<template>
  <main class="min-h-screen bg-gs-background px-4 py-12 text-gs-text"
    style="background-image: radial-gradient(circle, rgba(42, 43, 46, .24) 1.6px, transparent 1.9px); background-size: 12px 12px; background-attachment: fixed;">
    <div class="mx-auto max-w-3xl">
      <div class="border-2 border-gs-text bg-gs-surface-raised p-6 shadow-[7px_7px_0_var(--gs-color-text)] sm:p-8">
        <p class="mb-2 text-xs font-black uppercase tracking-[.2em] text-gs-accent">
          [GS] Game Store
        </p>

        <h1 class="mb-2 text-3xl font-black uppercase">
          {{ t('preferences.title') }}
        </h1>

        <p class="mb-8 text-sm text-gs-text-muted">
          {{ t('preferences.description') }}
        </p>

        <h2 class="mb-4 border-b-2 border-gs-text pb-2 text-sm font-black uppercase">
          {{ t('preferences.selectLanguage') }}
        </h2>

        <div class="space-y-3">
          <button
            v-for="item in languages"
            :key="item.value"
            type="button"
            class="flex w-full items-center justify-between border-2 border-gs-text px-4 py-4 text-left font-bold transition-all"
            :class="selectedLanguage === item.value
              ? 'bg-gs-accent text-gs-text-on-accent shadow-[4px_4px_0_var(--gs-color-text)]'
              : 'bg-gs-background hover:bg-gs-surface-muted'"
            @click="chooseLanguage(item.value)"
          >
            <span>{{ item.label }}</span>
            <span v-if="selectedLanguage === item.value">✓</span>
          </button>
        </div>

        <div class="mt-8 flex flex-wrap gap-3">
          <ComicButton variant="primary" @click="saveLanguage">
            {{ t('preferences.save') }}
          </ComicButton>

          <ComicButton to="/games" variant="cream">
            {{ t('preferences.back') }}
          </ComicButton>
        </div>

        <p v-if="savedMessage" class="mt-5 text-sm font-bold text-gs-accent">
          {{ savedMessage }}
        </p>
      </div>
    </div>
  </main>
</template>

<script setup lang="ts">
import ComicButton from '~/components/comic/ComicButton.vue'
// Daftar bahasa yang ditampilkan pada preferensi toko.
const languages = [
  { value: 'English', label: 'English' },
  { value: 'Bahasa Indonesia', label: 'Bahasa Indonesia' },
  { value: 'Japanese', label: '日本語' }
]

// Menggunakan pengaturan bahasa global aplikasi.
const { language: selectedLanguage, setLanguage, t } = useLanguage()

// Menyimpan pesan setelah preferensi dipilih.
const savedMessage = ref('')

// Memproses pilihan bahasa yang didukung.
const chooseLanguage = (value: string) => {
  if (value === 'Japanese') {
    setLanguage(value)
    return
  }

  selectedLanguage.value = value as 'English' | 'Bahasa Indonesia'
}

// Menyimpan pilihan bahasa aktif.
const saveLanguage = () => {
  setLanguage(selectedLanguage.value)
  savedMessage.value = t('preferences.saved')
}
</script>