<template>
  <div class="voucher-admin">
    <AdminSidebar />

    <div class="voucher-main">
      <header class="voucher-header">
        <div>
          <span class="eyebrow">{{ t('admin.controlPanel') }}</span>
          <h1>{{ t('voucherAdmin.title') }}</h1>
          <p>{{ t('voucherAdmin.description') }}</p>
        </div>

        <ComicButton variant="primary" @click="openCreateModal">
          <span>＋</span> {{ t('voucherAdmin.add') }}
        </ComicButton>
      </header>

      <main class="voucher-content">
        <section class="summary-grid">
          <article class="summary-card">
            <span class="summary-label">{{ t('voucherAdmin.total') }}</span>
            <strong>{{ vouchers.length }}</strong>
          </article>

          <article class="summary-card">
            <span class="summary-label">{{ t('voucherAdmin.activeCount') }}</span>
            <strong>{{ vouchers.filter(item => item.is_active).length }}</strong>
          </article>

          <article class="summary-card">
            <span class="summary-label">{{ t('voucherAdmin.totalUsed') }}</span>
            <strong>{{ vouchers.reduce((sum, item) => sum + Number(item.used_count || 0), 0) }}</strong>
          </article>
        </section>

        <section class="voucher-panel">
          <div class="panel-heading">
            <div>
              <span class="eyebrow">{{ t('voucher.title') }}</span>
              <h2>{{ t('voucherAdmin.title') }}</h2>
            </div>

            <div class="panel-tools">
              <select v-model="statusFilter" class="filter-select" @change="fetchVouchers">
                <option value="all">{{ t('voucherAdmin.allStatus') }}</option>
                <option value="active">{{ t('voucherAdmin.active') }}</option>
                <option value="inactive">{{ t('voucherAdmin.inactive') }}</option>
              </select>

              <div class="search-box">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                  <circle cx="11" cy="11" r="7" />
                  <path d="m16 16 4 4" />
                </svg>
                <input
                  v-model="searchQuery"
                  type="search"
                  :placeholder="t('voucherAdmin.search')"
                  @keyup.enter="fetchVouchers"
                />
                <button v-if="searchQuery" @click="clearSearch">{{ t('voucherAdmin.clear') }}</button>
              </div>
            </div>
          </div>

          <div class="table-wrapper">
            <table>
              <thead>
                <tr>
                  <th class="id-column">ID</th>
                  <th>{{ t('voucherAdmin.code').toUpperCase() }}</th>
                  <th>{{ t('voucherAdmin.typeValue').toUpperCase() }}</th>
                  <th>{{ t('voucherAdmin.minSpend').toUpperCase() }}</th>
                  <th>{{ t('voucherAdmin.quota').toUpperCase() }}</th>
                  <th>{{ t('voucherAdmin.perUser').toUpperCase() }}</th>
                  <th>{{ t('voucherAdmin.period').toUpperCase() }}</th>
                  <th>{{ t('voucherAdmin.scope').toUpperCase() }}</th>
                  <th>{{ t('voucherAdmin.assignedUser').toUpperCase() }}</th>
                  <th>{{ t('voucherAdmin.status').toUpperCase() }}</th>
                  <th class="actions-column">{{ t('voucherAdmin.actions').toUpperCase() }}</th>
                </tr>
              </thead>

              <tbody>
                <tr v-for="voucher in vouchers" :key="voucher.id">
                  <td class="id-cell">#{{ voucher.id }}</td>
                  <td><span class="code-cell">{{ voucher.code }}</span></td>
                  <td>
                    <div class="cell-main">{{ typeValueLabel(voucher) }}</div>
                    <div class="cell-sub">{{ voucher.discount_type === 'percentage' ? t('voucherAdmin.percentage') : t('voucherAdmin.nominal') }}<span v-if="voucher.max_discount_amount > 0"> · max {{ formatRupiah(voucher.max_discount_amount) }}</span></div>
                  </td>
                  <td>{{ voucher.minimum_spend > 0 ? formatRupiah(voucher.minimum_spend) : '—' }}</td>
                  <td>{{ quotaLabel(voucher) }}</td>
                  <td>{{ perUserLabel(voucher) }}</td>
                  <td class="period-cell">{{ periodLabel(voucher) }}</td>
                  <td>
                    <span class="scope-cell">{{ scopeLabel(voucher) }}</span>
                    <div v-if="voucher.scope === 'games'" class="cell-sub">{{ (voucher.games || []).map(g => g.name).join(', ') }}</div>
                    <div v-if="voucher.scope === 'genres'" class="cell-sub">{{ (voucher.genres || []).map(g => g.name).join(', ') }}</div>
                  </td>
                  <td>{{ assignedLabel(voucher) }}</td>
                  <td>
                    <span class="status-badge" :class="voucher.is_active ? 'is-active' : 'is-inactive'">
                      {{ voucher.is_active ? t('voucherAdmin.active') : t('voucherAdmin.inactive') }}
                    </span>
                  </td>
                  <td class="actions-cell">
                    <ComicButton variant="cream" size="sm" @click="openEditModal(voucher)">{{ t('voucherAdmin.edit') }}</ComicButton>
                    <ComicButton variant="cream" size="sm" @click="openRedemptions(voucher)">{{ t('voucherAdmin.redemptions') }}</ComicButton>
                    <ComicButton variant="primary" size="sm" :disabled="togglingId === voucher.id" @click="toggleStatus(voucher)">
                      {{ voucher.is_active ? t('voucherAdmin.inactive') : t('voucherAdmin.active') }}
                    </ComicButton>
                  </td>
                </tr>

                <tr v-if="loading">
                  <td colspan="11" class="empty-state">{{ t('voucherAdmin.loading') }}</td>
                </tr>

                <tr v-else-if="vouchers.length === 0">
                  <td colspan="11" class="empty-state">
                    <strong>{{ t('voucherAdmin.empty') }}</strong>
                    <span>{{ t('voucherAdmin.emptyHint') }}</span>
                    <ComicButton variant="primary" size="sm" class="mt-4" @click="openCreateModal">{{ t('voucherAdmin.add') }}</ComicButton>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>

          <div class="panel-footer">
            <span>{{ vouchers.length }}</span>
            <ComicButton variant="ghost" size="sm" @click="fetchVouchers" :disabled="loading">
              {{ loading ? t('voucherAdmin.loading') : '↻ ' + t('voucherAdmin.refresh') }}
            </ComicButton>
          </div>
        </section>

        <footer class="voucher-footer">
          <span>{{ t('admin.adminPanel') }}</span>
          <span>{{ t('admin.management') }}</span>
        </footer>
      </main>
    </div>

    <div v-if="modalOpen" class="modal-overlay" @click.self="modalOpen = false">
      <div class="voucher-modal">
        <div class="modal-heading">
          <div>
            <span class="eyebrow">{{ t('voucher.title') }}</span>
            <h2>{{ isEdit ? t('voucherAdmin.edit') : t('voucherAdmin.create') }}</h2>
          </div>
          <button class="close-button" @click="modalOpen = false">×</button>
        </div>

        <form @submit.prevent="saveVoucher">
          <p v-if="formError" class="form-error" role="alert">{{ formError }}</p>

          <div class="form-field">
            <label for="voucher-code-input">{{ t('voucherAdmin.formCode') }} <span>*</span></label>
            <input
              id="voucher-code-input"
              v-model="form.code"
              type="text"
              required
              maxlength="50"
              class="code-input"
              :placeholder="t('voucher.codePlaceholder')"
              @input="form.code = form.code.toUpperCase()"
            />
            <small>{{ t('voucherAdmin.formCodeHint') }}</small>
          </div>

          <div class="form-grid">
            <div class="form-field">
              <label for="voucher-type">{{ t('voucherAdmin.formType') }} <span>*</span></label>
              <select id="voucher-type" v-model="form.discount_type">
                <option value="nominal">{{ t('voucherAdmin.nominal') }}</option>
                <option value="percentage">{{ t('voucherAdmin.percentage') }}</option>
              </select>
            </div>

            <div class="form-field">
              <label for="voucher-value">{{ form.discount_type === 'percentage' ? t('voucherAdmin.formValuePercent') : t('voucherAdmin.formValueNominal') }} <span>*</span></label>
              <input id="voucher-value" v-model.number="form.discount_value" type="number" min="0" required />
            </div>

            <div class="form-field">
              <label for="voucher-max-discount">{{ t('voucherAdmin.formMaxDiscount') }}</label>
              <input id="voucher-max-discount" v-model.number="form.max_discount_amount" type="number" min="0" />
            </div>

            <div class="form-field">
              <label for="voucher-min-spend">{{ t('voucherAdmin.formMinSpend') }}</label>
              <input id="voucher-min-spend" v-model.number="form.minimum_spend" type="number" min="0" />
            </div>

            <div class="form-field">
              <label for="voucher-quota">{{ t('voucherAdmin.formQuota') }}</label>
              <input id="voucher-quota" v-model.number="form.usage_quota" type="number" min="0" />
            </div>

            <div class="form-field">
              <label for="voucher-per-user">{{ t('voucherAdmin.formPerUser') }}</label>
              <input id="voucher-per-user" v-model.number="form.per_user_limit" type="number" min="0" />
            </div>

            <div class="form-field">
              <label for="voucher-starts-at">{{ t('voucherAdmin.formStartsAt') }}</label>
              <input id="voucher-starts-at" v-model="form.starts_at" type="datetime-local" />
            </div>

            <div class="form-field">
              <label for="voucher-ends-at">{{ t('voucherAdmin.formEndsAt') }}</label>
              <input id="voucher-ends-at" v-model="form.ends_at" type="datetime-local" />
            </div>
          </div>

          <div class="form-field">
            <span class="field-label">{{ t('voucherAdmin.scope') }} <span>*</span></span>
            <div class="scope-options">
              <label>
                <input v-model="form.scope" type="radio" value="all" />
                {{ t('voucherAdmin.scopeAll') }}
              </label>
              <label>
                <input v-model="form.scope" type="radio" value="games" />
                {{ t('voucherAdmin.scopeGames') }}
              </label>
              <label>
                <input v-model="form.scope" type="radio" value="genres" />
                {{ t('voucherAdmin.scopeGenres') }}
              </label>
            </div>
          </div>

          <div v-if="form.scope === 'games'" class="form-field">
            <span class="field-label">{{ t('voucherAdmin.selectGames') }} <span>*</span></span>
            <div class="picker-list">
              <label v-for="game in games" :key="game.id" class="picker-item">
                <input v-model="form.game_ids" type="checkbox" :value="game.id" />
                <span>{{ game.name }}</span>
              </label>
              <p v-if="games.length === 0" class="muted-text">—</p>
            </div>
          </div>

          <div v-if="form.scope === 'genres'" class="form-field">
            <span class="field-label">{{ t('voucherAdmin.selectGenres') }} <span>*</span></span>
            <div class="picker-list">
              <label v-for="genre in genres" :key="genre.id" class="picker-item">
                <input v-model="form.genre_ids" type="checkbox" :value="genre.id" />
                <span>{{ genre.name }}</span>
              </label>
              <p v-if="genres.length === 0" class="muted-text">—</p>
            </div>
            <small>{{ t('voucherAdmin.genreMappingNote') }}</small>
          </div>

          <div class="form-grid">
            <div class="form-field">
              <label for="voucher-assigned">{{ t('voucherAdmin.formAssigned') }}</label>
              <select id="voucher-assigned" v-model="form.assigned_user_id">
                <option value="">{{ t('voucherAdmin.allUsers') }}</option>
                <option v-for="user in users" :key="user.id" :value="String(user.id)">
                  {{ user.name }} · {{ user.email }}
                </option>
              </select>
            </div>

            <label class="checkbox-field">
              <input v-model="form.is_active" type="checkbox" />
              <span>{{ t('voucherAdmin.formActive') }}</span>
            </label>
          </div>

          <div class="modal-actions">
            <ComicButton variant="cream" @click="modalOpen = false">
              {{ t('voucherAdmin.cancel') }}
            </ComicButton>
            <ComicButton type="submit" variant="primary" :disabled="saving">
              {{ saving ? t('common.saving') : isEdit ? t('voucherAdmin.save') : t('voucherAdmin.create') }}
            </ComicButton>
          </div>
        </form>
      </div>
    </div>

    <div v-if="redemptionsOpen" class="modal-overlay" @click.self="redemptionsOpen = false">
      <div class="voucher-modal">
        <div class="modal-heading">
          <div>
            <span class="eyebrow">{{ redemptionVoucher?.code }}</span>
            <h2>{{ t('voucherAdmin.redemptions') }}</h2>
          </div>
          <button class="close-button" @click="redemptionsOpen = false">×</button>
        </div>

        <p v-if="redemptionsLoading" class="muted-text">{{ t('voucherAdmin.loading') }}</p>
        <p v-else-if="redemptions.length === 0" class="muted-text">{{ t('voucherAdmin.redemptionsEmpty') }}</p>
        <div v-else class="table-wrapper">
          <table>
            <thead>
              <tr>
                <th>ID</th>
                <th>{{ t('voucherAdmin.assignedUser').toUpperCase() }}</th>
                <th>{{ t('voucherAdmin.redemptionTx').toUpperCase() }}</th>
                <th>{{ t('voucherAdmin.redemptionDiscount').toUpperCase() }}</th>
                <th>{{ t('voucherAdmin.status').toUpperCase() }}</th>
                <th>{{ t('gameOrders.transactionDate').toUpperCase() }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="redemption in redemptions" :key="redemption.id">
                <td class="id-cell">#{{ redemption.id }}</td>
                <td>
                  <div class="cell-main">{{ redemption.user?.name || '—' }}</div>
                  <div class="cell-sub">{{ redemption.user?.email || '' }}</div>
                </td>
                <td>#{{ redemption.game_transaction_id }}</td>
                <td>{{ formatRupiah(redemption.discount_amount) }}</td>
                <td><span class="status-badge" :class="`state-${redemption.state}`">{{ stateLabel(redemption.state) }}</span></td>
                <td>{{ formatDate(redemption.created_at) }}</td>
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

const vouchers = ref<any[]>([])
const games = ref<any[]>([])
const genres = ref<any[]>([])
const users = ref<any[]>([])

const modalOpen = ref(false)
const isEdit = ref(false)
const editId = ref<number | null>(null)
const searchQuery = ref('')
const statusFilter = ref<'all' | 'active' | 'inactive'>('all')
const loading = ref(false)
const saving = ref(false)
const togglingId = ref<number | null>(null)
const formError = ref('')

const redemptionsOpen = ref(false)
const redemptionsLoading = ref(false)
const redemptions = ref<any[]>([])
const redemptionVoucher = ref<any>(null)

const emptyForm = () => ({
  code: '',
  discount_type: 'nominal',
  discount_value: 0,
  max_discount_amount: 0,
  minimum_spend: 0,
  usage_quota: 0,
  per_user_limit: 1,
  starts_at: '',
  ends_at: '',
  is_active: true,
  assigned_user_id: '',
  scope: 'all',
  game_ids: [] as number[],
  genre_ids: [] as number[]
})

const form = ref(emptyForm())

function apiErrorMessage(err: any, fallback: string) {
  return err?.data?.message || err?.data?.error || fallback
}

const fetchVouchers = async () => {
  loading.value = true
  try {
    const params = new URLSearchParams()
    const q = searchQuery.value.trim()
    if (q) params.set('q', q)
    if (statusFilter.value !== 'all') params.set('is_active', statusFilter.value === 'active' ? 'true' : 'false')
    const suffix = params.toString() ? `?${params.toString()}` : ''
    const res: any = await apiFetch(`/admin/vouchers${suffix}`)
    vouchers.value = Array.isArray(res?.data) ? res.data : []
  } catch (err: any) {
    console.error('Error vouchers:', err)
    toast.error(apiErrorMessage(err, t('voucherAdmin.loadError')), t('common.error'))
  } finally {
    loading.value = false
  }
}

const fetchOptions = async () => {
  try {
    const [gamesRes, genresRes, usersRes] = await Promise.all([
      apiFetch<any>('/admin/games?limit=100&page=1'),
      apiFetch<any>('/admin/genres?limit=100&page=1'),
      apiFetch<any>('/admin/users')
    ])
    let allGames: any[] = Array.isArray(gamesRes?.data) ? gamesRes.data : []
    const totalPages = Number(gamesRes?.total_pages || 1)
    for (let page = 2; page <= totalPages; page++) {
      const pageRes: any = await apiFetch(`/admin/games?limit=100&page=${page}`)
      if (Array.isArray(pageRes?.data)) allGames = allGames.concat(pageRes.data)
    }
    games.value = allGames
    let allGenres: any[] = Array.isArray(genresRes?.data) ? genresRes.data : []
    const genrePages = Number(genresRes?.total_pages || 1)
    for (let page = 2; page <= genrePages; page++) {
      const pageRes: any = await apiFetch(`/admin/genres?limit=100&page=${page}`)
      if (Array.isArray(pageRes?.data)) allGenres = allGenres.concat(pageRes.data)
    }
    genres.value = allGenres
    users.value = Array.isArray(usersRes?.data) ? usersRes.data : []
  } catch (err: any) {
    console.error('Error voucher options:', err)
    toast.error(apiErrorMessage(err, t('voucherAdmin.loadError')), t('common.error'))
  }
}

const clearSearch = () => {
  searchQuery.value = ''
  fetchVouchers()
}

function toLocalInput(iso: string | null | undefined) {
  if (!iso) return ''
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) return ''
  const pad = (value: number) => String(value).padStart(2, '0')
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}T${pad(date.getHours())}:${pad(date.getMinutes())}`
}

function fromLocalInput(value: string) {
  if (!value) return null
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? null : date.toISOString()
}

const openCreateModal = () => {
  isEdit.value = false
  editId.value = null
  formError.value = ''
  form.value = emptyForm()
  modalOpen.value = true
}

const openEditModal = (voucher: any) => {
  isEdit.value = true
  editId.value = voucher.id
  formError.value = ''
  form.value = {
    code: voucher.code || '',
    discount_type: voucher.discount_type || 'nominal',
    discount_value: Number(voucher.discount_value || 0),
    max_discount_amount: Number(voucher.max_discount_amount || 0),
    minimum_spend: Number(voucher.minimum_spend || 0),
    usage_quota: Number(voucher.usage_quota || 0),
    per_user_limit: Number(voucher.per_user_limit ?? 1),
    starts_at: toLocalInput(voucher.starts_at),
    ends_at: toLocalInput(voucher.ends_at),
    is_active: voucher.is_active !== false,
    assigned_user_id: voucher.assigned_user_id ? String(voucher.assigned_user_id) : '',
    scope: voucher.scope || 'all',
    game_ids: Array.isArray(voucher.games) ? voucher.games.map((game: any) => game.id) : [],
    genre_ids: Array.isArray(voucher.genres) ? voucher.genres.map((genre: any) => genre.id) : []
  }
  modalOpen.value = true
}

const validateForm = () => {
  const code = form.value.code.trim().toUpperCase()
  if (!code || code.length > 50 || !/^[A-Z0-9][A-Z0-9\-_]*$/.test(code)) return false
  if (form.value.discount_type === 'percentage') {
    if (!(form.value.discount_value >= 1 && form.value.discount_value <= 100)) return false
  } else if (!(form.value.discount_value > 0)) {
    return false
  }
  if (form.value.scope === 'games' && form.value.game_ids.length === 0) return false
  if (form.value.scope === 'genres' && form.value.genre_ids.length === 0) return false
  if (form.value.starts_at && form.value.ends_at && !(new Date(form.value.ends_at) > new Date(form.value.starts_at))) return false
  return true
}

const saveVoucher = async () => {
  if (saving.value) return
  formError.value = ''
  if (!validateForm()) {
    formError.value = t('voucherAdmin.invalidForm')
    return
  }

  const payload: Record<string, any> = {
    code: form.value.code.trim().toUpperCase(),
    discount_type: form.value.discount_type,
    discount_value: Number(form.value.discount_value),
    max_discount_amount: Number(form.value.max_discount_amount || 0),
    minimum_spend: Number(form.value.minimum_spend || 0),
    usage_quota: Number(form.value.usage_quota || 0),
    per_user_limit: Number(form.value.per_user_limit ?? 1),
    starts_at: fromLocalInput(form.value.starts_at),
    ends_at: fromLocalInput(form.value.ends_at),
    is_active: Boolean(form.value.is_active),
    assigned_user_id: form.value.assigned_user_id ? Number(form.value.assigned_user_id) : null,
    scope: form.value.scope,
    game_ids: form.value.scope === 'games' ? [...form.value.game_ids] : [],
    genre_ids: form.value.scope === 'genres' ? [...form.value.genre_ids] : []
  }

  saving.value = true
  try {
    if (isEdit.value && editId.value) {
      await apiFetch(`/admin/vouchers/${editId.value}`, { method: 'PUT', body: payload })
      toast.success(t('voucherAdmin.updated'), t('voucherAdmin.title'))
    } else {
      await apiFetch('/admin/vouchers', { method: 'POST', body: payload })
      toast.success(t('voucherAdmin.created'), t('voucherAdmin.title'))
    }
    modalOpen.value = false
    await fetchVouchers()
  } catch (err: any) {
    formError.value = apiErrorMessage(err, t('voucherAdmin.saveError'))
    toast.error(formError.value, t('common.error'))
  } finally {
    saving.value = false
  }
}

const toggleStatus = async (voucher: any) => {
  if (togglingId.value !== null) return
  togglingId.value = voucher.id
  try {
    await apiFetch(`/admin/vouchers/${voucher.id}/status`, {
      method: 'PATCH',
      body: { is_active: !voucher.is_active }
    })
    toast.success(t('voucherAdmin.statusChanged'), t('voucherAdmin.title'))
    await fetchVouchers()
  } catch (err: any) {
    toast.error(apiErrorMessage(err, t('voucherAdmin.saveError')), t('common.error'))
  } finally {
    togglingId.value = null
  }
}

const openRedemptions = async (voucher: any) => {
  redemptionVoucher.value = voucher
  redemptions.value = []
  redemptionsOpen.value = true
  redemptionsLoading.value = true
  try {
    const res: any = await apiFetch(`/admin/vouchers/${voucher.id}/redemptions`)
    redemptions.value = Array.isArray(res?.data) ? res.data : []
  } catch (err: any) {
    toast.error(apiErrorMessage(err, t('voucherAdmin.loadError')), t('common.error'))
  } finally {
    redemptionsLoading.value = false
  }
}

const typeValueLabel = (voucher: any) => {
  if (voucher.discount_type === 'percentage') return `${Number(voucher.discount_value || 0)}%`
  return formatRupiah(Number(voucher.discount_value || 0))
}

const quotaLabel = (voucher: any) => {
  const used = Number(voucher.used_count || 0)
  const quota = Number(voucher.usage_quota || 0)
  return quota > 0 ? `${used} / ${quota}` : `${used} · ${t('voucherAdmin.unlimited')}`
}

const perUserLabel = (voucher: any) => {
  const limit = Number(voucher.per_user_limit || 0)
  return limit > 0 ? String(limit) : t('voucherAdmin.unlimited')
}

const periodLabel = (voucher: any) => {
  const start = voucher.starts_at ? formatDate(voucher.starts_at) : ''
  const end = voucher.ends_at ? formatDate(voucher.ends_at) : ''
  if (start && end) return `${start} → ${end}`
  if (start) return start
  if (end) return end
  return t('voucherAdmin.noPeriod')
}

const scopeLabel = (voucher: any) => {
  if (voucher.scope === 'games') return `${t('voucherAdmin.scopeGames')} (${(voucher.games || []).length})`
  if (voucher.scope === 'genres') return `${t('voucherAdmin.scopeGenres')} (${(voucher.genres || []).length})`
  return t('voucherAdmin.scopeAll')
}

const assignedLabel = (voucher: any) => {
  if (!voucher.assigned_user_id) return t('voucherAdmin.allUsers')
  return voucher.assigned_user?.name || voucher.assigned_user?.email || `#${voucher.assigned_user_id}`
}

