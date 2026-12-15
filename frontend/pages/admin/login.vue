<template>
  <div class="admin-login-page">
    <header class="admin-login-header">
      <NuxtLink to="/" class="admin-brand">
        <span style="color:#DC143C">[GS]</span>
        <span style="color:#121212">Game Store</span>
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

        <div v-if="errorMessage" class="admin-error">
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

          <button type="submit" :disabled="loading">
            {{ loading ? t('login.signingIn') : t('adminLogin.submit') }}
          </button>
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
  min-height: 100vh;
  color: #121212;
  background-color: #F5F4EE;
  background-image:
    radial-gradient(circle, rgba(18, 18, 18, 0.24) 1.6px, transparent 1.9px);
  background-size: 12px 12px;
  font-family: Arial, sans-serif;
}

.admin-login-header {
  min-height: 76px;
  padding: 0 max(5%, calc((100% - 1100px) / 2));
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 15px;
  background: #FFFFFF;
  border-bottom: 4px solid #121212;
  box-shadow: 0 5px 0 #DC143C;
}

.admin-brand {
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

.admin-brand-mark {
  width: 36px;
  height: 36px;
  display: grid;
  place-items: center;
  color: #FFFFFF;
  background: #E60012;
  border: 1px solid #121212;
  font-size: 23px;
  font-weight: 900;
  transform: skew(-7deg);
}

.admin-login-header > span {
  color: #E60012;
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
  background: #FFFFFF;
  border: 2px solid #121212;
  outline: 1px solid #121212;
  outline-offset: 4px;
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
  background: radial-gradient(#D8D8D8 1px, transparent 1px);
  background-size: 5px 5px;
  opacity: .8;
}

.admin-icon {
  width: 49px;
  height: 49px;
  margin-bottom: 23px;
  display: grid;
  place-items: center;
  color: #FFFFFF;
  background: #121212;
  border: 2px solid #E60012;
  font-size: 25px;
  font-weight: 900;
  transform: skew(-6deg);
}

.admin-eyebrow {
  color: #E60012;
  font-size: 10px;
  font-weight: 900;
  letter-spacing: 1.7px;
}

.admin-login-card h1 {
  margin: 10px 0;
  color: #121212;
  font-size: 25px;
  font-weight: 900;
  line-height: 1.25;
  text-transform: uppercase;
}

.admin-description {
  margin-bottom: 27px;
  color: #666666;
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
  color: #121212;
  font-size: 11px;
  font-weight: 900;
  letter-spacing: 1px;
}

.admin-login-card input {
  width: 100%;
  padding: 13px 14px;
  color: #121212;
  background: #FFFFFF;
  border: 1px solid #121212;
  border-radius: 0;
  outline: none;
  font-size: 14px;
  transition: border-color .2s ease, box-shadow .2s ease;
}

.admin-login-card input:focus {
  border-color: #E60012;
  box-shadow: inset 0 0 0 1px #E60012;
}

.admin-login-card input::placeholder {
  color: #999999;
}

.admin-login-card button {
  margin-top: 17px;
  padding: 14px;
  color: #FFFFFF;
  background: #E60012;
  border: 1px solid #121212;
  font-size: 13px;
  font-weight: 900;
  text-transform: uppercase;
  cursor: pointer;
  transition: background .2s ease, transform .2s ease;
}

.admin-login-card button:hover:not(:disabled) {
  background: #C90010;
  transform: translateY(-2px);
}

.admin-login-card button:disabled {
  opacity: .6;
  cursor: wait;
}

.admin-error {
  margin-bottom: 18px;
  padding: 12px;
  color: #B00020;
  background: #F9E1E2;
  border: 1px solid #B00020;
  font-size: 12px;
  line-height: 1.6;
}

.admin-login-footer {
  margin-top: 26px;
  padding-top: 20px;
  text-align: center;
  border-top: 1px solid #D8D8D8;
}

.admin-login-footer span {
  display: block;
  color: #666666;
  font-size: 12px;
}

.admin-login-footer a {
  display: inline-block;
  margin-top: 9px;
  color: #E60012;
  font-size: 13px;
  font-weight: 800;
  text-decoration: none;
}

.admin-login-footer a:hover {
  color: #121212;
  text-decoration: underline;
}

.admin-copyright {
  margin-top: 35px;
  color: #666666;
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
