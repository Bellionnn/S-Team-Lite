
<template>
  <div class="steam-home">
    <TheHeader />

    <main class="store-container">
      <!-- FEATURED -->
      <section class="featured-section">
        <div class="section-heading">
          <h1>Featured &amp; Recommended</h1>
        </div>

        <div v-if="loading" class="featured-loading">
          Loading store...
        </div>

        <template v-else-if="selectedGame">
          <div class="featured-stage">
            <!-- PREVIOUS PREVIEW -->
            <button
              v-if="featuredGames.length > 1"
              class="side-preview previous-preview"
              @click="previousFeatured"
              aria-label="Previous game"
            >
              <img
                :src="featuredGames[previousIndex].header_image_url || featuredGames[previousIndex].cover_image_url"
                :alt="featuredGames[previousIndex].name"
              />
              <span class="preview-arrow">‹</span>
            </button>

            <!-- MAIN FEATURE -->
            <div class="featured-card">
              <NuxtLink
                :to="`/games/${selectedGame.slug}`"
                class="featured-cover"
              >
                <img
                  v-if="selectedGame.header_image_url || selectedGame.cover_image_url"
                  :src="selectedGame.header_image_url || selectedGame.cover_image_url"
                  :alt="selectedGame.name"
                />
                <div v-else class="no-image">{{ selectedGame.name }}</div>
              </NuxtLink>

              <div class="featured-details">
                <NuxtLink
                  :to="`/games/${selectedGame.slug}`"
                  class="featured-title"
                >
                  {{ selectedGame.name }}
                </NuxtLink>

                <div class="review-line">
                  <span class="review-status">
                    {{ Number(selectedGame.rating_count) > 0 ? 'User Reviews' : 'New Release' }}
                  </span>
                  <span v-if="Number(selectedGame.rating_count) > 0">
                    ({{ selectedGame.rating_count }} Reviews)
                  </span>
                </div>

                <div class="feature-media">
                  <img
                    v-for="(image, index) in featureImages"
                    :key="index"
                    :src="image"
                    :alt="`${selectedGame.name} preview ${index + 1}`"
                  />
                  <div v-if="!featureImages.length" class="media-placeholder">
                    Game preview
                  </div>
                </div>

                <div class="feature-ranking">
                  <span>↗</span>
                  <div>
                    <strong>Featured Game</strong>
                    <p>Discover this game in the store</p>
                  </div>
                </div>

                <div class="feature-price">
                  <span v-if="selectedGame.is_free" class="free-label">
                    Free to Play
                  </span>

                  <template v-else-if="hasDiscount(selectedGame)">
                    <span class="discount-badge">
                      -{{ discountPercent(selectedGame) }}%
                    </span>
                    <div class="price-stack">
                      <span class="old-price">
                        {{ formatRupiah(selectedGame.price) }}
                      </span>
                      <strong>
                        {{ formatRupiah(selectedGame.discount_price) }}
                      </strong>
                    </div>
                  </template>

                  <strong v-else>
                    {{ formatRupiah(selectedGame.price) }}
                  </strong>
                </div>
              </div>
            </div>

            <!-- NEXT PREVIEW -->
            <button
              v-if="featuredGames.length > 1"
              class="side-preview next-preview"
              @click="nextFeatured"
              aria-label="Next game"
            >
              <img
                :src="featuredGames[nextIndex].header_image_url || featuredGames[nextIndex].cover_image_url"
                :alt="featuredGames[nextIndex].name"
              />
              <span class="preview-arrow">›</span>
            </button>
          </div>

          <!-- CAROUSEL DOTS -->
          <div v-if="featuredGames.length > 1" class="carousel-dots">
            <button
              v-for="(game, index) in featuredGames"
              :key="game.id"
              :class="{ selected: selectedIndex === index }"
              :aria-label="`Show ${game.name}`"
              @click="selectedIndex = index"
            />
          </div>
        </template>

        <div v-else class="empty-featured">
          <h2>No featured games yet</h2>
          <p>Published games will appear here when available.</p>
          <NuxtLink to="/games">Browse Games</NuxtLink>
        </div>
      </section>

      <!-- DISCOUNTS -->
      <section class="store-section">
        <div class="section-heading">
          <h2>Discounts &amp; Events</h2>
          <NuxtLink to="/games">Explore the Store</NuxtLink>
        </div>

        <div v-if="specialOffers.length" class="discounts-layout">
          <NuxtLink
            v-for="(game, index) in specialOffers.slice(0, 3)"
            :key="game.id"
            :to="`/games/${game.slug}`"
            class="discount-card"
            :class="`discount-card-${index + 1}`"
          >
            <div class="discount-image">
              <img
                v-if="game.header_image_url || game.cover_image_url"
                :src="game.header_image_url || game.cover_image_url"
                :alt="game.name"
                loading="lazy"
              />
              <div v-else class="no-image">{{ game.name }}</div>
              <span class="deal-label">
                {{ index === 2 ? "TODAY'S DEAL" : 'SPECIAL DEAL' }}
              </span>
            </div>

            <div class="discount-info">
              <h3>{{ game.name }}</h3>
              <div class="discount-price-row">
                <span class="discount-badge">
                  -{{ discountPercent(game) }}%
                </span>
                <div class="price-stack">
                  <span class="old-price">
                    {{ formatRupiah(game.price) }}
                  </span>
                  <strong>{{ formatRupiah(game.discount_price) }}</strong>
                </div>
              </div>
            </div>
          </NuxtLink>
        </div>

        <div v-else class="empty-section">
          No discounts available right now.
        </div>
      </section>

      <!-- RECOMMENDED FRANCHISE -->
      <section class="store-section">
        <div class="section-heading">
          <h2>Recommended Franchise</h2>
          <span v-if="franchiseName">{{ franchiseName }}</span>
        </div>

        <div v-if="recommendedFranchise.length" class="franchise-grid">
          <NuxtLink
            v-for="game in recommendedFranchise"
            :key="game.id"
            :to="`/games/${game.slug}`"
            class="franchise-card"
          >
            <div class="franchise-image">
              <img
                v-if="game.header_image_url || game.cover_image_url"
                :src="game.header_image_url || game.cover_image_url"
                :alt="game.name"
                loading="lazy"
              />
              <div v-else class="no-image">{{ game.name }}</div>
            </div>
            <div class="franchise-info">
              <h3>{{ game.name }}</h3>
              <p>{{ game.developer || game.publisher || 'DukaMarket Game' }}</p>
              <strong>
                {{ game.is_free ? 'Free' : formatRupiah(hasDiscount(game) ? game.discount_price : game.price) }}
              </strong>
            </div>
          </NuxtLink>
        </div>

        <div v-else class="empty-section">
          No related games available yet.
        </div>
      </section>

      <!-- YOUR PERSONAL CALENDAR -->
      <section class="store-section">
        <div class="section-heading">
          <h2>Your Personal Calendar</h2>
          <span>Upcoming Releases</span>
        </div>

        <div v-if="calendarGames.length" class="calendar-list">
          <NuxtLink
            v-for="game in calendarGames"
            :key="game.id"
            :to="`/games/${game.slug}`"
            class="calendar-row"
          >
            <div class="calendar-date">
              <strong>{{ formatReleaseDate(game.release_date, 'day') }}</strong>
              <span>{{ formatReleaseDate(game.release_date, 'month') }}</span>
            </div>
            <div class="calendar-info">
              <h3>{{ game.name }}</h3>
              <p>{{ game.developer || game.publisher || 'DukaMarket Game' }}</p>
            </div>
            <span class="calendar-status">Coming Soon</span>
          </NuxtLink>
        </div>

        <div v-else class="empty-section">
          No upcoming releases scheduled.
        </div>
      </section>

            <!-- STEAM STYLE RECOMMENDATIONS -->

      <section class="store-section steam-recommendations-section">
        <div class="section-heading">
          <h2>Recommended Based on the Games You Play</h2>
          <NuxtLink to="/games">Customize, Explore by Tag, &amp; More</NuxtLink>
        </div>

        <div class="recommendation-carousel">
          <button
            v-if="recommendationPool.length > 5"
            class="recommendation-arrow recommendation-arrow-left"
            type="button"
            aria-label="Previous recommendations"
            @click="previousRecommendation"
          >
            ‹
          </button>

          <div class="recommendation-track">
            <NuxtLink
              v-for="game in recommendationVisibleGames"
              :key="game.id"
              :to="`/games/${game.slug}`"
              class="recommendation-feature-card"
            >
              <div class="recommendation-feature-image">
                <img
                  v-if="game.header_image_url || game.cover_image_url"
                  :src="game.header_image_url || game.cover_image_url"
                  :alt="game.name"
                  loading="lazy"
                />
                <div v-else class="no-image">{{ game.name }}</div>
              </div>
              <div class="recommendation-feature-price">
                <span v-if="game.is_free">Free To Play</span>
                <template v-else-if="hasDiscount(game)">
                  <del>{{ formatRupiah(game.price) }}</del>
                  <strong>{{ formatRupiah(game.discount_price) }}</strong>
                </template>
                <strong v-else>{{ formatRupiah(game.price) }}</strong>
              </div>
            </NuxtLink>
          </div>

          <button
            v-if="recommendationPool.length > 5"
            class="recommendation-arrow recommendation-arrow-right"
            type="button"
            aria-label="Next recommendations"
            @click="nextRecommendation"
          >
            ›
          </button>
        </div>

        <div
          v-if="recommendationPool.length > 1"
          class="recommendation-dots"
        >
          <button
            v-for="(game, index) in recommendationPool"
            :key="game.id"
            type="button"
            :class="{ active: recommendationCarouselIndex === index }"
            :aria-label="`Show recommendation ${index + 1}`"
            @click="recommendationCarouselIndex = index"
          />
        </div>
      </section>

      <section class="store-section steam-recommendations-section">
        <div class="section-heading">
          <h2>Because You Played {{ recommendationBaseGame?.name || 'These Games' }}</h2>
          <NuxtLink to="/games">View More</NuxtLink>
        </div>

        <div v-if="becauseYouPlayedGames.length" class="because-played-grid">
          <NuxtLink
            v-for="game in becauseYouPlayedGames.slice(0, 4)"
            :key="game.id"
            :to="`/games/${game.slug}`"
            class="because-played-card"
          >
            <div class="because-played-image">
              <img
                v-if="game.header_image_url || game.cover_image_url"
                :src="game.header_image_url || game.cover_image_url"
                :alt="game.name"
                loading="lazy"
              />
              <div v-else class="no-image">{{ game.name }}</div>
            </div>

            <div class="because-played-tags">
              <span
                v-for="genre in (game.genres || []).slice(0, 5)"
                :key="genre.id"
              >
                {{ genre.name }}
              </span>
              <span v-if="game.is_free">Free to Play</span>
            </div>

            <div class="because-played-footer">
              <h3>{{ game.name }}</h3>
              <span v-if="game.is_free">Free</span>
              <template v-else-if="hasDiscount(game)">
                <del>{{ formatRupiah(game.price) }}</del>
                <strong>{{ formatRupiah(game.discount_price) }}</strong>
              </template>
              <strong v-else>{{ formatRupiah(game.price) }}</strong>
            </div>
          </NuxtLink>
        </div>

        <div v-else class="empty-section">
          More personalized recommendations will appear here.
        </div>
      </section>

      <NuxtLink to="/games" class="discovery-queue-banner">
        <div class="discovery-queue-content">
          <span>Explore Your Discovery Queue</span>
          <p>Discover your next favorite game from our collection</p>
        </div>
          <div class="discovery-queue-action">Explore Games →</div>
      </NuxtLink>

      <section
        v-for="tagSection in recommendationTagSections"
        :key="tagSection.name"
        class="store-section steam-recommendations-section"
      >
        <div class="recommendation-tag-heading">
          <div>
            <h2>{{ tagSection.name }}</h2>
            <p>Recommended tag based on what you play</p>
          </div>
          <NuxtLink :to="`/games?genre=${tagSection.slug}`">
            View More →
          </NuxtLink>
        </div>

        <div class="recommendation-tag-grid">
          <NuxtLink
            v-for="game in tagSection.games"
            :key="game.id"
            :to="`/games/${game.slug}`"
            class="recommendation-tag-card"
          >
            <div class="recommendation-tag-image">
              <img
                v-if="game.header_image_url || game.cover_image_url"
                :src="game.header_image_url || game.cover_image_url"
                :alt="game.name"
                loading="lazy"
              />
              <div v-else class="no-image">{{ game.name }}</div>
            </div>
            <div class="recommendation-tag-info">
              <h3>{{ game.name }}</h3>
              <p>{{ game.developer || game.publisher || 'DukaMarket Game' }}</p>
              <span v-if="game.is_free">Free To Play</span>
              <template v-else-if="hasDiscount(game)">
                <del>{{ formatRupiah(game.price) }}</del>
                <strong>{{ formatRupiah(game.discount_price) }}</strong>
              </template>
              <strong v-else>{{ formatRupiah(game.price) }}</strong>
            </div>
          </NuxtLink>
        </div>
      </section>
