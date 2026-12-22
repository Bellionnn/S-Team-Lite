<script setup lang="ts">
import type { ExploreCommunityReviewsResponse, ExploreGame, ExploreGameListResponse } from '~/types/explore'
import { formatGameDate, initialOf } from '~/utils/explore'

const api = useApi()
const route = useRoute()
const router = useRouter()
const copy = useExploreCopy()
const { locale } = useFormat()

const sort = computed(() => String(route.query.sort || 'newest'))
const rating = computed(() => String(route.query.rating || ''))
const page = computed(() => Math.max(1, Number(route.query.page) || 1))

const { data: reviewsData, pending, error, refresh } = await useAsyncData('community-reviews', () => {
  const params = new URLSearchParams({
    sort: sort.value,
    page: String(page.value),
    limit: '6'
  })
  if (rating.value) params.set('rating', rating.value)
  return api.get<ExploreCommunityReviewsResponse>(`/community/reviews?${params.toString()}`)
}, { watch: [sort, rating, page] })

const { data: popularData, pending: popularPending, error: popularError } = await useAsyncData('community-top-games', () => api.get<ExploreGameListResponse>('/games?sort=popular&limit=100'))

const reviews = computed(() => reviewsData.value?.data || [])
const pagination = computed(() => reviewsData.value?.pagination || { page: 1, limit: 6, total: 0, total_pages: 0 })
const summary = computed(() => reviewsData.value?.summary || { total_reviews: 0, average_rating: 0 })
const topGames = computed<ExploreGame[]>(() => (popularData.value?.data || []).filter(game => game.rating_count > 0).slice(0, 6))
const errorMessage = computed(() => (error.value ? (error.value as any)?.data?.message || (error.value as Error).message || copy.value.shared.loadError : ''))

const update = (key: string, value: string) => {
  const query: Record<string, string | undefined> = { ...route.query as Record<string, string> }
  if (value) query[key] = value
  else delete query[key]
  if (key !== 'page') delete query.page
  router.replace({ query })
}
const onSort = (event: Event) => update('sort', (event.target as HTMLSelectElement).value)
const onRating = (event: Event) => update('rating', (event.target as HTMLSelectElement).value)
const changePage = (next: number) => update('page', String(next))
const resetFilters = () => router.replace({ query: {} })
const stars = (value: number) => '★'.repeat(Math.max(0, Math.min(5, value))) + '☆'.repeat(Math.max(0, 5 - Math.min(5, value)))
const displayName = (review: any) => review.user?.display_name || review.user?.name || 'Player'
</script>

