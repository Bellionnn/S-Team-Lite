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
        <ComicButton variant="primary" @click="fetchCart">{{ t('catalog.tryAgain') }}</ComicButton>
      </div>
      <div v-else-if="unavailable" class="state-box" role="alert">
        <p>{{ t('gameCart.unavailable') }}</p>
        <NuxtLink to="/game-cart" class="secondary-link">{{ t('gameCart.breadcrumb') }}</NuxtLink>
      </div>

      <div v-else-if="hasFreeItems" class="state-box" role="alert">
        <p>{{ t('gameCheckout.freeClaimNote') }}</p>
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
          <div v-if="order.voucher_code" class="detail-line">
            <span>{{ t('voucher.title') }}</span>
            <strong>{{ order.voucher_code }}</strong>
          </div>
          <div v-if="order.discount_amount" class="detail-line">
            <span>{{ t('voucher.discount') }}</span>
            <strong>-{{ formatRupiah(order.discount_amount) }}</strong>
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

        <template v-if="isAutomatedOrder && order.status === 'pending'">
          <div class="sim-panel">
            <span class="demo-badge">{{ t('payment.demoBadge') }}</span>
            <p>{{ t('payment.simNote') }}</p>
            <p v-if="simulating" role="status">{{ t('payment.processing') }}</p>
            <div class="sim-actions">
              <ComicButton variant="primary" :disabled="simulating" @click="runSimulation('success')">
                {{ t('payment.scenarioSuccess') }}
              </ComicButton>
              <ComicButton variant="cream" :disabled="simulating" @click="runSimulation('failure')">
                {{ t('payment.scenarioFailure') }}
              </ComicButton>
            </div>
          </div>
        </template>
        <p v-else-if="isAutomatedOrder && order.status === 'paid'" class="result-banner result-banner--success" role="status">
          {{ t('payment.successDemo') }}
        </p>
        <p v-else-if="isAutomatedOrder && order.status === 'failed'" class="result-banner result-banner--failed" role="alert">
          {{ t('payment.failedDemo') }}
        </p>

        <template v-if="!isAutomatedOrder">
        <div v-if="order.status === 'pending'" class="manual-instructions">
          <span class="demo-badge">{{ t('payment.demoBadge') }}</span>
          <p>{{ t('payment.manualInstructions') }}</p>
          <p>{{ t('payment.manualNote') }}</p>
        </div>

        <h3>{{ t('gameCheckout.uploadTitle') }}</h3>
        <p class="muted">{{ t('gameCheckout.uploadHint') }}</p>

        <div v-if="order.payment_proof" class="uploaded-proof">
          <p>{{ t('gameCheckout.proofUploadedLabel') }}</p>
        </div>

        <div class="upload-row">
          <input
            type="file"
            accept=".jpg,.jpeg,.png,.webp,image/jpeg,image/png,image/webp"
            @change="onFileChange"
          />
          <ComicButton
            variant="primary"
            :disabled="!paymentFile || uploading"
            @click="uploadProof"
          >
            {{ uploading ? t('gameCheckout.uploading') : t('gameOrders.uploadProof') }}
          </ComicButton>
        </div>
        </template>

        <NuxtLink to="/game-orders" class="secondary-link">{{ t('gameCheckout.viewOrders') }}</NuxtLink>
      </div>

      <div v-else-if="!cartItems.length" class="state-box">
        <h2>{{ t('gameCart.emptyTitle') }}</h2>
        <ComicButton to="/games" variant="primary">{{ t('browseGames') }}</ComicButton>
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

          <div class="summary-line">
            <span>{{ t('voucher.subtotal') }}</span>
            <strong>{{ formatRupiah(subtotal) }}</strong>
          </div>
          <div v-if="appliedVoucher" class="summary-line voucher-summary-line">
            <span>{{ t('voucher.discount') }} ({{ appliedVoucher.code }})</span>
            <strong>-{{ formatRupiah(appliedVoucher.discount_amount) }}</strong>
          </div>
          <div class="total-line">
            <span>{{ t('gameCheckout.total') }}</span>
            <strong>{{ formatRupiah(finalTotal) }}</strong>
          </div>
        </section>

        <section class="checkout-card payment-card">
          <h2>{{ t('gameCheckout.payment') }}</h2>

          <div class="voucher-section">
            <label for="voucher-code">{{ t('voucher.title') }}</label>
            <div v-if="!appliedVoucher" class="voucher-row">
              <input
                id="voucher-code"
                v-model="voucherInput"
                type="text"
                autocomplete="off"
                :placeholder="t('voucher.codePlaceholder')"
                :disabled="voucherApplying"
                @keyup.enter="applyVoucher"
              />
              <ComicButton variant="cream" :disabled="voucherApplying || !voucherInput.trim()" @click="applyVoucher">
                {{ voucherApplying ? t('voucher.applying') : t('voucher.apply') }}
              </ComicButton>
            </div>
            <div v-else class="voucher-applied">
              <span class="voucher-applied-code">✓ {{ appliedVoucher.code }} · -{{ formatRupiah(appliedVoucher.discount_amount) }}</span>
              <ComicButton variant="cream" size="sm" @click="removeVoucher">{{ t('voucher.remove') }}</ComicButton>
            </div>
            <p v-if="voucherError" class="voucher-error" role="alert">{{ voucherError }}</p>
            <p v-if="voucherNotice" class="muted" role="status">{{ voucherNotice }}</p>

            <div class="my-vouchers-box">
              <div class="my-vouchers-head">
                <strong>{{ t('voucher.myVouchersTitle') }}</strong>
                <NuxtLink to="/my-vouchers" class="my-vouchers-link">{{ t('voucher.manageVouchers') }} →</NuxtLink>
              </div>
              <p class="my-vouchers-hint">{{ t('voucher.myVouchersHint') }}</p>

              <p v-if="myVouchersLoading" class="my-vouchers-state" role="status">
                {{ t('voucher.myVouchersLoading') }}
              </p>
              <div v-else-if="myVouchersError" class="my-vouchers-state my-vouchers-state--error" role="alert">
                <span>{{ myVouchersError }}</span>
                <button type="button" class="my-vouchers-retry" @click="fetchMyVouchers">
                  {{ t('voucher.retry') }}
                </button>
              </div>
              <p v-else-if="!myVouchers.length" class="my-vouchers-state">
                {{ t('voucher.myVouchersEmpty') }}
              </p>
              <ul v-else class="my-vouchers-list">
                <li v-for="voucher in myVouchers" :key="voucher.id">
                  <button
                    type="button"
                    class="my-voucher-item"
                    :class="{
                      'is-disabled': !isMyVoucherUsable(voucher),
                      'is-selected': appliedVoucher?.code === voucher.code
                    }"
                    :disabled="voucherApplying || !isMyVoucherUsable(voucher) || appliedVoucher?.code === voucher.code"
                    @click="selectMyVoucher(voucher)"
                  >
                    <span class="my-voucher-code">{{ voucher.code }}</span>
                    <span class="my-voucher-meta">
                      <span>{{ myVoucherDiscountLabel(voucher) }}</span>
                      <span
                        class="my-voucher-status"
                        :class="`my-voucher-status--${voucher.status}`"
                      >{{ myVoucherStatusLabel(voucher.status) }}</span>
                    </span>
                    <span class="my-voucher-action">
                      <template v-if="appliedVoucher?.code === voucher.code">{{ t('voucher.selected') }}</template>
                      <template v-else-if="isMyVoucherUsable(voucher)">{{ t('voucher.useMyVoucher') }}</template>
                      <template v-else>{{ voucher.unavailable_reason || myVoucherStatusLabel(voucher.status) }}</template>
                    </span>
                  </button>
                </li>
              </ul>
            </div>
          </div>

          <label for="payment">{{ t('gameCheckout.paymentMethodLabel') }}</label>
          <select id="payment" v-model="paymentMethod">
            <option value="" disabled>{{ t('gameCheckout.selectPayment') }}</option>
            <optgroup :label="t('payment.automaticGroup')">
              <option value="simulated_card">{{ t('payment.simCard') }} (DEMO)</option>
              <option value="simulated_ewallet">{{ t('payment.simEwallet') }} (DEMO)</option>
            </optgroup>
            <optgroup :label="t('payment.manualGroup')">
              <option value="manual_transfer">{{ t('payment.manualTransfer') }} (DEMO)</option>
            </optgroup>
          </select>
          <p class="muted sim-note">{{ t('payment.simNote') }}</p>

          <label for="notes">{{ t('gameCheckout.notes') }}</label>
          <textarea id="notes" v-model="notes" rows="3" :placeholder="t('gameCheckout.notesPlaceholder')"></textarea>

          <ComicButton
            variant="primary"
            class="checkout-submit"
            :disabled="submitting || !paymentMethod"
            @click="submitCheckout"
          >
            {{ submitting ? t('gameCheckout.processing') : t('gameCheckout.placeOrder') }}
          </ComicButton>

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
import ComicButton from '~/components/comic/ComicButton.vue'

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
  voucher_code?: string
  discount_amount?: number
  status: string
  payment_deadline: string
  payment_proof?: string
}

