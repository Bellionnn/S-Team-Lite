
<template>
  <div class="game-cart-page">
    <TheHeader />

    <main class="game-cart-container">
      <div class="breadcrumb">
        <NuxtLink to="/">STORE</NuxtLink>
        <span>/</span>
        <span>YOUR CART</span>
      </div>

      <h1>YOUR GAME CART</h1>

      <div v-if="!authStore.isAuthenticated" class="empty-state">
        <h2>Sign in to view your cart</h2>
        <NuxtLink to="/login" class="primary-button">Sign In</NuxtLink>
      </div>

      <div v-else-if="loading" class="empty-state">
        Loading your game cart...
      </div>

      <div v-else-if="items.length === 0" class="empty-state">
        <h2>Your game cart is empty</h2>
        <p>Discover games and add them to your cart.</p>
        <NuxtLink to="/games" class="primary-button">Browse Games</NuxtLink>
      </div>

      <div v-else class="cart-layout">
        <section class="cart-items">
          <article v-for="item in items" :key="item.id" class="cart-item">
            <img
              :src="item.game?.header_image_url || item.game?.cover_image_url || fallbackImage"
              :alt="item.game?.name || 'Game'"
              @error="onImageError"
            />

            <div class="game-info">
              <NuxtLink :to="`/games/${item.game?.slug}`">
                {{ item.game?.name || 'Unknown game' }}
              </NuxtLink>
              <p>{{ item.game?.developer || 'Game' }}</p>
              <button
                type="button"
                class="remove-button"
                :disabled="removingId === item.id"
                @click="removeItem(item.id)"
              >
                {{ removingId === item.id ? 'Removing...' : 'Remove' }}
              </button>
            </div>

            <div class="game-price">
              <span v-if="item.game?.discount_price > 0" class="old-price">
                {{ formatRupiah(item.game.price) }}
              </span>
              <strong>{{ formatRupiah(priceOf(item.game)) }}</strong>
            </div>
          </article>
        </section>

        <aside class="cart-summary">
          <h2>ORDER SUMMARY</h2>
          <div class="summary-line">
            <span>Games</span>
            <strong>{{ items.length }}</strong>
          </div>
          <div class="summary-line total">
            <span>Estimated total</span>
            <strong>{{ formatRupiah(subtotal) }}</strong>
          </div>
          <NuxtLink to="/game-checkout" class="checkout-button">
            Continue to Checkout
          </NuxtLink>
          <NuxtLink to="/games" class="continue-link">
            Continue Shopping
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

