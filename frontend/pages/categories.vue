<script setup lang="ts">
import type { ExploreGenre, ExploreGenreListResponse } from '~/types/explore'

const api = useApi()
const route = useRoute()
const router = useRouter()
const copy = useExploreCopy()

const search = ref(String(route.query.q || ''))
const sort = computed(() => String(route.query.sort || 'games'))

const { data: genresData, pending, error, refresh } = await useAsyncData('categories-genres', () => api.get<ExploreGenreListResponse>('/genres'))

const categories = computed<ExploreGenre[]>(() => {
  const term = search.value.trim().toLowerCase()
  const list = (genresData.value?.data || []).filter(item =>
    !term || item.name.toLowerCase().includes(term) || item.slug.toLowerCase().includes(term) || (item.description || '').toLowerCase().includes(term)
  )
  return [...list].sort((a, b) => {
    if (sort.value === 'name') return a.name.localeCompare(b.name)
    const diff = (b.game_count || 0) - (a.game_count || 0)
    return diff !== 0 ? diff : a.name.localeCompare(b.name)
  })
})
const errorMessage = computed(() => (error.value ? (error.value as any)?.data?.message || (error.value as Error).message || copy.value.shared.loadError : ''))

const onSearch = () => router.replace({ query: { ...route.query, q: search.value.trim() || undefined } })
const onSort = (event: Event) => router.replace({ query: { ...route.query, sort: (event.target as HTMLSelectElement).value === 'games' ? undefined : (event.target as HTMLSelectElement).value } })
</script>

<template>
  <ExploreShell :title="copy.categories.title" :description="copy.categories.desc" :eyebrow="copy.categories.eyebrow">
    <template #aside>
      <ComicButton variant="cream" size="sm" to="/genres">{{ copy.exploreRoutes.genres.title }}</ComicButton>
      <ComicButton variant="cream" size="sm" to="/games">{{ copy.exploreRoutes.games.title }}</ComicButton>
    </template>

    <div class="explore-toolbar">
      <label class="explore-field">
        <span>{{ copy.categories.searchLabel }}</span>
        <input v-model="search" class="explore-input" type="search" :placeholder="copy.shared.searchPlaceholder" data-testid="category-search" @input="onSearch" />
      </label>
      <label class="explore-field explore-field--narrow">
        <span>{{ copy.shared.sortBy }}</span>
        <select class="explore-select" :value="sort" data-testid="category-sort" @change="onSort">
          <option value="games">{{ copy.categories.sortGames }}</option>
          <option value="name">{{ copy.categories.sortName }}</option>
        </select>
      </label>
    </div>

    <div class="explore-summary-line">
      <span><strong>{{ categories.length }}</strong> {{ copy.shared.results.replace('{count}', '').trim() }}</span>
    </div>

    <div v-if="pending" class="explore-game-grid" role="status" :aria-label="copy.shared.loading">
      <div v-for="n in 8" :key="n" class="explore-skeleton-card">
        <div class="explore-skeleton explore-skeleton--media" />
        <div class="explore-skeleton explore-skeleton--line" />
        <div class="explore-skeleton explore-skeleton--short" />
      </div>
    </div>
    <div v-else-if="error" class="explore-panel explore-state explore-state--error" role="alert">
      <h3>{{ copy.shared.loadError }}</h3>
      <p>{{ errorMessage }}</p>
      <ComicButton variant="primary" size="sm" type="button" @click="refresh()">{{ copy.shared.retry }}</ComicButton>
    </div>
    <div v-else-if="categories.length" class="explore-directory-grid" data-testid="category-directory">
      <NuxtLink
        v-for="category in categories"
        :key="category.id"
        :to="`/genres?genre=${category.slug}`"
        class="explore-directory-card"
        :data-category-slug="category.slug"
      >
        <div v-if="category.cover_image_url" class="explore-cover-thumb">
          <img :src="category.cover_image_url" :alt="category.name" loading="lazy" />
        </div>
        <span class="explore-directory-count">{{ category.game_count || 0 }} {{ copy.shared.gameCount.replace('{count}', '').trim() }}</span>
        <h3>{{ category.name }}</h3>
        <p>{{ category.description || copy.exploreRoutes.categories.desc }}</p>
        <span class="explore-card-muted">{{ copy.categories.openCategory }} →</span>
      </NuxtLink>
    </div>
    <div v-else class="explore-panel explore-state" data-testid="empty-state">
      <h3>{{ copy.categories.empty }}</h3>
      <p>{{ copy.shared.emptyHint }}</p>
      <ComicButton variant="cream" size="sm" type="button" @click="search = ''; onSearch()">{{ copy.shared.reset }}</ComicButton>
    </div>
  </ExploreShell>
</template>