interface MyVoucher {
  id: number
  code: string
  discount_type: string
  discount_value: number
  minimum_spend?: number
  status: string
  is_usable: boolean
  unavailable_reason?: string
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
const hasFreeItems = computed(() => cartItems.value.some(item => item.game?.is_free))

function statusLabel(status: string) {
  switch (status) {
    case 'pending': return t('status.pending')
    case 'paid': return t('status.paid')
    case 'cancelled': return t('status.cancelled')
    case 'failed': return t('status.failed')
    case 'refunded': return t('status.refunded')
    case 'expired': return t('status.expired')
    default: return status
  }
}

const isAutomatedOrder = computed(() =>
  order.value?.payment_method === 'simulated_card' || order.value?.payment_method === 'simulated_ewallet'
)

const simulating = ref(false)
async function runSimulation(scenario: 'success' | 'failure') {
  if (!order.value || simulating.value) return
  simulating.value = true
  try {
    const response = await api.post<any>(`/game-orders/${order.value.id}/simulate-payment`, { scenario })
    order.value = response?.data || order.value
    toast.success(scenario === 'success' ? t('payment.successDemo') : t('payment.failedDemo'))
  } catch (error: any) {
    toast.error(error?.data?.message || error?.message || t('common.loadFailed'))
  } finally {
    simulating.value = false
  }
}

const subtotal = computed(() =>
  cartItems.value.reduce((sum, item) => sum + priceOf(item.game) * item.quantity, 0)
)

// --- [GS] Voucher: preview dari backend, checkout memvalidasi ulang di server ---
const voucherInput = ref('')
const voucherApplying = ref(false)
const voucherError = ref('')
const voucherNotice = ref('')
const appliedVoucher = ref<{ code: string; discount_amount: number; total_amount: number } | null>(null)
let previewSeq = 0
let appliedCartSignature = ''

const cartSignature = computed(() =>
  cartItems.value
    .map(item => `${item.id}:${item.quantity}:${item.game?.price ?? ''}:${item.game?.discount_price ?? ''}:${item.game?.is_free ? 1 : 0}`)
    .join('|')
)

const finalTotal = computed(() => (appliedVoucher.value ? appliedVoucher.value.total_amount : subtotal.value))

watch(cartSignature, () => {
  if (appliedVoucher.value) {
    appliedVoucher.value = null
    appliedCartSignature = ''
    voucherNotice.value = t('voucher.cartChanged')
  }
})

function normalizeVoucherCode(value: string) {
  return value.trim().toUpperCase()
}

async function applyVoucher() {
  if (voucherApplying.value) return
  const code = normalizeVoucherCode(voucherInput.value)
  if (!code) return

  const seq = ++previewSeq
  const signatureAtRequest = cartSignature.value
  voucherApplying.value = true
  voucherError.value = ''
  voucherNotice.value = ''

  try {
    const response = await api.post<any>('/vouchers/preview', { code })
    // Abaikan respons lama bila ada request yang lebih baru atau cart berubah selama request.
    if (seq !== previewSeq || signatureAtRequest !== cartSignature.value) return
    const data = response?.data
    if (!data?.voucher_code) throw new Error(t('voucher.invalidCode'))
    appliedVoucher.value = {
      code: String(data.voucher_code),
      discount_amount: Number(data.discount_amount || 0),
      total_amount: Number(data.total_amount || 0)
    }
    appliedCartSignature = signatureAtRequest
    voucherInput.value = appliedVoucher.value.code
    toast.success(`${t('voucher.applied')} · -${formatRupiah(appliedVoucher.value.discount_amount)}`)
  } catch (error: any) {
    if (seq !== previewSeq) return
    appliedVoucher.value = null
    appliedCartSignature = ''
    const status = error?.statusCode || error?.response?.status
    if (status === 401) {
      toast.error(t('gameCheckout.signInTitle'))
      navigateTo('/login')
      return
    }
    voucherError.value = error?.data?.message || error?.data?.error || t('voucher.invalidCode')
    toast.error(voucherError.value)
  } finally {
    if (seq === previewSeq) voucherApplying.value = false
  }
}

function removeVoucher() {
  previewSeq++
  appliedVoucher.value = null
  appliedCartSignature = ''
  voucherInput.value = ''
  voucherError.value = ''
  voucherNotice.value = ''
}

// --- [GS] Voucher Saya: daftar read-only dari backend, validasi tetap via preview ---
const myVouchers = ref<MyVoucher[]>([])
const myVouchersLoading = ref(false)
const myVouchersError = ref('')

function isMyVoucherUsable(voucher: MyVoucher) {
  return voucher.status === 'available' && voucher.is_usable === true
}

function myVoucherStatusLabel(status: string) {
  const key = `myVouchers.status.${status}`
  const translated = t(key as any)
  return translated && translated !== key ? translated : status
}

function myVoucherDiscountLabel(voucher: MyVoucher) {
  if (voucher.discount_type === 'percentage') return `${voucher.discount_value}%`
  return formatRupiah(voucher.discount_value)
}

async function fetchMyVouchers() {
  if (!authStore.isAuthenticated) {
    myVouchers.value = []
    return
  }
  myVouchersLoading.value = true
  myVouchersError.value = ''
  try {
    const response = await api.get<{ data?: MyVoucher[] }>('/vouchers/my')
    myVouchers.value = Array.isArray(response?.data) ? response.data : []
  } catch (error: any) {
    const status = error?.statusCode || error?.response?.status
    if (status === 401) {
      toast.error(t('gameCheckout.signInTitle'))
      navigateTo('/login')
      return
    }
    myVouchers.value = []
    myVouchersError.value = error?.data?.message || error?.data?.error || t('voucher.myVouchersLoadError')
  } finally {
    myVouchersLoading.value = false
  }
}

async function selectMyVoucher(voucher: MyVoucher) {
  if (voucherApplying.value || !isMyVoucherUsable(voucher)) return
  if (appliedVoucher.value?.code === voucher.code) return
  voucherInput.value = voucher.code
  await applyVoucher()
}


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
  if (submitting.value || voucherApplying.value || !paymentMethod.value || unavailable.value || hasFreeItems.value || !cartItems.value.length) return

