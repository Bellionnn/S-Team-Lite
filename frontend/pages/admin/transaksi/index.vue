<template>
  <div class="admin-page">
    <AdminSidebar />

    <div class="admin-main">
      <header class="page-header">
        <div>
          <div class="breadcrumb">{{ t('admin.controlPanel') }}</div>
          <h1>{{ t('dashboard.orders') }}</h1>
          <p>{{ t('transactions.description') }}</p>
        </div>
        <ComicButton variant="primary" @click="fetchTransactions">
          {{ t('adminOrders.refresh') }}
        </ComicButton>
      </header>

      <main class="page-content">
        <section class="stats-grid">
          <div class="stat-card">
            <div class="stat-icon">▤</div>
            <div>
            <span class="stat-label">{{ t('transactions.loaded') }}</span>
              <strong>{{ transactions.length }}</strong>
            </div>
          </div>

          <div class="stat-card">
            <div class="stat-icon pending-icon">◷</div>
            <div>
            <span class="stat-label">{{ t('adminOrders.pendingPayment') }}</span>
              <strong>{{ countByStatus('pending') }}</strong>
            </div>
          </div>

          <div class="stat-card">
            <div class="stat-icon completed-icon">✓</div>
            <div>
            <span class="stat-label">{{ t('transactions.completed') }}</span>
              <strong>{{ countByStatus('paid') }}</strong>
            </div>
          </div>
        </section>

        <section class="content-panel">
          <div class="panel-heading">
            <div>
            <h2>{{ t('transactions.overview') }}</h2>
            <p>{{ t('transactions.hint') }}</p>
            </div>
            <span class="result-count">{{ (transactions.length === 1 ? t('transactions.loadedOne') : t('transactions.loadedCount')).replace('{count}', String(transactions.length)) }}</span>
          </div>

          <div class="toolbar">
            <div class="search-box">
              <span class="search-icon">⌕</span>
              <input
                v-model="searchQuery"
                @input="fetchTransactions"
                type="text"
              :placeholder="t('transactions.search')"
              />
            </div>

            <div class="filter-box">
            <label for="status-filter">{{ t('orders.statusLabel').replace(/:$/, '').toUpperCase() }}</label>
              <select
                id="status-filter"
                v-model="selectedStatus"
                @change="fetchTransactions"
              >
              <option value="all">{{ t('adminOrders.allStatuses') }}</option>
              <option value="pending">{{ t('adminOrders.pendingPayment') }}</option>
              <option value="paid">{{ t('gameOrders.tabPaid') }}</option>
              <option value="cancelled">{{ t('gameOrders.tabCancelled') }}</option>
              </select>
            </div>
          </div>

          <div class="table-wrapper">
            <table>
              <thead>
                <tr>
                <th>{{ t('gameCheckout.invoice') }}</th>
                <th>{{ t('admin.customer') }}</th>
                <th>{{ t('register.address') }}</th>
                <th>{{ t('transactions.paymentShipping') }}</th>
                <th>Bukti Pembayaran</th>
                <th>{{ t('orders.totalPayment').replace(/:$/, '') }}</th>
                <th>{{ t('gameCheckout.status') }}</th>
                <th class="action-column">{{ t('common.actions') }}</th>
                </tr>
              </thead>

              <tbody>
              <tr v-for="transaction in transactions" :key="transaction.id">
                  <td>
                  <div class="invoice-number">{{ transaction.invoice_number }}</div>
                  <div class="order-id">{{ t('transactions.order') }} #{{ transaction.id }}</div>
                  </td>

                  <td>
                  <div class="customer-name">{{ transaction.customer_name }}</div>
                  <div class="customer-phone">{{ transaction.customer_email }}</div>
                  </td>

                  <td>
                  <div class="address-cell" :title="transaction.shipping_address">
                    {{ t('transactions.digitalOrder') }}
                    </div>
                  </td>

                  <td>
                  <div class="payment-name">{{ paymentLabel(transaction.payment_method) }}</div>
                  <div class="shipping-name">{{ t('digitalGame') }}</div>
                  </td>
                  <td>
                    <ComicButton
                      v-if="transaction.payment_proof"
                      variant="cream"
                      size="sm"
                      @click="openPaymentProof(transaction)"
                    >
                      Lihat Bukti
                    </ComicButton>
                    <span v-else class="muted">Belum tersedia</span>
                  </td>

                  <td>
                  <div class="total-amount">{{ formatRupiah(transaction.grand_total) }}</div>
                  </td>

                  <td>
                  <span :class="['status-pill', getStatusBadgeClass(transaction.status)]">
                      <span class="status-dot"></span>
                    {{ statusLabel(transaction.status) }}
                    </span>
                  </td>

                  <td>
                    <div class="action-buttons">
                    <ComicButton variant="cream" size="sm" @click="openDetail(transaction)">
                      {{ t('gameOrders.details') }}
                      </ComicButton>
                    <ComicButton variant="primary" size="sm" @click="openStatusModal(transaction)">
                      {{ t('adminOrders.update') }}
                      </ComicButton>
                    </div>
                  </td>
                </tr>

                <tr v-if="loading || failed"><td colspan="8" class="empty-state">{{ t(loading ? 'genres.loading' : 'common.loadFailed') }}</td></tr>
                <tr v-else-if="transactions.length === 0">
                  <td colspan="8" class="empty-state">
                    <div class="empty-icon">▤</div>
                    <strong>{{ t('transactions.empty') }}</strong>
                    <p>{{ t('transactions.emptyHint') }}</p>
                    <ComicButton variant="cream" size="sm" @click="searchQuery = ''; selectedStatus = 'all'; fetchTransactions()">
                      {{ t('catalog.clearFilters') }}
                    </ComicButton>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>

          <div class="table-footer">
          {{ (transactions.length === 1 ? t('transactions.showingOne') : t('transactions.showing')).replace('{count}', String(transactions.length)) }}
          </div>
        </section>
      </main>
    </div>

    <!-- Update Status Modal -->
    <div
      v-if="statusModalOpen"
      class="modal-overlay"
      @click.self="statusModalOpen = false"
    >
      <div class="modal-card status-modal">
        <div class="modal-header">
          <div>
            <span class="modal-eyebrow">{{ t('dashboard.orders').toUpperCase() }}</span>
            <h2>{{ t('transactions.updateTitle') }}</h2>
            <p>{{ t('transactions.updateHint') }}</p>
          </div>
          <button class="close-button" type="button" :aria-label="t('orders.close')" @click="statusModalOpen = false">×</button>
        </div>

        <div class="modal-body">
          <div class="invoice-highlight">
          <span>{{ t('transactions.invoiceNumber') }}</span>
            <strong>{{ activeTransaction?.invoice_number }}</strong>
          </div>

          <div class="form-group">
            <label for="new-status">{{ t('transactions.newStatus') }}</label>
            <select id="new-status" v-model="newStatus">
              <option value="pending">{{ t('adminOrders.pendingPayment') }}</option>
              <option value="paid">{{ t('gameOrders.tabPaid') }}</option>
              <option value="cancelled">{{ t('gameOrders.tabCancelled') }}</option>
            </select>
          </div>
        </div>

        <div class="modal-footer">
          <ComicButton variant="cream" @click="statusModalOpen = false">
              {{ t('profile.cancel') }}
          </ComicButton>
          <ComicButton variant="primary" @click="saveStatus">
              {{ t('genres.save') }}
          </ComicButton>
        </div>
      </div>
    </div>

    <!-- Transaction Details Modal -->
    <div
      v-if="detailModalOpen && activeTransaction"
      class="modal-overlay"
      @click.self="detailModalOpen = false"
    >
      <div class="modal-card detail-modal">
        <div class="modal-header">
          <div>
            <span class="modal-eyebrow">{{ t('transactions.info') }}</span>
            <h2>{{ t('orders.details') }}</h2>
            <p class="modal-invoice">{{ activeTransaction.invoice_number }}</p>
          </div>
          <button class="close-button" type="button" :aria-label="t('orders.close')" @click="detailModalOpen = false">×</button>
        </div>

        <div class="modal-body detail-body">
          <section class="detail-section">
            <h3>{{ t('transactions.customerInfo') }}</h3>
            <div class="customer-panel">
              <strong>{{ activeTransaction.customer_name }}</strong>
              <span>{{ activeTransaction.customer_email }}</span>
              <p>{{ t('transactions.noShipping') }}</p>
              <p v-if="activeTransaction.notes" class="customer-notes">
                {{ t('gameOrders.note') }} {{ activeTransaction.notes }}
              </p>
            </div>
          </section>

          <section class="detail-section">
            <h3>{{ t('orders.purchasedItems') }}</h3>
            <div class="items-list">
              <div
                v-for="item in activeTransaction.items"
                :key="item.id"
                class="item-row"
              >
                <div>
                  <strong>{{ item.product_name }}</strong>
                  <span>{{ item.quantity }} × {{ formatRupiah(item.product_price) }}</span>
                </div>
                <strong class="item-subtotal">{{ formatRupiah(item.subtotal) }}</strong>
              </div>

              <div v-if="!activeTransaction.items?.length" class="no-items">
                {{ t('transactions.noItems') }}
              </div>
            </div>
          </section>

          <section class="detail-section totals-section">
            <div class="total-row">
              <span>{{ t('transactions.gameTotal') }}</span>
              <strong>{{ formatRupiah(activeTransaction.total_amount) }}</strong>
            </div>
            <div class="total-row">
              <span>{{ t('transactions.delivery') }}</span>
              <strong>{{ formatRupiah(activeTransaction.shipping_cost) }}</strong>
            </div>
            <div class="total-row grand-total-row">
              <span>{{ t('transactions.grandTotal') }}</span>
              <strong>{{ formatRupiah(activeTransaction.total_amount) }}</strong>
            </div>
          </section>

          <section class="detail-section payment-detail">
            <div>
              <span>{{ t('gameCheckout.paymentMethodLabel') }}</span>
              <strong>{{ paymentLabel(activeTransaction.payment_method) }}</strong>
            </div>
            <div>
              <span>{{ t('transactions.shippingMethod') }}</span>
              <strong>{{ t('digitalGame') }}</strong>
            </div>
            <div>
              <span>{{ t('transactions.currentStatus') }}</span>
              <span :class="['status-pill', getStatusBadgeClass(activeTransaction.status)]">
                <span class="status-dot"></span>
                {{ statusLabel(activeTransaction.status) }}
              </span>
            </div>
          </section>
        </div>

        <div class="modal-footer">
          <ComicButton variant="cream" @click="detailModalOpen = false">
            {{ t('orders.close') }}
          </ComicButton>
          <ComicButton variant="primary" @click="detailModalOpen = false; openStatusModal(activeTransaction)">
            {{ t('transactions.update') }}
          </ComicButton>
        </div>
      </div>
    </div>
  </div>
    <div v-if="proofDialogOpen" class="modal-overlay" @click.self="closePaymentProof">
      <div class="modal-card">
        <div class="modal-header">
          <div>
            <h2>Bukti Pembayaran</h2>
            <p class="modal-invoice">{{ proofMeta?.invoice_number || '' }}</p>
          </div>
          <button class="close-button" type="button" aria-label="Tutup" @click="closePaymentProof">×</button>
        </div>
        <div class="modal-body">
          <p v-if="proofLoading">Memuat bukti pembayaran...</p>
          <p v-else-if="proofError" class="error-message">{{ proofError }}</p>
          <img v-else-if="proofImageUrl" :src="proofImageUrl" alt="Bukti pembayaran pelanggan" style="display:block;max-width:100%;max-height:65vh;margin:auto;object-fit:contain" />
          <div v-if="proofMeta" class="proof-metadata">
            <p><strong>Nama file:</strong> {{ proofMeta.filename }}</p>
            <p><strong>Metode:</strong> {{ paymentLabel(proofMeta.payment_method) }}</p>
            <p><strong>Status:</strong> {{ statusLabel(proofMeta.status) }}</p>
          </div>
        </div>
        <div class="modal-footer">
          <ComicButton variant="cream" @click="closePaymentProof">
            {{ t('orders.close') }}
          </ComicButton>
        </div>
      </div>
    </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useAuthStore } from '~/stores/auth'
