<template>
  <div class="admin-games min-h-screen flex">
    <AdminSidebar />

    <div class="flex-1 min-w-0 flex flex-col">
      <header class="admin-topbar">
        <div>
          <div class="text-[10px] text-[#E60012] font-extrabold tracking-[1.7px]">{{ t('admin.controlPanel') }}</div>
          <h1 class="text-header-title">{{ t('dashboard.games') }}</h1>
          <p class="text-header-subtitle">{{ t('adminGames.description') }}</p>
        </div>

        <button
          @click="openCreateModal"
          class="px-5 py-3 rounded-lg border-2 border-[#121212] shadow-[3px_3px_0_#121212] bg-[#E60012] hover:bg-[#C90010] text-[#121212] text-sm font-bold transition"
        >
          + {{ t('adminGames.add') }}
        </button>
      </header>

      <main class="w-full max-w-[1600px] mx-auto px-9 py-[30px] space-y-6">
        <section class="grid grid-cols-1 sm:grid-cols-3 gap-4">
          <div class="admin-stat rounded-sm p-5">
          <p class="text-[10px] uppercase tracking-[0.9px] font-extrabold text-[#666666]">{{ t('adminGames.total') }}</p>
            <p class="text-[25px] font-normal font-[Impact] text-[#121212] mt-2">{{ pagination.total }}</p>
          <p class="text-[11px] text-[#777777] mt-1">{{ t('adminGames.inCatalog') }}</p>
          </div>
          <div class="admin-stat rounded-sm p-5">
          <p class="text-[10px] uppercase tracking-[0.9px] font-extrabold text-[#666666]">{{ t('adminGames.published') }}</p>
            <p class="text-[25px] font-normal font-[Impact] text-[#121212] mt-2">{{ statusCounts.published }}</p>
          <p class="text-[11px] text-[#777777] mt-1">{{ t('adminGames.visible') }}</p>
          </div>
          <div class="admin-stat rounded-sm p-5">
          <p class="text-[10px] uppercase tracking-[0.9px] font-extrabold text-[#666666]">{{ t('adminGames.draft') }}</p>
            <p class="text-[25px] font-normal font-[Impact] text-[#121212] mt-2">{{ statusCounts.draft }}</p>
          <p class="text-[11px] text-[#777777] mt-1">{{ t('adminGames.unpublished') }}</p>
          </div>
        </section>

        <section class="admin-panel rounded-sm overflow-hidden">
          <div class="px-[22px] py-5 border-b border-[#121212] bg-[#F5F4EE] flex flex-col lg:flex-row lg:items-center justify-between gap-4">
            <div>
            <h2 class="text-[17px] font-normal text-[#121212]">{{ t('admin.catalog') }}</h2>
            <p class="text-xs text-[#666666] mt-1">{{ t('adminGames.description') }}</p>
            </div>

            <div class="flex flex-col sm:flex-row gap-2">
              <input
                v-model="searchQuery"
                @keyup.enter="currentPage = 1; fetchGames()"
                type="search"
              :placeholder="t('adminGames.search')"
                class="admin-input w-full sm:w-64 rounded-lg px-3 py-2.5 text-sm"
              />

              <select
                v-model="statusFilter"
                @change="currentPage = 1; fetchGames()"
                class="admin-input rounded-lg px-3 py-2.5 text-sm"
              >
              <option value="">{{ t('adminOrders.allStatuses') }}</option>
              <option value="published">{{ t('adminGames.published') }}</option>
              <option value="draft">{{ t('adminGames.draft') }}</option>
              <option value="archived">{{ t('adminGames.archived') }}</option>
              </select>

              <button
                @click="currentPage = 1; fetchGames()"
                class="px-4 py-2 rounded-sm border-2 border-[#121212] shadow-[3px_3px_0_#121212] bg-[#E60012] hover:bg-[#C90010] text-white text-sm font-bold"
              >
              {{ t('catalog.search') }}
              </button>
            </div>
          </div>

          <div class="overflow-x-auto">
            <table class="w-full text-left min-w-[850px]">
              <thead class="bg-slate-900/70 text-[11px] uppercase tracking-wider text-slate-400">
                <tr>
                <th class="px-5 py-4">{{ t('wishlist.gameFallback') }}</th>
                <th class="px-5 py-4">{{ t('gameDetail.developer') }}</th>
                <th class="px-5 py-4">{{ t('genres.genre') }}</th>
                <th class="px-5 py-4">{{ t('adminGames.price') }}</th>
                <th class="px-5 py-4">{{ t('gameCheckout.status') }}</th>
                <th class="px-5 py-4 text-right">{{ t('common.action') }}</th>
                </tr>
              </thead>

              <tbody class="divide-y divide-slate-700/70">
                <tr v-for="game in games" :key="game.id" class="hover:bg-slate-700/30 transition">
                  <td class="px-5 py-4">
                    <div class="flex items-center gap-3 min-w-[240px]">
                      <img
                        v-if="game.cover_image_url"
                        :src="game.cover_image_url"
                        :alt="game.name"
                        class="w-12 h-16 object-cover rounded"
                      />
                      <div v-else class="w-12 h-16 rounded bg-slate-700 flex items-center justify-center text-slate-500 text-xs">
                        {{ t('adminGames.noCover') }}
                      </div>
                      <div class="min-w-0">
                        <p class="font-bold text-sm text-white truncate">{{ game.name }}</p>
                        <p class="text-[11px] text-[#777777] mt-1">ID #{{ game.id }}</p>
                        <span v-if="game.is_featured" class="inline-block mt-1 text-[10px] text-amber-300">★ {{ t('slides.featured') }}</span>
                      </div>
                    </div>
                  </td>

                  <td class="px-5 py-4 text-sm text-slate-300">{{ game.developer || '-' }}</td>

                  <td class="px-5 py-4">
                    <div class="flex flex-wrap gap-1 max-w-[180px]">
                      <span
                        v-for="genre in (game.genres || []).slice(0, 3)"
                        :key="genre.id"
                        class="px-2 py-1 rounded bg-slate-700 text-[10px] text-sky-300"
                      >
                        {{ genre.name }}
                      </span>
                      <span v-if="!game.genres?.length" class="text-xs text-slate-500">-</span>
                    </div>
                  </td>

                  <td class="px-5 py-4 whitespace-nowrap">
                  <span v-if="game.is_free" class="text-emerald-400 text-sm font-bold">{{ t('free') }}</span>
                    <div v-else>
                      <div v-if="game.discount_price > 0 && game.price > game.discount_price" class="flex items-center gap-2">
                        <span class="inline-flex items-center justify-center bg-[#DC143C] text-white text-xs font-extrabold px-2 py-1 rounded-sm">
                          -{{ Math.round(((game.price - game.discount_price) / game.price) * 100) }}%
                        </span>
                        <p class="text-sm font-bold text-emerald-400">
                          {{ formatRupiah(game.discount_price) }}
                        </p>
                      </div>
                      <p v-else-if="!(game.discount_price > 0 && game.price > game.discount_price)" class="text-sm text-white font-semibold">
                        {{ formatRupiah(game.price) }}
                      </p>
                      <p v-if="game.discount_price > 0 && game.price > game.discount_price" class="text-xs text-slate-500 line-through">
                        {{ formatRupiah(game.price) }}
                      </p>
                    </div>
                  </td>

                  <td class="px-5 py-4">
                    <span :class="statusClass(game.status)" class="px-2.5 py-1 rounded-full text-[10px] font-bold uppercase">
                    {{ publicationLabel(game.status) }}
                    </span>
                  </td>

                  <td class="px-5 py-4 text-right whitespace-nowrap">
                    <button
                      @click="openEditModal(game)"
                      class="px-3 py-1.5 rounded bg-sky-500/15 text-sky-300 hover:bg-sky-500/30 text-xs font-bold"
                    >
                      {{ t('genres.edit') }}
                    </button>
                    <button
                      v-if="game.status !== 'published'"
                      @click="deleteGame(game)"
                      class="ml-2 px-3 py-1.5 rounded bg-rose-500/10 text-rose-300 hover:bg-rose-500/20 text-xs font-bold"
                    >
                      {{ t('genres.delete') }}
                    </button>
                  </td>
                </tr>

                <tr v-if="!loading && games.length === 0">
                  <td colspan="6" class="px-5 py-16 text-center text-slate-500 text-sm">
                  {{ t('library.noGamesFound') }}
                  </td>
                </tr>

                <tr v-if="loading">
                  <td colspan="6" class="px-5 py-16 text-center text-sky-300 text-sm">
                  {{ t('adminGames.loading') }}
                  </td>
                </tr>
              </tbody>
            </table>
          </div>

          <div class="p-4 border-t border-[#D0D0D0] flex items-center justify-between gap-3">
            <p class="text-xs text-slate-400">
              {{ t('adminGames.page').replace('{page}', String(pagination.page)).replace('{total}', String(Math.max(pagination.total_pages, 1))) }}
              <span class="text-slate-600">·</span>
              {{ pagination.total }} {{ (pagination.total === 1 ? t('wishlist.gameFallback') : t('admin.games')).toLowerCase() }}
            </p>
            <div class="flex gap-2">
              <button
                @click="changePage(-1)"
                :disabled="currentPage <= 1 || loading"
                class="px-3 py-2 rounded bg-slate-700 text-slate-200 text-xs disabled:opacity-30"
              >
                {{ t('adminGames.previous') }}
              </button>
              <button
                @click="changePage(1)"
                :disabled="currentPage >= pagination.total_pages || loading"
                class="px-3 py-2 rounded bg-sky-600 hover:bg-sky-500 text-white text-xs disabled:opacity-30"
              >
                {{ t('adminGames.next') }}
              </button>
            </div>
          </div>
        </section>
      </main>
    </div>

    <div
      v-if="modalOpen"
      class="fixed inset-0 z-50 bg-black/75 backdrop-blur-sm flex items-center justify-center p-3 md:p-6"
      @click.self="modalOpen = false"
    >
      <section class="admin-modal w-full max-w-4xl max-h-[94vh] overflow-y-auto rounded-sm shadow-2xl">
        <div class="sticky top-0 z-10 bg-[#F5F4EE] border-b border-[#121212] px-6 py-5 flex items-center justify-between">
          <div>
            <p class="text-[10px] uppercase tracking-[0.2em] text-[#E60012] font-extrabold">{{ t('genres.catalog') }}</p>
            <h2 class="text-[20px] font-normal text-[#121212] mt-1">{{ isEdit ? t('adminGames.edit') : t('adminGames.new') }}</h2>
          </div>
          <button @click="modalOpen = false" class="text-[#666666] hover:text-[#E60012] text-2xl">×</button>
        </div>

        <form @submit.prevent="saveGame" class="p-6 space-y-6">
          <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div>
              <label class="admin-label">{{ t('adminGames.name') }} *</label>
              <input v-model="formData.name" required maxlength="200" class="admin-input w-full rounded-lg px-3 py-2.5 text-sm" :placeholder="t('adminGames.name')" />
            </div>
            <div>
              <label class="admin-label">{{ t('genres.slug') }}</label>
              <input v-model="formData.slug" class="admin-input w-full rounded-lg px-3 py-2.5 text-sm" :placeholder="t('adminGames.slugHint')" />
            </div>
            <div>
              <label class="admin-label">{{ t('gameDetail.developer') }}</label>
              <input v-model="formData.developer" class="admin-input w-full rounded-lg px-3 py-2.5 text-sm" :placeholder="t('adminGames.developerName')" />
            </div>
            <div>
              <label class="admin-label">{{ t('gameDetail.publisher') }}</label>
              <input v-model="formData.publisher" class="admin-input w-full rounded-lg px-3 py-2.5 text-sm" :placeholder="t('adminGames.publisherName')" />
            </div>
            <div>
              <label class="admin-label">{{ t('releaseDate') }}</label>
              <input v-model="formData.release_date" type="date" class="admin-input w-full rounded-lg px-3 py-2.5 text-sm" />
            </div>
            <div>
              <label class="admin-label">{{ t('adminGames.status') }}</label>
              <select v-model="formData.status" class="admin-input w-full rounded-lg px-3 py-2.5 text-sm">
                <option value="draft">{{ t('adminGames.draft') }}</option>
                <option value="published">{{ t('adminGames.published') }}</option>
                <option value="archived">{{ t('adminGames.archived') }}</option>
              </select>
            </div>
          </div>

          <div>
            <label class="admin-label">{{ t('adminGames.short') }}</label>
            <textarea v-model="formData.short_description" rows="2" maxlength="500" class="admin-input w-full rounded-lg px-3 py-2.5 text-sm" :placeholder="t('adminGames.shortHint')"></textarea>
          </div>

          <div>
            <label class="admin-label">{{ t('adminGames.full') }}</label>
            <textarea v-model="formData.description" rows="5" class="admin-input w-full rounded-lg px-3 py-2.5 text-sm" :placeholder="t('adminGames.fullHint')"></textarea>
          </div>

          <div class="border-t border-[#D0D0D0] pt-5">
            <h3 class="text-sm font-bold text-white mb-4">{{ t('adminGames.pricing') }}</h3>
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <div>
                <label class="admin-label">{{ t('adminGames.regular') }}</label>
                <input v-model.number="formData.price" type="number" min="0" :disabled="formData.is_free" class="admin-input w-full rounded-lg px-3 py-2.5 text-sm disabled:opacity-40" />
              </div>
              <div>
                <label class="admin-label">{{ t('adminGames.discount') }}</label>
                <input v-model.number="formData.discount_price" type="number" min="0" :disabled="formData.is_free" class="admin-input w-full rounded-lg px-3 py-2.5 text-sm disabled:opacity-40" />
              </div>
            </div>
            <div class="flex flex-wrap gap-6 mt-4">
              <label class="flex items-center gap-2 text-sm text-slate-300">
                <input v-model="formData.is_free" type="checkbox" @change="setFreePrice" class="accent-sky-500" />
                {{ t('freeToPlay') }}
              </label>
              <label class="flex items-center gap-2 text-sm text-slate-300">
                <input v-model="formData.is_featured" type="checkbox" class="accent-sky-500" />
                {{ t('featuredGame') }}
              </label>
            </div>
          </div>

          <div class="border-t border-[#D0D0D0] pt-5">
            <h3 class="text-sm font-bold text-white mb-4">{{ t('adminGames.artwork') }}</h3>
            <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
              <div>
                <label class="admin-label">{{ t('adminGames.cover') }}</label>
                <input v-model="formData.cover_image_url" type="url" class="admin-input w-full rounded-lg px-3 py-2.5 text-sm" placeholder="https://..." />
                <img v-if="formData.cover_image_url" :src="formData.cover_image_url" class="mt-3 w-24 h-32 object-cover rounded border border-slate-600" />
              </div>
              <div>
                <label class="admin-label">{{ t('adminGames.header') }}</label>
                <input v-model="formData.header_image_url" type="url" class="admin-input w-full rounded-lg px-3 py-2.5 text-sm" placeholder="https://..." />
                <img v-if="formData.header_image_url" :src="formData.header_image_url" class="mt-3 w-full max-w-xs h-32 object-cover rounded border border-slate-600" />
              </div>
            </div>
          </div>

          <div class="border-t border-[#D0D0D0] pt-5">
            <h3 class="text-sm font-bold text-white mb-4">{{ t('gameDetail.platform') }}</h3>
            <div class="flex flex-wrap gap-x-6 gap-y-3">
              <label v-for="platform in platformOptions" :key="platform.value" class="flex items-center gap-2 text-sm text-slate-300">
                <input v-model="formData.platforms" type="checkbox" :value="platform.value" class="accent-sky-500" />
                {{ platform.label }}
              </label>
            </div>
          </div>

          <div class="border-t border-[#D0D0D0] pt-5">
            <h3 class="text-sm font-bold text-white mb-4">{{ t('genres.genre') }}</h3>
            <div v-if="genres.length" class="grid grid-cols-2 sm:grid-cols-3 gap-3">
              <label v-for="genre in genres" :key="genre.id" class="flex items-center gap-2 text-sm text-slate-300">
                <input v-model="formData.genre_ids" type="checkbox" :value="genre.id" class="accent-sky-500" />
                {{ genre.name }}
              </label>
            </div>
            <p v-else class="text-xs text-slate-500">{{ t('genres.empty') }}</p>
          </div>

          <div class="border-t border-[#D0D0D0] pt-5">
            <h3 class="text-sm font-bold text-white mb-4">{{ t('productDetail.tags').replace(/:$/, '') }}</h3>
            <div v-if="tags.length" class="grid grid-cols-2 sm:grid-cols-3 gap-3">
              <label v-for="tag in tags" :key="tag.id" class="flex items-center gap-2 text-sm text-slate-300">
                <input v-model="formData.tag_ids" type="checkbox" :value="tag.id" class="accent-sky-500" />
                {{ tag.name }}
              </label>
            </div>
            <p v-else class="text-xs text-slate-500">{{ t('noTags') }}</p>
          </div>

          <div class="pt-5 border-t border-[#D0D0D0] flex flex-wrap justify-end gap-3">
            <button type="button" @click="modalOpen = false" class="px-5 py-2.5 rounded-lg bg-slate-700 hover:bg-slate-600 text-slate-200 text-sm font-semibold">
              {{ t('profile.cancel') }}
            </button>
            <button type="submit" :disabled="saving" class="px-6 py-2.5 rounded-lg bg-[#E60012] hover:bg-[#C90010] text-white text-sm font-bold disabled:opacity-50">
              {{ saving ? t('common.saving') : (isEdit ? t('genres.save') : t('adminGames.create')) }}
            </button>
          </div>
        </form>
      </section>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useAuthStore } from '~/stores/auth'
