<template>
  <div class="refund-admin">
    <AdminSidebar />

    <div class="refund-main">
      <header class="refund-header">
        <div>
          <span class="eyebrow">{{ t('admin.controlPanel') }}</span>
          <h1>{{ t('refund.adminTitle') }}</h1>
          <p>{{ t('refund.completeHint') }}</p>
        </div>
        <ComicButton variant="primary" @click="fetchRequests">↻ {{ t('adminOrders.refresh') }}</ComicButton>
      </header>

      <main class="refund-content">
      <section class="panel">
        <div class="filters">
          <label>
            {{ t('refund.filterStatus') }}
            <select v-model="statusFilter" @change="fetchRequests">
              <option value="">{{ t('adminOrders.allStatuses') }}</option>
              <option v-for="s in refundStatuses" :key="s" :value="s">{{ refundStatusLabel(s) }}</option>
            </select>
          </label>
          <label>
            {{ t('refund.filterTxStatus') }}
            <select v-model="txStatusFilter" @change="fetchRequests">
              <option value="">{{ t('adminOrders.allStatuses') }}</option>
              <option v-for="s in txStatuses" :key="s" :value="s">{{ statusLabel(s) }}</option>
            </select>
          </label>
          <label class="search-field">
            {{ t('common.search') }}
            <input v-model="query" type="search" :placeholder="t('refund.searchPlaceholder')" @keyup.enter="fetchRequests" />
          </label>
          <ComicButton variant="primary" size="sm" @click="fetchRequests">{{ t('common.apply') }}</ComicButton>
        </div>

        <p v-if="loading" class="state">{{ t('genres.loading') }}</p>
        <p v-else-if="failed" class="state state-error" role="alert">{{ t('common.loadFailed') }}</p>

        <div v-else class="table-wrap">
          <table>
            <thead>
              <tr>
                <th>{{ t('gameCheckout.invoice') }}</th>
                <th>{{ t('admin.customer') }}</th>
                <th>{{ t('admin.games') }}</th>
                <th>{{ t('gameOrders.transactionDate') }}</th>
                <th>{{ t('refund.amount') }}</th>
                <th>{{ t('refund.eligibility') }}</th>
                <th>{{ t('refund.filterStatus') }}</th>
                <th>{{ t('common.action') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="req in requests" :key="req.id">
                <td><strong>{{ req.invoice_number }}</strong></td>
                <td>{{ req.user?.name || req.user?.email || `#${req.user_id}` }}</td>
                <td>{{ req.game_name }}</td>
                <td>{{ req.transaction ? formatDate(req.transaction.created_at) : '-' }}</td>
                <td class="amount">{{ formatRupiah(req.refund_amount) }}</td>
                <td><span class="badge" :class="`badge--${req.eligibility}`">{{ eligibilityLabel(req.eligibility) }}</span></td>
                <td><span class="badge" :class="`badge--req-${req.status}`">{{ refundStatusLabel(req.status) }}</span></td>
                <td>
                  <ComicButton variant="cream" size="sm" @click="openDetail(req)">{{ t('gameOrders.details') }}</ComicButton>
                </td>
              </tr>
              <tr v-if="!requests.length">
                <td colspan="8" class="state">{{ t('adminOrders.empty') }}</td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>
    </main>

    <div v-if="detail" class="modal-overlay" @click.self="closeDetail">
        <section ref="detailDialog" class="modal" role="dialog" aria-modal="true" :aria-label="t('refund.adminTitle')">
          <div class="modal-head">
            <div>
              <h2>{{ detail.game_name }}</h2>
              <p class="muted">{{ detail.invoice_number }} · {{ refundStatusLabel(detail.status) }}</p>
            </div>
            <ComicButton variant="cream" size="sm" @click="closeDetail">{{ t('profile.cancel') }}</ComicButton>
          </div>

          <p v-if="detailLoading" class="state">{{ t('genres.loading') }}</p>

          <template v-else>
            <dl class="detail-grid">
              <div><dt>{{ t('admin.customer') }}</dt><dd>{{ detail.user?.name || detail.user?.email || `#${detail.user_id}` }}</dd></div>
              <div><dt>{{ t('gameOrders.transactionDate') }}</dt><dd>{{ detail.transaction ? formatDate(detail.transaction.created_at) : '-' }} ({{ detail.transaction ? statusLabel(detail.transaction.status) : '-' }})</dd></div>
              <div><dt>{{ t('refund.amount') }}</dt><dd>{{ formatRupiah(detail.refund_amount) }}</dd></div>
              <div><dt>{{ t('orders.payment') }}</dt><dd>{{ paymentLabel(detail.payment_method) }}</dd></div>
              <div><dt>{{ t('refund.eligibility') }}</dt><dd>{{ eligibilityLabel(detail.eligibility) }}</dd></div>
              <div><dt>{{ t('refund.playtimeUnverified') }}</dt><dd>{{ detail.playtime_minutes == null ? t('refund.eligibility.unverified') : `${detail.playtime_minutes} min` }}</dd></div>
              <div v-if="detail.refund_method"><dt>{{ t('refund.method') }}</dt><dd>{{ detail.refund_method }}</dd></div>
              <div v-if="detail.external_reference"><dt>{{ t('refund.reference') }}</dt><dd>{{ detail.external_reference }}</dd></div>
              <div v-if="detail.decided_at"><dt>{{ t('refund.decisionReason') }}</dt><dd>{{ detail.decision_reason || '-' }} ({{ formatDate(detail.decided_at) }})</dd></div>
              <div v-if="detail.completed_at"><dt>{{ t('refund.completedInfo') }}</dt><dd>{{ formatDate(detail.completed_at) }}</dd></div>
            </dl>

            <p v-if="detail.eligibility_notes" class="note">{{ detail.eligibility_notes }}</p>
            <p v-if="detail.reason_text" class="note"><strong>{{ t('refund.reason') }}:</strong> {{ detail.reason_text }}</p>
            <p v-if="detail.reason_code" class="note muted">{{ detail.reason_code }}</p>

            <div v-if="statusHistory.length" class="history-box">
              <h3>{{ t('refund.history') }}</h3>
              <ul>
                <li v-for="entry in statusHistory" :key="entry.id">
                  {{ entry.from_status || '—' }} → {{ entry.to_status }} · {{ entry.source }} · {{ formatDate(entry.created_at) }}
                </li>
              </ul>
            </div>

            <div class="actions-box">
              <ComicButton
                v-if="detail.status === 'submitted'"
                variant="cream"
                size="sm"
                :disabled="acting"
                @click="runAction(() => apiFetch(`/admin/refund-requests/${detail.id}/review`, { method: 'POST' }))"
              >{{ t('refund.startReview') }}</ComicButton>

              <template v-if="detail.status === 'submitted' || detail.status === 'under_review'">
                <label class="decision-field">
                  {{ t('refund.decisionReason') }}
                  <textarea v-model="decisionReason" rows="2" />
                </label>
                <div class="action-row">
                  <ComicButton variant="primary" size="sm" :disabled="acting" @click="decide('approved')">{{ t('refund.approve') }}</ComicButton>
                  <ComicButton variant="cream" size="sm" :disabled="acting" @click="decide('rejected')">{{ t('refund.reject') }}</ComicButton>
                </div>
              </template>

              <template v-if="detail.status === 'approved'">
                <label class="decision-field">
                  {{ t('refund.method') }}
                  <input v-model="refundMethod" :placeholder="paymentLabel(detail.payment_method)" />
                </label>
                <ComicButton variant="primary" size="sm" :disabled="acting" @click="processRefund">{{ t('refund.process') }}</ComicButton>
              </template>

              <template v-if="detail.status === 'processing'">
                <p class="note"><strong>{{ t('refund.demoLabel') }}</strong></p>
                <p class="note">{{ t('refund.completeHint') }}</p>
                <label class="decision-field">
                  {{ t('refund.reference') }}
                  <input v-model="refundReference" required :placeholder="t('refund.reference')" />
                </label>
                <ComicButton variant="primary" size="sm" :disabled="acting || !refundReference.trim()" @click="completeRefund">{{ t('refund.complete') }}</ComicButton>
              </template>
            </div>
          </template>
        </section>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useAuthStore } from '~/stores/auth'
import ComicButton from '~/components/comic/ComicButton.vue'
import { useFormat } from '~/composables/useFormat'
import { useDialogFocus } from '~/composables/useDialogFocus'

const authStore = useAuthStore()
const { apiFetch } = useApi()
const { formatRupiah, formatDate, paymentLabel } = useFormat()
const { t } = useLanguage()
const toast = useToast()

const refundStatuses = ['submitted', 'under_review', 'approved', 'rejected', 'processing', 'completed']
const txStatuses = ['pending', 'paid', 'cancelled', 'failed', 'refunded', 'expired']

const requests = ref<any[]>([])
const loading = ref(false)
const failed = ref(false)
const statusFilter = ref('')
const txStatusFilter = ref('')
const query = ref('')

const detail = ref<any>(null)
const detailDialog = ref<HTMLElement | null>(null)
const detailOpen = computed(() => Boolean(detail.value))
const closeDetail = () => {
  detail.value = null
}
useDialogFocus(detailOpen, detailDialog, closeDetail)
const statusHistory = ref<any[]>([])
const detailLoading = ref(false)
const acting = ref(false)
const decisionReason = ref('')
const refundMethod = ref('')
const refundReference = ref('')

const statusLabel = (s: string) => t(`status.${s}`) !== `status.${s}` ? t(`status.${s}`) : s
const refundStatusLabel = (s: string) => t(`refund.status.${s}`) !== `refund.status.${s}` ? t(`refund.status.${s}`) : s
const eligibilityLabel = (v: string) => t(`refund.eligibility.${v}`) !== `refund.eligibility.${v}` ? t(`refund.eligibility.${v}`) : v

async function fetchRequests() {
  if (!authStore.isAuthenticated || !authStore.isAdmin) {
    navigateTo('/admin/login')
    return
  }
  loading.value = true
  failed.value = false
  try {
    const params: Record<string, string> = {}
    if (statusFilter.value) params.status = statusFilter.value
    if (txStatusFilter.value) params.tx_status = txStatusFilter.value
    if (query.value.trim()) params.q = query.value.trim()
    const res: any = await apiFetch('/admin/refund-requests', { query: params })
    requests.value = res.data || []
  } catch {
    failed.value = true
  } finally {
    loading.value = false
  }
}

async function openDetail(req: any) {
  detail.value = req
  statusHistory.value = []
  decisionReason.value = ''
  refundMethod.value = ''
  refundReference.value = ''
  detailLoading.value = true
  try {
    const res: any = await apiFetch(`/admin/refund-requests/${req.id}`)
    detail.value = res.data || req
    statusHistory.value = res.status_history || []
  } catch (err: any) {
    toast.error(err?.data?.message || t('common.loadFailed'))
  } finally {
    detailLoading.value = false
  }
}

async function runAction(action: () => Promise<any>) {
  if (acting.value) return
  acting.value = true
  try {
    await action()
    await fetchRequests()
    if (detail.value) await openDetail(detail.value)
  } catch (err: any) {
    toast.error(err?.data?.message || err?.data?.error || t('common.loadFailed'))
  } finally {
    acting.value = false
  }
}

function decide(decision: 'approved' | 'rejected') {
  if (decision === 'rejected' && !decisionReason.value.trim()) {
    toast.error(t('refund.decisionReason'))
    return
  }
  void runAction(() => apiFetch(`/admin/refund-requests/${detail.value.id}/decision`, {
    method: 'PUT',
    body: { decision, reason: decisionReason.value.trim() }
  }))
}

function processRefund() {
  void runAction(() => apiFetch(`/admin/refund-requests/${detail.value.id}/process`, {
    method: 'POST',
    body: { refund_method: refundMethod.value.trim() }
  }))
}

function completeRefund() {
  if (!refundReference.value.trim()) return
  void runAction(() => apiFetch(`/admin/refund-requests/${detail.value.id}/complete`, {
    method: 'POST',
    body: { reference: refundReference.value.trim(), refund_method: refundMethod.value.trim() }
  }))
}

onMounted(fetchRequests)
</script>

<style scoped>
.refund-admin {
  --gs-admin-accent-text: var(--gs-color-accent);
  min-height: 100vh;
  display: flex;
  background-color: var(--gs-color-background);
  background-image: radial-gradient(rgba(42, 43, 46, 0.06) 1.1px, transparent 1.5px);
  background-size: 11px 11px;
  color: var(--gs-color-text);
}

.refund-main {
  min-width: 0;
  flex: 1;
  background: var(--gs-color-background);
}

.refund-header {
  box-sizing: border-box;
  width: 100%;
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

.refund-header > div:first-child {
  flex: 1;
  min-width: 0;
}

.eyebrow {
  color: var(--gs-admin-accent-text);
  font-size: 10px;
  font-weight: 800;
  letter-spacing: 1.7px;
  text-transform: uppercase;
}

.refund-header h1 {
  margin-top: 5px;
  color: var(--gs-color-text);
  font-size: 23px;
  font-family: Impact, "Arial Black", sans-serif;
  font-weight: normal;
}

.refund-header p {
  margin-top: 3px;
  color: var(--gs-color-text-muted);
  font-size: 12px;
}

.refund-content {
  max-width: 1600px;
  margin: 0 auto;
  padding: 30px 36px;
}

.panel,
.modal {
  background: var(--gs-color-surface-raised);
  border: 1px solid var(--gs-color-border);
  border-radius: 2px;
  box-shadow: 6px 6px 0 rgba(42, 43, 46, 0.16);
}

.panel {
  padding: 18px;
}

.filters {
  display: flex;
  align-items: flex-end;
  gap: 12px;
  flex-wrap: wrap;
  margin-bottom: 16px;
}

.filters label,
.decision-field {
  display: flex;
  flex-direction: column;
  gap: 6px;
  color: var(--gs-color-text-muted);
  font-size: 10px;
  font-weight: 800;
  letter-spacing: 0.08em;
  text-transform: uppercase;
}

.filters select,
.filters input,
.decision-field input,
.decision-field textarea {
  min-height: 38px;
  padding: 8px 10px;
  border: 1.5px solid var(--gs-color-border);
  border-radius: var(--gs-radius-btn);
  background: var(--gs-color-surface);
  color: var(--gs-color-text);
  font-size: 12px;
  text-transform: none;
  letter-spacing: normal;
}

.search-field {
  flex: 1;
  min-width: 200px;
}

.table-wrap {
  overflow-x: auto;
}

table {
  width: 100%;
  border-collapse: collapse;
}

thead {
  background: var(--gs-color-surface-muted);
  box-shadow: inset 0 -3px 0 var(--gs-color-accent);
}

th {
  padding: 14px 16px;
  color: var(--gs-color-text);
  font-size: 9px;
  font-weight: 800;
  letter-spacing: 0.8px;
  text-transform: uppercase;
  white-space: nowrap;
  border-bottom: 1px solid var(--gs-color-border);
}

td {
  padding: 13px 16px;
  color: var(--gs-color-text);
  border-bottom: 1px solid var(--gs-color-border);
  white-space: nowrap;
  vertical-align: middle;
}

.amount {
  font-weight: 800;
  color: var(--gs-color-accent);
  white-space: nowrap;
}

.badge {
  display: inline-block;
  padding: 3px 9px;
  border: 1.5px solid var(--gs-color-text);
  border-radius: var(--gs-radius-btn);
  font-size: 10px;
  font-weight: 800;
  letter-spacing: 0.06em;
  text-transform: uppercase;
  white-space: nowrap;
}

.badge--eligible,
.badge--req-completed {
  background: var(--gs-color-primary);
  color: var(--gs-color-text-on-accent);
}

.badge--ineligible,
.badge--req-rejected {
  background: var(--gs-color-accent);
  color: var(--gs-color-text-on-accent);
}

.badge--manual_review,
.badge--unverified,
.badge--req-submitted,
.badge--req-under_review {
  background: color-mix(in srgb, var(--gs-color-warning) 22%, var(--gs-color-surface-raised));
}

.badge--req-approved,
.badge--req-processing {
  background: var(--gs-color-surface-muted);
  color: var(--gs-color-primary);
  border-color: var(--gs-color-primary);
}

.state {
  padding: 28px 16px;
  color: var(--gs-color-text-muted);
  text-align: center;
}

.state-error {
  color: var(--gs-color-danger);
}

.modal-overlay {
  position: fixed;
  inset: 0;
  z-index: 50;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 16px;
  background: rgba(42, 43, 46, 0.75);
}

.modal {
  width: 100%;
  max-width: 760px;
  max-height: 92vh;
  overflow-y: auto;
  padding: 22px;
}

.modal-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 14px;
  padding-bottom: 14px;
  border-bottom: 1px solid var(--gs-color-border);
}

.modal-head h2 {
  margin: 0;
  font-family: var(--gs-font-heading);
}

.muted {
  color: var(--gs-color-text-muted);
  font-size: 12px;
}

.detail-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 12px;
  margin: 16px 0 0;
}