import { useFormat } from '~/composables/useFormat'
import ComicButton from '~/components/comic/ComicButton.vue'

const authStore = useAuthStore()
const { apiFetch } = useApi()
const { formatRupiah } = useFormat()
const toast = useToast()
const { t } = useLanguage()

const statusLabel = (status: string) => {
  switch (status) {
    case 'pending': return t('adminOrders.pendingPayment')
    case 'processing': return t('orders.tabProcessing')
    case 'shipped': return t('orders.tabShipped')
    case 'completed': return t('orders.tabCompleted')
    case 'paid': return t('gameOrders.tabPaid')
    case 'cancelled': return t('gameOrders.tabCancelled')
    default: return status
  }
}

const paymentLabel = (method: string) => {
  switch (method) {
    case 'transfer_bank': return t('gameCheckout.bankTransfer')
    case 'e_wallet': return t('gameCheckout.ewallet')
    case 'qris': return t('gameCheckout.qris')
    case 'Bank Transfer / Virtual Account (BCA)': return t('checkout.paymentBankLabel')
    case 'Credit / Debit Card (VISA / MasterCard)': return t('checkout.paymentCardLabel')
    case 'E-Wallet / QRIS Instant Pay': return t('checkout.paymentEwalletLabel')
    case 'Cash on Delivery (COD)': return t('checkout.paymentCodLabel')
    default: return method
  }
}

