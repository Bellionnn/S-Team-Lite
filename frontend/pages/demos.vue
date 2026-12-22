<script setup lang="ts">
import type { ExploreGameListResponse } from '~/types/explore'

const api = useApi()
const route = useRoute()
const router = useRouter()
const copy = useExploreCopy()

const q = computed(() => String(route.query.q || ''))
const sort = computed(() => String(route.query.sort || 'release_date'))
const page = computed(() => Math.max(1, Number(route.query.page) || 1))
const searchInput = ref(q.value)

const { data: list, pending, error, refresh } = await useAsyncData('demos-list', () => {
  const params = new URLSearchParams({
    limit: '12',
    page: String(page.value),
    sort: sort.value
  })
  if (q.value) params.set('q', q.value)
  return api.get<ExploreGameListResponse>(`/demos?${params.toString()}`)
}, { watch: [q, sort, page] })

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
const onSort = (event: Event) => update('sort', (event.target as HTMLSelectElement).value)
const changePage = (next: number) => update('page', String(next))
</script>

<template>
  <ExploreShell :title="copy.demos.title" :description="copy.demos.desc" :eyebrow="copy.demos.eyebrow">
    <template #aside>
      <ComicButton variant="cream" size="sm" to="/games">{{ copy.exploreRoutes.games.title }}</ComicButton>
      <ComicButton variant="cream" size="sm" to="/explore">{{ copy.shared.backToExplore }}</ComicButton>
    </template>

    <div class="explore-toolbar">
      <label class="explore-field">
        <span>{{ copy.shared.search }}</span>
        <input v-model="searchInput" class="explore-input" type="search" :placeholder="copy.demos.searchPlaceholder" data-testid="demos-search" @change="onSearch" @keyup.enter="onSearch" />
      </label>
      <label class="explore-field explore-field--narrow">
        <span>{{ copy.shared.sortBy }}</span>
        <select class="explore-select" :value="sort" data-testid="demos-sort" @change="onSort">
          <option value="release_date">{{ copy.demos.sortRelease }}</option>
          <option value="name">{{ copy.demos.sortName }}</option>
        </select>
      </label>
    </div>

    <div class="explore-panel" style="margin-bottom: 0.9rem; border-left: 6px solid var(--gs-color-accent);">
      <p style="font-size:0.78rem; font-weight:700; line-height:1.5;">{{ copy.demos.howTo }}</p>
      <p style="margin-top:0.25rem; font-size:0.72rem; font-weight:600; color:var(--gs-color-text-muted);">{{ copy.demos.badgeNote }}</p>
    </div>

    <div class="explore-summary-line">
      <span><strong>{{ pagination.total }}</strong> {{ copy.shared.results.replace('{count}', '').trim() }}</span>
    </div>

    <ExploreGameGrid :games="games" :loading="pending" :error="errorMessage" @retry="refresh()" />
    <ExplorePagination :page="pagination.page" :total-pages="pagination.total_pages" @change="changePage" />
  </ExploreShell>
</template>
