<script setup lang="ts">
import type { ExploreGameListResponse, ExploreGenreListResponse } from '~/types/explore'

const api = useApi()
const route = useRoute()
const router = useRouter()
const copy = useExploreCopy()

const status = computed(() => String(route.query.status || 'upcoming'))
const genre = computed(() => String(route.query.genre || ''))
const sort = computed(() => String(route.query.sort || (status.value === 'upcoming' ? 'release_date_asc' : 'release_date')))
const page = computed(() => Math.max(1, Number(route.query.page) || 1))

const { data: genresData } = await useAsyncData('releases-genres', () => api.get<ExploreGenreListResponse>('/genres'))

const { data: list, pending, error, refresh } = await useAsyncData('releases-games', () => {
  const params = new URLSearchParams({
    limit: '12',
    page: String(page.value),
    sort: sort.value
  })
  if (status.value === 'upcoming' || status.value === 'released') params.set('release_status', status.value)
  if (genre.value) params.set('genre', genre.value)
  return api.get<ExploreGameListResponse>(`/games?${params.toString()}`)
}, { watch: [status, genre, sort, page] })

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
const changePage = (next: number) => update('page', String(next))
</script>

<template>
  <ExploreShell :title="copy.releases.title" :description="copy.releases.desc" :eyebrow="copy.releases.eyebrow">
    <template #aside>
      <ComicButton variant="cream" size="sm" to="/new-releases">{{ copy.exploreRoutes.newReleases.title }}</ComicButton>
      <ComicButton variant="cream" size="sm" to="/early-access">{{ copy.exploreRoutes.earlyAccess.title }}</ComicButton>
    </template>

    <div class="explore-toolbar">
      <label class="explore-field explore-field--narrow">
        <span>{{ copy.releases.statusLabel }}</span>
        <select class="explore-select" :value="status" data-testid="release-status" @change="onSelect('status', $event)">
          <option value="all">{{ copy.releases.statusAll }}</option>
          <option value="upcoming">{{ copy.releases.statusUpcoming }}</option>
          <option value="released">{{ copy.releases.statusReleased }}</option>
        </select>
      </label>
      <label class="explore-field explore-field--narrow">
        <span>{{ copy.releases.genreLabel }}</span>
        <select class="explore-select" :value="genre" data-testid="release-genre" @change="onSelect('genre', $event)">
          <option value="">{{ copy.shared.all }}</option>
          <option v-for="item in genresData?.data || []" :key="item.id" :value="item.slug">{{ item.name }}</option>
        </select>
      </label>
      <label class="explore-field explore-field--narrow">
        <span>{{ copy.shared.sortBy }}</span>
        <select class="explore-select" :value="sort" data-testid="release-sort" @change="onSelect('sort', $event)">
          <option value="release_date_asc">{{ copy.releases.sortUpcoming }}</option>
          <option value="release_date">{{ copy.releases.sortNewest }}</option>
          <option value="rating">{{ copy.releases.sortRating }}</option>
          <option value="name">{{ copy.releases.sortName }}</option>
        </select>
      </label>
    </div>

    <div class="explore-summary-line">
      <span><strong>{{ pagination.total }}</strong> {{ copy.shared.results.replace('{count}', '').trim() }}</span>
    </div>

    <ExploreGameGrid :games="games" :loading="pending" :error="errorMessage" @retry="refresh()" />
    <ExplorePagination :page="pagination.page" :total-pages="pagination.total_pages" @change="changePage" />
  </ExploreShell>
</template>
