<template>
  <div class="steam-login-page">
    <header class="login-header">
      <NuxtLink to="/" class="login-brand">
        <span style="color:#DC143C">[GS]</span>
        <span style="color:#121212">Game Store</span>
      </NuxtLink>
      <span class="header-label">{{ t('login.headerLabel') }}</span>
    </header>

    <main class="login-main">
      <section class="login-panel">
        <div class="login-heading">
          <span class="eyebrow">{{ t('login.eyebrow') }}</span>
          <h1>{{ t('login.title') }}</h1>
          <p>{{ t('login.description') }}</p>
        </div>

        <div v-if="errorMessage" class="login-error">
          {{ errorMessage }}
        </div>

        <form class="login-form" @submit.prevent="handleLogin">
          <label for="email">{{ t('login.accountNameLabel') }}</label>
          <input
            id="email"
            v-model="email"
            type="email"
            autocomplete="username"
            :placeholder="t('login.emailPlaceholder')"
            required
          />

          <label for="password">{{ t('login.passwordLabel') }}</label>
          <input
            id="password"
            v-model="password"
            type="password"
            autocomplete="current-password"
            :placeholder="t('login.passwordPlaceholder')"
            required
          />

          <button type="submit" :disabled="loading">
            {{ loading ? t('login.signingIn') : t('login.signIn') }}
          </button>
        </form>

        <div class="login-links">
          <p>{{ t('login.noAccount') }}</p>
          <NuxtLink to="/register">{{ t('login.createFreeAccount') }}</NuxtLink>
        </div>

        <div class="role-switch">
          <span>{{ t('login.adminQuestion') }}</span>
          <NuxtLink to="/admin/login">{{ t('login.adminSignIn') }}</NuxtLink>
        </div>
      </section>

      <p class="login-bottom">
        {{ t('login.bottomBrand') }}
        <span>{{ t('login.bottomTagline') }}</span>
      </p>
    </main>
  </div>
</template>

<script setup lang="ts">
import { useAuthStore } from '~/stores/auth'

definePageMeta({
  layout: false
})

const authStore = useAuthStore()
const { t } = useLanguage()

const email = ref('')
const password = ref('')
const loading = ref(false)
const errorMessage = ref('')