  // Jangan pernah mengirim preview lama: bila cart berubah sejak preview,
  // voucher yang diterapkan sudah direset oleh watch cartSignature di atas.
  if (appliedVoucher.value && appliedCartSignature !== cartSignature.value) {
    appliedVoucher.value = null
    appliedCartSignature = ''
    voucherNotice.value = t('voucher.cartChanged')
    toast.error(t('voucher.cartChanged'))
    return
  }

  submitting.value = true
  try {
    const response = await api.post<any>('/game-checkout', {
      payment_method: paymentMethod.value,
      ...(appliedVoucher.value ? { voucher_code: appliedVoucher.value.code } : {}),
      notes: notes.value
    })

    order.value = response?.data || null
    if (!order.value) throw new Error(t('gameCheckout.transactionNotFound'))

    cartItems.value = []
    removeVoucher()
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
  if (authStore.isAuthenticated) await Promise.all([fetchCart(), fetchMyVouchers()])
  else loading.value = false
})
</script>

<style scoped>
.game-checkout-page {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
  background: var(--gs-color-background);
  color: var(--gs-color-text);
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
  color: var(--gs-color-text-muted);
  font-size: 11px;
  font-weight: 700;
  letter-spacing: 1px;
  margin-bottom: 20px;
}

.breadcrumb a,
.secondary-link {
  color: var(--gs-color-accent);
}

