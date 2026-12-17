<template>
  <div class="seasonal-sale-admin admin-games">
    <AdminSidebar />

    <div class="flex-1 min-w-0 flex flex-col">
      <header class="admin-topbar">
      <div>
        <div class="text-[10px] text-[var(--gs-color-secondary)] font-extrabold tracking-[1.7px]">{{ t('admin.controlPanel') }}</div>
        <h1 class="text-header-title">{{ t('admin.seasonalSales.title') }}</h1>
        <p class="text-header-subtitle">{{ t('admin.seasonalSales.desc') }}</p>
      </div>

      <ComicButton variant="primary" @click="openCreateModal">
        <span>＋</span> {{ t('admin.seasonalSales.add') }}
      </ComicButton>
    </header>

      <main class="w-full max-w-[1600px] mx-auto px-9 py-[30px] space-y-6">
        <section class="summary-grid">
          <article class="summary-card">
            <span class="summary-label">{{ t('admin.seasonalSales.list') }}</span>
            <strong>{{ sales.length }}</strong>
          </article>
          <article class="summary-card">
            <span class="summary-label">{{ t('admin.seasonalSales.published') }}</span>
            <strong>{{ sales.filter(s => s.status === 'published').length }}</strong>
          </article>
          <article class="summary-card">
            <span class="summary-label">{{ t('admin.seasonalSales.draft') }}</span>
            <strong>{{ sales.filter(s => s.status === 'draft').length }}</strong>
          </article>
        </section>

        <section class="sale-panel">
          <div class="table-wrapper">
            <table>
              <thead>
                <tr>
                  <th class="id-column">ID</th>
                  <th>{{ t('admin.seasonalSales.name').toUpperCase() }}</th>
                  <th>{{ t('admin.seasonalSales.slug').toUpperCase() }}</th>
                  <th>{{ t('admin.seasonalSales.discountType').toUpperCase() }}</th>
                  <th>{{ t('admin.seasonalSales.discountValue').toUpperCase() }}</th>
                  <th>{{ t('admin.seasonalSales.status').toUpperCase() }}</th>
                  <th>{{ t('admin.seasonalSales.games').toUpperCase() }}</th>
                  <th class="actions-column">{{ t('common.actions').toUpperCase() }}</th>
                </tr>
              </thead>

              <tbody>
                <tr v-for="sale in sales" :key="sale.id">
                  <td class="id-cell">#{{ sale.id }}</td>
                  <td>{{ sale.name }}</td>
                  <td class="slug-cell">{{ sale.slug }}</td>
                  <td>{{ sale.discount_type === 'percentage' ? t('admin.seasonalSales.discountTypePercentage') : t('admin.seasonalSales.discountTypeFixed') }}</td>
                  <td>{{ sale.discount_type === 'percentage' ? Number(sale.discount_value) + '%' : formatRupiah(Number(sale.discount_value)) }}</td>
                  <td>
                    <span class="status-badge" :class="`is-${sale.status}`">
                      {{ sale.status === 'published' ? t('admin.seasonalSales.published') : sale.status === 'draft' ? t('admin.seasonalSales.draft') : t('admin.seasonalSales.archived') }}
                    </span>
                  </td>
                  <td class="related-games-cell">
                    <span v-for="(g, idx) in (sale.games || []).slice(0, 3)" :key="idx">{{ g.name }}</span>
                    <span v-if="(sale.games || []).length > 3" class="more-count">+{{ (sale.games || []).length - 3 }} lebih</span>
                    <span v-if="!(sale.games || []).length" class="empty-rel">-</span>
                  </td>
                  <td class="actions-cell">
                    <ComicButton variant="cream" size="sm" @click="openEditModal(sale)">{{ t('admin.seasonalSales.edit') }}</ComicButton>
                    <ComicButton variant="cream" size="sm" @click="openManageGames(sale)">{{ t('admin.seasonalSales.manageGames') }}</ComicButton>
                    <ComicButton variant="primary" size="sm" :disabled="togglingId === sale.id" @click="toggleStatus(sale)">
                      {{ sale.status === 'published' ? t('admin.seasonalSales.draft') : t('admin.seasonalSales.published') }}
                    </ComicButton>
                    <ComicButton variant="cream" size="sm" class="text-red" @click="deleteSale(sale)">{{ t('common.delete') }}</ComicButton>
                  </td>
                </tr>

                <tr v-if="loading" class="empty-state">
                  <td colspan="8">{{ t('admin.seasonalSales.loading') }}</td>
                </tr>

                <tr v-else-if="sales.length === 0" class="empty-state">
                  <td colspan="8">{{ t('admin.seasonalSales.noSales') }}</td>
                </tr>
              </tbody>
            </table>
          </div>
        </section>
      </main>

      <!-- Create / Edit Modal -->
      <div v-if="modalOpen" class="modal-overlay" @click.self="modalOpen = false">
        <div class="modal-panel" @click.stop>
          <div class="modal-header">
            <h3>{{ isEdit ? t('admin.seasonalSales.edit') : t('admin.seasonalSales.add') }}</h3>
            <button type="button" class="modal-close" @click="modalOpen = false">×</button>
          </div>

          <form @submit.prevent="saveSale" class="modal-form">
            <div class="form-group">
              <label>{{ t('admin.seasonalSales.name') }}</label>
              <input v-model="form.name" type="text" required />
            </div>

            <div class="form-group">
              <label>{{ t('admin.seasonalSales.slug') }}</label>
              <input v-model="form.slug" type="text" required />
            </div>

            <div class="form-group">
              <label>{{ t('admin.seasonalSales.description') }}</label>
              <textarea v-model="form.description" rows="3"></textarea>
            </div>

            <div class="form-group">
              <label>{{ t('admin.seasonalSales.banner') }}</label>
              <input v-model="form.banner_image_url" type="text" placeholder="https://..." />
            </div>

            <div class="form-group">
              <label>{{ t('admin.seasonalSales.startsAt') }}</label>
              <input v-model="form.starts_at" type="datetime-local" required />
            </div>

            <div class="form-group">
              <label>{{ t('admin.seasonalSales.endsAt') }}</label>
              <input v-model="form.ends_at" type="datetime-local" required />
            </div>

            <div class="form-group">
              <label>{{ t('admin.seasonalSales.discountType') }}</label>
              <select v-model="form.discount_type">
                <option value="percentage">{{ t('admin.seasonalSales.discountTypePercentage') }}</option>
                <option value="fixed">{{ t('admin.seasonalSales.discountTypeFixed') }}</option>
              </select>
            </div>

            <div class="form-group">
              <label>{{ t('admin.seasonalSales.discountValue') }}</label>
              <input v-model="form.discount_value" type="number" min="0" required />
            </div>

            <div class="form-group">
              <label>{{ t('admin.seasonalSales.maxDiscount') }}</label>
              <input v-model="form.max_discount_amount" type="number" min="0" placeholder="0 = unlimited" />
              <p class="field-hint">{{ t('admin.seasonalSales.maxDiscountHint') }}</p>
            </div>

            <div class="form-group">
              <label>{{ t('admin.seasonalSales.sortOrder') }}</label>
              <input v-model="form.sort_order" type="number" min="0" />
            </div>

            <div class="form-group">
              <label>{{ t('admin.seasonalSales.status') }}</label>
              <select v-model="form.status">
                <option value="published">{{ t('admin.seasonalSales.published') }}</option>
                <option value="draft">{{ t('admin.seasonalSales.draft') }}</option>
                <option value="archived">{{ t('admin.seasonalSales.archived') }}</option>
              </select>
            </div>

            <div class="form-group">
              <label>{{ t('admin.seasonalSales.games') }}</label>
              <select v-model="form.game_ids" multiple class="game-select">
                <option v-for="g in games" :key="g.id" :value="g.id">{{ g.name }}</option>
              </select>
              <p class="select-hint">{{ t('admin.seasonalSales.gamesHint') }}</p>
            </div>

            <div v-if="formError" class="form-error">{{ formError }}</div>

            <div class="modal-actions">
              <ComicButton variant="cream" size="sm" @click="modalOpen = false">{{ t('common.cancel') }}</ComicButton>
              <ComicButton variant="primary" size="sm" :disabled="saving" type="submit">{{ saving ? t('common.saving') : (isEdit ? t('admin.seasonalSales.update') : t('admin.seasonalSales.create')) }}</ComicButton>
            </div>
          </form>
        </div>
      </div>
    </div>

    <!-- Manage Games Modal -->
    <div v-if="manageGamesOpen" class="modal-overlay" @click.self="manageGamesOpen = false">
      <div class="modal-panel" @click.stop>
        <div class="modal-header">
          <h3>{{ t('admin.seasonalSales.manageGames') }}: {{ manageTarget?.name }}</h3>
          <button type="button" class="modal-close" @click="manageGamesOpen = false">×</button>
        </div>

        <div class="modal-form" style="padding: 1.25rem;">
          <div class="form-group">
            <label>{{ t('admin.seasonalSales.selectGames') }}</label>
            <div class="game-checkboxes" style="max-height: 300px; overflow-y: auto; border: 1px solid var(--gs-color-border); background: var(--gs-color-surface-muted); padding: 0.75rem; border-radius: 4px;">
              <label v-for="g in allGames" :key="g.id" class="checkbox-item" style="display: flex; align-items: start; gap: 0.5rem; padding: 0.4rem 0; cursor: pointer;">
                <input type="checkbox" :value="g.id" v-model="selectedGameIds" />
                <span>{{ g.name }}</span>
              </label>
              <span v-if="allGames.length === 0" class="empty-rel">{{ t('admin.seasonalSales.noGames') }}</span>
            </div>
          </div>

          <div class="form-error" v-if="manageError">{{ manageError }}</div>

          <div class="modal-actions" style="justify-content: flex-end;">
            <ComicButton variant="cream" size="sm" @click="manageGamesOpen = false">{{ t('common.cancel') }}</ComicButton>
            <ComicButton variant="primary" size="sm" :disabled="manageSaving" @click="saveManageGames">{{ t('admin.seasonalSales.saveGames') }}</ComicButton>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useAuthStore } from '~/stores/auth'