interface CartGame {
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
const { formatRupiah } = useFormat()
const toast = useToast()

const items = ref<GameCartItem[]>([])
const loading = ref(true)
const removingId = ref<number | null>(null)
const fallbackImage = 'https://placehold.co/460x215?text=Game'

const priceOf = (game?: CartGame) => {
  if (!game || game.is_free) return 0
  return game.discount_price > 0 ? game.discount_price : game.price
}

const subtotal = computed(() =>
  items.value.reduce((total, item) => total + priceOf(item.game), 0)
)

async function fetchCart() {
  loading.value = true
  try {
    const response = await api.get<any>('/game-cart')
    const data = response?.data
    items.value = Array.isArray(data) ? data : []
  } catch (error: any) {
    toast.error(error?.data?.message || 'Gagal mengambil keranjang game.')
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
    toast.success('Game berhasil dihapus dari keranjang.')
  } catch (error: any) {
    toast.error(error?.data?.message || 'Gagal menghapus game.')
  } finally {
    removingId.value = null
  }
}

function onImageError(event: Event) {
  const image = event.target as HTMLImageElement
  image.src = fallbackImage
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
  background: #F5F4EE;
  color: #121212;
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
  color: #777777;
  font-size: 11px;
  font-weight: 700;
  letter-spacing: 1px;
  margin-bottom: 20px;
}

.breadcrumb a {
  color: #E60012;
  transition: color .2s ease;
}

.breadcrumb a:hover {
  color: #121212;
}

h1 {
  font-family: Impact, "Arial Black", sans-serif;
  font-size: 30px;
  font-weight: 400;
  letter-spacing: 1px;
  margin: 0 0 28px;
  color: #121212;
  text-transform: uppercase;
}

.empty-state {
  position: relative;
  background: #FFFFFF;
  border: 1px solid #121212;
  border-left: 5px solid #E60012;
  padding: 55px 20px;
  text-align: center;
  color: #555555;
  box-shadow: 4px 4px 0 #121212;
}

.empty-state h2 {
  font-family: Impact, "Arial Black", sans-serif;
  color: #121212;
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
  background: #E60012;
  color: #FFFFFF;
  font-family: Impact, "Arial Black", sans-serif;
  font-weight: 400;
  letter-spacing: .7px;
  text-transform: uppercase;
  padding: 12px 20px;
  text-align: center;
  border: 1px solid #121212;
  box-shadow: 3px 3px 0 #121212;
  transition: background .2s ease, transform .2s ease, box-shadow .2s ease;
}

.primary-button:hover,
.checkout-button:hover {
  background: #121212;
  color: #FFFFFF;
  transform: translate(2px, 2px);
  box-shadow: 1px 1px 0 #121212;
}

.cart-layout {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 300px;
  gap: 24px;
  align-items: start;
}

.cart-items,
.cart-summary {
  background: #FFFFFF;
  border: 1px solid #121212;
  box-shadow: 3px 3px 0 #121212;
}

.cart-item {
  display: flex;
  align-items: center;
  gap: 18px;
  padding: 18px;
  border-bottom: 1px solid #D8D8D8;
  transition: background .2s ease;
}

.cart-item:hover {
  background:
    radial-gradient(#D8D8D8 0.7px, transparent 0.7px);
  background-size: 6px 6px;
  background-color: #F5F4EE;
}

.cart-item:last-child {
  border-bottom: 0;
}

.cart-item img {
  width: 180px;
  aspect-ratio: 460 / 215;
  object-fit: cover;
  background: #D8D8D8;
  border: 1px solid #121212;
  filter: grayscale(100%);
  transition: filter .25s ease;
}

.cart-item:hover img {
  filter: grayscale(0%);
}

.game-info {
  flex: 1;
  min-width: 0;
}

.game-info a {
  color: #121212;
  font-family: Impact, "Arial Black", sans-serif;
  font-size: 16px;
  font-weight: 400;
  letter-spacing: .3px;
  text-transform: uppercase;
  transition: color .2s ease;
}

.game-info a:hover {
  color: #E60012;
}

.game-info p {
  color: #777777;
  font-size: 12px;
  margin-top: 5px;
}

.remove-button {
  color: #777777;
  font-size: 11px;
  font-weight: 700;
  text-transform: uppercase;
  margin-top: 12px;
  border-bottom: 1px solid transparent;
  transition: color .2s ease, border-color .2s ease;
}

.remove-button:hover {
  color: #E60012;
  border-color: #E60012;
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
  color: #121212;
  font-size: 14px;
  font-weight: 800;
}

.old-price {
  color: #888888;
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
  background: radial-gradient(#D8D8D8 1px, transparent 1px);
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
  border-bottom: 2px solid #121212;
}

.summary-line {
  display: flex;
  justify-content: space-between;
  color: #555555;
  font-size: 13px;
  padding: 12px 0;
  border-bottom: 1px solid #D8D8D8;
}

.summary-line strong {
  color: #121212;
}

.summary-line.total {
  margin-bottom: 20px;
  border-bottom: 0;
}

.summary-line.total strong {
  color: #E60012;
  font-size: 17px;
  font-weight: 900;
}

.checkout-button {
  display: block;
  width: 100%;
}

.continue-link {
  display: block;
  color: #E60012;
  font-size: 12px;
  font-weight: 700;
  text-align: center;
  margin-top: 18px;
  transition: color .2s ease;
}

.continue-link:hover {
  color: #121212;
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
