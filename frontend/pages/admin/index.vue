<template>
  <div class="admin-dashboard">
    <AdminSidebar />

    <div class="dashboard-main">
      <header class="dashboard-header">
        <div>
          <div class="header-eyebrow">{{ t('admin.controlPanel') }}</div>
          <h1>{{ t('dashboard.title') }}</h1>
          <p>{{ t('dashboard.description') }}</p>
        </div>

        <div class="header-account">
            <span v-if="loaded" class="api-status">
            <span class="status-dot"></span>
            {{ t('dashboard.online') }}
          </span>
          <div class="account-info">
            <div class="account-avatar">A</div>
            <div>
              <strong>{{ authStore.user?.name || t('dashboard.administrator') }}</strong>
              <span>{{ t('dashboard.storeAdmin') }}</span>
            </div>
          </div>
        </div>
      </header>

      <main class="dashboard-content">
        <section class="welcome-panel">
          <div>
          <span class="welcome-label">{{ t('admin.overview').toUpperCase() }}</span>
          <h2>{{ t('dashboard.welcome') }}</h2>
          <p>{{ t('dashboard.welcomeHint') }}</p>
          </div>
          <div class="welcome-decoration">
            <span class="decoration-circle circle-one"></span>
            <span class="decoration-circle circle-two"></span>
            <span class="decoration-icon">D</span>
          </div>
        </section>

        <div v-if="failed" class="gs-error" role="alert">
          {{ t('common.loadFailed') }} <button @click="fetchStats">{{ t('catalog.tryAgain') }}</button>
        </div>
        <p v-else-if="!loaded" role="status">{{ t('genres.loading') }}</p>
        <section v-else class="stats-grid">
          <article class="stat-card revenue-card">
            <div class="stat-top">
            <span class="stat-label">{{ t('dashboard.revenue') }}</span>
              <div class="stat-icon revenue-icon">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                  <path d="M12 2v20m5-15H9.5a3.5 3.5 0 0 0 0 7h5a3.5 3.5 0 0 1 0 7H6"/>
                </svg>
              </div>
            </div>
            <h3>{{ formatRupiah(stats.total_revenue) }}</h3>
          <p>{{ t('dashboard.revenueHint') }}</p>
          </article>

          <article class="stat-card">
            <div class="stat-top">
            <span class="stat-label">{{ t('admin.totalOrders').toUpperCase() }}</span>
              <div class="stat-icon orders-icon">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                  <path d="M4 4h16l-1.5 16h-13L4 4Z"/>
                  <path d="M9 9V7a3 3 0 0 1 6 0v2"/>
                </svg>
              </div>
            </div>
            <h3>{{ stats.total_transactions }}</h3>
          <p>{{ t('dashboard.ordersHint') }}</p>
          </article>

          <article class="stat-card">
            <div class="stat-top">
            <span class="stat-label">{{ t('dashboard.items') }}</span>
              <div class="stat-icon games-icon">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                  <rect x="3" y="5" width="18" height="14" rx="3"/>
                  <path d="M8 9v6m-3-3h6m5-1h.01M17 13h.01"/>
                </svg>
              </div>
            </div>
            <h3>{{ stats.total_products }}</h3>
          <p>{{ t('dashboard.itemsHint') }}</p>
          </article>

          <article class="stat-card">
            <div class="stat-top">
            <span class="stat-label">{{ t('dashboard.users') }}</span>
              <div class="stat-icon users-icon">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                  <path d="M16 21v-2a4 4 0 0 0-4-4H8a4 4 0 0 0-4 4v2"/>
                  <circle cx="10" cy="7" r="4"/>
                  <path d="M20 21v-2a4 4 0 0 0-3-3.87M16 3.13a4 4 0 0 1 0 7.75"/>
                </svg>
              </div>
            </div>
            <h3>{{ stats.total_users }}</h3>
          <p>{{ t('dashboard.usersHint') }}</p>
          </article>
        </section>

        <section class="section-block">
          <div class="section-heading">
            <div>
          <span class="section-eyebrow">{{ t('dashboard.quickAccess') }}</span>
          <h2>{{ t('dashboard.management') }}</h2>
            </div>
          </div>

          <div class="actions-grid">
            <NuxtLink to="/admin/product" class="action-card">
              <div class="action-icon game-action">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                  <rect x="3" y="5" width="18" height="14" rx="3"/>
                  <path d="M8 9v6m-3-3h6m5-1h.01M17 13h.01"/>
                </svg>
              </div>
              <div class="action-copy">
              <strong>{{ t('dashboard.games') }}</strong>
              <span>{{ t('dashboard.gamesHint') }}</span>
              </div>
              <span class="action-arrow">→</span>
            </NuxtLink>

            <NuxtLink to="/admin/kategori" class="action-card">
              <div class="action-icon genre-action">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                  <path d="M4 4h7l9 9-7 7-9-9V4Z"/>
                  <circle cx="8" cy="8" r="1"/>
                </svg>
              </div>
              <div class="action-copy">
              <strong>{{ t('admin.genreManagement') }}</strong>
              <span>{{ t('dashboard.genresHint') }}</span>
              </div>
              <span class="action-arrow">→</span>
            </NuxtLink>

            <NuxtLink to="/admin/game-transaksi" class="action-card">
              <div class="action-icon order-action">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                  <path d="M8 6h13M8 12h13M8 18h13"/>
                  <path d="M3 6h.01M3 12h.01M3 18h.01"/>
                </svg>
              </div>
              <div class="action-copy">
              <strong>{{ t('dashboard.orders') }}</strong>
              <span>{{ t('dashboard.reviewOrders') }}</span>
              </div>
              <span class="action-arrow">→</span>
            </NuxtLink>

            <NuxtLink to="/admin/slides" class="action-card">
              <div class="action-icon promo-action">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                  <rect x="3" y="4" width="18" height="16" rx="2"/>
                  <circle cx="8.5" cy="9" r="1.5"/>
                  <path d="m21 15-5-5L5 20"/>
                </svg>
              </div>
              <div class="action-copy">
              <strong>{{ t('dashboard.promos') }}</strong>
              <span>{{ t('dashboard.promosHint') }}</span>
              </div>
              <span class="action-arrow">→</span>
            </NuxtLink>
          </div>
        </section>

        <section class="transactions-panel">
          <div class="panel-heading">
            <div>
            <span class="section-eyebrow">{{ t('dashboard.activity') }}</span>
            <h2>{{ t('dashboard.recent') }}</h2>
            </div>
            <NuxtLink to="/admin/game-transaksi" class="view-all">
            {{ t('viewAll') }} <span>→</span>
            </NuxtLink>
          </div>

          <div class="table-wrapper">
            <table>
              <thead>
                <tr>
                <th>{{ t('gameCheckout.invoice').toUpperCase() }}</th>
                <th>{{ t('admin.customer').toUpperCase() }}</th>
                <th>{{ t('gameCheckout.payment') }}</th>
                <th>{{ t('dashboard.amount') }}</th>
                <th>{{ t('gameCheckout.status').toUpperCase() }}</th>
                <th>{{ t('dashboard.date') }}</th>
                </tr>
              </thead>
              <tbody>
              <tr v-for="transaction in recentTransactions" :key="transaction.id">
                <td class="invoice-cell">{{ transaction.invoice_number }}</td>
                  <td>
                  <div class="customer-name">{{ transaction.customer_name }}</div>
                  <div class="customer-phone">{{ transaction.customer_phone }}</div>
                  </td>
                <td class="payment-cell">{{ paymentLabel(transaction.payment_method) }}</td>
                <td class="amount-cell">{{ formatRupiah(transaction.grand_total) }}</td>
                  <td>
                  <span class="status-badge" :class="getStatusBadgeClass(transaction.status)">
                    {{ statusLabel(transaction.status) }}
                    </span>
                  </td>
                <td class="date-cell">{{ transactionDate(transaction.created_at) }}</td>
                </tr>

                <tr v-if="loaded && recentTransactions.length === 0">
                  <td colspan="6" class="empty-state">
                    <div class="empty-icon">▤</div>
                    <strong>{{ t('dashboard.empty') }}</strong>
                    <span>{{ t('dashboard.emptyHint') }}</span>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </section>

        <footer class="dashboard-footer">
        <span>{{ t('admin.controlPanel') }}</span>
        <span>{{ t('admin.management') }}</span>
        </footer>
      </main>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useAuthStore } from '~/stores/auth'
