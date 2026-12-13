<template>
  <div class="admin-page">
    <AdminSidebar />

    <div class="admin-main">
      <header class="page-header">
        <div>
          <div class="breadcrumb">ADMIN PANEL / STORE MANAGEMENT</div>
          <h1>Promo Slides</h1>
          <p>Manage the featured banners displayed across your game store</p>
        </div>

        <button class="primary-button" @click="openCreateModal">
          <span class="text-lg">+</span>
          Add New Slide
        </button>
      </header>

      <main class="page-content">
        <section class="stats-grid">
          <div class="stat-card">
            <div class="stat-icon">▧</div>
            <div>
              <span class="stat-label">Total Slides</span>
              <strong>{{ slides.length }}</strong>
            </div>
          </div>

          <div class="stat-card">
            <div class="stat-icon active-icon">✓</div>
            <div>
              <span class="stat-label">Active Slides</span>
              <strong>{{ activeSlides }}</strong>
            </div>
          </div>

          <div class="stat-card">
            <div class="stat-icon inactive-icon">◷</div>
            <div>
              <span class="stat-label">Inactive Slides</span>
              <strong>{{ slides.length - activeSlides }}</strong>
            </div>
          </div>
        </section>

        <section class="content-panel featured-panel">
          <div class="panel-heading">
            <div>
              <h2>Featured Games</h2>
              <p>Select published games to feature on the store homepage.</p>
            </div>
            <button class="secondary-button" @click="fetchPublishedGames">
              Refresh Games
            </button>
          </div>

          <div v-if="featuredLoading" class="featured-empty">
            Loading published games...
          </div>

          <div v-else-if="featuredGames.length === 0" class="featured-empty">
            No published games available. Publish a game in Game Management first.
          </div>

          <div v-else class="featured-game-grid">
            <article v-for="game in featuredGames" :key="game.id" class="featured-game-card">
              <div class="featured-game-cover">
                <img
                  v-if="game.header_image_url || game.cover_image_url"
                  :src="game.header_image_url || game.cover_image_url"
                  :alt="game.name"
                />
                <div v-else class="featured-no-cover">NO ARTWORK</div>
                <span :class="['featured-status', game.is_featured ? 'is-featured' : 'not-featured']">
                  {{ game.is_featured ? 'FEATURED' : 'NOT FEATURED' }}
                </span>
              </div>

              <div class="featured-game-info">
                <strong>{{ game.name }}</strong>
                <span>{{ game.developer || 'Unknown developer' }}</span>
                <button
                  :class="['featured-toggle-button', game.is_featured ? 'remove-featured' : 'add-featured']"
                  @click="toggleFeatured(game)"
                >
                  {{ game.is_featured ? 'Remove from Featured' : 'Add to Featured' }}
                </button>
              </div>
            </article>
          </div>
        </section>
        <section class="content-panel">
          <div class="panel-heading">
            <div>
              <h2>Store Banner Library</h2>
              <p>Manage the order, appearance, and destination of your promotional banners.</p>
            </div>
            <button class="secondary-button" @click="fetchSlides">
              ↻ Refresh
            </button>
          </div>

          <div class="table-wrapper">
            <table>
              <thead>
                <tr>
                  <th class="order-column">Order</th>
                  <th>Banner Preview</th>
                  <th>Slide Information</th>
                  <th>Destination</th>
                  <th>Status</th>
                  <th class="action-column">Actions</th>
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
                    <div class="slide-id">SLIDE ID: {{ s.id }}</div>
                  </td>

                  <td>
                    <span class="destination">{{ s.link_url || '/' }}</span>
                  </td>

                  <td>
                    <span :class="['status-pill', s.is_active ? 'status-active' : 'status-inactive']">
                      <span class="status-dot"></span>
                      {{ s.is_active ? 'Active' : 'Inactive' }}
                    </span>
                  </td>

                  <td>
                    <div class="action-buttons">
                      <button class="edit-button" @click="openEditModal(s)">Edit</button>
                      <button class="delete-button" @click="deleteSlide(s.id)">Delete</button>
                    </div>
                  </td>
                </tr>

                <tr v-if="slides.length === 0">
                  <td colspan="6" class="empty-state">
                    <div class="empty-icon">▧</div>
                    <strong>No promotional slides yet</strong>
                    <p>Add your first banner to feature promotions on the store homepage.</p>
                    <button class="primary-button" @click="openCreateModal">
                      + Add New Slide
                    </button>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>

          <div class="table-footer">
            Showing {{ slides.length }} slide{{ slides.length === 1 ? '' : 's' }}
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
            <span class="modal-eyebrow">STORE CONTENT</span>
            <h2>{{ isEdit ? 'Edit Promotional Slide' : 'Create Promotional Slide' }}</h2>
            <p>{{ isEdit ? 'Update the details of this store banner.' : 'Add a new banner to your store homepage.' }}</p>
          </div>
          <button class="close-button" type="button" @click="modalOpen = false">×</button>
        </div>

        <form @submit.prevent="saveSlide">
          <div class="form-body">
            <div class="form-group">
              <label>Banner Title</label>
              <input
                v-model="formData.title"
                type="text"
                required
                placeholder="Enter promotional banner title"
              />
            </div>

            <div class="form-group">
              <label>Image URL</label>
              <input
                v-model="formData.image_url"
                type="url"
                required
                placeholder="https://example.com/banner.jpg"
              />
              <span class="field-hint">Enter the public URL of your promotional banner image.</span>
            </div>

            <div v-if="formData.image_url" class="image-preview">
              <span class="preview-label">IMAGE PREVIEW</span>
              <img :src="formData.image_url" :alt="formData.title || 'Banner preview'" />
            </div>

            <div class="form-group">
              <label>Destination Link</label>
              <input
                v-model="formData.link_url"
                type="text"
                placeholder="/games"
              />
            </div>

            <div class="form-row">
              <div class="form-group">
                <label>Display Order</label>
                <input
                  v-model.number="formData.order_num"
                  type="number"
                  min="1"
                />
              </div>

              <div class="form-group">
                <label>Visibility Status</label>
                <select v-model="formData.is_active">
                  <option :value="true">Active</option>
                  <option :value="false">Inactive</option>
                </select>
              </div>
            </div>
          </div>

          <div class="modal-footer">
            <button type="button" class="secondary-button" @click="modalOpen = false">
              Cancel
            </button>
            <button type="submit" class="primary-button">
              {{ isEdit ? 'Save Changes' : 'Create Slide' }}
            </button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useAuthStore } from '~/stores/auth'

