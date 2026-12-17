<template>
  <div class="admin-page">
    <AdminSidebar />

    <div class="admin-main">
      <header class="page-header">
        <div>
          <div class="breadcrumb">{{ t('header.adminPanel').toUpperCase() }} / {{ t('dashboard.management').toUpperCase() }}</div>
          <h1>{{ t('dashboard.promos') }}</h1>
          <p>{{ t('slides.description') }}</p>
        </div>

        <ComicButton variant="primary" @click="openCreateModal">
          <span class="text-lg">+</span>
          {{ t('slides.add') }}
        </ComicButton>
      </header>

      <main class="page-content">
        <section class="stats-grid">
          <div class="stat-card">
            <div class="stat-icon">▧</div>
            <div>
            <span class="stat-label">{{ t('slides.total') }}</span>
              <strong>{{ slides.length }}</strong>
            </div>
          </div>

          <div class="stat-card">
            <div class="stat-icon active-icon">✓</div>
            <div>
            <span class="stat-label">{{ t('slides.activeCount') }}</span>
              <strong>{{ activeSlides }}</strong>
            </div>
          </div>

          <div class="stat-card">
            <div class="stat-icon inactive-icon">◷</div>
            <div>
            <span class="stat-label">{{ t('slides.inactiveCount') }}</span>
              <strong>{{ slides.length - activeSlides }}</strong>
            </div>
          </div>
        </section>

        <section class="content-panel featured-panel">
          <div class="panel-heading">
            <div>
            <h2>{{ t('slides.featuredGames') }}</h2>
            <p>{{ t('slides.featureHint') }}</p>
            </div>
            <ComicButton variant="cream" size="sm" @click="fetchPublishedGames">
            {{ t('slides.refreshGames') }}
            </ComicButton>
          </div>

          <div v-if="featuredLoading" class="featured-empty">
          {{ t('slides.loading') }}
          </div>

          <div v-else-if="featuredGames.length === 0" class="featured-empty">
          {{ t('slides.noGames') }}
          </div>

          <div v-else class="featured-game-grid">
            <article v-for="game in featuredGames" :key="game.id" class="featured-game-card">
              <div class="featured-game-cover">
                <img
                  v-if="game.header_image_url || game.cover_image_url"
                  :src="game.header_image_url || game.cover_image_url"
                  :alt="game.name"
                />
              <div v-else class="featured-no-cover">{{ t('slides.noArtwork') }}</div>
                <span :class="['featured-status', game.is_featured ? 'is-featured' : 'not-featured']">
                {{ (game.is_featured ? t('slides.featured') : t('slides.notFeatured')).toUpperCase() }}
                </span>
              </div>

              <div class="featured-game-info">
                <strong>{{ game.name }}</strong>
              <span>{{ game.developer || t('library.unknownDeveloper') }}</span>
                <button
                  :class="['featured-toggle-button', game.is_featured ? 'remove-featured' : 'add-featured']"
                  @click="toggleFeatured(game)"
                >
              {{ game.is_featured ? t('slides.unfeature') : t('slides.feature') }}
                </button>
              </div>
            </article>
          </div>
        </section>
        <section class="content-panel">
          <div class="panel-heading">
            <div>
            <h2>{{ t('slides.library') }}</h2>
            <p>{{ t('slides.libraryHint') }}</p>
            </div>
            <ComicButton variant="cream" size="sm" @click="fetchSlides">
            ↻ {{ t('common.refresh') }}
            </ComicButton>
          </div>

          <div class="table-wrapper">
            <table>
              <thead>
                <tr>
                <th class="order-column">{{ t('slides.order') }}</th>
                <th>{{ t('slides.preview') }}</th>
                <th>{{ t('slides.info') }}</th>
                <th>{{ t('slides.destination') }}</th>
                <th>{{ t('gameCheckout.status') }}</th>
                <th class="action-column">{{ t('common.actions') }}</th>
                </tr>
              </thead>

              <tbody>
                <tr v-for="s in slides" :key="s.id">
                  <td class="order-cell">#{{ s.order_num }}</td>

                  <td>
                    <div class="banner-preview">
                      <img :src="s.image_url" :alt="s.title" />
                    </div>
                  </td>

                  <td>
                    <div class="slide-title">{{ s.title }}</div>
                  <div class="slide-id">{{ t('slides.id') }} {{ s.id }}</div>
                  </td>

                  <td>
                    <span class="destination">{{ s.link_url || '/' }}</span>
                  </td>

                  <td>
                    <span :class="['status-pill', s.is_active ? 'status-active' : 'status-inactive']">
                      <span class="status-dot"></span>
                    {{ s.is_active ? t('slides.active') : t('slides.inactive') }}
                    </span>
                  </td>

                  <td>
                    <div class="action-buttons">
                  <ComicButton variant="cream" size="sm" @click="openEditModal(s)">{{ t('genres.edit') }}</ComicButton>
                  <ComicButton variant="primary" size="sm" @click="deleteSlide(s.id)">{{ t('genres.delete') }}</ComicButton>
                    </div>
                  </td>
                </tr>

                <tr v-if="slides.length === 0">
                  <td colspan="6" class="empty-state">
                    <div class="empty-icon">▧</div>
                    <strong>{{ t('slides.empty') }}</strong>
                    <p>{{ t('slides.emptyHint') }}</p>
                    <ComicButton variant="primary" @click="openCreateModal">
                      + {{ t('slides.add') }}
                    </ComicButton>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>

          <div class="table-footer">
          {{ (slides.length === 1 ? t('slides.showingOne') : t('slides.showing')).replace('{count}', String(slides.length)) }}
          </div>
        </section>
      </main>
    </div>

    <div
      v-if="modalOpen"
      class="modal-overlay"
      @click.self="modalOpen = false"
    >
      <div class="modal-card">
        <div class="modal-header">
          <div>
            <span class="modal-eyebrow">{{ t('admin.content').toUpperCase() }}</span>
            <h2>{{ isEdit ? t('slides.editTitle') : t('slides.createTitle') }}</h2>
            <p>{{ isEdit ? t('slides.editHint') : t('slides.createHint') }}</p>
          </div>
          <button class="close-button" type="button" @click="modalOpen = false">×</button>
        </div>

        <form @submit.prevent="saveSlide">
          <div class="form-body">
            <div class="form-group">
            <label>{{ t('slides.title') }}</label>
              <input
                v-model="formData.title"
                type="text"
                required
              :placeholder="t('slides.titleHint')"
              />
            </div>

            <div class="form-group">
            <label>{{ t('slides.image') }}</label>
              <input
                v-model="formData.image_url"
                type="url"
                required
                placeholder="https://example.com/banner.jpg"
              />
            <span class="field-hint">{{ t('slides.imageHint') }}</span>
            </div>

            <div v-if="formData.image_url" class="image-preview">
            <span class="preview-label">{{ t('slides.imagePreview') }}</span>
            <img :src="formData.image_url" :alt="formData.title || t('slides.preview')" />
            </div>

            <div class="form-group">
            <label>{{ t('slides.link') }}</label>
              <input
                v-model="formData.link_url"
                type="text"
                placeholder="/games"
              />
            </div>

            <div class="form-row">
              <div class="form-group">
              <label>{{ t('slides.displayOrder') }}</label>
                <input
                  v-model.number="formData.order_num"
                  type="number"
                  min="1"
                />
              </div>

              <div class="form-group">
              <label>{{ t('slides.visibility') }}</label>
                <select v-model="formData.is_active">
                <option :value="true">{{ t('slides.active') }}</option>
                <option :value="false">{{ t('slides.inactive') }}</option>
                </select>
              </div>
            </div>
          </div>

          <div class="modal-footer">
            <ComicButton variant="cream" @click="modalOpen = false">
              {{ t('profile.cancel') }}
            </ComicButton>
            <ComicButton type="submit" variant="primary">
              {{ isEdit ? t('genres.save') : t('slides.create') }}
            </ComicButton>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useAuthStore } from '~/stores/auth'