import { useFormat } from '~/composables/useFormat'

const authStore = useAuthStore()
const { apiFetch } = useApi()
const { formatRupiah, formatDate: transactionDate, paymentLabel } = useFormat()
const { t } = useLanguage()
const failed = ref(false)
const loaded = ref(false)

const statusLabel = (status: string) => {
  switch (status) {
    case 'pending': return t('orders.tabPending')
    case 'paid': return t('gameOrders.tabPaid')
    case 'processing': return t('orders.tabProcessing')
    case 'shipped': return t('orders.tabShipped')
    case 'completed': return t('orders.tabCompleted')
    case 'cancelled': return t('orders.tabCancelled')
    default: return status
  }
}

const stats = ref({
  total_revenue: 0,
  total_transactions: 0,
  total_products: 0,
  total_users: 0
})
const recentTransactions = ref<any[]>([])

const getStatusBadgeClass = (status: string) => {
  switch (status) {
    case 'pending': return 'status-pending'
    case 'paid': return 'status-completed'
    case 'processing': return 'status-processing'
    case 'shipped': return 'status-shipped'
    case 'completed': return 'status-completed'
    case 'cancelled': return 'status-cancelled'
    default: return 'status-default'
  }
}

async function fetchStats() {
  failed.value = false
  if (!authStore.isAuthenticated || !authStore.isAdmin) {
    navigateTo('/admin/login')
    return
  }

  try {
    const res: any = await apiFetch('/admin/stats')
    stats.value = res.stats || stats.value
    recentTransactions.value = res.recent_transactions || []
    loaded.value = true
  } catch (err) {
    failed.value = true
    console.error('Error stats:', err)
  }
}
onMounted(fetchStats)
</script>

