<template>
  <div class="game-detail-page">
    <TheHeader />

    <main class="detail-container">
      <div v-if="loading" class="loading-state">
        <div class="skeleton skeleton-title"></div>
        <div class="skeleton skeleton-hero"></div>
        <div class="skeleton skeleton-content"></div>
      </div>

      <div v-else-if="error" class="error-state">
        <h2>Game tidak ditemukan</h2>
        <p>{{ error }}</p>
        <NuxtLink to="/games" class="back-button">Kembali ke Store</NuxtLink>
      </div>

      <template v-else-if="game">
        <div class="breadcrumb">
          <NuxtLink to="/">Store</NuxtLink>
          <span>/</span>
          <NuxtLink to="/games">Games</NuxtLink>
          <span>/</span>
          <span>{{ game.name }}</span>
        </div>

        <h1 class="game-title">{{ game.name }}</h1>

        <section class="hero-section">
          <div class="hero-image">
            <img
              :src="game.header_image_url || game.cover_image_url || fallbackImage"
              :alt="game.name"
              @error="handleImageError"
            />
          </div>

          <aside class="game-summary">
            <img
              class="summary-cover"
              :src="game.cover_image_url || fallbackImage"
              :alt="game.name"
              @error="handleImageError"
            />

            <p class="summary-description">
              {{ game.short_description || game.description || 'Jelajahi game ini di DukaMarket.' }}
            </p>

            <div class="summary-info">
              <div>
                <span>Developer</span>
                <strong>{{ game.developer || '-' }}</strong>
              </div>
              <div>
                <span>Publisher</span>
                <strong>{{ game.publisher || '-' }}</strong>
              </div>
              <div>
                <span>Release Date</span>
                <strong>{{ formatReleaseDate(game.release_date) }}</strong>
              </div>
              <div>
                <span>Platform</span>
                <strong>Windows</strong>
              </div>
            </div>

            <div class="rating-box">
              <span>DUKAMARKET USER RATING</span>
              <strong>{{ Number(game.rating_average || 0).toFixed(1) }} / 5</strong>
              <small>{{ game.rating_count || 0 }} ratings</small>
            </div>
          </aside>
        </section>

        <section class="detail-layout">
          <div class="main-column">
            <section class="content-section">
              <h2>About This Game</h2>
              <p class="game-description">
                {{ game.description || game.short_description || 'Belum ada deskripsi untuk game ini.' }}
              </p>
            </section>

            <section v-if="mediaItems.length" class="content-section">
              <h2>Game Media</h2>

              <div class="media-viewer">
                <video
                  v-if="isVideo(selectedMedia)"
                  :key="selectedMedia.url"
                  :src="selectedMedia.url"
                  controls
                  class="media-main"
                ></video>

                <img
                  v-else
                  :src="selectedMedia.url"
                  :alt="selectedMedia.caption || game.name"
                  class="media-main"
                />
              </div>

              <div class="media-thumbnails">
                <button
                  v-for="media in mediaItems"
                  :key="media.id"
                  class="media-thumb"
                  :class="{ active: selectedMedia.id === media.id }"
                  @click="selectedMedia = media"
                >
                  <img
                    :src="media.thumbnail_url || media.url"
                    :alt="media.caption || game.name"
                  />
                  <span v-if="isVideo(media)" class="video-indicator">▶</span>
                </button>
              </div>
            </section>

            <section v-if="game.tags?.length" class="content-section">
              <h2>Popular Tags</h2>
              <div class="tag-list">
                <span v-for="tag in game.tags" :key="tag.id" class="game-tag">
                  {{ tag.name }}
                </span>
              </div>
            </section>

            <section v-if="game.requirements?.length" class="content-section">
              <h2>System Requirements</h2>

              <div
                v-for="requirement in game.requirements"
                :key="requirement.id"
                class="requirements-block"
              >
                <h3>
                  {{ requirement.requirement_type === 'recommended' ? 'Recommended' : 'Minimum' }}
                  <span v-if="requirement.platform"> - {{ requirement.platform }}</span>
                </h3>

                <div class="requirements-grid">
                  <div v-if="requirement.operating_system">
                    <span>OS</span>
                    <p>{{ requirement.operating_system }}</p>
                  </div>
                  <div v-if="requirement.processor">
                    <span>Processor</span>
                    <p>{{ requirement.processor }}</p>
                  </div>
                  <div v-if="requirement.memory">
                    <span>Memory</span>
                    <p>{{ requirement.memory }}</p>
                  </div>
                  <div v-if="requirement.graphics">
                    <span>Graphics</span>
                    <p>{{ requirement.graphics }}</p>
                  </div>
                  <div v-if="requirement.direct_x">
                    <span>DirectX</span>
                    <p>{{ requirement.direct_x }}</p>
                  </div>
                  <div v-if="requirement.storage">
                    <span>Storage</span>
                    <p>{{ requirement.storage }}</p>
                  </div>
                  <div v-if="requirement.additional_notes">
                    <span>Additional Notes</span>
                    <p>{{ requirement.additional_notes }}</p>
                  </div>
                </div>
              </div>
            </section>
          </div>

          <aside class="purchase-column">
            <div class="purchase-card">
              <h2>Buy {{ game.name }}</h2>

              <div class="price-area">
                <span v-if="hasDiscount" class="discount-badge">
                  -{{ discountPercent }}%
                </span>

                <div class="price-values">
                  <span v-if="hasDiscount" class="old-price">
                    {{ formatPrice(game.price) }}
                  </span>
                  <strong v-if="!game.is_free">
                    {{ formatPrice(currentPrice) }}
                  </strong>
                  <strong v-else>Free to Play</strong>
                </div>
              </div>

              <button class="purchase-button" disabled>
                {{ game.is_free ? 'Get Game - Coming Soon' : 'Purchase - Coming Soon' }}
              </button>

              <p class="purchase-note">
                Fitur pembelian game sedang dalam pengembangan.
              </p>
            </div>

            <div class="quick-info-card">
              <h3>Game Details</h3>

              <div class="quick-info-row">
                <span>Title</span>
                <strong>{{ game.name }}</strong>
              </div>

              <div class="quick-info-row">
                <span>Developer</span>
                <strong>{{ game.developer || '-' }}</strong>
              </div>

              <div class="quick-info-row">
                <span>Publisher</span>
                <strong>{{ game.publisher || '-' }}</strong>
              </div>

              <div class="quick-info-row">
                <span>Release</span>
                <strong>{{ formatReleaseDate(game.release_date) }}</strong>
              </div>

              <div v-if="game.genres?.length" class="quick-genres">
                <span>Genres</span>
                <NuxtLink
                  v-for="genre in game.genres"
                  :key="genre.id"
                  :to="`/games?genre=${genre.slug}`"
                >
                  {{ genre.name }}
                </NuxtLink>
              </div>
            </div>

            <NuxtLink to="/games" class="store-link">
              Browse More Games
            </NuxtLink>
          </aside>
        </section>
      </template>
    </main>

    <TheFooter />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'

