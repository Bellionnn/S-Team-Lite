<template>
  <div class="game-checkout-page">
    <TheHeader />

    <main class="checkout-container">
      <div class="breadcrumb">
        <NuxtLink to="/">STORE</NuxtLink>
        <span>/</span>
        <NuxtLink to="/game-cart">YOUR CART</NuxtLink>
        <span>/</span>
        <span>CHECKOUT</span>
      </div>

      <h1>GAME CHECKOUT</h1>

      <div v-if="!authStore.isAuthenticated" class="state-box">
        <h2>Sign in to continue</h2>
        <NuxtLink to="/login" class="primary-button">Sign In</NuxtLink>
      </div>

      <div v-else-if="loading" class="state-box">Loading checkout...</div>

      <div v-else-if="order" class="order-result">
        <h2>ORDER CREATED</h2>
        <p class="success-text">Your game order has been created successfully.</p>

        <div class="order-card">
          <div class="detail-line">
            <span>Invoice</span>
            <strong>{{ order.invoice_number }}</strong>
          </div>
          <div class="detail-line">
            <span>Payment method</span>
            <strong>{{ order.payment_method }}</strong>
          </div>
          <div class="detail-line">
            <span>Total</span>
            <strong>{{ formatRupiah(order.total_amount) }}</strong>
          </div>
          <div class="detail-line">
            <span>Status</span>
            <strong class="pending">{{ order.status }}</strong>
          </div>
          <div class="detail-line">
            <span>Payment deadline</span>
            <strong>{{ formatDate(order.payment_deadline) }}</strong>
          </div>
        </div>

        <h3>Upload Payment Proof</h3>
        <p class="muted">Upload JPG, PNG, or WEBP. Maximum 5 MB.</p>

        <div v-if="order.payment_proof" class="uploaded-proof">
          <p>Payment proof uploaded:</p>
          <a :href="`${api.baseURL.replace(/\/api\/?$/, '')}${order.payment_proof}`" target="_blank">
            View uploaded proof
          </a>
        </div>

        <div class="upload-row">
          <input
            type="file"
            accept=".jpg,.jpeg,.png,.webp,image/jpeg,image/png,image/webp"
            @change="onFileChange"
          />
          <button
            class="primary-button"
            :disabled="!paymentFile || uploading"
            @click="uploadProof"
          >
            {{ uploading ? 'Uploading...' : 'Upload Proof' }}
          </button>
        </div>

        <NuxtLink to="/orders" class="secondary-link">View Orders</NuxtLink>
      </div>

      <div v-else-if="!cartItems.length" class="state-box">
        <h2>Your game cart is empty</h2>
        <NuxtLink to="/games" class="primary-button">Browse Games</NuxtLink>
      </div>

      <div v-else class="checkout-layout">
        <section class="checkout-card">
          <h2>YOUR GAMES</h2>

          <article v-for="item in cartItems" :key="item.id" class="game-row">
            <img
              :src="item.game?.header_image_url || item.game?.cover_image_url || fallbackImage"
              :alt="item.game?.name || 'Game'"
              @error="onImageError"
            />
            <div class="game-info">
              <strong>{{ item.game?.name || 'Unknown game' }}</strong>
              <span>{{ item.game?.developer || 'Game' }}</span>
            </div>
            <strong class="price">{{ formatRupiah(priceOf(item.game)) }}</strong>
          </article>

          <div class="total-line">
            <span>Total</span>
            <strong>{{ formatRupiah(subtotal) }}</strong>
          </div>
        </section>

        <section class="checkout-card payment-card">
          <h2>PAYMENT</h2>

          <label for="payment">Payment Method</label>
          <select id="payment" v-model="paymentMethod">
            <option value="" disabled>Select payment method</option>
            <option value="transfer_bank">Bank Transfer</option>
            <option value="e_wallet">E-Wallet</option>
            <option value="qris">QRIS</option>
          </select>

          <label for="notes">Notes (optional)</label>
          <textarea id="notes" v-model="notes" rows="3" placeholder="Additional notes..."></textarea>

          <button
            class="primary-button checkout-submit"
            :disabled="submitting || !paymentMethod"
            @click="submitCheckout"
          >
            {{ submitting ? 'Processing...' : 'Place Order' }}
          </button>

          <p class="muted deadline-note">
            You have 24 hours to complete payment after placing your order.
          </p>
        </section>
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
  name: string
  developer?: string
  price: number
  discount_price: number
  is_free: boolean
  cover_image_url?: string
  header_image_url?: string
}

