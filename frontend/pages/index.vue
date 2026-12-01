
<template>
  <div class="min-h-screen bg-[#1b2838] text-[#c7d5e0]">
    <TheHeader />

    <main class="store-page">
      <div class="store-container">

        <!-- STORE NAVIGATION -->
        <nav class="store-nav">
          <div class="store-nav-links">
            <NuxtLink to="/" class="active">Your Store</NuxtLink>
            <NuxtLink to="/games?sort=latest">New &amp; Noteworthy</NuxtLink>
            <NuxtLink to="/games">Categories</NuxtLink>
            <NuxtLink to="/games?sort=popular">Popular</NuxtLink>
          </div>

          <form class="store-search" @submit.prevent="goToSearch">
            <input
              v-model="searchQuery"
              type="search"
              placeholder="Search the store"
              aria-label="Search games"
            />
            <button type="submit">Search</button>
          </form>
        </nav>

        <!-- STORE CONTENT -->
        <div class="store-layout">

          <!-- LEFT SIDEBAR -->
          <aside class="store-sidebar">
            <section class="sidebar-block">
              <h3>YOUR STORE</h3>
              <NuxtLink to="/" class="sidebar-link active">
                Home
              </NuxtLink>
              
              <NuxtLink to="/games?sort=latest" class="sidebar-link">
                New Releases
              </NuxtLink>
              <NuxtLink to="/games?sort=popular" class="sidebar-link">
                Top Sellers
              </NuxtLink>
            </section>

            <section class="sidebar-block">
              <h3>RECOMMENDED</h3>
              <NuxtLink to="/games?is_free=true" class="sidebar-link">
                Free to Play
              </NuxtLink>
              <NuxtLink to="/games?sort=popular" class="sidebar-link">
                Popular Games
              </NuxtLink>
              <NuxtLink to="/games?sort=latest" class="sidebar-link">
                Recently Released
              </NuxtLink>
            </section>

            <section class="sidebar-block">
              <h3>BROWSE BY GENRE</h3>

              <NuxtLink
                v-for="genre in genres"
                :key="genre.id"
                :to="`/games?genre=${genre.slug}`"
                class="sidebar-link"
              >
                {{ genre.name }}
              </NuxtLink>

              <p v-if="!genres.length && !loading" class="sidebar-empty">
                No genres available.
              </p>
            </section>

            <section class="sidebar-block">
              <h3>QUICK LINKS</h3>
              <NuxtLink to="/games?is_free=true" class="sidebar-link">
                Free Games
              </NuxtLink>
              <NuxtLink to="/games" class="sidebar-link">
                All Games
              </NuxtLink>
            </section>
          </aside>

          <!-- MAIN STORE -->
          <div class="store-main">

            <!-- FEATURED & RECOMMENDED -->
            <section class="featured-section">
              <div class="section-heading">
                <h1>Featured &amp; Recommended</h1>
                
              </div>

              <div v-if="loading" class="featured-loading">
                <div class="loading-cover"></div>
                <div class="loading-info">
                  <div class="loading-line"></div>
                  <div class="loading-line short"></div>
                  <div class="loading-line"></div>
                </div>
              </div>

              <div v-else-if="selectedGame" class="featured-panel">
                <NuxtLink
                  :to="`/games/${selectedGame.slug}`"
                  class="featured-image"
                >
                  <img
                    v-if="selectedGame.header_image_url || selectedGame.cover_image_url"
                    :src="selectedGame.header_image_url || selectedGame.cover_image_url"
                    :alt="selectedGame.name"
                  />
                  <div v-else class="image-placeholder">
                    {{ selectedGame.name }}
                  </div>
                </NuxtLink>

                <div class="featured-info">
                  <NuxtLink
                    :to="`/games/${selectedGame.slug}`"
                    class="featured-title"
                  >
                    {{ selectedGame.name }}
                  </NuxtLink>

                  <p class="featured-description">
                    {{ selectedGame.short_description || selectedGame.description || 'Discover this game in the DukaMarket store.' }}
                  </p>

                  <div class="featured-genres">
                    <NuxtLink
                      v-for="genre in selectedGame.genres?.slice(0, 3)"
                      :key="genre.id"
                      :to="`/games?genre=${genre.slug}`"
                    >
                      {{ genre.name }}
                    </NuxtLink>
                  </div>

                  <div class="featured-bottom">
                    <div class="featured-platform">
                      <span v-if="selectedGame.developer">
                        {{ selectedGame.developer }}
                      </span>
                      <span v-else>DukaMarket Game Store</span>
                    </div>

                    <div class="featured-price">
                      <template v-if="selectedGame.is_free">
                        <span class="free-label">Free to Play</span>
                      </template>

                      <template v-else-if="hasDiscount(selectedGame)">
                        <span class="old-price">
                          {{ formatRupiah(selectedGame.price) }}
                        </span>
                        <span class="new-price">
                          {{ formatRupiah(selectedGame.discount_price) }}
                        </span>
                      </template>

                      <template v-else>
                        <span class="new-price">
                          {{ formatRupiah(selectedGame.price) }}
                        </span>
                      </template>
                    </div>
                  </div>
                </div>
              </div>

              <div v-else class="empty-state">
                <h3>No featured games yet</h3>
                <p>Published games will appear here.</p>
                
              </div>

              <!-- FEATURED SELECTOR -->
              <div
                v-if="featuredGames.length > 1"
                class="featured-selector"
              >
                <button
                  v-for="(game, index) in featuredGames"
                  :key="game.id"
                  type="button"
                  :class="{ selected: selectedIndex === index }"
                  :aria-label="`Show ${game.name}`"
                  @click="selectedIndex = index"
                >
                  <img
                    v-if="game.header_image_url || game.cover_image_url"
                    :src="game.header_image_url || game.cover_image_url"
                    :alt="game.name"
                  />
                  <span v-else>{{ game.name }}</span>
                </button>
              </div>

              <div
                v-if="featuredGames.length > 1"
                class="featured-controls"
              >
                <button type="button" @click="previousFeatured">
                  Previous
                </button>
                <span>{{ selectedIndex + 1 }} / {{ featuredGames.length }}</span>
                <button type="button" @click="nextFeatured">
                  Next
                </button>
              </div>
            </section>

            <!-- SPECIAL OFFERS -->
            <section class="store-section">
              <div class="section-heading">
                <h2>Special Offers</h2>
                
              </div>

              <div v-if="specialOffers.length" class="offers-grid">
                <NuxtLink
                  v-for="game in specialOffers"
                  :key="game.id"
                  :to="`/games/${game.slug}`"
                  class="offer-card"
                >
                  <div class="offer-image">
                    <img
                      v-if="game.header_image_url || game.cover_image_url"
                      :src="game.header_image_url || game.cover_image_url"
                      :alt="game.name"
                      loading="lazy"
                    />
                    <div v-else class="image-placeholder">
                      {{ game.name }}
                    </div>
                  </div>

                  <div class="offer-details">
                    <h3>{{ game.name }}</h3>
                    <div class="offer-prices">
                      <span class="discount-badge">
                        -{{ discountPercent(game) }}%
                      </span>
                      <div>
                        <span class="old-price">
                          {{ formatRupiah(game.price) }}
                        </span>
                        <span class="new-price">
                          {{ formatRupiah(game.discount_price) }}
                        </span>
                      </div>
                    </div>
                  </div>
                </NuxtLink>
              </div>

              <div v-else class="empty-state compact">
                <p>No special offers available right now.</p>
              </div>
            </section>

            <!-- NEW RELEASES -->
            <section class="store-section">
              <div class="section-heading">
                <h2>New &amp; Noteworthy</h2>
                
              </div>

              <div v-if="newReleases.length" class="game-list">
                <NuxtLink
                  v-for="game in newReleases"
                  :key="game.id"
                  :to="`/games/${game.slug}`"
                  class="game-row"
                >
                  <div class="game-row-image">
                    <img
                      v-if="game.cover_image_url"
                      :src="game.cover_image_url"
                      :alt="game.name"
                      loading="lazy"
                    />
                    <div v-else class="image-placeholder">
                      {{ game.name }}
                    </div>
                  </div>

                  <div class="game-row-info">
                    <h3>{{ game.name }}</h3>
                    <p>
                      {{ game.genres?.map(genre => genre.name).join(', ') || 'Digital Game' }}
                    </p>
                    <span v-if="game.developer">{{ game.developer }}</span>
                  </div>

                  <div class="game-row-price">
                    <span v-if="game.is_free" class="free-label">
                      Free
                    </span>
                    <template v-else-if="hasDiscount(game)">
                      <span class="old-price">
                        {{ formatRupiah(game.price) }}
                      </span>
                      <span class="new-price">
                        {{ formatRupiah(game.discount_price) }}
                      </span>
                    </template>
                    <span v-else class="new-price">
                      {{ formatRupiah(game.price) }}
                    </span>
                  </div>
                </NuxtLink>
              </div>

              <div v-else class="empty-state compact">
                <p>No new releases available.</p>
              </div>
            </section>

            <!-- POPULAR GAMES -->
            <section class="store-section">
              <div class="section-heading">
                <h2>Popular Games</h2>
                
              </div>

              <div v-if="popularGames.length" class="popular-grid">
                <NuxtLink
                  v-for="game in popularGames"
                  :key="game.id"
                  :to="`/games/${game.slug}`"
                  class="popular-card"
                >
                  <div class="popular-image">
                    <img
                      v-if="game.cover_image_url"
                      :src="game.cover_image_url"
                      :alt="game.name"
                      loading="lazy"
                    />
                    <div v-else class="image-placeholder">
                      {{ game.name }}
                    </div>
                  </div>
                  <div class="popular-info">
                    <h3>{{ game.name }}</h3>
                    <p>
                      {{ game.genres?.map(genre => genre.name).join(', ') || 'Digital Game' }}
                    </p>
                    <span v-if="game.is_free" class="free-label">Free</span>
                    <span v-else class="new-price">
                      {{ formatRupiah(hasDiscount(game) ? game.discount_price : game.price) }}
                    </span>
                  </div>
                </NuxtLink>
              </div>

              <div v-else class="empty-state compact">
                <p>No popular games available.</p>
              </div>
            </section>

            <!-- BROWSE GENRES -->
            <section class="store-section">
              <div class="section-heading">
                <h2>Browse by Genre</h2>
                
              </div>

              <div class="genre-grid">
                <NuxtLink
                  v-for="genre in genres"
                  :key="genre.id"
                  :to="`/games?genre=${genre.slug}`"
                  class="genre-card"
                >
                  {{ genre.name }}
                </NuxtLink>
              </div>
            </section>

            <!-- ERROR -->
            <div v-if="errorMessage" class="error-message">
              {{ errorMessage }}
            </div>
          </div>
        </div>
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
  price: number
  discount_price: number
  currency: string
  is_free: boolean
  cover_image_url?: string
  header_image_url?: string
  rating_average: number
  rating_count: number
  genres?: GameGenre[]
}