const stateLabel = (state: string) => {
  switch (state) {
    case 'reserved': return t('voucherAdmin.stateReserved')
    case 'consumed': return t('voucherAdmin.stateConsumed')
    case 'released': return t('voucherAdmin.stateReleased')
    default: return state
  }
}

onMounted(() => {
  if (!authStore.isAuthenticated || !authStore.isAdmin) {
    navigateTo('/admin/login')
    return
  }
  fetchVouchers()
  fetchOptions()
})
</script>

<style scoped>
.voucher-admin {
  --gs-admin-accent-text: var(--gs-color-accent);
  min-height: 100vh;
  display: flex;
  background-color: var(--gs-color-background);
  background-image: radial-gradient(rgba(42, 43, 46, 0.06) 1.1px, transparent 1.5px);
  background-size: 11px 11px;
  color: var(--gs-color-text);
}

.voucher-main {
  min-width: 0;
  flex: 1;
  background: var(--gs-color-background);
}

.voucher-header {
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
  color: var(--gs-admin-accent-text);
  font-size: 10px;
  font-weight: 800;
  letter-spacing: 1.7px;
}

.voucher-header h1 {
  margin-top: 5px;
  color: var(--gs-color-text);
  font-size: 23px;
  font-family: Impact, "Arial Black", sans-serif;
}