<!-- POPULAR NEW RELEASES -->
      <section class="store-section popular-new-releases-section">
        <div class="steam-section-heading">
          <h2>Popular New Releases</h2>
          <NuxtLink to="/games">Browse All</NuxtLink>
        </div>

        <div class="catalog-tabs">
          <button
            v-for="tab in catalogTabs"
            :key="tab.id"
            type="button"
            :class="{ active: selectedCatalogTab === tab.id }"
            @click="selectedCatalogTab = tab.id"
          >
            {{ tab.label }}
          </button>
        </div>

        <div class="catalog-layout">
          <div class="catalog-game-list">
            <button
              v-for="game in catalogGames.slice(0, 10)"
              :key="game.id"
              type="button"
              class="catalog-game-row"
              :class="{ active: selectedCatalogGame?.id === game.id }"
              @mouseenter="selectCatalogGame(game)"
              @focus="selectCatalogGame(game)"
              @click="selectCatalogGame(game)"
            >
              <div class="catalog-row-image">
                <img
                  v-if="game.header_image_url || game.cover_image_url"
                  :src="game.header_image_url || game.cover_image_url"
                  :alt="game.name"
                  loading="lazy"
                />
                <span v-else>{{ game.name }}</span>
              </div>
              <div class="catalog-row-info">
                <strong>{{ game.name }}</strong>
                <span>{{ game.genres?.map(genre => genre.name).join(', ') || 'Digital Game' }}</span>
                <small v-if="game.release_date">Released: {{ formatReleaseDate(game.release_date, 'month') }}</small>
              </div>
              <div class="catalog-row-price">
                <span v-if="game.is_free" class="free-label">Free</span>
                <template v-else-if="hasDiscount(game)">
                  <span class="catalog-discount">-{{ discountPercent(game) }}%</span>
                  <del>{{ formatRupiah(game.price) }}</del>
                  <strong>{{ formatRupiah(game.discount_price) }}</strong>
                </template>
                <strong v-else>{{ formatRupiah(game.price) }}</strong>
              </div>
            </button>

            <div v-if="!catalogGames.length" class="empty-section">
              No games available in this category.
            </div>
          </div>

          <aside v-if="selectedCatalogGame" class="catalog-detail-panel">
            <NuxtLink :to="`/games/${selectedCatalogGame.slug}`" class="catalog-detail-link">
              <h3>{{ selectedCatalogGame.name }}</h3>
              <p>Overall User Reviews</p>
              <strong class="catalog-rating">
                {{ Number(selectedCatalogGame.rating_average || 0).toFixed(1) }} / 5
                <span>({{ selectedCatalogGame.rating_count || 0 }} reviews)</span>
              </strong>
              <div class="catalog-genre-tags">
                <span v-for="genre in selectedCatalogGame.genres?.slice(0, 5)" :key="genre.id">
                  {{ genre.name }}
                </span>
              </div>
              <img
                v-if="selectedCatalogGame.header_image_url || selectedCatalogGame.cover_image_url"
                class="catalog-detail-image"
                :src="selectedCatalogGame.header_image_url || selectedCatalogGame.cover_image_url"
                :alt="selectedCatalogGame.name"
                loading="lazy"
              />
              <div v-if="selectedCatalogGame.media?.length" class="catalog-detail-media">
                <img
                  v-for="(media, index) in selectedCatalogGame.media.slice(0, 3)"
                  :key="index"
                  :src="media.url || media.image_url || media.media_url"
                  :alt="`${selectedCatalogGame.name} screenshot ${index + 1}`"
                  loading="lazy"
                />
              </div>
              <p class="catalog-detail-description">
                {{ selectedCatalogGame.short_description || selectedCatalogGame.description || 'Discover this game in the DukaMarket Store.' }}
              </p>
              <div class="catalog-detail-bottom">
                <span v-if="selectedCatalogGame.is_free">Free To Play</span>
                <strong v-else>{{ formatRupiah(hasDiscount(selectedCatalogGame) ? selectedCatalogGame.discount_price : selectedCatalogGame.price) }}</strong>
              </div>
            </NuxtLink>
          </aside>
        </div>
      </section>

      <!-- BROWSE BY CATEGORY -->
      <section class="store-section browse-category-section">
        <div class="steam-section-heading">
          <h2>Browse by Category</h2>
          <NuxtLink to="/games">View All</NuxtLink>
        </div>
        <div class="category-card-grid">
          <NuxtLink
            v-for="category in storeCategories"
            :key="category.slug"
            :to="`/games?genre=${category.slug}`"
            class="store-category-card"
            :style="{ backgroundImage: category.image ? `linear-gradient(0deg, rgba(5,15,25,.75), rgba(5,15,25,.12)), url('${category.image}')` : '' }"
          >
            <span>{{ category.name }}</span>
          </NuxtLink>
        </div>
      </section>

      <!-- DEVELOPERS AND PUBLISHERS -->
      <section class="store-section developer-spotlight-section">
        <div class="steam-section-heading">
          <div>
            <h2>From Developers and Publishers You Know</h2>
            <p>Creators from games in our store</p>
          </div>
        </div>

        <div class="developer-spotlight-grid">
          <article
            v-for="studio in developerSpotlights"
            :key="studio.name"
            class="developer-spotlight-card"
          >
            <NuxtLink :to="`/games/${studio.games[0].slug}`" class="developer-game-image">
              <img
                v-if="studio.games[0].header_image_url || studio.games[0].cover_image_url"
                :src="studio.games[0].header_image_url || studio.games[0].cover_image_url"
                :alt="studio.games[0].name"
                loading="lazy"
              />
              <span v-else>{{ studio.games[0].name }}</span>
            </NuxtLink>
            <div class="developer-card-info">
              <strong>{{ studio.name }}</strong>
              <span>{{ studio.games.length }} games in store</span>
              <button type="button" @click="toggleFollowStudio(studio.name)">
                {{ followedStudios.includes(studio.name) ? 'Following' : 'Follow' }}
              </button>
            </div>
            <div class="developer-card-games">
              <NuxtLink
                v-for="game in studio.games.slice(0, 3)"
                :key="game.id"
                :to="`/games/${game.slug}`"
              >
                {{ game.name }}
              </NuxtLink>
            </div>
          </article>
        </div>
      </section>

      <!-- COMMUNITY RECOMMENDS -->
      <section class="store-section community-recommends-section">
        <div class="steam-section-heading">
          <h2>The Community Recommends</h2>
          <NuxtLink to="/games?sort=popular">Explore More Games</NuxtLink>
        </div>

        <div v-if="communityGames.length" class="community-feature">
          <button
            type="button"
            class="community-arrow"
            aria-label="Previous recommendation"
            @click="previousCommunityGame"
          >
            ‹
          </button>
          <NuxtLink
            :to="`/games/${communityFeaturedGame.slug}`"
            class="community-feature-image"
          >
            <img
              v-if="communityFeaturedGame.header_image_url || communityFeaturedGame.cover_image_url"
              :src="communityFeaturedGame.header_image_url || communityFeaturedGame.cover_image_url"
              :alt="communityFeaturedGame.name"
            />
            <span v-else>{{ communityFeaturedGame.name }}</span>
          </NuxtLink>
          <div class="community-feature-info">
            <span class="community-eyebrow">COMMUNITY RECOMMENDS</span>
            <h3>{{ communityFeaturedGame.name }}</h3>
            <p>{{ communityFeaturedGame.short_description || communityFeaturedGame.description || 'Discover what players are enjoying.' }}</p>
            <div class="community-rating">
              <strong>{{ Number(communityFeaturedGame.rating_average || 0).toFixed(1) }} / 5</strong>
              <span>Based on {{ communityFeaturedGame.rating_count || 0 }} ratings</span>
            </div>
            <div class="community-tags">
              <span v-for="genre in communityFeaturedGame.genres?.slice(0, 4)" :key="genre.id">
                {{ genre.name }}
              </span>
            </div>
            <strong class="community-price">
              {{ communityFeaturedGame.is_free ? 'Free To Play' : formatRupiah(hasDiscount(communityFeaturedGame) ? communityFeaturedGame.discount_price : communityFeaturedGame.price) }}
            </strong>
          </div>
          <button
            type="button"
            class="community-arrow"
            aria-label="Next recommendation"
            @click="nextCommunityGame"
          >
            ›
          </button>
        </div>
        <div v-else class="empty-section">No community recommendations available.</div>
      </section>