import ComicButton from '~/components/comic/ComicButton.vue'

const authStore = useAuthStore()
const { apiFetch } = useApi()
const toast = useToast()
const { t } = useLanguage()

const slides = ref<any[]>([])
const featuredGames = ref<any[]>([])
const featuredLoading = ref(false)
const modalOpen = ref(false)
const isEdit = ref(false)
const editId = ref<number | null>(null)

const activeSlides = computed(() =>
  slides.value.filter(slide => slide.is_active).length
)

const formData = ref({
  title: '',
  image_url: '',
  link_url: '/products',
  order_num: 1,
  is_active: true
})

const fetchSlides = async () => {
  try {
    const res: any = await apiFetch('/admin/slides')
    slides.value = res.data || []
  } catch (err) {
    console.error('Error slides:', err)
  }
}

const openCreateModal = () => {
  isEdit.value = false
  editId.value = null
  formData.value = {
    title: '',
    image_url: '',
    link_url: '/products',
    order_num: (slides.value.length || 0) + 1,
    is_active: true
  }
  modalOpen.value = true
}

const openEditModal = (slide: any) => {
  isEdit.value = true
  editId.value = slide.id
  formData.value = {
    title: slide.title,
    image_url: slide.image_url,
    link_url: slide.link_url,
    order_num: slide.order_num,
    is_active: slide.is_active
  }
  modalOpen.value = true
}

