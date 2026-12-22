<template>
  <div class="admin-page">
    <AdminSidebar />

    <main class="admin-main">
      <header class="page-header">
        <div>
          <div class="header-eyebrow">{{ t('admin.controlPanel') }}</div>
          <h1>{{ t('admin.gameOrders') }}</h1>
          <p>{{ t('adminOrders.description') }}</p>
        </div>
        <ComicButton variant="primary" @click="fetchOrders">
          ↻ {{ t('adminOrders.refresh') }}
        </ComicButton>
      </header>

      <section class="page-content">
        <div class="stats-grid">
          <div class="stat-card">
          <span>{{ t('admin.totalOrders') }}</span>
            <strong>{{ orders.length }}</strong>
          </div>
          <div class="stat-card">
          <span>{{ t('adminOrders.pendingPayment') }}</span>
            <strong>{{ countStatus('pending') }}</strong>
          </div>
          <div class="stat-card">
          <span>{{ t('adminOrders.paidOrders') }}</span>
            <strong>{{ countStatus('paid') }}</strong>
          </div>
        </div>

        <section class="orders-panel">
          <div class="panel-heading">
            <div>
            <h2>{{ t('adminOrders.transactions') }}</h2>
            <p>{{ t('adminOrders.hint') }}</p>
            </div>
            <select v-model="selectedStatus">
            <option value="all">{{ t('adminOrders.allStatuses') }}</option>
            <option value="pending">{{ t('gameOrders.tabPending') }}</option>
            <option value="paid">{{ t('gameOrders.tabPaid') }}</option>
            <option value="cancelled">{{ t('gameOrders.tabCancelled') }}</option>
            <option value="failed">{{ t('status.failed') }}</option>
            <option value="refunded">{{ t('status.refunded') }}</option>
            <option value="expired">{{ t('status.expired') }}</option>
            </select>
          </div>

          <div class="table-wrap">
            <table>
              <thead>
                <tr>
                <th>{{ t('gameCheckout.invoice') }}</th>
                <th>{{ t('admin.customer') }}</th>
                <th>{{ t('admin.games') }}</th>
                <th>{{ t('orders.payment') }}</th>
                <th>{{ t('gameCheckout.total') }}</th>
                <th>{{ t('gameCheckout.status') }}</th>
                <th>{{ t('common.action') }}</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="order in filteredOrders" :key="order.id">
                  <td>
                    <strong class="invoice">{{ order.invoice_number }}</strong>
                    <small>#{{ order.id }}</small>
                  </td>
                <td>{{ order.user?.name || order.user?.email || t('header.user') + ' #' + order.user_id }}</td>
                  <td>
                    <div v-for="item in order.items" :key="item.id" class="game-item">
                      <span>{{ item.game_name }} <small>× {{ item.quantity }}</small></span>
                      <small :class="item.library_owned ? 'library-owned' : 'library-missing'">{{ item.library_owned ? 'Sudah di Library' : 'Belum di Library' }}</small>
                    </div>
                  </td>
                <td>{{ paymentLabel(order.payment_method) }}</td>
                  <td class="amount">{{ rupiah(order.total_amount) }}</td>
                  <td>
                    <span :class="['status', 'status-' + order.status]">
                    {{ statusLabel(order.status) }}
                    </span>
                  </td>
                  <td>
                    <span class="muted">Pemantauan</span>
                  </td>
                </tr>
                <tr v-if="loading || failed"><td colspan="7" class="empty">{{ t(loading ? 'genres.loading' : 'common.loadFailed') }}</td></tr>
                <tr v-else-if="filteredOrders.length === 0">
                <td colspan="7" class="empty">{{ t('adminOrders.empty') }}</td>
                </tr>
              </tbody>
            </table>
          </div>
        </section>
      </section>
    </main>

  </div>
</template>

<script setup lang="ts">
const rupiah = (value: number | string | null | undefined) =>
  new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency: 'IDR',
    maximumFractionDigits: 0
  }).format(Number(value ?? 0))
import { computed, onMounted, ref } from 'vue'
import { useAuthStore } from '~/stores/auth'
import { useFormat } from '~/composables/useFormat'
import ComicButton from '~/components/comic/ComicButton.vue'

const authStore = useAuthStore()
const { apiFetch } = useApi()
const { formatRupiah, paymentLabel } = useFormat()
const { t } = useLanguage()