const transactions = ref<any[]>([])
const searchQuery = ref('')
const selectedStatus = ref('all')

const statusModalOpen = ref(false)
const detailModalOpen = ref(false)
const activeTransaction = ref<any>(null)
const newStatus = ref('pending')
const proofDialogOpen = ref(false)
const proofMeta = ref<any>(null)
const proofImageUrl = ref('')
const proofLoading = ref(false)
const proofError = ref('')

const closePaymentProof = () => {
  proofDialogOpen.value = false
  if (proofImageUrl.value) URL.revokeObjectURL(proofImageUrl.value)
  proofImageUrl.value = ''
  proofMeta.value = null
  proofError.value = ''
}


const countByStatus = (status: string) =>
  transactions.value.filter(transaction => transaction.status === status).length

const getStatusBadgeClass = (status: string) => {
  switch (status) {
    case 'pending': return 'status-pending'
    case 'processing': return 'status-processing'
    case 'shipped': return 'status-shipped'
    case 'completed': return 'status-completed'
    case 'paid': return 'status-completed'
    case 'cancelled': return 'status-cancelled'
    default: return 'status-default'
  }
}

const loading = ref(true)
const failed = ref(false)
let requestId = 0
const fetchTransactions = async () => {
  const current = ++requestId
  loading.value = true
  failed.value = false
  try {
    const params = new URLSearchParams()
    if (selectedStatus.value !== 'all') params.append('status', selectedStatus.value)
    if (searchQuery.value) params.append('q', searchQuery.value)

    const res: any = await apiFetch(`/admin/transactions?${params.toString()}`)
    if (current === requestId) transactions.value = res.data || []
  } catch (err) {
    if (current === requestId) failed.value = true
  } finally {
    if (current === requestId) loading.value = false
  }
}

