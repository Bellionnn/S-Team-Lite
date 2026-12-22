<template>
  <div class="rewards-page">
    <header class="page-header">
      <div>
        <span class="eyebrow">{{ t('rewards.eyebrow') }}</span>
        <h1>{{ t('rewards.title') }}</h1>
        <p>{{ t('rewards.subtitle') }}</p>
      </div>
      <ComicButton variant="cream" size="sm" to="/">{{ t('support.backHome') }}</ComicButton>
    </header>

    <main class="page-content">
      <p v-if="loading" class="loading-state" role="status">{{ t('rewards.loading') }}</p>

      <section class="summary-grid">
        <article class="summary-card">
          <span class="summary-label">{{ t('rewards.currentBalance') }}</span>
          <strong v-if="accountError" class="balance-value error-text">{{ accountError }}</strong>
          <strong v-else-if="loading" class="balance-value">…</strong>
          <strong v-else-if="account" class="balance-value">{{ account.balance }}</strong>
          <strong v-else class="balance-value">0</strong>
        </article>

        <article class="summary-card">
          <span class="summary-label">{{ t('rewards.lifetimeEarned') }}</span>
          <strong v-if="accountError">{{ accountError }}</strong>
          <strong v-else-if="loading">…</strong>
          <strong v-else-if="account">{{ account.lifetime_earned }}</strong>
          <strong v-else>0</strong>
        </article>

        <article class="summary-card">
          <span class="summary-label">{{ t('rewards.lifetimeSpent') }}</span>
          <strong v-if="accountError">{{ accountError }}</strong>
          <strong v-else-if="loading">…</strong>
          <strong v-else-if="account">{{ account.lifetime_redeemed }}</strong>
          <strong v-else>0</strong>
        </article>

        <article class="summary-card earn-rate-card">
          <span class="summary-label">{{ t('rewards.earnRate') }}</span>
          <small>{{ t('rewards.earnRateDesc') }}</small>
        </article>
      </section>

      <section class="rewards-panel">
        <div class="panel-heading">
          <div>
            <span class="eyebrow">{{ t('rewards.ledgerTitle') }}</span>
            <h2>{{ t('rewards.ledgerTitle') }}</h2>
          </div>
        </div>

        <div class="table-wrapper">
          <div v-if="loading" class="loading-state-inline">{{ t('rewards.loading') }}</div>
          <div v-else-if="ledgerError" class="error-state">{{ ledgerError }}</div>
          <table v-if="!loading && !ledgerError && ledger.length > 0">
            <thead>
              <tr>
                <th class="id-column">ID</th>
                <th>{{ t('rewards.ledgerType').toUpperCase() }}</th>
                <th>{{ t('rewards.ledgerPoints').toUpperCase() }}</th>
                <th>{{ t('rewards.ledgerBalance').toUpperCase() }}</th>
                <th>{{ t('rewards.ledgerDescription').toUpperCase() }}</th>
                <th>{{ t('rewards.ledgerDate').toUpperCase() }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="entry in ledger" :key="entry.id">
                <td class="id-cell">#{{ entry.id }}</td>
                <td>
                  <span class="ledger-type-badge" :class="ledgerTypeClass(entry.type)">
                    {{ ledgerTypeLabel(entry.type) }}
                  </span>
                </td>
                <td class="ledger-points" :class="entry.amount >= 0 ? 'positive' : 'negative'">
                  {{ entry.amount >= 0 ? '+' : '' }}{{ entry.amount }}
                </td>
                <td>{{ entry.balance_after }}</td>
                <td>{{ entry.description }}</td>
                <td class="date-cell">{{ formatDate(entry.created_at) }}</td>
              </tr>
            </tbody>
          </table>

          <p v-else-if="!loading && !ledgerError" class="empty-state">{{ t('rewards.ledgerEmpty') }}</p>
        </div>
      </section>

      <section class="rewards-panel">
        <div class="panel-heading">
          <div>
            <span class="eyebrow">{{ t('rewards.catalogTitle') }}</span>
            <h2>{{ t('rewards.catalogTitle') }}</h2>
          </div>
        </div>

        <div v-if="loading" class="loading-state-inline">{{ t('rewards.loading') }}</div>
        <div v-else-if="itemsError" class="error-state">{{ itemsError }}</div>
        <div class="rewards-catalog" v-if="!loading && !itemsError && items.length > 0">
          <article v-for="item in items" :key="item.id" class="reward-card">
            <div class="reward-card-header">
              <div class="reward-type-badge" :class="item.reward_type">
                {{ t(`rewards.itemType.${item.reward_type}`) }}
              </div>
              <h3 class="reward-name">{{ item.name }}</h3>
            </div>

            <p v-if="item.description" class="reward-description">{{ item.description }}</p>

            <div class="reward-meta">
              <div class="reward-meta-item">
                <span class="reward-meta-label">{{ t('rewards.itemCostLabel') }}</span>
                <strong class="reward-cost">
                  {{ Number(item.points_cost || 0).toLocaleString('id-ID') }} {{ t('rewards.points') }}
                </strong>
              </div>
              <div class="reward-meta-item">
                <span class="reward-meta-label">{{ t('rewards.itemStockLabel') }}</span>
                <strong class="reward-stock" :class="{ unlimited: item.stock === 0 }">
                  {{ item.stock === 0 ? t('rewards.itemStockUnlimited') : `${item.stock} available` }}
                </strong>
              </div>
            </div>

            <div v-if="item.reward_type === 'voucher' && rewardMetadata(item).discount_value" class="reward-voucher-info">
              {{ t('rewards.itemVoucherInfo', { 
                value: rewardMetadata(item).discount_type === 'percentage'
                  ? rewardMetadata(item).discount_value + '%'
                  : formatRupiah(rewardMetadata(item).discount_value),
                minSpend: Number(rewardMetadata(item).minimum_spend || 0).toLocaleString('id-ID')
              }) }}
            </div>

            <div v-if="item.reward_type === 'badge' && (rewardMetadata(item).name || item.name)" class="reward-badge-info">
              {{ t('rewards.itemBadgeInfo', { name: rewardMetadata(item).name || item.name }) }}
              <img v-if="rewardMetadata(item).image_url || item.image_url" :src="rewardMetadata(item).image_url || item.image_url" alt="" class="badge-image" />
            </div>

            <div class="reward-actions">
              <ComicButton
                variant="primary"
                size="sm"
                :disabled="redeemingId === item.id || !canRedeem(item)"
                @click="openRedeemConfirm(item)"
              >
                {{ redeemingId === item.id ? t('rewards.redeeming') : t('rewards.redeem') }}
              </ComicButton>
            </div>

            <p v-if="!canRedeem(item) && account" class="redeem-disabled-reason">
              {{ item.stock !== 0 && item.stock <= 0 ? t('rewards.outOfStock') : t('rewards.insufficientPoints') }}
            </p>
          </article>
        </div>

        <p v-else-if="!loading && !itemsError" class="empty-state">{{ t('rewards.catalogEmpty') }}</p>
      </section>

      <section class="rewards-panel">
        <div class="panel-heading">
          <div>
            <span class="eyebrow">{{ t('rewards.redemptionsTitle') }}</span>
            <h2>{{ t('rewards.redemptionsTitle') }}</h2>
          </div>
        </div>

        <div class="table-wrapper">
          <div v-if="loading" class="loading-state-inline">{{ t('rewards.loading') }}</div>
          <div v-else-if="redemptionsError" class="error-state">{{ redemptionsError }}</div>
          <table v-if="!loading && !redemptionsError && redemptions.length > 0">
            <thead>
              <tr>
                <th class="id-column">ID</th>
                <th>{{ t('rewards.redemptionItem').toUpperCase() }}</th>
                <th>{{ t('rewards.redemptionCost').toUpperCase() }}</th>
                <th>{{ t('rewards.redemptionVoucherCode').toUpperCase() }}</th>
                <th>{{ t('rewards.redemptionStatus').toUpperCase() }}</th>
                <th>{{ t('rewards.redemptionDate').toUpperCase() }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="redemption in redemptions" :key="redemption.id">
                <td class="id-cell">#{{ redemption.id }}</td>
                <td>{{ redemption.reward?.name || '—' }}</td>
                <td>{{ redemption.points_spent }}</td>
                <td>{{ redemption.issued_voucher?.code || '—' }}</td>
                <td>
                  <span class="status-badge" :class="redemptionStatusClass(redemption.status)">
                    {{ t(`rewards.redemption.${redemption.status}`) }}
                  </span>
                </td>
                <td class="date-cell">{{ formatDate(redemption.created_at) }}</td>
              </tr>
            </tbody>
          </table>

          <p v-else-if="!loading && !redemptionsError" class="empty-state">{{ t('rewards.redemptionsEmpty') }}</p>
        </div>
      </section>
    </main>

    <footer class="page-footer">
      <span>{{ t('header.brand') }}</span>
      <span>{{ t('header.storeHome') }}</span>
    </footer>

    <div v-if="redeemConfirmOpen" class="modal-overlay" @click.self="redeemConfirmOpen = false">
      <div class="reward-modal">
        <div class="modal-heading">
          <div>
            <span class="eyebrow">{{ t('rewards.title') }}</span>
            <h2>{{ t('rewards.redeemTitle') }}</h2>
          </div>
          <button class="close-button" @click="redeemConfirmOpen = false">×</button>
        </div>

        <p v-if="redeemError" class="form-error" role="alert">{{ redeemError }}</p>

        <p class="confirm-message">{{ t('rewards.redeemConfirm', { 
          name: pendingRedemption?.name || '', 
          cost: pendingRedemption?.points_cost || 0, 
          newBalance: (account?.balance || 0) - (pendingRedemption?.points_cost || 0)
        }) }}</p>

        <div class="modal-actions">
          <ComicButton variant="cream" @click="redeemConfirmOpen = false">
            {{ t('voucherAdmin.cancel') }}
          </ComicButton>
          <ComicButton type="button" variant="primary" :disabled="redeeming" @click="confirmRedeem">
            {{ redeeming ? t('rewards.redeeming') : t('rewards.redeem') }}
          </ComicButton>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useAuthStore } from '~/stores/auth'
import ComicButton from '~/components/comic/ComicButton.vue'

const authStore = useAuthStore()
const { apiFetch } = useApi()
const { formatRupiah, formatDate } = useFormat()
const toast = useToast()
const { t } = useLanguage()

const account = ref<any>(null)
const ledger = ref<any[]>([])
const items = ref<any[]>([])
const redemptions = ref<any[]>([])

const accountError = ref<string | null>(null)
const ledgerError = ref<string | null>(null)
const itemsError = ref<string | null>(null)
const redemptionsError = ref<string | null>(null)

const loading = ref(false)
const redeeming = ref(false)
const redeemingId = ref<number | null>(null)
const redeemError = ref('')
const redeemConfirmOpen = ref(false)
const pendingRedemption = ref<any>(null)

async function fetchAccount() {
  try {
    const res: any = await apiFetch('/rewards/account')
    account.value = res?.data || null
    accountError.value = null
  } catch (err: any) {
    accountError.value = err?.data?.message || t('rewards.error')
    console.error('Error fetching account:', err)
  }
}

async function fetchLedger() {
  try {
    const res: any = await apiFetch('/rewards/ledger')
    ledger.value = Array.isArray(res?.data) ? res.data : []
    ledgerError.value = null
  } catch (err: any) {
    ledgerError.value = err?.data?.message || t('rewards.error')
    console.error('Error fetching ledger:', err)
  }
}

async function fetchItems() {
  try {
    const res: any = await apiFetch('/rewards/items')
    items.value = Array.isArray(res?.data) ? res.data : []
    itemsError.value = null
  } catch (err: any) {
    itemsError.value = err?.data?.message || t('rewards.error')
    console.error('Error fetching items:', err)
  }
}

async function fetchRedemptions() {
  try {
    const res: any = await apiFetch('/rewards/redemptions')
    redemptions.value = Array.isArray(res?.data) ? res.data : []
    redemptionsError.value = null
  } catch (err: any) {
    redemptionsError.value = err?.data?.message || t('rewards.error')
    console.error('Error fetching redemptions:', err)
  }
}

const canRedeem = (item: any) => {
  if (!account.value) return false
  if (item.stock !== 0 && item.stock <= 0) return false
  return account.value.balance >= item.points_cost
}

const rewardMetadata = (item: any): Record<string, any> => {
  if (!item?.metadata) return {}
  if (typeof item.metadata === 'object') return item.metadata
  try {
    const parsed = JSON.parse(item.metadata)
    return parsed && typeof parsed === 'object' ? parsed : {}
  } catch {
    return {}
  }
}

const ledgerTypeMap: Record<string, string> = {
  earn_purchase: 'earn',
  redeem_debit: 'redeem',
  refund_clawback: 'clawback',
  admin_adjustment: 'adjustment'
}

const ledgerTypeClass = (type: string) => {
  const mapped = ledgerTypeMap[type] || type
  switch (mapped) {
    case 'earn': return 'type-earn'
    case 'redeem': return 'type-redeem'
    case 'clawback': return 'type-clawback'
    case 'adjustment': return 'type-adjustment'
    default: return ''
  }
}

const ledgerTypeLabel = (type: string) => {
  const mapped = ledgerTypeMap[type] || type
  return t(`rewards.ledger.${mapped}`) || type
}

const redemptionStatusClass = (status: string) => {
  switch (status) {
    case 'completed': return 'status-completed'
    case 'pending': return 'status-pending'
    case 'failed': return 'status-failed'
    default: return ''
  }
}

const openRedeemConfirm = (item: any) => {
  pendingRedemption.value = item
  redeemError.value = ''
  redeemConfirmOpen.value = true
}

const confirmRedeem = async () => {
  if (!pendingRedemption.value || redeeming.value) return
  
  redeeming.value = true
  redeemError.value = ''
  
  try {
    await apiFetch('/rewards/redeem', {
      method: 'POST',
      body: {
        reward_item_id: pendingRedemption.value.id,
        idempotency_key: `redeem-${pendingRedemption.value.id}-${Date.now()}`
      }
    })
    
    toast.success(t('rewards.redeemSuccess'), t('rewards.title'))
    redeemConfirmOpen.value = false
    pendingRedemption.value = null
    
    await Promise.all([fetchAccount(), fetchLedger(), fetchItems(), fetchRedemptions()])
  } catch (err: any) {
    const message = err?.data?.message || err?.data?.error || t('rewards.redeemError', { error: 'Unknown error' })
    redeemError.value = message
    toast.error(message, t('common.error'))
  } finally {
    redeeming.value = false
  }
}

const apiErrorMessage = (err: any, fallback: string) => {
  return err?.data?.message || err?.data?.error || fallback
}

onMounted(async () => {
  if (!authStore.isAuthenticated) {
    navigateTo('/login')
    return
  }
  
  loading.value = true
  try {
    await Promise.all([fetchAccount(), fetchLedger(), fetchItems(), fetchRedemptions()])
    
    // Notify user jika ada endpoint yang gagal
    const firstError = accountError.value || ledgerError.value || itemsError.value || redemptionsError.value
    if (firstError) {
      toast.error(firstError, t('common.error'))
    }
  } catch (err: any) {
    toast.error(apiErrorMessage(err, t('rewards.error')), t('common.error'))
  } finally {
    loading.value = false
  }
})
</script>

<style scoped>
.rewards-page {
  min-height: 100vh;
  background-color: var(--gs-color-background);
  background-image: radial-gradient(rgba(42, 43, 46, 0.06) 1.1px, transparent 1.5px);
  background-size: 11px 11px;
  color: var(--gs-color-text);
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

.eyebrow {
  color: var(--gs-color-accent);
  font-size: 10px;
  font-weight: 800;
  letter-spacing: 1.7px;
}

.page-header h1 {
  margin-top: 5px;
  color: var(--gs-color-text);
  font-size: 23px;
  font-family: Impact, "Arial Black", sans-serif;
}

.page-header p {
  margin-top: 3px;
  color: var(--gs-color-text-muted);
  font-size: 12px;
}

.page-content {
  max-width: 1200px;
  margin: 0 auto;
  padding: 30px 36px;
}

.summary-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 15px;
  margin-bottom: 30px;
}

.summary-card {
  padding: 19px 21px;
  border: 1px solid var(--gs-color-border);
  border-top: 3px solid var(--gs-color-secondary);
  border-radius: 2px;
  background: var(--gs-color-surface-raised);
  box-shadow: 5px 5px 0 rgba(42, 43, 46, 0.16);
}

.earn-rate-card {
  border-top-color: var(--gs-color-accent);
}

.earn-rate-card small {
  display: block;
  margin-top: 8px;
  font-size: 11px;
  color: var(--gs-color-text-muted);
}

.summary-label {
  display: block;
  color: var(--gs-color-text-muted);
  font-size: 10px;
  font-weight: 800;
  letter-spacing: 1.5px;
}

.summary-card strong {
  display: block;
  margin-top: 8px;
  font-size: 26px;
  color: var(--gs-color-text);
}

.balance-value {
  color: var(--gs-color-accent);
  font-size: 32px;
}

.rewards-panel {
  margin-top: 20px;
  border: 1px solid var(--gs-color-border);
  border-radius: 2px;
  background: var(--gs-color-surface-raised);
  box-shadow: 6px 6px 0 rgba(42, 43, 46, 0.16);
}

.panel-heading {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 20px;
  flex-wrap: wrap;
  padding: 22px 24px;
  border-bottom: 1px solid var(--gs-color-border);
}

.panel-heading h2 {
  margin-top: 5px;
  font-size: 19px;
  color: var(--gs-color-text);
}

.table-wrapper {
  overflow-x: auto;
}

table {
  width: 100%;
  border-collapse: collapse;
  font-size: 12px;
}

thead th {
  padding: 13px 14px;
  text-align: left;
  background: var(--gs-color-surface-muted);
  color: var(--gs-color-text-muted);
  font-size: 10px;
  letter-spacing: 1px;
  white-space: nowrap;
}

tbody td {
  padding: 13px 14px;
  border-top: 1px solid var(--gs-color-border);
  color: var(--gs-color-text);
  vertical-align: top;
}

.id-column {
  width: 56px;
}

.id-cell {
  color: var(--gs-color-text-muted);
  font-weight: 700;
}

.ledger-type-badge {
  display: inline-block;
  padding: 3px 9px;
  border: 1.5px solid var(--gs-color-text);
  border-radius: var(--gs-radius-btn);
  font-size: 10px;
  font-weight: 800;
  letter-spacing: 0.06em;
}

.ledger-type-badge.type-earn {
  background: var(--gs-color-surface-muted);
  color: var(--gs-color-primary);
}

.ledger-type-badge.type-redeem {
  background: var(--gs-color-surface-muted);
  color: var(--gs-color-accent);
}

.ledger-type-badge.type-clawback {
  color: var(--gs-color-danger);
}

.ledger-type-badge.type-adjustment {
  color: var(--gs-color-secondary);
}

.ledger-points.positive {
  color: var(--gs-color-primary);
}

.ledger-points.negative {
  color: var(--gs-color-danger);
}

.date-cell {
  white-space: nowrap;
  color: var(--gs-color-text-muted);
}

.status-badge {
  display: inline-block;
  padding: 3px 9px;
  border: 1.5px solid var(--gs-color-text);
  border-radius: var(--gs-radius-btn);
  font-size: 10px;
  font-weight: 800;
  letter-spacing: 0.06em;
}

.status-completed {
  background: var(--gs-color-surface-muted);
  color: var(--gs-color-primary);
}

.status-pending {
  color: var(--gs-color-accent);
}

.status-failed {
  background: var(--gs-color-surface-muted);
  color: var(--gs-color-text-muted);
}

.rewards-catalog {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
  gap: 20px;
  padding: 24px;
}

.reward-card {
  border: 1px solid var(--gs-color-border);
  border-radius: 2px;
  background: var(--gs-color-surface-raised);
  box-shadow: 5px 5px 0 rgba(42, 43, 46, 0.16);
  overflow: hidden;
  display: flex;
  flex-direction: column;
}

.reward-card-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  padding: 16px;
  border-bottom: 1px solid var(--gs-color-border);
  background: var(--gs-color-surface-muted);
}

