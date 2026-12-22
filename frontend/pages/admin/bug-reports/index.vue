<template>
  <div class="bug-admin">
    <AdminSidebar />

    <div class="bug-main">
      <header class="bug-header">
        <div>
          <span class="eyebrow">{{ t('admin.controlPanel') }}</span>
          <h1>{{ t('adminBugReports.title') }}</h1>
          <p>{{ t('adminBugReports.description') }}</p>
        </div>
        <ComicButton variant="primary" :disabled="loading" @click="fetchReports">
          ↻ {{ t('adminBugReports.refresh') }}
        </ComicButton>
      </header>

    <main class="bug-content">
      <section class="panel">
        <form class="filters" @submit.prevent="applyFilters">
          <label class="search-field">
            {{ t('common.search') }}
            <input
              v-model="query"
              type="search"
              :placeholder="t('adminBugReports.searchPlaceholder')"
            />
          </label>
          <label>
            {{ t('adminBugReports.category') }}
            <select v-model="categoryFilter">
              <option value="">{{ t('adminBugReports.allCategories') }}</option>
              <option v-for="category in categories" :key="category" :value="category">
                {{ categoryLabel(category) }}
              </option>
            </select>
          </label>
          <label>
            {{ t('adminBugReports.statusLabel') }}
            <select v-model="statusFilter">
              <option value="">{{ t('adminBugReports.allStatuses') }}</option>
              <option v-for="status in statuses" :key="status" :value="status">
                {{ statusLabel(status) }}
              </option>
            </select>
          </label>
          <ComicButton variant="primary" size="sm" type="submit" :disabled="loading">
            {{ t('adminBugReports.apply') }}
          </ComicButton>
        </form>

        <p v-if="loading" class="state" role="status">{{ t('adminBugReports.loading') }}</p>
        <div v-else-if="failed" class="state state-error" role="alert">
          <p>{{ errorMessage || t('adminBugReports.loadFailed') }}</p>
          <ComicButton variant="cream" size="sm" @click="fetchReports">{{ t('common.refresh') }}</ComicButton>
        </div>

        <template v-else>
          <div class="table-wrap">
            <table>
              <thead>
                <tr>
                  <th>{{ t('adminBugReports.colId') }}</th>
                  <th>{{ t('adminBugReports.colTitle') }}</th>
                  <th>{{ t('adminBugReports.colCategory') }}</th>
                  <th>{{ t('adminBugReports.colReporter') }}</th>
                  <th>{{ t('adminBugReports.colStatus') }}</th>
                  <th>{{ t('adminBugReports.colCreatedAt') }}</th>
                  <th>{{ t('adminBugReports.colActions') }}</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="report in reports" :key="report.id">
                  <td class="id-cell">#{{ report.id }}</td>
                  <td class="title-cell">{{ report.title }}</td>
                  <td>{{ categoryLabel(report.category) }}</td>
                  <td>
                    <div class="reporter-cell">
                      <strong>{{ report.user?.name || report.user?.display_name || `#${report.user_id}` }}</strong>
                      <span v-if="report.user?.email">{{ report.user.email }}</span>
                    </div>
                  </td>
                  <td>
                    <span class="badge" :class="`badge--${report.status}`">{{ statusLabel(report.status) }}</span>
                  </td>
                  <td class="date-cell">{{ formatDate(report.created_at) }}</td>
                  <td>
                    <ComicButton variant="cream" size="sm" @click="openDetail(report)">
                      {{ t('adminBugReports.detail') }}
                    </ComicButton>
                  </td>
                </tr>
                <tr v-if="!reports.length">
                  <td colspan="7" class="state">{{ t('adminBugReports.empty') }}</td>
                </tr>
              </tbody>
            </table>
          </div>

          <div class="pagination">
            <span class="page-info">
              {{ t('adminBugReports.pageLabel') }} {{ pagination.page }} / {{ Math.max(pagination.total_pages, 1) }}
              · {{ pagination.total }} {{ t('adminBugReports.reportsSuffix') }}
            </span>
            <div class="page-actions">
              <ComicButton
                variant="cream"
                size="sm"
                :disabled="loading || pagination.page <= 1"
                @click="goToPage(pagination.page - 1)"
              >
                ← {{ t('adminBugReports.previous') }}
              </ComicButton>
              <ComicButton
                variant="cream"
                size="sm"
                :disabled="loading || pagination.page >= pagination.total_pages"
                @click="goToPage(pagination.page + 1)"
              >
                {{ t('adminBugReports.next') }} →
              </ComicButton>
            </div>
          </div>
        </template>
      </section>
    </main>

    <div v-if="detail" class="modal-overlay" @click.self="closeDetail">
        <section ref="detailDialog" class="modal" role="dialog" aria-modal="true" :aria-label="t('adminBugReports.detailTitle')">
          <div class="modal-head">
            <div>
              <h2>{{ t('adminBugReports.detailTitle') }} #{{ detail.id }}</h2>
              <p class="muted">{{ detail.title }}</p>
            </div>
            <ComicButton variant="cream" size="sm" @click="closeDetail">{{ t('adminBugReports.close') }}</ComicButton>
          </div>

          <p v-if="detailLoading" class="state" role="status">{{ t('adminBugReports.loading') }}</p>

          <template v-else>
            <dl class="detail-grid">
              <div class="detail-full">
                <dt>{{ t('adminBugReports.colTitle') }}</dt>
                <dd>{{ detail.title }}</dd>
              </div>
              <div>
                <dt>{{ t('adminBugReports.category') }}</dt>
                <dd>{{ categoryLabel(detail.category) }}</dd>
              </div>
              <div>
                <dt>{{ t('adminBugReports.statusLabel') }}</dt>
                <dd>
                  <span class="badge" :class="`badge--${detail.status}`">{{ statusLabel(detail.status) }}</span>
                </dd>
              </div>
              <div>
                <dt>{{ t('adminBugReports.reporter') }}</dt>
                <dd>{{ detail.user?.name || detail.user?.display_name || `#${detail.user_id}` }}</dd>
              </div>
              <div>
                <dt>{{ t('adminBugReports.email') }}</dt>
                <dd>{{ detail.user?.email || '-' }}</dd>
              </div>
              <div>
                <dt>{{ t('adminBugReports.reportedAt') }}</dt>
                <dd>{{ formatDate(detail.created_at) }}</dd>
              </div>
            </dl>

            <div class="description-box">
              <h3>{{ t('adminBugReports.descriptionLabel') }}</h3>
              <p class="description-text">{{ detail.description }}</p>
            </div>

            <div class="status-editor">
              <label for="bug-admin-status">
                {{ t('adminBugReports.statusLabel') }}
                <select id="bug-admin-status" v-model="selectedStatus" :disabled="updating">
                  <option v-for="status in statuses" :key="status" :value="status">
                    {{ statusLabel(status) }}
                  </option>
                </select>
              </label>
              <ComicButton
                variant="primary"
                size="sm"
                :disabled="updating || !selectedStatus || selectedStatus === detail.status"
                @click="updateStatus"
              >
                {{ updating ? t('adminBugReports.updating') : t('adminBugReports.updateStatus') }}
              </ComicButton>
            </div>
          </template>
        </section>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useAuthStore } from '~/stores/auth'
