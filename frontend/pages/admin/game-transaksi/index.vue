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
        <button
          @click="fetchOrders"
          class="refresh-button px-5 py-3 rounded-lg border-2 border-[#121212] shadow-[3px_3px_0_#121212] bg-[#E60012] hover:bg-[#C90010] text-[#121212] text-sm font-bold transition"
        >
          ↻ {{ t('adminOrders.refresh') }}
        </button>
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
                      {{ item.game_name }} <small>× {{ item.quantity }}</small>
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
                    <button
                      v-if="order.status !== 'paid' && order.status !== 'cancelled'"
                      class="action-button"
                      @click="openUpdate(order)"
                    >
                    {{ t('adminOrders.update') }}
                    </button>
                    <span v-else class="muted">—</span>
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

    <div v-if="activeOrder" class="modal-overlay" @click.self="activeOrder = null">
      <section class="modal">
        <h2>{{ t('adminOrders.updateTitle') }}</h2>
        <p class="invoice">{{ activeOrder.invoice_number }}</p>

        <label for="order-status">{{ t('adminOrders.status') }}</label>
        <select id="order-status" v-model="newStatus">
          <option value="pending">{{ t('gameOrders.tabPending') }}</option>
          <option value="paid">{{ t('adminOrders.addToLibrary') }}</option>
          <option value="cancelled">{{ t('gameOrders.tabCancelled') }}</option>
        </select>

        <p class="warning" v-if="newStatus === 'paid'">
          {{ t('adminOrders.verify') }}
        </p>

        <div class="modal-actions">
          <button class="cancel-button" @click="activeOrder = null">{{ t('profile.cancel') }}</button>
          <button class="save-button" :disabled="saving" @click="saveStatus">
            {{ saving ? t('common.saving') : t('adminOrders.save') }}
          </button>
        </div>
      </section>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useAuthStore } from '~/stores/auth'
import { useFormat } from '~/composables/useFormat'

const authStore = useAuthStore()
const { apiFetch } = useApi()
const { formatRupiah, paymentLabel } = useFormat()
const toast = useToast()
const { t } = useLanguage()

const statusLabel = (status: string) => {
  switch (status) {
    case 'pending': return t('gameOrders.tabPending')
    case 'paid': return t('gameOrders.tabPaid')
    case 'cancelled': return t('gameOrders.tabCancelled')
    default: return status
  }
}


const orders = ref<any[]>([])
const selectedStatus = ref('all')
const activeOrder = ref<any>(null)
const newStatus = ref('pending')
const saving = ref(false)

const rupiah = (value: number) => formatRupiah(value)

const filteredOrders = computed(() => {
  if (selectedStatus.value === 'all') return orders.value
  return orders.value.filter(order => order.status === selectedStatus.value)
})

const countStatus = (status: string) =>
  orders.value.filter(order => order.status === status).length

const loading = ref(false)
const failed = ref(false)
const fetchOrders = async () => {
  if (loading.value) return
  loading.value = true
  failed.value = false
  try {
    const res: any = await apiFetch('/admin/game-orders')
    orders.value = res.data || []
  } catch (err: any) {
    failed.value = true
  } finally {
    loading.value = false
  }
}

const openUpdate = (order: any) => {
  activeOrder.value = order
  newStatus.value = order.status
}