.reward-type-badge {
  display: inline-block;
  padding: 3px 9px;
  border: 1.5px solid var(--gs-color-text);
  border-radius: var(--gs-radius-btn);
  font-size: 10px;
  font-weight: 800;
  letter-spacing: 0.06em;
  background: var(--gs-color-surface-muted);
}

.reward-type-badge.voucher {
  color: var(--gs-color-accent);
}

.reward-type-badge.badge {
  color: var(--gs-color-secondary);
}

.reward-name {
  margin: 0;
  font-size: 15px;
  color: var(--gs-color-text);
}

.reward-description {
  margin: 12px 16px 8px;
  color: var(--gs-color-text-muted);
  font-size: 12px;
  line-height: 1.5;
}

.reward-meta {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
  margin: 8px 16px;
  padding: 10px 12px;
  background: var(--gs-color-surface-muted);
  border: 1px solid var(--gs-color-border);
  border-radius: 4px;
  font-size: 12px;
}

.reward-meta-item {
  display: flex;
  flex-direction: column;
  gap: 5px;
  min-width: 0;
}

.reward-meta-label {
  color: var(--gs-color-text-muted);
  font-size: 11px;
}

.reward-cost,
.reward-stock {
  font-weight: 700;
  overflow-wrap: anywhere;
}