.voucher-header p {
  margin-top: 3px;
  color: var(--gs-color-text-muted);
  font-size: 12px;
}

.voucher-content {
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

.voucher-panel {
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

.code-cell {
  display: inline-block;
  padding: 3px 8px;
  border: 1.5px solid var(--gs-color-text);
  background: var(--gs-color-surface-muted);
  font-family: ui-monospace, monospace;
  font-weight: 800;
  letter-spacing: 0.04em;
}

.cell-main {
  font-weight: 700;
}

.cell-sub {
  margin-top: 3px;
  color: var(--gs-color-text-muted);
  font-size: 11px;
}

.period-cell {
  white-space: nowrap;
}

.scope-cell {
  font-weight: 700;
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

.status-badge.is-active,
.status-badge.state-consumed {
  background: var(--gs-color-surface-muted);
  color: var(--gs-color-primary);
}

.status-badge.is-inactive,
.status-badge.state-released {
  background: var(--gs-color-surface-muted);
  color: var(--gs-color-text-muted);
}

.status-badge.state-reserved {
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

.voucher-footer {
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

.voucher-modal {
  width: min(880px, 100%);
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

.scope-options {
  display: flex;
  gap: 18px;
  flex-wrap: wrap;
}

.scope-options label {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  margin-bottom: 0;
  cursor: pointer;
}

.picker-list {
  max-height: 190px;
  overflow-y: auto;
  padding: 10px 12px;
  border: 1px solid var(--gs-color-border);
  background: var(--gs-color-surface);
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 8px 16px;
}

.picker-item {
  display: flex !important;
  align-items: center;
  gap: 8px;
  margin-bottom: 0 !important;
  font-weight: 600 !important;
  cursor: pointer;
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

@media (max-width: 900px) {
  .voucher-header {
    padding: 20px;
    flex-direction: column;
    align-items: flex-start;
  }

  .voucher-content {
    padding: 22px 16px;
  }

  .summary-grid {
    grid-template-columns: 1fr;
  }

  .form-grid,
  .picker-list {
    grid-template-columns: 1fr;
  }

  .voucher-modal {
    padding: 20px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .voucher-admin *,
  .voucher-admin *::before,
  .voucher-admin *::after {
    transition: none !important;
    animation: none !important;
  }
}
</style>