h1 {
  color: var(--gs-color-text);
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
  background: var(--gs-color-surface-raised);
  border: 1px solid var(--gs-color-border);
}

.checkout-card {
  padding: 24px;
}

.checkout-card h2,
.order-result h2 {
  color: var(--gs-color-text);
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
  border-bottom: 1px solid var(--gs-color-border);
}

.game-row img {
  width: 125px;
  aspect-ratio: 460 / 215;
  object-fit: cover;
  background: var(--gs-color-surface-muted);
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
  color: var(--gs-color-text-muted);
  font-size: 12px;
}

.price {
  color: var(--gs-color-text);
  white-space: nowrap;
  font-size: 13px;
}

.total-line,
.detail-line {
  display: flex;
  justify-content: space-between;
  gap: 15px;
  padding: 15px 0;
  border-bottom: 1px solid var(--gs-color-border);
}

.total-line {
  border: 0;
  color: var(--gs-color-text);
}

.total-line strong {
  color: var(--gs-color-text);
  font-size: 18px;
}

.summary-line {
  display: flex;
  justify-content: space-between;
  gap: 15px;
  padding: 10px 0;
  border-bottom: 1px solid var(--gs-color-border);
  color: var(--gs-color-text);
  font-size: 13px;
}

.voucher-summary-line strong {
  color: var(--gs-color-primary);
}