const handleLogin = async () => {
  if (loading.value) return

  loading.value = true
  errorMessage.value = ''

  try {
    const res = await authStore.login({
      email: email.value,
      password: password.value
    })

    if (!res.success) {
      errorMessage.value = res.message
      return
    }

    if (res.user?.role !== 'user') {
      await authStore.logout('/login')
      errorMessage.value = t('login.adminAccountError')
      return
    }

    await navigateTo('/')
  } catch {
    errorMessage.value = t('login.error')
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
/* Manga sign-in page */
.steam-login-page {
  min-height: 100vh;
  color: #121212;
  background-color: #F5F4EE;
  background-image:
    radial-gradient(circle, rgba(18, 18, 18, 0.24) 1.6px, transparent 1.9px),
    radial-gradient(circle at 85% 15%, rgba(216,216,216,0.45), transparent 28%);
  background-size: 12px 12px, auto;
  background-repeat: repeat, no-repeat;
  font-family: Arial, sans-serif;
}

.login-header {
  min-height: 76px;
  padding: 0 max(5%, calc((100% - 1100px) / 2));
  display: flex;
  align-items: center;
  gap: 30px;
  background: #FFFFFF;
  border-bottom: 4px solid #121212;
  box-shadow: 0 5px 0 #DC143C;
}

.login-brand {
  display: flex;
  align-items: center;
  gap: 6px;
  color: #121212;
  font-family: "Arial Black", Arial, sans-serif;
  font-size: 24px;
  font-weight: 900;
  letter-spacing: -0.5px;
  text-transform: uppercase;
  text-decoration: none;
}

.brand-mark {
  width: 36px;
  height: 36px;
  display: grid;
  place-items: center;
  color: #FFFFFF;
  background: #E60012;
  border: 1px solid #121212;
  transform: skew(-5deg);
  font-size: 23px;
  font-weight: 900;
}

.header-label {
  padding-left: 18px;
  color: #E60012;
  border-left: 1px solid #121212;
  font-size: 12px;
  font-weight: 900;
  letter-spacing: 2px;
}

.login-main {
  width: min(100% - 32px, 440px);
  margin: 0 auto;
  padding: 75px 0 30px;
}

.login-panel {
  position: relative;
  overflow: hidden;
  padding: 38px;
  background: #FFFFFF;
  border: 2px solid #121212;
  outline: 1px solid #121212;
  outline-offset: 4px;
  box-shadow: 8px 8px 0 rgba(18,18,18,0.12);
}

.login-panel::before {
  content: "";
  position: absolute;
  top: 0;
  right: 0;
  width: 105px;
  height: 105px;
  opacity: 0.5;
  pointer-events: none;
  background-image: radial-gradient(#121212 1px, transparent 1px);
  background-size: 7px 7px;
  clip-path: polygon(100% 0, 100% 100%, 0 0);
}

.login-heading {
  position: relative;
  margin-bottom: 30px;
}

.eyebrow {
  color: #E60012;
  font-size: 11px;
  font-weight: 900;
  letter-spacing: 2px;
}

.login-heading h1 {
  margin: 10px 0;
  color: #121212;
  font-family: Impact, "Arial Black", sans-serif;
  font-size: 34px;
  font-weight: 400;
  letter-spacing: 0.5px;
  text-transform: uppercase;
}

.login-heading p {
  color: #555555;
  font-size: 13px;
  line-height: 1.7;
}

.login-form {
  display: flex;
  flex-direction: column;
  gap: 11px;
}

.login-form label {
  margin-top: 9px;
  color: #121212;
  font-size: 11px;
  font-weight: 900;
  letter-spacing: 1px;
}

.login-form input {
  width: 100%;
  padding: 13px 14px;
  color: #121212;
  background: #F5F4EE;
  border: 1px solid #121212;
  border-radius: 0;
  outline: none;
  font-size: 14px;
  transition: border-color 0.2s, box-shadow 0.2s;
}

.login-form input:focus {
  border-color: #E60012;
  box-shadow: inset 0 0 0 1px #E60012;
}

.login-form input::placeholder {
  color: #777777;
}

.login-form button {
  margin-top: 17px;
  padding: 14px;
  color: #FFFFFF;
  background: #E60012;
  border: 1px solid #121212;
  border-radius: 0;
  font-size: 15px;
  font-weight: 900;
  letter-spacing: 0.5px;
  text-transform: uppercase;
  cursor: pointer;
  transition: background 0.2s, transform 0.2s;
}

.login-form button:hover:not(:disabled) {
  background: #B8000E;
  transform: translateY(-2px);
}

.login-form button:disabled {
  opacity: 0.6;
  cursor: wait;
}

.login-error {
  margin-bottom: 18px;
  padding: 12px;
  color: #B8000E;
  background: #FFF0F0;
  border: 1px solid #E60012;
  border-left: 4px solid #E60012;
  border-radius: 0;
  font-size: 12px;
  line-height: 1.5;
}

.login-links {
  margin-top: 26px;
  padding-top: 21px;
  text-align: center;
  border-top: 1px solid #D8D8D8;
}

.login-links p,
.role-switch span {
  color: #555555;
  font-size: 12px;
}

.login-links a,
.role-switch a {
  display: inline-block;
  margin-top: 8px;
  color: #E60012;
  font-size: 13px;
  font-weight: 800;
  text-decoration: none;
}

.login-links a:hover,
.role-switch a:hover {
  color: #121212;
  text-decoration: underline;
}

.role-switch {
  margin-top: 23px;
  padding-top: 18px;
  text-align: center;
  border-top: 1px dashed #D8D8D8;
}

.role-switch a {
  display: block;
}

.login-bottom {
  margin-top: 35px;
  color: #121212;
  font-size: 10px;
  font-weight: 900;
  letter-spacing: 1.5px;
  text-align: center;
}

.login-bottom span {
  display: block;
  margin-top: 8px;
  color: #666666;
  font-size: 11px;
  font-weight: 400;
  letter-spacing: 0;
}

@media (max-width: 520px) {
  .login-header {
    min-height: 65px;
    padding: 0 18px;
  }

  .login-brand {
    font-size: 16px;
  }

  .login-main {
    padding-top: 40px;
  }

  .login-panel {
    padding: 27px 22px;
  }
}
</style>