.detail-grid dt {
  color: var(--gs-color-text-muted);
  font-size: 10px;
  font-weight: 800;
  letter-spacing: 0.08em;
  text-transform: uppercase;
}

.detail-grid dd {
  margin: 4px 0 0;
  font-size: 12px;
  font-weight: 700;
}

.note {
  margin: 12px 0 0;
  padding: 10px 12px;
  border: 1px solid var(--gs-color-border);
  border-radius: var(--gs-radius-btn);
  background: var(--gs-color-surface);
  color: var(--gs-color-text-muted);
  font-size: 12px;
}

.history-box {
  margin-top: 16px;
  padding: 12px;
  border: 1px solid var(--gs-color-border);
  border-radius: var(--gs-radius-btn);
  background: var(--gs-color-surface-muted);
}

.history-box h3 {
  margin: 0 0 8px;
  font-size: 11px;
  text-transform: uppercase;
}

.history-box ul {
  margin: 0;
  padding-left: 18px;
  color: var(--gs-color-text-muted);
  font-size: 11px;
}

.actions-box {
  display: flex;
  flex-direction: column;
  gap: 12px;
  margin-top: 18px;
  padding-top: 16px;
  border-top: 1px solid var(--gs-color-border);
}

.action-row {
  display: flex;
  gap: 10px;
  flex-wrap: wrap;
}

@media (max-width: 900px) {
  .refund-header,
  .refund-content {
    padding-left: 22px;
    padding-right: 22px;
  }
}

@media (max-width: 640px) {
  .refund-header {
    padding: 18px;
  }
}
</style>