const openStatusModal = (transaction: any) => {
  activeTransaction.value = transaction
  newStatus.value = transaction.status
  statusModalOpen.value = true
}

const openDetail = (transaction: any) => {
  activeTransaction.value = transaction
  detailModalOpen.value = true
}

const openPaymentProof = async (transaction: any) => {
  closePaymentProof()
  proofDialogOpen.value = true
  proofLoading.value = true

  try {
    const id = transaction.id
    const meta: any = await apiFetch(`/admin/game-orders/${id}/payment-proof/meta`)
    const blob = await apiFetch<Blob>(`/admin/game-orders/${id}/payment-proof`, {
      responseType: 'blob'
    })

    if (!(blob instanceof Blob) || blob.size === 0) {
      throw new Error('File bukti pembayaran kosong atau tidak valid.')
    }

    proofMeta.value = meta.data
    proofImageUrl.value = URL.createObjectURL(blob)
  } catch (err: any) {
    proofError.value = err.data?.message || err.message || 'Gagal memuat bukti pembayaran.'
  } finally {
    proofLoading.value = false
  }
}
const saveStatus = async () => {
  if (!activeTransaction.value) return

  try {
    await apiFetch(`/admin/game-orders/${activeTransaction.value.id}/status`, {
      method: 'PUT',
      body: { status: newStatus.value }
    })
    statusModalOpen.value = false
    await fetchTransactions()
    toast.success(t('transactions.updated'), t('adminOrders.status'))
  } catch (err: any) {
    toast.error(err.data?.message || err.data?.error || t('transactions.updateError'), t('common.error'))
  }
}

onMounted(() => {
  if (!authStore.isAuthenticated || !authStore.isAdmin) {
    navigateTo('/admin/login')
    return
  }
  fetchTransactions()
})
</script>

<style scoped>
.admin-page {
  --gs-admin-accent-text: var(--gs-color-accent);
  display: flex;
  min-height: 100vh;
  background-color: var(--gs-color-background);
  background-image: radial-gradient(rgba(42, 43, 46, 0.06) 1.1px, transparent 1.5px);
  background-size: 11px 11px;
  color: var(--gs-color-text);
  font-family: Arial, Helvetica, sans-serif;
}

.admin-main {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
}