const authStore = useAuthStore()
const { apiFetch } = useApi()
const toast = useToast()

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
      toast.success('Slide berhasil diperbarui!', 'Slide Banner')
    } else {
      await apiFetch('/admin/slides', {
        method: 'POST',
        body: formData.value
      })
      toast.success('Slide baru berhasil ditambahkan!', 'Slide Banner')
    }
    modalOpen.value = false
    await fetchSlides()
  } catch (err: any) {
    toast.error(err.data?.error || 'Gagal menyimpan slide', 'Gagal')
  }
}

const deleteSlide = async (id: number) => {
  if (!confirm('Apakah Anda yakin ingin menghapus slide ini?')) return

  try {
    await apiFetch(`/admin/slides/${id}`, {
      method: 'DELETE'
    })
    await fetchSlides()
    toast.success('Slide berhasil dihapus', 'Slide Banner')
  } catch (err: any) {
    toast.error(err.data?.error || 'Gagal menghapus slide', 'Gagal')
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
    toast.error('Gagal memuat katalog game', 'Featured Games')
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
      isFeatured ? 'Game ditambahkan ke Featured Games' : 'Game dihapus dari Featured Games',
      'Featured Games'
    )

    await fetchPublishedGames()
  } catch (err: any) {
    toast.error(err.data?.error || 'Gagal memperbarui Featured Game', 'Gagal')
  }
}

onMounted(() => {
  if (!authStore.isAuthenticated || !authStore.isAdmin) {
    navigateTo('/login')
    return
  }

  fetchSlides()
  fetchPublishedGames()
})
</script>

<style scoped>
.admin-page {
  display: flex;
  min-height: 100vh;
  background: #F5F4EE;
  color: #121212;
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
  background: #FFFFFF;
  border-bottom: 4px solid #121212;
  box-shadow: 0 5px 0 #DC143C;
}

.breadcrumb,
.modal-eyebrow {
  color: #E60012;
  font-size: 10px;
  font-weight: 800;
  letter-spacing: 1.4px;
}

.breadcrumb {
  margin-bottom: 8px;
}

.page-header h1 {
  margin: 0;
  color: #121212;
  font-size: 23px;
  font-weight: 800;
}