<template>
  <ExploreShell :title="copy.community.title" :description="copy.community.desc" :eyebrow="copy.community.eyebrow">
    <template #aside>
      <div class="explore-panel" style="padding:0.7rem 0.9rem;" data-testid="community-summary">
        <div style="font-size:0.68rem; font-weight:800; text-transform:uppercase; letter-spacing:0.08em; color:var(--gs-color-text-muted);">{{ copy.community.reviewsTitle }}</div>
        <div style="font-family:var(--gs-font-heading,Impact,sans-serif); font-size:1.5rem; font-weight:900; line-height:1.1;">{{ summary.total_reviews }}</div>
        <div style="font-size:0.7rem; font-weight:700; color:var(--gs-color-text-muted);">{{ copy.community.averageRating.replace('{rating}', Number(summary.average_rating || 0).toFixed(1)) }}</div>
      </div>
    </template>

    <div class="explore-toolbar">
      <label class="explore-field explore-field--narrow">
        <span>{{ copy.community.ratingLabel }}</span>
        <select class="explore-select" :value="rating" data-testid="community-rating" @change="onRating">
          <option value="">{{ copy.community.allRatings }}</option>
          <option value="5">{{ copy.community.ratingOnly.replace('{rating}', '5') }}</option>
          <option value="4">{{ copy.community.ratingOnly.replace('{rating}', '4') }}</option>
          <option value="3">{{ copy.community.ratingOnly.replace('{rating}', '3') }}</option>
          <option value="2">{{ copy.community.ratingOnly.replace('{rating}', '2') }}</option>
          <option value="1">{{ copy.community.ratingOnly.replace('{rating}', '1') }}</option>
        </select>
      </label>
      <label class="explore-field explore-field--narrow">
        <span>{{ copy.shared.sortBy }}</span>
        <select class="explore-select" :value="sort" data-testid="community-sort" @change="onSort">
          <option value="newest">{{ copy.community.sortNewest }}</option>
          <option value="highest">{{ copy.community.sortHighest }}</option>
          <option value="lowest">{{ copy.community.sortLowest }}</option>
        </select>
      </label>
      <div class="explore-field" style="justify-content:flex-end;">
        <ComicButton variant="cream" size="sm" type="button" @click="resetFilters">{{ copy.shared.reset }}</ComicButton>
      </div>
    </div>

    <section class="explore-section" style="margin-top:0;">
      <div class="explore-section-heading">
        <div>
          <h2>{{ copy.community.reviewsTitle }}</h2>
          <p>{{ copy.community.summaryReviews.replace('{count}', String(pagination.total)) }}</p>
        </div>
      </div>

      <div v-if="pending" class="explore-panel" role="status">{{ copy.shared.loading }}</div>
      <div v-else-if="error" class="explore-panel explore-state explore-state--error" role="alert">
        <h3>{{ copy.shared.loadError }}</h3>
        <p>{{ errorMessage }}</p>
        <ComicButton variant="primary" size="sm" type="button" @click="refresh()">{{ copy.shared.retry }}</ComicButton>
      </div>
      <div v-else-if="reviews.length" class="community-review-list" data-testid="community-review-list">
        <article v-for="review in reviews" :key="review.id" class="explore-panel community-review" :data-review-id="review.id">
          <div class="community-review__head">
            <div class="community-review__avatar" aria-hidden="true">
              <img v-if="review.user?.avatar" :src="review.user.avatar" :alt="displayName(review)" />
              <span v-else>{{ initialOf(displayName(review)) }}</span>
            </div>
            <div style="min-width:0; flex:1;">
              <div class="community-review__user">{{ displayName(review) }}</div>
              <div class="community-review__meta">{{ copy.community.by.replace('{name}', displayName(review)) }} · {{ formatGameDate(review.created_at, locale) }}</div>
            </div>
            <div class="community-review__stars" :aria-label="`${review.rating} / 5`">{{ stars(review.rating) }}</div>
          </div>
          <p class="community-review__text">{{ review.review_text }}</p>
          <div v-if="review.game" class="community-review__game">
            <NuxtLink :to="`/games/${review.game.slug}`" class="community-review__game-link">
              <img v-if="review.game.header_image_url || review.game.cover_image_url" :src="review.game.header_image_url || review.game.cover_image_url" :alt="review.game.name" loading="lazy" />
              <span>{{ review.game.name }}</span>
            </NuxtLink>
            <ComicButton variant="primary" size="sm" :to="`/games/${review.game.slug}`">{{ copy.shared.detail }}</ComicButton>
          </div>
        </article>
      </div>
      <div v-else class="explore-panel explore-state" data-testid="empty-state">
        <h3>{{ copy.community.noReviews }}</h3>
        <p>{{ copy.community.noReviewsHint }}</p>
        <ComicButton variant="cream" size="sm" type="button" @click="resetFilters">{{ copy.shared.reset }}</ComicButton>
      </div>
      <ExplorePagination :page="pagination.page" :total-pages="pagination.total_pages" @change="changePage" />
    </section>

    <section class="explore-section">
      <div class="explore-section-heading">
        <div>
          <h2>{{ copy.community.topGamesTitle }}</h2>
          <p>{{ copy.community.topGamesDesc }}</p>
        </div>
        <ComicButton variant="cream" size="sm" to="/games?sort=popular">{{ copy.shared.viewAll }}</ComicButton>
      </div>
      <ExploreGameGrid
        :games="topGames"
        :loading="popularPending"
        :error="popularError ? copy.shared.loadError : ''"
        :skeleton-count="2"
        :empty-hint="copy.community.noReviewsHint"
      />
    </section>
  </ExploreShell>
</template>

<style scoped>
.community-review-list {
  display: grid;
  gap: 0.85rem;
}
.community-review__head {
  display: flex;
  align-items: center;
  gap: 0.7rem;
}
.community-review__avatar {
  width: 40px;
  height: 40px;
  flex: 0 0 auto;
  display: grid;
  place-items: center;
  overflow: hidden;
  border: 2px solid var(--gs-color-border);
  background: var(--gs-color-surface-muted);
  font-weight: 900;
  color: var(--gs-color-accent);
}
.community-review__avatar img { width: 100%; height: 100%; object-fit: cover; }
.community-review__user { font-size: 0.9rem; font-weight: 900; }
.community-review__meta { font-size: 0.68rem; font-weight: 600; color: var(--gs-color-text-muted); }
.community-review__stars { font-size: 1rem; letter-spacing: 0.08em; color: #1d6a46; white-space: nowrap; }
.community-review__text {
  margin-top: 0.75rem;
  font-size: 0.86rem;
  font-weight: 600;
  line-height: 1.55;
  white-space: pre-line;
  overflow-wrap: anywhere;
}
.community-review__game {
  margin-top: 0.85rem;
  padding-top: 0.7rem;
  border-top: 1px dashed var(--gs-color-border);
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 0.6rem;
}
.community-review__game-link {
  display: inline-flex;
  align-items: center;
  gap: 0.55rem;
  color: var(--gs-color-text);
  text-decoration: none;
  font-size: 0.8rem;
  font-weight: 900;
}
.community-review__game-link:hover { color: var(--gs-color-accent); }
.community-review__game-link img {
  width: 84px;
  aspect-ratio: 16 / 9;
  object-fit: cover;
  border: 2px solid var(--gs-color-border);
}
</style>
