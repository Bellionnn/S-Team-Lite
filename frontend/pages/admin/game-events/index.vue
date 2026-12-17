<template>
  <div class="game-event-admin admin-games">
    <AdminSidebar />

    <div class="flex-1 min-w-0 flex flex-col">
      <header class="admin-topbar">
      <div>
        <div class="text-[10px] text-[var(--gs-color-secondary)] font-extrabold tracking-[1.7px]">{{ t('admin.controlPanel') }}</div>
        <h1 class="text-header-title">{{ t('admin.gameEvents.title') }}</h1>
        <p class="text-header-subtitle">{{ t('admin.gameEvents.desc') }}</p>
      </div>

      <ComicButton variant="primary" @click="openCreateModal">
        <span>＋</span> {{ t('admin.gameEvents.add') }}
      </ComicButton>
    </header>

      <main class="w-full max-w-[1600px] mx-auto px-9 py-[30px] space-y-6">
        <section class="summary-grid">
          <article class="summary-card">
            <span class="summary-label">{{ t('admin.gameEvents.list') }}</span>
            <strong>{{ events.length }}</strong>
          </article>
          <article class="summary-card">
            <span class="summary-label">{{ t('admin.gameEvents.published') }}</span>
            <strong>{{ events.filter(e => e.status === 'published').length }}</strong>
          </article>
          <article class="summary-card">
            <span class="summary-label">{{ t('admin.gameEvents.draft') }}</span>
            <strong>{{ events.filter(e => e.status === 'draft').length }}</strong>
          </article>
        </section>

        <section class="event-panel">
          <div class="table-wrapper">
            <table>
              <thead>
                <tr>
                  <th class="id-column">ID</th>
                  <th>{{ t('admin.gameEvents.title').toUpperCase() }}</th>
                  <th>{{ t('admin.gameEvents.slug').toUpperCase() }}</th>
                  <th>{{ t('admin.gameEvents.status').toUpperCase() }}</th>
                  <th>{{ t('admin.gameEvents.sortOrder').toUpperCase() }}</th>
                  <th>{{ t('admin.gameEvents.relatedGames').toUpperCase() }}</th>
                  <th class="actions-column">{{ t('common.actions').toUpperCase() }}</th>
                </tr>
              </thead>

              <tbody>
                <tr v-for="event in events" :key="event.id">
                  <td class="id-cell">#{{ event.id }}</td>
                  <td>{{ event.title }}</td>
                  <td class="slug-cell">{{ event.slug }}</td>
                  <td>
                    <span class="status-badge" :class="`is-${event.status}`">
                      {{ event.status === 'published' ? t('admin.gameEvents.published') : event.status === 'draft' ? t('admin.gameEvents.draft') : t('admin.gameEvents.archived') }}
                    </span>
                  </td>
                  <td>{{ event.sort_order }}</td>
                  <td class="related-games-cell">
                    <span v-for="(g, idx) in (event.games || []).slice(0, 3)" :key="idx">{{ g.name }}</span>
                    <span v-if="(event.games || []).length > 3" class="more-count">+{{ (event.games || []).length - 3 }} lebih</span>
                    <span v-if="!(event.games || []).length" class="empty-rel">-</span>
                  </td>
                  <td class="actions-cell">
                    <ComicButton variant="cream" size="sm" @click="openEditModal(event)">{{ t('admin.gameEvents.edit') }}</ComicButton>
                    <ComicButton variant="cream" size="sm" @click="openManageGames(event)">{{ t('admin.gameEvents.manageGames') }}</ComicButton>
                    <ComicButton variant="primary" size="sm" :disabled="togglingId === event.id" @click="toggleStatus(event)">
                      {{ event.status === 'published' ? t('admin.gameEvents.draft') : t('admin.gameEvents.published') }}
                    </ComicButton>
                    <ComicButton variant="cream" size="sm" class="text-red" @click="deleteEvent(event)">{{ t('common.delete') }}</ComicButton>
                  </td>
                </tr>

                <tr v-if="loading" class="empty-state">
                  <td colspan="7">{{ t('admin.gameEvents.loading') }}</td>
                </tr>

                <tr v-else-if="events.length === 0" class="empty-state">
                  <td colspan="7">{{ t('admin.gameEvents.noEvents') }}</td>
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
            <h3>{{ isEdit ? t('admin.gameEvents.edit') : t('admin.gameEvents.add') }}</h3>
            <button type="button" class="modal-close" @click="modalOpen = false">×</button>
          </div>

          <form @submit.prevent="saveEvent" class="modal-form">
            <div class="form-group">
              <label>{{ t('admin.gameEvents.title') }}</label>
              <input v-model="form.title" type="text" required />
            </div>

            <div class="form-group">
              <label>{{ t('admin.gameEvents.slug') }}</label>
              <input v-model="form.slug" type="text" required />
            </div>

            <div class="form-group">
              <label>{{ t('admin.gameEvents.description') }}</label>
              <textarea v-model="form.description" rows="3"></textarea>
            </div>

            <div class="form-group">
              <label>{{ t('admin.gameEvents.banner') }}</label>
              <input v-model="form.banner_image_url" type="text" placeholder="https://..." />
            </div>

            <div class="form-group">
              <label>{{ t('admin.gameEvents.startDate') }}</label>
              <input v-model="form.start_date" type="datetime-local" required />
            </div>

            <div class="form-group">
              <label>{{ t('admin.gameEvents.endDate') }}</label>
              <input v-model="form.end_date" type="datetime-local" required />
            </div>

            <div class="form-group">
              <label>{{ t('admin.gameEvents.status') }}</label>
              <select v-model="form.status">
                <option value="published">{{ t('admin.gameEvents.published') }}</option>
                <option value="draft">{{ t('admin.gameEvents.draft') }}</option>
                <option value="archived">{{ t('admin.gameEvents.archived') }}</option>
              </select>
            </div>

            <div class="form-group">
              <label>{{ t('admin.gameEvents.sortOrder') }}</label>
              <input v-model="form.sort_order" type="number" min="0" />
            </div>

            <div class="form-group">
              <label>{{ t('admin.gameEvents.relatedGames') }}</label>
              <select v-model="form.game_ids" multiple class="game-select">
                <option v-for="g in games" :key="g.id" :value="g.id">{{ g.name }}</option>
              </select>
              <p class="select-hint">{{ t('admin.gameEvents.relatedGamesHint') }}</p>
            </div>

            <div v-if="formError" class="form-error">{{ formError }}</div>

            <div class="modal-actions">
              <ComicButton variant="cream" size="sm" @click="modalOpen = false">{{ t('common.cancel') }}</ComicButton>
              <ComicButton variant="primary" size="sm" :disabled="saving" type="submit">{{ saving ? t('common.saving') : (isEdit ? t('admin.gameEvents.update') : t('admin.gameEvents.create')) }}</ComicButton>
            </div>
          </form>
        </div>
      </div>
    </div>

    <!-- Manage Games Modal -->
    <div v-if="manageGamesOpen" class="modal-overlay" @click.self="manageGamesOpen = false">
      <div class="modal-panel" @click.stop>
        <div class="modal-header">
          <h3>{{ t('admin.gameEvents.manageGames') }}: {{ manageTarget?.title }}</h3>
          <button type="button" class="modal-close" @click="manageGamesOpen = false">×</button>
        </div>

        <div class="modal-form" style="padding: 1.25rem;">
          <div class="form-group">
            <label>{{ t('admin.gameEvents.selectGames') }}</label>
            <div class="game-checkboxes" style="max-height: 300px; overflow-y: auto; border: 1px solid var(--gs-color-border); background: var(--gs-color-surface-muted); padding: 0.75rem; border-radius: 4px;">
              <label v-for="g in allGames" :key="g.id" class="checkbox-item" style="display: flex; align-items: start; gap: 0.5rem; padding: 0.4rem 0; cursor: pointer;">
                <input type="checkbox" :value="g.id" v-model="selectedGameIds" />
                <span>{{ g.name }}</span>
              </label>
              <span v-if="allGames.length === 0" class="empty-rel">{{ t('admin.gameEvents.noGames') }}</span>
            </div>
          </div>

          <div class="form-error" v-if="manageError">{{ manageError }}</div>

          <div class="modal-actions" style="justify-content: flex-end;">
            <ComicButton variant="cream" size="sm" @click="manageGamesOpen = false">{{ t('common.cancel') }}</ComicButton>
            <ComicButton variant="primary" size="sm" :disabled="manageSaving" @click="saveManageGames">{{ t('admin.gameEvents.saveGames') }}</ComicButton>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'