import { useFormat } from '~/composables/useFormat'

const authStore = useAuthStore()
const { apiFetch } = useApi()
const { formatRupiah } = useFormat()
const toast = useToast()
const { t } = useLanguage()

const publicationLabel = (status: string) => {
  switch (status) {
    case 'published': return t('adminGames.published')
    case 'draft': return t('adminGames.draft')
    case 'archived': return t('adminGames.archived')
    default: return status
  }
}

const games = ref<any[]>([])
const genres = ref<any[]>([])
const tags = ref<any[]>([])
const searchQuery = ref('')
const statusFilter = ref('')
const currentPage = ref(1)
const pageSize = 20
const loading = ref(false)
const saving = ref(false)

const pagination = ref({
  page: 1,
  limit: pageSize,
  total: 0,
  total_pages: 0
})

const statusCounts = computed(() => ({
  published: games.value.filter(game => game.status === 'published').length,
  draft: games.value.filter(game => game.status === 'draft').length
}))

const modalOpen = ref(false)
const isEdit = ref(false)
const editId = ref<number | null>(null)

const platformOptions = [
  { value: 'windows', label: 'Windows' },
  { value: 'mac', label: 'macOS' },
  { value: 'linux', label: 'Linux' },
  { value: 'vr', label: 'VR' }
]