.voucher-section {
  margin-top: 4px;
}

.voucher-row {
  display: flex;
  gap: 10px;
}

.voucher-row input {
  flex: 1;
  min-width: 0;
  text-transform: uppercase;
}

.voucher-applied {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 10px;
  padding: 12px;
  background: var(--gs-color-surface);
  border: 1.5px dashed var(--gs-color-accent);
  border-radius: var(--gs-radius-btn);
}

.voucher-applied-code {
  color: var(--gs-color-text);
  font-size: 12px;
  font-weight: 800;
  letter-spacing: 0.04em;
  overflow-wrap: anywhere;
}

.voucher-error {
  color: var(--gs-color-danger);
  font-size: 12px;
  font-weight: 700;
  margin-top: 8px;
}

.my-vouchers-box {
  margin-top: 16px;
  padding: 12px;
  background: var(--gs-color-surface);
  border: 1px solid var(--gs-color-border);
  border-radius: var(--gs-radius-card);
}

.my-vouchers-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  flex-wrap: wrap;
}

.my-vouchers-head strong {
  color: var(--gs-color-text);
  font-family: var(--gs-font-heading);
  font-size: 12px;
  letter-spacing: 0.05em;
  text-transform: uppercase;
}

.my-vouchers-link {
  color: var(--gs-color-accent);
  font-size: 11px;
  font-weight: 800;
  text-decoration: underline;
  text-underline-offset: 3px;
}

.my-vouchers-hint {
  margin: 6px 0 10px;
  color: var(--gs-color-text-muted);
  font-size: 11px;
  line-height: 1.5;
}

.my-vouchers-state {
  margin: 0;
  padding: 8px 0;
  color: var(--gs-color-text-muted);
  font-size: 11px;
}

.my-vouchers-state--error {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  color: var(--gs-color-danger);
  font-weight: 700;
}

.my-vouchers-retry {
  flex-shrink: 0;
  padding: 4px 8px;
  background: var(--gs-color-surface-raised);
  color: var(--gs-color-accent);
  border: 1px solid var(--gs-color-border);
  border-radius: var(--gs-radius-btn);
  font-size: 10px;
  font-weight: 800;
  cursor: pointer;
}

.my-vouchers-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 8px;
  max-height: 230px;
  overflow-y: auto;
}

.my-voucher-item {
  width: 100%;
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  gap: 4px 10px;
  padding: 9px 10px;
  background: var(--gs-color-surface-raised);
  color: var(--gs-color-text);
  border: 1.5px solid var(--gs-color-border);
  border-radius: var(--gs-radius-btn);
  text-align: left;
  cursor: pointer;
  transition: border-color 0.15s ease, transform 0.15s ease;
}

.my-voucher-item:hover:not(:disabled) {
  border-color: var(--gs-color-accent);
  transform: translateY(-1px);
}

.my-voucher-item:disabled {
  cursor: not-allowed;
}

.my-voucher-item.is-disabled {
  opacity: 0.65;
}

.my-voucher-item.is-selected {
  border-color: var(--gs-color-accent);
  background: color-mix(in srgb, var(--gs-color-accent) 10%, var(--gs-color-surface-raised));
}

.my-voucher-code {
  grid-column: 1;
  font-family: var(--gs-font-heading);
  font-size: 13px;
  font-weight: 800;
  letter-spacing: 0.05em;
  overflow-wrap: anywhere;
}

.my-voucher-meta {
  grid-column: 1;
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
  color: var(--gs-color-text-muted);
  font-size: 10px;
}

