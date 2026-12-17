<template>
  <div class="genre-admin">
    <AdminSidebar />

    <div class="genre-main">
      <header class="genre-header">
        <div>
          <span class="eyebrow">{{ t('admin.controlPanel') }}</span>
          <h1>{{ t('admin.genreManagement') }}</h1>
          <p>{{ t('genres.description') }}</p>
        </div>

        <ComicButton variant="primary" @click="openCreateModal">
          <span>＋</span> {{ t('genres.add') }}
        </ComicButton>
      </header>

      <main class="genre-content">
        <section class="intro-panel">
          <div>
          <span class="intro-label">{{ t('genres.catalog') }}</span>
          <h2>{{ t('genres.manage') }}</h2>
          <p>{{ t('genres.hint') }}</p>
          </div>
          <div class="intro-decoration">G</div>
        </section>

        <section class="summary-grid">
          <article class="summary-card">
          <span class="summary-label">{{ t('genres.total') }}</span>
            <strong>{{ categories.length }}</strong>
          <span class="summary-description">{{ t('genres.loaded') }}</span>
          </article>

          <article class="summary-card">
          <span class="summary-label">{{ t('genres.inUse') }}</span>
            <strong>{{ categories.filter(item => Number(item.games_count) > 0).length }}</strong>
          <span class="summary-description">{{ t('genres.assigned') }}</span>
          </article>

          <article class="summary-card">
          <span class="summary-label">{{ t('genres.assignments') }}</span>
            <strong>{{ categories.reduce((total, item) => total + Number(item.games_count || 0), 0) }}</strong>
          <span class="summary-description">{{ t('genres.acrossLoaded') }}</span>
          </article>
        </section>

        <section class="genre-panel">
          <div class="panel-heading">
            <div>
            <span class="eyebrow">{{ t('genres.catalogSettings') }}</span>
            <h2>{{ t('genres.all') }}</h2>
            </div>

            <div class="search-box">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                <circle cx="11" cy="11" r="7" />
                <path d="m16 16 4 4" />
              </svg>
              <input
                v-model="searchQuery"
                type="search"
              :placeholder="t('genres.search')"
                @keyup.enter="fetchCategories"
              />
            <button v-if="searchQuery" @click="clearSearch">{{ t('genres.clear') }}</button>
            </div>
          </div>

          <div class="table-wrapper">
            <table>
              <thead>
                <tr>
                  <th class="id-column">ID</th>
                <th>{{ t('genres.name').toUpperCase() }}</th>
                <th>{{ t('genres.slug').toUpperCase() }}</th>
                <th>{{ t('productDetail.description').toUpperCase() }}</th>
                <th>{{ t('library.gamesHeading') }}</th>
                <th class="actions-column">{{ t('genres.actions') }}</th>
                </tr>
              </thead>

              <tbody>
                <tr v-for="genre in categories" :key="genre.id">
                  <td class="id-cell">#{{ genre.id }}</td>
                  <td>
                    <div class="genre-name">
                      <span class="genre-symbol">G</span>
                      <strong>{{ genre.name }}</strong>
                    </div>
                  </td>
                  <td><span class="slug-cell">{{ genre.slug }}</span></td>
                  <td class="description-cell" :title="genre.description">
                  {{ genre.description || t('genres.noDescription') }}
                  </td>
                  <td>
                  <span class="game-count">{{ genre.games_count || 0 }} {{ (Number(genre.games_count) === 1 ? t('wishlist.gameFallback') : t('admin.games')).toLowerCase() }}</span>
                  </td>
                  <td class="actions-cell">
                  <ComicButton variant="cream" size="sm" @click="openEditModal(genre)">{{ t('genres.edit') }}</ComicButton>
                  <ComicButton variant="primary" size="sm" @click="deleteCategory(genre.id)">{{ t('genres.delete') }}</ComicButton>
                  </td>
                </tr>

                <tr v-if="categories.length === 0">
                  <td colspan="6" class="empty-state">
                    <div class="empty-symbol">G</div>
                    <strong>{{ t('genres.empty') }}</strong>
                    <span>{{ t('genres.emptyHint') }}</span>
                    <ComicButton variant="primary" size="sm" class="mt-4" @click="openCreateModal">{{ t('genres.add') }}</ComicButton>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>

          <div class="panel-footer">
          <span>{{ t('genres.showing').replace('{count}', String(categories.length)) }} {{ (categories.length === 1 ? t('genres.genre') : t('admin.genres')).toLowerCase() }}</span>
            <ComicButton variant="ghost" size="sm" @click="fetchCategories" :disabled="loading">
            {{ loading ? t('genres.loading') : '↻ ' + t('genres.refresh') }}
            </ComicButton>
          </div>
        </section>

        <footer class="genre-footer">
        <span>{{ t('admin.adminPanel') }}</span>
        <span>{{ t('admin.management') }}</span>
        </footer>
      </main>
    </div>

    <div
      v-if="modalOpen"
      class="modal-overlay"
      @click.self="modalOpen = false"
    >
      <div class="genre-modal">
        <div class="modal-heading">
          <div>
            <span class="eyebrow">{{ t('genres.settings') }}</span>
            <h2>{{ isEdit ? t('genres.editTitle') : t('genres.createTitle') }}</h2>
          </div>
          <button class="close-button" @click="modalOpen = false">×</button>
        </div>

        <form @submit.prevent="saveCategory">
          <div class="form-field">
            <label for="genre-name">{{ t('genres.name') }} <span>*</span></label>
            <input
              id="genre-name"
              v-model="formData.name"
              type="text"
              required
              maxlength="100"
              :placeholder="t('genres.namePlaceholder')"
            />
          </div>

          <div class="form-field">
            <label for="genre-slug">{{ t('genres.slug') }}</label>
            <input
              id="genre-slug"
              v-model="formData.slug"
              type="text"
              :placeholder="t('genres.slugPlaceholder')"
            />
            <small>{{ t('genres.slugHint') }}</small>
          </div>

          <div class="form-field">
            <label for="genre-description">{{ t('productDetail.description') }}</label>
            <textarea
              id="genre-description"
              v-model="formData.description"
              rows="4"
              maxlength="1000"
              :placeholder="t('genres.descriptionPlaceholder')"
            ></textarea>
          </div>

          <div class="modal-actions">
            <ComicButton variant="cream" @click="modalOpen = false">
              {{ t('profile.cancel') }}
            </ComicButton>
            <ComicButton type="submit" variant="primary" :disabled="saving">
              {{ saving ? t('common.saving') : isEdit ? t('genres.save') : t('genres.create') }}
            </ComicButton>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useAuthStore } from '~/stores/auth'