interface CartItem {
  id: number
  game: CartGame
}

interface GameOrder {
  id: number
  invoice_number: string
  payment_method: string
  total_amount: number
  status: string
  payment_deadline: string
  payment_proof?: string
}

const authStore = useAuthStore()
const api = useApi()
const { formatRupiah } = useFormat()
const toast = useToast()

const cartItems = ref<CartItem[]>([])
const loading = ref(true)
const submitting = ref(false)
const uploading = ref(false)
const paymentMethod = ref('')
const notes = ref('')
const paymentFile = ref<File | null>(null)
const order = ref<GameOrder | null>(null)
const fallbackImage = 'https://placehold.co/460x215?text=Game'

const priceOf = (game?: CartGame) => {
  if (!game || game.is_free) return 0
  return game.discount_price > 0 ? game.discount_price : game.price
}

const subtotal = computed(() =>
  cartItems.value.reduce((sum, item) => sum + priceOf(item.game), 0)
)

function formatDate(value: string) {
  return new Date(value).toLocaleString('id-ID', {
    dateStyle: 'long',
    timeStyle: 'short'
  })
}

function onImageError(event: Event) {
  (event.target as HTMLImageElement).src = fallbackImage
}

async function fetchCart() {
  loading.value = true
  try {
    const response = await api.get<any>('/game-cart')
    cartItems.value = Array.isArray(response?.data) ? response.data : []
  } catch (error: any) {
    toast.error(error?.data?.message || 'Gagal mengambil keranjang game.')
  } finally {
    loading.value = false
  }
}

async function submitCheckout() {
  if (submitting.value || !paymentMethod.value) return

  submitting.value = true
  try {
    const response = await api.post<any>('/game-checkout', {
      payment_method: paymentMethod.value,
      notes: notes.value
    })

    order.value = response?.data || null
    if (!order.value) throw new Error('Data transaksi tidak ditemukan.')

    cartItems.value = []
    toast.success('Pesanan game berhasil dibuat.')
  } catch (error: any) {
    toast.error(error?.data?.message || error?.message || 'Checkout gagal.')
  } finally {
    submitting.value = false
  }
}

function onFileChange(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0] || null

  if (!file) {
    paymentFile.value = null
    return
  }

  const allowed = ['image/jpeg', 'image/png', 'image/webp']
  if (!allowed.includes(file.type) || file.size > 5 * 1024 * 1024) {
    toast.error('Pilih JPG, PNG, atau WEBP dengan ukuran maksimal 5 MB.')
    input.value = ''
    paymentFile.value = null
    return
  }

  paymentFile.value = file
}

async function uploadProof() {
  if (!order.value || !paymentFile.value || uploading.value) return

  uploading.value = true
  try {
    const formData = new FormData()
    formData.append('payment_proof', paymentFile.value)

    const response = await api.apiFetch<any>(
      `/game-orders/${order.value.id}/payment-proof`,
      {
        method: 'POST',
        body: formData,
        headers: {
          'Content-Type': undefined
        }
      }
    )

    order.value.payment_proof = response?.data?.payment_proof || ''
    paymentFile.value = null
    toast.success('Bukti pembayaran berhasil diunggah.')
  } catch (error: any) {
    toast.error(error?.data?.message || 'Gagal mengunggah bukti pembayaran.')
  } finally {
    uploading.value = false
  }
}

onMounted(async () => {
  if (authStore.isAuthenticated) await fetchCart()
  else loading.value = false
})
</script>

<style scoped>
.game-checkout-page {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
  background: #101923;
  color: #e5eaf0;
}

.checkout-container {
  width: min(1100px, calc(100% - 40px));
  margin: 0 auto;
  padding: 42px 0 70px;
  flex: 1;
}