const saveSlide = async () => {
  try {
    if (isEdit.value && editId.value) {
      await apiFetch(`/admin/slides/${editId.value}`, {
        method: 'PUT',
        body: formData.value
      })
      toast.success(t('slides.updated'), t('dashboard.promos'))
    } else {
      await apiFetch('/admin/slides', {
        method: 'POST',
        body: formData.value
      })
      toast.success(t('slides.created'), t('dashboard.promos'))
    }
    modalOpen.value = false
    await fetchSlides()
  } catch (err: any) {
    toast.error(err.data?.error || t('slides.saveError'), t('common.error'))
  }
}

const deleteSlide = async (id: number) => {
  if (!confirm(t('slides.confirmDelete'))) return

  try {
    await apiFetch(`/admin/slides/${id}`, {
      method: 'DELETE'
    })
    await fetchSlides()
    toast.success(t('slides.deleted'), t('dashboard.promos'))
  } catch (err: any) {
    toast.error(err.data?.error || t('slides.deleteError'), t('common.error'))
  }
}

const fetchPublishedGames = async () => {
  featuredLoading.value = true

  try {
    const res: any = await apiFetch('/admin/games', {
      query: { status: 'published', limit: 100 }
    })
    featuredGames.value = res.data || []
  } catch (err) {
    console.error('Error fetching published games:', err)
    toast.error(t('catalog.failedToLoad'), t('slides.featuredGames'))
  } finally {
    featuredLoading.value = false
  }
}

const toggleFeatured = async (game: any) => {
  try {
    const res: any = await apiFetch(`/admin/games/${game.id}`)
    const data = res.data

    const isFeatured = !Boolean(data.is_featured)

    const payload = {
      name: data.name || '',
      slug: data.slug || '',
      short_description: data.short_description || '',
      description: data.description || '',
      developer: data.developer || '',
      publisher: data.publisher || '',
      release_date: data.release_date ? data.release_date.slice(0, 10) : null,
      price: Number(data.price || 0),
      discount_price: Number(data.discount_price || 0),
      currency: data.currency || 'IDR',
      is_free: Boolean(data.is_free),
      status: data.status || 'published',
      is_featured: isFeatured,
      cover_image_url: data.cover_image_url || '',
      header_image_url: data.header_image_url || '',
      platforms: data.platforms || [],
      genre_ids: (data.genres || []).map((genre: any) => genre.id),
      tag_ids: (data.tags || []).map((tag: any) => tag.id)
    }

    await apiFetch(`/admin/games/${game.id}`, {
      method: 'PUT',
      body: payload
    })

    toast.success(
      isFeatured ? t('slides.addedFeatured') : t('slides.removedFeatured'),
      t('slides.featuredGames')
    )

    await fetchPublishedGames()
  } catch (err: any) {
    toast.error(err.data?.error || t('slides.featureError'), t('common.error'))
  }
}

onMounted(() => {
  if (!authStore.isAuthenticated || !authStore.isAdmin) {
    navigateTo('/admin/login')
    return
  }

  fetchSlides()
  fetchPublishedGames()
})
</script>

<style scoped>
.admin-page {
  --gs-admin-accent-text: var(--gs-color-accent);
  display: flex;
  min-height: 100vh;
  background-color: var(--gs-color-background);
  background-image: radial-gradient(rgba(42, 43, 46, 0.06) 1.1px, transparent 1.5px);
  background-size: 11px 11px;
  color: var(--gs-color-text);
}

.admin-main {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
}

.page-header {
  min-height: 112px;
  padding: 25px 34px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 20px;
  background: var(--gs-color-surface-raised);
  border-bottom: 4px solid var(--gs-color-secondary);
  box-shadow: 0 5px 0 var(--gs-color-accent);
}

.breadcrumb {
  color: var(--gs-admin-accent-text) !important;
  font-size: 10px;
  font-weight: 800;
  letter-spacing: 1.4px;
}

