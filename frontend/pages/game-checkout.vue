<template>
  <div class="game-checkout-page">
    <TheHeader />

    <main class="checkout-container">
      <div class="breadcrumb">
        <NuxtLink to="/games">{{ t('footer.store') }}</NuxtLink>
        <span>/</span>
        <NuxtLink to="/game-cart">{{ t('gameCart.breadcrumb') }}</NuxtLink>
        <span>/</span>
        <span>{{ t('gameCheckout.breadcrumbCheckout') }}</span>
      </div>

      <h1>{{ t('gameCheckout.title') }}</h1>

      <div v-if="!authStore.isAuthenticated" class="state-box">
        <h2>{{ t('gameCheckout.signInTitle') }}</h2>
        <NuxtLink to="/login" class="primary-button">{{ t('header.signIn') }}</NuxtLink>
      </div>

      <div v-else-if="loading" class="state-box">{{ t('gameCheckout.loading') }}</div>
      <div v-else-if="failed" class="state-box" role="alert">
        <p>{{ t('gameCart.loadError') }}</p>
        <button class="primary-button" @click="fetchCart">{{ t('catalog.tryAgain') }}</button>
      </div>
      <div v-else-if="unavailable" class="state-box" role="alert">
        <p>{{ t('gameCart.unavailable') }}</p>
        <NuxtLink to="/game-cart" class="secondary-link">{{ t('gameCart.breadcrumb') }}</NuxtLink>
      </div>

      <div v-else-if="order" class="order-result">
        <h2>{{ t('gameCheckout.orderCreated') }}</h2>
        <p class="success-text">{{ t('gameCheckout.orderCreatedDescription') }}</p>

        <div class="order-card">
          <div class="detail-line">
            <span>{{ t('gameCheckout.invoice') }}</span>
            <strong>{{ order.invoice_number }}</strong>
          </div>
          <div class="detail-line">
            <span>{{ t('gameCheckout.paymentMethod') }}</span>
            <strong>{{ paymentLabel(order.payment_method) }}</strong>
          </div>
          <div class="detail-line">
            <span>{{ t('gameCheckout.total') }}</span>
            <strong>{{ formatRupiah(order.total_amount) }}</strong>
          </div>
          <div class="detail-line">
            <span>{{ t('gameCheckout.status') }}</span>
            <strong class="pending">{{ statusLabel(order.status) }}</strong>
          </div>
          <div class="detail-line">
            <span>{{ t('gameCheckout.paymentDeadline') }}</span>
            <strong>{{ formatDate(order.payment_deadline) }}</strong>
          </div>
        </div>

        <h3>{{ t('gameCheckout.uploadTitle') }}</h3>
        <p class="muted">{{ t('gameCheckout.uploadHint') }}</p>

        <div v-if="order.payment_proof" class="uploaded-proof">
          <p>{{ t('gameCheckout.proofUploadedLabel') }}</p>
          <a :href="`${api.baseURL.replace(/\/api\/?$/, '')}${order.payment_proof}`" target="_blank">
            {{ t('gameCheckout.viewProof') }}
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
            {{ uploading ? t('gameCheckout.uploading') : t('gameOrders.uploadProof') }}
          </button>
        </div>

        <NuxtLink to="/game-orders" class="secondary-link">{{ t('gameCheckout.viewOrders') }}</NuxtLink>
      </div>

      <div v-else-if="!cartItems.length" class="state-box">
        <h2>{{ t('gameCart.emptyTitle') }}</h2>
        <NuxtLink to="/games" class="primary-button">{{ t('browseGames') }}</NuxtLink>
      </div>

      <div v-else class="checkout-layout">
        <section class="checkout-card">
          <h2>{{ t('gameCheckout.yourGames') }}</h2>

          <article v-for="item in cartItems" :key="item.id" class="game-row">
            <img
              :src="item.game?.header_image_url || item.game?.cover_image_url || fallbackImage"
              :alt="item.game?.name || t('wishlist.gameFallback')"
              @error="onImageError"
            />
            <div class="game-info">
              <strong>{{ item.game?.name || t('gameCart.unknownGame') }}</strong>
              <span>{{ item.game?.developer || t('library.unknownDeveloper') }}</span>
            </div>
            <strong class="price"><span v-if="item.quantity > 1">× {{ item.quantity }} </span>{{ item.game?.is_free ? t('free') : formatRupiah(priceOf(item.game) * item.quantity) }}</strong>
          </article>

          <div class="total-line">
            <span>{{ t('gameCheckout.total') }}</span>
            <strong>{{ formatRupiah(subtotal) }}</strong>
          </div>
        </section>

        <section class="checkout-card payment-card">
          <h2>{{ t('gameCheckout.payment') }}</h2>

          <label for="payment">{{ t('gameCheckout.paymentMethodLabel') }}</label>
          <select id="payment" v-model="paymentMethod">
            <option value="" disabled>{{ t('gameCheckout.selectPayment') }}</option>
            <option value="transfer_bank">{{ t('gameCheckout.bankTransfer') }}</option>
            <option value="e_wallet">{{ t('gameCheckout.ewallet') }}</option>
            <option value="qris">{{ t('gameCheckout.qris') }}</option>
          </select>

          <label for="notes">{{ t('gameCheckout.notes') }}</label>
          <textarea id="notes" v-model="notes" rows="3" :placeholder="t('gameCheckout.notesPlaceholder')"></textarea>

          <button
            class="primary-button checkout-submit"
            :disabled="submitting || !paymentMethod"
            @click="submitCheckout"
          >
            {{ submitting ? t('gameCheckout.processing') : t('gameCheckout.placeOrder') }}
          </button>

          <p class="muted deadline-note">
            {{ t('gameCheckout.deadlineNote') }}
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
  status: string
  name: string
  developer?: string
  price: number
  discount_price: number
  is_free: boolean
  cover_image_url?: string
  header_image_url?: string
}

