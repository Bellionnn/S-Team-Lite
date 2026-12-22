<template>
  <div class="admin-login-page">
    <header class="admin-login-header">
      <NuxtLink to="/" class="admin-brand">
        <span style="color:var(--gs-color-accent)">[GS]</span>
        <span style="color:var(--gs-color-text)">Game Store</span>
      </NuxtLink>
        <span>{{ t('adminLogin.administration') }}</span>
    </header>

    <main class="admin-login-main">
      <section class="admin-login-card">
        <div class="admin-icon">A</div>

        <p class="admin-eyebrow">{{ t('admin.controlPanel') }}</p>
        <h1>{{ t('adminLogin.title') }}</h1>
        <p class="admin-description">
          {{ t('adminLogin.description') }}
        </p>

        <div v-if="errorMessage" class="admin-error" role="alert" aria-live="polite">
          {{ errorMessage }}
        </div>

        <form @submit.prevent="handleLogin">
          <label for="admin-email">{{ t('profile.email') }}</label>
          <input
            id="admin-email"
            v-model="email"
            type="email"
            autocomplete="username"
            :placeholder="t('adminLogin.emailPlaceholder')"
            required
          />

          <label for="admin-password">{{ t('login.passwordLabel') }}</label>
          <input
            id="admin-password"
            v-model="password"
            type="password"
            autocomplete="current-password"
            :placeholder="t('adminLogin.passwordPlaceholder')"
            required
          />

          <ComicButton type="submit" variant="primary" size="lg" class="mt-4 w-full" :disabled="loading">
            {{ loading ? t('login.signingIn') : t('adminLogin.submit') }}
          </ComicButton>
        </form>

        <div class="admin-login-footer">
          <span>{{ t('adminLogin.userQuestion') }}</span>
          <NuxtLink to="/login">{{ t('adminLogin.userSignIn') }}</NuxtLink>
        </div>
      </section>

      <p class="admin-copyright">
      {{ t('login.bottomBrand') }} · {{ t('adminLogin.administration') }}
      </p>
    </main>
  </div>
</template>