.modal-eyebrow {
  color: var(--gs-color-accent);
  font-size: 10px;
  font-weight: 800;
  letter-spacing: 1.4px;
}

.breadcrumb {
  margin-bottom: 8px;
}

.page-header h1 {
  margin: 0;
  color: var(--gs-color-text);
  font-size: 23px;
  font-weight: 800;
}

.page-header p {
  margin: 6px 0 0;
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
  border-radius: 8px;
  box-shadow: 3px 3px 0 var(--gs-color-text);
  background: var(--gs-color-accent);
  color: var(--gs-color-text-on-accent);
  font-size: 14px;
  font-weight: 700;
  cursor: pointer;
  transition: background .2s, transform .18s, box-shadow .18s;
}

.primary-button:hover {
  background: var(--gs-color-accent-hover); transform: translateY(-1px);
}

.featured-panel {
  margin-bottom: 24px;
}

.featured-game-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
  gap: 16px;
  padding: 20px 22px;
}

.featured-game-card {
  overflow: hidden;
  background: var(--gs-color-surface-raised);
  border: 1px solid var(--gs-color-border);
  border-radius: 2px;
  box-shadow: 5px 5px 0 rgba(42, 43, 46, 0.16);
}

.featured-game-cover {
  position: relative;
  height: 125px;
  overflow: hidden;
  background: var(--gs-color-surface-muted);
}

.featured-game-cover img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  filter: grayscale(35%);
  transition: filter .2s;
}

.featured-game-card:hover .featured-game-cover img {
  filter: grayscale(0);
}

.featured-no-cover {
  display: grid;
  width: 100%;
  height: 100%;
  place-items: center;
  color: var(--gs-color-text-muted);
  font-size: 11px;
  font-weight: 800;
  letter-spacing: 1px;
  background-image: radial-gradient(var(--gs-color-border) 1px, transparent 1px);
  background-size: 6px 6px;
}

.featured-status {
  position: absolute;
  top: 9px;
  left: 9px;
  padding: 5px 8px;
  border: 1px solid var(--gs-color-border);
  border-radius: 2px;
  font-size: 9px;
  font-weight: 800;
  letter-spacing: .5px;
}

.featured-status.is-featured {
  background: var(--gs-color-accent);
  color: var(--gs-color-text-on-accent);
}

.featured-status.not-featured {
  background: var(--gs-color-surface-muted);
  color: var(--gs-color-text);
}

.featured-game-info {
  display: flex;
  flex-direction: column;
  gap: 7px;
  padding: 13px;
}

