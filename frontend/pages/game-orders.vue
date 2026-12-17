
<template>
  <div class="min-h-screen bg-gs-background text-gs-text flex flex-col">
    <TheHeader />

    <main class="w-full max-w-[1200px] mx-auto px-4 sm:px-6 py-8 flex-1">
      <!-- Header halaman riwayat transaksi -->
      <div class="flex flex-wrap items-center justify-between gap-4 mb-7">
        <div>
          <p class="text-[11px] font-bold tracking-[0.2em] text-gs-accent uppercase mb-2">
            {{ t('gameOrders.eyebrow') }}
          </p>
          <h1 class="text-2xl font-extrabold text-gs-text flex items-center gap-3">
            <span class="text-gs-accent">🎮</span>
            {{ t('gameOrders.title') }}
          </h1>
        </div>

        <NuxtLink
          to="/games"
          class="text-xs font-bold text-gs-accent hover:text-gs-text transition"
        >
          {{ t('browseGames') }} →
        </NuxtLink>
      </div>

      <!-- Tab filter status transaksi -->
      <div class="bg-gs-surface-raised border border-gs-text flex overflow-x-auto text-xs font-bold text-gs-text-muted">
        <button
          v-for="tab in tabs"
          :key="tab.value"
          @click="activeTab = tab.value"
          :class="[
            'py-4 px-6 whitespace-nowrap transition hover:-translate-y-1 border-b-2',
            activeTab === tab.value
              ? 'border-gs-primary text-gs-accent bg-gs-surface-muted'
              : 'border-transparent hover:text-gs-accent'
          ]"
        >
          {{ tab.label }}
        </button>
      </div>

      <!-- Tampilan saat data transaksi sedang dimuat -->
      <div
        v-if="loading"
        class="bg-gs-surface-raised border border-gs-text p-14 text-center text-gs-text-muted text-sm"
      >
        {{ t('gameOrders.loading') }}
      </div>
      <div v-else-if="failed" class="gs-error" role="alert">
        {{ t('common.loadFailed') }} <button @click="fetchOrders">{{ t('catalog.tryAgain') }}</button>
      </div>

      <!-- Tampilan ketika pengguna belum memiliki transaksi -->
      <div
        v-else-if="filteredOrders.length === 0"
        class="bg-gs-surface-raised border border-gs-text p-16 text-center"
      >
        <div class="text-5xl mb-4">🎮</div>
        <h3 class="text-lg font-bold text-gs-text mb-2">
          {{ t('gameOrders.emptyTitle') }}
        </h3>
        <p class="text-sm text-gs-text-muted mb-6">
          {{ t('gameOrders.emptyDescription') }}
        </p>
        <ComicButton
          to="/games"
          variant="primary"
        >
          {{ t('browseGames') }}
        </ComicButton>
      </div>

      <!-- Daftar seluruh transaksi sesuai tab aktif -->
      <div v-else class="space-y-4 mt-4">
        <div
          v-for="order in filteredOrders"
          :key="order.id"
          class="bg-gs-surface-raised border border-gs-text p-5 sm:p-6 space-y-4 shadow-[3px_3px_0_var(--gs-color-text)]"
        >
          <!-- Informasi invoice dan status transaksi -->
          <div class="flex flex-wrap items-center justify-between pb-4 border-b border-gs-surface-muted gap-3 text-xs">
            <div class="flex flex-wrap items-center gap-3">
              <span class="font-bold text-gs-text">[GS] Game Store Game Store</span>
              <span class="text-gs-text-muted">|</span>
              <span class="font-mono text-gs-text-muted">{{ order.invoice_number }}</span>
              <span class="text-gs-text-muted">|</span>
              <span class="text-gs-text-muted">{{ formatDate(order.created_at) }}</span>
            </div>

            <span
              class="text-[10px] uppercase font-extrabold px-3 py-1"
              :class="getStatusBadgeClass(order.status)"
            >
              {{ getStatusLabel(order.status) }}
            </span>
          </div>

          <!-- Daftar game dalam transaksi -->
          <div class="divide-y divide-gs-surface-muted text-xs">
            <div
              v-for="item in order.items"
              :key="item.id"
              class="py-3 flex items-center justify-between gap-4"
            >
              <div class="flex items-center gap-3 min-w-0">
                <div class="w-14 h-14 shrink-0 bg-gs-background border border-gs-text text-gs-accent flex items-center justify-center text-2xl">
                  🎮
                </div>

                <div class="min-w-0">
                  <h4 class="font-bold text-gs-text line-clamp-1">
                    {{ item.game_name }}
                  </h4>
                  <p class="text-gs-text-muted text-[10px] mt-1">
                    {{ item.quantity }} x {{ formatRupiah(item.game_price) }}
                  </p>
                </div>
              </div>

              <div class="text-right font-semibold text-gs-text shrink-0">
                {{ formatRupiah(item.subtotal) }}
              </div>
            </div>
          </div>

          <!-- Informasi pembayaran dan tombol transaksi -->
          <div class="pt-4 border-t border-gs-surface-muted flex flex-wrap items-center justify-between gap-4 text-xs">
            <div class="text-gs-text-muted text-[11px] space-y-2">
              <p>
                {{ t('gameOrders.paymentMethod') }}
              <strong class="text-gs-text">{{ paymentLabel(order.payment_method) }}</strong>
              </p>

              <p v-if="order.status === 'pending'">
                {{ t('gameOrders.paymentDeadline') }}
                <strong class="text-gs-text">{{ formatDate(order.payment_deadline) }}</strong>
              </p>

              <p v-if="order.voucher_code">
                {{ t('voucher.title') }}
                <strong class="text-gs-text">{{ order.voucher_code }}</strong>
                <span v-if="order.discount_amount > 0" class="text-gs-accent font-semibold">-{{ formatRupiah(order.discount_amount) }}</span>
              </p>

              <p v-if="order.payment_proof" class="text-gs-accent font-semibold">
                {{ t('gameOrders.proofUploaded') }}
              </p>

              <p v-if="order.status === 'failed' && failedReason(order)" class="text-gs-danger font-semibold">
                {{ failedReason(order) }}
              </p>

              <p v-if="order.status === 'pending' && order.payment_proof" class="text-gs-text-muted">
                {{ t('payment.awaiting') }}
              </p>
            </div>

            <div class="flex flex-wrap items-center gap-3">
              <div class="flex items-baseline gap-2">
                <span class="text-gs-text-muted">{{ t('gameOrders.total') }}</span>
                <span class="text-lg font-extrabold text-gs-accent">
                  {{ formatRupiah(order.total_amount) }}
                </span>
              </div>

              <label
                v-if="order.status === 'pending'"
                class="cursor-pointer bg-gs-accent hover:bg-gs-text text-gs-text-on-accent px-4 py-2.5 font-bold text-xs transition"
              >
                {{ order.payment_proof ? t('gameOrders.changeProof') : t('gameOrders.uploadProof') }}
                <input
                  type="file"
                  :disabled="uploading"
                  accept=".jpg,.jpeg,.png,.webp"
                  class="hidden"
                  @change="uploadPaymentProof(order, $event)"
                />
              </label>

              <ComicButton
                v-if="order.status === 'pending' && isSimulatedMethod(order.payment_method)"
                variant="primary"
                size="sm"
                @click="openSimulation(order)"
              >
                {{ t('payment.payNow') }}
              </ComicButton>

              <ComicButton variant="cream" size="sm" @click="openDetail(order)">
                {{ t('gameOrders.details') }}
              </ComicButton>

              <ComicButton
                v-if="order.status === 'paid' && refundableItems(order).length"
                variant="primary"
                size="sm"
                @click="openRefund(order)"
              >
                {{ t('refund.request') }}
              </ComicButton>
            </div>
          </div>

          <div v-if="order.refund_requests?.length" class="pt-4 border-t border-gs-surface-muted space-y-3">
            <h4 class="font-bold text-gs-text uppercase tracking-wider text-[10px]">{{ t('refund.history') }}</h4>
            <div v-for="req in order.refund_requests" :key="req.id" class="border border-gs-text bg-gs-background p-3 space-y-1">
              <div class="flex flex-wrap items-center justify-between gap-2">
                <strong class="text-gs-text">{{ req.game_name }}</strong>
                <span class="text-[10px] uppercase font-extrabold px-2 py-1 border border-gs-text bg-gs-surface-muted text-gs-text">{{ refundStatusLabel(req.status) }}</span>
              </div>
              <p class="text-gs-text-muted">
                {{ t('refund.amount') }}: <strong class="text-gs-text">{{ formatRupiah(req.refund_amount) }}</strong>
                · {{ t('refund.eligibility') }}: {{ eligibilityLabel(req.eligibility) }}
              </p>
              <p v-if="req.decision_reason" class="text-gs-text-muted">
                {{ t('refund.decisionReason') }}: {{ req.decision_reason }}
              </p>
              <p v-if="req.status === 'completed'" class="text-gs-primary font-semibold">
                {{ t('refund.completedInfo') }}<template v-if="req.completed_at"> · {{ formatDate(req.completed_at) }}</template><template v-if="req.external_reference"> · {{ t('refund.reference') }}: {{ req.external_reference }}</template>
              </p>
            </div>
          </div>
        </div>
      </div>
    </main>

    <!-- Modal rincian transaksi -->
    <div
      v-if="selectedOrder"
      class="fixed inset-0 bg-black/80 z-50 flex items-center justify-center p-4"
      @click.self="selectedOrder = null"
    >
      <div class="bg-gs-surface-raised border-2 border border-gs-text max-w-xl w-full max-h-[90vh] overflow-y-auto p-6 shadow-[5px_5px_0_var(--gs-color-accent)] space-y-5 text-xs">
        <!-- Header modal dan nomor invoice -->
        <div class="flex items-center justify-between pb-4 border-b border-gs-surface-muted">
          <div>
            <h3 class="font-bold text-lg text-gs-text">
              {{ t('gameOrders.modalTitle') }}
            </h3>
            <p class="font-mono text-gs-text-muted mt-1">
              {{ selectedOrder.invoice_number }}
            </p>
          </div>

          <button
            @click="selectedOrder = null"
            :aria-label="t('gameOrders.close')"
            class="text-gs-text-muted hover:text-gs-accent text-xl font-bold"
          >
            ✕
          </button>
        </div>

        <!-- Status pembayaran dalam modal -->
        <div class="bg-gs-surface-muted p-4 border border-gs-text flex justify-between items-center">
          <span class="font-bold text-gs-text">{{ t('gameOrders.statusLabel') }}</span>
          <span
            class="uppercase font-bold px-3 py-1 text-[10px]"
            :class="getStatusBadgeClass(selectedOrder.status)"
          >
            {{ getStatusLabel(selectedOrder.status) }}
          </span>
        </div>

        <!-- Rincian item game yang dibeli -->
        <div>
          <h4 class="font-bold text-gs-accent uppercase mb-3 tracking-wider">
            {{ t('gameOrders.purchasedGames') }}
          </h4>

          <div class="divide-y divide-gs-surface-muted border border-gs-surface-muted">
            <div
              v-for="item in selectedOrder.items"
              :key="item.id"
              class="p-3 flex justify-between items-center gap-3"
            >
              <div>
                <p class="font-bold text-gs-text">{{ item.game_name }}</p>
                <p class="text-[10px] text-gs-text-muted mt-1">
                  {{ item.quantity }} x {{ formatRupiah(item.game_price) }}
                </p>
              </div>

              <span class="font-bold text-gs-text">
                {{ formatRupiah(item.subtotal) }}
              </span>
            </div>
          </div>
        </div>

        <!-- Rincian metode pembayaran dan total -->
        <div class="pt-3 border-t border-gs-surface-muted space-y-3 text-gs-text-muted">
          <div class="flex justify-between gap-3">
            <span>{{ t('gameOrders.paymentMethodLabel') }}</span>
              <strong class="text-gs-text">{{ paymentLabel(selectedOrder.payment_method) }}</strong>
          </div>

          <div class="flex justify-between gap-3">
            <span>{{ t('gameOrders.transactionDate') }}</span>
            <span class="text-gs-text">{{ formatDate(selectedOrder.created_at) }}</span>
          </div>

          <div
            v-if="selectedOrder.status === 'pending'"
            class="flex justify-between gap-3"
          >
            <span>{{ t('gameOrders.paymentDeadlineLabel') }}</span>
            <span class="text-gs-text">{{ formatDate(selectedOrder.payment_deadline) }}</span>
          </div>

          <div v-if="selectedOrder.voucher_code" class="flex justify-between gap-3">
            <span>{{ t('voucher.title') }}</span>
            <span class="text-gs-text">{{ selectedOrder.voucher_code }}</span>
          </div>

          <div v-if="selectedOrder.discount_amount > 0" class="flex justify-between gap-3">
            <span>{{ t('voucher.discount') }}</span>
            <span class="text-gs-text">-{{ formatRupiah(selectedOrder.discount_amount) }}</span>
          </div>

          <div class="flex justify-between items-center font-bold text-sm pt-3 border-t border-gs-surface-muted">
            <span>{{ t('gameOrders.totalPayment') }}</span>
            <span class="text-gs-accent">
              {{ formatRupiah(selectedOrder.total_amount) }}
            </span>
          </div>

          <div v-if="selectedOrder.refunded_amount > 0" class="flex justify-between gap-3">
            <span>{{ t('refund.amount') }}</span>
            <span class="text-gs-text">-{{ formatRupiah(selectedOrder.refunded_amount) }}</span>
          </div>

          <p v-if="selectedOrder.notes" class="pt-2 text-gs-text-muted">
            {{ t('gameOrders.note') }} {{ selectedOrder.notes }}
          </p>
        </div>

        <!-- Informasi bukti pembayaran -->
        <div
          v-if="selectedOrder.payment_proof"
          class="text-gs-accent font-semibold bg-gs-background border border-gs-text p-3"
        >
          {{ t('gameOrders.proofUploadedDetail') }}
        </div>

        <!-- Tombol penutup modal -->
        <div class="pt-4 border-t border-gs-surface-muted flex justify-end">
          <ComicButton variant="primary" size="sm" @click="selectedOrder = null">
            {{ t('gameOrders.close') }}
          </ComicButton>
        </div>
      </div>
    </div>

    <!-- Modal pengajuan refund -->
    <div
      v-if="refundOrder"
      class="fixed inset-0 bg-black/80 z-50 flex items-center justify-center p-4"
      @click.self="refundOrder = null"
    >
      <form
        class="bg-gs-surface-raised border-2 border-gs-text max-w-xl w-full max-h-[90vh] overflow-y-auto p-6 shadow-[5px_5px_0_var(--gs-color-accent)] space-y-5 text-xs"
        @submit.prevent="submitRefund"
      >
        <div class="flex items-center justify-between pb-4 border-b border-gs-surface-muted">
          <div>
            <h3 class="font-bold text-lg text-gs-text">{{ t('refund.title') }}</h3>
            <p class="font-mono text-gs-text-muted mt-1">{{ refundOrder.invoice_number }}</p>
          </div>
          <button
            type="button"
            @click="refundOrder = null"
            :aria-label="t('gameOrders.close')"
            class="text-gs-text-muted hover:text-gs-accent text-xl font-bold"
          >
            ✕
          </button>
        </div>

        <div class="bg-gs-surface-muted border border-gs-text p-4 space-y-2 text-gs-text-muted">
          <p>{{ t('refund.policy') }}</p>
          <p>{{ t('refund.playtimeUnverified') }}</p>
          <p class="font-semibold text-gs-text">{{ t('refund.noGuarantee') }}</p>
        </div>

        <div class="space-y-2">
          <label class="font-bold text-gs-text" for="refund-game">{{ t('refund.game') }}</label>
          <select id="refund-game" v-model="refundForm.item_id" required class="w-full bg-gs-background border border-gs-text px-3 py-2.5 text-gs-text">
            <option v-for="item in refundableItems(refundOrder)" :key="item.id" :value="item.id">
              {{ item.game_name }} — {{ formatRupiah(item.subtotal) }}
            </option>
          </select>
        </div>

        <div class="space-y-2">
          <label class="font-bold text-gs-text" for="refund-reason">{{ t('refund.reason') }}</label>
          <select id="refund-reason" v-model="refundForm.reason_code" class="w-full bg-gs-background border border-gs-text px-3 py-2.5 text-gs-text">
            <option value="technical_issue">{{ t('refund.reason.technical') }}</option>
            <option value="not_as_described">{{ t('refund.reason.notAsDescribed') }}</option>
            <option value="accidental_purchase">{{ t('refund.reason.accidental') }}</option>
            <option value="changed_mind">{{ t('refund.reason.changedMind') }}</option>
            <option value="other">{{ t('refund.reason.other') }}</option>
          </select>
        </div>

        <div class="space-y-2">
          <label class="font-bold text-gs-text" for="refund-notes">{{ t('refund.reason.notes') }}</label>
          <textarea id="refund-notes" v-model="refundForm.reason_text" rows="4" maxlength="2000" class="w-full bg-gs-background border border-gs-text px-3 py-2.5 text-gs-text" />
        </div>

        <div class="pt-4 border-t border-gs-surface-muted flex justify-end gap-3">
          <ComicButton type="button" variant="cream" size="sm" @click="refundOrder = null">{{ t('profile.cancel') }}</ComicButton>
          <ComicButton type="submit" variant="primary" size="sm" :disabled="refundSubmitting || !refundForm.item_id">
            {{ t('refund.submit') }}
          </ComicButton>
        </div>
      </form>
    </div>

    <!-- Modal pembayaran simulasi otomatis -->
    <div
      v-if="simOrder"
      class="fixed inset-0 bg-black/80 z-50 flex items-center justify-center p-4"
      @click.self="simOrder = null"
    >
      <div class="bg-gs-surface-raised border-2 border-gs-text max-w-md w-full p-6 shadow-[5px_5px_0_var(--gs-color-accent)] space-y-4 text-xs">
        <div class="flex items-center justify-between">
          <h3 class="font-bold text-lg text-gs-text">{{ t('payment.payNow') }}</h3>
          <button
            @click="simOrder = null"
            :aria-label="t('gameOrders.close')"
            class="text-gs-text-muted hover:text-gs-accent text-xl font-bold"
          >
            ✕
          </button>
        </div>
        <p class="font-mono text-gs-text-muted">{{ simOrder.invoice_number }} · {{ formatRupiah(simOrder.total_amount) }}</p>
        <p class="text-gs-text-muted">{{ t('payment.simNote') }}</p>
        <p v-if="simulating" role="status" class="font-bold text-gs-text">{{ t('payment.processing') }}</p>
        <div class="flex flex-wrap gap-3 pt-2">
          <ComicButton variant="primary" size="sm" :disabled="simulating" @click="runSimulation('success')">
            {{ t('payment.scenarioSuccess') }}
          </ComicButton>
          <ComicButton variant="cream" size="sm" :disabled="simulating" @click="runSimulation('failure')">
            {{ t('payment.scenarioFailure') }}
          </ComicButton>
        </div>
      </div>
    </div>

    <TheFooter />
  </div>