const emptyForm = () => ({
  name: '',
  slug: '',
  short_description: '',
  description: '',
  developer: '',
  publisher: '',
  release_date: '',
  price: 0,
  discount_price: 0,
  currency: 'IDR',
  is_free: false,
  status: 'draft',
  is_featured: false,
  cover_image_url: '',
  header_image_url: '',
  platforms: ['windows'],
  genre_ids: [] as number[],
  tag_ids: [] as number[]
})

const formData = ref<any>(emptyForm())

const statusClass = (status: string) => {
  switch (status) {
    case 'published': return 'bg-emerald-500/15 text-emerald-400'
    case 'draft': return 'bg-amber-500/15 text-amber-300'
    case 'archived': return 'bg-slate-600/50 text-slate-300'
    default: return 'bg-slate-700 text-slate-300'
  }
}

const fetchGames = async () => {
  loading.value = true
  try {
    const params = new URLSearchParams()
    params.set('page', String(currentPage.value))
    params.set('limit', String(pageSize))
    if (searchQuery.value.trim()) params.set('q', searchQuery.value.trim())
    if (statusFilter.value) params.set('status', statusFilter.value)

    const res: any = await apiFetch(`/admin/games?${params.toString()}`)
    games.value = res.data || []
    pagination.value = res.pagination || {
      page: currentPage.value,
      limit: pageSize,
      total: games.value.length,
      total_pages: 1
    }
  } catch (err: any) {
    toast.error(err.data?.error || t('catalog.failedToLoad'), t('common.error'))
  } finally {
    loading.value = false
  }
}