const { apiFetch } = useApi()
const authStore = useAuthStore()
const { t } = useLanguage()
const toast = useToast()
const { formatRupiah } = useFormat()

interface SeasonalSale {
  id: number
  name: string
  slug: string
  description?: string
  banner_image_url?: string
  starts_at: string
  ends_at: string
  status: string
  discount_type: string
  discount_value: number
  max_discount_amount: number
  sort_order: number
  games?: Array<{ id: number; name: string }>
}

interface Game {
  id: number
  name: string
}

const sales = ref<SeasonalSale[]>([])
const games = ref<Game[]>([])
const loading = ref(true)
const saving = ref(false)
const togglingId = ref<number | null>(null)
const modalOpen = ref(false)
const isEdit = ref(false)
const editId = ref<number | null>(null)
const formError = ref('')
const editOriginalGameIds = ref<number[]>([])

const manageGamesOpen = ref(false)
const manageTarget = ref<SeasonalSale | null>(null)
const selectedGameIds = ref<number[]>([])
const manageSaving = ref(false)
const manageError = ref('')

const form = ref({
  name: '',
  slug: '',
  description: '',
  banner_image_url: '',
  starts_at: '',
  ends_at: '',
  discount_type: 'percentage',
  discount_value: 0,
  max_discount_amount: 0,
  sort_order: 0,
  status: 'draft',
  game_ids: [] as number[]
})