interface GameGenre {
  id: number
  name: string
  slug: string
}

interface GameTag {
  id: number
  name: string
  slug: string
}

interface GameMedia {
  id: number
  media_type: string
  url: string
  thumbnail_url: string
  caption: string
  sort_order: number
  is_primary: boolean
}

interface GameRequirement {
  id: number
  platform: string
  requirement_type: string
  operating_system: string
  processor: string
  memory: string
  graphics: string
  direct_x: string
  storage: string
  additional_notes: string
}

interface Game {
  id: number
  name: string
  slug: string
  short_description: string
  description: string
  developer: string
  publisher: string
  release_date: string | null
  price: number
  discount_price: number
  currency: string
  is_free: boolean
  cover_image_url: string
  header_image_url: string
  rating_average: number
  rating_count: number
  genres: GameGenre[]
  tags: GameTag[]
  media: GameMedia[]
  requirements: GameRequirement[]
}

interface GameDetailResponse {
  data: Game
}

const route = useRoute()
const api = useApi()

const game = ref<Game | null>(null)
const loading = ref(true)
const error = ref('')
const selectedMedia = ref<GameMedia | null>(null)

const fallbackImage = 'https://placehold.co/800x450?text=DukaMarket'

const mediaItems = computed(() => {
  if (!game.value?.media) return []
  return [...game.value.media].sort((a, b) => a.sort_order - b.sort_order)
})

const hasDiscount = computed(() => {
  if (!game.value || game.value.is_free) return false
  return game.value.discount_price > 0 &&
    game.value.discount_price < game.value.price
})

const currentPrice = computed(() => {
  if (!game.value) return 0
  return hasDiscount.value ? game.value.discount_price : game.value.price
})

const discountPercent = computed(() => {
  if (!game.value || !hasDiscount.value) return 0
  return Math.round(
    ((game.value.price - game.value.discount_price) / game.value.price) * 100
  )
})

function formatPrice(value: number) {
  return new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency: game.value?.currency || 'IDR',
    maximumFractionDigits: 0
  }).format(value)
}

