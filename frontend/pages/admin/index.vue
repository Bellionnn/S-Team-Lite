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
        <template v-else>
          <ComicPanel tone="elevated" halftone class="store-summary">
            <h2 class="store-summary-title">{{ t('dashboard.storeSummary') }}</h2>
            <div class="ds-stats">
              <div class="ds-stat">
                <span class="ds-stat-label">{{ t('dashboard.revenue') }}</span>
                <strong class="ds-stat-value">{{ formatRupiah(stats.total_revenue) }}</strong>
              </div>
              <div class="ds-stat">
                <span class="ds-stat-label">{{ t('admin.totalOrders') }}</span>
                <strong class="ds-stat-value">{{ formatNumber(stats.total_transactions) }}</strong>
              </div>
              <div class="ds-stat">
                <span class="ds-stat-label">{{ t('dashboard.items') }}</span>
                <strong class="ds-stat-value">{{ formatNumber(stats.total_products) }}</strong>
              </div>
              <div class="ds-stat">
                <span class="ds-stat-label">{{ t('dashboard.users') }}</span>
                <strong class="ds-stat-value">{{ formatNumber(stats.total_users) }}</strong>
              </div>
              <div class="ds-stat">
                <span class="ds-stat-label">{{ t('dashboard.successful') }}</span>
                <strong class="ds-stat-value">{{ formatNumber(stats.successful_transactions || 0) }}</strong>
              </div>
              <div class="ds-stat">
                <span class="ds-stat-label">{{ t('dashboard.pendingTransactions') }}</span>
                <strong class="ds-stat-value">{{ formatNumber(stats.pending_transactions || 0) }}</strong>
              </div>
              <div class="ds-stat">
                <span class="ds-stat-label">{{ t('dashboard.cancelledTransactions') }}</span>
                <strong class="ds-stat-value">{{ formatNumber(stats.cancelled_transactions || 0) }}</strong>
              </div>
            </div>
          </ComicPanel>

          <ComicPanel tone="elevated" halftone class="analytics-panel">
            <div class="analytics-heading">
              <div>
                <span class="section-eyebrow">{{ t('dashboard.revenue').toUpperCase() }}</span>
                <h2 class="analytics-title">{{ t('dashboard.revenueAnalytics') }}</h2>
              </div>
              <div class="range-buttons" role="group" :aria-label="t('dashboard.revenueAnalytics')">
                <ComicButton
                  v-for="option in rangeOptions"
                  :key="option.value"
                  size="sm"
                  :variant="range === option.value ? 'primary' : 'ghost'"
                  @click="setRange(option.value)"
                >{{ option.label() }}</ComicButton>
              </div>
            </div>

            <p class="chart-detail" role="status">
              <template v-if="activeChartPoint">
                <strong>{{ activeChartPoint.label }}</strong>
                <span>{{ formatRupiah(activeChartPoint.revenue) }}</span>
                <span>{{ formatNumber(activeChartPoint.transactions) }} {{ t('admin.totalOrders') }}</span>
              </template>
              <template v-else>{{ t('dashboard.chartLoading') }}</template>
            </p>

            <div v-if="chartError" class="gs-error" role="alert">
              {{ t('common.loadFailed') }} <button type="button" @click="fetchStats">{{ t('catalog.tryAgain') }}</button>
            </div>

            <p v-else-if="chartLoading" class="chart-state" role="status">{{ t('dashboard.chartLoading') }}</p>

            <p v-else-if="chartIsEmpty" class="chart-state">{{ t('dashboard.chartEmpty') }}</p>

            <svg
              v-else
              class="admin-line-chart"
              viewBox="0 0 640 214"
              role="img"
              :aria-label="`${t('dashboard.revenueAnalytics')}: ${formatRupiah(chartTotalRevenue)}`"
            >
              <defs>
                <linearGradient id="admAreaFade" x1="0" y1="0" x2="0" y2="1">
                  <stop offset="0%" stop-color="var(--gs-color-accent)" stop-opacity="0.36" />
                  <stop offset="100%" stop-color="var(--gs-color-accent)" stop-opacity="0.03" />
                </linearGradient>
                <pattern id="admHalftoneDots" width="10" height="10" patternUnits="userSpaceOnUse">
                  <circle cx="2" cy="2" r="1.6" fill="var(--gs-color-accent)" opacity="0.4" />
                </pattern>
                <linearGradient id="admDotsFade" x1="0" y1="0" x2="0" y2="1">
                  <stop offset="0%" stop-color="#ffffff" />
                  <stop offset="100%" stop-color="#000000" />
                </linearGradient>
                <mask id="admDotsMask">
                  <rect x="36" y="20" width="568" height="156" fill="url(#admDotsFade)" />
                </mask>
                <clipPath id="admAreaClip">
                  <path :d="chartAreaPath" />
                </clipPath>
              </defs>
              <line x1="36" y1="71" x2="604" y2="71" class="adm-chart-grid" />
              <line x1="36" y1="106" x2="604" y2="106" class="adm-chart-grid" />
              <line x1="36" y1="141" x2="604" y2="141" class="adm-chart-grid" />
              <line x1="36" y1="176" x2="604" y2="176" class="adm-chart-axis" />
              <path :d="chartAreaPath" fill="url(#admAreaFade)" />
              <g clip-path="url(#admAreaClip)" mask="url(#admDotsMask)" aria-hidden="true">
                <rect x="36" y="20" width="568" height="156" fill="url(#admHalftoneDots)" />
              </g>
              <path :d="chartLinePath" fill="none" stroke="var(--gs-color-accent)" stroke-width="3.5" stroke-linecap="round" stroke-linejoin="round" />
              <text x="36" y="16" class="adm-chart-text adm-chart-text--max">{{ formatRupiah(chartMaxRevenue) }}</text>
              <g
                v-for="(point, index) in chartPoints"
                :key="point.period"
                tabindex="0"
                role="button"
                :aria-label="`${point.label}: ${formatRupiah(point.revenue)}, ${formatNumber(point.transactions)} ${t('admin.totalOrders')}`"
                @mouseenter="activePointIndex = index"
                @focus="activePointIndex = index"
                @click="activePointIndex = index"
              >
                <circle
                  :cx="point.x" :cy="point.y"
                  :r="activePointIndex === index ? 7 : 5"
                  class="adm-chart-point"
                >
                  <title>{{ point.label }}: {{ formatRupiah(point.revenue) }}</title>
                </circle>
                <text v-if="point.showLabel" :x="point.x" y="200" text-anchor="middle" class="adm-chart-text">{{ point.label }}</text>
              </g>
            </svg>
          </ComicPanel>

          <ComicPanel tone="elevated" halftone class="analytics-panel">
            <span class="section-eyebrow">{{ t('dashboard.transactionAnalytics').toUpperCase() }}</span>
            <h2 class="analytics-title">{{ t('dashboard.transactionAnalytics') }}</h2>
            <p v-if="!statusRows.length" class="chart-state">{{ t('dashboard.empty') }}</p>
            <div v-else class="status-rows">
              <div v-for="row in statusRows" :key="row.status" class="status-row">
                <span class="status-row-label">{{ row.label }}</span>
                <span class="status-row-track" aria-hidden="true">
                  <span class="status-row-fill" :style="{ width: `${row.percent}%` }"></span>
                </span>
                <strong class="status-row-count">{{ formatNumber(row.count) }} ({{ row.percent }}%)</strong>
              </div>
            </div>
          </ComicPanel>

          <ComicPanel tone="elevated" halftone class="analytics-panel">
            <span class="section-eyebrow">{{ t('payment.methodSummary').toUpperCase() }}</span>
            <h2 class="analytics-title">{{ t('payment.methodSummary') }}</h2>
            <div class="payment-summary-stats">
              <div class="ds-stat">
                <span class="ds-stat-label">{{ t('payment.awaiting') }}</span>
                <strong class="ds-stat-value">{{ formatNumber(manualAwaitingVerification) }}</strong>
              </div>
              <div class="ds-stat">
                <span class="ds-stat-label">{{ t('refund.completedInfo') }}</span>
                <strong class="ds-stat-value">{{ formatRupiah(refundSummary.total_refunded_amount || 0) }}</strong>
              </div>
              <div class="ds-stat">
                <span class="ds-stat-label">{{ t('refund.history') }}</span>
                <strong class="ds-stat-value">{{ formatNumber(refundSummary.completed || 0) }}</strong>
              </div>
            </div>
            <p v-if="!paymentMethodSummary.length" class="chart-state">{{ t('dashboard.empty') }}</p>
            <div v-else class="status-rows">
              <div v-for="row in paymentMethodSummary" :key="row.payment_method" class="status-row">
                <span class="status-row-label">{{ paymentLabel(row.payment_method) }}</span>
                <span class="status-row-track" aria-hidden="true">
                  <span class="status-row-fill" :style="{ width: `${paymentMethodPercent(row)}%` }"></span>
                </span>
                <strong class="status-row-count">{{ formatNumber(row.count) }} · {{ formatRupiah(row.paid_revenue) }}</strong>
              </div>
            </div>
          </ComicPanel>

          <ComicPanel tone="elevated" halftone class="analytics-panel">
            <span class="section-eyebrow">{{ t('dashboard.topSelling').toUpperCase() }}</span>
            <h2 class="analytics-title">{{ t('dashboard.topSelling') }}</h2>
            <p v-if="!topSellingGames.length" class="chart-state">{{ t('dashboard.empty') }}</p>
            <ol v-else class="top-games">
              <li v-for="(game, index) in topSellingGames" :key="`${game.game_id}-${game.game_name}`" class="top-game-row">
                <span class="top-game-rank">{{ index + 1 }}</span>
                <span class="top-game-cover">
                  <img v-if="game.cover_image_url" :src="game.cover_image_url" :alt="game.game_name" loading="lazy" />
                  <span v-else>{{ game.game_name.trim().charAt(0).toUpperCase() }}</span>
                </span>
                <NuxtLink v-if="game.slug" class="top-game-name" :to="`/games/${game.slug}`">{{ game.game_name }}</NuxtLink>
                <span v-else class="top-game-name">{{ game.game_name }}</span>
                <span class="top-game-units">{{ formatNumber(game.units_sold) }} {{ t('dashboard.unitsSold') }}</span>
                <strong class="top-game-revenue">{{ formatRupiah(game.revenue) }}</strong>
              </li>
            </ol>
          </ComicPanel>
        </template>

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
                <th>{{ t('admin.games').toUpperCase() }}</th>
                <th>{{ t('gameCheckout.payment') }}</th>
                <th>{{ t('dashboard.amount') }}</th>
                <th>{{ t('gameCheckout.status').toUpperCase() }}</th>
                <th>{{ t('dashboard.date') }}</th>
                </tr>
              </thead>
              <tbody>
              <tr v-for="transaction in recentTransactions" :key="transaction.id">
                <td class="invoice-cell"><NuxtLink to="/admin/game-transaksi" class="invoice-link">{{ transaction.invoice_number }}</NuxtLink></td>
                  <td>
                  <div class="customer-name">{{ transaction.customer_name }}</div>
                  <div class="customer-phone">{{ transaction.customer_phone }}</div>
                  </td>
                <td class="game-cell">{{ transaction.game_name || '-' }}</td>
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
                  <td colspan="7" class="empty-state">
                    <div class="empty-icon">▤</div>
                    <strong>{{ t('dashboard.empty') }}</strong>
                    <span>{{ t('dashboard.emptyHint') }}</span>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </section>

        <section class="alerts-panel" aria-labelledby="system-alerts-title">
          <span class="section-eyebrow">{{ t('dashboard.systemAlerts').toUpperCase() }}</span>
          <h2 id="system-alerts-title" class="analytics-title">{{ t('dashboard.systemAlerts') }}</h2>
          <p v-if="!systemAlerts.length" class="alerts-ok">{{ t('dashboard.noAlerts') }}</p>
          <ul v-else class="alerts-list">
            <li v-for="alert in systemAlerts" :key="alert.type" class="alert-row">
              <span>{{ alertLabel(alert.type) }}</span>
              <strong>{{ formatNumber(alert.count) }}</strong>
            </li>
          </ul>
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
import ComicButton from '~/components/comic/ComicButton.vue'
import ComicPanel from '~/components/comic/ComicPanel.vue'
import { useFormat } from '~/composables/useFormat'

