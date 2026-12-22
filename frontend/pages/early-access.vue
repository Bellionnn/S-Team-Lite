<script setup lang="ts">
import type { ExploreGameListResponse, ExploreGenreListResponse } from '~/types/explore'

const api = useApi()
const route = useRoute()
const router = useRouter()
const copy = useExploreCopy()

const q = computed(() => String(route.query.q || ''))
const genre = computed(() => String(route.query.genre || ''))
const sort = computed(() => String(route.query.sort || 'release_date'))
const page = computed(() => Math.max(1, Number(route.query.page) || 1))
const searchInput = ref(q.value)

const { data: genresData } = await useAsyncData('early-access-genres', () => api.get<ExploreGenreListResponse>('/genres'))

const { data: list, pending, error, refresh } = await useAsyncData('early-access-games', () => {
  const params = new URLSearchParams({
    tag: 'early-access',
    limit: '12',
    page: String(page.value),
    sort: sort.value
  })
  if (q.value) params.set('q', q.value)
  if (genre.value) params.set('genre', genre.value)
  return api.get<ExploreGameListResponse>(`/games?${params.toString()}`)
}, { watch: [q, genre, sort, page] })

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
const onSearch = () => update('q', searchInput.value.trim())
const onSelect = (key: string, event: Event) => update(key, (event.target as HTMLSelectElement).value)
const changePage = (next: number) => update('page', String(next))
</script>

<template>
  <ExploreShell :title="copy.earlyAccess.title" :description="copy.earlyAccess.desc" :eyebrow="copy.earlyAccess.eyebrow">
    <template #aside>
      <ComicButton variant="cream" size="sm" to="/tags?tag=early-access">{{ copy.exploreRoutes.tags.title }}</ComicButton>
      <ComicButton variant="cream" size="sm" to="/demos">{{ copy.exploreRoutes.demos.title }}</ComicButton>
    </template>

    <div class="explore-toolbar">
      <label class="explore-field">
        <span>{{ copy.shared.search }}</span>
        <input v-model="searchInput" class="explore-input" type="search" :placeholder="copy.earlyAccess.searchPlaceholder" data-testid="early-access-search" @change="onSearch" @keyup.enter="onSearch" />
      </label>
      <label class="explore-field explore-field--narrow">
        <span>{{ copy.earlyAccess.genreLabel }}</span>
        <select class="explore-select" :value="genre" data-testid="early-access-genre" @change="onSelect('genre', $event)">
          <option value="">{{ copy.shared.all }}</option>
          <option v-for="item in genresData?.data || []" :key="item.id" :value="item.slug">{{ item.name }}</option>
        </select>
      </label>
      <label class="explore-field explore-field--narrow">
        <span>{{ copy.shared.sortBy }}</span>
        <select class="explore-select" :value="sort" data-testid="early-access-sort" @change="onSelect('sort', $event)">
          <option value="release_date">{{ copy.earlyAccess.sortRelease }}</option>
          <option value="rating">{{ copy.earlyAccess.sortRating }}</option>
          <option value="price_asc">{{ copy.earlyAccess.sortPriceAsc }}</option>
          <option value="name">{{ copy.earlyAccess.sortName }}</option>
        </select>
      </label>
    </div>

    <div class="explore-panel" style="margin-bottom: 0.9rem; border-left: 6px solid var(--gs-color-accent);">
      <p style="font-size:0.78rem; font-weight:700; line-height:1.5;">{{ copy.earlyAccess.note }}</p>
    </div>

    <div class="explore-summary-line">
      <span><strong>{{ pagination.total }}</strong> {{ copy.shared.results.replace('{count}', '').trim() }}</span>
    </div>

    <ExploreGameGrid :games="games" :loading="pending" :error="errorMessage" @retry="refresh()" />
    <ExplorePagination :page="pagination.page" :total-pages="pagination.total_pages" @change="changePage" />
  </ExploreShell>
</template>