.page-header {
  min-height: 100px;
  padding: 22px 36px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 24px;
  background: var(--gs-color-surface-raised);
  border-bottom: 4px solid var(--gs-color-secondary);
  box-shadow: 0 5px 0 var(--gs-color-accent);
}

.breadcrumb {
  margin-bottom: 0;
  color: var(--gs-admin-accent-text) !important;
  font-size: 10px !important;
  font-weight: 800 !important;
  letter-spacing: 1.7px !important;
  font-family: Arial, Helvetica, sans-serif !important;
}

.page-header h1 {
  margin-top: 5px;
  color: var(--gs-color-text) !important;
  font-family: Impact, "Arial Black", sans-serif !important;
  font-size: 23px !important;
  font-weight: normal !important;
  letter-spacing: normal !important;
  line-height: normal !important;
}

.page-header p {
  margin-top: 3px;
  color: var(--gs-color-text-muted);
  font-size: 12px;
}
.refresh-orders-button {
  border-radius: 2px;
  box-shadow: 3px 3px 0 var(--gs-color-text);
  transition: transform 0.18s ease, box-shadow 0.18s ease, background-color 0.2s ease, color 0.2s ease;
}

.refresh-orders-button:hover {
  filter: brightness(0.98);
  transform: translateY(-3px);
  box-shadow: 3px 4px 0 var(--gs-color-text);
}

.refresh-orders-button:active:not(:disabled) {
  animation: game-button-impact 0.22s ease;
}

@keyframes game-button-impact {
  0%, 100% { transform: translateY(-3px) translateX(0); }
  25% { transform: translateY(-3px) translateX(-2px); }
  50% { transform: translateY(-3px) translateX(2px); }
  75% { transform: translateY(-3px) translateX(-1px); }
}

.page-content {
  max-width: 1600px;
  width: 100%;
  margin: 0 auto;
  padding: 30px 36px;
}

.primary-button {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: 10px 16px;
  border: 1px solid var(--gs-color-border);
  border-radius: 2px;
  background: var(--gs-color-accent);
  color: var(--gs-color-text-on-accent);
  font-size: 11px;
  font-weight: 750;
  cursor: pointer;
  transition: background .2s, color .2s;
}

.primary-button:hover {
  background: var(--gs-color-primary); transform: translateY(-1px);
  color: var(--gs-color-text-on-accent);
}

.secondary-button {
  padding: 9px 14px;
  border: 1px solid var(--gs-color-border);
  border-radius: 2px;
  background: var(--gs-color-surface-muted);
  color: var(--gs-color-text);
  font-size: 11px;
  font-weight: 650;
  cursor: pointer;
  transition: background .2s, color .2s;
}

.secondary-button:hover {
  background: var(--gs-color-primary); transform: translateY(-1px);
  color: var(--gs-color-text-on-accent);
}

.stats-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 16px;
  margin-bottom: 24px;
}

.stat-card {
  min-width: 0;
  display: flex;
  align-items: center;
  gap: 15px;
  min-height: 94px;
  padding: 20px;
  border: 1.5px solid var(--gs-color-border);
  background: var(--gs-color-surface-raised);
  box-shadow: 6px 6px 0 rgba(42, 43, 46, 0.18);
}

.stat-icon {
  width: 38px;
  height: 38px;
  display: grid;
  place-items: center;
  flex-shrink: 0;
  border: 1px solid var(--gs-color-border);
  border-radius: 0;
  background: var(--gs-color-surface-muted);
  color: var(--gs-color-secondary);
  font-size: 21px;
}

.pending-icon {
  background: var(--gs-color-surface-muted);
  color: var(--gs-color-text);
}

.completed-icon {
  background: var(--gs-color-accent);
  color: var(--gs-color-text-on-accent);
}

.stat-label {
  display: block;
  margin-bottom: 5px;
  color: var(--gs-color-text-muted);
  font-size: 10px;
  font-weight: 800;
  letter-spacing: .9px;
}

.stat-card strong {
  color: var(--gs-color-text);
  font-family: Impact, "Arial Black", sans-serif;
  font-size: 25px;
  font-weight: normal;
}
.content-panel {
  overflow: hidden;
  background: var(--gs-color-surface-raised);
  border: 1px solid var(--gs-color-border);
  border-radius: 2px;
  box-shadow: 6px 6px 0 rgba(42, 43, 46, 0.18);
}

.panel-heading {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 15px;
  padding: 21px 23px;
  border-bottom: 1px solid var(--gs-color-border);
}