const authStore = useAuthStore()
const { apiFetch } = useApi()
const { formatRupiah, formatDate: transactionDate, paymentLabel, formatNumber, locale } = useFormat()
const { t } = useLanguage()
const failed = ref(false)
const loaded = ref(false)

const statusLabel = (status: string) => {
  switch (status) {
    case 'pending': return t('status.pending')
    case 'paid': return t('status.paid')
    case 'processing': return t('orders.tabProcessing')
    case 'shipped': return t('orders.tabShipped')
    case 'completed': return t('orders.tabCompleted')
    case 'cancelled': return t('status.cancelled')
    case 'failed': return t('status.failed')
    case 'refunded': return t('status.refunded')
    case 'expired': return t('status.expired')
    default: return status
  }
}

const stats = ref({
  total_revenue: 0,
  total_transactions: 0,
  total_products: 0,
  total_users: 0,
  successful_transactions: 0,
  pending_transactions: 0,
  failed_transactions: 0,
  cancelled_transactions: 0,
  refunded_transactions: 0,
  expired_transactions: 0
})
const recentTransactions = ref<any[]>([])

type RevenuePoint = { period: string; revenue: number; transactions: number }
const revenueSeries = ref<RevenuePoint[]>([])
const transactionStatuses = ref<Array<{ status: string; count: number }>>([])
const topSellingGames = ref<Array<{ game_id: number; game_name: string; slug: string; cover_image_url: string; units_sold: number; revenue: number }>>([])
const systemAlerts = ref<Array<{ type: string; count: number }>>([])
const paymentMethodSummary = ref<Array<{ payment_method: string; count: number; paid_revenue: number }>>([])
const manualAwaitingVerification = ref(0)
const refundSummary = ref<Record<string, number>>({})

