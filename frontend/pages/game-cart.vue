
<template>
  <div class="game-cart-page">
    <TheHeader />

    <main class="game-cart-container">
      <div class="breadcrumb">
        <NuxtLink to="/games">{{ t('footer.store') }}</NuxtLink>
        <span>/</span>
        <span>{{ t('gameCart.breadcrumb') }}</span>
      </div>

      <h1>{{ t('gameCart.title') }}</h1>

      <div v-if="!authStore.isAuthenticated" class="empty-state">
        <h2>{{ t('gameCart.signInTitle') }}</h2>
        <ComicButton to="/login" variant="primary">{{ t('header.signIn') }}</ComicButton>
      </div>

      <div v-else-if="loading" class="empty-state">
        {{ t('gameCart.loading') }}
      </div>

      <div v-else-if="failed" class="empty-state" role="alert">
        <p>{{ t('gameCart.loadError') }}</p>
        <ComicButton variant="primary" @click="fetchCart">{{ t('catalog.tryAgain') }}</ComicButton>
      </div>
      <div v-else-if="items.length === 0" class="empty-state">
        <h2>{{ t('gameCart.emptyTitle') }}</h2>
        <p>{{ t('gameCart.emptyDescription') }}</p>
        <ComicButton to="/games" variant="primary">{{ t('browseGames') }}</ComicButton>
      </div>

      <div v-else class="cart-layout">
        <section class="cart-items">
          <article v-for="item in items" :key="item.id" class="cart-item">
            <img
              :src="item.game?.header_image_url || item.game?.cover_image_url || fallbackImage"
              :alt="item.game?.name || t('wishlist.gameFallback')"
              @error="onImageError"
            />

            <div class="game-info">
              <NuxtLink v-if="item.game?.status === 'published'" :to="`/games/${item.game.slug}`">
                {{ item.game?.name || t('gameCart.unknownGame') }}
              </NuxtLink>
              <p v-else>{{ t('gameCart.unavailable') }}</p>
              <p>{{ item.game?.developer || t('library.unknownDeveloper') }}</p>
              <ComicButton
                variant="primary"
                size="sm"
                type="button"
                :disabled="removingId !== null"
                @click="removeItem(item.id)"
              >
                {{ removingId === item.id ? t('gameCart.removing') : t('gameCart.remove') }}
              </ComicButton>
            </div>

            <div v-if="item.game?.status === 'published'" class="game-price">
              <span v-if="item.game && !item.game.is_free && priceOf(item.game) < item.game.price" class="old-price">
                {{ formatRupiah(item.game.price * item.quantity) }}
              </span>
              <span v-if="item.quantity > 1">× {{ item.quantity }}</span>
              <strong>{{ item.game?.is_free ? t('free') : formatRupiah(priceOf(item.game) * item.quantity) }}</strong>
            </div>
          </article>
        </section>

        <aside class="cart-summary">
          <h2>{{ t('gameCart.summaryTitle') }}</h2>
          <div class="summary-line">
            <span>{{ t('gameCart.gamesLabel') }}</span>
            <strong>{{ items.length }}</strong>
          </div>
          <div class="summary-line total">
            <span>{{ t('gameCart.estimatedTotal') }}</span>
            <strong>{{ unavailable ? '—' : formatRupiah(subtotal) }}</strong>
          </div>
          <ComicButton v-if="removingId === null && !unavailable && !hasFreeItems" to="/game-checkout" variant="primary">
            {{ t('gameCart.continueCheckout') }}
          </ComicButton>
          <p v-if="hasFreeItems && removingId === null" class="free-claim-note">{{ t('gameCart.freeClaimNote') }}</p>
          <NuxtLink to="/games" class="continue-link">
            {{ t('gameCart.continueShopping') }}
          </NuxtLink>
        </aside>
      </div>
    </main>

    <TheFooter />
  </div>
</template>

<script setup lang="ts">
import { useAuthStore } from '~/stores/auth'
import { useApi } from '~/composables/useApi'
import { useFormat } from '~/composables/useFormat'
import { useToast } from '~/composables/useToast'
import ComicButton from '~/components/comic/ComicButton.vue'

interface CartGame {
  status: string
  id: number
  name: string
  slug: string
  developer?: string
  price: number
  discount_price: number
  is_free: boolean
  cover_image_url?: string
  header_image_url?: string
}

interface GameCartItem {
  id: number
  quantity: number
  game: CartGame
}