.page-header p {
  margin: 6px 0 0;
  color: #666666;
  font-size: 12px;
}

.primary-button {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  padding: 12px 20px;
  border: 2px solid #121212;
  border-radius: 8px;
  box-shadow: 3px 3px 0 #121212;
  background: #E60012;
  color: #121212;
  font-size: 14px;
  font-weight: 700;
  cursor: pointer;
  transition: background .2s, transform .18s, box-shadow .18s;
}

.primary-button:hover {
  background: #C90010;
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
  background: #FFFFFF;
  border: 1px solid #121212;
  border-radius: 2px;
}

.featured-game-cover {
  position: relative;
  height: 125px;
  overflow: hidden;
  background: #D8D8D8;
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
  color: #666666;
  font-size: 11px;
  font-weight: 800;
  letter-spacing: 1px;
  background-image: radial-gradient(#AAAAAA 1px, transparent 1px);
  background-size: 6px 6px;
}

.featured-status {
  position: absolute;
  top: 9px;
  left: 9px;
  padding: 5px 8px;
  border: 1px solid #121212;
  border-radius: 2px;
  font-size: 9px;
  font-weight: 800;
  letter-spacing: .5px;
}

.featured-status.is-featured {
  background: #E60012;
  color: #FFFFFF;
}

.featured-status.not-featured {
  background: #F5F4EE;
  color: #121212;
}

.featured-game-info {
  display: flex;
  flex-direction: column;
  gap: 7px;
  padding: 13px;
}

.featured-game-info strong {
  overflow: hidden;
  color: #121212;
  font-size: 13px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.featured-game-info > span {
  overflow: hidden;
  color: #666666;
  font-size: 11px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.featured-toggle-button {
  width: 100%;
  margin-top: 5px;
  padding: 9px 10px;
  border: 1px solid #121212;
  border-radius: 2px 6px 2px 6px;
  font-size: 10px;
  font-weight: 800;
  cursor: pointer;
  transition: background .2s, color .2s;
}

.featured-toggle-button.add-featured {
  background: #E60012;
  color: #FFFFFF;
}

.featured-toggle-button.add-featured:hover {
  background: #121212;
}

.featured-toggle-button.remove-featured {
  background: #D8D8D8;
  color: #121212;
}

.featured-toggle-button.remove-featured:hover {
  background: #121212;
  color: #FFFFFF;
}

.featured-empty {
  padding: 35px 20px;
  color: #666666;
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
  background: #FFFFFF;
  border: 1px solid #121212;
  border-top: 3px solid #121212;
  border-radius: 2px;
}

.stat-icon {
  width: 43px;
  height: 43px;
  display: grid;
  place-items: center;
  border: 1px solid #121212;
  border-radius: 2px;
  background: #D8D8D8;
  color: #121212;
  font-size: 23px;
}

.active-icon {
  background: #E60012;
  color: #FFFFFF;
}

.inactive-icon {
  background: #F5F4EE;
  color: #666666;
}

.stat-label {
  display: block;
  margin-bottom: 5px;
  color: #666666;
  font-size: 11px;
  font-weight: 700;
}

.stat-card strong {
  color: #121212;
  font-size: 23px;
  font-weight: 800;
}

.content-panel {
  overflow: hidden;
  background: #FFFFFF;
  border: 1px solid #121212;
  border-radius: 2px;
}

.panel-heading {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 15px;
  padding: 21px 23px;
  border-bottom: 1px solid #121212;
}

.panel-heading h2 {
  margin: 0;
  color: #121212;
  font-size: 15px;
  font-weight: 800;
}

.panel-heading p {
  margin: 6px 0 0;
  color: #666666;
  font-size: 11px;
}

.secondary-button {
  padding: 9px 14px;
  border: 1px solid #121212;
  border-radius: 2px;
  background: #F5F4EE;
  color: #121212;
  font-size: 11px;
  font-weight: 700;
  cursor: pointer;
  transition: background .2s, color .2s;
}

.secondary-button:hover {
  background: #121212;
  color: #FFFFFF;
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
  background: #121212;
}

th {
  padding: 14px 17px;
  color: #FFFFFF;
  font-size: 10px;
  font-weight: 800;
  letter-spacing: .65px;
  text-transform: uppercase;
  white-space: nowrap;
}

td {
  padding: 15px 17px;
  border-top: 1px solid #D8D8D8;
  color: #333333;
  vertical-align: middle;
}

tbody tr {
  transition: background .15s;
}

tbody tr:hover {
  background: #F5F4EE;
}

.order-column {
  width: 75px;
}

.order-cell {
  color: #E60012;
  font-weight: 800;
  text-align: center;
}

.banner-preview {
  width: 132px;
  height: 61px;
  overflow: hidden;
  border: 1px solid #121212;
  border-radius: 2px;
  background: #D8D8D8;
}

.banner-preview img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.slide-title {
  color: #121212;
  font-size: 12px;
  font-weight: 800;
}

.slide-id {
  margin-top: 6px;
  color: #777777;
  font-size: 9px;
  letter-spacing: .7px;
}

.destination {
  display: inline-block;
  max-width: 180px;
  overflow: hidden;
  color: #E60012;
  font-family: monospace;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.status-pill {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  padding: 5px 9px;
  border: 1px solid #121212;
  border-radius: 2px;
  font-size: 10px;
  font-weight: 800;
  text-transform: uppercase;
}

.status-active {
  background: #E60012;
  color: #FFFFFF;
}

.status-inactive {
  background: #D8D8D8;
  color: #121212;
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
  border: 1px solid #121212;
  border-radius: 2px;
  font-size: 10px;
  font-weight: 800;
  cursor: pointer;
  transition: background .2s, color .2s;
}

.edit-button {
  background: #F5F4EE;
  color: #121212;
}

.edit-button:hover {
  background: #121212;
  color: #FFFFFF;
}

.delete-button {
  background: #E60012;
  color: #FFFFFF;
}

.delete-button:hover {
  background: #121212;
  color: #FFFFFF;
}

.empty-state {
  padding: 55px 20px;
  text-align: center;
}

.empty-icon {
  margin-bottom: 13px;
  color: #E60012;
  font-size: 34px;
}

.empty-state strong {
  display: block;
  color: #121212;
  font-size: 14px;
}

.empty-state p {
  margin: 8px 0 18px;
  color: #666666;
  font-size: 11px;
}

.table-footer {
  padding: 13px 19px;
  border-top: 1px solid #D8D8D8;
  color: #666666;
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
  background: rgb(18 18 18 / 72%);
  backdrop-filter: blur(4px);
}

.modal-card {
  width: 100%;
  max-width: 510px;
  max-height: calc(100vh - 40px);
  overflow-y: auto;
  border: 1px solid #121212;
  border-radius: 2px;
  background: #FFFFFF;
  box-shadow: 0 0 0 3px #FFFFFF, 0 0 0 4px #121212;
}

.modal-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 15px;
  padding: 23px 25px;
  border-bottom: 1px solid #121212;
  background: #121212;
}

.modal-header h2 {
  margin: 7px 0 0;
  color: #FFFFFF;
  font-size: 18px;
  font-weight: 800;
}

.modal-header p {
  margin: 6px 0 0;
  color: #D8D8D8;
  font-size: 11px;
}

.close-button {
  width: 30px;
  height: 30px;
  border: 1px solid #FFFFFF;
  border-radius: 2px;
  background: #E60012;
  color: #FFFFFF;
  font-size: 22px;
  line-height: 1;
  cursor: pointer;
}

.close-button:hover {
  background: #FFFFFF;
  color: #121212;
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
  color: #121212;
  font-size: 11px;
  font-weight: 800;
}

.form-group input,
.form-group select {
  width: 100%;
  min-height: 39px;
  padding: 9px 11px;
  outline: none;
  border: 1px solid #121212;
  border-radius: 2px;
  background: #FFFFFF;
  color: #121212;
  font-size: 11px;
}

.form-group input:focus,
.form-group select:focus {
  border-color: #E60012;
  box-shadow: 0 0 0 2px rgb(230 0 18 / 14%);
}

.form-group input::placeholder {
  color: #888888;
}

.field-hint {
  color: #777777;
  font-size: 10px;
}

.image-preview {
  overflow: hidden;
  border: 1px solid #121212;
  border-radius: 2px;
  background: #F5F4EE;
}

.preview-label {
  display: block;
  padding: 9px 11px;
  border-bottom: 1px solid #121212;
  background: #D8D8D8;
  color: #121212;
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
  border-top: 1px solid #121212;
  background: #F5F4EE;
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