const paymentMethodPercent = (row: { count: number }) => {
  const max = Math.max(1, ...paymentMethodSummary.value.map(item => item.count))
  return Math.round((row.count / max) * 100)
}

const range = ref('30d')
const rangeOptions = [
  { value: '7d', label: () => t('dashboard.range7d') },
  { value: '30d', label: () => t('dashboard.range30d') },
  { value: '90d', label: () => t('dashboard.range90d') },
  { value: '12m', label: () => t('dashboard.range12m') }
]
const chartLoading = ref(false)
const chartError = ref(false)
const activePointIndex = ref(-1)
let statsSeq = 0

const formatPeriod = (period: string) => {
  if (period.length === 7) {
    const date = new Date(`${period}-01T00:00:00`)
    if (!Number.isNaN(date.getTime())) {
      return new Intl.DateTimeFormat(locale.value, { month: 'short', year: 'numeric' }).format(date)
    }
  }
  const date = new Date(`${period}T00:00:00`)
  if (Number.isNaN(date.getTime())) return period
  return new Intl.DateTimeFormat(locale.value, { day: 'numeric', month: 'short' }).format(date)
}

const chartMaxRevenue = computed(() => Math.max(1, ...revenueSeries.value.map(point => point.revenue)))
const chartTotalRevenue = computed(() => revenueSeries.value.reduce((sum, point) => sum + point.revenue, 0))
const chartIsEmpty = computed(() => revenueSeries.value.length === 0 || revenueSeries.value.every(point => point.revenue === 0))