<div v-if="errorMessage" class="error-message">
        {{ errorMessage }}
      </div>
    </main>

    <TheFooter />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'

interface GameGenre {
  id: number
  name: string
  slug: string
}

interface Game {
  id: number
  name: string
  slug: string
  short_description?: string
  description?: string
  developer?: string
  publisher?: string
  release_date?: string
  price: number
  discount_price: number
  currency: string
  is_free: boolean
  cover_image_url?: string
  header_image_url?: string
  rating_average: number
  rating_count: number
  genres?: GameGenre[]
  media?: Array<{
    url?: string
    image_url?: string
    media_url?: string
    type?: string
  }>
}

interface GameListResponse {
  data: Game[]
}

const { apiFetch } = useApi()
const { formatRupiah, calcDiscountPercent } = useFormat()

const featuredGames = ref<Game[]>([])
const newReleases = ref<Game[]>([])
const popularGames = ref<Game[]>([])
const allGames = ref<Game[]>([])

const loading = ref(true)
const errorMessage = ref('')
const selectedIndex = ref(0)

const selectedGame = computed(() =>
  featuredGames.value[selectedIndex.value] || null
)

const previousIndex = computed(() =>
  (selectedIndex.value - 1 + featuredGames.value.length) %
  featuredGames.value.length
)