const authStore = useAuthStore()
const api = useApi()
const { formatRupiah, gamePrice: priceOf } = useFormat()
const toast = useToast()
const { t } = useLanguage()

const items = ref<GameCartItem[]>([])
const loading = ref(true)
const removingId = ref<number | null>(null)
const fallbackImage = '/game-placeholder.svg'
const unavailable = computed(() => items.value.some(item => item.game?.status !== 'published'))
const hasFreeItems = computed(() => items.value.some(item => item.game?.is_free))

const failed = ref(false)

const subtotal = computed(() =>
  items.value.reduce((total, item) => total + priceOf(item.game) * item.quantity, 0)
)

async function fetchCart() {
  failed.value = false
  loading.value = true
  try {
    const response = await api.get<any>('/game-cart')
    const data = response?.data
    items.value = Array.isArray(data) ? data : []
  } catch (error: any) {
    failed.value = true
  } finally {
    loading.value = false
  }
}

async function removeItem(id: number) {
  if (removingId.value !== null) return

  removingId.value = id
  try {
    await api.delete(`/game-cart/${id}`)
    items.value = items.value.filter(item => item.id !== id)
    toast.success(t('gameCart.removeSuccess'))
  } catch (error: any) {
    toast.error(error?.data?.message || t('gameCart.removeError'))
  } finally {
    removingId.value = null
  }
}

function onImageError(event: Event) {
  const image = event.target as HTMLImageElement
  if (image.getAttribute('src') !== fallbackImage) image.src = fallbackImage
}

onMounted(async () => {
  if (authStore.isAuthenticated) {
    await fetchCart()
  } else {
    loading.value = false
  }
})
</script>

<style scoped>
.game-cart-page {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
  background: var(--gs-color-background);
  color: var(--gs-color-text);
}

.game-cart-container {
  width: min(1100px, calc(100% - 40px));
  margin: 0 auto;
  padding: 42px 0 70px;
  flex: 1;
}

.breadcrumb {
  display: flex;
  gap: 10px;
  color: var(--gs-color-text-muted);
  font-size: 11px;
  font-weight: 700;
  letter-spacing: 1px;
  margin-bottom: 20px;
}

.breadcrumb a {
  color: var(--gs-color-accent);
  transition: color .2s ease;
}

.breadcrumb a:hover {
  color: var(--gs-color-text);
}

h1 {
  font-family: Impact, "Arial Black", sans-serif;
  font-size: 30px;
  font-weight: 400;
  letter-spacing: 1px;
  margin: 0 0 28px;
  color: var(--gs-color-text);
  text-transform: uppercase;
}

.empty-state {
  position: relative;
  background: var(--gs-color-surface-raised);
  border: 1px solid var(--gs-color-text);
  border-left: 5px solid var(--gs-color-accent);
  padding: 55px 20px;
  text-align: center;
  color: var(--gs-color-text-muted);
  box-shadow: 4px 4px 0 var(--gs-color-text);
}

.empty-state h2 {
  font-family: Impact, "Arial Black", sans-serif;
  color: var(--gs-color-text);
  font-size: 21px;
  font-weight: 400;
  letter-spacing: .5px;
  margin-bottom: 10px;
  text-transform: uppercase;
}

.empty-state p {
  margin-bottom: 22px;
  font-size: 13px;
}

.primary-button,
.checkout-button {
  display: inline-block;
  background: var(--gs-color-accent);
  color: var(--gs-color-text-on-accent);
  font-family: Impact, "Arial Black", sans-serif;
  font-weight: 400;
  letter-spacing: .7px;
  text-transform: uppercase;
  padding: 12px 20px;
  text-align: center;
  border: 1px solid var(--gs-color-text);
  box-shadow: 3px 3px 0 var(--gs-color-text);
  transition: background .2s ease, transform .2s ease, box-shadow .2s ease;
}

.primary-button:hover,
.checkout-button:hover {
  background: var(--gs-color-text);
  color: var(--gs-color-text-on-accent);
  transform: translate(2px, 2px);
  box-shadow: 1px 1px 0 var(--gs-color-text);
}

.free-claim-note {
  margin: 0;
  color: var(--gs-color-text-muted);
  font-size: 12px;
  line-height: 1.5;
}

.cart-layout {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 300px;
  gap: 24px;
  align-items: start;
}