const chartPoints = computed(() => {
  const left = 36
  const right = 604
  const baseline = 176
  const points = revenueSeries.value
  const step = Math.max(1, Math.ceil(points.length / 6))
  return points.map((point, index) => ({
    ...point,
    label: formatPeriod(point.period),
    showLabel: index % step === 0 || index === points.length - 1,
    x: left + index * ((right - left) / Math.max(points.length - 1, 1)),
    y: baseline - (point.revenue / chartMaxRevenue.value) * 140
  }))
})

const activeChartPoint = computed(() =>
  chartPoints.value[activePointIndex.value] || chartPoints.value[chartPoints.value.length - 1] || null
)

const chartLinePath = computed(() => {
  const pts = chartPoints.value
  if (pts.length < 2) return ''
  const fmt = (n: number) => n.toFixed(1)
  let d = `M ${fmt(pts[0].x)} ${fmt(pts[0].y)}`
  for (let i = 0; i < pts.length - 1; i++) {
    const p0 = pts[Math.max(i - 1, 0)]
    const p1 = pts[i]
    const p2 = pts[i + 1]
    const p3 = pts[Math.min(i + 2, pts.length - 1)]
    const c1x = p1.x + (p2.x - p0.x) / 6
    const c1y = p1.y + (p2.y - p0.y) / 6
    const c2x = p2.x - (p3.x - p1.x) / 6
    const c2y = p2.y - (p3.y - p1.y) / 6
    d += ` C ${fmt(c1x)} ${fmt(c1y)}, ${fmt(c2x)} ${fmt(c2y)}, ${fmt(p2.x)} ${fmt(p2.y)}`
  }
  return d
})

const chartAreaPath = computed(() => {
  const pts = chartPoints.value
  if (pts.length < 2) return ''
  return `${chartLinePath.value} L ${pts[pts.length - 1].x} 176 L ${pts[0].x} 176 Z`
})

const knownStatuses = ['paid', 'pending', 'cancelled', 'failed', 'refunded', 'expired']
const statusRows = computed(() => {
  const byStatus = new Map(transactionStatuses.value.map(row => [row.status, row.count]))
  const total = [...byStatus.values()].reduce((sum, count) => sum + count, 0)
  const all = new Set([...knownStatuses, ...byStatus.keys()])
  return [...all]
    .map(status => {
      const count = byStatus.get(status) || 0
      return {
        status,
        label: statusLabel(status),
        count,
        percent: total > 0 ? Math.round((count / total) * 100) : 0
      }
    })
    .sort((a, b) => b.count - a.count)
})