const { apiFetch } = useApi()
const { t } = useLanguage()
const toast = useToast()

interface GameEvent {
  id: number
  title: string
  slug: string
  description?: string
  banner_image_url?: string
  start_date: string
  end_date: string
  status: string
  sort_order: number
  games?: Array<{ id: number; name: string }>
}

interface Game {
  id: number
  name: string
}

const events = ref<GameEvent[]>([])
const games = ref<Game[]>([])
const loading = ref(true)
const saving = ref(false)
const togglingId = ref<number | null>(null)
const modalOpen = ref(false)
const isEdit = ref(false)
const editId = ref<number | null>(null)
const formError = ref('')

const manageGamesOpen = ref(false)
const manageTarget = ref<GameEvent | null>(null)
const selectedGameIds = ref<number[]>([])
const manageSaving = ref(false)
const manageError = ref('')

const form = ref({
  title: '',
  slug: '',
  description: '',
  banner_image_url: '',
  start_date: '',
  end_date: '',
  status: 'draft',
  sort_order: 0,
  game_ids: [] as number[]
})

const fetchEvents = async () => {
  loading.value = true
  try {
    const res: any = await apiFetch('/admin/game-events')
    events.value = Array.isArray(res?.data) ? res.data : []
  } catch (err: any) {
    toast.error(err?.data?.message || t('admin.gameEvents.loadError'), t('common.error'))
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
  form.value = {
    title: '', slug: '', description: '', banner_image_url: '',
    start_date: '', end_date: '', status: 'draft', sort_order: 0, game_ids: []
  }
  modalOpen.value = true
}

const openEditModal = (event: GameEvent) => {
  isEdit.value = true
  editId.value = event.id
  formError.value = ''
  form.value = {
    title: event.title || '',
    slug: event.slug || '',
    description: event.description || '',
    banner_image_url: event.banner_image_url || '',
    start_date: toLocalInput(event.start_date),
    end_date: toLocalInput(event.end_date),
    status: event.status || 'draft',
    sort_order: Number(event.sort_order || 0),
    game_ids: Array.isArray(event.games) ? event.games.map((g: any) => g.id) : []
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

const saveEvent = async () => {
  if (saving.value) return
  formError.value = ''
  if (!form.value.title.trim() || !form.value.slug.trim()) {
    formError.value = t('admin.gameEvents.invalidForm')
    return
  }
  if (!form.value.start_date || !form.value.end_date) {
    formError.value = t('common.endBeforeStart')
    return
  }

  const payload: Record<string, any> = {
    title: form.value.title.trim(),
    slug: form.value.slug.trim(),
    description: form.value.description,
    banner_image_url: form.value.banner_image_url,
    start_date: fromLocalInput(form.value.start_date),
    end_date: fromLocalInput(form.value.end_date),
    status: form.value.status,
    sort_order: Number(form.value.sort_order || 0)
  }

  saving.value = true
  try {
    if (isEdit.value && editId.value) {
      await apiFetch(`/admin/game-events/${editId.value}`, { method: 'PUT', body: payload })
      toast.success(t('admin.gameEvents.updated'), t('admin.gameEvents.title'))
    } else {
      await apiFetch('/admin/game-events', { method: 'POST', body: payload })
      toast.success(t('admin.gameEvents.created'), t('admin.gameEvents.title'))
    }
    modalOpen.value = false
    await fetchEvents()
  } catch (err: any) {
    formError.value = err?.data?.message || t('admin.gameEvents.saveError')
    toast.error(formError.value, t('common.error'))
  } finally {
    saving.value = false
  }
}

const toggleStatus = async (event: GameEvent) => {
  if (togglingId.value !== null) return
  togglingId.value = event.id
  try {
    const nextStatus = event.status === 'published' ? 'draft' : 'published'
    await apiFetch(`/admin/game-events/${event.id}/status`, {
      method: 'PATCH',
      body: { status: nextStatus }
    })
    toast.success(t('admin.gameEvents.updated'), t('admin.gameEvents.title'))
    await fetchEvents()
  } catch (err: any) {
    toast.error(err?.data?.message || t('admin.gameEvents.saveError'), t('common.error'))
  } finally {
    togglingId.value = null
  }
}

const openManageGames = (event: GameEvent) => {
  manageTarget.value = event
  const current = Array.isArray(event.games) ? event.games.map((g: any) => g.id) : []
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
      await apiFetch(`/admin/game-events/${manageTarget.value!.id}/games`, {
        method: 'POST',
        body: { game_id: gameId }
      })
    }
    for (const gameId of toRemove) {
      await apiFetch(`/admin/game-events/${manageTarget.value!.id}/games/${gameId}`, {
        method: 'DELETE'
      })
    }

    toast.success(t('admin.gameEvents.gamesSaved'), t('admin.gameEvents.title'))
    manageGamesOpen.value = false
    await fetchEvents()
  } catch (err: any) {
    manageError.value = err?.data?.message || t('admin.gameEvents.saveError')
    toast.error(manageError.value, t('common.error'))
  } finally {
    manageSaving.value = false
  }
}

const deleteEvent = async (event: GameEvent) => {
  if (!confirm(t('admin.gameEvents.confirmDelete'))) return
  try {
    await apiFetch(`/admin/game-events/${event.id}`, { method: 'DELETE' })
    toast.success(t('admin.gameEvents.deleted'), t('admin.gameEvents.title'))
    await fetchEvents()
  } catch (err: any) {
    toast.error(err?.data?.message || t('admin.gameEvents.saveError'), t('common.error'))
  }
}

onMounted(() => {
  fetchEvents()
  fetchGames()
})
</script>

<style scoped>
.game-event-admin { display: flex; flex-direction: row; min-height: 100vh; }
.event-main { flex: 1; padding: 0; }
.event-header { display: flex; align-items: center; justify-content: space-between; padding: 1.5rem 2rem; background: var(--gs-color-surface-raised); border-bottom: 1px solid var(--gs-color-border); }
.event-header > div { display: flex; flex-direction: column; gap: 0.25rem; }
.event-header .eyebrow { font-size: 11px; text-transform: uppercase; letter-spacing: 1.5px; color: var(--gs-color-text-muted); font-weight: 800; }
.event-header h1 { font-size: 1.5rem; font-weight: 900; color: var(--gs-color-text); margin: 0; }
.event-header p { font-size: 0.9rem; color: var(--gs-color-text-muted); margin: 0; }

.event-content { padding: 2rem; display: flex; flex-direction: column; gap: 1.5rem; }
.summary-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(180px, 1fr)); gap: 1rem; }
.summary-card { background: var(--gs-color-surface-muted); border: 1px solid var(--gs-color-border); padding: 1rem; border-radius: 6px; }
.summary-label { font-size: 10px; text-transform: uppercase; letter-spacing: 1.5px; color: var(--gs-color-text-muted); font-weight: 800; display: block; margin-bottom: 0.5rem; }
.summary-card strong { font-size: 1.5rem; font-weight: 900; color: var(--gs-color-text); }

.event-panel { background: var(--gs-color-surface-raised); border: 1px solid var(--gs-color-border); border-radius: 8px; overflow: hidden; }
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
.select-hint { font-size: 11px; color: var(--gs-color-text-muted); margin: 0; }
.form-error { color: var(--gs-color-error); font-size: 0.85rem; font-weight: 700; margin-top: 0.25rem; }
.modal-actions { display: flex; justify-content: flex-end; gap: 0.75rem; padding-top: 1rem; border-top: 1px solid var(--gs-color-border); }
.text-red { color: var(--gs-color-danger); }

@media (max-width: 640px) {
  .modal-panel { margin: 1rem; width: auto; }
  .event-header { flex-direction: column; gap: 1rem; align-items: stretch; }
}
</style>
