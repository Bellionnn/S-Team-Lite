<script setup lang="ts">
import type { ExploreGameListResponse, ExploreGenre, ExploreGenreListResponse } from '~/types/explore'

const api = useApi()
const route = useRoute()
const router = useRouter()
const copy = useExploreCopy()

const selectedSlug = computed(() => String(route.query.genre || ''))
const sort = computed(() => String(route.query.sort || 'release_date'))
const q = computed(() => String(route.query.q || '').trim())
const page = computed(() => Math.max(1, Number(route.query.page) || 1))
const dirSort = computed(() => String(route.query.dir_sort || 'games'))
const dirQuery = ref(String(route.query.dir_q || ''))

const { data: genresData, pending: genresPending, error: genresError, refresh: refreshGenres } = await useAsyncData('genres-directory', () => api.get<ExploreGenreListResponse>('/genres'))

const allGenres = computed<ExploreGenre[]>(() => genresData.value?.data || [])
const selectedGenre = computed(() => allGenres.value.find(item => item.slug === selectedSlug.value) || null)

const directoryGenres = computed(() => {
  const term = dirQuery.value.trim().toLowerCase()
  const list = allGenres.value.filter(item => !term || item.name.toLowerCase().includes(term) || item.slug.toLowerCase().includes(term))
  return [...list].sort((a, b) => {
    if (dirSort.value === 'name') return a.name.localeCompare(b.name)
    const diff = (b.game_count || 0) - (a.game_count || 0)
    return diff !== 0 ? diff : a.name.localeCompare(b.name)
  })
})

const { data: list, pending, error, refresh } = await useAsyncData('genre-games', () => {
  if (!selectedSlug.value) {
    return Promise.resolve({ data: [], pagination: { page: 1, limit: 12, total: 0, total_pages: 0 } } as ExploreGameListResponse)
  }
  const params = new URLSearchParams({
    genre: selectedSlug.value,
    limit: '12',
    page: String(page.value),
    sort: sort.value
  })
  if (q.value) params.set('q', q.value)
  return api.get<ExploreGameListResponse>(`/games?${params.toString()}`)
}, { watch: [selectedSlug, sort, q, page] })

const games = computed(() => list.value?.data || [])
const pagination = computed(() => list.value?.pagination || { page: 1, limit: 12, total: 0, total_pages: 0 })
const errorMessage = computed(() => (error.value ? (error.value as any)?.data?.message || (error.value as Error).message || copy.value.shared.loadError : ''))

const update = (key: string, value: string) => {
  const query: Record<string, string | undefined> = { ...route.query as Record<string, string> }
  if (value) query[key] = value
  else delete query[key]
  if (key !== 'page') delete query.page
  router.replace({ query })
}
const clearGenre = () => {
  const query: Record<string, string | undefined> = { ...route.query as Record<string, string> }
  delete query.genre
  delete query.page
  delete query.q
  router.replace({ query })
}
const onSelect = (key: string, event: Event) => update(key, (event.target as HTMLSelectElement).value)
const onSearch = (value: string) => update('q', value.trim())
const onDirSort = (event: Event) => {
  const value = (event.target as HTMLSelectElement).value
  router.replace({ query: { ...route.query, dir_sort: value === 'games' ? undefined : value } })
}
const changePage = (next: number) => update('page', String(next))
</script>

