<script setup lang="ts">
import { ref } from 'vue'
import type { ExploreGameListResponse, ExploreGenreListResponse } from '~/types/explore'
import { useSlidingTabs } from '~/composables/useSlidingTabs'

const api = useApi()
const route = useRoute()
const router = useRouter()
const copy = useExploreCopy()
useTabKeyboard()

const group = computed(() => (String(route.query.group || 'under90') === 'under40' ? 'under40' : 'under90'))
const budgetTabsEl = ref<HTMLElement | null>(null)
const { indicatorStyle: budgetTabIndicatorStyle } = useSlidingTabs(budgetTabsEl, group, 'underline')
const genre = computed(() => String(route.query.genre || ''))
const sort = computed(() => String(route.query.sort || 'price_asc'))
const page = computed(() => Math.max(1, Number(route.query.page) || 1))

const { data: genresData } = await useAsyncData('budget-genres', () => api.get<ExploreGenreListResponse>('/genres'))

const { data: list, pending, error, refresh } = await useAsyncData('budget-games', () => {
  const params = new URLSearchParams({
    below_price: group.value === 'under40' ? '40000' : '90000',
    is_free: 'false',
    limit: '12',
    page: String(page.value),
    sort: sort.value
  })
  if (genre.value) params.set('genre', genre.value)
  return api.get<ExploreGameListResponse>(`/games?${params.toString()}`)
}, { watch: [group, genre, sort, page] })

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
const setGroup = (value: string) => update('group', value === 'under90' ? '' : value)
const onSelect = (key: string, event: Event) => update(key, (event.target as HTMLSelectElement).value)
const changePage = (next: number) => update('page', String(next))
</script>

<template>
  <ExploreShell :title="copy.budget.title" :description="copy.budget.desc" :eyebrow="copy.budget.eyebrow">
    <template #aside>
      <ComicButton variant="cream" size="sm" to="/games?is_free=true">{{ copy.shared.free }}</ComicButton>
      <ComicButton variant="cream" size="sm" to="/games?on_sale=true">{{ copy.explore.collectionSale }}</ComicButton>
    </template>

    <div class="explore-toolbar">
      <div class="explore-field" style="flex-basis: 100%;">
        <span>{{ copy.budget.groupLabel }}</span>
        <div ref="budgetTabsEl" class="explore-tabs" role="group" :aria-label="copy.budget.groupLabel">
          <span
            class="explore-tab-indicator"
            aria-hidden="true"
            :style="budgetTabIndicatorStyle"
          />
          <button type="button" class="explore-tab" :class="{ 'is-active': group === 'under90' }" :aria-pressed="group === 'under90'" data-budget-group="under90" @click="setGroup('under90')">{{ copy.budget.group90 }}</button>
          <button type="button" class="explore-tab" :class="{ 'is-active': group === 'under40' }" :aria-pressed="group === 'under40'" data-budget-group="under40" @click="setGroup('under40')">{{ copy.budget.group40 }}</button>
        </div>
      </div>
      <label class="explore-field explore-field--narrow">
        <span>{{ copy.releases.genreLabel }}</span>
        <select class="explore-select" :value="genre" data-testid="budget-genre" @change="onSelect('genre', $event)">
          <option value="">{{ copy.shared.all }}</option>
          <option v-for="item in genresData?.data || []" :key="item.id" :value="item.slug">{{ item.name }}</option>
        </select>
      </label>
      <label class="explore-field explore-field--narrow">
        <span>{{ copy.shared.sortBy }}</span>
        <select class="explore-select" :value="sort" data-testid="budget-sort" @change="onSelect('sort', $event)">
          <option value="price_asc">{{ copy.earlyAccess.sortPriceAsc }}</option>
          <option value="price_desc">{{ copy.similar.sortPriceDesc }}</option>
          <option value="rating">{{ copy.releases.sortRating }}</option>
          <option value="release_date">{{ copy.releases.sortNewest }}</option>
          <option value="name">{{ copy.releases.sortName }}</option>
        </select>
      </label>
    </div>

    <div class="explore-panel" style="margin-bottom: 0.9rem; border-left: 6px solid var(--gs-color-accent);">
      <p style="font-size:0.78rem; font-weight:700; line-height:1.5;">{{ copy.budget.noteEffective }}</p>
      <NuxtLink to="/games?is_free=true" style="display:inline-block; margin-top:0.35rem; font-size:0.75rem; font-weight:800; color:var(--gs-color-accent);">{{ copy.budget.freeLink }} →</NuxtLink>
    </div>

    <div class="explore-summary-line">
      <span><strong>{{ pagination.total }}</strong> {{ copy.budget.count.replace('{count}', '').trim() }}</span>
    </div>

    <ExploreGameGrid :games="games" :loading="pending" :error="errorMessage" @retry="refresh()" />
    <ExplorePagination :page="pagination.page" :total-pages="pagination.total_pages" @change="changePage" />
  </ExploreShell>
</template>