.panel-heading h2 {
  margin: 0;
  color: var(--gs-color-text);
  font-size: 15px;
  font-weight: 800;
}

.panel-heading p {
  margin: 6px 0 0;
  color: var(--gs-color-text-muted);
  font-size: 11px;
}

.result-count {
  color: var(--gs-color-text-muted);
  font-size: 10px;
  white-space: nowrap;
}

.toolbar {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 18px;
  padding: 17px 22px;
  background: var(--gs-color-surface-muted);
  border-bottom: 1px solid var(--gs-color-border);
}

.search-box {
  display: flex;
  align-items: center;
  gap: 10px;
  flex: 1;
  max-width: 440px;
  min-height: 39px;
  padding: 0 12px;
  border: 1px solid var(--gs-color-border);
  border-radius: 2px;
  background: var(--gs-color-surface-raised);
}

.search-box:focus-within {
  border-color: var(--gs-color-focus);
  box-shadow: 0 0 0 2px rgba(15, 61, 46, 0.35);
}

.search-icon {
  color: var(--gs-color-secondary);
  font-size: 21px;
}

.search-box input {
  width: 100%;
  border: 0;
  outline: 0;
  background: transparent;
  color: var(--gs-color-text);
  font-size: 11px;
}

.search-box input::placeholder {
  color: var(--gs-color-text-muted);
}

.filter-box {
  display: flex;
  flex-direction: column;
  gap: 6px;
  min-width: 190px;
}

.filter-box label {
  color: var(--gs-color-text-muted);
  font-size: 9px;
  font-weight: 800;
  letter-spacing: .7px;
}

.filter-box select {
  min-height: 39px;
  padding: 8px 11px;
  border: 1px solid var(--gs-color-border);
  border-radius: 2px;
  outline: 0;
  background: var(--gs-color-surface-raised);
  color: var(--gs-color-text);
  font-size: 11px;
}

.filter-box select:focus {
  border-color: var(--gs-color-focus);
  box-shadow: 0 0 0 2px rgba(15, 61, 46, 0.35);
}

.table-wrapper {
  width: 100%;
  overflow-x: auto;
}

table {
  width: 100%;
  border-collapse: collapse;
  text-align: left;
  font-size: 11px;
}

thead {
  background: var(--gs-color-surface-muted);
  box-shadow: inset 0 -3px 0 var(--gs-color-accent);
}

th {
  padding: 14px 15px;
  color: var(--gs-color-text);
  font-size: 9px;
  font-weight: 800;
  letter-spacing: .6px;
  text-transform: uppercase;
  white-space: nowrap;
}

td {
  padding: 15px;
  border-top: 1px solid var(--gs-color-border);
  color: var(--gs-color-text);
  vertical-align: middle;
}

tbody tr {
  transition: background .15s;
}

tbody tr:hover {
  background: var(--gs-color-surface-muted);
}

.invoice-number {
  color: var(--gs-admin-accent-text);
  font-family: monospace;
  font-size: 11px;
  font-weight: 800;
  white-space: nowrap;
}

.order-id {
  margin-top: 5px;
  color: var(--gs-color-text-muted);
  font-size: 9px;
}

.customer-name {
  color: var(--gs-color-text);
  font-weight: 800;
}

.customer-phone,
.shipping-name {
  margin-top: 5px;
  color: var(--gs-color-text-muted);
  font-size: 10px;
}

.address-cell {
  max-width: 180px;
  overflow: hidden;
  color: var(--gs-color-text-muted);
  text-overflow: ellipsis;
  white-space: nowrap;
}

.payment-name {
  color: var(--gs-color-text);
  font-weight: 700;
}

.total-amount {
  color: var(--gs-admin-accent-text);
  font-weight: 800;
  white-space: nowrap;
}

.status-pill {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  padding: 5px 8px;
  border: 1px solid currentColor;
  border-radius: 2px;
  font-size: 9px;
  font-weight: 800;
  text-transform: uppercase;
  white-space: nowrap;
}

.status-dot {
  width: 6px;
  height: 6px;
  flex-shrink: 0;
  border-radius: 50%;
  background: currentColor;
}

.status-pending {
  background: color-mix(in srgb, var(--gs-color-warning) 18%, var(--gs-color-surface-raised));
  color: var(--gs-color-text);
}

.status-processing {
  background: color-mix(in srgb, var(--gs-color-primary) 12%, var(--gs-color-surface-raised));
  color: var(--gs-color-primary);
}

