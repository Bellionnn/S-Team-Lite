<script setup lang="ts">
import type { ExploreGameListResponse, ExploreStudio, ExploreStudioListResponse } from '~/types/explore'

const api = useApi()
const route = useRoute()
const router = useRouter()
const copy = useExploreCopy()

const q = computed(() => String(route.query.q || ''))
const sort = computed(() => String(route.query.sort || 'games'))
const page = computed(() => Math.max(1, Number(route.query.page) || 1))
const collectionQuery = computed(() => String(route.query.collection || ''))
const searchInput = ref(q.value)

const { data: studiosData, pending: studiosPending, error: studiosError, refresh: refreshStudios } = await useAsyncData('franchises-collections', () => {
  const params = new URLSearchParams({
    role: 'developer',
    min_games: '2',
    limit: '12',
    page: String(page.value),
    sort: sort.value
  })
  if (q.value) params.set('q', q.value)
  return api.get<ExploreStudioListResponse>(`/studios?${params.toString()}`)
}, { watch: [q, sort, page] })

const collections = computed<ExploreStudio[]>(() => studiosData.value?.data || [])
const pagination = computed(() => studiosData.value?.pagination || { page: 1, limit: 12, total: 0, total_pages: 0 })
const resolvedCollection = computed(() => collectionQuery.value || collections.value[0]?.name || '')

const { data: gamesData, pending: gamesPending, error: gamesError, refresh: refreshGames } = await useAsyncData('franchise-games', () => {
  if (!resolvedCollection.value) {
    return Promise.resolve({ data: [], pagination: { page: 1, limit: 12, total: 0, total_pages: 0 } } as ExploreGameListResponse)
  }
  const params = new URLSearchParams({
    developer: resolvedCollection.value,
    limit: '12',
    page: '1',
    sort: 'release_date'
  })
  return api.get<ExploreGameListResponse>(`/games?${params.toString()}`)
}, { watch: [resolvedCollection] })

const games = computed(() => gamesData.value?.data || [])
const studiosErrorText = computed(() => (studiosError.value ? (studiosError.value as any)?.data?.message || (studiosError.value as Error).message || copy.value.shared.loadError : ''))
const gamesErrorText = computed(() => (gamesError.value ? (gamesError.value as any)?.data?.message || (gamesError.value as Error).message || copy.value.shared.loadError : ''))
const update = (key: string, value: string) => {
  const query: Record<string, string | undefined> = { ...route.query as Record<string, string> }
  if (value) query[key] = value
  else delete query[key]
  if (key !== 'page') delete query.page
  router.replace({ query })
}
const selectCollection = (name: string) => {
  router.replace({ query: { ...route.query, collection: name, page: undefined } })
}
const onSearch = () => update('q', searchInput.value.trim())
const onSort = (event: Event) => update('sort', (event.target as HTMLSelectElement).value)
const changePage = (next: number) => update('page', String(next))
const allGamesLink = computed(() => `/games?developer=${encodeURIComponent(resolvedCollection.value)}`)
</script>

<template>
  <ExploreShell :title="copy.franchises.title" :description="copy.franchises.desc" :eyebrow="copy.franchises.eyebrow">
    <template #aside>
      <ComicButton variant="cream" size="sm" to="/developers">{{ copy.exploreRoutes.developers.title }}</ComicButton>
      <ComicButton variant="cream" size="sm" to="/games">{{ copy.exploreRoutes.games.title }}</ComicButton>
    </template>

    <div class="explore-panel" style="margin-bottom: 1rem; border-left: 6px solid var(--gs-color-accent);">
      <p style="font-size:0.78rem; font-weight:700; line-height:1.5;">{{ copy.franchises.desc }}</p>
    </div>

    <div class="explore-toolbar">
      <label class="explore-field">
        <span>{{ copy.shared.search }}</span>
        <input v-model="searchInput" class="explore-input" type="search" :placeholder="copy.franchises.searchPlaceholder" data-testid="franchise-search" @change="onSearch" @keyup.enter="onSearch" />
      </label>
      <label class="explore-field explore-field--narrow">
        <span>{{ copy.shared.sortBy }}</span>
        <select class="explore-select" :value="sort" data-testid="franchise-sort" @change="onSort">
          <option value="games">{{ copy.franchises.sortGames }}</option>
          <option value="name">{{ copy.franchises.sortName }}</option>
          <option value="rating">{{ copy.franchises.sortRating }}</option>
        </select>
      </label>
    </div>

    <div class="explore-summary-line">
      <span><strong>{{ pagination.total }}</strong> {{ copy.shared.results.replace('{count}', '').trim() }} · {{ copy.franchises.minTwo }}</span>
    </div>

    <div v-if="studiosPending" class="explore-directory-grid" role="status" :aria-label="copy.shared.loading">
      <div v-for="n in 6" :key="n" class="explore-skeleton-card">
        <div class="explore-skeleton explore-skeleton--media" />
        <div class="explore-skeleton explore-skeleton--line" />
        <div class="explore-skeleton explore-skeleton--short" />
      </div>
    </div>
    <div v-else-if="studiosError" class="explore-panel explore-state explore-state--error" role="alert">
      <h3>{{ copy.shared.loadError }}</h3>
      <p>{{ studiosErrorText }}</p>
      <ComicButton variant="primary" size="sm" type="button" @click="refreshStudios()">{{ copy.shared.retry }}</ComicButton>
    </div>
    <div v-else-if="collections.length" class="explore-directory-grid" data-testid="franchise-directory">
      <button
        v-for="item in collections"
        :key="item.name"
        type="button"
        class="explore-directory-card"
        :class="{ 'is-active': resolvedCollection === item.name }"
        :data-collection-name="item.name"
        style="text-align:left; cursor:pointer;"
        @click="selectCollection(item.name)"
      >
        <div v-if="item.cover_image_url" class="explore-cover-thumb">
          <img :src="item.cover_image_url" :alt="item.name" loading="lazy" />
        </div>
        <span class="explore-directory-count">{{ copy.developers.gameCount.replace('{count}', String(item.game_count)) }}</span>
        <h3>{{ copy.franchises.collectionGames.replace('{name}', item.name) }}</h3>
        <p>{{ copy.developers.avgRating.replace('{rating}', Number(item.avg_rating || 0).toFixed(2)) }}</p>
      </button>
    </div>
    <div v-else class="explore-panel explore-state" data-testid="empty-state">
      <h3>{{ copy.shared.emptyTitle }}</h3>
      <p>{{ copy.shared.emptyHint }}</p>
      <ComicButton variant="cream" size="sm" type="button" @click="searchInput = ''; onSearch()">{{ copy.shared.reset }}</ComicButton>
    </div>
    <ExplorePagination :page="pagination.page" :total-pages="pagination.total_pages" @change="changePage" />

    <section v-if="resolvedCollection" class="explore-section" data-testid="franchise-games-section">
      <div class="explore-section-heading">
        <div>
          <h2>{{ copy.franchises.collectionGames.replace('{name}', resolvedCollection) }}</h2>
          <p>{{ copy.franchises.selectPrompt }}</p>
        </div>
        <ComicButton variant="cream" size="sm" :to="allGamesLink">{{ copy.shared.viewAll }}</ComicButton>
      </div>
      <ExploreGameGrid :games="games" :loading="gamesPending" :error="gamesErrorText" @retry="refreshGames()" />
    </section>
  </ExploreShell>
</template>