<template>
  <ExploreShell :title="copy.genres.title" :description="copy.genres.desc" :eyebrow="copy.genres.eyebrow">
    <template #aside>
      <ComicButton variant="cream" size="sm" to="/categories">{{ copy.exploreRoutes.categories.title }}</ComicButton>
      <ComicButton variant="cream" size="sm" to="/tags">{{ copy.exploreRoutes.tags.title }}</ComicButton>
    </template>

    <section class="explore-section" style="margin-top: 0;">
      <div class="explore-section-heading">
        <div>
          <h2>{{ selectedGenre ? copy.genres.gamesIn.replace('{name}', selectedGenre.name) : copy.genres.directoryTitle }}</h2>
          <p>{{ selectedGenre ? selectedGenre.description || copy.genres.desc : copy.genres.desc }}</p>
        </div>
        <div class="explore-tabs">
          <ComicButton v-if="selectedGenre" variant="cream" size="sm" :to="`/games?genre=${selectedGenre.slug}`">{{ copy.shared.viewAll }} ({{ selectedGenre.game_count }})</ComicButton>
          <button v-if="selectedGenre" type="button" class="explore-tab" @click="clearGenre">{{ copy.shared.all }} {{ copy.shared.genre }}</button>
        </div>
      </div>

      <div v-if="genresPending" class="explore-panel" role="status">{{ copy.shared.loading }}</div>
      <div v-else-if="genresError" class="explore-panel explore-state explore-state--error" role="alert">
        <h3>{{ copy.shared.loadError }}</h3>
        <p>{{ (genresError as any)?.data?.message || (genresError as Error).message }}</p>
        <ComicButton variant="primary" size="sm" type="button" @click="refreshGenres()">{{ copy.shared.retry }}</ComicButton>
      </div>
      <template v-else>
        <div v-if="!selectedGenre" class="explore-toolbar">
          <label class="explore-field">
            <span>{{ copy.shared.search }}</span>
            <input v-model="dirQuery" class="explore-input" type="search" :placeholder="copy.genres.searchGenre" data-testid="genre-search" />
          </label>
          <label class="explore-field explore-field--narrow">
            <span>{{ copy.shared.sortBy }}</span>
            <select class="explore-select" :value="dirSort" @change="onDirSort">
              <option value="games">{{ copy.genres.sortGames }}</option>
              <option value="name">{{ copy.genres.sortName }}</option>
            </select>
          </label>
        </div>

        <div v-if="directoryGenres.length" class="explore-directory-grid" data-testid="genre-directory">
          <NuxtLink
            v-for="genre in directoryGenres"
            :key="genre.id"
            :to="`/genres?genre=${genre.slug}`"
            class="explore-directory-card"
            :class="{ 'is-active': selectedSlug === genre.slug }"
            :data-genre-slug="genre.slug"
          >
            <div v-if="genre.cover_image_url" class="explore-cover-thumb">
              <img :src="genre.cover_image_url" :alt="genre.name" loading="lazy" />
            </div>
            <span class="explore-directory-count">{{ genre.game_count || 0 }} {{ copy.shared.gameCount.replace('{count}', '').trim() }}</span>
            <h3>{{ genre.name }}</h3>
            <p>{{ genre.description || '-' }}</p>
          </NuxtLink>
        </div>
        <div v-else class="explore-panel explore-state" data-testid="empty-state">
          <h3>{{ copy.shared.emptyTitle }}</h3>
          <p>{{ copy.shared.emptyHint }}</p>
        </div>
      </template>
    </section>

    <section v-if="selectedGenre" class="explore-section">
      <div class="explore-toolbar">
        <label class="explore-field">
          <span>{{ copy.shared.search }}</span>
          <input class="explore-input" type="search" :value="q" :placeholder="copy.shared.searchPlaceholder" data-testid="genre-game-search" @change="onSearch(($event.target as HTMLInputElement).value)" />
        </label>
        <label class="explore-field explore-field--narrow">
          <span>{{ copy.shared.sortBy }}</span>
          <select class="explore-select" :value="sort" data-testid="genre-sort" @change="onSelect('sort', $event)">
            <option value="release_date">{{ copy.releases.sortNewest }}</option>
            <option value="rating">{{ copy.releases.sortRating }}</option>
            <option value="price_asc">{{ copy.earlyAccess.sortPriceAsc }}</option>
            <option value="price_desc">{{ copy.similar.sortPriceDesc }}</option>
            <option value="name">{{ copy.releases.sortName }}</option>
          </select>
        </label>
      </div>
      <div class="explore-summary-line">
        <span><strong>{{ pagination.total }}</strong> {{ copy.shared.results.replace('{count}', '').trim() }}</span>
      </div>
      <ExploreGameGrid :games="games" :loading="pending" :error="errorMessage" :empty-title="copy.shared.emptyTitle" @retry="refresh()" />
      <ExplorePagination :page="pagination.page" :total-pages="pagination.total_pages" @change="changePage" />
    </section>
  </ExploreShell>
</template>
