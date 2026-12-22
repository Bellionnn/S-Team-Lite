<template>
  <div class="error-page">
    <TheHeader />

    <main class="error-main" id="main-content">
      <div class="error-panel">
        <div class="error-code">404</div>
        <h1>{{ t('error.notFound') }}</h1>
        <p>{{ t('error.notFoundMessage') }}</p>
        <ComicButton variant="primary" to="/">{{ t('error.backHome') }}</ComicButton>
      </div>
    </main>

    <TheToast />
  </div>
</template>

<script setup lang="ts">
import { useAuthStore } from '~/stores/auth'
import { useCartStore } from '~/stores/cart'
import ComicButton from '~/components/comic/ComicButton.vue'

const authStore = useAuthStore()
const cartStore = useCartStore()
const { t } = useLanguage()

onMounted(async () => {
  if (!authStore.initialized) {
    await authStore.fetchMe()
  }
  if (authStore.isAuthenticated) {
    await cartStore.fetchCart()
  }
})
</script>

<style scoped>
.error-page {
  min-height: 60vh;
  display: flex;
  flex-direction: column;
}

.error-main {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 2rem;
  background: var(--gs-color-background);
}

.error-panel {
  text-align: center;
  padding: 3rem 2rem;
  background: var(--gs-color-surface-raised);
  border: 2px solid var(--gs-color-text);
  outline: 1px solid var(--gs-color-text);
  outline-offset: 4px;
  box-shadow: 8px 8px 0 rgba(42, 43, 46, 0.12);
  max-width: 480px;
  width: 100%;
}

.error-code {
  font-family: Impact, "Arial Black", sans-serif;
  font-size: 120px;
  font-weight: 900;
  color: var(--gs-color-accent);
  line-height: 1;
  margin-bottom: 0;
}

.error-panel h1 {
  margin: 16px 0 12px;
  font-family: Impact, "Arial Black", sans-serif;
  font-size: 28px;
  font-weight: 400;
  text-transform: uppercase;
  letter-spacing: 1px;
  color: var(--gs-color-text);
}

.error-panel p {
  margin: 0 0 24px;
  color: var(--gs-color-text-muted);
  font-size: 14px;
  line-height: 1.6;
}

@media (max-width: 520px) {
  .error-code {
    font-size: 80px;
  }

  .error-panel h1 {
    font-size: 22px;
  }
}
</style>