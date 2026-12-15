
<template>
  <div class="min-h-screen bg-[#F5F4EE] text-[#121212] flex flex-col">
    <TheHeader />

    <main class="w-full max-w-[1200px] mx-auto px-4 sm:px-6 py-8 flex-1">
      <!-- Header halaman riwayat transaksi -->
      <div class="flex flex-wrap items-center justify-between gap-4 mb-7">
        <div>
          <p class="text-[11px] font-bold tracking-[0.2em] text-[#E60012] uppercase mb-2">
            {{ t('gameOrders.eyebrow') }}
          </p>
          <h1 class="text-2xl font-extrabold text-[#121212] flex items-center gap-3">
            <span class="text-[#E60012]">🎮</span>
            {{ t('gameOrders.title') }}
          </h1>
        </div>

        <NuxtLink
          to="/games"
          class="text-xs font-bold text-[#E60012] hover:text-[#121212] transition"
        >
          {{ t('browseGames') }} →
        </NuxtLink>
      </div>

      <!-- Tab filter status transaksi -->
      <div class="bg-white border border-[#121212] flex overflow-x-auto text-xs font-bold text-[#666666]">
        <button
          v-for="tab in tabs"
          :key="tab.value"
          @click="activeTab = tab.value"
          :class="[
            'py-4 px-6 whitespace-nowrap transition border-b-2',
            activeTab === tab.value
              ? 'border-[#E60012] text-[#E60012] bg-[#D8D8D8]'
              : 'border-transparent hover:text-[#E60012]'
          ]"
        >
          {{ tab.label }}
        </button>
      </div>

      <!-- Tampilan saat data transaksi sedang dimuat -->
      <div
        v-if="loading"
        class="bg-white border border-[#121212] p-14 text-center text-[#666666] text-sm"
      >
        {{ t('gameOrders.loading') }}
      </div>
      <div v-else-if="failed" class="gs-error" role="alert">
        {{ t('common.loadFailed') }} <button @click="fetchOrders">{{ t('catalog.tryAgain') }}</button>
      </div>

      <!-- Tampilan ketika pengguna belum memiliki transaksi -->
      <div
        v-else-if="filteredOrders.length === 0"
        class="bg-white border border-[#121212] p-16 text-center"
      >
        <div class="text-5xl mb-4">🎮</div>
        <h3 class="text-lg font-bold text-[#121212] mb-2">
          {{ t('gameOrders.emptyTitle') }}
        </h3>
        <p class="text-sm text-[#666666] mb-6">
          {{ t('gameOrders.emptyDescription') }}
        </p>
        <NuxtLink
          to="/games"
          class="inline-block bg-[#E60012] hover:bg-[#121212] text-white px-6 py-3 font-bold text-xs uppercase tracking-wider transition"
        >
          {{ t('browseGames') }}
        </NuxtLink>
      </div>

      <!-- Daftar seluruh transaksi sesuai tab aktif -->
      <div v-else class="space-y-4 mt-4">
        <div
          v-for="order in filteredOrders"
          :key="order.id"
          class="bg-white border border-[#121212] p-5 sm:p-6 space-y-4 shadow-[3px_3px_0_#121212]"
        >
          <!-- Informasi invoice dan status transaksi -->
          <div class="flex flex-wrap items-center justify-between pb-4 border-b border-[#D8D8D8] gap-3 text-xs">
            <div class="flex flex-wrap items-center gap-3">
              <span class="font-bold text-[#121212]">[GS] Game Store Game Store</span>
              <span class="text-[#888888]">|</span>
              <span class="font-mono text-[#666666]">{{ order.invoice_number }}</span>
              <span class="text-[#888888]">|</span>
              <span class="text-[#666666]">{{ formatDate(order.created_at) }}</span>
            </div>

            <span
              class="text-[10px] uppercase font-extrabold px-3 py-1"
              :class="getStatusBadgeClass(order.status)"
            >
              {{ getStatusLabel(order.status) }}
            </span>
          </div>

          <!-- Daftar game dalam transaksi -->
          <div class="divide-y divide-[#D8D8D8] text-xs">
            <div
              v-for="item in order.items"
              :key="item.id"
              class="py-3 flex items-center justify-between gap-4"
            >
              <div class="flex items-center gap-3 min-w-0">
                <div class="w-14 h-14 shrink-0 bg-[#F5F4EE] border border-[#121212] text-[#E60012] flex items-center justify-center text-2xl">
                  🎮
                </div>

                <div class="min-w-0">
                  <h4 class="font-bold text-[#121212] line-clamp-1">
                    {{ item.game_name }}
                  </h4>
                  <p class="text-[#666666] text-[10px] mt-1">
                    {{ item.quantity }} x {{ formatRupiah(item.game_price) }}
                  </p>
                </div>
              </div>

              <div class="text-right font-semibold text-[#121212] shrink-0">
                {{ formatRupiah(item.subtotal) }}
              </div>
            </div>
          </div>

          <!-- Informasi pembayaran dan tombol transaksi -->
          <div class="pt-4 border-t border-[#D8D8D8] flex flex-wrap items-center justify-between gap-4 text-xs">
            <div class="text-[#666666] text-[11px] space-y-2">
              <p>
                {{ t('gameOrders.paymentMethod') }}
              <strong class="text-[#121212]">{{ paymentLabel(order.payment_method) }}</strong>
              </p>

              <p v-if="order.status === 'pending'">
                {{ t('gameOrders.paymentDeadline') }}
                <strong class="text-[#121212]">{{ formatDate(order.payment_deadline) }}</strong>
              </p>

              <p v-if="order.payment_proof" class="text-[#E60012] font-semibold">
                {{ t('gameOrders.proofUploaded') }}
              </p>
            </div>

            <div class="flex flex-wrap items-center gap-3">
              <div class="flex items-baseline gap-2">
                <span class="text-[#666666]">{{ t('gameOrders.total') }}</span>
                <span class="text-lg font-extrabold text-[#E60012]">
                  {{ formatRupiah(order.total_amount) }}
                </span>
              </div>

              <label
                v-if="order.status === 'pending'"
                class="cursor-pointer bg-[#E60012] hover:bg-[#121212] text-white px-4 py-2.5 font-bold text-xs transition"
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

              <button
                @click="openDetail(order)"
                class="border border-[#121212] hover:bg-[#121212] hover:text-white text-[#121212] px-4 py-2.5 transition font-bold text-xs"
              >
                {{ t('gameOrders.details') }}
              </button>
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
      <div class="bg-white border-2 border-[#121212] max-w-xl w-full max-h-[90vh] overflow-y-auto p-6 shadow-[5px_5px_0_#E60012] space-y-5 text-xs">
        <!-- Header modal dan nomor invoice -->
        <div class="flex items-center justify-between pb-4 border-b border-[#D8D8D8]">
          <div>
            <h3 class="font-bold text-lg text-[#121212]">
              {{ t('gameOrders.modalTitle') }}
            </h3>
            <p class="font-mono text-[#666666] mt-1">
              {{ selectedOrder.invoice_number }}
            </p>
          </div>

          <button
            @click="selectedOrder = null"
            class="text-[#666666] hover:text-[#E60012] text-xl font-bold"
          >
            ✕
          </button>
        </div>

        <!-- Status pembayaran dalam modal -->
        <div class="bg-[#D8D8D8] p-4 border border-[#121212] flex justify-between items-center">
          <span class="font-bold text-[#121212]">{{ t('gameOrders.statusLabel') }}</span>
          <span
            class="uppercase font-bold px-3 py-1 text-[10px]"
            :class="getStatusBadgeClass(selectedOrder.status)"
          >
            {{ getStatusLabel(selectedOrder.status) }}
          </span>
        </div>

        <!-- Rincian item game yang dibeli -->
        <div>
          <h4 class="font-bold text-[#E60012] uppercase mb-3 tracking-wider">
            {{ t('gameOrders.purchasedGames') }}
          </h4>

          <div class="divide-y divide-[#D8D8D8] border border-[#D8D8D8]">
            <div
              v-for="item in selectedOrder.items"
              :key="item.id"
              class="p-3 flex justify-between items-center gap-3"
            >
              <div>
                <p class="font-bold text-[#121212]">{{ item.game_name }}</p>
                <p class="text-[10px] text-[#666666] mt-1">
                  {{ item.quantity }} x {{ formatRupiah(item.game_price) }}
                </p>
              </div>

              <span class="font-bold text-[#121212]">
                {{ formatRupiah(item.subtotal) }}
              </span>
            </div>
          </div>
        </div>

        <!-- Rincian metode pembayaran dan total -->
        <div class="pt-3 border-t border-[#D8D8D8] space-y-3 text-[#666666]">
          <div class="flex justify-between gap-3">
            <span>{{ t('gameOrders.paymentMethodLabel') }}</span>
              <strong class="text-[#121212]">{{ paymentLabel(selectedOrder.payment_method) }}</strong>
          </div>

          <div class="flex justify-between gap-3">
            <span>{{ t('gameOrders.transactionDate') }}</span>
            <span class="text-[#121212]">{{ formatDate(selectedOrder.created_at) }}</span>
          </div>

          <div
            v-if="selectedOrder.status === 'pending'"
            class="flex justify-between gap-3"
          >
            <span>{{ t('gameOrders.paymentDeadlineLabel') }}</span>
            <span class="text-[#121212]">{{ formatDate(selectedOrder.payment_deadline) }}</span>
          </div>

          <div class="flex justify-between items-center font-bold text-sm pt-3 border-t border-[#D8D8D8]">
            <span>{{ t('gameOrders.totalPayment') }}</span>
            <span class="text-[#E60012]">
              {{ formatRupiah(selectedOrder.total_amount) }}
            </span>
          </div>

          <p v-if="selectedOrder.notes" class="pt-2 text-[#666666]">
            {{ t('gameOrders.note') }} {{ selectedOrder.notes }}
          </p>
        </div>

        <!-- Informasi bukti pembayaran -->
        <div
          v-if="selectedOrder.payment_proof"
          class="text-[#E60012] font-semibold bg-[#F5F4EE] border border-[#121212] p-3"
        >
          {{ t('gameOrders.proofUploadedDetail') }}
        </div>

        <!-- Tombol penutup modal -->
        <div class="pt-4 border-t border-[#D8D8D8] flex justify-end">
          <button
            @click="selectedOrder = null"
            class="bg-[#121212] hover:bg-[#E60012] text-white px-5 py-2.5 font-bold transition"
          >
            {{ t('gameOrders.close') }}
          </button>
        </div>
      </div>
    </div>

    <TheFooter />
  </div>
</template>

<script setup lang="ts">
import { useAuthStore } from '~/stores/auth'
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
  { label: t('gameOrders.tabCancelled'), value: 'cancelled' }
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
    case 'pending': return t('gameOrders.tabPending')
    case 'paid': return t('gameOrders.tabPaid')
    case 'cancelled': return t('gameOrders.tabCancelled')
    default: return status
  }
}

// Menentukan warna badge berdasarkan status pembayaran.
const getStatusBadgeClass = (status: string) => {
  switch (status) {
    case 'pending':
      return 'bg-[#E5B52B] text-[#121212] border border-[#121212]'
    case 'paid':
      return 'bg-[#D8D8D8] text-[#121212] border border-[#121212]'
    case 'cancelled':
      return 'bg-[#E60012] text-white border border-[#121212]'
    default:
      return 'bg-[#F5F4EE] text-[#121212] border border-[#121212]'
  }
}

// Mengambil riwayat transaksi saat halaman selesai dimuat.
onMounted(() => {
  fetchOrders()
})
</script>