const nextIndex = computed(() =>
  (selectedIndex.value + 1) % featuredGames.value.length
)

const specialOffers = computed(() =>
  allGames.value.filter(game => hasDiscount(game)).slice(0, 8)
)

const franchiseGames = computed(() => {
  const game = selectedGame.value || allGames.value[0]
  if (!game) return []

  const studioNames = [game.developer, game.publisher]
    .filter((name): name is string => Boolean(name?.trim()))
    .map(name => name.trim().toLowerCase())

  if (!studioNames.length) return []

  return allGames.value.filter(item => {
    const itemNames = [item.developer, item.publisher]
      .filter((name): name is string => Boolean(name?.trim()))
      .map(name => name.trim().toLowerCase())

    return itemNames.some(name => studioNames.includes(name))
  }).slice(0, 4)
})

const franchiseName = computed(() => {
  const game = selectedGame.value || allGames.value[0]
  return game?.developer || game?.publisher || ''
})

const calendarGames = computed(() =>
  allGames.value
    .filter(game => {
      if (!game.release_date) return false
      const date = new Date(game.release_date)
      return !Number.isNaN(date.getTime()) && date.getTime() >= new Date().setHours(0, 0, 0, 0)
    })
    .sort((a, b) =>
      new Date(a.release_date!).getTime() - new Date(b.release_date!).getTime()
    )
    .slice(0, 8)
)

const recommendationCarouselIndex = ref(0)

const recommendationBaseGame = computed(() =>
  selectedGame.value || popularGames.value[0] || allGames.value[0] || null
)

const recommendationPool = computed(() => {
  const base = recommendationBaseGame.value
  if (!base) return []

  const genreIds = new Set((base.genres || []).map(genre => genre.id))

  const related = allGames.value.filter(game =>
    game.id !== base.id &&
    (game.genres || []).some(genre => genreIds.has(genre.id))
  )

  const source = related.length
    ? related
    : allGames.value.filter(game => game.id !== base.id)

  return [...source]
    .sort((a, b) => Number(b.rating_average || 0) - Number(a.rating_average || 0))
    .slice(0, 12)
})

const recommendationVisibleGames = computed(() => {
  const games = recommendationPool.value
  if (!games.length) return []

  const count = Math.min(5, games.length)

  return Array.from({ length: count }, (_, index) =>
    games[(recommendationCarouselIndex.value + index) % games.length]
  )
})

const becauseYouPlayedGames = computed(() =>
  recommendationPool.value.slice(0, 8)
)

const recommendationTagSections = computed(() => {
  const genreCounts = new Map<number, { name: string; slug: string; count: number }>()

  allGames.value.forEach(game => {
    ;(game.genres || []).forEach(genre => {
      const current = genreCounts.get(genre.id)

      if (current) {
        current.count++
      } else {
        genreCounts.set(genre.id, {
          name: genre.name,
          slug: genre.slug,
          count: 1
        })
      }
    })
  })

  return Array.from(genreCounts.entries())
    .sort((a, b) => b[1].count - a[1].count)
    .slice(0, 2)
    .map(([id, genre]) => ({
      name: genre.name,
      slug: genre.slug,
      games: allGames.value
        .filter(game => (game.genres || []).some(item => item.id === id))
        .slice(0, 4)
    }))
    .filter(section => section.games.length > 0)
})

const previousRecommendation = () => {
  const length = recommendationPool.value.length
  if (!length) return

  recommendationCarouselIndex.value =
    (recommendationCarouselIndex.value - 1 + length) % length
}

const nextRecommendation = () => {
  const length = recommendationPool.value.length
  if (!length) return

  recommendationCarouselIndex.value =
    (recommendationCarouselIndex.value + 1) % length
}
const catalogTabs = [
  { id: 'new', label: 'Popular New Releases' },
  { id: 'top', label: 'Top Sellers' },
  { id: 'upcoming', label: 'Popular Upcoming' },
  { id: 'specials', label: 'Specials' },
  { id: 'free', label: 'Trending Free' }
] as const

type CatalogTabId = typeof catalogTabs[number]['id']
const selectedCatalogTab = ref<CatalogTabId>('new')
const selectedCatalogGameId = ref<number | null>(null)

const catalogGames = computed(() => {
  if (selectedCatalogTab.value === 'top') return popularGames.value
  if (selectedCatalogTab.value === 'upcoming') return calendarGames.value
  if (selectedCatalogTab.value === 'specials') return specialOffers.value
  if (selectedCatalogTab.value === 'free') {
    return allGames.value
      .filter(game => game.is_free)
      .sort((a, b) => Number(b.rating_average || 0) - Number(a.rating_average || 0))
  }
  return newReleases.value
})

const selectedCatalogGame = computed(() =>
  catalogGames.value.find(game => game.id === selectedCatalogGameId.value) ||
  catalogGames.value[0] ||
  null
)

const selectCatalogGame = (game: Game) => {
  selectedCatalogGameId.value = game.id
}

const storeCategories = computed(() => {
  const genres = new Map<number, { name: string; slug: string; games: Game[] }>()

  allGames.value.forEach(game => {
    ;(game.genres || []).forEach(genre => {
      const item = genres.get(genre.id) || {
        name: genre.name,
        slug: genre.slug,
        games: []
      }
      item.games.push(game)
      genres.set(genre.id, item)
    })
  })

  return Array.from(genres.values())
    .sort((a, b) => b.games.length - a.games.length)
    .slice(0, 5)
    .map(category => ({
      ...category,
      image: category.games.find(game => game.header_image_url || game.cover_image_url)?.header_image_url ||
        category.games.find(game => game.cover_image_url)?.cover_image_url || ''
    }))
})

const developerSpotlights = computed(() => {
  const groups = new Map<string, Game[]>()

  allGames.value.forEach(game => {
    const name = game.developer?.trim() || game.publisher?.trim()
    if (!name) return
    const games = groups.get(name) || []
    games.push(game)
    groups.set(name, games)
  })

  return Array.from(groups.entries())
    .sort((a, b) => b[1].length - a[1].length)
    .slice(0, 5)
    .map(([name, games]) => ({ name, games }))
})

const followedStudios = ref<string[]>([])