const fetchGenres = async () => {
  try {
    const res: any = await apiFetch('/admin/genres')
    genres.value = res.data || []
  } catch (err) {
    console.error('Error genres:', err)
  }
}

const fetchTags = async () => {
  try {
    const res: any = await apiFetch('/admin/tags')
    tags.value = res.data || []
  } catch (err) {
    console.error('Error tags:', err)
  }
}

const changePage = async (direction: number) => {
  const nextPage = currentPage.value + direction
  if (nextPage < 1 || nextPage > pagination.value.total_pages) return
  currentPage.value = nextPage
  await fetchGames()
}

const setFreePrice = () => {
  if (formData.value.is_free) {
    formData.value.price = 0
    formData.value.discount_price = 0
  }
}

const openCreateModal = () => {
  isEdit.value = false
  editId.value = null
  formData.value = emptyForm()
  modalOpen.value = true
}

const openEditModal = async (game: any) => {
  try {
    const res: any = await apiFetch(`/admin/games/${game.id}`)
    const data = res.data || game

    isEdit.value = true
    editId.value = data.id
    formData.value = {
      name: data.name || '',
      slug: data.slug || '',
      short_description: data.short_description || '',
      description: data.description || '',
      developer: data.developer || '',
      publisher: data.publisher || '',
      release_date: data.release_date ? String(data.release_date).slice(0, 10) : '',
      price: Number(data.price || 0),
      discount_price: Number(data.discount_price || 0),
      currency: data.currency || 'IDR',
      is_free: Boolean(data.is_free),
      status: data.status || 'draft',
      is_featured: Boolean(data.is_featured),
      cover_image_url: data.cover_image_url || '',
      header_image_url: data.header_image_url || '',
      platforms: data.platforms || [],
      genre_ids: (data.genres || []).map((genre: any) => genre.id),
      tag_ids: (data.tags || []).map((tag: any) => tag.id)
    }
    modalOpen.value = true
  } catch (err: any) {
    toast.error(err.data?.error || t('adminGames.detailError'), t('common.error'))
  }
}