.cart-items,
.cart-summary {
  background: var(--gs-color-surface-raised);
  border: 1px solid var(--gs-color-text);
  box-shadow: 3px 3px 0 var(--gs-color-text);
}

.cart-item {
  display: flex;
  align-items: center;
  gap: 18px;
  padding: 18px;
  border-bottom: 1px solid var(--gs-color-border);
  transition: background .2s ease;
}

.cart-item:hover {
  background:
    radial-gradient(rgba(42, 43, 46, 0.25) 0.7px, transparent 0.7px);
  background-size: 6px 6px;
  background-color: var(--gs-color-surface);
}

.cart-item:last-child {
  border-bottom: 0;
}

.cart-item img {
  width: 180px;
  aspect-ratio: 460 / 215;
  object-fit: cover;
  background: var(--gs-color-surface-muted);
  border: 1px solid var(--gs-color-text);
}

.game-info {
  flex: 1;
  min-width: 0;
}

.game-info a {
  color: var(--gs-color-text);
  font-family: Impact, "Arial Black", sans-serif;
  font-size: 16px;
  font-weight: 400;
  letter-spacing: .3px;
  text-transform: uppercase;
  transition: color .2s ease;
}

.game-info a:hover {
  color: var(--gs-color-accent);
}

.game-info p {
  color: var(--gs-color-text-muted);
  font-size: 12px;
  margin-top: 5px;
}

.remove-button {
  color: var(--gs-color-text-muted);
  font-size: 11px;
  font-weight: 700;
  text-transform: uppercase;
  margin-top: 12px;
  border-bottom: 1px solid transparent;
  transition: color .2s ease, border-color .2s ease;
}

.remove-button:hover {
  color: var(--gs-color-accent);
  border-color: var(--gs-color-accent);
}

.remove-button:disabled {
  opacity: .5;
  cursor: wait;
}

.game-price {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 5px;
  white-space: nowrap;
}

.game-price strong {
  color: var(--gs-color-text);
  font-size: 14px;
  font-weight: 800;
}

.old-price {
  color: var(--gs-color-text-muted);
  font-size: 11px;
  text-decoration: line-through;
}

.cart-summary {
  position: relative;
  padding: 22px;
  overflow: hidden;
}

.cart-summary::before {
  content: "";
  position: absolute;
  top: 0;
  right: 0;
  width: 75px;
  height: 75px;
  background: radial-gradient(rgba(42, 43, 46, 0.25) 1px, transparent 1px);
  background-size: 5px 5px;
  opacity: .65;
  pointer-events: none;
}

.cart-summary h2 {
  position: relative;
  font-family: Impact, "Arial Black", sans-serif;
  font-size: 16px;
  font-weight: 400;
  letter-spacing: 1px;
  margin-bottom: 22px;
  padding-bottom: 12px;
  border-bottom: 2px solid var(--gs-color-text);
}

.summary-line {
  display: flex;
  justify-content: space-between;
  color: var(--gs-color-text-muted);
  font-size: 13px;
  padding: 12px 0;
  border-bottom: 1px solid var(--gs-color-border);
}

.summary-line strong {
  color: var(--gs-color-text);
}

.summary-line.total {
  margin-bottom: 20px;
  border-bottom: 0;
}

.summary-line.total strong {
  color: var(--gs-color-accent);
  font-size: 17px;
  font-weight: 900;
}

.checkout-button {
  display: block;
  width: 100%;
}

.continue-link {
  display: block;
  color: var(--gs-color-accent);
  font-size: 12px;
  font-weight: 700;
  text-align: center;
  margin-top: 18px;
  transition: color .2s ease;
}

.continue-link:hover {
  color: var(--gs-color-text);
  text-decoration: underline;
}

@media (max-width: 760px) {
  .cart-layout {
    grid-template-columns: 1fr;
  }

  .cart-item {
    flex-wrap: wrap;
  }

  .cart-item img {
    width: 120px;
  }

  .game-price {
    width: 100%;
    align-items: flex-start;
    padding-left: 138px;
  }
}

@media (max-width: 480px) {
  .game-cart-container {
    width: calc(100% - 28px);
    padding-top: 28px;
  }

  h1 {
    font-size: 25px;
  }

  .cart-item {
    gap: 12px;
    padding: 13px;
  }

  .cart-item img {
    width: 105px;
  }

  .game-price {
    padding-left: 117px;
  }

  .cart-summary {
    padding: 18px;
  }
}
</style>