.status-shipped {
  background: var(--gs-color-secondary);
  color: var(--gs-color-primary);
}

.status-completed {
  background: var(--gs-color-primary);
  color: var(--gs-color-text-on-accent);
}

.status-cancelled {
  background: var(--gs-color-surface-muted);
  color: var(--gs-color-danger);
}

.status-default {
  background: var(--gs-color-surface-muted);
  color: var(--gs-color-text);
}

.action-column {
  text-align: right;
}

.action-buttons {
  display: flex;
  justify-content: flex-end;
  gap: 6px;
}

.detail-button,
.status-button {
  padding: 7px 9px;
  border: 1px solid var(--gs-color-border);
  border-radius: 2px;
  font-size: 10px;
  font-weight: 700;
  cursor: pointer;
  white-space: nowrap;
  transition: background .2s, color .2s;
}

.detail-button {
  background: var(--gs-color-surface-muted);
  color: var(--gs-color-text);
}

.detail-button:hover {
  background: var(--gs-color-primary); transform: translateY(-1px);
  color: var(--gs-color-text-on-accent);
}

.status-button {
  background: var(--gs-color-accent);
  color: var(--gs-color-text-on-accent);
}

.status-button:hover {
  background: var(--gs-color-accent-hover); transform: translateY(-1px);
  color: var(--gs-color-text-on-accent);
}

.empty-state {
  padding: 55px 20px;
  text-align: center;
}

.empty-icon {
  margin-bottom: 13px;
  color: var(--gs-admin-accent-text);
  font-size: 34px;
}

.empty-state strong {
  display: block;
  color: var(--gs-color-text);
  font-size: 14px;
}

.empty-state p {
  margin: 8px 0 17px;
  color: var(--gs-color-text-muted);
  font-size: 11px;
}

.table-footer {
  padding: 13px 19px;
  border-top: 1px solid var(--gs-color-border);
  background: var(--gs-color-surface-muted);
  color: var(--gs-color-text-muted);
  font-size: 10px;
}

.modal-overlay {
  position: fixed;
  inset: 0;
  z-index: 50;
  display: flex;
  align-items: center;
  justify-content: center;
  overflow-y: auto;
  padding: 20px;
  background: rgb(42 43 46 / 72%);
  backdrop-filter: blur(4px);
}

.modal-card {
  width: 100%;
  max-width: 510px;
  max-height: calc(100vh - 40px);
  overflow-y: auto;
  border: 1px solid var(--gs-color-border);
  border-radius: 2px;
  background: var(--gs-color-surface-raised);
  box-shadow: 0 0 0 3px var(--gs-color-surface-raised), 0 0 0 4px var(--gs-color-text);
}

.detail-modal {
  max-width: 600px;
}

.modal-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 15px;
  padding: 22px 24px;
  background: var(--gs-color-surface-muted);
  border-bottom: 3px solid var(--gs-color-accent);
}

.modal-eyebrow {
  color: var(--gs-color-accent);
  font-size: 9px;
  font-weight: 800;
  letter-spacing: 1.3px;
}

.modal-header h2 {
  margin: 7px 0 0;
  color: var(--gs-color-text);
  font-size: 18px;
  font-weight: 800;
}

.modal-header p {
  margin: 6px 0 0;
  color: var(--gs-color-text-muted);
  font-size: 11px;
}

.modal-invoice {
  color: var(--gs-color-accent) !important;
  font-family: monospace;
  font-weight: 700;
}

.close-button {
  width: 30px;
  height: 30px;
  border: 1px solid var(--gs-color-text);
  border-radius: 2px;
  background: var(--gs-color-surface-raised);
  color: var(--gs-color-accent);
  font-size: 22px;
  line-height: 1;
  cursor: pointer;
}

.close-button:hover {
  background: var(--gs-color-accent);
  color: var(--gs-color-text-on-accent);
}

.modal-body {
  display: flex;
  flex-direction: column;
  gap: 18px;
  padding: 22px 24px;
}

.invoice-highlight {
  display: flex;
  flex-direction: column;
  gap: 7px;
  padding: 13px;
  border: 1px solid var(--gs-color-border);
  border-left: 3px solid var(--gs-color-secondary);
  border-radius: 2px;
  background: var(--gs-color-surface);
}

.invoice-highlight span {
  color: var(--gs-color-text-muted);
  font-size: 9px;
  font-weight: 800;
  letter-spacing: .7px;
}