</template>

<script setup lang="ts">
import { useAuthStore } from '~/stores/auth'
import ComicButton from '~/components/comic/ComicButton.vue'
import { useFormat } from '~/composables/useFormat'

// Mengambil store autentikasi untuk memeriksa status login pengguna.
const authStore = useAuthStore()

// Mengambil fungsi request API dari composable.
const { apiFetch } = useApi()

// Mengambil fungsi format harga dan tanggal.
const { formatRupiah, formatDate, paymentLabel } = useFormat()
const failed = ref(false)
const toast = useToast()

// Mengambil fungsi terjemahan halaman.
const { t } = useLanguage()

// Menyimpan seluruh data transaksi game pengguna.
const orders = ref<any[]>([])

// Menandai proses pengambilan data transaksi.
const loading = ref(false)

// Menyimpan tab status transaksi yang sedang dipilih.
const activeTab = ref('all')

// Menyimpan transaksi yang sedang dibuka dalam modal.
const selectedOrder = ref<any>(null)

// Menyediakan pilihan filter berdasarkan status transaksi.
const tabs = computed(() => [
  { label: t('gameOrders.tabAll'), value: 'all' },
  { label: t('gameOrders.tabPending'), value: 'pending' },
  { label: t('gameOrders.tabPaid'), value: 'paid' },
  { label: t('gameOrders.tabCancelled'), value: 'cancelled' },
  { label: t('status.failed'), value: 'failed' },
  { label: t('status.refunded'), value: 'refunded' },
  { label: t('status.expired'), value: 'expired' }
])