const toggleFollowStudio = (name: string) => {
  followedStudios.value = followedStudios.value.includes(name)
    ? followedStudios.value.filter(item => item !== name)
    : [...followedStudios.value, name]
}

const communityGames = computed(() =>
  [...allGames.value]
    .filter(game => Number(game.rating_count || 0) > 0 || Number(game.rating_average || 0) > 0)
    .sort((a, b) =>
      Number(b.rating_average || 0) - Number(a.rating_average || 0) ||
      Number(b.rating_count || 0) - Number(a.rating_count || 0)
    )
    .slice(0, 8)
)

const communityIndex = ref(0)

const communityFeaturedGame = computed(() =>
  communityGames.value[communityIndex.value] || communityGames.value[0] || null
)

const previousCommunityGame = () => {
  if (!communityGames.value.length) return
  communityIndex.value = (communityIndex.value - 1 + communityGames.value.length) % communityGames.value.length
}

const nextCommunityGame = () => {
  if (!communityGames.value.length) return
  communityIndex.value = (communityIndex.value + 1) % communityGames.value.length
}
const recommendedFranchise = computed(() =>
  franchiseGames.value
)

const formatReleaseDate = (value?: string, part: 'day' | 'month' = 'day') => {
  if (!value) return ''

  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return ''

  return part === 'day'
    ? new Intl.DateTimeFormat('id-ID', { day: '2-digit' }).format(date)
    : new Intl.DateTimeFormat('id-ID', { month: 'short', year: 'numeric' }).format(date)
}

const featureImages = computed(() => {
  const game = selectedGame.value
  if (!game?.media?.length) return []

  return game.media
    .map(media => media.url || media.image_url || media.media_url)
    .filter((url): url is string => Boolean(url))
    .slice(0, 4)
})

const hasDiscount = (game: Game) =>
  !game.is_free &&
  Number(game.discount_price) > 0 &&
  Number(game.discount_price) < Number(game.price)

const discountPercent = (game: Game) =>
  hasDiscount(game)
    ? calcDiscountPercent(game.price, game.discount_price)
    : 0

const previousFeatured = () => {
  if (!featuredGames.value.length) return
  selectedIndex.value = previousIndex.value
}

const nextFeatured = () => {
  if (!featuredGames.value.length) return
  selectedIndex.value = nextIndex.value
}

const loadHomepage = async () => {
  loading.value = true
  errorMessage.value = ''

  const results = await Promise.allSettled([
    apiFetch<GameListResponse>('/games/featured'),
    apiFetch<GameListResponse>('/games', {
      query: { limit: 8, sort: 'latest' }
    }),
    apiFetch<GameListResponse>('/games', {
      query: { limit: 8, sort: 'popular' }
    }),
    apiFetch<GameListResponse>('/games', {
      query: { limit: 50, sort: 'latest' }
    })
  ])

  const [featuredResult, latestResult, popularResult, allResult] = results

  featuredGames.value =
    featuredResult.status === 'fulfilled'
      ? featuredResult.value.data || []
      : []

  newReleases.value =
    latestResult.status === 'fulfilled'
      ? latestResult.value.data || []
      : []

  popularGames.value =
    popularResult.status === 'fulfilled'
      ? popularResult.value.data || []
      : []

  allGames.value =
    allResult.status === 'fulfilled'
      ? allResult.value.data || []
      : []

  if (!featuredGames.value.length && newReleases.value.length) {
    featuredGames.value = newReleases.value.slice(0, 5)
  }

  if (results.every(result => result.status === 'rejected')) {
    errorMessage.value =
      'Unable to load store data. Please make sure the backend is running.'
  }

  selectedIndex.value = 0
  loading.value = false
}

onMounted(loadHomepage)
</script>

