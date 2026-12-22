<script setup lang="ts">
import type { ExploreGameListResponse, ExploreGenreListResponse } from '~/types/explore'

const api = useApi()
const route = useRoute()
const router = useRouter()
const copy = useExploreCopy()

const period = computed(() => String(route.query.period || '180'))
const genre = computed(() => String(route.query.genre || ''))
const q = computed(() => String(route.query.q || ''))
const sort = computed(() => String(route.query.sort || 'release_date'))
const page = computed(() => Math.max(1, Number(route.query.page) || 1))

const { data: genresData } = await useAsyncData('new-releases-genres', () => api.get<ExploreGenreListResponse>('/genres'))

const { data: list, pending, error, refresh } = await useAsyncData('new-releases-games', () => {
  const params = new URLSearchParams({
    limit: '12',
    page: String(page.value),
    sort: sort.value
  })
  if (period.value === 'all') params.set('release_status', 'released')
  else params.set('released_days', period.value)
  if (genre.value) params.set('genre', genre.value)
  if (q.value) params.set('q', q.value)
  return api.get<ExploreGameListResponse>(`/games?${params.toString()}`)
}, { watch: [period, genre, q, sort, page] })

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
const onSelect = (key: string, event: Event) => update(key, (event.target as HTMLSelectElement).value)
const onSearch = (value: string) => update('q', value.trim())
const changePage = (next: number) => update('page', String(next))
</script>

<template>
  <ExploreShell :title="copy.newReleases.title" :description="copy.newReleases.desc" :eyebrow="copy.newReleases.eyebrow">
    <template #aside>
      <ComicButton variant="cream" size="sm" to="/releases">{{ copy.exploreRoutes.releases.title }}</ComicButton>
      <ComicButton variant="cream" size="sm" to="/games">{{ copy.exploreRoutes.games.title }}</ComicButton>
    </template>

    <div class="explore-toolbar">
      <label class="explore-field explore-field--narrow">
        <span>{{ copy.newReleases.periodLabel }}</span>
        <select class="explore-select" :value="period" data-testid="period-select" @change="onSelect('period', $event)">
          <option value="30">{{ copy.newReleases.period30 }}</option>
          <option value="90">{{ copy.newReleases.period90 }}</option>
          <option value="180">{{ copy.newReleases.period180 }}</option>
          <option value="365">{{ copy.newReleases.period365 }}</option>
          <option value="all">{{ copy.newReleases.periodAll }}</option>
        </select>
      </label>
      <label class="explore-field explore-field--narrow">
        <span>{{ copy.newReleases.genreLabel }}</span>
        <select class="explore-select" :value="genre" @change="onSelect('genre', $event)">
          <option value="">{{ copy.shared.all }}</option>
          <option v-for="item in genresData?.data || []" :key="item.id" :value="item.slug">{{ item.name }}</option>
        </select>
      </label>
      <label class="explore-field explore-field--narrow">
        <span>{{ copy.shared.sortBy }}</span>
        <select class="explore-select" :value="sort" @change="onSelect('sort', $event)">
          <option value="release_date">{{ copy.releases.sortNewest }}</option>
          <option value="release_date_asc">{{ copy.releases.sortUpcoming }}</option>
          <option value="rating">{{ copy.releases.sortRating }}</option>
          <option value="name">{{ copy.releases.sortName }}</option>
        </select>
      </label>
      <label class="explore-field">
        <span>{{ copy.shared.search }}</span>
        <input
          class="explore-input"
          type="search"
          :value="q"
          :placeholder="copy.newReleases.searchPlaceholder"
          data-testid="new-releases-search"
          @change="onSearch(($event.target as HTMLInputElement).value)"
        />
      </label>
    </div>

    <div class="explore-summary-line">
      <span><strong>{{ pagination.total }}</strong> {{ copy.shared.results.replace('{count}', '').trim() }}</span>
    </div>

    <ExploreGameGrid :games="games" :loading="pending" :error="errorMessage" @retry="refresh()" />
    <ExplorePagination :page="pagination.page" :total-pages="pagination.total_pages" @change="changePage" />
  </ExploreShell>
</template>