import { useFormat } from '~/composables/useFormat'
import { useDialogFocus } from '~/composables/useDialogFocus'
import ComicButton from '~/components/comic/ComicButton.vue'

interface Reporter {
  id: number
  name?: string
  display_name?: string
  email?: string
}

interface BugReportItem {
  id: number
  user_id: number
  title: string
  category: string
  description: string
  status: string
  created_at: string
  updated_at?: string
  user?: Reporter | null
}

interface Pagination {
  page: number
  limit: number
  total: number
  total_pages: number
}

const authStore = useAuthStore()
const { apiFetch } = useApi()
const { formatDate } = useFormat()
const { t } = useLanguage()
const toast = useToast()

const categories = [
  'ui',
  'account',
  'library',
  'transaction',
  'rewards_voucher',
  'game_demo',
  'other'
] as const

const statuses = [
  'new',
  'in_progress',
  'resolved',
  'rejected'
] as const

const reports = ref<BugReportItem[]>([])
const loading = ref(false)
const failed = ref(false)
const errorMessage = ref('')
const query = ref('')
const categoryFilter = ref('')
const statusFilter = ref('')
const page = ref(1)
const limit = 20
const pagination = ref<Pagination>({ page: 1, limit, total: 0, total_pages: 0 })

const detail = ref<BugReportItem | null>(null)
const detailDialog = ref<HTMLElement | null>(null)
const detailOpen = computed(() => Boolean(detail.value))
const detailLoading = ref(false)
const selectedStatus = ref('')
const updating = ref(false)

