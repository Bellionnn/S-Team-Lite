<template>
  <div class="min-h-screen bg-gs-background [background-image:radial-gradient(var(--gs-color-text)_0.8px,transparent_0.8px)] [background-size:12px_12px] flex flex-col justify-between text-gs-text">
    <!-- Header Mini [GS] Game Store -->
    <header class="bg-gs-surface-raised py-4 border-b-[4px] border-gs-text shadow-[0_5px_0_var(--gs-color-accent)] relative z-10">
      <div class="w-full px-4 sm:px-6 lg:px-10 flex items-center justify-between">
        <NuxtLink to="/" class="flex items-center gap-1.5">
          <span class="text-2xl font-black text-gs-text tracking-tight uppercase">
            <span class="text-gs-accent">[GS]</span> <span class="text-gs-text">Game Store</span>
          </span>
          <span class="text-lg font-black text-gs-text ml-3 border-l border-gs-text pl-3">{{ t('register.headerLabel') }}</span>
        </NuxtLink>
        <NuxtLink to="/login" class="text-xs text-gs-accent hover:text-gs-text hover:underline font-bold">{{ t('register.alreadyHave') }}</NuxtLink>
      </div>
    </header>

    <main class="max-w-6xl mx-auto px-4 py-10 flex-1 w-full flex items-center justify-center md:justify-between">
      <!-- Left Hero Banner -->
      <div class="hidden md:flex relative flex-col text-gs-text max-w-md border-2 border-gs-text border-l-[10px] border-l-gs-accent bg-gs-surface-raised p-7 shadow-[9px_9px_0_var(--gs-color-text)]  after:content-[quote(POW!)] after:absolute after:-top-5 after:-right-4 after:bg-gs-accent after:text-gs-text-on-accent after:font-black after:text-xl after:px-3 after:py-1 after:border-2 after:border-gs-text after:rotate-12 after:shadow-[3px_3px_0_var(--gs-color-text)]">
        <div class="text-4xl font-black tracking-tight mb-4 leading-tight uppercase text-gs-text drop-shadow-[2px_2px_0_var(--gs-color-accent)]">
          {{ t('register.heroTitle') }}
        </div>
        <p class="text-gs-text-muted text-sm leading-relaxed font-normal">
          {{ t('register.heroDescription') }}
        </p>
      </div>

      <!-- Right Register Card -->
      <div class="relative bg-gs-surface-raised p-8 w-full max-w-md border-[3px] border-gs-text shadow-[10px_10px_0_var(--gs-color-text)] before:content-[quote( )] before:absolute before:top-2 before:right-2 before:w-3 before:h-3 before:bg-gs-accent before:border before:border-gs-text">
        <h1 style="font-family: var(--gs-font-heading)" class="text-2xl font-black text-gs-text mb-5 uppercase border-b-[3px] border-gs-accent pb-3 tracking-tight">{{ t('register.title') }}</h1>

        <div v-if="errorMessage" class="mb-4 p-3 bg-gs-background border border-gs-accent border-l-4 text-gs-danger text-xs" role="alert" aria-live="polite">
          {{ errorMessage }}
        </div>

        <form @submit.prevent="handleRegister" class="space-y-3.5 text-xs">
          <div>
            <label for="register-name" class="block text-gs-text font-black mb-1 uppercase tracking-wide">{{ t('register.fullName') }}</label>
            <input
              id="register-name"
              v-model="name"
              type="text"
              autocomplete="name"
              required
              maxlength="100"
              :placeholder="t('register.fullNamePlaceholder')"
              class="w-full px-3.5 py-2.5 border-2 border-gs-text rounded-none bg-gs-surface text-gs-text focus:outline-none focus:border-gs-accent focus:ring-2 focus:ring-gs-accent focus:bg-gs-surface-raised text-sm transition-all"
            />
          </div>

          <div>
            <label for="register-email" class="block text-gs-text font-black mb-1 uppercase tracking-wide">{{ t('register.email') }}</label>
            <input
              id="register-email"
              v-model="email"
              type="email"
              autocomplete="email"
              required
              :placeholder="t('register.emailPlaceholder')"
              class="w-full px-3.5 py-2.5 border-2 border-gs-text rounded-none bg-gs-surface text-gs-text focus:outline-none focus:border-gs-accent focus:ring-2 focus:ring-gs-accent focus:bg-gs-surface-raised text-sm transition-all"
            />
          </div>

          <div>
            <label for="register-phone" class="block text-gs-text font-black mb-1 uppercase tracking-wide">{{ t('register.phone') }}</label>
            <input
              id="register-phone"
              v-model="phone"
              type="tel"
              inputmode="numeric"
              autocomplete="tel"
              maxlength="13"
              :placeholder="t('register.phonePlaceholder')"
              @input="phone = phone.replace(/[^0-9]/g, '').slice(0, 13)"
              class="w-full px-3.5 py-2.5 border-2 border-gs-text rounded-none bg-gs-surface text-gs-text focus:outline-none focus:border-gs-accent focus:ring-2 focus:ring-gs-accent focus:bg-gs-surface-raised text-sm transition-all"
            />
          </div>

          <div>
            <label for="register-address" class="block text-gs-text font-black mb-1 uppercase tracking-wide">{{ t('register.address') }}</label>
            <input
              id="register-address"
              v-model="address"
              type="text"
              autocomplete="street-address"
              maxlength="1000"
              :placeholder="t('register.addressPlaceholder')"
              class="w-full px-3.5 py-2.5 border-2 border-gs-text rounded-none bg-gs-surface text-gs-text focus:outline-none focus:border-gs-accent focus:ring-2 focus:ring-gs-accent focus:bg-gs-surface-raised text-sm transition-all"
            />
          </div>

          <div>
            <label for="register-password" class="block text-gs-text font-black mb-1 uppercase tracking-wide">{{ t('register.password') }}</label>
            <input
              id="register-password"
              v-model="password"
              type="password"
              required
              minlength="8"
              autocomplete="new-password"
              :placeholder="t('register.passwordPlaceholder')"
              class="w-full px-3.5 py-2.5 border-2 border-gs-text rounded-none bg-gs-surface text-gs-text focus:outline-none focus:border-gs-accent focus:ring-2 focus:ring-gs-accent focus:bg-gs-surface-raised text-sm transition-all"
            />
          </div>

          <div>
            <label for="register-confirm-password" class="block text-gs-text font-black mb-1 uppercase tracking-wide">{{ t('register.confirmPassword') }}</label>
            <input
              id="register-confirm-password"
              v-model="confirmPassword"
              type="password"
              required
              minlength="8"
              autocomplete="new-password"
              :placeholder="t('register.confirmPasswordPlaceholder')"
              class="w-full px-3.5 py-2.5 border-2 border-gs-text rounded-none bg-gs-surface text-gs-text focus:outline-none focus:border-gs-accent focus:ring-2 focus:ring-gs-accent focus:bg-gs-surface-raised text-sm transition-all"
            />
          </div>

          <ComicButton
            type="submit"
            :disabled="loading"
            variant="primary"
            class="w-full bg-gs-accent hover:bg-gs-accent-hover text-gs-text-on-accent rounded-none border-2 border-gs-text font-black text-sm shadow-[5px_5px_0_var(--gs-color-text)] hover:shadow-[2px_2px_0_var(--gs-color-text)] hover:translate-x-[3px] hover:translate-y-[3px] active:translate-x-[5px] active:translate-y-[5px] active:shadow-none transition-all duration-150 disabled:opacity-50 disabled:cursor-not-allowed tracking-[0.15em] uppercase mt-3 cursor-pointer"
          >
            <span v-if="loading">{{ t('register.creating') }}</span>
            <span v-else>{{ t('register.create') }}</span>
          </ComicButton>
        </form>

        <div class="mt-6 pt-4 border-t border-gs-surface-muted text-center text-xs text-gs-text-muted">
          {{ t('register.alreadyHaveShort') }}
          <NuxtLink to="/login" class="text-gs-accent font-black hover:text-gs-text hover:underline ml-1">
            {{ t('register.signIn') }}
          </NuxtLink>
        </div>
      </div>
    </main>

    <!-- Footer Mini -->
    <footer class="bg-gs-text text-gs-text-on-accent/90 py-5 text-center text-xs border-t-[4px] border-gs-accent shadow-[0_-4px_0_var(--gs-color-text)] font-bold tracking-wider">
      {{ t('register.copyright') }}
    </footer>
  </div>