const alertLabel = (type: string) => {
  switch (type) {
    case 'pending_stale': return t('dashboard.alertPendingStale')
    case 'failed_transactions': return t('dashboard.alertFailed')
    default: return type
  }
}

const getStatusBadgeClass = (status: string) => {
  switch (status) {
    case 'pending': return 'status-pending'
    case 'paid': return 'status-completed'
    case 'processing': return 'status-processing'
    case 'shipped': return 'status-shipped'
    case 'completed': return 'status-completed'
    case 'cancelled': return 'status-cancelled'
    case 'failed': return 'status-cancelled'
    case 'refunded': return 'status-processing'
    case 'expired': return 'status-pending'
    default: return 'status-default'
  }
}

async function fetchStats() {
  failed.value = false
  chartError.value = false
  if (!authStore.isAuthenticated || !authStore.isAdmin) {
    navigateTo('/admin/login')
    return
  }

  const seq = ++statsSeq
  chartLoading.value = true
  try {
    const res: any = await apiFetch(`/admin/stats?range=${range.value}`)
    if (seq !== statsSeq) return
    stats.value = { ...stats.value, ...(res.stats || {}) }
    recentTransactions.value = res.recent_transactions || []
    revenueSeries.value = res.revenue_series || []
    transactionStatuses.value = res.transaction_statuses || []
    topSellingGames.value = res.top_selling_games || []
    systemAlerts.value = res.system_alerts || []
    paymentMethodSummary.value = res.payment_method_summary || []
    manualAwaitingVerification.value = res.manual_awaiting_verification || 0
    refundSummary.value = res.refund_summary || {}
    activePointIndex.value = -1
    loaded.value = true
  } catch (err) {
    if (seq !== statsSeq) return
    failed.value = true
    chartError.value = true
    console.error('Error stats:', err)
  } finally {
    if (seq === statsSeq) chartLoading.value = false
  }
}

function setRange(nextRange: string) {
  if (range.value === nextRange) return
  range.value = nextRange
  void fetchStats()
}

onMounted(fetchStats)
</script>

<style scoped>
.admin-dashboard {
  --gs-admin-accent-text: var(--gs-color-accent);
  min-height: 100vh;
  display: flex;
  background-color: var(--gs-color-background);
  background-image: radial-gradient(rgba(42, 43, 46, 0.06) 1.1px, transparent 1.5px);
  background-size: 11px 11px;
  color: var(--gs-color-text);
}

.dashboard-main {
  min-width: 0;
  flex: 1;
  background: var(--gs-color-background);
}

.dashboard-header {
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

.header-eyebrow,
.section-eyebrow,
.welcome-label {
  color: var(--gs-admin-accent-text) !important;
  font-size: 10px;
  font-weight: 800;
  letter-spacing: 1.7px;
}

.dashboard-header h1 {
  margin-top: 5px;
  color: var(--gs-color-text);
  font-family: Impact, "Arial Black", sans-serif;
  font-size: 23px;
  font-weight: normal;
}

.dashboard-header p {
  margin-top: 3px;
  color: var(--gs-color-text-muted);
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
  border: 1px solid var(--gs-color-border);
  color: var(--gs-color-text);
  background: var(--gs-color-surface-raised);
  font-size: 11px;
  font-weight: 700;
}

.status-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: var(--gs-color-secondary);
}

.account-info {
  gap: 10px;
}

.account-avatar {
  width: 36px;
  height: 36px;
  display: grid;
  place-items: center;
  background: var(--gs-color-accent);
  color: var(--gs-color-text-on-accent);
  border: 1px solid var(--gs-color-border);
  font-family: Impact, "Arial Black", sans-serif;
}

.account-info strong,
.account-info span {
  display: block;
}

.account-info strong {
  color: var(--gs-color-text);
  font-size: 12px;
}

.account-info span {
  margin-top: 3px;
  color: var(--gs-color-text-muted);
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
  border: 1.5px solid var(--gs-color-border);
  background-color: var(--gs-color-surface-raised);
  background-image: radial-gradient(var(--gs-color-border) 0.8px, transparent 0.8px);
  background-size: 7px 7px;
  box-shadow: 6px 6px 0 rgba(42, 43, 46, 0.18);
}

.welcome-panel h2 {
  margin-top: 9px;
  color: var(--gs-color-text);
  font-family: Impact, "Arial Black", sans-serif;
  font-size: 23px;
  font-weight: normal;
}

