<script setup lang="ts">
import { ref } from 'vue'
import type { ExploreGameListResponse, ExploreStudio, ExploreStudioListResponse } from '~/types/explore'
import { useSlidingTabs } from '~/composables/useSlidingTabs'

const api = useApi()
const route = useRoute()
const router = useRouter()
const copy = useExploreCopy()
useTabKeyboard()

const role = computed(() => (String(route.query.role || 'developer') === 'publisher' ? 'publisher' : 'developer'))
const roleTabsEl = ref<HTMLElement | null>(null)
const { indicatorStyle: roleTabIndicatorStyle } = useSlidingTabs(roleTabsEl, role, 'underline')
const q = computed(() => String(route.query.q || ''))
const sort = computed(() => String(route.query.sort || 'games'))
const page = computed(() => Math.max(1, Number(route.query.page) || 1))
const studioQuery = computed(() => String(route.query.studio || ''))
const searchInput = ref(q.value)

const { data: studiosData, pending: studiosPending, error: studiosError, refresh: refreshStudios } = await useAsyncData('developers-studios', () => {
  const params = new URLSearchParams({
    role: role.value,
    min_games: '1',
    limit: '12',
    page: String(page.value),
    sort: sort.value
  })
  if (q.value) params.set('q', q.value)
  return api.get<ExploreStudioListResponse>(`/studios?${params.toString()}`)
}, { watch: [role, q, sort, page] })

const studios = computed<ExploreStudio[]>(() => studiosData.value?.data || [])
const pagination = computed(() => studiosData.value?.pagination || { page: 1, limit: 12, total: 0, total_pages: 0 })
const resolvedStudio = computed(() => studioQuery.value || studios.value[0]?.name || '')

const { data: gamesData, pending: gamesPending, error: gamesError, refresh: refreshGames } = await useAsyncData('developer-games', () => {
  if (!resolvedStudio.value) {
    return Promise.resolve({ data: [], pagination: { page: 1, limit: 8, total: 0, total_pages: 0 } } as ExploreGameListResponse)
  }
  const params = new URLSearchParams({
    limit: '8',
    sort: 'rating',
    page: '1'
  })
  params.set(role.value === 'publisher' ? 'publisher' : 'developer', resolvedStudio.value)
  return api.get<ExploreGameListResponse>(`/games?${params.toString()}`)
}, { watch: [resolvedStudio, role] })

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
const setRole = (next: string) => {
  const query: Record<string, string | undefined> = { ...route.query as Record<string, string> }
  if (next === 'developer') delete query.role
  else query.role = next
  delete query.studio
  delete query.page
  router.replace({ query })
}
const selectStudio = (name: string) => router.replace({ query: { ...route.query, studio: name, page: undefined } })
const onSearch = () => update('q', searchInput.value.trim())
const onSort = (event: Event) => update('sort', (event.target as HTMLSelectElement).value)
const changePage = (next: number) => update('page', String(next))
const allGamesLink = computed(() => {
  if (!resolvedStudio.value) return '/games'
  const params = new URLSearchParams({ [role.value]: resolvedStudio.value })
  return `/games?${params.toString()}`
})
</script>

<template>
  <ExploreShell :title="copy.developers.title" :description="copy.developers.desc" :eyebrow="copy.developers.eyebrow">
    <template #aside>
      <ComicButton variant="cream" size="sm" to="/franchises">{{ copy.exploreRoutes.franchises.title }}</ComicButton>
      <ComicButton variant="cream" size="sm" to="/games">{{ copy.exploreRoutes.games.title }}</ComicButton>
    </template>

    <div class="explore-toolbar">
      <div class="explore-field" style="flex-basis: 100%;">
        <span>{{ copy.exploreRoutes.developers.title }}</span>
        <div ref="roleTabsEl" class="explore-tabs" role="group" :aria-label="copy.exploreRoutes.developers.title">
          <span
            class="explore-tab-indicator"
            aria-hidden="true"
            :style="roleTabIndicatorStyle"
          />
          <button type="button" class="explore-tab" :class="{ 'is-active': role === 'developer' }" :aria-pressed="role === 'developer'" data-role="developer" @click="setRole('developer')">{{ copy.developers.roleDeveloper }}</button>
          <button type="button" class="explore-tab" :class="{ 'is-active': role === 'publisher' }" :aria-pressed="role === 'publisher'" data-role="publisher" @click="setRole('publisher')">{{ copy.developers.rolePublisher }}</button>
        </div>
      </div>
      <label class="explore-field">
        <span>{{ copy.shared.search }}</span>
        <input v-model="searchInput" class="explore-input" type="search" :placeholder="copy.developers.searchPlaceholder" data-testid="developer-search" @change="onSearch" @keyup.enter="onSearch" />
      </label>
      <label class="explore-field explore-field--narrow">
        <span>{{ copy.shared.sortBy }}</span>
        <select class="explore-select" :value="sort" data-testid="developer-sort" @change="onSort">
          <option value="games">{{ copy.developers.sortGames }}</option>
          <option value="name">{{ copy.developers.sortName }}</option>
          <option value="rating">{{ copy.developers.sortRating }}</option>
        </select>
      </label>
    </div>

    <div class="explore-summary-line">
      <span><strong>{{ pagination.total }}</strong> {{ copy.shared.results.replace('{count}', '').trim() }}</span>
    </div>

    <div v-if="studiosPending" class="explore-directory-grid" role="status" :aria-label="copy.shared.loading">
      <div v-for="n in 8" :key="n" class="explore-skeleton-card">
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
    <div v-else-if="studios.length" class="explore-directory-grid gs-stagger" data-testid="studio-directory">
      <button
        v-for="studio in studios"
        :key="studio.name"
        type="button"
        class="explore-directory-card"
        :class="{ 'is-active': resolvedStudio === studio.name }"
        :data-studio-name="studio.name"
        style="text-align:left; cursor:pointer;"
        @click="selectStudio(studio.name)"
      >
        <div v-if="studio.cover_image_url" class="explore-cover-thumb">
          <img :src="studio.cover_image_url" :alt="studio.name" loading="lazy" />
        </div>
        <span class="explore-directory-count">{{ copy.developers.gameCount.replace('{count}', String(studio.game_count)) }}</span>
        <h3>{{ studio.name }}</h3>
        <p>{{ copy.developers.avgRating.replace('{rating}', Number(studio.avg_rating || 0).toFixed(2)) }}</p>
      </button>
    </div>
    <div v-else class="explore-panel explore-state" data-testid="empty-state">
      <h3>{{ copy.shared.emptyTitle }}</h3>
      <p>{{ copy.shared.emptyHint }}</p>
      <ComicButton variant="cream" size="sm" type="button" @click="searchInput = ''; onSearch()">{{ copy.shared.reset }}</ComicButton>
    </div>
    <ExplorePagination :page="pagination.page" :total-pages="pagination.total_pages" @change="changePage" />

    <section v-if="resolvedStudio" class="explore-section" data-testid="studio-games-section">
      <div class="explore-section-heading">
        <div>
          <h2>{{ copy.developers.gamesBy.replace('{name}', resolvedStudio) }}</h2>
          <p>{{ role === 'publisher' ? copy.developers.rolePublisher : copy.developers.roleDeveloper }}</p>
        </div>
        <ComicButton variant="cream" size="sm" :to="allGamesLink">{{ copy.shared.viewAll }}</ComicButton>
      </div>
      <ExploreGameGrid :games="games" :loading="gamesPending" :error="gamesErrorText" @retry="refreshGames()" />
    </section>
  </ExploreShell>
</template>