function categoryLabel(value: string) {
  const key = `bugReport.category.${value}`
  const translated = t(key as any)
  return translated && translated !== key ? translated : value
}

function statusLabel(value: string) {
  const key = `bugReport.status.${value}`
  const translated = t(key as any)
  return translated && translated !== key ? translated : value
}

function guardAdmin() {
  if (!authStore.isAuthenticated || !authStore.isAdmin) {
    navigateTo('/admin/login')
    return false
  }
  return true
}

async function fetchReports() {
  if (!guardAdmin()) return
  loading.value = true
  failed.value = false
  errorMessage.value = ''
  try {
    const params: Record<string, string | number> = {
      page: page.value,
      limit
    }
    if (query.value.trim()) params.q = query.value.trim()
    if (categoryFilter.value) params.category = categoryFilter.value
    if (statusFilter.value) params.status = statusFilter.value

    const response: any = await apiFetch('/admin/bug-reports', { query: params })
    reports.value = Array.isArray(response?.data) ? response.data : []
    const p = response?.pagination || {}
    pagination.value = {
      page: Number(p.page || page.value),
      limit: Number(p.limit || limit),
      total: Number(p.total || 0),
      total_pages: Number(p.total_pages || 0)
    }
  } catch (error: any) {
    const status = error?.statusCode || error?.response?.status
    if (status === 401 || status === 403) {
      navigateTo('/admin/login')
      return
    }
    failed.value = true
    errorMessage.value = error?.data?.message || error?.data?.error || t('adminBugReports.loadFailed')
  } finally {
    loading.value = false
  }
}

function applyFilters() {
  page.value = 1
  void fetchReports()
}

function goToPage(target: number) {
  if (loading.value) return
  if (target < 1 || (pagination.value.total_pages > 0 && target > pagination.value.total_pages)) return
  page.value = target
  void fetchReports()
}

async function openDetail(report: BugReportItem) {
  detail.value = report
  selectedStatus.value = report.status
  detailLoading.value = true
  try {
    const response: any = await apiFetch(`/admin/bug-reports/${report.id}`)
    if (response?.data) {
      detail.value = response.data
      selectedStatus.value = response.data.status
    }
  } catch (error: any) {
    toast.error(error?.data?.message || error?.data?.error || t('adminBugReports.detailLoadFailed'))
  } finally {
    detailLoading.value = false
  }
}

function closeDetail() {
  if (updating.value) return
  detail.value = null
  selectedStatus.value = ''
}

useDialogFocus(detailOpen, detailDialog, closeDetail)

async function updateStatus() {
  if (updating.value || !detail.value || !selectedStatus.value) return
  if (selectedStatus.value === detail.value.status) return

  const reportId = detail.value.id
  const nextStatus = selectedStatus.value
  updating.value = true
  try {
    const response: any = await apiFetch(`/admin/bug-reports/${reportId}/status`, {
      method: 'PATCH',
      body: { status: nextStatus }
    })
    if (response?.data) {
      detail.value = response.data
      selectedStatus.value = response.data.status
      const index = reports.value.findIndex(item => item.id === reportId)
      if (index !== -1) reports.value[index] = response.data
    } else {
      if (detail.value) detail.value.status = nextStatus
      const index = reports.value.findIndex(item => item.id === reportId)
      if (index !== -1) reports.value[index].status = nextStatus
    }
    toast.success(t('adminBugReports.statusUpdated'))
  } catch (error: any) {
    const status = error?.statusCode || error?.response?.status
    if (status === 401 || status === 403) {
      navigateTo('/admin/login')
      return
    }
    toast.error(error?.data?.message || error?.data?.error || t('adminBugReports.statusUpdateFailed'))
  } finally {
    updating.value = false
  }
}

