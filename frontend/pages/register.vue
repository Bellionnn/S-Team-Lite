<template>
  <div class="min-h-screen bg-[#F5F4EE] [background-image:radial-gradient(#121212_0.8px,transparent_0.8px)] [background-size:12px_12px] flex flex-col justify-between text-[#121212]">
    <!-- Header Mini [GS] Game Store -->
    <header class="bg-white py-4 border-b-[4px] border-[#121212] shadow-[0_5px_0_#DC143C] relative z-10">
      <div class="w-full px-4 sm:px-6 lg:px-10 flex items-center justify-between">
        <NuxtLink to="/" class="flex items-center gap-1.5">
          <span class="text-2xl font-black text-[#121212] tracking-tight uppercase">
            <span class="text-[#DC143C]">[GS]</span> <span class="text-[#121212]">Game Store</span>
          </span>
          <span class="text-lg font-black text-[#121212] ml-3 border-l border-[#121212] pl-3">{{ t('register.headerLabel') }}</span>
        </NuxtLink>
        <NuxtLink to="/login" class="text-xs text-[#E60012] hover:text-[#121212] hover:underline font-bold">{{ t('register.alreadyHave') }}</NuxtLink>
      </div>
    </header>

    <main class="max-w-6xl mx-auto px-4 py-10 flex-1 w-full flex items-center justify-center md:justify-between">
      <!-- Left Hero Banner -->
      <div class="hidden md:flex relative flex-col text-[#121212] max-w-md border-2 border-[#121212] border-l-[10px] border-l-[#DC143C] bg-white p-7 shadow-[9px_9px_0_#121212]  after:content-[quote(POW!)] after:absolute after:-top-5 after:-right-4 after:bg-[#DC143C] after:text-white after:font-black after:text-xl after:px-3 after:py-1 after:border-2 after:border-[#121212] after:rotate-12 after:shadow-[3px_3px_0_#121212]">
        <div class="text-4xl font-black tracking-tight mb-4 leading-tight uppercase text-[#121212] drop-shadow-[2px_2px_0_#DC143C]">
          {{ t('register.heroTitle') }}
        </div>
        <p class="text-[#555555] text-sm leading-relaxed font-normal">
          {{ t('register.heroDescription') }}
        </p>
      </div>

      <!-- Right Register Card -->
      <div class="relative bg-white p-8 w-full max-w-md border-[3px] border-[#121212] shadow-[10px_10px_0_#121212] before:content-[quote( )] before:absolute before:top-2 before:right-2 before:w-3 before:h-3 before:bg-[#DC143C] before:border before:border-[#121212]">
        <h2 class="text-2xl font-black text-[#121212] mb-5 uppercase border-b-[3px] border-[#DC143C] pb-3 tracking-tight">{{ t('register.title') }}</h2>

        <div v-if="errorMessage" class="mb-4 p-3 bg-[#FFF0F0] border border-[#E60012] border-l-4 text-[#B8000E] text-xs">
          {{ errorMessage }}
        </div>

        <form @submit.prevent="handleRegister" class="space-y-3.5 text-xs">
          <div>
            <label class="block text-[#121212] font-black mb-1 uppercase tracking-wide">{{ t('register.fullName') }}</label>
            <input
              v-model="name"
              type="text"
              required
              :placeholder="t('register.fullNamePlaceholder')"
              class="w-full px-3.5 py-2.5 border-2 border-[#121212] rounded-none bg-[#F5F4EE] text-[#121212] focus:outline-none focus:border-[#DC143C] focus:ring-2 focus:ring-[#DC143C] focus:bg-white text-sm transition-all"
            />
          </div>

          <div>
            <label class="block text-[#121212] font-black mb-1 uppercase tracking-wide">{{ t('register.email') }}</label>
            <input
              v-model="email"
              type="email"
              required
              :placeholder="t('register.emailPlaceholder')"
              class="w-full px-3.5 py-2.5 border-2 border-[#121212] rounded-none bg-[#F5F4EE] text-[#121212] focus:outline-none focus:border-[#DC143C] focus:ring-2 focus:ring-[#DC143C] focus:bg-white text-sm transition-all"
            />
          </div>

          <div>
            <label class="block text-[#121212] font-black mb-1 uppercase tracking-wide">{{ t('register.phone') }}</label>
            <input
              v-model="phone"
              type="tel"
              inputmode="numeric"
              maxlength="20"
              :placeholder="t('register.phonePlaceholder')"
              @input="phone = phone.replace(/[^0-9]/g, '').slice(0, 20)"
              class="w-full px-3.5 py-2.5 border-2 border-[#121212] rounded-none bg-[#F5F4EE] text-[#121212] focus:outline-none focus:border-[#DC143C] focus:ring-2 focus:ring-[#DC143C] focus:bg-white text-sm transition-all"
            />
          </div>

          <div>
            <label class="block text-[#121212] font-black mb-1 uppercase tracking-wide">{{ t('register.address') }}</label>
            <input
              v-model="address"
              type="text"
              :placeholder="t('register.addressPlaceholder')"
              class="w-full px-3.5 py-2.5 border-2 border-[#121212] rounded-none bg-[#F5F4EE] text-[#121212] focus:outline-none focus:border-[#DC143C] focus:ring-2 focus:ring-[#DC143C] focus:bg-white text-sm transition-all"
            />
          </div>

          <div>
            <label class="block text-[#121212] font-black mb-1 uppercase tracking-wide">{{ t('register.password') }}</label>
            <input
              v-model="password"
              type="password"
              required
              :placeholder="t('register.passwordPlaceholder')"
              class="w-full px-3.5 py-2.5 border-2 border-[#121212] rounded-none bg-[#F5F4EE] text-[#121212] focus:outline-none focus:border-[#DC143C] focus:ring-2 focus:ring-[#DC143C] focus:bg-white text-sm transition-all"
            />
          </div>

          <div>
            <label class="block text-[#121212] font-black mb-1 uppercase tracking-wide">{{ t('register.confirmPassword') }}</label>
            <input
              v-model="confirmPassword"
              type="password"
              required
              :placeholder="t('register.confirmPasswordPlaceholder')"
              class="w-full px-3.5 py-2.5 border-2 border-[#121212] rounded-none bg-[#F5F4EE] text-[#121212] focus:outline-none focus:border-[#DC143C] focus:ring-2 focus:ring-[#DC143C] focus:bg-white text-sm transition-all"
            />
          </div>

          <button
            type="submit"
            :disabled="loading"
            class="w-full bg-[#DC143C] hover:bg-[#A90F2D] text-white py-3.5 rounded-none border-2 border-[#121212] font-black text-sm shadow-[5px_5px_0_#121212] hover:shadow-[2px_2px_0_#121212] hover:translate-x-[3px] hover:translate-y-[3px] active:translate-x-[5px] active:translate-y-[5px] active:shadow-none transition-all duration-150 disabled:opacity-50 disabled:cursor-not-allowed tracking-[0.15em] uppercase mt-3 cursor-pointer"
          >
            <span v-if="loading">{{ t('register.creating') }}</span>
            <span v-else>{{ t('register.create') }}</span>
          </button>
        </form>

        <div class="mt-6 pt-4 border-t border-[#D8D8D8] text-center text-xs text-[#555555]">
          {{ t('register.alreadyHaveShort') }}
          <NuxtLink to="/login" class="text-[#E60012] font-black hover:text-[#121212] hover:underline ml-1">
            {{ t('register.signIn') }}
          </NuxtLink>
        </div>
      </div>
    </main>

    <!-- Footer Mini -->
    <footer class="bg-[#121212] text-white/90 py-5 text-center text-xs border-t-[4px] border-[#DC143C] shadow-[0_-4px_0_#121212] font-bold tracking-wider">
      {{ t('register.copyright') }}
    </footer>
  </div>
</template>

<script setup lang="ts">
import { useAuthStore } from '~/stores/auth'

const authStore = useAuthStore()
const { t } = useLanguage()

const name = ref('')
const email = ref('')
const phone = ref('')
const address = ref('')
const password = ref('')
const confirmPassword = ref('')
const loading = ref(false)
const errorMessage = ref('')

const handleRegister = async () => {
  if (password.value !== confirmPassword.value) {
    errorMessage.value = t('register.passwordMismatch')
    return
  }

  loading.value = true
  errorMessage.value = ''

  const res = await authStore.register({
    name: name.value,
    email: email.value,
    password: password.value,
    phone: phone.value,
    address: address.value
  })

  loading.value = false

  if (res.success) {
    navigateTo('/')
  } else {
    errorMessage.value = res.message
  }
}
</script>