const saveStatus = async () => {
  if (!activeOrder.value || saving.value) return

  saving.value = true
  try {
    await apiFetch(`/admin/game-orders/${activeOrder.value.id}/status`, {
      method: 'PUT',
      body: { status: newStatus.value }
    })

    activeOrder.value = null
    await fetchOrders()
    toast.success(t('adminOrders.updated'), t('admin.gameOrders'))
  } catch (err: any) {
    toast.error(err.data?.message || t('adminOrders.updateError'), t('common.error'))
  } finally {
    saving.value = false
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
  display: flex;
  min-height: 100vh;
  background: #F5F4EE;
  color: #121212;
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
  background: #FFFFFF;
  border-bottom: 4px solid #121212;
  box-shadow: 0 5px 0 #DC143C;
}

.header-eyebrow {
  color: #E60012;
  font-size: 10px;
  font-weight: 800;
  letter-spacing: 1.7px;
}

.page-header h1 {
  margin-top: 5px;
  color: #121212 !important;
  font-family: Impact, "Arial Black", sans-serif !important;
  font-size: 23px !important;
  font-weight: normal !important;
  letter-spacing: normal !important;
  line-height: normal !important;
  text-transform: none;
}

.page-header p {
  margin-top: 3px;
  color: #666666;
  font-size: 12px;
}

.panel-heading p {
  font-size: 12px;
  color: #666666;
  margin: 6px 0 0;
  line-height: 1.6;
}


.action-button,
.save-button {
  padding: 10px 15px;
  background: #E60012;
  border: 1px solid #121212;
  color: #FFFFFF;
  font-size: 11px;
  font-weight: 800;
  cursor: pointer;
  transition: background .2s ease, transform .2s ease;
}

.action-button:hover,
.save-button:hover:not(:disabled) {
  background: #C90010;
  transform: translateY(-1px);
}

.refresh-button {
  border-radius: 2px;
  transition: transform 0.18s ease, box-shadow 0.18s ease, background-color 0.2s ease, color 0.2s ease;
}

.refresh-button:hover:not(:disabled) {
  filter: brightness(0.98);
  transform: translateY(-3px);
  box-shadow: 3px 4px 0 #121212;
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
  background: #FFFFFF;
  border: 1px solid #121212;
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
  background: radial-gradient(#D8D8D8 1px, transparent 1px);
  background-size: 5px 5px;
  opacity: .7;
}

.stat-card span {
  font-size: 11px;
  color: #666666;
  font-weight: 700;
}

.stat-card strong {
  font-size: 27px;
  line-height: 1.2;
  color: #121212;
}

.panel-heading {
  padding: 20px 22px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 18px;
  border-bottom: 1px solid #D8D8D8;
}

.panel-heading h2 {
  font-size: 16px;
  margin: 0;
  color: #121212;
  text-transform: uppercase;
}

.panel-heading select,
.modal select {
  min-width: 150px;
  background: #FFFFFF;
  color: #121212;
  border: 1px solid #121212;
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
  background: #121212;
}

th {
  padding: 14px 15px;
  color: #FFFFFF;
  font-size: 9px;
  text-transform: uppercase;
  letter-spacing: .7px;
  white-space: nowrap;
}

td {
  padding: 16px 15px;
  border-top: 1px solid #D8D8D8;
  color: #333333;
  vertical-align: middle;
  line-height: 1.5;
}

tbody tr {
  transition: background .15s ease;
}

tbody tr:hover {
  background: #F5F4EE;
}

.invoice {
  display: block;
  color: #E60012;
  font-family: monospace;
  font-weight: 800;
  overflow-wrap: anywhere;
}

td small {
  display: block;
  margin-top: 4px;
  color: #777777;
  font-size: 10px;
}

.game-item {
  margin: 4px 0;
  color: #121212;
  line-height: 1.5;
  overflow-wrap: anywhere;
}

.game-item small {
  display: inline;
  margin-left: 3px;
}

.amount {
  color: #121212;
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
  background: #FFF2D5;
  color: #8A5A00;
}

.status-paid {
  background: #E4F3E8;
  color: #176B35;
}

.status-cancelled {
  background: #F9E1E2;
  color: #B00020;
}

.action-button {
  padding: 7px 12px;
}

.muted {
  color: #777777;
}

.empty {
  text-align: center;
  padding: 42px 20px;
  color: #666666;
}

.modal-overlay {
  position: fixed;
  inset: 0;
  z-index: 50;
  background: rgba(18, 18, 18, .72);
  display: grid;
  place-items: center;
  padding: 20px;
  overflow-y: auto;
}

.modal {
  width: 100%;
  max-width: 430px;
  padding: 25px;
  background: #FFFFFF;
  border: 2px solid #121212;
  border-top: 5px solid #E60012;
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
  background: radial-gradient(#D8D8D8 1px, transparent 1px);
  background-size: 5px 5px;
  opacity: .6;
}

.modal h2 {
  font-size: 19px;
  margin: 0 0 10px;
  color: #121212;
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
  background: #FFF2D5;
  border-left: 3px solid #E5B52B;
  color: #765000;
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
  border-top: 1px solid #D8D8D8;
}

.cancel-button {
  padding: 10px 15px;
  border: 1px solid #121212;
  background: #F5F4EE;
  color: #121212;
  cursor: pointer;
  font-size: 11px;
  font-weight: 700;
}

.cancel-button:hover {
  background: #D8D8D8;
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
</style>