onMounted(() => {
  if (!guardAdmin()) return
  void fetchReports()
})
</script>

<style scoped>
.bug-admin {
  --gs-admin-accent-text: var(--gs-color-accent);
  min-height: 100vh;
  display: flex;
  background-color: var(--gs-color-background);
  background-image: radial-gradient(rgba(42, 43, 46, 0.06) 1.1px, transparent 1.5px);
  background-size: 11px 11px;
  color: var(--gs-color-text);
}

.bug-main {
  min-width: 0;
  flex: 1;
  background: var(--gs-color-background);
}

.bug-header {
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

.bug-header > div:first-child {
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

.bug-header h1 {
  margin-top: 5px;
  color: var(--gs-color-text);
  font-size: 23px;
  font-family: Impact, "Arial Black", sans-serif;
  font-weight: normal;
}

.bug-header p {
  margin-top: 3px;
  color: var(--gs-color-text-muted);
  font-size: 12px;
}

.bug-content {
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
.status-editor label {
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
.status-editor select {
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
  min-width: 220px;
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

.id-cell {
  color: var(--gs-color-text-muted);
  font-weight: 800;
  white-space: nowrap;
  font-family: monospace;
}

.title-cell {
  min-width: 180px;
  font-weight: 700;
}

.reporter-cell {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 150px;
}

.reporter-cell strong {
  font-size: 12px;
}

.reporter-cell span {
  color: var(--gs-color-text-muted);
  font-size: 10px;
}

.date-cell {
  white-space: nowrap;
  color: var(--gs-color-text-muted);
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

.badge--new {
  background: var(--gs-color-accent);
  color: var(--gs-color-text-on-accent);
}

.badge--in_progress {
  background: color-mix(in srgb, var(--gs-color-warning) 22%, var(--gs-color-surface-raised));
}

.badge--resolved {
  background: var(--gs-color-primary);
  color: var(--gs-color-text-on-accent);
}

.badge--rejected {
  background: var(--gs-color-surface-muted);
  color: var(--gs-color-danger);
  border-color: var(--gs-color-danger);
}

.state {
  padding: 28px 16px;
  color: var(--gs-color-text-muted);
  text-align: center;
}

.state-error {
  color: var(--gs-color-danger);
}

.pagination {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
  margin-top: 14px;
}

.page-info {
  color: var(--gs-color-text-muted);
  font-size: 11px;
  font-weight: 700;
}

.page-actions {
  display: flex;
  gap: 8px;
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
  margin: 4px 0 0;
  color: var(--gs-color-text-muted);
  font-size: 12px;
  overflow-wrap: anywhere;
}

.detail-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 12px;
  margin: 16px 0 0;
}

.detail-full {
  grid-column: 1 / -1;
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
  overflow-wrap: anywhere;
}

.description-box {
  margin-top: 18px;
  padding: 14px;
  background: var(--gs-color-surface);
  border: 1.5px dashed var(--gs-color-accent);
  border-radius: var(--gs-radius-btn);
}

.description-box h3 {
  margin: 0 0 8px;
  color: var(--gs-color-text-muted);
  font-size: 10px;
  font-weight: 800;
  letter-spacing: 0.08em;
  text-transform: uppercase;
}

.description-text {
  margin: 0;
  color: var(--gs-color-text);
  font-size: 13px;
  line-height: 1.65;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}

.status-editor {
  display: flex;
  align-items: flex-end;
  gap: 12px;
  flex-wrap: wrap;
  margin-top: 18px;
  padding-top: 16px;
  border-top: 1px solid var(--gs-color-border);
}

.status-editor label {
  flex: 1;
  min-width: 190px;
}

@media (max-width: 640px) {
  .bug-main {
    padding: 16px;
  }

  .bug-header {
    padding: 18px;
  }

  .modal {
    padding: 16px;
  }
}
</style>