interface GameListResponse {
  data: Game[]
}

interface GenreResponse {
  data: GameGenre[]
}

const { apiFetch } = useApi()
const { formatRupiah, calcDiscountPercent } = useFormat()

const featuredGames = ref<Game[]>([])
const newReleases = ref<Game[]>([])
const popularGames = ref<Game[]>([])
const allGames = ref<Game[]>([])
const genres = ref<GameGenre[]>([])

const loading = ref(true)
const errorMessage = ref('')
const selectedIndex = ref(0)
const searchQuery = ref('')

const selectedGame = computed(() =>
  featuredGames.value[selectedIndex.value] || null
)

const specialOffers = computed(() =>
  allGames.value
    .filter(game => hasDiscount(game))
    .slice(0, 8)
)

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

  selectedIndex.value =
    (selectedIndex.value - 1 + featuredGames.value.length) %
    featuredGames.value.length
}

const nextFeatured = () => {
  if (!featuredGames.value.length) return

  selectedIndex.value =
    (selectedIndex.value + 1) % featuredGames.value.length
}

const goToSearch = () => {
  const query = searchQuery.value.trim()

  if (!query) {
    navigateTo('/games')
    return
  }

  navigateTo({
    path: '/games',
    query: { q: query }
  })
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
    }),
    apiFetch<GenreResponse>('/genres')
  ])

  const [
    featuredResult,
    latestResult,
    popularResult,
    allResult,
    genreResult
  ] = results

  if (featuredResult.status === 'fulfilled') {
    featuredGames.value = featuredResult.value.data || []
  }

  if (latestResult.status === 'fulfilled') {
    newReleases.value = latestResult.value.data || []
  }

  if (popularResult.status === 'fulfilled') {
    popularGames.value = popularResult.value.data || []
  }

  if (allResult.status === 'fulfilled') {
    allGames.value = allResult.value.data || []
  }

  if (genreResult.status === 'fulfilled') {
    genres.value = genreResult.value.data || []
  }

  // Fallback jika belum ada game yang ditandai featured.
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