const saveGame = async () => {
  if (!formData.value.name.trim()) {
    toast.error(t('adminGames.nameRequired'), t('adminGames.validation'))
    return
  }

  if (!formData.value.is_free && Number(formData.value.discount_price) > Number(formData.value.price)) {
    toast.error(t('adminGames.discountError'), t('adminGames.validation'))
    return
  }

  if (formData.value.status === 'published' && !formData.value.cover_image_url.trim()) {
    toast.error(t('adminGames.coverRequired'), t('adminGames.validation'))
    return
  }

  saving.value = true
  try {
    const payload = {
      ...formData.value,
      release_date: formData.value.release_date || null,
      price: formData.value.is_free ? 0 : Number(formData.value.price),
      discount_price: formData.value.is_free ? 0 : Number(formData.value.discount_price),
      platforms: formData.value.platforms || [],
      genre_ids: formData.value.genre_ids || [],
      tag_ids: formData.value.tag_ids || []
    }

    if (isEdit.value && editId.value) {
      await apiFetch(`/admin/games/${editId.value}`, {
        method: 'PUT',
        body: payload
      })
      toast.success(t('adminGames.updated'), t('dashboard.games'))
    } else {
      await apiFetch('/admin/games', {
        method: 'POST',
        body: payload
      })
      toast.success(t('adminGames.created'), t('dashboard.games'))
    }

    modalOpen.value = false
    await fetchGames()
  } catch (err: any) {
    toast.error(err.data?.error || t('adminGames.saveError'), t('common.error'))
  } finally {
    saving.value = false
  }
}