const statusLabel = (status: string) => {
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


const orders = ref<any[]>([])
const selectedStatus = ref('all')
const loading = ref(false)
const failed = ref(false)

const filteredOrders = computed(() => selectedStatus.value === 'all'
  ? orders.value
  : orders.value.filter(order => order.status === selectedStatus.value)
)

const countStatus = (status: string) =>
  orders.value.filter(order => order.status === status).length

const fetchOrders = async () => {
  if (loading.value) return
  loading.value = true
  failed.value = false
  try {
    const res: any = await apiFetch('/admin/game-orders')
    orders.value = res.data || []
  } catch {
    failed.value = true
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  if (!authStore.isAuthenticated || !authStore.isAdmin) {
    navigateTo('/admin/login')
    return
  }
  fetchOrders()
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
}

.admin-main {
  flex: 1;
  min-width: 0;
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

.header-eyebrow {
  color: var(--gs-admin-accent-text);
  font-size: 10px;
  font-weight: 800;
  letter-spacing: 1.7px;
}

.page-header h1 {
  margin-top: 5px;
  color: var(--gs-color-text) !important;
  font-family: Impact, "Arial Black", sans-serif !important;
  font-size: 23px !important;
  font-weight: normal !important;
  letter-spacing: normal !important;
  line-height: normal !important;
  text-transform: none;
}

.page-header p {
  margin-top: 3px;
  color: var(--gs-color-text-muted);
  font-size: 12px;
}

.panel-heading p {
  font-size: 12px;
  color: var(--gs-color-text-muted);
  margin: 6px 0 0;
  line-height: 1.6;
}


.action-button,
.save-button {
  padding: 10px 15px;
  background: var(--gs-color-accent);
  border: 1px solid var(--gs-color-border);
  color: var(--gs-color-text-on-accent);
  font-size: 11px;
  font-weight: 800;
  cursor: pointer;
  transition: background .2s ease, transform .2s ease;
}

.action-button:hover,
.save-button:hover:not(:disabled) {
  background: var(--gs-color-accent-hover);
  transform: translateY(-1px);
}

.refresh-button {
  border-radius: 2px;
  transition: transform 0.18s ease, box-shadow 0.18s ease, background-color 0.2s ease, color 0.2s ease;
}

.refresh-button:hover:not(:disabled) {
  filter: brightness(0.98);
  transform: translateY(-3px);
  box-shadow: 3px 4px 0 var(--gs-color-text);
}

.refresh-button:active:not(:disabled) {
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

.stats-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 16px;
  margin-bottom: 24px;
}

.stat-card,
.orders-panel {
  background: var(--gs-color-surface-raised);
  border: 1px solid var(--gs-color-border);
  box-shadow: 6px 6px 0 rgba(42, 43, 46, 0.16);
}

.stat-card {
  min-width: 0;
  padding: 20px 22px;
  display: flex;
  flex-direction: column;
  gap: 10px;
  position: relative;
  overflow: hidden;
}

.stat-card::after {
  content: "";
  position: absolute;
  top: 0;
  right: 0;
  width: 42px;
  height: 42px;
  background: radial-gradient(var(--gs-color-border) 1px, transparent 1px);
  background-size: 5px 5px;
  opacity: .7;
}

.stat-card span {
  font-size: 11px;
  color: var(--gs-color-text-muted);
  font-weight: 700;
}

.stat-card strong {
  font-size: 27px;
  line-height: 1.2;
  color: var(--gs-color-text);
}

.panel-heading {
  padding: 20px 22px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 18px;
  border-bottom: 1px solid var(--gs-color-border);
}

.panel-heading h2 {
  font-size: 16px;
  margin: 0;
  color: var(--gs-color-text);
  text-transform: uppercase;
}

.panel-heading select,
.modal select {
  min-width: 150px;
  background: var(--gs-color-surface-raised);
  color: var(--gs-color-text);
  border: 1px solid var(--gs-color-border);
  padding: 10px 12px;
  font-size: 12px;
}

.table-wrap {
  width: 100%;
  overflow-x: auto;
  overscroll-behavior-x: contain;
}

table {
  width: 100%;
  min-width: 850px;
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
  text-transform: uppercase;
  letter-spacing: .7px;
  white-space: nowrap;
}

td {
  padding: 16px 15px;
  border-top: 1px solid var(--gs-color-border);
  color: var(--gs-color-text);
  vertical-align: middle;
  line-height: 1.5;
}

tbody tr {
  transition: background .15s ease;
}

tbody tr:hover {
  background: var(--gs-color-surface-muted);
}

.invoice {
  display: block;
  color: var(--gs-admin-accent-text);
  font-family: monospace;
  font-weight: 800;
  overflow-wrap: anywhere;
}

td small {
  display: block;
  margin-top: 4px;
  color: var(--gs-color-text-muted);
  font-size: 10px;
}

.game-item {
  margin: 4px 0;
  color: var(--gs-color-text);
  line-height: 1.5;
  overflow-wrap: anywhere;
}

.game-item small {
  display: inline;
  margin-left: 3px;
}

.amount {
  color: var(--gs-color-text);
  font-weight: 800;
  white-space: nowrap;
}

.status {
  display: inline-block;
  padding: 5px 9px;
  border: 1px solid currentColor;
  font-size: 9px;
  font-weight: 800;
  text-transform: uppercase;
  white-space: nowrap;
}

.status-pending {
  background: color-mix(in srgb, var(--gs-color-warning) 18%, var(--gs-color-surface-raised));
  color: var(--gs-color-text);
}

.status-paid {
  background: var(--gs-color-primary);
  color: var(--gs-color-text-on-accent);
}

.status-cancelled {
  background: var(--gs-color-surface-muted);
  color: var(--gs-color-danger);
}

.status-failed {
  background: var(--gs-color-accent);
  color: var(--gs-color-text-on-accent);
}

.status-refunded {
  background: var(--gs-color-surface-muted);
  color: var(--gs-color-primary);
  border-color: var(--gs-color-primary);
}

.status-expired {
  background: var(--gs-color-surface-muted);
  color: var(--gs-color-text-muted);
  border-style: dashed;
}

.action-button {
  padding: 7px 12px;
}

.muted {
  color: var(--gs-color-text-muted);
}

.empty {
  text-align: center;
  padding: 42px 20px;
  color: var(--gs-color-text-muted);
}

.modal-overlay {
  position: fixed;
  inset: 0;
  z-index: 50;
  background: rgba(42, 43, 46, .72);
  display: grid;
  place-items: center;
  padding: 20px;
  overflow-y: auto;
}

.modal {
  width: 100%;
  max-width: 430px;
  padding: 25px;
  background: var(--gs-color-surface-raised);
  border: 2px solid var(--gs-color-text);
  border-top: 5px solid var(--gs-color-secondary);
  box-shadow: 8px 8px 0 rgba(42, 43, 46, 0.22);
  position: relative;
  max-height: calc(100vh - 40px);
  overflow-y: auto;
}

.modal::after {
  content: "";
  position: absolute;
  top: 0;
  right: 0;
  width: 48px;
  height: 48px;
  pointer-events: none;
  background: radial-gradient(var(--gs-color-border) 1px, transparent 1px);
  background-size: 5px 5px;
  opacity: .6;
}

.modal h2 {
  font-size: 19px;
  margin: 0 0 10px;
  color: var(--gs-color-text);
  text-transform: uppercase;
}

.modal > p {
  margin: 0 0 22px;
}

.modal label {
  display: block;
  margin-bottom: 8px;
  font-size: 11px;
  font-weight: 800;
}

.modal select {
  width: 100%;
}

.warning {
  margin: 14px 0 0 !important;
  padding: 11px 12px;
  background: color-mix(in srgb, var(--gs-color-warning) 14%, var(--gs-color-surface-raised));
  border-left: 3px solid var(--gs-color-warning);
  color: var(--gs-color-text);
  font-size: 11px;
  line-height: 1.6;
}

.modal-actions {
  display: flex;
  justify-content: flex-end;
  flex-wrap: wrap;
  gap: 10px;
  margin-top: 25px;
  padding-top: 17px;
  border-top: 1px solid var(--gs-color-border);
}

.cancel-button {
  padding: 10px 15px;
  border: 1px solid var(--gs-color-border);
  background: var(--gs-color-surface-muted);
  color: var(--gs-color-text);
  cursor: pointer;
  font-size: 11px;
  font-weight: 700;
}

.cancel-button:hover {
  background: var(--gs-color-surface-muted);
}

.save-button:disabled {
  opacity: .5;
  cursor: not-allowed;
  transform: none;
}

@media (max-width: 900px) {
  .page-header {
    padding: 24px;
  }

  .page-content {
    padding: 24px;
  }
}

@media (max-width: 700px) {
  .page-header {
    align-items: flex-start;
    flex-direction: column;
    padding: 22px 20px;
  }

  .page-content {
    padding: 20px 14px 32px;
  }

  .stats-grid {
    grid-template-columns: 1fr;
    gap: 12px;
  }

  .stat-card {
    padding: 17px 19px;
  }

  .panel-heading {
    align-items: stretch;
    flex-direction: column;
    padding: 18px;
  }

  .panel-heading select {
    width: 100%;
  }

  .table-wrap {
    border-top: 0;
  }

  .modal {
    padding: 21px;
  }
}

@media (max-width: 420px) {
  .modal-actions {
    flex-direction: column-reverse;
  }

  .modal-actions button {
    width: 100%;
  }
}

/* Stage J — payment proof viewer */
.proof-modal {
  width: min(880px, 100%);
  max-height: 94vh;
  overflow-y: auto;
}

.proof-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 16px;
}

.proof-head h2 {
  margin: 0;
}

.proof-meta {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(180px, 1fr));
  gap: 10px 18px;
  margin: 0 0 16px;
}

.proof-meta dt {
  color: var(--gs-color-text-muted);
  font-size: 9px;
  font-weight: 800;
  letter-spacing: 0.1em;
  text-transform: uppercase;
}

.proof-meta dd {
  margin: 3px 0 0;
  font-size: 12px;
  font-weight: 700;
  overflow-wrap: anywhere;
}

.proof-toolbar {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 10px;
  font-size: 12px;
  font-weight: 800;
}

.proof-stage {
  overflow: auto;
  max-height: 52vh;
  padding: 14px;
  border: 1.5px solid var(--gs-color-border);
  border-radius: var(--gs-radius-btn);
  background: var(--gs-color-surface);
  text-align: center;
}

.proof-image {
  max-width: 100%;
  height: auto;
  transition: transform 180ms ease;
}

@media (prefers-reduced-motion: reduce) {
  .proof-image {
    transition: none;
  }
}
</style>