.welcome-panel p {
  margin-top: 6px;
  color: var(--gs-color-text-muted);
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
  border: 1px solid var(--gs-color-border);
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
  color: var(--gs-color-primary);
  font-family: Impact, "Arial Black", sans-serif;
  font-size: 70px;
  opacity: .55;
}

.store-summary {
  margin-top: 22px;
}

.store-summary-title {
  margin: 0;
  color: var(--gs-color-text);
  font-family: Impact, "Arial Black", sans-serif;
  font-size: 17px;
  font-weight: normal;
}

.ds-stats {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(160px, 1fr));
  gap: 1rem;
  margin-top: 1rem;
}

.ds-stat {
  min-width: 0;
  padding-top: 0.9rem;
  border-top: 1px solid var(--gs-color-border);
}

.ds-stat-label {
  display: block;
  color: var(--gs-color-text-muted);
  font-size: 0.72rem;
  font-weight: 700;
  letter-spacing: 0.14em;
  text-transform: uppercase;
  line-height: 1.4;
}

.ds-stat-value {
  display: block;
  margin-top: 0.35rem;
  overflow-wrap: anywhere;
  color: var(--gs-color-text);
  font-family: var(--gs-font-display);
  font-size: 1.35rem;
  font-weight: normal;
}

.action-icon {
  display: grid;
  place-items: center;
  flex-shrink: 0;
  border: 1px solid var(--gs-color-border);
}

.action-icon svg {
  width: 21px;
  height: 21px;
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
  color: var(--gs-color-text);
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
  border: 1.5px solid var(--gs-color-border);
  border-radius: var(--gs-radius-card);
  background: var(--gs-color-surface-raised);
  box-shadow: 5px 5px 0 rgba(42, 43, 46, 0.16);
  transition: border-color .2s, background .2s, transform .2s;
}

.action-card:hover {
  transform: translateY(-2px);
  border-color: var(--gs-color-secondary);
  background-color: var(--gs-color-surface-muted);
  background-image: radial-gradient(var(--gs-color-border) 0.7px, transparent 0.7px);
  background-size: 5px 5px;
}

.action-icon {
  width: 39px;
  height: 39px;
  color: var(--gs-color-secondary);
  background: var(--gs-color-surface-muted);
}

.game-action {
  color: var(--gs-color-secondary);
  background: var(--gs-color-surface-muted);
}

.genre-action {
  color: var(--gs-color-secondary);
  background: var(--gs-color-surface-muted);
}

.order-action {
  color: var(--gs-color-secondary);
  background: var(--gs-color-surface-muted);
}

.promo-action {
  color: var(--gs-color-secondary);
  background: var(--gs-color-surface-muted);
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
  color: var(--gs-color-text);
  font-family: Impact, "Arial Black", sans-serif;
  font-size: 11px;
  font-weight: normal;
}

.action-copy span {
  margin-top: 5px;
  color: var(--gs-color-text-muted);
  font-size: 10px;
  line-height: 1.4;
}

.action-arrow {
  color: var(--gs-admin-accent-text);
  font-size: 18px;
}

.transactions-panel {
  margin-top: 32px;
  overflow: hidden;
  box-shadow: 6px 6px 0 rgba(42, 43, 46, 0.18);
  border: 1.5px solid var(--gs-color-border);
  border-radius: var(--gs-radius-card);
  background: var(--gs-color-surface-raised);
}

.panel-heading {
  padding: 20px 22px;
  border-bottom: 1.5px solid var(--gs-color-border);
  background: var(--gs-color-surface);
}

.view-all {
  color: var(--gs-admin-accent-text);
  font-size: 11px;
  font-weight: 800;
}

.view-all:hover {
  color: var(--gs-color-accent);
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
  background: var(--gs-color-surface-muted);
  box-shadow: inset 0 -3px 0 var(--gs-color-accent);
}

th {
  padding: 14px 17px;
  color: var(--gs-color-text);
  font-family: Impact, "Arial Black", sans-serif;
  font-size: 10px;
  font-weight: normal;
  letter-spacing: .8px;
}

td {
  padding: 14px 17px;
  border-bottom: 1px solid var(--gs-color-border);
  color: var(--gs-color-text);
  font-size: 11px;
}

tbody tr {
  transition: background .15s;
}

tbody tr:hover {
  background-color: var(--gs-color-surface-muted);
  background-image: radial-gradient(var(--gs-color-border) 0.65px, transparent 0.65px);
  background-size: 5px 5px;
}

.invoice-cell {
  color: var(--gs-admin-accent-text);
  font-family: monospace;
  font-weight: 800;
}

.customer-name {
  color: var(--gs-color-text);
  font-weight: 700;
}