import ComicButton from '~/components/comic/ComicButton.vue'

const authStore = useAuthStore()
const { apiFetch } = useApi()
const toast = useToast()
const { t } = useLanguage()

const categories = ref<any[]>([])
const modalOpen = ref(false)
const isEdit = ref(false)
const editId = ref<number | null>(null)
const searchQuery = ref('')
const loading = ref(false)
const saving = ref(false)

const formData = ref({
  name: '',
  slug: '',
  description: ''
})

const fetchCategories = async () => {
  loading.value = true
  try {
    const query = searchQuery.value.trim()
    const res: any = await apiFetch(
      `/admin/genres${query ? `?q=${encodeURIComponent(query)}` : ''}`
    )
    categories.value = res.data || []
  } catch (err: any) {
    console.error('Error genres:', err)
    toast.error(err.data?.error || t('genres.loadError'), t('common.error'))
  } finally {
    loading.value = false
  }
}

const clearSearch = () => {
  searchQuery.value = ''
  fetchCategories()
}

const openCreateModal = () => {
  isEdit.value = false
  editId.value = null
  formData.value = {
    name: '',
    slug: '',
    description: ''
  }
  modalOpen.value = true
}

const openEditModal = (genre: any) => {
  isEdit.value = true
  editId.value = genre.id
  formData.value = {
    name: genre.name || '',
    slug: genre.slug || '',
    description: genre.description || ''
  }
  modalOpen.value = true
}