const deleteGame = async (game: any) => {
  if (game.status === 'published') {
    toast.error(t('adminGames.archiveFirst'), t('adminGames.cannotDelete'))
    return
  }

  if (!confirm(t('adminGames.confirmDelete').replace('{name}', () => game.name))) return

  try {
    await apiFetch(`/admin/games/${game.id}`, { method: 'DELETE' })
    toast.success(t('adminGames.deleted'), t('dashboard.games'))
    await fetchGames()
  } catch (err: any) {
    toast.error(err.data?.error || t('adminGames.deleteError'), t('common.error'))
  }
}

onMounted(() => {
  if (!authStore.isAuthenticated || !authStore.isAdmin) {
    navigateTo('/admin/login')
    return
  }

  fetchGames()
  fetchGenres()
  fetchTags()
})
</script>

<style scoped>
.admin-games {
  background: #F5F4EE;
  color: #121212;
  min-height: 100vh;
}

.admin-topbar {
  min-height: 100px;
  padding: 22px 36px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 24px;
  background: #FFFFFF;
  border-bottom: 4px solid #121212;
  box-shadow: 0 5px 0 #DC143C;
}

.admin-topbar h1 {
  margin-top: 5px;
  color: #121212;
  font-family: Impact, "Arial Black", sans-serif;
  font-size: 23px;
  font-weight: normal;
}