.invoice-highlight strong {
  color: var(--gs-admin-accent-text);
  font-family: monospace;
  font-size: 13px;
}

.form-group {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.form-group label {
  color: var(--gs-color-text);
  font-size: 11px;
  font-weight: 800;
}

.form-group select {
  width: 100%;
  min-height: 40px;
  padding: 9px 11px;
  outline: none;
  border: 1px solid var(--gs-color-border);
  border-radius: 2px;
  background: var(--gs-color-surface-raised);
  color: var(--gs-color-text);
  font-size: 11px;
}

.form-group select:focus {
  border-color: var(--gs-color-focus);
  box-shadow: 0 0 0 2px rgba(15, 61, 46, 0.35);
}

.detail-body {
  gap: 20px;
}

.detail-section h3 {
  margin: 0 0 10px;
  color: var(--gs-admin-accent-text);
  font-size: 10px;
  font-weight: 800;
  letter-spacing: .8px;
  text-transform: uppercase;
}

.customer-panel {
  padding: 13px;
  border: 1px solid var(--gs-color-border);
  border-radius: 2px;
  background: var(--gs-color-surface);
}

.customer-panel strong,
.customer-panel span {
  display: block;
}

.customer-panel strong {
  color: var(--gs-color-text);
  font-size: 12px;
}

.customer-panel span {
  margin-top: 5px;
  color: var(--gs-color-text-muted);
  font-size: 10px;
}

.customer-panel p {
  margin: 10px 0 0;
  color: var(--gs-color-text-muted);
  font-size: 11px;
  line-height: 1.6;
}

.customer-panel .customer-notes {
  color: var(--gs-color-text-muted);
  font-style: italic;
}

.items-list {
  overflow: hidden;
  border: 1px solid var(--gs-color-border);
  border-radius: 2px;
}

.item-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 15px;
  padding: 12px;
  border-bottom: 1px solid var(--gs-color-border);
}

.item-row:last-child {
  border-bottom: 0;
}

.item-row > div {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.item-row strong {
  color: var(--gs-color-text);
  font-size: 11px;
}

.item-row span {
  color: var(--gs-color-text-muted);
  font-size: 10px;
}

.item-row .item-subtotal {
  color: var(--gs-admin-accent-text);
  white-space: nowrap;
}

.no-items {
  padding: 18px;
  color: var(--gs-color-text-muted);
  font-size: 11px;
  text-align: center;
}

.totals-section {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding-top: 14px;
  border-top: 1px solid var(--gs-color-border);
}

.total-row {
  display: flex;
  justify-content: space-between;
  gap: 15px;
  color: var(--gs-color-text-muted);
  font-size: 11px;
}

.total-row strong {
  color: var(--gs-color-text);
  font-weight: 700;
}

.grand-total-row {
  padding-top: 12px;
  border-top: 1px solid var(--gs-color-border);
  color: var(--gs-color-text);
  font-size: 13px;
  font-weight: 800;
}

.grand-total-row strong {
  color: var(--gs-admin-accent-text);
  font-size: 15px;
  font-weight: 800;
}

.payment-detail {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 12px;
  padding: 13px;
  border: 1px solid var(--gs-color-border);
  border-radius: 2px;
  background: var(--gs-color-surface-muted);
}

.payment-detail > div {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 7px;
  min-width: 0;
}

.payment-detail > div > span:first-child {
  color: var(--gs-color-text-muted);
  font-size: 9px;
}

.payment-detail strong {
  color: var(--gs-color-text);
  font-size: 10px;
  overflow-wrap: anywhere;
}

.modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 9px;
  padding: 17px 24px;
  border-top: 1px solid var(--gs-color-border);
  background: var(--gs-color-surface-muted);
}

@media (max-width: 900px) {
  .page-header,
  .page-content {
    padding-left: 20px;
    padding-right: 20px;
  }

  .stats-grid {
    gap: 10px;
  }

  .stat-card {
    padding: 13px;
  }
}

@media (max-width: 640px) {
  .page-header {
    align-items: flex-start;
    flex-direction: column;
  }

  .stats-grid {
    grid-template-columns: 1fr;
  }

  .panel-heading,
  .toolbar {
    align-items: stretch;
    flex-direction: column;
  }

  .search-box {
    max-width: none;
  }

  .filter-box {
    width: 100%;
  }

  .payment-detail {
    grid-template-columns: 1fr;
  }

  .modal-overlay {
    align-items: flex-start;
  }
}
</style>

