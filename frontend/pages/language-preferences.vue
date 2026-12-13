<template>
  <main class="min-h-screen bg-[#F5F4EE] px-4 py-12 text-[#121212]"
    style="background-image: radial-gradient(circle, rgba(18,18,18,.24) 1.6px, transparent 1.9px); background-size: 12px 12px; background-attachment: fixed;">
    <div class="mx-auto max-w-3xl">
      <div class="border-2 border-[#121212] bg-white p-6 shadow-[7px_7px_0_#121212] sm:p-8">
        <p class="mb-2 text-xs font-black uppercase tracking-[.2em] text-[#c62828]">
          [GS] Game Store
        </p>

        <h1 class="mb-2 text-3xl font-black uppercase">
          Language Preferences
        </h1>

        <p class="mb-8 text-sm text-gray-600">
          Pilih bahasa yang ingin digunakan pada preferensi akun dan katalog.
        </p>

        <h2 class="mb-4 border-b-2 border-[#121212] pb-2 text-sm font-black uppercase">
          Select your language
        </h2>

        <div class="space-y-3">
          <button
            v-for="language in languages"
            :key="language"
            type="button"
            class="flex w-full items-center justify-between border-2 border-[#121212] px-4 py-4 text-left font-bold transition-all"
            :class="selectedLanguage === language
              ? 'bg-[#c62828] text-white shadow-[4px_4px_0_#121212]'
              : 'bg-[#F5F4EE] hover:bg-[#e8e4d9]'"
            @click="selectedLanguage = language"
          >
            <span>{{ language }}</span>
            <span v-if="selectedLanguage === language">✓</span>
          </button>
        </div>

        <div class="mt-8 flex flex-wrap gap-3">
          <button
            type="button"
            class="border-2 border-[#121212] bg-[#c62828] px-6 py-3 font-black text-white shadow-[4px_4px_0_#121212] transition hover:-translate-y-1"
            @click="saveLanguage"
          >
            SAVE PREFERENCES
          </button>

          <NuxtLink
            to="/games"
            class="border-2 border-[#121212] bg-white px-6 py-3 font-black shadow-[4px_4px_0_#121212] transition hover:-translate-y-1"
          >
            BACK TO STORE
          </NuxtLink>
        </div>

        <p v-if="savedMessage" class="mt-5 text-sm font-bold text-[#c62828]">
          {{ savedMessage }}
        </p>
      </div>
    </div>
  </main>
</template>

<script setup lang="ts">
// Daftar bahasa yang tersedia pada pengaturan toko
const languages = ['English', 'Bahasa Indonesia', '日本語']

// Pilihan bahasa aktif pada halaman ini
const selectedLanguage = useState<string>('gs_language', () => 'English')

// Status pesan setelah preferensi disimpan
const savedMessage = ref('')

onMounted(() => {
  selectedLanguage.value = localStorage.getItem('gs_language') || 'English'

  if (!languages.includes(selectedLanguage.value)) {
    selectedLanguage.value = 'English'
  }
})

const saveLanguage = () => {
  localStorage.setItem('gs_language', selectedLanguage.value)
  savedMessage.value = `Language preference saved: ${selectedLanguage.value}`
}
</script>