.customer-phone {
  margin-top: 4px;
  color: var(--gs-color-text-muted);
  font-size: 10px;
}

.payment-cell {
  color: var(--gs-color-text-muted);
}

.amount-cell {
  color: var(--gs-admin-accent-text);
  font-weight: 800;
}

.date-cell {
  color: var(--gs-color-text-muted);
}

.status-badge {
  display: inline-block;
  padding: 5px 8px;
  border: 1px solid var(--gs-color-border);
  font-size: 9px;
  font-weight: 800;
  text-transform: uppercase;
}

.status-pending {
  color: var(--gs-color-text);
  background: color-mix(in srgb, var(--gs-color-warning) 20%, var(--gs-color-surface-raised));
}

.status-processing {
  color: var(--gs-color-primary);
  background: color-mix(in srgb, var(--gs-color-primary) 12%, var(--gs-color-surface-raised));
}

.status-shipped {
  color: var(--gs-color-primary);
  background: var(--gs-color-secondary);
}

.status-completed {
  color: var(--gs-color-text-on-accent);
  background: var(--gs-color-primary);
}

.status-cancelled {
  color: var(--gs-color-danger);
  background: var(--gs-color-surface-muted);
}

.status-default {
  color: var(--gs-color-text);
  background: var(--gs-color-surface-muted);
}

.empty-state {
  padding: 45px 20px;
  text-align: center;
}

.empty-icon {
  margin-bottom: 10px;
  color: var(--gs-admin-accent-text);
  font-size: 27px;
}

.empty-state strong,
.empty-state span {
  display: block;
}

.empty-state strong {
  color: var(--gs-color-text);
  font-size: 12px;
}

.empty-state span {
  margin-top: 5px;
  color: var(--gs-color-text-muted);
  font-size: 11px;
}

.dashboard-footer {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  margin-top: 25px;
  padding: 16px 2px;
  border-top: 1px solid var(--gs-color-border);
  color: var(--gs-color-text-muted);
  font-size: 9px;
  font-weight: 700;
  letter-spacing: .8px;
}