.reward-cost {
  color: var(--gs-color-accent);
}

.reward-stock.unlimited {
  color: var(--gs-color-primary);
}

.reward-voucher-info,
.reward-badge-info {
  display: flex;
  align-items: center;
  gap: 8px;
  margin: 8px 16px;
  padding: 10px 12px;
  background: var(--gs-color-surface-muted);
  border: 1px solid var(--gs-color-border);
  border-radius: 4px;
  font-size: 12px;
  line-height: 1.5;
  color: var(--gs-color-text);
}

.reward-voucher-info::before {
  content: "VOUCHER";
  flex-shrink: 0;
  font-size: 10px;
  font-weight: 800;
  color: var(--gs-color-accent);
}

.reward-badge-info {
  font-weight: 600;
}

.reward-badge-info::before {
  content: "BADGE";
  flex-shrink: 0;
  font-size: 10px;
  font-weight: 800;
  color: var(--gs-color-primary);
}

.badge-image {
  width: 32px;
  height: 32px;
  margin-left: 8px;
  vertical-align: middle;
  border-radius: 50%;
  object-fit: cover;
}

.reward-actions {
  margin: 12px 16px 16px;
  display: flex;
  justify-content: flex-end;
}

.redeem-disabled-reason {
  margin: -8px 16px 16px;
  padding: 8px 10px;
  background: rgba(212, 63, 58, 0.1);
  border: 1px solid var(--gs-color-danger);
  border-radius: 2px;
  font-size: 11px;
  color: var(--gs-color-danger);
}