.featured-game-info strong {
  overflow: hidden;
  color: var(--gs-color-text);
  font-size: 13px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.featured-game-info > span {
  overflow: hidden;
  color: var(--gs-color-text-muted);
  font-size: 11px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.featured-toggle-button {
  width: 100%;
  margin-top: 5px;
  padding: 9px 10px;
  border: 1px solid var(--gs-color-border);
  border-radius: 2px 6px 2px 6px;
  font-size: 10px;
  font-weight: 800;
  cursor: pointer;
  transition: background .2s, color .2s;
}

.featured-toggle-button.add-featured {
  background: var(--gs-color-accent);
  color: var(--gs-color-text-on-accent);
}

.featured-toggle-button.add-featured:hover {
  background: var(--gs-color-accent-hover);
}

.featured-toggle-button.remove-featured {
  background: var(--gs-color-surface-muted);
  color: var(--gs-color-text);
}

.featured-toggle-button.remove-featured:hover {
  background: var(--gs-color-primary);
  color: var(--gs-color-text-on-accent);
}

.featured-empty {
  padding: 35px 20px;
  color: var(--gs-color-text-muted);
  font-size: 12px;
  text-align: center;
}

.page-content {
  max-width: 1600px;
  width: 100%;
  margin: 0 auto;
  padding: 30px 36px;
}

.stats-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 16px;
  margin-bottom: 24px;
}

.stat-card {
  display: flex;
  align-items: center;
  gap: 15px;
  min-height: 94px;
  padding: 19px;
  background: var(--gs-color-surface-raised);
  border: 1px solid var(--gs-color-border);
  border-top: 3px solid var(--gs-color-secondary);
  border-radius: 2px;
  box-shadow: 5px 5px 0 rgba(42, 43, 46, 0.16);
}

.stat-icon {
  width: 43px;
  height: 43px;
  display: grid;
  place-items: center;
  border: 1px solid var(--gs-color-border);
  border-radius: 2px;
  background: var(--gs-color-surface-muted);
  color: var(--gs-color-text);
  font-size: 23px;
}

.active-icon {
  background: var(--gs-color-accent);
  color: var(--gs-color-text-on-accent);
}

.inactive-icon {
  background: var(--gs-color-surface-muted);
  color: var(--gs-color-text-muted);
}

.stat-label {
  display: block;
  margin-bottom: 5px;
  color: var(--gs-color-text-muted);
  font-size: 11px;
  font-weight: 700;
}

.stat-card strong {
  color: var(--gs-color-text);
  font-size: 23px;
  font-weight: 800;
}

.content-panel {
  overflow: hidden;
  background: var(--gs-color-surface-raised);
  border: 1px solid var(--gs-color-border);
  border-radius: 2px;
  box-shadow: 6px 6px 0 rgba(42, 43, 46, 0.18);
}

.panel-heading {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 15px;
  padding: 21px 23px;
  border-bottom: 1px solid var(--gs-color-border);
}

.panel-heading h2 {
  margin: 0;
  color: var(--gs-color-text);
  font-size: 15px;
  font-weight: 800;
}

.panel-heading p {
  margin: 6px 0 0;
  color: var(--gs-color-text-muted);
  font-size: 11px;
}

.secondary-button {
  padding: 9px 14px;
  border: 1px solid var(--gs-color-border);
  border-radius: 2px;
  background: var(--gs-color-surface-muted);
  color: var(--gs-color-text);
  font-size: 11px;
  font-weight: 700;
  cursor: pointer;
  transition: background .2s, color .2s;
}

.secondary-button:hover {
  background: var(--gs-color-primary);
  color: var(--gs-color-text-on-accent);
}

.table-wrapper {
  width: 100%;
  overflow-x: auto;
}

table {
  width: 100%;
  border-collapse: collapse;
  text-align: left;
  font-size: 12px;
}

thead {
  background: var(--gs-color-surface-muted);
  box-shadow: inset 0 -3px 0 var(--gs-color-accent);
}

th {
  padding: 14px 17px;
  color: var(--gs-color-text);
  font-size: 10px;
  font-weight: 800;
  letter-spacing: .65px;
  text-transform: uppercase;
  white-space: nowrap;
}

td {
  padding: 15px 17px;
  border-top: 1px solid var(--gs-color-border);
  color: var(--gs-color-text);
  vertical-align: middle;
}

tbody tr {
  transition: background .15s;
}

tbody tr:hover {
  background: var(--gs-color-surface-muted);
}

.order-column {
  width: 75px;
}

.order-cell {
  color: var(--gs-admin-accent-text);
  font-weight: 800;
  text-align: center;
}

.banner-preview {
  width: 132px;
  height: 61px;
  overflow: hidden;
  border: 1px solid var(--gs-color-border);
  border-radius: 2px;
  background: var(--gs-color-surface-muted);
}

.banner-preview img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.slide-title {
  color: var(--gs-color-text);
  font-size: 12px;
  font-weight: 800;
}

.slide-id {
  margin-top: 6px;
  color: var(--gs-color-text-muted);
  font-size: 9px;
  letter-spacing: .7px;
}

.destination {
  display: inline-block;
  max-width: 180px;
  overflow: hidden;
  color: var(--gs-admin-accent-text);
  font-family: monospace;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.status-pill {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  padding: 5px 9px;
  border: 1px solid var(--gs-color-border);
  border-radius: 2px;
  font-size: 10px;
  font-weight: 800;
  text-transform: uppercase;
}

.status-active {
  background: var(--gs-color-success);
  color: var(--gs-color-text-on-accent);
}

.status-inactive {
  background: var(--gs-color-surface-muted);
  color: var(--gs-color-text-muted);
}

.status-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: currentColor;
}

.action-column {
  text-align: right;
}

.action-buttons {
  display: flex;
  justify-content: flex-end;
  gap: 7px;
}

.edit-button,
.delete-button {
  padding: 7px 11px;
  border: 1px solid var(--gs-color-border);
  border-radius: 2px;
  font-size: 10px;
  font-weight: 800;
  cursor: pointer;
  transition: background .2s, color .2s;
}

.edit-button {
  background: var(--gs-color-surface-muted);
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
  background: var(--gs-color-primary);
  color: var(--gs-color-text-on-accent);
}

.empty-state {
  padding: 55px 20px;
  text-align: center;
}

.empty-icon {
  margin-bottom: 13px;
  color: var(--gs-admin-accent-text);
  font-size: 34px;
}

.empty-state strong {
  display: block;
  color: var(--gs-color-text);
  font-size: 14px;
}

.empty-state p {
  margin: 8px 0 18px;
  color: var(--gs-color-text-muted);
  font-size: 11px;
}

.table-footer {
  padding: 13px 19px;
  border-top: 1px solid var(--gs-color-border);
  color: var(--gs-color-text-muted);
  font-size: 10px;
}

.modal-overlay {
  position: fixed;
  inset: 0;
  z-index: 50;
  display: flex;
  align-items: center;
  justify-content: center;
  overflow-y: auto;
  padding: 20px;
  background: rgb(42 43 46 / 72%);
  backdrop-filter: blur(4px);
}

.modal-card {
  width: 100%;
  max-width: 510px;
  max-height: calc(100vh - 40px);
  overflow-y: auto;
  border: 1px solid var(--gs-color-border);
  border-radius: 2px;
  background: var(--gs-color-surface-raised);
  box-shadow: 0 0 0 3px var(--gs-color-surface-raised), 0 0 0 4px var(--gs-color-text);
}

.modal-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 15px;
  padding: 23px 25px;
  border-bottom: 3px solid var(--gs-color-accent);
  background: var(--gs-color-surface-muted);
}