onMounted(() => {
  loadHomepage()
})
</script>

<style scoped>
.store-page {
  min-height: 700px;
  padding: 16px 16px 48px;
  background: radial-gradient(ellipse at top, #25435f 0%, #1b2838 48%, #1b2838 100%);
}

.store-container {
  width: 100%;
  max-width: 1280px;
  margin: 0 auto;
}

.store-nav {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  min-height: 42px;
  margin-bottom: 18px;
  padding: 5px 10px;
  background: linear-gradient(90deg, #316282, #1a9fff);
  box-shadow: 0 2px 8px #0005;
}

.store-nav-links {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0;
}

.store-nav-links a {
  padding: 8px 12px;
  color: #dcecf5;
  font-size: 13px;
  text-decoration: none;
  transition: background 0.2s;
}

.store-nav-links a:hover,
.store-nav-links a.active {
  background: #17415d;
  color: white;
}

.store-search {
  display: flex;
  width: 245px;
  max-width: 100%;
  overflow: hidden;
  border: 1px solid #163c52;
  border-radius: 3px;
  background: #1b2838;
}

.store-search input {
  width: 100%;
  min-width: 0;
  padding: 7px 9px;
  outline: none;
  background: transparent;
  color: white;
  font-size: 12px;
}

.store-search input::placeholder {
  color: #8ba4b8;
}

.store-search button {
  padding: 0 10px;
  background: #67c1f5;
  color: #102536;
  font-size: 11px;
  font-weight: 700;
}

.store-layout {
  display: grid;
  grid-template-columns: 165px minmax(0, 1fr);
  gap: 18px;
  align-items: start;
}

.store-sidebar {
  display: flex;
  flex-direction: column;
  gap: 24px;
}

.sidebar-block {
  display: flex;
  flex-direction: column;
  gap: 5px;
}

.sidebar-block h3 {
  margin-bottom: 5px;
  color: #66c0f4;
  font-size: 11px;
  font-weight: 700;
  letter-spacing: 1px;
}

.sidebar-link {
  padding: 4px 7px;
  color: #c7d5e0;
  font-size: 12px;
  text-decoration: none;
  transition: color 0.2s, background 0.2s;
}

.sidebar-link:hover,
.sidebar-link.active {
  background: #263e53;
  color: #66c0f4;
}

.sidebar-empty {
  color: #8295a5;
  font-size: 11px;
}

.store-main {
  min-width: 0;
}

.featured-section {
  margin-bottom: 26px;
}

.section-heading {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 12px;
}

.section-heading h1,
.section-heading h2 {
  color: #fff;
  font-size: 19px;
  font-weight: 400;
  letter-spacing: 0.2px;
}

.section-heading a {
  flex-shrink: 0;
  color: #8fbedb;
  font-size: 11px;
  text-decoration: none;
}

.section-heading a:hover {
  color: #fff;
}

.featured-panel {
  display: grid;
  grid-template-columns: minmax(0, 2fr) minmax(230px, 0.95fr);
  min-height: 320px;
  background: #16202d;
  box-shadow: 0 4px 18px #0008;
  overflow: hidden;
}

.featured-image {
  display: block;
  min-width: 0;
  overflow: hidden;
  background: #0e1722;
}

.featured-image img {
  display: block;
  width: 100%;
  height: 100%;
  min-height: 320px;
  object-fit: cover;
  transition: transform 0.4s;
}

.featured-image:hover img {
  transform: scale(1.025);
}

.image-placeholder {
  display: flex;
  width: 100%;
  min-height: 150px;
  align-items: center;
  justify-content: center;
  padding: 20px;
  background: linear-gradient(135deg, #263e53, #101923);
  color: #c7d5e0;
  font-size: 15px;
  font-weight: 700;
  text-align: center;
}

.featured-info {
  display: flex;
  min-width: 0;
  flex-direction: column;
  padding: 22px 20px 18px;
  background: linear-gradient(145deg, #1b2b3c, #121c29);
}

.featured-title {
  color: #fff;
  font-size: 23px;
  font-weight: 500;
  line-height: 1.3;
  text-decoration: none;
}

.featured-title:hover {
  color: #66c0f4;
}

.featured-description {
  display: -webkit-box;
  overflow: hidden;
  margin-top: 12px;
  color: #acbaca;
  font-size: 12px;
  line-height: 1.65;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 4;
}

.featured-genres {
  display: flex;
  flex-wrap: wrap;
  gap: 5px;
  margin-top: 14px;
}

.featured-genres a {
  padding: 4px 7px;
  background: #263e53;
  color: #8fbedb;
  font-size: 10px;
  text-decoration: none;
}

.featured-genres a:hover {
  background: #365c78;
  color: white;
}

.featured-bottom {
  display: flex;
  flex: 1;
  flex-direction: column;
  justify-content: flex-end;
  gap: 13px;
  margin-top: 18px;
}

.featured-platform {
  color: #8295a5;
  font-size: 11px;
}

.featured-price {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}

.old-price {
  color: #73808c;
  font-size: 11px;
  text-decoration: line-through;
}

.new-price {
  color: #c7d5e0;
  font-size: 13px;
}

.free-label {
  color: #a4d007;
  font-size: 13px;
}

.featured-selector {
  display: flex;
  gap: 9px;
  margin-top: 14px;
  overflow-x: auto;
  padding: 2px 2px 7px;
}

.featured-selector button {
  width: 112px;
  height: 62px;
  flex: 0 0 112px;
  overflow: hidden;
  border: 2px solid transparent;
  background: #263e53;
  color: #c7d5e0;
  font-size: 9px;
  cursor: pointer;
  transition: border-color 0.2s, opacity 0.2s;
}

.featured-selector button.selected {
  border-color: #66c0f4;
}

.featured-selector img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.featured-controls {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 10px;
  margin-top: 7px;
  color: #8295a5;
  font-size: 11px;
}

.featured-controls button {
  padding: 5px 10px;
  background: #263e53;
  color: #c7d5e0;
}

.featured-controls button:hover {
  background: #365c78;
}

.store-section {
  margin-top: 28px;
}

.offers-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 12px;
}

.offer-card {
  display: block;
  overflow: hidden;
  background: #16202d;
  text-decoration: none;
  transition: transform 0.2s, background 0.2s;
}

.offer-card:hover {
  transform: translateY(-2px);
  background: #223448;
}

.offer-image {
  height: 130px;
  overflow: hidden;
  background: #101923;
}

.offer-image img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  transition: transform 0.3s;
}

.offer-card:hover .offer-image img {
  transform: scale(1.04);
}

.offer-details {
  padding: 10px;
}

.offer-details h3 {
  overflow: hidden;
  color: #c7d5e0;
  font-size: 13px;
  font-weight: 500;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.offer-prices {
  display: flex;
  align-items: center;
  gap: 9px;
  margin-top: 9px;
}

.discount-badge {
  padding: 5px 7px;
  background: #a4d007;
  color: #283b00;
  font-size: 15px;
  font-weight: 700;
}

.offer-prices > div {
  display: flex;
  flex-direction: column;
  gap: 3px;
}

.game-list {
  display: flex;
  flex-direction: column;
  gap: 3px;
}

.game-row {
  display: grid;
  grid-template-columns: 110px minmax(0, 1fr) auto;
  gap: 13px;
  align-items: center;
  min-height: 80px;
  padding: 7px;
  background: #16202d;
  text-decoration: none;
  transition: background 0.2s;
}

.game-row:hover {
  background: #263e53;
}

.game-row-image {
  height: 64px;
  overflow: hidden;
  background: #101923;
}

.game-row-image img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.game-row-info {
  min-width: 0;
}

.game-row-info h3 {
  overflow: hidden;
  color: #c7d5e0;
  font-size: 13px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.game-row-info p {
  overflow: hidden;
  margin-top: 5px;
  color: #8f98a0;
  font-size: 11px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.game-row-info > span {
  display: block;
  margin-top: 4px;
  color: #667788;
  font-size: 10px;
}

.game-row-price {
  display: flex;
  min-width: 100px;
  flex-direction: column;
  align-items: flex-end;
  gap: 4px;
}

.popular-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 10px;
}

.popular-card {
  overflow: hidden;
  background: #16202d;
  text-decoration: none;
  transition: background 0.2s;
}

.popular-card:hover {
  background: #263e53;
}

.popular-image {
  height: 145px;
  overflow: hidden;
  background: #101923;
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
  gap: 5px;
  padding: 9px;
}

.popular-info h3 {
  overflow: hidden;
  color: #c7d5e0;
  font-size: 12px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.popular-info p {
  overflow: hidden;
  color: #8295a5;
  font-size: 10px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.genre-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 8px;
}

.genre-card {
  padding: 15px 8px;
  background: linear-gradient(120deg, #29445d, #1a9fff);
  color: white;
  font-size: 12px;
  text-align: center;
  text-decoration: none;
  transition: filter 0.2s;
}

.genre-card:hover {
  filter: brightness(1.2);
}

.empty-state {
  padding: 35px 20px;
  background: #16202d;
  color: #8f98a0;
  text-align: center;
}

.empty-state h3 {
  color: #c7d5e0;
  font-size: 17px;
}

.empty-state p {
  margin-top: 7px;
  font-size: 12px;
}

.empty-state a {
  display: inline-block;
  margin-top: 15px;
  color: #66c0f4;
  font-size: 12px;
}

.empty-state.compact {
  padding: 20px;
  font-size: 12px;
}

.featured-loading {
  display: grid;
  grid-template-columns: 1.8fr 1fr;
  min-height: 310px;
  gap: 15px;
  padding: 12px;
  background: #16202d;
}

.loading-cover,
.loading-line {
  background: #263e53;
  animation: pulse 1.4s infinite;
}

.loading-info {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 20px 5px;
}

.loading-line {
  height: 13px;
  width: 100%;
}

.loading-line.short {
  width: 60%;
}

@keyframes pulse {
  50% {
    opacity: 0.45;
  }
}

.error-message {
  margin-top: 25px;
  padding: 13px;
  border: 1px solid #803e45;
  background: #482b32;
  color: #ffb8b8;
  font-size: 12px;
}

@media (max-width: 900px) {
  .store-layout {
    grid-template-columns: 155px minmax(0, 1fr);
    gap: 16px;
  }

  .popular-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .popular-image {
    height: 125px;
  }
}

@media (max-width: 650px) {
  .store-page {
    padding: 15px 12px 40px;
  }

  .store-nav {
    align-items: stretch;
    flex-direction: column;
    gap: 7px;
    padding: 8px;
  }

  .store-nav-links {
    overflow-x: auto;
    flex-wrap: nowrap;
  }

  .store-nav-links a {
    flex-shrink: 0;
    padding: 8px;
    font-size: 11px;
  }

  .store-search {
    width: 100%;
  }

  .store-layout {
    grid-template-columns: 1fr;
  }

  .store-sidebar {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 17px;
    padding: 13px;
    background: #16202d;
  }

  .sidebar-block {
    gap: 6px;
  }

  .sidebar-link {
    font-size: 11px;
  }

  .featured-panel {
    grid-template-columns: 1fr;
  }

  .featured-image img {
    min-height: 220px;
    max-height: 280px;
  }

  .featured-info {
    min-height: 0;
    padding: 18px 16px;
  }

  .featured-title {
    font-size: 21px;
  }

  .featured-selector button {
    width: 100px;
    height: 56px;
    flex-basis: 100px;
  }

  .offers-grid {
    grid-template-columns: 1fr;
  }

  .offer-image {
    height: 170px;
  }

  .game-row {
    grid-template-columns: 85px minmax(0, 1fr);
  }

  .game-row-image {
    height: 58px;
  }

  .game-row-price {
    grid-column: 2;
    min-width: 0;
    flex-direction: row;
    justify-content: flex-start;
    align-items: center;
  }

  .popular-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .genre-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .featured-loading {
    grid-template-columns: 1fr;
  }

  .loading-cover {
    min-height: 190px;
  }
}
</style>