</template>

<script setup lang="ts">
import { useAuthStore } from '~/stores/auth'
import ComicButton from '~/components/comic/ComicButton.vue'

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
  const trimmedName = name.value.trim()
  const trimmedPhone = phone.value.trim()
  const trimmedAddress = address.value.trim()

  if (!trimmedName) {
    errorMessage.value = t('register.nameRequired')
    return
  }
  if (trimmedName.length > 100) {
    errorMessage.value = t('validation.nameTooLong')
    return
  }
  if (trimmedPhone && !/^\d{12,13}$/.test(trimmedPhone)) {
    errorMessage.value = t('validation.phone')
    return
  }
  if (trimmedAddress.length > 1000) {
    errorMessage.value = t('validation.addressTooLong')
    return
  }
  if (password.value.length < 8) {
    errorMessage.value = t('register.passwordTooShort')
    return
  }
  if (password.value !== confirmPassword.value) {
    errorMessage.value = t('register.passwordMismatch')
    return
  }

  loading.value = true
  errorMessage.value = ''

  const res = await authStore.register({
    name: trimmedName,
    email: email.value.trim(),
    password: password.value,
    phone: trimmedPhone,
    address: trimmedAddress
  })

  loading.value = false

  if (res.success) {
    navigateTo('/')
  } else {
    errorMessage.value = res.message
  }
}
</script>

<style scoped>
  ::placeholder {
    color: var(--gs-color-text-muted);
    opacity: 1;
  }
</style>