<style scoped>
.steam-home {
  min-height: 100vh;
  background:
    radial-gradient(ellipse at 50% 0%, #1d4663 0%, #142638 48%, #101b27 100%);
  color: #c7d5e0;
  font-family: Arial, Helvetica, sans-serif;
}

.store-container {
  width: min(1200px, calc(100% - 40px));
  margin: 0 auto;
  padding: 24px 0 65px;
}

.section-heading {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 15px;
  margin-bottom: 15px;
}

.section-heading h1,
.section-heading h2 {
  color: #f1f5f8;
  font-size: 20px;
  font-weight: 700;
}

.section-heading a {
  padding: 5px 10px;
  background: #168bd0;
  color: white;
  font-size: 11px;
  text-decoration: none;
}

.section-heading a:hover {
  background: #27a5ef;
}

.featured-section {
  margin-bottom: 52px;
}

.featured-stage {
  position: relative;
  min-height: 460px;
}

.featured-card {
  position: relative;
  z-index: 2;
  display: grid;
  grid-template-columns: minmax(0, 2fr) minmax(300px, 0.9fr);
  min-height: 460px;
  background: linear-gradient(135deg, #203d57, #172b3e);
  box-shadow: 0 5px 18px #0008;
}

.featured-cover {
  display: block;
  min-width: 0;
  min-height: 460px;
  overflow: hidden;
  background: #0b1621;
}

.featured-cover img {
  display: block;
  width: 100%;
  height: 100%;
  min-height: 460px;
  object-fit: cover;
}

.featured-details {
  display: flex;
  min-width: 0;
  flex-direction: column;
  padding: 19px;
  background: linear-gradient(135deg, #203e59, #172b3e);
}

.featured-title {
  overflow: hidden;
  color: white;
  font-size: 20px;
  font-weight: 700;
  text-decoration: none;
  text-overflow: ellipsis;
}

.featured-title:hover {
  color: #66c0f4;
}

.review-line {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
  margin-top: 7px;
  color: #d5e4ef;
  font-size: 11px;
}

.review-status {
  color: #66c0f4;
}

.feature-media {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  grid-template-rows: repeat(2, 88px);
  gap: 7px;
  margin-top: 18px;
}

.feature-media img {
  width: 100%;
  height: 88px;
  object-fit: cover;
  background: #101923;
}

.media-placeholder {
  display: grid;
  grid-column: 1 / -1;
  grid-row: 1 / -1;
  place-items: center;
  background: #142638;
  color: #8295a5;
  font-size: 12px;
}

.feature-ranking {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-top: auto;
  padding-top: 15px;
}

.feature-ranking > span {
  color: #a4d007;
  font-size: 35px;
  font-weight: bold;
}

.feature-ranking strong {
  color: #a4d007;
  font-size: 13px;
}

.feature-ranking p {
  margin-top: 3px;
  color: #d5e4ef;
  font-size: 12px;
}

.feature-price {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 8px;
  margin-top: 16px;
  color: white;
  font-size: 13px;
}

.discount-badge {
  display: inline-block;
  padding: 6px 8px;
  background: #a4d007;
  color: #283b00;
  font-size: 15px;
  font-weight: 700;
}

.price-stack {
  display: flex;
  flex-direction: column;
  gap: 3px;
  text-align: right;
}

.price-stack strong {
  color: #e5f2f9;
  font-size: 12px;
}

.old-price {
  color: #8295a5;
  font-size: 10px;
  text-decoration: line-through;
}

.free-label {
  color: #a4d007;
  font-size: 13px;
  font-weight: 700;
}

.side-preview {
  position: absolute;
  top: 20px;
  z-index: 1;
  width: 245px;
  height: 420px;
  overflow: hidden;
  border: 0;
  background: #0c1722;
  cursor: pointer;
}

.side-preview img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  filter: grayscale(65%) brightness(0.55);
  transition: filter 0.2s;
}

.side-preview:hover img {
  filter: grayscale(15%) brightness(0.8);
}

.previous-preview {
  right: calc(100% + 35px);
}

.next-preview {
  left: calc(100% + 35px);
}

.preview-arrow {
  position: absolute;
  top: 40%;
  color: white;
  font-size: 60px;
  text-shadow: 0 2px 8px #000;
}

.previous-preview .preview-arrow {
  right: 8px;
}

.next-preview .preview-arrow {
  left: 8px;
}

.carousel-dots {
  display: flex;
  justify-content: center;
  gap: 4px;
  margin-top: 11px;
}

.carousel-dots button {
  width: 13px;
  height: 7px;
  padding: 0;
  border-radius: 8px;
  background: #405367;
  cursor: pointer;
}

.carousel-dots button.selected {
  background: #e5e5e5;
}

.store-section {
  margin-top: 46px;
}

.discounts-layout {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 18px;
  align-items: start;
  padding: 16px;
  background: linear-gradient(135deg, #1c3c59, #152a40);
  box-shadow: 0 4px 15px #0005;
}

.discount-card {
  display: block;
  min-width: 0;
  overflow: hidden;
  background: #102235;
  color: #c7d5e0;
  text-decoration: none;
}

.discount-image {
  position: relative;
  height: 210px;
  overflow: hidden;
  background: #0c1722;
}

.discount-image img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  transition: transform 0.3s;
}

.discount-card:hover .discount-image img {
  transform: scale(1.04);
}

.deal-label {
  position: absolute;
  top: 7px;
  left: 7px;
  padding: 3px 6px;
  border: 1px solid #d8e2e9;
  background: #101923e8;
  color: white;
  font-size: 10px;
  font-weight: 700;
}

.discount-info {
  padding: 10px;
}

.discount-info h3 {
  overflow: hidden;
  color: white;
  font-size: 13px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.discount-price-row {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 9px;
}

.discount-card-2 {
  margin-top: 0;
}

.discount-card-3 .discount-image {
  height: 175px;
}

.release-list {
  display: flex;
  flex-direction: column;
  gap: 3px;
}

.release-row {
  display: grid;
  grid-template-columns: 220px minmax(0, 1fr) 140px;
  gap: 18px;
  align-items: center;
  min-height: 108px;
  padding: 10px;
  background: #172b3d;
  color: #c7d5e0;
  text-decoration: none;
  transition: background 0.2s;
}

.release-row:hover {
  background: #263e53;
}

.release-image {
  height: 88px;
  overflow: hidden;
  background: #0c1722;
}

.release-image img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.release-info {
  min-width: 0;
}

.release-info h3 {
  color: white;
  font-size: 14px;
}

.release-info p {
  margin-top: 6px;
  color: #8fbedb;
  font-size: 11px;
}

.release-info span {
  display: block;
  margin-top: 5px;
  color: #8295a5;
  font-size: 10px;
}

.release-price {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 4px;
  font-size: 12px;
}

.popular-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 12px;
}

.popular-card {
  overflow: hidden;
  background: #172b3d;
  color: #c7d5e0;
  text-decoration: none;
}

.popular-image {
  height: 170px;
  overflow: hidden;
  background: #0c1722;
}

.popular-image img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  transition: transform 0.3s;
}

.popular-card:hover .popular-image img {
  transform: scale(1.04);
}

.popular-info {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: 10px;
}

.popular-info h3 {
  overflow: hidden;
  color: white;
  font-size: 12px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.popular-info p {
  color: #8295a5;
  font-size: 10px;
}

.popular-info strong {
  font-size: 12px;
}

.empty-section,
.empty-featured {
  padding: 30px;
  background: #172b3d;
  color: #8f98a0;
  text-align: center;
  font-size: 12px;
}

.empty-featured h2 {
  margin-bottom: 8px;
  color: white;
  font-size: 19px;
}

.empty-featured a {
  display: inline-block;
  margin-top: 12px;
  color: #66c0f4;
}

.featured-loading {
  display: grid;
  min-height: 300px;
  place-items: center;
  background: #172b3d;
  color: #8fbedb;
}

.no-image {
  display: grid;
  width: 100%;
  height: 100%;
  min-height: 100px;
  place-items: center;
  padding: 16px;
  background: linear-gradient(135deg, #263e53, #101923);
  color: #c7d5e0;
  font-size: 13px;
  text-align: center;
}

.error-message {
  margin-top: 25px;
  padding: 13px;
  border: 1px solid #803e45;
  background: #482b32;
  color: #ffb8b8;
  font-size: 12px;
}

.franchise-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 12px;
}

.franchise-card {
  overflow: hidden;
  background: #172b3d;
  color: #c7d5e0;
  text-decoration: none;
}

.franchise-image {
  height: 150px;
  overflow: hidden;
  background: #0c1722;
}

.franchise-image img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.franchise-info {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: 10px;
}

.franchise-info h3,
.calendar-info h3 {
  color: white;
  font-size: 13px;
}

.franchise-info p,
.calendar-info p {
  color: #8295a5;
  font-size: 11px;
}

.franchise-info strong {
  color: #c7d5e0;
  font-size: 12px;
}

.calendar-list {
  display: flex;
  flex-direction: column;
  gap: 3px;
}

.calendar-row {
  display: grid;
  grid-template-columns: 65px minmax(0, 1fr) auto;
  align-items: center;
  gap: 13px;
  padding: 16px;
  background: #172b3d;
  color: #c7d5e0;
  text-decoration: none;
}

.calendar-row:hover,
.franchise-card:hover {
  background: #263e53;
}

.calendar-date {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 7px 4px;
  background: #203e59;
}

.calendar-date strong {
  color: white;
  font-size: 21px;
}

.calendar-date span {
  color: #8fbedb;
  font-size: 10px;
}

.calendar-status {
  color: #a4d007;
  font-size: 11px;
}

@media (max-width: 1250px) {
  .side-preview {
    width: 150px;
  }

  .previous-preview {
    right: calc(100% + 10px);
  }

  .next-preview {
    left: calc(100% + 10px);
  }
}

@media (max-width: 900px) {
  .featured-stage {
    min-height: 350px;
  }

  .featured-card {
    grid-template-columns: minmax(0, 1.6fr) minmax(220px, 1fr);
    min-height: 350px;
  }

  .featured-cover,
  .featured-cover img {
    min-height: 350px;
  }

  .side-preview {
    display: none;
  }

  .discount-image {
    height: 170px;
  }

  .popular-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 600px) {
  .store-container {
    width: calc(100% - 22px);
    padding-top: 15px;
  }

  .featured-card {
    grid-template-columns: 1fr;
  }

  .featured-cover,
  .featured-cover img {
    min-height: 220px;
    max-height: 260px;
  }

  .featured-details {
    min-height: 260px;
  }

  .discounts-layout {
    grid-template-columns: 1fr;
  }

  .discount-image,
  .discount-card-3 .discount-image {
    height: 190px;
  }

  .release-row {
    grid-template-columns: 105px minmax(0, 1fr);
    gap: 9px;
  }

  .release-image {
    height: 65px;
  }

  .release-price {
    grid-column: 2;
    flex-direction: row;
    justify-content: flex-start;
    align-items: center;
  }

  .popular-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .popular-image {
    height: 110px;
  }
}

/* ==========================================
   STEAM STYLE RECOMMENDATIONS
========================================== */

.steam-recommendations-section {
  margin-top: 42px;
}

.steam-recommendations-section .section-heading {
  margin-bottom: 16px;
}

.steam-recommendations-section .section-heading h2,
.recommendation-tag-heading h2 {
  color: #f1f5f9;
  font-size: 19px;
  font-weight: 700;
}

.steam-recommendations-section .section-heading a,
.recommendation-tag-heading > a {
  color: #c7d5e0;
  font-size: 12px;
  text-decoration: none;
}

.recommendation-carousel {
  position: relative;
  display: flex;
  align-items: center;
  gap: 12px;
}

.recommendation-track {
  display: grid;
  grid-template-columns: repeat(5, minmax(0, 1fr));
  flex: 1;
  gap: 10px;
  min-width: 0;
}

.recommendation-feature-card {
  display: block;
  min-width: 0;
  color: #fff;
  text-decoration: none;
  background: #172b3d;
  transition: transform .2s ease;
}

.recommendation-feature-card:hover,
.because-played-card:hover,
.recommendation-tag-card:hover {
  transform: translateY(-3px);
}

.recommendation-feature-image {
  width: 100%;
  aspect-ratio: 16 / 9;
  overflow: hidden;
  background: #20384d;
}

.recommendation-feature-image img,
.because-played-image img,
.recommendation-tag-image img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  display: block;
}

.recommendation-feature-price {
  display: flex;
  flex-wrap: wrap;
  justify-content: flex-end;
  align-items: center;
  gap: 6px;
  min-height: 29px;
  padding: 5px 8px;
  background: #101d2a;
  color: #dbe7f1;
  font-size: 12px;
}

.recommendation-feature-price del,
.because-played-footer del,
.recommendation-tag-info del {
  color: #8295a6;
  font-size: 10px;
}

.recommendation-arrow {
  flex: 0 0 30px;
  width: 30px;
  height: 55px;
  border: 0;
  background: transparent;
  color: #b8c8d5;
  font-size: 42px;
  cursor: pointer;
}

.recommendation-arrow:hover {
  color: #fff;
  background: #263d52;
}

.recommendation-dots {
  display: flex;
  justify-content: center;
  gap: 6px;
  margin-top: 13px;
}

.recommendation-dots button {
  width: 12px;
  height: 7px;
  padding: 0;
  border: 0;
  border-radius: 8px;
  background: #40566a;
  cursor: pointer;
}

.recommendation-dots button.active {
  width: 19px;
  background: #dce7ef;
}

.because-played-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 12px;
}