<style scoped>
.admin-dashboard {
  min-height: 100vh;
  display: flex;
  background: #F5F4EE;
  color: #121212;
}

.dashboard-main {
  min-width: 0;
  flex: 1;
  background: #F5F4EE;
}

.dashboard-header {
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

.header-eyebrow,
.section-eyebrow,
.welcome-label {
  color: #E60012;
  font-size: 10px;
  font-weight: 800;
  letter-spacing: 1.7px;
}

.dashboard-header h1 {
  margin-top: 5px;
  color: #121212;
  font-family: Impact, "Arial Black", sans-serif;
  font-size: 23px;
  font-weight: normal;
}

.dashboard-header p {
  margin-top: 3px;
  color: #666666;
  font-size: 12px;
}

.header-account,
.account-info {
  display: flex;
  align-items: center;
}

.header-account {
  gap: 22px;
}

.api-status {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 11px;
  border: 1px solid #121212;
  color: #121212;
  background: #FFFFFF;
  font-size: 11px;
  font-weight: 700;
}

.status-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: #E60012;
}

.account-info {
  gap: 10px;
}

.account-avatar {
  width: 36px;
  height: 36px;
  display: grid;
  place-items: center;
  background: #E60012;
  color: #FFFFFF;
  border: 1px solid #121212;
  font-family: Impact, "Arial Black", sans-serif;
}

.account-info strong,
.account-info span {
  display: block;
}

.account-info strong {
  color: #121212;
  font-size: 12px;
}

.account-info span {
  margin-top: 3px;
  color: #777777;
  font-size: 10px;
}

.dashboard-content {
  max-width: 1600px;
  margin: 0 auto;
  padding: 30px 36px;
}

