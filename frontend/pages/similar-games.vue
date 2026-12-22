<script setup lang="ts">
import type { ExploreGame, ExploreGameListResponse, ExplorePagination } from '~/types/explore'

interface SimilarResponse {
  data: ExploreGame[]
  base_game: ExploreGame
  pagination: ExplorePagination
}

const api = useApi()
const route = useRoute()
const router = useRouter()
const copy = useExploreCopy()

const slugQuery = computed(() => String(route.query.game || ''))
const sort = computed(() => String(route.query.sort || 'match'))
const page = computed(() => Math.max(1, Number(route.query.page) || 1))
const baseSearch = ref('')

const { data: baseList, pending: basePending, error: baseError } = await useAsyncData('similar-base-list', () => api.get<ExploreGameListResponse>('/games?limit=500&sort=rating'))

const baseGames = computed<ExploreGame[]>(() => baseList.value?.data || [])
const resolvedSlug = computed(() => slugQuery.value || baseGames.value[0]?.slug || '')
const selectedBase = computed(() => baseGames.value.find(game => game.slug === resolvedSlug.value) || null)
const filteredBaseGames = computed(() => {
  const term = baseSearch.value.trim().toLowerCase()
  if (!term) return baseGames.value
  return baseGames.value.filter(game =>
    game.name.toLowerCase().includes(term) || (game.developer || '').toLowerCase().includes(term)
  )
})

const { data: result, pending, error, refresh } = await useAsyncData('similar-results', () => {
  if (!resolvedSlug.value) {
    return Promise.resolve({ data: [], pagination: { page: 1, limit: 12, total: 0, total_pages: 0 } } as SimilarResponse)
  }
  const params = new URLSearchParams({
    game: resolvedSlug.value,
    sort: sort.value,
    page: String(page.value),
    limit: '12'
  })
  return api.get<SimilarResponse>(`/similar-games?${params.toString()}`)
}, { watch: [resolvedSlug, sort, page] })

const games = computed(() => result.value?.data || [])
const baseGame = computed(() => result.value?.base_game || selectedBase.value)
const pagination = computed(() => result.value?.pagination || { page: 1, limit: 12, total: 0, total_pages: 0 })
const errorMessage = computed(() => (error.value ? (error.value as any)?.data?.message || (error.value as Error).message || copy.value.shared.loadError : ''))

const update = (key: string, value: string) => {
  const query: Record<string, string | undefined> = { ...route.query as Record<string, string> }
  if (value) query[key] = value
  else delete query[key]
  if (key !== 'page') delete query.page
  router.replace({ query })
}
const selectBase = (event: Event) => {
  const value = (event.target as HTMLSelectElement).value
  router.replace({ query: { ...route.query, game: value, page: undefined } })
}
const onSort = (event: Event) => update('sort', (event.target as HTMLSelectElement).value)
const changePage = (next: number) => update('page', String(next))
</script>

<template>
  <ExploreShell :title="copy.similar.title" :description="copy.similar.desc" :eyebrow="copy.similar.eyebrow">
    <template #aside>
      <ComicButton variant="cream" size="sm" to="/games">{{ copy.exploreRoutes.games.title }}</ComicButton>
      <ComicButton variant="cream" size="sm" to="/tags">{{ copy.exploreRoutes.tags.title }}</ComicButton>
    </template>

    <div class="explore-toolbar">
      <label class="explore-field explore-field--narrow">
        <span>{{ copy.similar.baseLabel }}</span>
        <input v-model="baseSearch" class="explore-input" type="search" :placeholder="copy.similar.searchBase" data-testid="similar-base-search" />
      </label>
      <label class="explore-field">
        <span>{{ copy.similar.baseInfo }}</span>
        <select class="explore-select" :value="resolvedSlug" data-testid="similar-base-select" :disabled="basePending || !filteredBaseGames.length" @change="selectBase">
          <option v-if="!filteredBaseGames.length" value="">{{ copy.similar.noBase }}</option>
          <option v-for="game in filteredBaseGames" :key="game.id" :value="game.slug">{{ game.name }} — {{ game.developer || '-' }}</option>
        </select>
      </label>
      <label class="explore-field explore-field--narrow">
        <span>{{ copy.shared.sortBy }}</span>
        <select class="explore-select" :value="sort" data-testid="similar-sort" @change="onSort">
          <option value="match">{{ copy.similar.sortMatch }}</option>
          <option value="rating">{{ copy.similar.sortRating }}</option>
          <option value="release_date">{{ copy.similar.sortRelease }}</option>
          <option value="price_asc">{{ copy.similar.sortPriceAsc }}</option>
          <option value="price_desc">{{ copy.similar.sortPriceDesc }}</option>
          <option value="name">{{ copy.similar.sortName }}</option>
        </select>
      </label>
    </div>

    <div v-if="baseError" class="explore-panel explore-state explore-state--error" role="alert">
      <h3>{{ copy.shared.loadError }}</h3>
      <p>{{ (baseError as any)?.data?.message || (baseError as Error).message }}</p>
    </div>

    <div v-else-if="baseGame" class="explore-panel" style="margin-bottom: 1rem;" data-testid="similar-base-panel">
      <div style="display:flex; flex-wrap:wrap; gap:0.9rem; align-items:center;">
        <div v-if="baseGame.header_image_url || baseGame.cover_image_url" class="explore-cover-thumb" style="width:180px; flex:0 0 auto;">
          <img :src="baseGame.header_image_url || baseGame.cover_image_url" :alt="baseGame.name" />
        </div>
        <div style="min-width:200px; flex:1;">
          <span class="explore-eyebrow">{{ copy.similar.baseInfo }}</span>
          <h2 style="font-size:1.15rem; font-weight:900; margin-top:0.25rem;">{{ baseGame.name }}</h2>
          <p style="font-size:0.78rem; font-weight:600; color:var(--gs-color-text-muted); margin-top:0.25rem;">
            {{ baseGame.developer || '-' }} · {{ baseGame.publisher || '-' }}
          </p>
          <div class="explore-card-tags" style="margin-top:0.5rem;">
            <ComicBadge v-for="genre in baseGame.genres || []" :key="`g-${genre.id}`" variant="cream">{{ genre.name }}</ComicBadge>
            <ComicBadge v-for="tag in baseGame.tags || []" :key="`t-${tag.id}`" variant="primary">#{{ tag.name }}</ComicBadge>
          </div>
        </div>
        <ComicButton variant="primary" size="sm" :to="`/games/${baseGame.slug}`">{{ copy.shared.detail }}</ComicButton>
      </div>
    </div>

    <div class="explore-summary-line">
      <span>
        <strong>{{ pagination.total }}</strong>
        {{ copy.similar.similarTo.replace('{name}', baseGame?.name || '-').replace(/^[^ ]+ /, '') }}
      </span>
    </div>

    <ExploreGameGrid :games="games" :loading="pending" :error="errorMessage" :empty-title="copy.shared.emptyTitle" @retry="refresh()" />
    <ExplorePagination :page="pagination.page" :total-pages="pagination.total_pages" @change="changePage" />
  </ExploreShell>
</template>