.breadcrumb {
  display: flex;
  gap: 10px;
  color: #7890a5;
  font-size: 11px;
  font-weight: 700;
  letter-spacing: 1px;
  margin-bottom: 20px;
}

.breadcrumb a,
.secondary-link {
  color: #66c0f4;
}

h1 {
  font-size: 28px;
  font-weight: 800;
  margin: 0 0 28px;
}

.checkout-layout {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 340px;
  gap: 24px;
  align-items: start;
}

.checkout-card,
.state-box,
.order-card {
  background: #182532;
  border: 1px solid #2a4052;
}

.checkout-card {
  padding: 24px;
}

.checkout-card h2,
.order-result h2 {
  font-size: 15px;
  font-weight: 800;
  letter-spacing: 1px;
  margin-bottom: 22px;
}

.game-row {
  display: flex;
  align-items: center;
  gap: 15px;
  padding: 14px 0;
  border-bottom: 1px solid #2a4052;
}

.game-row img {
  width: 125px;
  aspect-ratio: 460 / 215;
  object-fit: cover;
  background: #0c141d;
}

.game-info {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 5px;
  min-width: 0;
}

.game-info span,
.muted {
  color: #8da2b5;
  font-size: 12px;
}

.price {
  color: #c6e6a5;
  white-space: nowrap;
  font-size: 13px;
}

.total-line,
.detail-line {
  display: flex;
  justify-content: space-between;
  gap: 15px;
  padding: 15px 0;
  border-bottom: 1px solid #2a4052;
}

.total-line {
  border: 0;
  color: #a9bac9;
}

.total-line strong {
  color: #c6e6a5;
  font-size: 18px;
}

.payment-card label {
  display: block;
  color: #a9bac9;
  font-size: 12px;
  margin: 18px 0 8px;
}

.payment-card select,
.payment-card textarea,
.upload-row input {
  width: 100%;
  background: #0f1923;
  color: #e5eaf0;
  border: 1px solid #354b5e;
  padding: 12px;
  outline: none;
}

.payment-card textarea {
  resize: vertical;
}

.primary-button {
  display: inline-block;
  background: linear-gradient(90deg, #75bdf0, #4b91c8);
  color: #10202e;
  font-weight: 800;
  padding: 12px 20px;
  text-align: center;
  border: 0;
  cursor: pointer;
}

.primary-button:disabled {
  opacity: .5;
  cursor: not-allowed;
}

.checkout-submit {
  width: 100%;
  margin-top: 22px;
}

.deadline-note {
  margin-top: 14px;
  line-height: 1.6;
}

.state-box {
  padding: 55px 20px;
  text-align: center;
  color: #a9bac9;
}

.state-box h2 {
  color: #fff;
  margin-bottom: 18px;
}

.order-result {
  max-width: 700px;
  margin: 0 auto;
  background: #182532;
  border: 1px solid #2a4052;
  padding: 28px;
}

.order-result h2 {
  color: #fff;
}

.success-text {
  color: #a9bac9;
  margin-bottom: 20px;
}

.order-card {
  padding: 15px 20px;
  margin-bottom: 28px;
}

.detail-line {
  color: #a9bac9;
  font-size: 13px;
}

.detail-line:last-child {
  border: 0;
}

.detail-line strong {
  color: #fff;
  text-align: right;
}

.detail-line .pending {
  color: #f0c674;
  text-transform: uppercase;
}

.order-result h3 {
  font-size: 16px;
  margin-bottom: 8px;
}

.upload-row {
  display: flex;
  gap: 12px;
  margin-top: 16px;
  align-items: center;
}

.upload-row input {
  flex: 1;
  min-width: 0;
}

.uploaded-proof {
  margin-top: 15px;
  color: #a9bac9;
  font-size: 13px;
}

.uploaded-proof a {
  color: #66c0f4;
}

.secondary-link {
  display: inline-block;
  margin-top: 24px;
  font-size: 13px;
}

@media (max-width: 760px) {
  .checkout-layout {
    grid-template-columns: 1fr;
  }

  .game-row {
    flex-wrap: wrap;
  }

  .game-row img {
    width: 105px;
  }

  .upload-row {
    flex-direction: column;
    align-items: stretch;
  }
}
</style>