.welcome-panel {
  min-height: 150px;
  position: relative;
  overflow: hidden;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 28px 32px;
  border: 1.5px solid #121212;
  background-color: #FFFFFF;
  background-image: radial-gradient(#D0D0D0 0.8px, transparent 0.8px);
  background-size: 7px 7px;
}

.welcome-panel h2 {
  margin-top: 9px;
  color: #121212;
  font-family: Impact, "Arial Black", sans-serif;
  font-size: 23px;
  font-weight: normal;
}

.welcome-panel p {
  margin-top: 6px;
  color: #555555;
  font-size: 12px;
}

.welcome-decoration {
  position: absolute;
  right: 65px;
  top: 50%;
  width: 150px;
  height: 150px;
  transform: translateY(-50%);
}

.decoration-circle {
  position: absolute;
  border: 1px solid #121212;
  transform: rotate(12deg);
  opacity: .2;
}

.circle-one {
  inset: 0;
}

.circle-two {
  inset: 19px;
}

.decoration-icon {
  position: absolute;
  inset: 0;
  display: grid;
  place-items: center;
  color: #E60012;
  font-family: Impact, "Arial Black", sans-serif;
  font-size: 70px;
  opacity: .55;
}

.stats-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 16px;
  margin-top: 22px;
}

.stat-card {
  min-width: 0;
  padding: 20px;
  border: 1.5px solid #121212;
  background: #FFFFFF;
  box-shadow: 3px 3px 0 rgba(18, 18, 18, .12);
}

.stat-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.stat-label {
  color: #666666;
  font-size: 10px;
  font-weight: 800;
  letter-spacing: .9px;
}

.stat-icon,
.action-icon {
  display: grid;
  place-items: center;
  flex-shrink: 0;
  border: 1px solid #121212;
}

.stat-icon {
  width: 38px;
  height: 38px;
}

.stat-icon svg,
.action-icon svg {
  width: 21px;
  height: 21px;
}

.revenue-icon,
.orders-icon,
.games-icon,
.users-icon {
  color: #E60012;
  background: #F5F4EE;
}

.stat-card h3 {
  margin-top: 17px;
  overflow-wrap: anywhere;
  color: #121212;
  font-family: Impact, "Arial Black", sans-serif;
  font-size: 25px;
  font-weight: normal;
}

.stat-card p {
  margin-top: 5px;
  color: #777777;
  font-size: 11px;
}

.revenue-card h3 {
  color: #E60012;
}

.section-block {
  margin-top: 32px;
}

.section-heading,
.panel-heading {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
}

.section-heading h2,
.panel-heading h2 {
  margin-top: 5px;
  color: #121212;
  font-family: Impact, "Arial Black", sans-serif;
  font-size: 17px;
  font-weight: normal;
}

.actions-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 13px;
  margin-top: 15px;
}

.action-card {
  min-width: 0;
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 17px 14px;
  border: 1.5px solid #121212;
  background: #FFFFFF;
  transition: border-color .2s, background .2s, transform .2s;
}