const saveCategory = async () => {
  if (saving.value) return

  saving.value = true
  try {
    if (isEdit.value && editId.value) {
      await apiFetch(`/admin/genres/${editId.value}`, {
        method: 'PUT',
        body: formData.value
      })
      toast.success(t('genres.updated'), t('genres.genre'))
    } else {
      await apiFetch('/admin/genres', {
        method: 'POST',
        body: formData.value
      })
      toast.success(t('genres.created'), t('genres.genre'))
    }

    modalOpen.value = false
    await fetchCategories()
  } catch (err: any) {
    toast.error(err.data?.error || t('genres.saveError'), t('common.error'))
  } finally {
    saving.value = false
  }
}

const deleteCategory = async (id: number) => {
  if (!confirm(t('genres.deleteConfirm'))) return

  try {
    await apiFetch(`/admin/genres/${id}`, {
      method: 'DELETE'
    })
    await fetchCategories()
    toast.success(t('genres.deleted'), t('genres.genre'))
  } catch (err: any) {
    toast.error(
      err.data?.error || t('genres.deleteError'),
      t('common.error')
    )
  }
}

onMounted(() => {
  if (!authStore.isAuthenticated || !authStore.isAdmin) {
    navigateTo('/admin/login')
    return
  }

  fetchCategories()
})
</script>

<style scoped>
.genre-admin {
  --gs-admin-accent-text: var(--gs-color-accent);
  min-height: 100vh;
  display: flex;
  background-color: var(--gs-color-background);
  background-image: radial-gradient(rgba(42, 43, 46, 0.06) 1.1px, transparent 1.5px);
  background-size: 11px 11px;
  color: var(--gs-color-text);
}

.genre-main {
  min-width: 0;
  flex: 1;
  background: var(--gs-color-background);
}

.genre-header {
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

.genre-header h1 {
  margin-top: 5px;
  color: var(--gs-color-text);
  font-size: 23px;
  font-family: Impact, "Arial Black", sans-serif;
}

.genre-header p {
  margin-top: 3px;
  color: var(--gs-color-text-muted);
  font-size: 12px;
}

.primary-button {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  padding: 12px 20px;
  border: 2px solid var(--gs-color-text-on-accent);
  border-radius: 2px;
  box-shadow: 3px 3px 0 var(--gs-color-text);
  background: var(--gs-color-accent);
  color: var(--gs-color-text-on-accent);
  font-size: 14px;
  font-weight: 700;
  transition: background .2s, transform .18s, box-shadow .18s;
}

.primary-button:hover {
  background: var(--gs-color-accent-hover); transform: translateY(-1px);
}

.primary-button:active {
  transform: translate(2px, 2px);
  box-shadow: 1px 1px 0 var(--gs-color-text);
}

.primary-button:disabled {
  cursor: not-allowed;
  opacity: .6;
}

.genre-content {
  max-width: 1600px;
  margin: 0 auto;
  padding: 30px 36px;
}

.intro-panel {
  min-height: 140px;
  position: relative;
  overflow: hidden;
  display: flex;
  align-items: center;
  padding: 27px 30px;
  border: 1px solid var(--gs-color-border);
  border-left: 5px solid var(--gs-color-secondary);
  border-radius: 2px;
  background-color: var(--gs-color-surface-raised);
  background-image: radial-gradient(var(--gs-color-border) 0.8px, transparent 0.8px);
  background-size: 8px 8px;
  box-shadow: 6px 6px 0 rgba(42, 43, 46, 0.16);
}

.intro-label {
  color: var(--gs-admin-accent-text);
  font-size: 10px;
  font-weight: 800;
  letter-spacing: 1.5px;
}

.intro-panel h2 {
  margin-top: 8px;
  color: var(--gs-color-text);
  font-size: 22px;
  font-weight: 800;
}

.intro-panel p {
  margin-top: 6px;
  color: var(--gs-color-text-muted);
  font-size: 12px;
}

.intro-decoration {
  position: absolute;
  right: 55px;
  top: 50%;
  transform: translateY(-50%) rotate(-8deg);
  color: var(--gs-color-secondary);
  font-size: 105px;
  font-weight: 900;
  opacity: .15;
}

.summary-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 15px;
  margin-top: 20px;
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
  letter-spacing: .9px;
}

