<template>
  <div class="flex min-h-screen bg-gray-100">
    <AdminSidebar />

    <div class="flex-1 flex flex-col min-w-0">
      <header class="bg-white border-b border-gray-200 px-8 py-4 flex items-center justify-between">
        <div>
          <h2 class="text-xl font-bold text-gray-800">Manajemen Transaksi</h2>
          <p class="text-xs text-gray-500">Kelola dan perbarui status pesanan seluruh pelanggan</p>
        </div>
      </header>

      <main class="p-8 space-y-4">
        <!-- Filter & Search Toolbar -->
        <div class="bg-white p-4 rounded-xl border border-gray-200 shadow-sm flex flex-wrap items-center justify-between gap-4 text-xs">
          <div class="flex items-center gap-3 flex-1 max-w-md">
            <input
              v-model="searchQuery"
              @input="fetchTransactions"
              type="text"
              placeholder="Cari berdasarkan No. Invoice atau Nama Pelanggan..."
              class="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:border-[#233a95]"
            />
          </div>

          <div class="flex items-center gap-2">
            <span class="text-gray-500 font-medium">Filter Status:</span>
            <select
              v-model="selectedStatus"
              @change="fetchTransactions"
              class="px-3 py-2 border border-gray-300 rounded-lg bg-white focus:outline-none focus:border-[#233a95]"
            >
              <option value="all">Semua Status</option>
              <option value="pending">Menunggu Pembayaran (pending)</option>
              <option value="processing">Sedang Dikemas (processing)</option>
              <option value="shipped">Sedang Dikirim (shipped)</option>
              <option value="completed">Selesai (completed)</option>
              <option value="cancelled">Dibatalkan (cancelled)</option>
            </select>
          </div>
        </div>

        <!-- Tabel Transaksi -->
        <div class="bg-white rounded-xl border border-gray-200 shadow-sm overflow-hidden">
          <div class="overflow-x-auto text-xs">
            <table class="w-full text-left">
              <thead class="bg-gray-50 text-gray-500 font-semibold border-b border-gray-200">
                <tr>
                  <th class="p-4">No. Invoice</th>
                  <th class="p-4">Pelanggan</th>
                  <th class="p-4">Alamat Pengiriman</th>
                  <th class="p-4">Metode Bayar</th>
                  <th class="p-4">Total Belanja</th>
                  <th class="p-4">Status</th>
                  <th class="p-4 text-right">Aksi</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-gray-100 text-gray-700">
                <tr v-for="t in transactions" :key="t.id" class="hover:bg-gray-50">
                  <td class="p-4 font-mono font-bold text-gray-900">{{ t.invoice_number }}</td>
                  <td class="p-4">
                    <div class="font-bold text-gray-900">{{ t.customer_name }}</div>
                    <div class="text-[11px] text-gray-400">{{ t.customer_phone }}</div>
                  </td>
                  <td class="p-4 max-w-xs truncate" :title="t.shipping_address">
                    {{ t.shipping_address }}
                  </td>
                  <td class="p-4">
                    <span class="font-medium text-gray-800">{{ t.payment_method }}</span>
                    <div class="text-[10px] text-gray-400">{{ t.shipping_method }}</div>
                  </td>
                  <td class="p-4 font-bold text-[#233a95]">{{ formatRupiah(t.grand_total) }}</td>
                  <td class="p-4">
                    <span class="px-2.5 py-1 rounded-full text-[10px] font-bold uppercase" :class="getStatusBadgeClass(t.status)">
                      {{ t.status }}
                    </span>
                  </td>
                  <td class="p-4 text-right space-x-2">
                    <button
                      @click="openDetail(t)"
                      class="px-2.5 py-1 bg-gray-100 hover:bg-gray-200 text-gray-700 rounded font-medium transition"
                    >
                      Detail
                    </button>
                    <button
                      @click="openStatusModal(t)"
                      class="px-2.5 py-1 bg-[#233a95] hover:bg-[#1a2b6b] text-white rounded font-medium transition shadow-xs"
                    >
                      Ubah Status
                    </button>
                  </td>
                </tr>

                <tr v-if="transactions.length === 0">
                  <td colspan="7" class="p-12 text-center text-gray-400">
                    Tidak ada transaksi yang cocok dengan filter.
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </main>
    </div>

    <!-- Modal Ubah Status Transaksi -->
    <div
      v-if="statusModalOpen"
      class="fixed inset-0 bg-black/60 z-50 flex items-center justify-center p-4 backdrop-blur-xs"
      @click.self="statusModalOpen = false"
    >
      <div class="bg-white rounded-xl max-w-md w-full p-6 shadow-2xl space-y-4 text-xs">
        <h3 class="font-bold text-base text-gray-900 pb-2 border-b border-gray-100">
          Ubah Status Pesanan
        </h3>
        <p class="text-gray-500">
          Ubah status transaksi untuk Invoice: <strong class="text-gray-800 font-mono">{{ activeTransaction?.invoice_number }}</strong>
        </p>

        <div>
          <label class="block font-semibold text-gray-700 mb-2">Pilih Status Baru:</label>
          <select
            v-model="newStatus"
            class="w-full px-3 py-2 border border-gray-300 rounded-lg text-sm bg-white focus:outline-none focus:border-[#233a95]"
          >
            <option value="pending">Menunggu Pembayaran (pending)</option>
            <option value="processing">Sedang Dikemas (processing)</option>
            <option value="shipped">Sedang Dikirim (shipped)</option>
            <option value="completed">Pesanan Selesai (completed)</option>
            <option value="cancelled">Batalkan Pesanan (cancelled)</option>
          </select>
        </div>

        <div class="pt-4 border-t flex justify-end gap-2">
          <button
            @click="statusModalOpen = false"
            class="px-4 py-2 border rounded-lg hover:bg-gray-100 transition font-medium"
          >
            Batal
          </button>
          <button
            @click="saveStatus"
            class="px-5 py-2 bg-[#233a95] hover:bg-[#1a2b6b] text-white rounded-lg font-bold transition shadow-sm"
          >
            Simpan Perubahan
          </button>
        </div>
      </div>
    </div>

    <!-- Modal Detail Transaksi -->
    <div
      v-if="detailModalOpen && activeTransaction"
      class="fixed inset-0 bg-black/60 z-50 flex items-center justify-center p-4 backdrop-blur-xs"
      @click.self="detailModalOpen = false"
    >
      <div class="bg-white rounded-xl max-w-xl w-full max-h-[90vh] overflow-y-auto p-6 shadow-2xl space-y-4 text-xs">
        <div class="flex items-center justify-between pb-3 border-b">
          <div>
            <h3 class="font-bold text-base text-gray-900">Detail Lengkap Transaksi</h3>
            <span class="font-mono text-gray-500 font-semibold">{{ activeTransaction.invoice_number }}</span>
          </div>
          <button @click="detailModalOpen = false" class="text-gray-400 hover:text-gray-600 font-bold text-lg">✕</button>
        </div>

        <div class="space-y-3">
          <div class="p-3 bg-gray-50 rounded-lg border border-gray-200 text-gray-700 leading-relaxed">
            <p class="font-bold text-gray-900">{{ activeTransaction.customer_name }} ({{ activeTransaction.customer_phone }})</p>
            <p>{{ activeTransaction.shipping_address }}</p>
            <p v-if="activeTransaction.notes" class="mt-1 text-gray-500 italic">Catatan: "{{ activeTransaction.notes }}"</p>
          </div>

          <div>
            <h4 class="font-bold text-gray-700 uppercase mb-2">Item Produk</h4>
            <div class="divide-y border rounded-lg">
              <div v-for="item in activeTransaction.items" :key="item.id" class="p-3 flex justify-between items-center">
                <div>
                  <p class="font-medium text-gray-800">{{ item.product_name }}</p>
                  <p class="text-[10px] text-gray-400">{{ item.quantity }} x {{ formatRupiah(item.product_price) }}</p>
                </div>
                <span class="font-bold text-gray-800">{{ formatRupiah(item.subtotal) }}</span>
              </div>
            </div>
          </div>

          <div class="space-y-1 pt-2 border-t text-gray-600">
            <div class="flex justify-between">
              <span>Total Produk:</span>
              <span>{{ formatRupiah(activeTransaction.total_product_price) }}</span>
            </div>
            <div class="flex justify-between">
              <span>Ongkos Kirim ({{ activeTransaction.shipping_method }}):</span>
              <span>{{ formatRupiah(activeTransaction.shipping_cost) }}</span>
            </div>
            <div class="flex justify-between text-sm font-bold text-gray-900 pt-2 border-t">
              <span>Grand Total:</span>
              <span class="text-[#233a95]">{{ formatRupiah(activeTransaction.grand_total) }}</span>
            </div>
          </div>
        </div>

        <div class="pt-3 border-t flex justify-end">
          <button
            @click="detailModalOpen = false"
            class="px-5 py-2 bg-gray-800 hover:bg-gray-700 text-white rounded-lg font-semibold"
          >
            Tutup
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useAuthStore } from '~/stores/auth'
import { useFormat } from '~/composables/useFormat'