@media (max-width: 1100px) {
  .actions-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .ds-stats {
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

  .ds-stats {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 1rem;
  }

  .ds-stat {
    padding-top: 0.9rem;
  }

  .ds-stat-value {
    font-size: 19px;
  }

  .actions-grid {
    grid-template-columns: 1fr;
  }

  .dashboard-footer {
    flex-direction: column;
  }
}

@media (max-width: 380px) {
  .ds-stats {
    grid-template-columns: 1fr;
  }
}

/* Stage H — analytics panels (design-system chart language, light theme) */
.analytics-panel {
  margin-top: 22px;
}

.analytics-heading {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
}

.analytics-title {
  margin: 5px 0 0;
  color: var(--gs-color-text);
  font-family: Impact, "Arial Black", sans-serif;
  font-size: 17px;
  font-weight: normal;
}

.range-buttons {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.chart-detail {
  display: flex;
  align-items: baseline;
  flex-wrap: wrap;
  gap: 14px;
  min-height: 1.5em;
  margin: 14px 0 0;
  padding-top: 12px;
  border-top: 1px solid var(--gs-color-border);
  color: var(--gs-color-text-muted);
  font-size: 12px;
}

.chart-detail strong {
  color: var(--gs-color-text);
  font-family: var(--gs-font-heading);
}

.chart-state {
  margin: 0;
  padding: 28px 16px;
  color: var(--gs-color-text-muted);
  font-size: 12px;
  text-align: center;
}

.admin-line-chart {
  display: block;
  width: 100%;
  height: auto;
  margin-top: 0.9rem;
}

.adm-chart-grid {
  stroke: var(--gs-color-border);
  stroke-width: 1;
  stroke-dasharray: 4 6;
}

.adm-chart-axis {
  stroke: var(--gs-color-text);
  stroke-width: 1.5;
}

.adm-chart-text {
  fill: var(--gs-color-text-muted);
  font-size: 13px;
}

.adm-chart-text--max {
  font-family: var(--gs-font-heading);
  font-weight: 700;
}

.adm-chart-point {
  fill: var(--gs-color-accent);
  stroke: var(--gs-color-text);
  stroke-width: 2;
  cursor: pointer;
}

.admin-line-chart g:focus-visible {
  outline: none;
}

.admin-line-chart g:focus-visible .adm-chart-point {
  stroke: var(--gs-color-primary);
  stroke-width: 3;
}

.status-rows {
  display: flex;
  flex-direction: column;
  gap: 10px;
  margin-top: 16px;
}

.status-row {
  display: grid;
  grid-template-columns: 150px minmax(0, 1fr) auto;
  align-items: center;
  gap: 12px;
}

.status-row-label {
  color: var(--gs-color-text);
  font-size: 11px;
  font-weight: 800;
  letter-spacing: 0.06em;
  text-transform: uppercase;
}

.status-row-track {
  height: 12px;
  overflow: hidden;
  border: 1px solid var(--gs-color-border);
  border-radius: 999px;
  background: var(--gs-color-surface-muted);
}

.status-row-fill {
  display: block;
  height: 100%;
  background: var(--gs-color-primary);
  transition: width 280ms var(--gs-ease, ease);
}

.status-row-count {
  min-width: 92px;
  color: var(--gs-color-text-muted);
  font-size: 11px;
  text-align: right;
}

.top-games {
  display: flex;
  flex-direction: column;
  gap: 8px;
  margin: 16px 0 0;
  padding: 0;
  list-style: none;
}

.top-game-row {
  display: grid;
  grid-template-columns: 34px 72px minmax(0, 1fr) auto auto;
  align-items: center;
  gap: 12px;
  padding: 8px 10px;
  border: 1px solid var(--gs-color-border);
  border-radius: var(--gs-radius-card);
  background: var(--gs-color-surface);
}

.top-game-rank {
  display: grid;
  place-items: center;
  width: 30px;
  height: 30px;
  color: var(--gs-color-text-on-accent);
  background: var(--gs-color-accent);
  border: 1px solid var(--gs-color-text);
  border-radius: 10px;
  font-family: var(--gs-font-display);
  font-size: 14px;
}

.top-game-cover {
  width: 72px;
  height: 42px;
  overflow: hidden;
  border: 1px solid var(--gs-color-border);
  border-radius: 8px;
  background: var(--gs-color-surface-muted);
  display: grid;
  place-items: center;
}

.top-game-cover img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  display: block;
}

.top-game-cover span {
  color: var(--gs-color-text-muted);
  font-family: var(--gs-font-display);
}

.top-game-name {
  min-width: 0;
  overflow: hidden;
  color: var(--gs-color-text);
  font-family: var(--gs-font-heading);
  font-size: 13px;
  font-weight: 700;
  text-decoration: none;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.top-game-name:hover {
  color: var(--gs-color-accent);
}

.top-game-units {
  color: var(--gs-color-text-muted);
  font-size: 11px;
  white-space: nowrap;
}

.top-game-revenue {
  color: var(--gs-color-accent);
  font-size: 12px;
  white-space: nowrap;
}

.alerts-panel {
  margin-top: 32px;
  padding: 20px 22px;
  border: 1.5px solid var(--gs-color-border);
  border-radius: var(--gs-radius-card);
  background: var(--gs-color-surface-raised);
  box-shadow: 6px 6px 0 rgba(42, 43, 46, 0.18);
}

.alerts-ok {
  margin: 14px 0 0;
  padding: 12px 14px;
  border: 1px solid var(--gs-color-secondary);
  border-radius: var(--gs-radius-btn);
  background: var(--gs-color-surface-muted);
  color: var(--gs-color-text);
  font-size: 12px;
  font-weight: 700;
}

.alerts-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
  margin: 14px 0 0;
  padding: 0;
  list-style: none;
}

.alert-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 14px;
  padding: 11px 14px;
  border: 1px solid var(--gs-color-warning);
  border-left: 5px solid var(--gs-color-warning);
  border-radius: var(--gs-radius-btn);
  background: color-mix(in srgb, var(--gs-color-warning) 12%, var(--gs-color-surface-raised));
  color: var(--gs-color-text);
  font-size: 12px;
}

.alert-row strong {
  color: var(--gs-color-accent);
  font-family: var(--gs-font-display);
  font-size: 16px;
}

.payment-summary-stats {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(170px, 1fr));
  gap: 12px;
  margin-top: 16px;
}

.invoice-link {
  color: inherit;
  text-decoration: none;
}

.invoice-link:hover {
  text-decoration: underline;
}

.game-cell {
  max-width: 220px;
  overflow: hidden;
  color: var(--gs-color-text-muted);
  text-overflow: ellipsis;
}

@media (max-width: 700px) {
  .status-row {
    grid-template-columns: 104px minmax(0, 1fr);
  }

  .status-row-count {
    grid-column: 2;
    min-width: 0;
    text-align: left;
  }

  .top-game-row {
    grid-template-columns: 30px 56px minmax(0, 1fr) auto;
  }

  .top-game-units {
    display: none;
  }

  .top-game-cover {
    width: 56px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .status-row-fill {
    transition: none;
  }
}
</style>