.empty-state {
  text-align: center;
  padding: 44px 20px !important;
  color: var(--gs-color-text-muted);
}

.loading-state {
  margin-bottom: 18px;
  padding: 12px 16px;
  border: 1px solid var(--gs-color-border);
  background: var(--gs-color-surface-raised);
  color: var(--gs-color-text-muted);
  font-size: 12px;
  font-weight: 700;
}

.loading-state-inline {
  padding: 30px 20px;
  text-align: center;
  color: var(--gs-color-text-muted);
  font-size: 12px;
  font-weight: 700;
}

.error-state {
  text-align: center;
  padding: 44px 20px;
  color: var(--gs-color-danger);
  background: rgba(212, 63, 58, 0.1);
  border: 1px solid var(--gs-color-danger);
  border-radius: 2px;
  margin: 16px;
}

.page-footer {
  display: flex;
  justify-content: space-between;
  margin-top: 24px;
  padding: 0 36px 36px;
  color: var(--gs-color-text-muted);
  font-size: 10px;
  font-weight: 800;
  letter-spacing: 1.5px;
}

.modal-overlay {
  position: fixed;
  inset: 0;
  z-index: 60;
  display: flex;
  align-items: flex-start;
  justify-content: center;
  padding: 28px 16px;
  overflow-y: auto;
  background: rgba(20, 21, 24, 0.62);
}