interface CartItem {
  quantity: number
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
const { formatRupiah, gamePrice: priceOf, formatDate, paymentLabel } = useFormat()
const toast = useToast()
const { t } = useLanguage()

const cartItems = ref<CartItem[]>([])
const loading = ref(true)
const submitting = ref(false)
const uploading = ref(false)
const paymentMethod = ref('')
const notes = ref('')
const paymentFile = ref<File | null>(null)
const order = ref<GameOrder | null>(null)
const fallbackImage = '/game-placeholder.svg'

const failed = ref(false)
const unavailable = computed(() => cartItems.value.some(item => item.game?.status !== 'published'))

function statusLabel(status: string) {
  switch (status) {
    case 'pending': return t('gameOrders.tabPending')
    case 'paid': return t('gameOrders.tabPaid')
    case 'cancelled': return t('gameOrders.tabCancelled')
    default: return status
  }
}

const subtotal = computed(() =>
  cartItems.value.reduce((sum, item) => sum + priceOf(item.game) * item.quantity, 0)
)


function onImageError(event: Event) {
  const image = event.target as HTMLImageElement
  if (image.getAttribute('src') !== fallbackImage) image.src = fallbackImage
}

async function fetchCart() {
  failed.value = false
  loading.value = true
  try {
    const response = await api.get<any>('/game-cart')
    cartItems.value = Array.isArray(response?.data) ? response.data : []
  } catch (error: any) {
    failed.value = true
  } finally {
    loading.value = false
  }
}

async function submitCheckout() {
  if (submitting.value || !paymentMethod.value || unavailable.value || !cartItems.value.length) return

  submitting.value = true
  try {
    const response = await api.post<any>('/game-checkout', {
      payment_method: paymentMethod.value,
      notes: notes.value
    })

    order.value = response?.data || null
    if (!order.value) throw new Error(t('gameCheckout.transactionNotFound'))

    cartItems.value = []
    toast.success(t('gameCheckout.orderSuccess'))
  } catch (error: any) {
    toast.error(error?.data?.message || error?.message || t('gameCheckout.checkoutFailed'))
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
    toast.error(t('gameCheckout.invalidFile'))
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
    toast.success(t('gameOrders.proofUploadSuccess'))
  } catch (error: any) {
    toast.error(error?.data?.message || t('gameOrders.proofUploadError'))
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
  color: #fff;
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
  color: #fff;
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