.my-voucher-status {
  display: inline-block;
  padding: 2px 7px;
  border: 1px solid var(--gs-color-text);
  border-radius: 999px;
  font-size: 9px;
  font-weight: 800;
  letter-spacing: 0.06em;
  text-transform: uppercase;
  background: var(--gs-color-surface-muted);
}

.my-voucher-status--available {
  background: var(--gs-color-primary);
  color: var(--gs-color-text-on-accent);
}

.my-voucher-status--expired,
.my-voucher-status--used {
  color: var(--gs-color-danger);
  border-color: var(--gs-color-danger);
  background: transparent;
}

.my-voucher-status--reserved {
  background: color-mix(in srgb, var(--gs-color-warning) 22%, var(--gs-color-surface-raised));
}

.my-voucher-action {
  grid-column: 2;
  grid-row: 1 / span 2;
  align-self: center;
  max-width: 120px;
  color: var(--gs-color-accent);
  font-size: 10px;
  font-weight: 800;
  text-align: right;
  overflow-wrap: anywhere;
}

.my-voucher-item.is-disabled .my-voucher-action {
  color: var(--gs-color-text-muted);
}

.payment-card label {
  display: block;
  color: var(--gs-color-text);
  font-size: 12px;
  margin: 18px 0 8px;
}

.payment-card select,
.payment-card textarea,
.voucher-row input,
.upload-row input {
  width: 100%;
  background: var(--gs-color-surface);
  color: var(--gs-color-text);
  border: 1px solid var(--gs-color-border);
  padding: 12px;
  outline: none;
}

.payment-card textarea {
  resize: vertical;
}

.primary-button {
  display: inline-block;
  background: linear-gradient(135deg, var(--gs-color-accent), var(--gs-color-accent-hover));
  color: var(--gs-color-text-on-accent);
  font-weight: 800;
  padding: 12px 20px;
  text-align: center;
  border: 0;
  cursor: pointer;
}

.primary-button:hover {
  transform: translateY(-1px);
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
  color: var(--gs-color-text);
}

.state-box h2 {
  color: var(--gs-color-text);
  margin-bottom: 18px;
}

.order-result {
  max-width: 700px;
  margin: 0 auto;
  background: var(--gs-color-surface-raised);
  border: 1px solid var(--gs-color-border);
  padding: 28px;
}

.order-result h2 {
  color: var(--gs-color-text);
}

.success-text {
  color: var(--gs-color-text);
  margin-bottom: 20px;
}

.order-card {
  padding: 15px 20px;
  margin-bottom: 28px;
}

.detail-line {
  color: var(--gs-color-text);
  font-size: 13px;
}

.detail-line:last-child {
  border: 0;
}

.detail-line strong {
  color: var(--gs-color-text);
  text-align: right;
}

.detail-line .pending {
  color: var(--gs-color-warning);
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
  color: var(--gs-color-text);
  font-size: 13px;
}

.uploaded-proof a {
  color: var(--gs-color-accent);
}

.secondary-link {
  display: inline-block;
  margin-top: 24px;
  font-size: 13px;
}

.sim-note {
  margin-top: 10px;
}

.demo-badge {
  display: inline-block;
  margin-bottom: 10px;
  padding: 4px 10px;
  background: var(--gs-color-accent);
  border: 1.5px solid var(--gs-color-text);
  border-radius: var(--gs-radius-btn);
  color: var(--gs-color-text-on-accent);
  font-size: 10px;
  font-weight: 800;
  letter-spacing: 0.12em;
}

.sim-panel,
.manual-instructions {
  margin-bottom: 22px;
  padding: 18px;
  background: var(--gs-color-surface);
  border: 1.5px dashed var(--gs-color-accent);
  border-radius: var(--gs-radius-card);
  font-size: 12px;
  line-height: 1.6;
}

.sim-actions {
  display: flex;
  gap: 10px;
  flex-wrap: wrap;
  margin-top: 12px;
}

.result-banner {
  margin-bottom: 22px;
  padding: 14px 16px;
  border: 1.5px solid var(--gs-color-text);
  border-radius: var(--gs-radius-btn);
  font-size: 12px;
  font-weight: 700;
}

.result-banner--success {
  background: var(--gs-color-surface-muted);
  color: var(--gs-color-primary);
}

.result-banner--failed {
  background: color-mix(in srgb, var(--gs-color-danger) 12%, var(--gs-color-surface-raised));
  color: var(--gs-color-danger);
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