const fetchSales = async () => {
  loading.value = true
  try {
    const res: any = await apiFetch('/admin/seasonal-sales')
    sales.value = Array.isArray(res?.data) ? res.data : []
  } catch (err: any) {
    toast.error(err?.data?.message || t('admin.seasonalSales.loadError'), t('common.error'))
  } finally {
    loading.value = false
  }
}

const fetchGames = async () => {
  try {
    const res: any = await apiFetch('/admin/games?limit=100&page=1')
    games.value = Array.isArray(res?.data) ? res.data : []
  } catch (err: any) {
    console.error('Error fetching games:', err)
  }
}

const openCreateModal = () => {
  isEdit.value = false
  editId.value = null
  formError.value = ''
  editOriginalGameIds.value = []
  form.value = {
    name: '', slug: '', description: '', banner_image_url: '',
    starts_at: '', ends_at: '', discount_type: 'percentage',
    discount_value: 0, max_discount_amount: 0, sort_order: 0,
    status: 'draft', game_ids: []
  }
  modalOpen.value = true
}

const openEditModal = (sale: SeasonalSale) => {
  isEdit.value = true
  editId.value = sale.id
  formError.value = ''
  const currentGameIds = Array.isArray(sale.games) ? sale.games.map((g: any) => Number(g.id)) : []
  editOriginalGameIds.value = [...currentGameIds]
  form.value = {
    name: sale.name || '',
    slug: sale.slug || '',
    description: sale.description || '',
    banner_image_url: sale.banner_image_url || '',
    starts_at: toLocalInput(sale.starts_at),
    ends_at: toLocalInput(sale.ends_at),
    discount_type: sale.discount_type || 'percentage',
    discount_value: Number(sale.discount_value || 0),
    max_discount_amount: Number(sale.max_discount_amount || 0),
    sort_order: Number(sale.sort_order || 0),
    status: sale.status || 'draft',
    game_ids: [...currentGameIds]
  }
  modalOpen.value = true
}