.because-played-card {
  min-width: 0;
  color: #fff;
  background: #183047;
  text-decoration: none;
  transition: transform .2s ease;
}

.because-played-image {
  width: 100%;
  aspect-ratio: 16 / 9;
  overflow: hidden;
  background: #20384d;
}

.because-played-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 5px;
  min-height: 55px;
  align-content: flex-start;
  padding: 8px;
  background: #244766;
}

.because-played-tags span {
  padding: 4px 7px;
  color: #d8e5ef;
  background: #365a79;
  font-size: 10px;
}

.because-played-footer {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  padding: 10px;
  background: #101d2a;
  font-size: 11px;
}

.because-played-footer h3 {
  width: 100%;
  overflow: hidden;
  color: #f1f5f9;
  font-size: 13px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.discovery-queue-banner {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 20px;
  min-height: 130px;
  margin: 42px 0;
  padding: 28px 40px;
  color: #fff;
  text-decoration: none;
  background: linear-gradient(105deg, #49325e 0%, #315c7d 55%, #183047 100%);
  transition: filter .2s ease;
}

.discovery-queue-banner:hover {
  filter: brightness(1.15);
}

.discovery-queue-content span {
  display: block;
  margin-bottom: 7px;
  font-size: 21px;
  font-weight: 700;
}

.discovery-queue-content p {
  color: #dce7f0;
  font-size: 14px;
}

.discovery-queue-action {
  flex-shrink: 0;
  padding: 10px 16px;
  background: rgba(8, 20, 32, .45);
  color: #fff;
  font-size: 12px;
  font-weight: 700;
}

.recommendation-tag-heading {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 15px;
  margin-bottom: 14px;
}

.recommendation-tag-heading p {
  margin-top: 5px;
  color: #aebfce;
  font-size: 13px;
}

.recommendation-tag-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 14px;
}

.recommendation-tag-card {
  display: flex;
  min-width: 0;
  gap: 12px;
  padding: 10px;
  color: #fff;
  background: #183047;
  text-decoration: none;
  transition: transform .2s ease;
}

.recommendation-tag-image {
  width: 46%;
  aspect-ratio: 16 / 9;
  flex-shrink: 0;
  overflow: hidden;
  background: #20384d;
}

.recommendation-tag-info {
  display: flex;
  min-width: 0;
  flex-direction: column;
  justify-content: center;
  gap: 6px;
}

.recommendation-tag-info h3 {
  overflow: hidden;
  font-size: 14px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.recommendation-tag-info p {
  color: #aebfce;
  font-size: 11px;
}

.recommendation-tag-info > span,
.recommendation-tag-info > strong {
  color: #dce7ef;
  font-size: 12px;
}

@media (max-width: 900px) {
  .recommendation-track {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }

  .recommendation-track .recommendation-feature-card:nth-child(n+4) {
    display: none;
  }

  .because-played-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 600px) {
  .recommendation-track {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .recommendation-track .recommendation-feature-card:nth-child(n+3) {
    display: none;
  }

  .recommendation-arrow {
    flex-basis: 22px;
    width: 22px;
    font-size: 30px;
  }

  .because-played-grid,
  .recommendation-tag-grid {
    grid-template-columns: 1fr;
  }

  .discovery-queue-banner {
    align-items: flex-start;
    flex-direction: column;
    padding: 22px;
  }

  .discovery-queue-content span {
    font-size: 18px;
  }
}
/* STEAM STORE DISCOVERY SECTIONS */
.steam-section-heading {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 14px;
}
.steam-section-heading h2 {
  color: #f1f5f9;
  font-size: 20px;
  font-weight: 700;
}
.steam-section-heading p {
  margin-top: 5px;
  color: #aebfce;
  font-size: 13px;
}
.steam-section-heading > a {
  color: #c7d5e0;
  font-size: 12px;
  text-decoration: none;
}
.catalog-tabs {
  display: flex;
  flex-wrap: wrap;
  gap: 3px;
  margin-bottom: 12px;
  background: #162635;
}
.catalog-tabs button {
  padding: 11px 15px;
  border: 0;
  color: #b8c7d4;
  background: transparent;
  font-size: 13px;
  cursor: pointer;
}
.catalog-tabs button.active,
.catalog-tabs button:hover {
  color: #fff;
  background: #29445b;
}
.catalog-layout {
  display: grid;
  grid-template-columns: minmax(0, 2.1fr) minmax(260px, .95fr);
  gap: 12px;
  align-items: start;
}
.catalog-game-list {
  display: flex;
  flex-direction: column;
  gap: 5px;
  min-width: 0;
}
.catalog-game-row {
  display: grid;
  grid-template-columns: 190px minmax(0, 1fr) auto;
  align-items: center;
  gap: 12px;
  width: 100%;
  min-height: 76px;
  padding: 6px;
  border: 1px solid transparent;
  color: #dce7ef;
  background: #1b3042;
  text-align: left;
  cursor: pointer;
}
.catalog-game-row:hover,
.catalog-game-row.active {
  border-color: #477da1;
  background: #29465e;
}
.catalog-row-image {
  height: 66px;
  overflow: hidden;
  background: #243c50;
}
.catalog-row-image img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}
.catalog-row-info {
  display: flex;
  min-width: 0;
  flex-direction: column;
  gap: 5px;
}
.catalog-row-info strong {
  overflow: hidden;
  color: #f1f5f9;
  font-size: 14px;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.catalog-row-info span,
.catalog-row-info small {
  overflow: hidden;
  color: #aebfce;
  font-size: 11px;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.catalog-row-price {
  display: flex;
  flex-wrap: wrap;
  justify-content: flex-end;
  align-items: center;
  gap: 5px;
  font-size: 12px;
}
.catalog-row-price del {
  color: #8295a6;
  font-size: 10px;
}
.catalog-discount {
  padding: 5px;
  color: #17212b;
  background: #a4d735;
  font-weight: 700;
}
.catalog-detail-panel {
  min-width: 0;
  padding: 12px;
  background: #172938;
}
.catalog-detail-link {
  color: inherit;
  text-decoration: none;
}
.catalog-detail-link h3 {
  margin-bottom: 8px;
  color: #f1f5f9;
  font-size: 17px;
}
.catalog-detail-link > p {
  margin: 6px 0;
  color: #aebfce;
  font-size: 11px;
}
.catalog-rating {
  color: #66c0f4;
  font-size: 12px;
}
.catalog-rating span {
  color: #aebfce;
  font-weight: 400;
}
.catalog-genre-tags,
.community-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 5px;
  margin: 10px 0;
}
.catalog-genre-tags span,
.community-tags span {
  padding: 5px 7px;
  color: #cbd9e4;
  background: #304b60;
  font-size: 10px;
}
.catalog-detail-image {
  display: block;
  width: 100%;
  aspect-ratio: 16 / 9;
  object-fit: cover;
  margin-top: 10px;
}
.catalog-detail-media {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 5px;
  margin-top: 6px;
}
.catalog-detail-media img {
  width: 100%;
  aspect-ratio: 16 / 9;
  object-fit: cover;
}
.catalog-detail-description {
  display: -webkit-box;
  overflow: hidden;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 3;
  line-clamp: 3;
}
.catalog-detail-bottom {
  display: flex;
  justify-content: flex-end;
  margin-top: 12px;
  color: #fff;
  font-size: 14px;
}
.category-card-grid {
  display: grid;
  grid-template-columns: repeat(5, minmax(0, 1fr));
  gap: 12px;
}
.store-category-card {
  display: flex;
  min-height: 125px;
  align-items: center;
  justify-content: center;
  padding: 12px;
  border-radius: 5px;
  color: #fff;
  background-color: #29465e;
  background-position: center;
  background-size: cover;
  text-decoration: none;
  transition: filter .2s, transform .2s;
}
.store-category-card:hover {
  filter: brightness(1.2);
  transform: translateY(-3px);
}
.store-category-card span {
  padding: 7px 12px;
  color: #17212b;
  background: #f1f5f9;
  font-size: 13px;
  font-weight: 800;
  text-transform: uppercase;
}
.developer-spotlight-grid {
  display: grid;
  grid-template-columns: repeat(5, minmax(0, 1fr));
  gap: 10px;
}
.developer-spotlight-card {
  min-width: 0;
  background: #1a3045;
}
.developer-game-image {
  display: block;
  aspect-ratio: 16 / 9;
  overflow: hidden;
  background: #263f55;
}
.developer-game-image img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}
.developer-card-info {
  display: grid;
  grid-template-columns: 1fr auto;
  gap: 7px;
  align-items: center;
  padding: 10px;
  color: #e4edf5;
}
.developer-card-info strong {
  overflow: hidden;
  font-size: 12px;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.developer-card-info span {
  grid-column: 1 / -1;
  color: #9fb2c2;
  font-size: 10px;
}
.developer-card-info button {
  padding: 5px 9px;
  border: 1px solid #52728d;
  color: #dce7ef;
  background: #294b68;
  font-size: 10px;
  cursor: pointer;
}
.developer-card-games {
  display: flex;
  flex-direction: column;
  gap: 5px;
  padding: 0 10px 10px;
}
.developer-card-games a {
  overflow: hidden;
  color: #aebfce;
  font-size: 10px;
  text-decoration: none;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.developer-card-games a:hover {
  color: #fff;
}
.community-feature {
  display: grid;
  grid-template-columns: 32px minmax(0, 1.5fr) minmax(250px, 1fr) 32px;
  gap: 10px;
  align-items: stretch;
  background: #142536;
}
.community-arrow {
  border: 0;
  color: #c7d5e0;
  background: transparent;
  font-size: 38px;
  cursor: pointer;
}
.community-arrow:hover {
  color: #fff;
  background: #29465e;
}
.community-feature-image {
  display: block;
  min-height: 280px;
  overflow: hidden;
  background: #263f55;
}
.community-feature-image img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}
.community-feature-info {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 12px;
  padding: 20px 12px;
  color: #dce7ef;
}
.community-eyebrow {
  color: #66c0f4;
  font-size: 10px;
  font-weight: 700;
  letter-spacing: .1em;
}
.community-feature-info h3 {
  color: #fff;
  font-size: 19px;
}
.community-feature-info p {
  display: -webkit-box;
  overflow: hidden;
  color: #c2d0dc;
  font-size: 12px;
  line-height: 1.6;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 4;
  line-clamp: 4;
}
.community-rating {
  display: flex;
  flex-direction: column;
  gap: 4px;
  font-size: 12px;
}
.community-rating strong {
  color: #66c0f4;
}
.community-rating span {
  color: #9fb2c2;
  font-size: 10px;
}
.community-price {
  margin-top: auto;
  font-size: 14px;
}
@media (max-width: 1000px) {
  .catalog-layout {
    grid-template-columns: 1fr;
  }
  .catalog-detail-panel {
    display: none;
  }
  .developer-spotlight-grid {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }
  .category-card-grid {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }
}
@media (max-width: 650px) {
  .catalog-tabs {
    overflow-x: auto;
    flex-wrap: nowrap;
  }
  .catalog-tabs button {
    flex: 0 0 auto;
  }
  .catalog-game-row {
    grid-template-columns: 105px minmax(0, 1fr);
  }
  .catalog-row-image {
    height: 62px;
  }
  .catalog-row-price {
    grid-column: 2;
    justify-content: flex-start;
  }
  .category-card-grid,
  .developer-spotlight-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
  .community-feature {
    grid-template-columns: 24px minmax(0, 1fr) 24px;
  }
  .community-feature-image {
    grid-column: 2;
    min-height: 180px;
  }
  .community-feature-info {
    grid-column: 2;
  }
  .community-arrow {
    grid-row: 1 / span 2;
    font-size: 28px;
  }
}
</style>