.reward-modal {
  width: min(520px, 100%);
  padding: 26px;
  border: 2px solid var(--gs-color-text);
  border-radius: 2px;
  background: var(--gs-color-surface-raised);
  box-shadow: 8px 8px 0 var(--gs-color-accent);
  color: var(--gs-color-text);
}

.modal-heading {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 20px;
}

.modal-heading h2 {
  margin-top: 5px;
  font-size: 20px;
}

.close-button {
  width: 36px;
  height: 36px;
  border: 2px solid var(--gs-color-text);
  background: var(--gs-color-surface-muted);
  color: var(--gs-color-text);
  font-size: 18px;
  font-weight: 900;
  cursor: pointer;
  flex-shrink: 0;
}

.form-error {
  margin-bottom: 14px;
  padding: 10px 12px;
  border: 1.5px solid var(--gs-color-danger);
  color: var(--gs-color-danger);
  font-size: 12px;
  font-weight: 700;
}

.confirm-message {
  margin-bottom: 20px;
  color: var(--gs-color-text);
  font-size: 13px;
  line-height: 1.6;
}

.modal-actions {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
  flex-wrap: wrap;
}

@media (max-width: 900px) {
  .page-header {
    padding: 20px;
    flex-direction: column;
    align-items: flex-start;
  }

  .page-content {
    padding: 22px 16px;
  }

  .summary-grid {
    grid-template-columns: repeat(2, 1fr);
  }

  .rewards-catalog {
    grid-template-columns: 1fr;
    padding: 16px;
  }

  .reward-modal {
    padding: 20px;
  }

  .page-footer {
    padding: 0 16px 24px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .rewards-page *,
  .rewards-page *::before,
  .rewards-page *::after {
    transition: none !important;
    animation: none !important;
  }
}
</style>