// Menampilkan transaksi sesuai tab status yang dipilih pengguna.
const filteredOrders = computed(() => {
  if (activeTab.value === 'all') return orders.value
  return orders.value.filter(order => order.status === activeTab.value)
})

// Mengambil riwayat transaksi game dari backend.
const fetchOrders = async () => {
  if (!authStore.isAuthenticated) {
    await navigateTo('/login')
    return
  }

  loading.value = true
  failed.value = false

  try {
    const res: any = await apiFetch('/game-orders')
    orders.value = res.data || []
  } catch (error: any) {
    failed.value = true
  } finally {
    loading.value = false
  }
}

// Mengunggah bukti pembayaran untuk transaksi yang masih menunggu pembayaran.
const uploading = ref(false)
const uploadPaymentProof = async (order: any, event: Event) => {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]

  if (!file || uploading.value) return
  uploading.value = true

  const formData = new FormData()
  formData.append('payment_proof', file)

  try {
    await apiFetch(`/game-orders/${order.id}/payment-proof`, {
      method: 'POST',
      body: formData
    })

    toast.success(t('gameOrders.proofUploadSuccess'))

    // Memperbarui riwayat setelah upload berhasil.
    await fetchOrders()

    // Memperbarui modal jika transaksi yang sama sedang dibuka.
    if (selectedOrder.value?.id === order.id) {
      selectedOrder.value =
        orders.value.find(item => item.id === order.id) || null
    }
  } catch (error: any) {
    console.error('Upload payment proof error:', error)
    toast.error(t('gameOrders.proofUploadError'))
  } finally {
    // Mengosongkan input agar file yang sama dapat dipilih kembali.
    input.value = ''
    uploading.value = false
  }
}