const authStore = useAuthStore()
const { apiFetch } = useApi()
const { formatRupiah } = useFormat()
const toast = useToast()

const transactions = ref<any[]>([])
const searchQuery = ref('')
const selectedStatus = ref('all')

const statusModalOpen = ref(false)
const detailModalOpen = ref(false)
const activeTransaction = ref<any>(null)
const newStatus = ref('pending')

const getStatusBadgeClass = (status: string) => {
  switch (status) {
    case 'pending': return 'bg-amber-100 text-amber-800'
    case 'processing': return 'bg-blue-100 text-blue-800'
    case 'shipped': return 'bg-purple-100 text-purple-800'
    case 'completed': return 'bg-emerald-100 text-emerald-800'
    case 'cancelled': return 'bg-rose-100 text-rose-800'
    default: return 'bg-gray-100 text-gray-800'
  }
}

const fetchTransactions = async () => {
  try {
    const params = new URLSearchParams()
    if (selectedStatus.value !== 'all') params.append('status', selectedStatus.value)
    if (searchQuery.value) params.append('q', searchQuery.value)

    const res: any = await apiFetch(`/admin/transactions?${params.toString()}`)
    transactions.value = res.data || []
  } catch (err) {
    console.error('Error transactions:', err)
  }
}

const openStatusModal = (t: any) => {
  activeTransaction.value = t
  newStatus.value = t.status
  statusModalOpen.value = true
}

const openDetail = (t: any) => {
  activeTransaction.value = t
  detailModalOpen.value = true
}

const saveStatus = async () => {
  if (!activeTransaction.value) return
  try {
    await apiFetch(`/admin/transactions/${activeTransaction.value.id}/status`, {
      method: 'PUT',
      body: { status: newStatus.value }
    })
    statusModalOpen.value = false
    await fetchTransactions()
    toast.success('Status transaksi berhasil diperbarui!', 'Status Transaksi')
  } catch (err: any) {
    toast.error(err.data?.error || 'Gagal mengubah status transaksi', 'Gagal')
  }
}

onMounted(() => {
  if (!authStore.isAuthenticated || !authStore.isAdmin) {
    navigateTo('/login')
    return
  }
  fetchTransactions()
})
</script>