.action-card:hover {
  transform: translateY(-2px);
  border-color: #E60012;
  background-color: #F5F4EE;
  background-image: radial-gradient(#D0D0D0 0.7px, transparent 0.7px);
  background-size: 5px 5px;
}

.action-icon {
  width: 39px;
  height: 39px;
  color: #E60012;
  background: #F5F4EE;
}

.game-action,
.genre-action,
.order-action,
.promo-action {
  color: #E60012;
  background: #F5F4EE;
}

.action-copy {
  min-width: 0;
  flex: 1;
}

.action-copy strong,
.action-copy span {
  display: block;
}

.action-copy strong {
  color: #121212;
  font-family: Impact, "Arial Black", sans-serif;
  font-size: 11px;
  font-weight: normal;
}

.action-copy span {
  margin-top: 5px;
  color: #777777;
  font-size: 10px;
  line-height: 1.4;
}

.action-arrow {
  color: #E60012;
  font-size: 18px;
}

.transactions-panel {
  margin-top: 32px;
  overflow: hidden;
  border: 1.5px solid #121212;
  background: #FFFFFF;
}

.panel-heading {
  padding: 20px 22px;
  border-bottom: 1.5px solid #121212;
  background: #F5F4EE;
}

.view-all {
  color: #E60012;
  font-size: 11px;
  font-weight: 800;
}

.view-all:hover {
  color: #B9000E;
}

.view-all span {
  margin-left: 4px;
}

.table-wrapper {
  overflow-x: auto;
}

table {
  width: 100%;
  border-collapse: collapse;
  text-align: left;
  white-space: nowrap;
}

thead {
  background: #121212;
}

th {
  padding: 14px 17px;
  color: #FFFFFF;
  font-family: Impact, "Arial Black", sans-serif;
  font-size: 10px;
  font-weight: normal;
  letter-spacing: .8px;
}

td {
  padding: 14px 17px;
  border-bottom: 1px solid #D0D0D0;
  color: #333333;
  font-size: 11px;
}

tbody tr {
  transition: background .15s;
}

tbody tr:hover {
  background-color: #F5F4EE;
  background-image: radial-gradient(#D0D0D0 0.65px, transparent 0.65px);
  background-size: 5px 5px;
}

.invoice-cell {
  color: #E60012;
  font-family: monospace;
  font-weight: 800;
}

.customer-name {
  color: #121212;
  font-weight: 700;
}

.customer-phone {
  margin-top: 4px;
  color: #777777;
  font-size: 10px;
}

.payment-cell {
  color: #555555;
}

.amount-cell {
  color: #E60012;
  font-weight: 800;
}

.date-cell {
  color: #777777;
}

.status-badge {
  display: inline-block;
  padding: 5px 8px;
  border: 1px solid #121212;
  font-size: 9px;
  font-weight: 800;
  text-transform: uppercase;
}

.status-pending {
  color: #121212;
  background: #E5B52B;
}

.status-processing {
  color: #FFFFFF;
  background: #121212;
}

.status-shipped {
  color: #121212;
  background: #D8D8D8;
}

.status-completed {
  color: #FFFFFF;
  background: #E60012;
}

.status-cancelled {
  color: #FFFFFF;
  background: #555555;
}

.status-default {
  color: #121212;
  background: #F5F4EE;
}

.empty-state {
  padding: 45px 20px;
  text-align: center;
}

.empty-icon {
  margin-bottom: 10px;
  color: #E60012;
  font-size: 27px;
}

.empty-state strong,
.empty-state span {
  display: block;
}

.empty-state strong {
  color: #121212;
  font-size: 12px;
}

.empty-state span {
  margin-top: 5px;
  color: #777777;
  font-size: 11px;
}

.dashboard-footer {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  margin-top: 25px;
  padding: 16px 2px;
  border-top: 1px solid #121212;
  color: #777777;
  font-size: 9px;
  font-weight: 700;
  letter-spacing: .8px;
}

@media (max-width: 1100px) {
  .stats-grid,
  .actions-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 700px) {
  .dashboard-header {
    align-items: flex-start;
    flex-direction: column;
    padding: 20px;
  }

  .header-account {
    width: 100%;
    justify-content: space-between;
  }

  .dashboard-content {
    padding: 20px;
  }

  .welcome-panel {
    padding: 23px;
  }

  .welcome-panel h2 {
    font-size: 19px;
  }

  .welcome-decoration {
    right: -55px;
    opacity: .5;
  }

  .stats-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 10px;
  }

  .stat-card {
    padding: 14px;
  }

  .stat-card h3 {
    font-size: 19px;
  }

  .stat-label {
    font-size: 9px;
  }

  .actions-grid {
    grid-template-columns: 1fr;
  }

  .dashboard-footer {
    flex-direction: column;
  }
}

@media (max-width: 380px) {
  .stats-grid {
    grid-template-columns: 1fr;
  }
}
</style>