function formatReleaseDate(value: string | null) {
  if (!value) return 'Coming Soon'

  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value

  return new Intl.DateTimeFormat('id-ID', {
    day: 'numeric',
    month: 'long',
    year: 'numeric'
  }).format(date)
}

function isVideo(media: GameMedia | null) {
  return media?.media_type === 'video' || media?.media_type === 'trailer'
}

function handleImageError(event: Event) {
  const image = event.target as HTMLImageElement
  if (image.src !== fallbackImage) {
    image.src = fallbackImage
  }
}

async function loadGame() {
  loading.value = true
  error.value = ''
  game.value = null
  selectedMedia.value = null

  try {
    const slug = String(route.params.slug || '')

    const response = await api.apiFetch<GameDetailResponse>(
      `/games/${encodeURIComponent(slug)}`
    )

    game.value = response.data

    if (mediaItems.value.length) {
      selectedMedia.value =
        mediaItems.value.find(item => item.is_primary) || mediaItems.value[0]
    }
  } catch (err: any) {
    error.value = err?.data?.message || err?.message || 'Gagal memuat detail game.'
  } finally {
    loading.value = false
  }
}

onMounted(loadGame)

watch(
  () => route.params.slug,
  () => loadGame()
)
</script>

<style scoped>
.game-detail-page {
  min-height: 100vh;
  background: #1b2838;
  color: #c7d5e0;
}

.detail-container {
  width: min(1200px, calc(100% - 40px));
  margin: 0 auto;
  padding: 32px 0 80px;
}

.breadcrumb {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  margin-bottom: 18px;
  color: #8f98a0;
  font-size: 13px;
}

.breadcrumb a {
  color: #66c0f4;
  text-decoration: none;
}

.breadcrumb a:hover {
  color: #fff;
}

.game-title {
  margin: 0 0 24px;
  color: #fff;
  font-size: clamp(26px, 4vw, 36px);
  font-weight: 700;
}

.hero-section {
  display: grid;
  grid-template-columns: minmax(0, 2fr) minmax(260px, 1fr);
  gap: 20px;
  align-items: start;
  margin-bottom: 36px;
}

.hero-image {
  overflow: hidden;
  background: #101822;
  aspect-ratio: 16 / 9;
}

