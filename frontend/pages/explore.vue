<script setup lang="ts">
import { ref } from 'vue'
import type { ExploreGame, ExploreGameListResponse, ExploreGenreListResponse, ExploreTagListResponse } from '~/types/explore'
import { useSlidingTabs } from '~/composables/useSlidingTabs'

const api = useApi()
const route = useRoute()
const router = useRouter()
const copy = useExploreCopy()
useTabKeyboard()

const collection = computed(() => String(route.query.collection || 'trending'))
const exploreTabsEl = ref<HTMLElement | null>(null)
const { indicatorStyle: collectionTabIndicatorStyle } = useSlidingTabs(exploreTabsEl, collection, 'underline')
const page = computed(() => Math.max(1, Number(route.query.page) || 1))

const collections = computed(() => [
  { key: 'trending', label: copy.value.explore.collectionTrending },
  { key: 'new', label: copy.value.explore.collectionNew },
  { key: 'upcoming', label: copy.value.explore.collectionUpcoming },
  { key: 'early-access', label: copy.value.explore.collectionEarlyAccess },
  { key: 'demos', label: copy.value.explore.collectionDemos },
  { key: 'sale', label: copy.value.explore.collectionSale }
])

const routePaths: Record<string, string> = {
  games: '/games',
  releases: '/releases',
  newReleases: '/new-releases',
  genres: '/genres',
  categories: '/categories',
  tags: '/tags',
  similar: '/similar-games',
  developers: '/developers',
  franchises: '/franchises',
  community: '/community',
  budget: '/budget-games',
  demos: '/demos',
  earlyAccess: '/early-access'
}

const { data: directories, pending: dirPending, error: dirError } = await useAsyncData('explore-directories', async () => {
  const [genres, tags] = await Promise.all([
    api.get<ExploreGenreListResponse>('/genres'),
    api.get<ExploreTagListResponse>('/tags')
  ])
  return { genres: genres.data || [], tags: tags.data || [] }
})

const { data: catalog, pending, error, refresh } = await useAsyncData('explore-catalog', async () => {
  if (collection.value === 'demos') {
    return await api.get<ExploreGameListResponse>('/demos?limit=8&sort=release_date')
  }
  const params = new URLSearchParams({ limit: '8', page: String(page.value) })
  switch (collection.value) {
    case 'new':
      params.set('release_status', 'released')
      params.set('sort', 'release_date')
      break
    case 'upcoming':
      params.set('release_status', 'upcoming')
      params.set('sort', 'release_date_asc')
      break
    case 'early-access':
      params.set('tag', 'early-access')
      params.set('sort', 'rating')
      break
    case 'sale':
      params.set('on_sale', 'true')
      params.set('sort', 'rating')
      break
    default:
      params.set('sort', 'rating')
  }
  return await api.get<ExploreGameListResponse>(`/games?${params.toString()}`)
}, { watch: [collection, page] })

const games = computed<ExploreGame[]>(() => catalog.value?.data || [])
const pagination = computed(() => catalog.value?.pagination || { page: 1, limit: 8, total: games.value.length, total_pages: 1 })
const routeCards = computed(() => Object.entries(copy.value.exploreRoutes).map(([key, value]) => {
  let count = ''
  if (key === 'genres' || key === 'categories') count = String(directories.value?.genres.length || 0)
  if (key === 'tags') count = String(directories.value?.tags.length || 0)
  return {
    key,
    title: value.title,
    desc: value.desc,
    to: routePaths[key] || '/explore',
    count
  }
}))
const errorMessage = computed(() => (error.value ? (error.value as any)?.data?.message || (error.value as Error).message || copy.value.shared.loadError : ''))

const setCollection = (key: string) => {
  router.replace({ query: { ...route.query, collection: key, page: undefined } })
}
const changePage = (next: number) => {
  router.replace({ query: { ...route.query, page: String(next) } })
}
</script>

<template>
  <ExploreShell :title="copy.explore.title" :description="copy.explore.desc" :eyebrow="copy.explore.eyebrow" :back-to="'/'" :back-label="copy.shared.home">
    <template #actions>
      <ComicButton variant="primary" size="sm" to="/games">{{ copy.exploreRoutes.games.title }}</ComicButton>
      <ComicButton variant="cream" size="sm" to="/similar-games">{{ copy.exploreRoutes.similar.title }}</ComicButton>
    </template>

    <section class="explore-section">
      <div class="explore-section-heading">
        <div>
          <h2>{{ copy.explore.hubTitle }}</h2>
          <p>{{ copy.explore.hubDesc }}</p>
        </div>
      </div>
      <div class="explore-directory-grid gs-stagger" data-testid="explore-route-cards">
        <NuxtLink v-for="item in routeCards" :key="item.key" :to="item.to" class="explore-directory-card" :data-route-card="item.key">
          <span v-if="item.count" class="explore-directory-count">{{ item.count }}</span>
          <h3>{{ item.title }}</h3>
          <p>{{ item.desc }}</p>
        </NuxtLink>
      </div>
    </section>

    <section class="explore-section">
      <div class="explore-section-heading">
        <div>
          <h2>{{ copy.explore.catalogTitle }}</h2>
          <p>{{ copy.explore.catalogDesc }}</p>
        </div>
      </div>

      <div class="explore-toolbar">
        <div class="explore-field" style="flex-basis: 100%;">
          <span>{{ copy.explore.collectionLabel }}</span>
          <div ref="exploreTabsEl" class="explore-tabs" role="group" :aria-label="copy.explore.collectionLabel">
            <span
              class="explore-tab-indicator"
              aria-hidden="true"
              :style="collectionTabIndicatorStyle"
            />
            <button
              v-for="item in collections"
              :key="item.key"
              type="button"
              class="explore-tab"
              :class="{ 'is-active': collection === item.key }"
              :aria-pressed="collection === item.key"
              :data-collection="item.key"
              @click="setCollection(item.key)"
            >
              {{ item.label }}
            </button>
          </div>
        </div>
      </div>

      <div class="explore-summary-line">
        <span>
          <strong>{{ pagination.total }}</strong> {{ copy.shared.results.replace('{count}', '').trim() }}
        </span>
      </div>

      <ExploreGameGrid
        :games="games"
        :loading="pending"
        :error="errorMessage"
        @retry="refresh()"
      />
      <ExplorePagination :page="pagination.page" :total-pages="pagination.total_pages" @change="changePage" />
    </section>

    <section class="explore-section">
      <div class="explore-section-heading">
        <div>
          <h2>{{ copy.genres.directoryTitle }}</h2>
          <p>{{ copy.genres.desc }}</p>
        </div>
        <ComicButton variant="cream" size="sm" to="/genres">{{ copy.shared.viewAll }}</ComicButton>
      </div>
      <div v-if="dirPending" class="explore-panel">{{ copy.shared.loading }}</div>
      <div v-else-if="dirError" class="explore-panel explore-state explore-state--error">{{ copy.shared.loadError }}</div>
      <div v-else class="explore-tabs">
        <NuxtLink
          v-for="genre in directories?.genres || []"
          :key="genre.id"
          :to="`/genres?genre=${genre.slug}`"
          class="explore-tab"
        >
          {{ genre.name }} ({{ genre.game_count || 0 }})
        </NuxtLink>
      </div>
    </section>
  </ExploreShell>
</template>