const toLocalInput = (iso: string | null | undefined) => {
  if (!iso) return ''
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) return ''
  const pad = (value: number) => String(value).padStart(2, '0')
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}T${pad(date.getHours())}:${pad(date.getMinutes())}`
}

const fromLocalInput = (value: string) => {
  if (!value) return null
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? null : date.toISOString()
}

const saveSale = async () => {
  if (saving.value) return
  formError.value = ''
  if (!form.value.name.trim() || !form.value.slug.trim()) {
    formError.value = t('admin.seasonalSales.invalidForm')
    return
  }
  if (!form.value.starts_at || !form.value.ends_at) {
    formError.value = t('common.endBeforeStart')
    return
  }

  const payload: Record<string, any> = {
    name: form.value.name.trim(),
    slug: form.value.slug.trim(),
    description: form.value.description,
    banner_image_url: form.value.banner_image_url,
    starts_at: fromLocalInput(form.value.starts_at),
    ends_at: fromLocalInput(form.value.ends_at),
    discount_type: form.value.discount_type,
    discount_value: Number(form.value.discount_value || 0),
    max_discount_amount: Number(form.value.max_discount_amount || 0),
    sort_order: Number(form.value.sort_order || 0),
    status: form.value.status
  }

  const editingExisting = isEdit.value && Boolean(editId.value)
  let originalGameIds = editingExisting ? [...editOriginalGameIds.value] : []
  saving.value = true
  try {
    let saleId: number | null = editId.value
    if (editingExisting && editId.value) {
      await apiFetch(`/admin/seasonal-sales/${editId.value}`, { method: 'PUT', body: payload })
      toast.success(t('admin.seasonalSales.updated'), t('admin.seasonalSales.title'))
    } else {
      const created: any = await apiFetch('/admin/seasonal-sales', { method: 'POST', body: payload })
      saleId = Number(created?.data?.id || 0) || null
      if (saleId) {
        isEdit.value = true
        editId.value = saleId
      }
      toast.success(t('admin.seasonalSales.created'), t('admin.seasonalSales.title'))
    }

    if (saleId) {
      const selectedGameIds = form.value.game_ids.map((id) => Number(id))
      const toAdd = selectedGameIds.filter((id) => !originalGameIds.includes(id))
      const toRemove = originalGameIds.filter((id) => !selectedGameIds.includes(id))
      for (const gameId of toAdd) {
        await apiFetch(`/admin/seasonal-sales/${saleId}/games`, {
          method: 'POST',
          body: { game_id: gameId }
        })
        originalGameIds = [...originalGameIds, gameId]
        editOriginalGameIds.value = [...originalGameIds]
      }
      for (const gameId of toRemove) {
        await apiFetch(`/admin/seasonal-sales/${saleId}/games/${gameId}`, {
          method: 'DELETE'
        })
        originalGameIds = originalGameIds.filter((id) => id !== gameId)
        editOriginalGameIds.value = [...originalGameIds]
      }
    }

    modalOpen.value = false
    await fetchSales()
  } catch (err: any) {
    formError.value = err?.data?.message || t('admin.seasonalSales.saveError')
    toast.error(formError.value, t('common.error'))
  } finally {
    saving.value = false
  }
}

const toggleStatus = async (sale: SeasonalSale) => {
  if (togglingId.value !== null) return
  togglingId.value = sale.id
  try {
    const nextStatus = sale.status === 'published' ? 'draft' : 'published'
    await apiFetch(`/admin/seasonal-sales/${sale.id}/status`, {
      method: 'PATCH',
      body: { status: nextStatus }
    })
    toast.success(t('admin.seasonalSales.updated'), t('admin.seasonalSales.title'))
    await fetchSales()
  } catch (err: any) {
    toast.error(err?.data?.message || t('admin.seasonalSales.saveError'), t('common.error'))
  } finally {
    togglingId.value = null
  }
}

const openManageGames = (sale: SeasonalSale) => {
  manageTarget.value = sale
  const current = Array.isArray(sale.games) ? sale.games.map((g: any) => g.id) : []
  selectedGameIds.value = [...current]
  manageError.value = ''
  manageGamesOpen.value = true
}

const saveManageGames = async () => {
  if (manageSaving.value || !manageTarget.value) return
  manageError.value = ''
  manageSaving.value = true

  try {
    const current = Array.isArray(manageTarget.value.games) ? manageTarget.value.games.map((g: any) => g.id) : []
    const toAdd = selectedGameIds.value.filter(id => !current.includes(id))
    const toRemove = current.filter(id => !selectedGameIds.value.includes(id))

    for (const gameId of toAdd) {
      await apiFetch(`/admin/seasonal-sales/${manageTarget.value!.id}/games`, {
        method: 'POST',
        body: { game_id: gameId }
      })
    }
    for (const gameId of toRemove) {
      await apiFetch(`/admin/seasonal-sales/${manageTarget.value!.id}/games/${gameId}`, {
        method: 'DELETE'
      })
    }

    toast.success(t('admin.seasonalSales.gamesSaved'), t('admin.seasonalSales.title'))
    manageGamesOpen.value = false
    await fetchSales()
  } catch (err: any) {
    manageError.value = err?.data?.message || t('admin.seasonalSales.saveError')
    toast.error(manageError.value, t('common.error'))
  } finally {
    manageSaving.value = false
  }
}

const deleteSale = async (sale: SeasonalSale) => {
  if (!confirm(t('admin.seasonalSales.confirmDelete'))) return
  try {
    await apiFetch(`/admin/seasonal-sales/${sale.id}`, { method: 'DELETE' })
    toast.success(t('admin.seasonalSales.deleted'), t('admin.seasonalSales.title'))
    await fetchSales()
  } catch (err: any) {
    toast.error(err?.data?.message || t('admin.seasonalSales.saveError'), t('common.error'))
  }
}

onMounted(() => {
  if (!authStore.isAuthenticated || !authStore.isAdmin) {
    navigateTo('/admin/login')
    return
  }
  fetchSales()
  fetchGames()
})
</script>

<style scoped>
.seasonal-sale-admin { display: flex; flex-direction: row; min-height: 100vh; }
.sale-main { flex: 1; padding: 0; }
.sale-header { display: flex; align-items: center; justify-content: space-between; padding: 1.5rem 2rem; background: var(--gs-color-surface-raised); border-bottom: 1px solid var(--gs-color-border); }
.sale-header > div { display: flex; flex-direction: column; gap: 0.25rem; }
.sale-header .eyebrow { font-size: 11px; text-transform: uppercase; letter-spacing: 1.5px; color: var(--gs-color-text-muted); font-weight: 800; }
.sale-header h1 { font-size: 1.5rem; font-weight: 900; color: var(--gs-color-text); margin: 0; }
.sale-header p { font-size: 0.9rem; color: var(--gs-color-text-muted); margin: 0; }

.sale-content { padding: 2rem; display: flex; flex-direction: column; gap: 1.5rem; }
.summary-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(180px, 1fr)); gap: 1rem; }
.summary-card { background: var(--gs-color-surface-muted); border: 1px solid var(--gs-color-border); padding: 1rem; border-radius: 6px; }
.summary-label { font-size: 10px; text-transform: uppercase; letter-spacing: 1.5px; color: var(--gs-color-text-muted); font-weight: 800; display: block; margin-bottom: 0.5rem; }
.summary-card strong { font-size: 1.5rem; font-weight: 900; color: var(--gs-color-text); }

.sale-panel { background: var(--gs-color-surface-raised); border: 1px solid var(--gs-color-border); border-radius: 8px; overflow: hidden; }
.table-wrapper { overflow-x: auto; }
table { width: 100%; border-collapse: collapse; font-size: 0.9rem; }
th, td { padding: 0.75rem 1rem; text-align: left; border-bottom: 1px solid var(--gs-color-border); }
th { background: var(--gs-color-surface-muted); font-weight: 800; text-transform: uppercase; font-size: 10px; letter-spacing: 1px; color: var(--gs-color-text-muted); }
.id-cell { font-weight: 700; color: var(--gs-color-accent); white-space: nowrap; }
.slug-cell { font-family: monospace; font-size: 0.85rem; color: var(--gs-color-text-muted); }
.status-badge { display: inline-flex; align-items: center; padding: 0.25rem 0.6rem; border-radius: 4px; font-size: 10px; font-weight: 800; text-transform: uppercase; letter-spacing: 0.5px; }
.is-published { background: rgba(16, 185, 129, 0.15); color: var(--gs-color-success); }
.is-draft { background: rgba(245, 158, 11, 0.15); color: var(--gs-color-warning); }
.is-archived { background: rgba(107, 114, 128, 0.15); color: var(--gs-color-text-muted); }
.actions-cell { display: flex; gap: 0.4rem; white-space: nowrap; }
.empty-state { text-align: center; color: var(--gs-color-text-muted); font-style: italic; }

.modal-overlay { position: fixed; inset: 0; background: rgba(0,0,0,0.55); display: flex; align-items: center; justify-content: center; z-index: 50; padding: 1rem; }
.modal-panel { background: var(--gs-color-surface-raised); border: 1px solid var(--gs-color-border); border-radius: 10px; width: 100%; max-width: 560px; max-height: 90vh; overflow: auto; box-shadow: 20px 20px 0 rgba(42,43,46,0.25); }
.modal-header { display: flex; align-items: center; justify-content: space-between; padding: 1rem 1.25rem; border-bottom: 1px solid var(--gs-color-border); }
.modal-header h3 { margin: 0; font-size: 1.1rem; font-weight: 800; color: var(--gs-color-text); }
.modal-close { background: transparent; border: none; font-size: 1.5rem; line-height: 1; cursor: pointer; color: var(--gs-color-text-muted); padding: 0; }
.modal-form { padding: 1.25rem; display: grid; gap: 1rem; }
.form-group { display: flex; flex-direction: column; gap: 0.4rem; }
.form-group label { font-size: 11px; font-weight: 800; text-transform: uppercase; letter-spacing: 1px; color: var(--gs-color-text-muted); }
.form-group input, .form-group select, .form-group textarea { padding: 0.55rem 0.75rem; border: 1px solid var(--gs-color-border); background: var(--gs-color-surface-muted); color: var(--gs-color-text); border-radius: 4px; font-family: inherit; font-size: 0.9rem; }
.form-group select option { background: var(--gs-color-surface-muted); color: var(--gs-color-text); }
.game-select { height: auto; min-height: 120px; }
.select-hint, .field-hint { font-size: 11px; color: var(--gs-color-text-muted); margin: 0; }
.form-error { color: var(--gs-color-error); font-size: 0.85rem; font-weight: 700; margin-top: 0.25rem; }
.modal-actions { display: flex; justify-content: flex-end; gap: 0.75rem; padding-top: 1rem; border-top: 1px solid var(--gs-color-border); }
.text-red { color: var(--gs-color-danger); }

@media (max-width: 640px) {
  .modal-panel { margin: 1rem; width: auto; }
  .sale-header { flex-direction: column; gap: 1rem; align-items: stretch; }
}
</style>