.hero-image img {
  display: block;
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.game-summary {
  min-width: 0;
  padding: 0 0 14px;
  background: #16202d;
}

.summary-cover {
  display: block;
  width: 100%;
  aspect-ratio: 16 / 9;
  object-fit: cover;
  background: #101822;
}

.summary-description {
  padding: 16px 16px 8px;
  margin: 0;
  color: #c7d5e0;
  font-size: 14px;
  line-height: 1.6;
}

.summary-info {
  padding: 8px 16px;
}

.summary-info > div,
.quick-info-row {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  padding: 9px 0;
  border-bottom: 1px solid #263747;
  font-size: 12px;
}

.summary-info span,
.quick-info-row span {
  color: #8f98a0;
}

.summary-info strong,
.quick-info-row strong {
  color: #c7d5e0;
  text-align: right;
  font-weight: 500;
}

.rating-box {
  display: flex;
  flex-direction: column;
  gap: 5px;
  padding: 14px 16px 0;
}

.rating-box > span {
  color: #8f98a0;
  font-size: 10px;
  font-weight: 700;
  letter-spacing: 1px;
}

.rating-box strong {
  color: #66c0f4;
  font-size: 20px;
}

.rating-box small {
  color: #8f98a0;
}

.detail-layout {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 300px;
  gap: 28px;
  align-items: start;
}

.main-column {
  min-width: 0;
}

.content-section {
  margin-bottom: 32px;
  padding: 24px;
  background: #16202d;
}

.content-section h2 {
  margin: 0 0 18px;
  padding-bottom: 12px;
  border-bottom: 1px solid #2a475e;
  color: #fff;
  font-size: 20px;
  font-weight: 600;
}

.game-description {
  margin: 0;
  color: #c7d5e0;
  font-size: 14px;
  line-height: 1.9;
  white-space: pre-line;
}

.media-viewer {
  overflow: hidden;
  background: #0e1721;
  aspect-ratio: 16 / 9;
}

.media-main {
  display: block;
  width: 100%;
  height: 100%;
  object-fit: contain;
}

.media-thumbnails {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  margin-top: 12px;
}

.media-thumb {
  position: relative;
  width: 112px;
  height: 64px;
  padding: 0;
  overflow: hidden;
  border: 2px solid transparent;
  background: #0e1721;
  cursor: pointer;
}

.media-thumb.active {
  border-color: #66c0f4;
}

.media-thumb img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.video-indicator {
  position: absolute;
  inset: 0;
  display: grid;
  place-items: center;
  color: white;
  background: #0006;
}

.tag-list {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.game-tag {
  padding: 7px 12px;
  border-radius: 3px;
  color: #67c1f5;
  background: #29445a;
  font-size: 12px;
}

.requirements-block + .requirements-block {
  margin-top: 24px;
  padding-top: 20px;
  border-top: 1px solid #2a475e;
}

.requirements-block h3 {
  margin: 0 0 16px;
  color: #66c0f4;
  font-size: 15px;
}

.requirements-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 16px;
}

.requirements-grid > div span {
  color: #8f98a0;
  font-size: 11px;
  text-transform: uppercase;
}

.requirements-grid p {
  margin: 5px 0 0;
  color: #c7d5e0;
  font-size: 13px;
  line-height: 1.6;
}

.purchase-column {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.purchase-card,
.quick-info-card {
  padding: 20px;
  background: #16202d;
}

.purchase-card h2,
.quick-info-card h3 {
  margin: 0 0 18px;
  color: #fff;
  font-size: 17px;
}

.price-area {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 14px;
  background: #0e1721;
}

.discount-badge {
  padding: 7px 9px;
  color: #beee11;
  background: #4c6b22;
  font-size: 17px;
  font-weight: 700;
}

.price-values {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 3px;
}

.price-values strong {
  color: #beee11;
  font-size: 18px;
}

.old-price {
  color: #73808c;
  font-size: 12px;
  text-decoration: line-through;
}

.purchase-button {
  width: 100%;
  margin-top: 14px;
  padding: 13px;
  border: 0;
  border-radius: 2px;
  color: #b8d9ec;
  background: #315b75;
  font-size: 14px;
  font-weight: 700;
  cursor: not-allowed;
  opacity: .75;
}

.purchase-note {
  margin: 12px 0 0;
  color: #8f98a0;
  font-size: 11px;
  line-height: 1.5;
}

.quick-info-card h3 {
  padding-bottom: 12px;
  border-bottom: 1px solid #2a475e;
}

.quick-genres {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding-top: 14px;
}

.quick-genres > span {
  color: #8f98a0;
  font-size: 12px;
}

.quick-genres a {
  color: #66c0f4;
  font-size: 13px;
  text-decoration: none;
}

.quick-genres a:hover {
  color: #fff;
}

.store-link,
.back-button {
  display: block;
  padding: 13px;
  color: #c7d5e0;
  background: #263e53;
  text-align: center;
  text-decoration: none;
  font-size: 13px;
}

.store-link:hover,
.back-button:hover {
  background: #315b75;
}

.loading-state {
  padding: 30px 0;
}

.skeleton {
  border-radius: 3px;
  background: linear-gradient(90deg, #263747 25%, #344b60 50%, #263747 75%);
  background-size: 200% 100%;
  animation: loading 1.5s infinite;
}

.skeleton-title {
  width: 35%;
  height: 34px;
  margin-bottom: 24px;
}

.skeleton-hero {
  height: 360px;
  margin-bottom: 24px;
}

.skeleton-content {
  height: 220px;
}

.error-state {
  padding: 100px 20px;
  text-align: center;
}

.error-state h2 {
  color: #fff;
}

.error-state p {
  margin-bottom: 24px;
  color: #8f98a0;
}

.back-button {
  width: fit-content;
  margin: 0 auto;
}

@keyframes loading {
  to {
    background-position: -200% 0;
  }
}

@media (max-width: 850px) {
  .hero-section {
    grid-template-columns: 1fr;
  }

  .game-summary {
    display: grid;
    grid-template-columns: 180px 1fr;
  }

  .summary-cover {
    grid-row: span 3;
    height: 100%;
  }

  .summary-info {
    grid-column: 2;
  }

  .rating-box {
    grid-column: 2;
  }

  .detail-layout {
    grid-template-columns: 1fr;
  }

  .purchase-column {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .store-link {
    grid-column: 1 / -1;
  }
}

@media (max-width: 560px) {
  .detail-container {
    width: calc(100% - 24px);
    padding-top: 22px;
  }

  .game-summary {
    display: block;
  }

  .summary-cover {
    aspect-ratio: 16 / 9;
  }

  .purchase-column {
    display: flex;
  }

  .content-section {
    padding: 17px;
  }

  .requirements-grid {
    grid-template-columns: 1fr;
  }

  .media-thumb {
    width: 88px;
    height: 52px;
  }
}
</style>