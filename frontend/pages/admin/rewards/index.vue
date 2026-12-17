<template>
  <div class="rewards-admin">
    <AdminSidebar />

    <div class="rewards-main">
      <header class="rewards-header">
        <div>
          <span class="eyebrow">{{ t('admin.controlPanel') }}</span>
          <h1>{{ t('rewardsAdmin.title') }}</h1>
          <p>{{ t('rewardsAdmin.description') }}</p>
        </div>

        <div class="header-actions">
          <ComicButton variant="cream" @click="openAccountsModal">
            {{ t('rewardsAdmin.accountsTitle') }}
          </ComicButton>
          <ComicButton variant="primary" @click="openCreateModal">
            <span>＋</span> {{ t('rewardsAdmin.add') }}
          </ComicButton>
        </div>
      </header>

      <main class="rewards-content">
        <section class="summary-grid">
          <article class="summary-card">
            <span class="summary-label">{{ t('rewardsAdmin.total') }}</span>
            <strong>{{ rewards.length }}</strong>
          </article>

          <article class="summary-card">
            <span class="summary-label">{{ t('rewardsAdmin.activeCount') }}</span>
            <strong>{{ rewards.filter(item => item.is_active).length }}</strong>
          </article>

          <article class="summary-card">
            <span class="summary-label">{{ t('rewardsAdmin.totalRedemptions') }}</span>
            <strong>{{ totalRedemptions }}</strong>
          </article>
        </section>

        <section class="rewards-panel">
          <div class="panel-heading">
            <div>
              <span class="eyebrow">{{ t('rewards.title') }}</span>
              <h2>{{ t('rewardsAdmin.title') }}</h2>
            </div>

            <div class="panel-tools">
              <select v-model="typeFilter" class="filter-select" @change="fetchRewards">
                <option value="all">{{ t('rewardsAdmin.allTypes') }}</option>
                <option value="voucher">{{ t('rewardsAdmin.typeVoucher') }}</option>
                <option value="badge">{{ t('rewardsAdmin.typeBadge') }}</option>
              </select>

              <select v-model="statusFilter" class="filter-select" @change="fetchRewards">
                <option value="all">{{ t('rewardsAdmin.allStatus') }}</option>
                <option value="active">{{ t('rewardsAdmin.active') }}</option>
                <option value="inactive">{{ t('rewardsAdmin.inactive') }}</option>
              </select>

              <div class="search-box">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                  <circle cx="11" cy="11" r="7" />
                  <path d="m16 16 4 4" />
                </svg>
                <input
                  v-model="searchQuery"
                  type="search"
                  :placeholder="t('rewardsAdmin.search')"
                  @keyup.enter="fetchRewards"
                />
                <button v-if="searchQuery" @click="clearSearch">{{ t('rewardsAdmin.clear') }}</button>
              </div>
            </div>
          </div>

          <div class="table-wrapper">
            <table>
              <thead>
                <tr>
                  <th class="id-column">ID</th>
                  <th>{{ t('rewardsAdmin.name').toUpperCase() }}</th>
                  <th>{{ t('rewardsAdmin.type').toUpperCase() }}</th>
                  <th>{{ t('rewardsAdmin.cost').toUpperCase() }}</th>
                  <th>{{ t('rewardsAdmin.stock').toUpperCase() }}</th>
                  <th>{{ t('rewardsAdmin.status').toUpperCase() }}</th>
                  <th class="actions-column">{{ t('rewardsAdmin.actions').toUpperCase() }}</th>
                </tr>
              </thead>

              <tbody>
                <tr v-for="reward in rewards" :key="reward.id">
                  <td class="id-cell">#{{ reward.id }}</td>
                  <td><span class="cell-main">{{ reward.name }}</span></td>
                  <td>
                    <span class="type-badge" :class="reward.reward_type">{{ rewardTypeLabel(reward.reward_type) }}</span>
                  </td>
                  <td>{{ reward.points_cost }}</td>
                  <td>{{ stockLabel(reward) }}</td>
                  <td>
                    <span class="status-badge" :class="reward.is_active ? 'is-active' : 'is-inactive'">
                      {{ reward.is_active ? t('rewardsAdmin.active') : t('rewardsAdmin.inactive') }}
                    </span>
                  </td>
                  <td class="actions-cell">
                    <ComicButton variant="cream" size="sm" @click="openEditModal(reward)">{{ t('rewardsAdmin.edit') }}</ComicButton>
                    <ComicButton variant="cream" size="sm" @click="openRedemptions(reward)">{{ t('rewardsAdmin.redemptions') }}</ComicButton>
                    <ComicButton variant="primary" size="sm" :disabled="togglingId === reward.id" @click="toggleStatus(reward)">
                      {{ reward.is_active ? t('rewardsAdmin.inactive') : t('rewardsAdmin.active') }}
                    </ComicButton>
                  </td>
                </tr>

                <tr v-if="loading">
                  <td colspan="7" class="empty-state">{{ t('rewardsAdmin.loading') }}</td>
                </tr>

                <tr v-else-if="rewardsError">
                  <td colspan="7" class="empty-state">
                    <span class="form-error" role="alert">{{ rewardsError }}</span>
                    <ComicButton variant="cream" size="sm" class="mt-4" @click="fetchRewards">{{ t('rewardsAdmin.refresh') }}</ComicButton>
                  </td>
                </tr>

                <tr v-else-if="rewards.length === 0">
                  <td colspan="7" class="empty-state">
                    <strong>{{ t('rewardsAdmin.empty') }}</strong>
                    <span>{{ t('rewardsAdmin.emptyHint') }}</span>
                    <ComicButton variant="primary" size="sm" class="mt-4" @click="openCreateModal">{{ t('rewardsAdmin.add') }}</ComicButton>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>

          <div class="panel-footer">
            <span>{{ rewards.length }}</span>
            <ComicButton variant="ghost" size="sm" @click="fetchRewards" :disabled="loading">
              {{ loading ? t('rewardsAdmin.loading') : '↻ ' + t('rewardsAdmin.refresh') }}
            </ComicButton>
          </div>
        </section>

        <footer class="rewards-footer">
          <span>{{ t('admin.adminPanel') }}</span>
          <span>{{ t('admin.management') }}</span>
        </footer>
      </main>
    </div>

    <div v-if="modalOpen" class="modal-overlay" @click.self="modalOpen = false">
      <div class="rewards-modal">
        <div class="modal-heading">
          <div>
            <span class="eyebrow">{{ t('rewards.title') }}</span>
            <h2>{{ isEdit ? t('rewardsAdmin.edit') : t('rewardsAdmin.create') }}</h2>
          </div>
          <button class="close-button" @click="modalOpen = false">×</button>
        </div>

        <form @submit.prevent="saveReward">
          <p v-if="formError" class="form-error" role="alert">{{ formError }}</p>

          <div class="form-field">
            <label for="reward-name">{{ t('rewardsAdmin.formName') }} <span>*</span></label>
            <input
              id="reward-name"
              v-model="form.name"
              type="text"
              required
              maxlength="100"
              :placeholder="t('rewardsAdmin.formNameHint')"
            />
            <small>{{ t('rewardsAdmin.formNameHint') }}</small>
          </div>

          <div class="form-field">
            <label for="reward-description">{{ t('rewardsAdmin.formDescription') }}</label>
            <textarea
              id="reward-description"
              v-model="form.description"
              rows="3"
              :placeholder="t('rewardsAdmin.formDescriptionHint')"
            ></textarea>
            <small>{{ t('rewardsAdmin.formDescriptionHint') }}</small>
          </div>

          <div class="form-grid">
            <div class="form-field">
              <label for="reward-type">{{ t('rewardsAdmin.formType') }} <span>*</span></label>
              <select id="reward-type" v-model="form.type" @change="onTypeChange">
                <option value="voucher">{{ t('rewardsAdmin.typeVoucher') }}</option>
                <option value="badge">{{ t('rewardsAdmin.typeBadge') }}</option>
              </select>
            </div>

            <div class="form-field">
              <label for="reward-cost">{{ t('rewardsAdmin.formCost') }} <span>*</span></label>
              <input id="reward-cost" v-model.number="form.cost_points" type="number" min="1" required />
              <small>{{ t('rewardsAdmin.formCostHint') }}</small>
            </div>

            <div class="form-field">
              <label for="reward-stock">{{ t('rewardsAdmin.formStock') }} <span>*</span></label>
              <input id="reward-stock" v-model.number="form.stock" type="number" min="0" required />
            </div>
          </div>

          <div v-if="form.type === 'voucher'" class="form-grid">
            <div class="form-field">
              <label for="reward-discount-type">{{ t('rewardsAdmin.formDiscountType') }} <span>*</span></label>
              <select id="reward-discount-type" v-model="form.discount_type">
                <option value="nominal">{{ t('voucherAdmin.nominal') }}</option>
                <option value="percentage">{{ t('voucherAdmin.percentage') }}</option>
              </select>
            </div>

            <div class="form-field">
              <label for="reward-discount-value">{{ t('rewardsAdmin.formDiscountValue') }} <span>*</span></label>
              <input id="reward-discount-value" v-model.number="form.discount_value" type="number" min="1" required />
            </div>

            <div class="form-field">
              <label for="reward-minimum-spend">{{ t('rewardsAdmin.formMinimumSpend') }}</label>
              <input id="reward-minimum-spend" v-model.number="form.minimum_spend" type="number" min="0" />
            </div>
          </div>

          <div v-if="form.type === 'badge'" class="form-grid">
            <div class="form-field">
              <label for="reward-badge-name">{{ t('rewardsAdmin.formBadgeName') }} <span>*</span></label>
              <input id="reward-badge-name" v-model="form.badge_name" type="text" required maxlength="100" />
              <small>{{ t('rewardsAdmin.formBadgeNameHint') }}</small>
            </div>

            <div class="form-field">
              <label for="reward-badge-image">{{ t('rewardsAdmin.formBadgeImage') }}</label>
              <input id="reward-badge-image" v-model="form.badge_image_url" type="url" maxlength="500" />
              <small>{{ t('rewardsAdmin.formBadgeImageHint') }}</small>
            </div>
          </div>

          <div class="form-field">
            <label class="checkbox-field">
              <input v-model="form.is_active" type="checkbox" />
              <span>{{ t('rewardsAdmin.formActive') }}</span>
            </label>
          </div>

          <div class="modal-actions">
            <ComicButton variant="cream" @click="modalOpen = false">
              {{ t('rewardsAdmin.cancel') }}
            </ComicButton>
            <ComicButton type="submit" variant="primary" :disabled="saving">
              {{ saving ? t('common.saving') : isEdit ? t('rewardsAdmin.save') : t('rewardsAdmin.create') }}
            </ComicButton>
          </div>
        </form>
      </div>
    </div>

    <div v-if="redemptionsOpen" class="modal-overlay" @click.self="redemptionsOpen = false">
      <div class="rewards-modal">
        <div class="modal-heading">
          <div>
            <span class="eyebrow">{{ redemptionReward?.name }}</span>
            <h2>{{ t('rewardsAdmin.redemptions') }}</h2>
          </div>
          <button class="close-button" @click="redemptionsOpen = false">×</button>
        </div>

        <p v-if="redemptionsLoading" class="muted-text">{{ t('rewardsAdmin.loading') }}</p>
        <p v-else-if="redemptionsError" class="form-error" role="alert">{{ redemptionsError }}</p>
        <p v-else-if="redemptions.length === 0" class="muted-text">{{ t('rewardsAdmin.redemptionsEmpty') }}</p>
        <div v-else class="table-wrapper">
          <table>
            <thead>
              <tr>
                <th>ID</th>
                <th>{{ t('rewardsAdmin.redemptionItem').toUpperCase() }}</th>
                <th>{{ t('rewardsAdmin.redemptionUser').toUpperCase() }}</th>
                <th>{{ t('rewardsAdmin.redemptionCost').toUpperCase() }}</th>
                <th>{{ t('rewardsAdmin.redemptionDate').toUpperCase() }}</th>
                <th>{{ t('rewardsAdmin.redemptionVoucherCode').toUpperCase() }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="redemption in redemptions" :key="redemption.id">
                <td class="id-cell">#{{ redemption.id }}</td>
                <td>{{ redemption.reward?.name || '—' }}</td>
                <td>
                  <div class="cell-main">{{ redemption.user?.name || '—' }}</div>
                  <div class="cell-sub">{{ redemption.user?.email || '' }}</div>
                </td>
                <td>{{ redemption.points_spent }}</td>
                <td>{{ formatDate(redemption.created_at) }}</td>
                <td>{{ redemption.issued_voucher?.code || '—' }}</td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </div>

    <div v-if="accountsOpen" class="modal-overlay" @click.self="accountsOpen = false">
      <div class="rewards-modal wide">
        <div class="modal-heading">
          <div>
            <span class="eyebrow">{{ t('rewards.title') }}</span>
            <h2>{{ t('rewardsAdmin.accountsTitle') }}</h2>
          </div>
          <button class="close-button" @click="accountsOpen = false">×</button>
        </div>

        <div class="panel-tools" style="margin-bottom: 16px;">
          <div class="search-box" style="max-width: 400px;">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <circle cx="11" cy="11" r="7" />
              <path d="m16 16 4 4" />
            </svg>
            <input
              v-model="accountsSearch"
              type="search"
              :placeholder="t('rewardsAdmin.accountsSearch')"
              @keyup.enter="fetchAccounts"
            />
            <button v-if="accountsSearch" @click="accountsSearch = ''; fetchAccounts()">{{ t('rewardsAdmin.clear') }}</button>
          </div>
        </div>

        <div class="table-wrapper">
          <p v-if="accountsLoading" class="muted-text">{{ t('rewardsAdmin.loading') }}</p>
          <p v-else-if="accountsError" class="form-error" role="alert">{{ accountsError }}</p>
          <table v-else-if="accounts.length > 0">
            <thead>
              <tr>
                <th class="id-column">ID</th>
                <th>{{ t('rewardsAdmin.accountUser').toUpperCase() }}</th>
                <th>{{ t('rewardsAdmin.accountBalance').toUpperCase() }}</th>
                <th>{{ t('rewardsAdmin.accountLifetimeEarned').toUpperCase() }}</th>
                <th>{{ t('rewardsAdmin.accountLifetimeSpent').toUpperCase() }}</th>
                <th class="actions-column">{{ t('rewardsAdmin.accountActions').toUpperCase() }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="account in accounts" :key="account.id">
                <td class="id-cell">#{{ account.user_id }}</td>
                <td>
                  <div class="cell-main">{{ account.user?.name || '—' }}</div>
                  <div class="cell-sub">{{ account.user?.email || '' }}</div>
                </td>
                <td class="balance-cell">{{ account.balance }}</td>
                <td>{{ account.lifetime_earned }}</td>
                <td>{{ account.lifetime_redeemed }}</td>
                <td class="actions-cell">
                  <ComicButton variant="primary" size="sm" @click="openAdjustModal(account)">{{ t('rewardsAdmin.adjustPoints') }}</ComicButton>
                  <ComicButton variant="cream" size="sm" @click="openAccountLedger(account)">{{ t('rewardsAdmin.ledgerTitle') }}</ComicButton>
                </td>
              </tr>
            </tbody>
          </table>

          <p v-else class="empty-state">{{ t('rewardsAdmin.accountsEmpty') }}</p>
        </div>
      </div>
    </div>

    <div v-if="adjustOpen" class="modal-overlay" @click.self="adjustOpen = false">
      <div class="rewards-modal">
        <div class="modal-heading">
          <div>
            <span class="eyebrow">{{ t('rewards.title') }}</span>
            <h2>{{ t('rewardsAdmin.adjustTitle') }}</h2>
          </div>
          <button class="close-button" @click="adjustOpen = false">×</button>
        </div>

        <form @submit.prevent="saveAdjustment">
          <p v-if="adjustError" class="form-error" role="alert">{{ adjustError }}</p>
          <p class="adjust-hint">{{ t('rewardsAdmin.adjustHint') }}</p>

          <div class="form-field">
            <label for="adjust-amount">{{ t('rewardsAdmin.adjustAmount') }} <span>*</span></label>
            <input
              id="adjust-amount"
              v-model.number="adjustForm.amount"
              type="number"
              required
              step="1"
            />
            <small>{{ t('rewardsAdmin.adjustAmountHint') }}</small>
          </div>

          <div class="form-field">
            <label for="adjust-reason">{{ t('rewardsAdmin.adjustReason') }} <span>*</span></label>
            <textarea
              id="adjust-reason"
              v-model="adjustForm.reason"
              rows="3"
              required
              :placeholder="t('rewardsAdmin.adjustReasonHint')"
            ></textarea>
            <small>{{ t('rewardsAdmin.adjustReasonHint') }}</small>
          </div>

          <p class="adjust-confirm" v-if="adjustTarget">
            {{ t('rewardsAdmin.adjustConfirm', { 
              user: accountDisplayName(adjustTarget), 
              amount: adjustForm.amount >= 0 ? '+' + adjustForm.amount : adjustForm.amount, 
              reason: adjustForm.reason 
            }) }}
          </p>

          <div class="modal-actions">
            <ComicButton variant="cream" @click="adjustOpen = false">
              {{ t('rewardsAdmin.cancel') }}
            </ComicButton>
            <ComicButton type="submit" variant="primary" :disabled="adjustSaving">
              {{ adjustSaving ? t('common.saving') : t('rewardsAdmin.adjustPoints') }}
            </ComicButton>
          </div>
        </form>
      </div>
    </div>

    <div v-if="ledgerOpen" class="modal-overlay" @click.self="ledgerOpen = false">
      <div class="rewards-modal wide">
        <div class="modal-heading">
          <div>
            <span class="eyebrow">{{ accountDisplayName(ledgerTarget) }}</span>
            <h2>{{ t('rewardsAdmin.ledgerTitle') }}</h2>
          </div>
          <button class="close-button" @click="ledgerOpen = false">×</button>
        </div>

        <p v-if="ledgerLoading" class="muted-text">{{ t('rewardsAdmin.loading') }}</p>
        <p v-else-if="userLedger.length === 0" class="muted-text">{{ t('rewardsAdmin.ledgerEmpty') }}</p>
        <div v-else class="table-wrapper">
          <table>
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
              <tr v-for="entry in userLedger" :key="entry.id">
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

const rewards = ref<any[]>([])
const totalRedemptions = ref(0)
const modalOpen = ref(false)
const isEdit = ref(false)
const editId = ref<number | null>(null)
const searchQuery = ref('')
const typeFilter = ref<'all' | 'voucher' | 'badge'>('all')
const statusFilter = ref<'all' | 'active' | 'inactive'>('all')
const loading = ref(false)
const rewardsError = ref('')
const saving = ref(false)
const togglingId = ref<number | null>(null)
const formError = ref('')

const redemptionsOpen = ref(false)
const redemptionsLoading = ref(false)
const redemptions = ref<any[]>([])
const redemptionsError = ref('')
const redemptionReward = ref<any>(null)

const accountsOpen = ref(false)
const accountsLoading = ref(false)
const accountsError = ref('')
const accounts = ref<any[]>([])
const accountsSearch = ref('')

const adjustOpen = ref(false)
const adjustSaving = ref(false)
const adjustTarget = ref<any>(null)
const adjustError = ref('')
const adjustForm = ref({ amount: 0, reason: '' })

const ledgerOpen = ref(false)
const ledgerLoading = ref(false)
const userLedger = ref<any[]>([])
const ledgerTarget = ref<any>(null)

const emptyForm = () => ({
  name: '',
  description: '',
  type: 'voucher' as 'voucher' | 'badge',
  cost_points: 100,
  stock: 0,
  discount_type: 'nominal' as 'nominal' | 'percentage',
  discount_value: 10000,
  minimum_spend: 0,
  badge_name: '',
  badge_image_url: '',
  is_active: true
})

const form = ref(emptyForm())

function apiErrorMessage(err: any, fallback: string) {
  return err?.data?.message || err?.data?.error || fallback
}

const parseRewardMetadata = (reward: any): Record<string, any> => {
  if (!reward?.metadata) return {}
  if (typeof reward.metadata === 'object') return reward.metadata
  try {
    const parsed = JSON.parse(reward.metadata)
    return parsed && typeof parsed === 'object' ? parsed : {}
  } catch {
    return {}
  }
}

const rewardTypeLabel = (type: string) => {
  if (type === 'voucher') return t('rewardsAdmin.typeVoucher')
  if (type === 'badge') return t('rewardsAdmin.typeBadge')
  return type
}

const accountDisplayName = (account: any) => {
  if (!account) return ''
  return account.user?.name || account.user?.email || `#${account.user_id}`
}

const fetchTotalRedemptions = async () => {
  try {
    const res: any = await apiFetch('/admin/rewards/redemptions?limit=1')
    totalRedemptions.value = Number(res?.pagination?.total || 0)
  } catch (err: any) {
    console.error('Error redemptions count:', err)
  }
}

const fetchRewards = async () => {
  loading.value = true
  rewardsError.value = ''
  try {
    const params = new URLSearchParams()
    const q = searchQuery.value.trim()
    if (q) params.set('q', q)
    if (typeFilter.value !== 'all') params.set('reward_type', typeFilter.value)
    if (statusFilter.value !== 'all') params.set('is_active', statusFilter.value === 'active' ? 'true' : 'false')
    const suffix = params.toString() ? `?${params.toString()}` : ''
    const res: any = await apiFetch(`/admin/rewards/items${suffix}`)
    rewards.value = Array.isArray(res?.data) ? res.data : []
  } catch (err: any) {
    console.error('Error rewards:', err)
    rewards.value = []
    rewardsError.value = apiErrorMessage(err, t('rewardsAdmin.loadError'))
    toast.error(rewardsError.value, t('common.error'))
  } finally {
    loading.value = false
  }
  await fetchTotalRedemptions()
}

const fetchAccounts = async () => {
  accountsLoading.value = true
  accountsError.value = ''
  try {
    const params = new URLSearchParams()
    const q = accountsSearch.value.trim()
    if (q) params.set('q', q)
    const suffix = params.toString() ? `?${params.toString()}` : ''
    const res: any = await apiFetch(`/admin/rewards/accounts${suffix}`)
    accounts.value = Array.isArray(res?.data) ? res.data : []
  } catch (err: any) {
    console.error('Error accounts:', err)
    accounts.value = []
    accountsError.value = apiErrorMessage(err, t('rewardsAdmin.loadError'))
    toast.error(accountsError.value, t('common.error'))
  } finally {
    accountsLoading.value = false
  }
}

const clearSearch = () => {
  searchQuery.value = ''
  fetchRewards()
}

const openCreateModal = () => {
  isEdit.value = false
  editId.value = null
  formError.value = ''
  form.value = emptyForm()
  modalOpen.value = true
}

const openEditModal = (reward: any) => {
  isEdit.value = true
  editId.value = reward.id
  formError.value = ''
  const metadata = parseRewardMetadata(reward)
  form.value = {
    name: reward.name || '',
    description: reward.description || '',
    type: reward.reward_type === 'badge' ? 'badge' : 'voucher',
    cost_points: Number(reward.points_cost || 0),
    stock: Number(reward.stock || 0),
    discount_type: metadata.discount_type === 'percentage' ? 'percentage' : 'nominal',
    discount_value: Number(metadata.discount_value || 0),
    minimum_spend: Number(metadata.minimum_spend || 0),
    badge_name: metadata.name || reward.name || '',
    badge_image_url: metadata.image_url || reward.image_url || '',
    is_active: reward.is_active !== false
  }
  modalOpen.value = true
}

const onTypeChange = () => {
  if (form.value.type === 'voucher') {
    form.value.badge_name = ''
    form.value.badge_image_url = ''
  } else {
    form.value.discount_type = 'nominal'
    form.value.discount_value = 0
    form.value.minimum_spend = 0
  }
}

const validateForm = () => {
  const name = form.value.name.trim()
  if (!name || name.length > 100) return false
  if (!(form.value.cost_points >= 1)) return false
  if (!(form.value.stock >= 0)) return false
  if (form.value.type === 'voucher') {
    if (form.value.discount_type !== 'nominal' && form.value.discount_type !== 'percentage') return false
    if (!(Number(form.value.discount_value) >= 1)) return false
    if (Number(form.value.minimum_spend) < 0) return false
    if (form.value.discount_type === 'percentage' && Number(form.value.discount_value) > 100) return false
  }
  if (form.value.type === 'badge' && !form.value.badge_name.trim()) return false
  return true
}

const saveReward = async () => {
  if (saving.value) return
  formError.value = ''
  if (!validateForm()) {
    formError.value = t('rewardsAdmin.invalidForm')
    return
  }

  const payload: Record<string, any> = {
    name: form.value.name.trim(),
    description: form.value.description.trim(),
    reward_type: form.value.type,
    points_cost: Number(form.value.cost_points),
    stock: Number(form.value.stock),
    is_active: Boolean(form.value.is_active),
    image_url: '',
    metadata: ''
  }

  if (form.value.type === 'voucher') {
    payload.metadata = JSON.stringify({
      discount_type: form.value.discount_type,
      discount_value: Number(form.value.discount_value),
      minimum_spend: Number(form.value.minimum_spend || 0)
    })
  } else {
    const imageUrl = form.value.badge_image_url.trim()
    payload.image_url = imageUrl
    payload.metadata = JSON.stringify({
      name: form.value.badge_name.trim(),
      image_url: imageUrl
    })
  }

  saving.value = true
  try {
    if (isEdit.value && editId.value) {
      await apiFetch(`/admin/rewards/items/${editId.value}`, { method: 'PUT', body: payload })
      toast.success(t('rewardsAdmin.updated'), t('rewardsAdmin.title'))
    } else {
      await apiFetch('/admin/rewards/items', { method: 'POST', body: payload })
      toast.success(t('rewardsAdmin.created'), t('rewardsAdmin.title'))
    }
    modalOpen.value = false
    await fetchRewards()
  } catch (err: any) {
    formError.value = apiErrorMessage(err, t('rewardsAdmin.saveError'))
    toast.error(formError.value, t('common.error'))
  } finally {
    saving.value = false
  }
}

const toggleStatus = async (reward: any) => {
  if (togglingId.value !== null) return
  togglingId.value = reward.id
  try {
    await apiFetch(`/admin/rewards/items/${reward.id}/status`, {
      method: 'PATCH',
      body: { is_active: !reward.is_active }
    })
    toast.success(t('rewardsAdmin.statusChanged'), t('rewardsAdmin.title'))
    await fetchRewards()
  } catch (err: any) {
    toast.error(apiErrorMessage(err, t('rewardsAdmin.saveError')), t('common.error'))
  } finally {
    togglingId.value = null
  }
}

const openRedemptions = async (reward: any) => {
  redemptionReward.value = reward
  redemptions.value = []
  redemptionsError.value = ''
  redemptionsOpen.value = true
  redemptionsLoading.value = true
  try {
    const res: any = await apiFetch(`/admin/rewards/redemptions?reward_item_id=${reward.id}&limit=200`)
    redemptions.value = Array.isArray(res?.data) ? res.data : []
  } catch (err: any) {
    redemptionsError.value = apiErrorMessage(err, t('rewardsAdmin.loadError'))
    toast.error(redemptionsError.value, t('common.error'))
  } finally {
    redemptionsLoading.value = false
  }
}

const stockLabel = (reward: any) => {
  const stock = Number(reward.stock || 0)
  return stock > 0 ? String(stock) : t('rewardsAdmin.unlimited')
}

const openAccountsModal = () => {
  accountsOpen.value = true
  accountsSearch.value = ''
  fetchAccounts()
}

const openAdjustModal = (account: any) => {
  adjustTarget.value = account
  adjustForm.value = { amount: 0, reason: '' }
  adjustError.value = ''
  adjustOpen.value = true
}

const saveAdjustment = async () => {
  if (!adjustTarget.value || adjustSaving) return
  adjustError.value = ''
  
  if (!adjustForm.value.reason.trim()) {
    adjustError.value = t('rewardsAdmin.adjustReasonHint')
    return
  }
  if (adjustForm.value.amount === 0) {
    adjustError.value = t('rewardsAdmin.adjustAmountHint')
    return
  }

  adjustSaving.value = true
  try {
    await apiFetch(`/admin/rewards/accounts/${adjustTarget.value.user_id}/adjust`, {
      method: 'POST',
      body: {
        amount: adjustForm.value.amount,
        reason: adjustForm.value.reason.trim()
      }
    })
    toast.success(t('rewardsAdmin.adjustSuccess'), t('rewardsAdmin.title'))
    adjustOpen.value = false
    await fetchAccounts()
  } catch (err: any) {
    adjustError.value = apiErrorMessage(err, t('rewardsAdmin.adjustError', { error: 'Unknown error' }))
    toast.error(adjustError.value, t('common.error'))
  } finally {
    adjustSaving.value = false
  }
}

const openAccountLedger = async (account: any) => {
  ledgerTarget.value = account
  userLedger.value = []
  ledgerOpen.value = true
  ledgerLoading.value = true
  try {
    const res: any = await apiFetch(`/admin/rewards/accounts/${account.user_id}/ledger`)
    userLedger.value = Array.isArray(res?.data) ? res.data : []
  } catch (err: any) {
    toast.error(apiErrorMessage(err, t('rewardsAdmin.loadError')), t('common.error'))
  } finally {
    ledgerLoading.value = false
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

onMounted(() => {
  if (!authStore.isAuthenticated || !authStore.isAdmin) {
    navigateTo('/admin/login')
    return
  }
  fetchRewards()
})
</script>

<style scoped>
.rewards-admin {
  --gs-admin-accent-text: var(--gs-color-accent);
  min-height: 100vh;
  display: flex;
  background-color: var(--gs-color-background);
  background-image: radial-gradient(rgba(42, 43, 46, 0.06) 1.1px, transparent 1.5px);
  background-size: 11px 11px;
  color: var(--gs-color-text);
}

.rewards-main {
  min-width: 0;
  flex: 1;
  background: var(--gs-color-background);
}

.rewards-header {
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

.header-actions {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}

.eyebrow {
  color: var(--gs-admin-accent-text);
  font-size: 10px;
  font-weight: 800;
  letter-spacing: 1.7px;
}

.rewards-header h1 {
  margin-top: 5px;
  color: var(--gs-color-text);
  font-size: 23px;
  font-family: Impact, "Arial Black", sans-serif;
}

.rewards-header p {
  margin-top: 3px;
  color: var(--gs-color-text-muted);
  font-size: 12px;
}

.rewards-content {
  max-width: 1600px;
  margin: 0 auto;
  padding: 30px 36px;
}

.summary-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 15px;
}

.summary-card {
  padding: 19px 21px;
  border: 1px solid var(--gs-color-border);
  border-top: 3px solid var(--gs-color-secondary);
  border-radius: 2px;
  background: var(--gs-color-surface-raised);
  box-shadow: 5px 5px 0 rgba(42, 43, 46, 0.16);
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

.panel-tools {
  display: flex;
  gap: 10px;
  flex-wrap: wrap;
  align-items: center;
}

.filter-select,
.search-box input,
.form-field input,
.form-field select,
.form-field textarea {
  padding: 10px 12px;
  border: 1px solid var(--gs-color-border);
  background: var(--gs-color-surface);
  color: var(--gs-color-text);
  font-size: 12px;
}

.search-box {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 0 10px;
  border: 1px solid var(--gs-color-border);
  background: var(--gs-color-surface);
}

.search-box svg {
  width: 16px;
  height: 16px;
  flex-shrink: 0;
  color: var(--gs-color-text-muted);
}

.search-box input {
  border: 0;
  padding-left: 0;
  min-width: 200px;
}

.search-box button {
  border: 0;
  background: transparent;
  color: var(--gs-color-accent);
  font-size: 11px;
  font-weight: 800;
  cursor: pointer;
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

.actions-column {
  min-width: 210px;
}

.id-cell {
  color: var(--gs-color-text-muted);
  font-weight: 700;
}

.cell-main {
  font-weight: 700;
}

.cell-sub {
  margin-top: 3px;
  color: var(--gs-color-text-muted);
  font-size: 11px;
}

.type-badge {
  display: inline-block;
  padding: 3px 9px;
  border: 1.5px solid var(--gs-color-text);
  border-radius: var(--gs-radius-btn);
  font-size: 10px;
  font-weight: 800;
  letter-spacing: 0.06em;
}

.type-badge.voucher {
  background: var(--gs-color-surface-muted);
  color: var(--gs-color-accent);
}

.type-badge.badge {
  background: var(--gs-color-surface-muted);
  color: var(--gs-color-secondary);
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

.status-badge.is-active {
  background: var(--gs-color-surface-muted);
  color: var(--gs-color-primary);
}

.status-badge.is-inactive {
  background: var(--gs-color-surface-muted);
  color: var(--gs-color-text-muted);
}

.balance-cell {
  font-weight: 700;
  color: var(--gs-color-accent);
}

.actions-cell {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}

.empty-state {
  text-align: center;
  padding: 44px 20px !important;
  color: var(--gs-color-text-muted);
}

.empty-state strong {
  display: block;
  color: var(--gs-color-text);
  font-size: 15px;
  margin-bottom: 6px;
}

.empty-state .mt-4 {
  margin-top: 16px;
}

.panel-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 16px 24px;
  border-top: 1px solid var(--gs-color-border);
  color: var(--gs-color-text-muted);
  font-size: 12px;
}

.rewards-footer {
  display: flex;
  justify-content: space-between;
  margin-top: 24px;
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

.rewards-modal {
  width: min(880px, 100%);
  padding: 26px;
  border: 2px solid var(--gs-color-text);
  border-radius: 2px;
  background: var(--gs-color-surface-raised);
  box-shadow: 8px 8px 0 var(--gs-color-accent);
  color: var(--gs-color-text);
}

.rewards-modal.wide {
  width: min(1100px, 100%);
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

.adjust-hint,
.adjust-confirm {
  margin-bottom: 14px;
  padding: 10px 12px;
  background: var(--gs-color-surface-muted);
  border: 1px solid var(--gs-color-border);
  border-radius: 2px;
  font-size: 12px;
  color: var(--gs-color-text);
}

.adjust-confirm {
  font-weight: 700;
  background: rgba(107, 31, 51, 0.1);
  border-color: var(--gs-color-accent);
}

.form-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 14px;
}

.form-field {
  margin-bottom: 14px;
}

.form-field label,
.field-label {
  display: block;
  margin-bottom: 7px;
  color: var(--gs-color-text);
  font-size: 11px;
  font-weight: 800;
  letter-spacing: 0.04em;
}

.form-field label span,
.field-label span {
  color: var(--gs-color-danger);
}

.form-field input,
.form-field select,
.form-field textarea {
  width: 100%;
}

.code-input {
  text-transform: uppercase;
  font-family: ui-monospace, monospace;
  font-weight: 800;
  letter-spacing: 0.04em;
}

.form-field small {
  display: block;
  margin-top: 6px;
  color: var(--gs-color-text-muted);
  font-size: 11px;
  line-height: 1.5;
}

.checkbox-field {
  display: flex;
  align-items: center;
  gap: 9px;
  margin-bottom: 14px;
  font-size: 12px;
  font-weight: 700;
  cursor: pointer;
}

.muted-text {
  color: var(--gs-color-text-muted);
  font-size: 12px;
}

.modal-actions {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
  margin-top: 20px;
  flex-wrap: wrap;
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

@media (max-width: 900px) {
  .rewards-header {
    padding: 20px;
    flex-direction: column;
    align-items: flex-start;
  }

  .rewards-content {
    padding: 22px 16px;
  }

  .summary-grid {
    grid-template-columns: 1fr;
  }

  .form-grid {
    grid-template-columns: 1fr;
  }

  .rewards-modal {
    padding: 20px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .rewards-admin *,
  .rewards-admin *::before,
  .rewards-admin *::after {
    transition: none !important;
    animation: none !important;
  }
}
</style>