.modal-header h2 {
  margin: 7px 0 0;
  color: var(--gs-color-text);
  font-size: 18px;
  font-weight: 800;
}

.modal-header p {
  margin: 6px 0 0;
  color: var(--gs-color-text-muted);
  font-size: 11px;
}

.close-button {
  width: 30px;
  height: 30px;
  border: 1px solid var(--gs-color-text);
  border-radius: 2px;
  background: var(--gs-color-surface-raised);
  color: var(--gs-color-accent);
  font-size: 22px;
  line-height: 1;
  cursor: pointer;
}

.close-button:hover {
  background: var(--gs-color-accent);
  color: var(--gs-color-text-on-accent);
}

.form-body {
  display: flex;
  flex-direction: column;
  gap: 17px;
  padding: 23px 25px;
}

.form-group {
  display: flex;
  flex-direction: column;
  gap: 7px;
  min-width: 0;
}

.form-group label {
  color: var(--gs-color-text);
  font-size: 11px;
  font-weight: 800;
}

.form-group input,
.form-group select {
  width: 100%;
  min-height: 39px;
  padding: 9px 11px;
  outline: none;
  border: 1px solid var(--gs-color-border);
  border-radius: 2px;
  background: var(--gs-color-surface-raised);
  color: var(--gs-color-text);
  font-size: 11px;
}

.form-group input:focus,
.form-group select:focus {
  border-color: var(--gs-color-focus);
  box-shadow: 0 0 0 2px rgba(15, 61, 46, 0.35);
}

.form-group input::placeholder {
  color: var(--gs-color-text-muted);
}

.field-hint {
  color: var(--gs-color-text-muted);
  font-size: 10px;
}

.image-preview {
  overflow: hidden;
  border: 1px solid var(--gs-color-border);
  border-radius: 2px;
  background: var(--gs-color-surface-muted);
}

.preview-label {
  display: block;
  padding: 9px 11px;
  border-bottom: 1px solid var(--gs-color-border);
  background: var(--gs-color-surface-muted);
  color: var(--gs-color-text);
  font-size: 9px;
  font-weight: 800;
  letter-spacing: .8px;
}

.image-preview img {
  display: block;
  width: 100%;
  max-height: 145px;
  object-fit: cover;
}

.form-row {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 14px;
}

.modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 9px;
  padding: 17px 25px;
  border-top: 1px solid var(--gs-color-border);
  background: var(--gs-color-surface-muted);
}

@media (max-width: 900px) {
  .page-header,
  .page-content {
    padding-left: 20px;
    padding-right: 20px;
  }

  .stats-grid {
    gap: 10px;
  }

  .stat-card {
    padding: 13px;
  }
}

@media (max-width: 640px) {
  .page-header {
    align-items: flex-start;
    flex-direction: column;
  }

  .stats-grid {
    grid-template-columns: 1fr;
  }

  .panel-heading {
    align-items: flex-start;
    flex-direction: column;
  }

  .form-row {
    grid-template-columns: 1fr;
  }

  .modal-overlay {
    align-items: flex-start;
  }
}
</style>