<script setup lang="ts">
import { useAuthStore } from '~/stores/auth'
import ComicButton from '~/components/comic/ComicButton.vue'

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

    if (res.user?.role !== 'admin') {
      await authStore.logout('/admin/login')
      errorMessage.value = t('adminLogin.userAccountError')
      return
    }

    await navigateTo('/admin')
  } catch {
    errorMessage.value = t('login.error')
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.admin-login-page {
  --gs-admin-accent-text: var(--gs-color-accent);
  min-height: 100vh;
  color: var(--gs-color-text);
  background-color: var(--gs-color-background);
  background-image: radial-gradient(rgba(42, 43, 46, 0.06) 1.1px, transparent 1.5px);
  background-size: 11px 11px;
  font-family: Arial, sans-serif;
}

.admin-login-header {
  min-height: 76px;
  padding: 0 max(5%, calc((100% - 1100px) / 2));
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 15px;
  background: var(--gs-color-surface-raised);
  border-bottom: 4px solid var(--gs-color-secondary);
  box-shadow: 0 5px 0 var(--gs-color-accent);
}

.admin-brand {
  display: flex;
  align-items: center;
  gap: 6px;
  color: var(--gs-color-text);
  font-family: "Arial Black", Arial, sans-serif;
  font-size: 24px;
  font-weight: 900;
  letter-spacing: -0.5px;
  text-transform: uppercase;
  text-decoration: none;
}

.admin-brand-mark {
  width: 36px;
  height: 36px;
  display: grid;
  place-items: center;
  color: var(--gs-color-text-on-accent);
  background: var(--gs-color-accent);
  border: 1px solid var(--gs-color-border);
  font-size: 23px;
  font-weight: 900;
  transform: skew(-7deg);
}

.admin-login-header > span {
  color: var(--gs-admin-accent-text);
  font-size: 10px;
  font-weight: 800;
  letter-spacing: 2px;
}

.admin-login-main {
  width: min(100% - 32px, 440px);
  margin: 0 auto;
  padding: 65px 0 35px;
}

.admin-login-card {
  padding: 38px;
  background: var(--gs-color-surface-raised);
  border: 2px solid var(--gs-color-text);
  outline: 1px solid var(--gs-color-secondary);
  outline-offset: 4px;
  box-shadow: 10px 10px 0 rgba(42, 43, 46, 0.20);
  position: relative;
}

.admin-login-card::after {
  content: "";
  position: absolute;
  top: 0;
  right: 0;
  width: 65px;
  height: 65px;
  pointer-events: none;
  background: radial-gradient(var(--gs-color-border) 1px, transparent 1px);
  background-size: 5px 5px;
  opacity: .8;
}

.admin-icon {
  width: 49px;
  height: 49px;
  margin-bottom: 23px;
  display: grid;
  place-items: center;
  color: var(--gs-color-text-on-accent);
  background: var(--gs-color-primary);
  border: 2px solid var(--gs-color-secondary);
  font-size: 25px;
  font-weight: 900;
  transform: skew(-6deg);
}

.admin-eyebrow {
  color: var(--gs-admin-accent-text);
  font-size: 10px;
  font-weight: 900;
  letter-spacing: 1.7px;
}

.admin-login-card h1 {
  margin: 10px 0;
  color: var(--gs-color-text);
  font-size: 25px;
  font-weight: 900;
  line-height: 1.25;
  text-transform: uppercase;
}

.admin-description {
  margin-bottom: 27px;
  color: var(--gs-color-text-muted);
  font-size: 13px;
  line-height: 1.7;
}

.admin-login-card form {
  display: flex;
  flex-direction: column;
  gap: 11px;
}

.admin-login-card label {
  margin-top: 9px;
  color: var(--gs-color-text);
  font-size: 11px;
  font-weight: 900;
  letter-spacing: 1px;
}

.admin-login-card input {
  width: 100%;
  padding: 13px 14px;
  color: var(--gs-color-text);
  background: var(--gs-color-surface-raised);
  border: 1px solid var(--gs-color-border);
  border-radius: 0;
  outline: none;
  font-size: 14px;
  transition: border-color .2s ease, box-shadow .2s ease;
}

.admin-login-card input:focus {
  border-color: var(--gs-color-focus);
  box-shadow: inset 0 0 0 1px var(--gs-color-focus);
}

.admin-login-card input::placeholder {
  color: var(--gs-color-text-muted);
}

.admin-error {
  margin-bottom: 18px;
  padding: 12px;
  color: var(--gs-color-danger);
  background: color-mix(in srgb, var(--gs-color-danger) 10%, var(--gs-color-surface-raised));
  border: 1px solid var(--gs-color-danger);
  font-size: 12px;
  line-height: 1.6;
}

.admin-login-footer {
  margin-top: 26px;
  padding-top: 20px;
  text-align: center;
  border-top: 1px solid var(--gs-color-border);
}

.admin-login-footer span {
  display: block;
  color: var(--gs-color-text-muted);
  font-size: 12px;
}

.admin-login-footer a {
  display: inline-block;
  margin-top: 9px;
  color: var(--gs-admin-accent-text);
  font-size: 13px;
  font-weight: 800;
  text-decoration: none;
}

.admin-login-footer a:hover {
  color: var(--gs-color-text);
  text-decoration: underline;
}

.admin-copyright {
  margin-top: 35px;
  color: var(--gs-color-text-muted);
  font-size: 10px;
  font-weight: 700;
  letter-spacing: 1.3px;
  line-height: 1.6;
  text-align: center;
}

@media (max-width: 520px) {
  .admin-login-header {
    min-height: 65px;
    padding: 0 18px;
  }

  .admin-brand {
    font-size: 15px;
  }

  .admin-login-header > span {
    font-size: 9px;
    letter-spacing: 1px;
  }

  .admin-login-main {
    padding-top: 45px;
  }

  .admin-login-card {
    padding: 27px 22px;
  }

  .admin-login-card h1 {
    font-size: 22px;
  }
}

@media (max-width: 360px) {
  .admin-login-header {
    align-items: center;
  }

  .admin-brand {
    gap: 7px;
    font-size: 13px;
  }

  .admin-brand-mark {
    width: 31px;
    height: 31px;
  }

  .admin-login-header > span {
    font-size: 8px;
  }

  .admin-login-card {
    padding: 24px 17px;
  }
}
</style>