.summary-card strong {
  display: block;
  margin-top: 12px;
  color: var(--gs-color-text);
  font-size: 26px;
  font-weight: 800;
}

.summary-description {
  display: block;
  margin-top: 4px;
  color: var(--gs-color-text-muted);
  font-size: 10px;
}

.genre-panel {
  margin-top: 25px;
  overflow: hidden;
  border: 1px solid var(--gs-color-border);
  border-radius: 2px;
  background: var(--gs-color-surface-raised);
  box-shadow: 6px 6px 0 rgba(42, 43, 46, 0.18);
}

.panel-heading {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 18px;
  padding: 20px 22px;
  border-bottom: 1px solid var(--gs-color-border);
}

.panel-heading h2 {
  margin-top: 5px;
  color: var(--gs-color-text);
  font-size: 17px;
  font-weight: 800;
}

.search-box {
  min-width: 230px;
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 10px;
  border: 1px solid var(--gs-color-border);
  border-radius: 2px;
  background: var(--gs-color-surface-raised);
}

.search-box:focus-within {
  border-color: var(--gs-color-focus);
  box-shadow: inset 0 0 0 1px var(--gs-color-focus);
}

.search-box svg {
  width: 15px;
  height: 15px;
  flex-shrink: 0;
  color: var(--gs-color-text-muted);
}

.search-box input {
  width: 100%;
  min-width: 0;
  outline: none;
  background: transparent;
  color: var(--gs-color-text);
  font-size: 11px;
}

.search-box input::placeholder {
  color: var(--gs-color-text-muted);
}

.search-box button {
  color: var(--gs-admin-accent-text);
  font-size: 10px;
  font-weight: 700;
}

.table-wrapper {
  overflow-x: auto;
}

table {
  width: 100%;
  border-collapse: collapse;
  text-align: left;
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
  letter-spacing: .8px;
  white-space: nowrap;
}

td {
  padding: 15px 16px;
  border-top: 1px solid var(--gs-color-border);
  color: var(--gs-color-text);
  font-size: 11px;
}

tbody tr {
  transition: background .15s;
}

tbody tr:hover {
  background: var(--gs-color-surface-muted);
}

.id-column {
  width: 65px;
}

.id-cell {
  color: var(--gs-color-text-muted);
  font-family: monospace;
}

.genre-name {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 130px;
}

.genre-name strong {
  color: var(--gs-color-text);
  font-size: 11px;
}

.genre-symbol {
  width: 30px;
  height: 30px;
  display: grid;
  place-items: center;
  border: 1px solid var(--gs-color-border);
  border-radius: 2px;
  background: var(--gs-color-surface-muted);
  color: var(--gs-admin-accent-text);
  font-size: 12px;
  font-weight: 900;
}

.slug-cell {
  color: var(--gs-admin-accent-text);
  font-family: monospace;
}

.description-cell {
  max-width: 260px;
  overflow: hidden;
  color: var(--gs-color-text-muted);
  text-overflow: ellipsis;
  white-space: nowrap;
}

.game-count {
  display: inline-block;
  padding: 5px 8px;
  border: 1px solid var(--gs-color-border);
  border-radius: 2px;
  background: var(--gs-color-secondary);
  color: var(--gs-color-primary);
  font-size: 10px;
  font-weight: 800;
  white-space: nowrap;
}

.actions-column,
.actions-cell {
  text-align: right;
}

.actions-cell {
  white-space: nowrap;
}

.edit-button,
.delete-button {
  padding: 6px 10px;
  border: 1px solid var(--gs-color-border);
  border-radius: 2px;
  font-size: 10px;
  font-weight: 800;
  transition: background .2s, color .2s;
}

.edit-button {
  margin-right: 6px;
  background: var(--gs-color-surface-raised);
  color: var(--gs-color-text);
}

.edit-button:hover {
  background: var(--gs-color-primary);
  color: var(--gs-color-text-on-accent);
}

.delete-button {
  background: var(--gs-color-accent);
  color: var(--gs-color-text-on-accent);
}

.delete-button:hover {
  background: var(--gs-color-accent-hover);
  color: var(--gs-color-text-on-accent);
}

.empty-state {
  padding: 48px 20px;
  text-align: center;
}