// Membuka modal rincian transaksi yang dipilih.
const openDetail = (order: any) => {
  selectedOrder.value = order
}

// Mengubah kode status transaksi menjadi teks yang mudah dipahami.
const getStatusLabel = (status: string) => {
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

// Menentukan warna badge berdasarkan status pembayaran.
const getStatusBadgeClass = (status: string) => {
  switch (status) {
    case 'pending':
      return 'bg-gs-surface-muted text-gs-text border border-gs-text'
    case 'paid':
      return 'bg-gs-primary text-gs-text-on-accent border border-gs-text'
    case 'cancelled':
      return 'bg-gs-surface-muted text-gs-danger border border-gs-text'
    case 'failed':
      return 'bg-gs-accent text-gs-text-on-accent border border-gs-text'
    case 'refunded':
      return 'bg-gs-surface-muted text-gs-primary border border-gs-primary'
    case 'expired':
      return 'bg-gs-surface-muted text-gs-text-muted border border-dashed border-gs-text-muted'
    default:
      return 'bg-gs-surface-muted text-gs-text border border-gs-text'
  }
}

const refundStatusLabel = (status: string) => t(`refund.status.${status}`) !== `refund.status.${status}` ? t(`refund.status.${status}`) : status
const eligibilityLabel = (value: string) => t(`refund.eligibility.${value}`) !== `refund.eligibility.${value}` ? t(`refund.eligibility.${value}`) : value

const activeRefundStatuses = ['submitted', 'under_review', 'approved', 'processing']

const isItemRefundable = (order: any, item: any) => {
  if (order.status !== 'paid' || !item.subtotal) return false
  const requests = order.refund_requests || []
  return !requests.some((req: any) =>
    req.game_transaction_item_id === item.id &&
    (req.status === 'completed' || activeRefundStatuses.includes(req.status))
  )
}

const refundableItems = (order: any) => (order.items || []).filter((item: any) => isItemRefundable(order, item))

const isSimulatedMethod = (method: string) => method === 'simulated_card' || method === 'simulated_ewallet'

const failedReason = (order: any) => {
  const entries = [...(order.status_history || [])].reverse()
  const failed = entries.find((entry: any) => entry.to_status === 'failed')
  return failed?.note || ''
}

const simOrder = ref<any>(null)
const simulating = ref(false)

const openSimulation = (order: any) => {
  simOrder.value = order
}

const runSimulation = async (scenario: 'success' | 'failure') => {
  if (!simOrder.value || simulating.value) return
  simulating.value = true
  try {
    await apiFetch(`/game-orders/${simOrder.value.id}/simulate-payment`, {
      method: 'POST',
      body: { scenario }
    })
    toast.success(scenario === 'success' ? t('payment.successDemo') : t('payment.failedDemo'))
    simOrder.value = null
    await fetchOrders()
  } catch (error: any) {
    toast.error(error?.data?.message || t('common.loadFailed'))
  } finally {
    simulating.value = false
  }
}

const refundOrder = ref<any>(null)
const refundSubmitting = ref(false)
const refundForm = ref({ item_id: null as number | null, reason_code: 'other', reason_text: '' })

const openRefund = (order: any) => {
  const items = refundableItems(order)
  if (!items.length) return
  refundOrder.value = order
  refundForm.value = { item_id: items[0].id, reason_code: 'other', reason_text: '' }
}

const submitRefund = async () => {
  if (!refundOrder.value || !refundForm.value.item_id || refundSubmitting.value) return
  refundSubmitting.value = true
  try {
    await apiFetch(`/game-orders/${refundOrder.value.id}/refund-requests`, {
      method: 'POST',
      body: {
        item_id: refundForm.value.item_id,
        reason_code: refundForm.value.reason_code,
        reason_text: refundForm.value.reason_text
      }
    })
    toast.success(t('refund.title'))
    const orderId = refundOrder.value.id
    refundOrder.value = null
    await fetchOrders()
    if (selectedOrder.value?.id === orderId) {
      selectedOrder.value = orders.value.find(item => item.id === orderId) || null
    }
  } catch (error: any) {
    toast.error(error?.data?.message || t('common.loadFailed'))
  } finally {
    refundSubmitting.value = false
  }
}

// Mengambil riwayat transaksi saat halaman selesai dimuat.
onMounted(() => {
  fetchOrders()
})
</script>