.admin-topbar p {
  margin-top: 3px;
  color: #666666;
  font-size: 12px;
}

.admin-panel,
.admin-stat,
.admin-modal {
  background: #FFFFFF;
  border: 1px solid #121212;
  border-radius: 2px;
}

.admin-stat {
  background-color: #FFFFFF;
  background-image: radial-gradient(#D8D8D8 0.7px, transparent 0.7px);
  background-size: 7px 7px;
  border-top: 3px solid #121212;
}

.admin-input {
  background: #FFFFFF;
  color: #121212;
  border: 1px solid #121212;
  border-radius: 2px;
  outline: none;
}

.admin-input:focus {
  border-color: #E60012;
  box-shadow: inset 0 0 0 1px #E60012;
}

.admin-input:disabled {
  background: #E8E6DE;
  color: #777777;
}

.admin-input option {
  background: #FFFFFF;
  color: #121212;
}

.admin-label {
  display: block;
  color: #121212;
  font-size: 12px;
  font-weight: 700;
  margin-bottom: 7px;
}

.admin-games .text-sky-400,
.admin-games .text-sky-300,
.admin-games .text-sky-200 {
  color: #E60012 !important;
}

.admin-games .text-emerald-400,
.admin-games .text-emerald-300 {
  color: #121212 !important;
}

.admin-games .text-amber-400,
.admin-games .text-amber-300 {
  color: #9A7010 !important;
}

.admin-games .text-slate-400,
.admin-games .text-slate-500,
.admin-games .text-slate-600 {
  color: #666666 !important;
}

.admin-games .text-slate-200,
.admin-games .text-slate-300 {
  color: #333333 !important;
}

.admin-games .text-white {
  color: #121212 !important;
}

.admin-games .bg-sky-500,
.admin-games .bg-sky-600 {
  background: #E60012 !important;
  color: #FFFFFF !important;
  border: 1px solid #121212;
}

.admin-games .bg-sky-500\/15,
.admin-games .bg-sky-500\/10 {
  background: #F5DADB !important;
  color: #E60012 !important;
}

.admin-games .bg-rose-500\/10 {
  background: #F5DADB !important;
  color: #E60012 !important;
}

.admin-games .bg-emerald-500\/15 {
  background: #E8E6DE !important;
  color: #121212 !important;
}

.admin-games .bg-amber-500\/15 {
  background: #F8EDC9 !important;
  color: #755500 !important;
}

.admin-games .bg-slate-900\/70,
.admin-games .bg-slate-900 {
  background: #F5F4EE !important;
  color: #FFFFFF !important;
}

.admin-games .bg-slate-700,
.admin-games .bg-slate-600 {
  background: #E8E6DE !important;
  color: #121212 !important;
}

.admin-games .bg-slate-700\/30 {
  background: transparent;
}

.admin-games button {
  border-radius: 2px;
  transition: transform 0.18s ease, box-shadow 0.18s ease, background-color 0.2s ease, color 0.2s ease;
}

.admin-games button:hover:not(:disabled) {
  filter: brightness(0.98);
  transform: translateY(-3px);
  box-shadow: 3px 4px 0 #121212;
}

.admin-games button:active:not(:disabled) {
  animation: game-button-impact 0.22s ease;
}

.admin-games button:disabled {
  cursor: not-allowed;
}

.admin-games thead {
  background: #121212 !important;
  color: #FFFFFF !important;
}

.admin-games thead th {
  color: #FFFFFF !important;
  border-color: #121212;
}

.admin-games tbody {
  color: #121212;
}

.admin-games tbody tr {
  border-color: #D8D8D8;
}

.admin-games tbody tr:hover {
  position: relative;
  z-index: 1;
  transform: translateY(-2px);
  background-color: #F5F4EE !important;
  background-image: radial-gradient(#D0D0D0 0.65px, transparent 0.65px);
  background-size: 5px 5px;
  box-shadow: 0 3px 0 #121212;
}

.admin-games .admin-modal {
  background: #F5F4EE;
}

.admin-games .admin-modal > div:first-child {
  background: #F5F4EE !important;
  border-color: #121212;
}

.admin-games .admin-modal > div:first-child .text-white,
.admin-games .admin-modal > div:first-child .text-sky-400 {
  color: #121212 !important;
}

.admin-games .admin-modal form {
  background: #F5F4EE;
}

.admin-games .admin-modal form > div[class*="border-t"] {
  border-color: #D8D8D8;
}

.admin-games input[type="checkbox"] {
  accent-color: #E60012;
}

.admin-games img {
  border: 1px solid #121212;
  border-radius: 2px;
}

.admin-games .border-[#D0D0D0],
.admin-games .border-slate-600,
.admin-games .divide-slate-700\/70 > :not([hidden]) ~ :not([hidden]) {
  border-color: #D8D8D8 !important;
}

.admin-games [class~="hover:bg-sky-400"]:hover,
.admin-games [class~="hover:bg-sky-500"]:hover,
.admin-games [class~="hover:bg-sky-500/30"]:hover {
  background-color: #C90010 !important;
  color: #FFFFFF !important;
}

.admin-games [class~="hover:bg-rose-500/20"]:hover {
  background-color: #F5DADB !important;
  color: #E60012 !important;
}

.admin-games [class~="hover:bg-slate-500"]:hover,
.admin-games [class~="hover:bg-slate-600"]:hover {
  background-color: #D8D8D8 !important;
  color: #121212 !important;
}
@keyframes game-button-impact {
  0%, 100% { transform: translateY(-3px) translateX(0); }
  25% { transform: translateY(-3px) translateX(-2px); }
  50% { transform: translateY(-3px) translateX(2px); }
  75% { transform: translateY(-3px) translateX(-1px); }
}

@media (max-width: 640px) {
  .admin-topbar {
    padding: 1rem;
  }

  .admin-games main {
    padding: 1rem;
  }
}
</style>