.empty-symbol {
  margin-bottom: 10px;
  color: var(--gs-admin-accent-text);
  font-size: 34px;
  font-weight: 900;
}

.empty-state strong,
.empty-state span {
  display: block;
}

.empty-state strong {
  color: var(--gs-color-text);
  font-size: 13px;
}

.empty-state span {
  margin-top: 5px;
  color: var(--gs-color-text-muted);
  font-size: 11px;
}

.empty-state button:not(.comic-btn) {
  margin-top: 15px;
  color: var(--gs-admin-accent-text);
  font-size: 11px;
  font-weight: 800;
}

.panel-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 13px 20px;
  border-top: 1px solid var(--gs-color-border);
  color: var(--gs-color-text-muted);
  font-size: 10px;
}

.panel-footer button:not(.comic-btn) {
  color: var(--gs-admin-accent-text);
  font-weight: 800;
}

.panel-footer button:not(.comic-btn):disabled {
  opacity: .5;
}

.genre-footer {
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

.modal-overlay {
  position: fixed;
  inset: 0;
  z-index: 50;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 18px;
  background: rgb(42 43 46 / 72%);
  backdrop-filter: blur(4px);
}

.genre-modal {
  width: 100%;
  max-width: 490px;
  padding: 25px;
  border: 2px solid var(--gs-color-text);
  box-shadow: 8px 8px 0 rgba(42, 43, 46, 0.22);
  border-radius: 2px;
  background: var(--gs-color-surface-raised);
}

.modal-heading {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 15px;
  margin-bottom: 24px;
  padding-bottom: 17px;
  border-bottom: 1px solid var(--gs-color-border);
}

.modal-heading h2 {
  margin-top: 6px;
  color: var(--gs-color-text);
  font-size: 19px;
  font-weight: 800;
}

.close-button {
  color: var(--gs-admin-accent-text);
  font-size: 25px;
  line-height: 1;
}

.form-field {
  margin-bottom: 17px;
}

.form-field label {
  display: block;
  margin-bottom: 7px;
  color: var(--gs-color-text);
  font-size: 11px;
  font-weight: 700;
}

.form-field label span {
  color: var(--gs-admin-accent-text);
}

.form-field input,
.form-field textarea {
  width: 100%;
  padding: 11px 12px;
  border: 1px solid var(--gs-color-border);
  border-radius: 2px;
  outline: none;
  background: var(--gs-color-surface-raised);
  color: var(--gs-color-text);
  font-size: 11px;
  transition: border-color .2s, box-shadow .2s;
}

.form-field input:focus,
.form-field textarea:focus {
  border-color: var(--gs-color-focus);
  box-shadow: inset 0 0 0 1px var(--gs-color-focus);
}

.form-field input::placeholder,
.form-field textarea::placeholder {
  color: var(--gs-color-text-muted);
}

.form-field textarea {
  resize: vertical;
}

.form-field small {
  display: block;
  margin-top: 6px;
  color: var(--gs-color-text-muted);
  font-size: 10px;
}

.modal-actions {
  display: flex;
  justify-content: flex-end;
  gap: 9px;
  margin-top: 24px;
  padding-top: 17px;
  border-top: 1px solid var(--gs-color-border);
}

.cancel-button {
  padding: 10px 16px;
  border: 1px solid var(--gs-color-border);
  border-radius: 2px;
  background: var(--gs-color-surface-raised);
  color: var(--gs-color-text);
  font-size: 11px;
  font-weight: 700;
}

.cancel-button:hover {
  background: var(--gs-color-surface-muted);
}

@media (max-width: 900px) {
  .summary-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 650px) {
  .genre-header {
    align-items: flex-start;
    flex-direction: column;
    padding: 20px;
  }

  .genre-content {
    padding: 20px;
  }

  .panel-heading {
    align-items: flex-start;
    flex-direction: column;
  }

  .search-box {
    width: 100%;
  }

  .genre-footer {
    flex-direction: column;
  }
}

@media (max-width: 400px) {
  .summary-grid {
    grid-template-columns: 1fr;
  }

  .genre-modal {
    padding: 18px;
  }
}
</style>
