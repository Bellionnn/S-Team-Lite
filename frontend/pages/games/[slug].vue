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
        <h2>{{ t('gameDetail.notFound') }}</h2>
        <p>{{ error }}</p>
        <NuxtLink to="/games" class="back-button">{{ t('gameDetail.backToStore') }}</NuxtLink>
      </div>

      <template v-else-if="game">
        <div class="breadcrumb">
          <NuxtLink to="/">{{ t('gameDetail.store') }}</NuxtLink>
          <span>/</span>
          <NuxtLink to="/games">{{ t('gameDetail.games') }}</NuxtLink>
          <span>/</span>
          <span>{{ game.name }}</span>
        </div>

        <h1 class="game-title">{{ game.name }}</h1>

        <section class="hero-section">
          <div class="hero-media-column">
            <div class="hero-image">
              <img
                :src="game.header_image_url || game.cover_image_url || fallbackImage"
                :alt="game.name"
                @error="handleImageError"
              />

              <div v-if="owned" class="owned-badge">
                {{ t('owned') }}
              </div>
            </div>

            <div v-if="mediaItems.length" class="hero-media-thumbnails">
              <button
                v-for="media in mediaItems"
                :key="media.id"
                type="button"
                class="media-thumb"
:class="{ active: selectedMedia?.id === media.id }"
                @click="selectedMedia = media"
              >
                <img
                  :src="media.thumbnail_url || media.url"
                  :alt="media.caption || game.name"
                />
                <span v-if="isVideo(media)" class="video-indicator">▶</span>
              </button>
            </div>
          </div>

          <aside class="game-summary">
            <p class="summary-description">
              {{ game.short_description || game.description || t('gameDetail.fallbackDescription') }}
            </p>

            <div class="summary-info">
              <div>
                <span>{{ t('gameDetail.developer') }}</span>
                <strong>{{ game.developer || '-' }}</strong>
              </div>
              <div>
                <span>{{ t('gameDetail.publisher') }}</span>
                <strong>{{ game.publisher || '-' }}</strong>
              </div>
              <div>
                <span>{{ t('releaseDate') }}</span>
                <strong>{{ formatReleaseDate(game.release_date) }}</strong>
              </div>
              <div>
                <span>{{ t('gameDetail.platform') }}</span>
            <strong>{{ game.platforms?.map(platformLabel).join(', ') || '—' }}</strong>
              </div>
            </div>

            <div class="rating-box">
              <span>{{ t('gameDetail.userRating') }}</span>
<strong>{{ formatRating(game.rating_average, game.rating_count) }}</strong>
              <small v-if="game.rating_count">{{ formatNumber(game.rating_count) }} {{ t('gameDetail.ratings') }}</small>
            </div>
          </aside>
        </section>

        <section class="purchase-strip">
          <div class="purchase-card">
            <div class="purchase-heading">
              <span>{{ t('gameDetail.purchase') }}</span>
              <h2>{{ game.name }}</h2>
            </div>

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
                <strong v-else>{{ t('freeToPlay') }}</strong>
              </div>
            </div>

            <div class="purchase-actions">
              <button
                type="button"
                class="purchase-button"
:disabled="addingToCart || cartAdded || owned"
                @click="addToCart"
              >
{{ owned ? t('gameDetail.owned') : cartAdded ? t('gameDetail.inCart') : addingToCart ? t('gameDetail.addingToCart') : t('gameDetail.addToCart') }}
              </button>

              <button
                type="button"
                class="wishlist-button"
                :class="{ 'is-added': game && wishlistStore.isInWishlist(game.id) }"
                :aria-pressed="game ? wishlistStore.isInWishlist(game.id) : false"
:disabled="wishlistStore.isLoading || wishlistStore.pending"
@click="wishlistStore.toggleWishlist(game!)"
              >
                <svg
                  viewBox="0 0 24 24"
                  fill="none"
                  stroke="currentColor"
                  stroke-width="1.8"
                  aria-hidden="true"
                >
                  <path d="M20.8 4.6a5.5 5.5 0 0 0-7.8 0L12 5.7l-1.1-1.1a5.5 5.5 0 0 0-7.8 7.8l1.1 1.1L12 21l7.8-7.5 1.1-1.1a5.5 5.5 0 0 0-.1-7.8Z" />
                </svg>
                <span>
                  {{ wishlistStore.isInWishlist(game.id)
                    ? t('gameDetail.onWishlist')
                    : t('gameDetail.addToWishlist') }}
                </span>
              </button>

              <p class="purchase-note">
                {{ cartMessage || t('gameDetail.cartNote') }}
              </p>

              <NuxtLink
                v-if="cartAdded"
                to="/game-cart"
                class="view-cart-link"
              >
                {{ t('gameDetail.viewCart') }}
              </NuxtLink>
            </div>
          </div>
        </section>

        <section class="detail-layout">
          <div class="main-column">
            <section class="content-section">
              <h2>{{ t('gameDetail.about') }}</h2>
              <p class="game-description">
                {{ game.description || game.short_description || t('noDescription') }}
              </p>
            </section>

            <section class="content-section reviews-section">
              <h2>{{ t('userReviews') }}</h2>

              <div class="review-summary">
<strong>{{ formatRating(game.rating_average, game.rating_count) }}</strong>
                <span v-if="game.rating_count">{{ formatNumber(game.rating_count) }} {{ t('reviews') }}</span>
              </div>

              <div v-if="authStore.isAuthenticated" class="review-form">
                <h3>{{ myReview ? t('gameDetail.editReview') : t('gameDetail.writeReview') }}</h3>

                <label for="review-rating">{{ t('gameDetail.yourRating') }}</label>
                <select id="review-rating" v-model.number="reviewRating">
                  <option :value="5">{{ t('gameDetail.ratingExcellent') }}</option>
                  <option :value="4">{{ t('gameDetail.ratingVeryGood') }}</option>
                  <option :value="3">{{ t('gameDetail.ratingGood') }}</option>
                  <option :value="2">{{ t('gameDetail.ratingFair') }}</option>
                  <option :value="1">{{ t('gameDetail.ratingPoor') }}</option>
                </select>

                <label for="review-text">{{ t('gameDetail.yourReview') }}</label>
                <textarea
                  id="review-text"
                  v-model="reviewText"
                  maxlength="5000"
                  rows="5"
                  :placeholder="t('gameDetail.reviewPlaceholder')"
                ></textarea>

                <div class="review-form-footer">
                  <small>{{ reviewCharacters }}</small>
                  <button
                    type="button"
                    :disabled="submittingReview || !reviewText.trim()"
                    @click="submitReview"
                  >
                    {{ submittingReview ? t('gameDetail.submitting') : myReview ? t('gameDetail.updateReview') : t('gameDetail.submitReview') }}
                  </button>
                </div>
                <p v-if="reviewMessage" class="review-message">{{ reviewMessage }}</p>
              </div>

              <p v-else class="review-login-note">
                <NuxtLink to="/login">{{ t('header.signIn') }}</NuxtLink> {{ t('gameDetail.loginToReview') }}
              </p>

              <p v-if="reviewsLoading" class="review-empty">{{ t('gameDetail.loadingReviews') }}</p>
              <p v-else-if="reviewsError" class="review-empty">{{ reviewsError }}</p>
              <p v-else-if="!reviews.length" class="review-empty">
                {{ t('noReviewsForGame') }}
              </p>

              <article v-for="review in reviews" :key="review.id" class="review-card">
                <div class="review-user">
                  <img
                    v-if="review.user.avatar"
                    :src="review.user.avatar"
                    alt=""
                  />
                  <div v-else class="review-avatar-placeholder">
                    {{ (review.user.display_name || review.user.name || 'U').charAt(0).toUpperCase() }}
                  </div>
                  <div>
                    <strong>{{ review.user.display_name || review.user.name }}</strong>
                    <small>{{ formatReviewDate(review.created_at) }}</small>
                  </div>
                </div>

                <div class="review-stars" :aria-label="reviewStarsLabel(review.rating)">
                  {{ '★'.repeat(review.rating) }}{{ '☆'.repeat(5 - review.rating) }}
                </div>
                <p class="review-text">{{ review.review_text }}</p>

                <button
                  v-if="authStore.user?.id === review.user.id"
                  type="button"
                  class="review-delete-button"
                  @click="deleteReview(review.id)"
                >
                  {{ t('gameDetail.deleteMyReview') }}
                </button>
              </article>
            </section>

            <section v-if="mediaItems.length" class="content-section">
              <h2>{{ t('gameDetail.gameMedia') }}</h2>

              <div class="media-viewer">
                <video
                  v-if="isVideo(selectedMedia)"
:key="selectedMedia?.url"
:src="selectedMedia?.url"
                  controls
                  class="media-main"
                ></video>

                <img
                  v-else
:src="selectedMedia?.url"
:alt="selectedMedia?.caption || game.name"
                  class="media-main"
                />
              </div>

              <div class="media-thumbnails">
                <button
                  v-for="media in mediaItems"
                  :key="media.id"
                  class="media-thumb"
:class="{ active: selectedMedia?.id === media.id }"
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
              <h2>{{ t('gameDetail.popularTags') }}</h2>
              <div class="tag-list">
                <span v-for="tag in game.tags" :key="tag.id" class="game-tag">
                  {{ tag.name }}
                </span>
              </div>
            </section>

            <section v-if="game.requirements?.length" class="content-section">
              <h2>{{ t('gameDetail.systemRequirements') }}</h2>

              <div
                v-for="requirement in game.requirements"
                :key="requirement.id"
                class="requirements-block"
              >
                <h3>
                  {{ requirement.requirement_type === 'recommended' ? t('gameDetail.recommended') : t('gameDetail.minimum') }}
                  <span v-if="requirement.platform"> - {{ requirement.platform }}</span>
                </h3>

                <div class="requirements-grid">
                  <div v-if="requirement.operating_system">
                    <span>{{ t('gameDetail.os') }}</span>
                    <p>{{ requirement.operating_system }}</p>
                  </div>
                  <div v-if="requirement.processor">
                    <span>{{ t('gameDetail.processor') }}</span>
                    <p>{{ requirement.processor }}</p>
                  </div>
                  <div v-if="requirement.memory">
                    <span>{{ t('gameDetail.memory') }}</span>
                    <p>{{ requirement.memory }}</p>
                  </div>
                  <div v-if="requirement.graphics">
                    <span>{{ t('gameDetail.graphics') }}</span>
                    <p>{{ requirement.graphics }}</p>
                  </div>
                  <div v-if="requirement.direct_x">
                    <span>{{ t('gameDetail.directX') }}</span>
                    <p>{{ requirement.direct_x }}</p>
                  </div>
                  <div v-if="requirement.storage">
                    <span>{{ t('gameDetail.storage') }}</span>
                    <p>{{ requirement.storage }}</p>
                  </div>
                  <div v-if="requirement.additional_notes">
                    <span>{{ t('gameDetail.additionalNotes') }}</span>
                    <p>{{ requirement.additional_notes }}</p>
                  </div>
                </div>
              </div>
            </section>
          </div>

          <aside class="purchase-column">

            <div class="quick-info-card">
              <h3>{{ t('gameDetail.gameDetails') }}</h3>

              <div class="quick-info-row">
                <span>{{ t('gameDetail.title') }}</span>
                <strong>{{ game.name }}</strong>
              </div>

              <div class="quick-info-row">
                <span>{{ t('gameDetail.developer') }}</span>
                <strong>{{ game.developer || '-' }}</strong>
              </div>

              <div class="quick-info-row">
                <span>{{ t('gameDetail.publisher') }}</span>
                <strong>{{ game.publisher || '-' }}</strong>
              </div>

              <div class="quick-info-row">
                <span>{{ t('gameDetail.release') }}</span>
                <strong>{{ formatReleaseDate(game.release_date) }}</strong>
              </div>

              <div v-if="game.genres?.length" class="quick-genres">
                <span>{{ t('gameDetail.genres') }}</span>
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
              {{ t('browseGames') }}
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
import { useWishlistStore } from '~/stores/wishlist'
import { useAuthStore } from '~/stores/auth'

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
  platforms?: string[]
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
  is_owned?: boolean
}

interface GameDetailResponse {
  data: Game
}

interface GameReview {
  id: number
  game_id: number
  rating: number
  review_text: string
  created_at: string
  updated_at: string
  user: {
    id: number
    name: string
    display_name: string
    avatar: string
  }
}

interface GameReviewsResponse {
  data: GameReview[]
}

const route = useRoute()
const api = useApi()
const wishlistStore = useWishlistStore()
const authStore = useAuthStore()
const toast = useToast()

const game = ref<Game | null>(null)
const loading = ref(true)
const error = ref('')
const selectedMedia = ref<GameMedia | null>(null)
const addingToCart = ref(false)
const cartMessage = ref('')
const cartAdded = ref(false)
const owned = ref(false)
const { formatRating, formatNumber, platformLabel, locale } = useFormat()
const reviews = ref<GameReview[]>([])
const reviewsLoading = ref(false)
const reviewsError = ref('')
const reviewRating = ref(5)
const reviewText = ref('')
const submittingReview = ref(false)
const reviewMessage = ref('')

const { t } = useLanguage()

// Menentukan review milik akun yang sedang login.
const myReview = computed(() =>
  reviews.value.find(review => review.user.id === authStore.user?.id)
)

const reviewCharacters = computed(() =>
  t('gameDetail.characters').replace('{count}', String(reviewText.value.length))
)

const fallbackImage = 'https://placehold.co/800x450?text=[GS] Game Store'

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
  if (!value) return t('catalog.comingSoon')

  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value

  return new Intl.DateTimeFormat(locale.value, {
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

async function addToCart() {
  if (!game.value || addingToCart.value || cartAdded.value || owned.value) return

  if (!authStore.isAuthenticated) {
    await navigateTo('/login')
    return
  }

  addingToCart.value = true
  cartMessage.value = ''

  try {
    await api.post('/game-cart', { game_id: game.value.id })
    const message = t('gameDetail.addCartSuccess')
    cartMessage.value = message
    cartAdded.value = true
    toast.success(message)
  } catch (err: any) {
    if (err?.response?.status === 409) {
      owned.value = err.data?.message === 'Game ini sudah ada di Library kamu'
      cartAdded.value = err.data?.message === 'Game ini sudah ada di keranjang'
    }
    const message = owned.value ? t('gameDetail.owned') : cartAdded.value ? t('gameDetail.inCart') : t('gameDetail.addCartError')

    cartMessage.value = message
    toast.error(message)
  } finally {
    addingToCart.value = false
  }
}

// Mengambil daftar review untuk game yang sedang dibuka.
async function loadReviews() {
  reviewsLoading.value = true
  reviewsError.value = ''

  try {
    const slug = String(route.params.slug || '')
    const response = await api.apiFetch<GameReviewsResponse>(
      `/games/${encodeURIComponent(slug)}/reviews`
    )
    reviews.value = response.data || []

    if (myReview.value) {
      reviewRating.value = myReview.value.rating
      reviewText.value = myReview.value.review_text
    } else {
      reviewRating.value = 5
      reviewText.value = ''
    }
  } catch (err: any) {
    reviewsError.value = err?.data?.message || t('gameDetail.loadReviewsError')
  } finally {
    reviewsLoading.value = false
  }
}

// Mengubah tanggal review menjadi format lokal.
function formatReviewDate(value: string) {
  if (!value) return ''
  return new Intl.DateTimeFormat(locale.value, {
    day: 'numeric',
    month: 'long',
    year: 'numeric'
  }).format(new Date(value))
}

// Label aksesibilitas untuk bintang rating review.
function reviewStarsLabel(rating: number) {
  return t('gameDetail.starsAria').replace('{rating}', String(rating))
}

// Mengirim review baru atau memperbarui review yang sudah ada.
async function submitReview() {
  if (!authStore.isAuthenticated) {
    await navigateTo('/login')
    return
  }

  if (!reviewText.value.trim() || submittingReview.value) return

  submittingReview.value = true
  reviewMessage.value = ''

  try {
    await api.apiFetch(
      `/games/${encodeURIComponent(String(route.params.slug || ''))}/reviews`,
      {
        method: 'POST',
        body: {
          rating: reviewRating.value,
          review_text: reviewText.value.trim()
        }
      }
    )

    toast.success(t('gameDetail.reviewSaved'))
    await loadGame()
  } catch (err: any) {
    reviewMessage.value =
      err?.data?.message || t('gameDetail.reviewSaveError')
    toast.error(reviewMessage.value)
  } finally {
    submittingReview.value = false
  }
}

// Menghapus review milik akun yang sedang login.
async function deleteReview(reviewID: number) {
  if (!confirm(t('gameDetail.deleteConfirm'))) return

  try {
    await api.apiFetch(`/game-reviews/${reviewID}`, {
      method: 'DELETE'
    })
    toast.success(t('gameDetail.reviewDeleted'))
    await loadGame()
  } catch (err: any) {
    toast.error(err?.data?.message || t('gameDetail.reviewDeleteError'))
  }
}

async function loadGame() {
  loading.value = true
  error.value = ''
  game.value = null
  selectedMedia.value = null
  owned.value = false

  try {
    const slug = String(route.params.slug || '')

    const response = await api.apiFetch<GameDetailResponse>(
      `/games/${encodeURIComponent(slug)}`
    )

    game.value = response.data
    owned.value = response.data?.is_owned || false
    await loadReviews()

    if (mediaItems.value.length) {
      selectedMedia.value =
        mediaItems.value.find(item => item.is_primary) || mediaItems.value[0]
    }
  } catch (err: any) {
    error.value = err?.data?.message || err?.message || t('gameDetail.loadGameError')
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  loadGame()

  if (authStore.isAuthenticated) {
    void wishlistStore.fetchWishlist()
  }
})

watch(
  () => route.params.slug,
  () => loadGame()
)
</script>

<style scoped>
.game-detail-page {
  min-height: 100vh;
  color: #121212;
  background-color: #F5F4EE;
  background-image:
    radial-gradient(circle, rgba(18, 18, 18, 0.24) 1.6px, transparent 1.9px),
    radial-gradient(circle at 85% 10%, rgba(220, 20, 60, 0.14), transparent 30%);
  background-size: 12px 12px, auto;
  background-position: center;
  background-attachment: fixed;
  background-repeat: repeat, no-repeat;
}

.detail-container {
  width: min(1100px, calc(100% - 40px));
  margin: 0 auto;
  padding: 28px 0 72px;
}

.breadcrumb {
  margin-bottom: 16px;
  color: #777;
  font-size: 12px;
  font-weight: 700;
}

.breadcrumb a {
  color: #DC143C;
  font-weight: 900;
  text-decoration: none;
}

.breadcrumb a:hover {
  text-decoration: underline;
}

.game-title {
  margin: 0 0 22px;
  padding-bottom: 12px;
  color: #121212;
  border-bottom: 4px solid #DC143C;
  font-size: clamp(28px, 4vw, 38px);
  font-weight: 1000;
  line-height: 1.2;
  letter-spacing: -1px;
  text-transform: uppercase;
}

.hero-section {
  display: grid;
  grid-template-columns: minmax(0, 2fr) minmax(260px, 1fr);
  align-items: start;
  gap: 16px;
  margin-bottom: 24px;
}

.hero-media-column {
  min-width: 0;
}

.hero-image {
  width: 100%;
  aspect-ratio: 16 / 9;
  overflow: hidden;
  background: #121212;
  border: 3px solid #121212;
  box-shadow: 7px 7px 0 #DC143C;
}

.hero-image img {
  display: block;
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.owned-badge {
  position: absolute;
  top: 12px;
  right: 12px;
  padding: 6px 12px;
  background: #28733b;
  color: #fff;
  font-size: 12px;
  font-weight: 900;
  text-transform: uppercase;
  border: 2px solid #121212;
  box-shadow: 3px 3px 0 #121212;
  z-index: 10;
}

.hero-media-thumbnails {
  display: flex;
  gap: 8px;
  margin-top: 8px;
  overflow-x: auto;
  padding-bottom: 5px;
}

.hero-media-thumbnails button {
  position: relative;
  flex: 0 0 112px;
  height: 64px;
  overflow: hidden;
  padding: 0;
  border: 0;
  background: #121212;
  cursor: pointer;
  opacity: .72;
}

.hero-media-thumbnails button:hover {
  opacity: 1;
}

.hero-media-thumbnails img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.game-summary {
  min-width: 0;
  padding: 18px;
  color: #121212;
  background: #fff;
  border: 2px solid #121212;
  box-shadow: 5px 5px 0 #121212;
}

.summary-description {
  margin: 0 0 16px;
  color: #c6d4df;
  font-size: 13px;
  line-height: 1.55;
}

.summary-info {
  display: grid;
  gap: 10px;
  padding-top: 12px;
  border-top: 1px solid rgba(199, 213, 224, .12);
}

.summary-info > div {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  font-size: 12px;
}

.summary-info span {
  color: #777;
  font-weight: 700;
}

.summary-info strong {
  color: #121212;
  text-align: right;
  font-weight: 800;
}

.rating-box {
  display: grid;
  gap: 4px;
  margin-top: 16px;
  padding: 14px;
  background: #F5F4EE;
  border: 2px solid #121212;
  box-shadow: 3px 3px 0 #DC143C;
}

.rating-box h3 {
  margin: 0 0 8px;
  color: #DC143C;
  font-size: 11px;
  font-weight: 900;
  letter-spacing: .06em;
}

.rating-box strong {
  color: #DC143C;
  font-size: 22px;
  font-weight: 1000;
}

.purchase-strip {
  margin: 22px 0 30px;
}

.purchase-strip .purchase-card {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 180px minmax(230px, 260px);
  align-items: center;
  gap: 20px;
  padding: 20px;
  color: #121212;
  background: #fff;
  border: 2px solid #121212;
  box-shadow: 6px 6px 0 #DC143C;
}

.purchase-heading span {
  display: block;
  margin-bottom: 7px;
  color: #DC143C;
  font-size: 11px;
  font-weight: 900;
  letter-spacing: .1em;
  text-transform: uppercase;
}

.purchase-heading h2 {
  margin: 0;
  color: #121212;
  font-size: 20px;
  font-weight: 1000;
  text-transform: uppercase;
}

.price-area {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 10px;
  min-width: 0;
  padding: 12px;
  background: #F5F4EE;
  border: 2px solid #121212;
}

.discount-badge {
  padding: 6px 9px;
  color: #fff;
  background: #DC143C;
  border: 2px solid #121212;
  font-size: 14px;
  font-weight: 1000;
}

.price-values {
  display: grid;
  gap: 2px;
}

.old-price {
  color: #888;
  font-size: 11px;
  font-weight: 700;
  text-decoration: line-through;
}

.price-values strong {
  color: #121212;
  font-size: 18px;
  font-weight: 1000;
  white-space: nowrap;
}

.purchase-actions {
  display: grid;
  gap: 8px;
}

.purchase-button {
  width: 100%;
  min-height: 46px;
  padding: 10px 16px;
  border: 2px solid #121212;
  border-radius: 0;
  color: #fff;
  background: #DC143C;
  box-shadow: 4px 4px 0 #121212;
  font-size: 14px;
  font-weight: 1000;
  text-transform: uppercase;
  cursor: pointer;
  transition: transform .18s ease, box-shadow .18s ease, background .18s ease;
}

.purchase-button:hover {
  color: #fff;
  background: #121212;
  transform: translate(-2px, -2px);
  box-shadow: 6px 6px 0 #DC143C;
}

.purchase-button:disabled {
  cursor: wait;
  opacity: .65;
}

.wishlist-button {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  width: 100%;
  min-height: 40px;
  padding: 8px 12px;
  border: 2px solid #121212;
  border-radius: 0;
  color: #121212;
  background: #fff;
  font-size: 12px;
  font-weight: 900;
  cursor: pointer;
  transition: color .18s ease, background .18s ease, box-shadow .18s ease;
}

.wishlist-button:hover,
.wishlist-button.is-added {
  color: #fff;
  background: #DC143C;
  box-shadow: 3px 3px 0 #121212;
}

.wishlist-button svg {
  width: 16px;
  height: 16px;
}

.purchase-note {
  margin: 0;
  color: #666;
  font-size: 11px;
  line-height: 1.4;
}

.view-cart-link {
  color: #DC143C;
  font-size: 12px;
  font-weight: 900;
  text-decoration: none;
}

.view-cart-link:hover {
  color: #fff;
}

.detail-layout {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 280px;
  align-items: start;
  gap: 24px;
}

.main-column,
.purchase-column {
  min-width: 0;
}

.content-section {
  margin-bottom: 30px;
  padding: 18px;
  color: #121212;
  background: #fff;
  border: 2px solid #121212;
  box-shadow: 5px 5px 0 #121212;
}

.content-section h2 {
  margin: 0 0 18px;
  padding-bottom: 10px;
  border-bottom: 3px solid #DC143C;
  color: #121212;
  font-size: 19px;
  font-weight: 1000;
  text-transform: uppercase;
}

.game-description {
  margin: 0;
  color: #292929;
  font-size: 13px;
  line-height: 1.8;
  white-space: pre-line;
}

.media-viewer {
  width: 100%;
  overflow: hidden;
  background: #121212;
  border: 2px solid #121212;
}

.media-viewer img,
.media-viewer video {
  display: block;
  width: 100%;
  max-height: 520px;
  object-fit: contain;
}

.media-thumbnails {
  display: flex;
  gap: 8px;
  margin-top: 10px;
  overflow-x: auto;
}

.media-thumb {
  position: relative;
  flex: 0 0 120px;
  height: 68px;
  overflow: hidden;
  padding: 0;
  border: 2px solid #121212;
  background: #121212;
  cursor: pointer;
  opacity: .7;
  transition: opacity .18s ease, border-color .18s ease, transform .18s ease;
}

.media-thumb:hover,
.media-thumb.active {
  border-color: #DC143C;
  opacity: 1;
  transform: translateY(-2px);
}

.media-thumb img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.video-indicator {
  position: absolute;
  right: 6px;
  bottom: 6px;
  padding: 3px 6px;
  color: #fff;
  background: rgba(0, 0, 0, .75);
  font-size: 11px;
}

.tag-list {
  display: flex;
  flex-wrap: wrap;
  gap: 7px;
}

.game-tag {
  padding: 6px 10px;
  border: 1.5px solid #121212;
  border-radius: 0;
  color: #DC143C;
  background: #F5F4EE;
  font-size: 12px;
  font-weight: 900;
}

.requirements-block + .requirements-block {
  margin-top: 20px;
}

.requirements-block h3 {
  margin: 0 0 12px;
  padding-left: 9px;
  color: #DC143C;
  border-left: 4px solid #121212;
  font-size: 15px;
  font-weight: 1000;
  text-transform: uppercase;
}

.requirements-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.requirements-grid > div {
  min-width: 0;
  padding: 12px;
  background: #F5F4EE;
  border: 1.5px solid #121212;
}

.requirements-grid span {
  display: block;
  margin-bottom: 5px;
  color: #DC143C;
  font-size: 11px;
  font-weight: 900;
  text-transform: uppercase;
}

.requirements-grid p {
  margin: 0;
  color: #121212;
  font-size: 12px;
  line-height: 1.5;
  overflow-wrap: anywhere;
}

.purchase-column {
  display: grid;
  gap: 14px;
}

.quick-info-card {
  padding: 16px;
  color: #121212;
  background: #fff;
  border: 2px solid #121212;
  box-shadow: 4px 4px 0 #DC143C;
}

.quick-info-card h3 {
  margin: 0 0 14px;
  padding-bottom: 10px;
  border-bottom: 1px solid rgba(199, 213, 224, .12);
  color: #fff;
  font-size: 15px;
  font-weight: 500;
}

.quick-info-row {
  display: flex;
  justify-content: space-between;
  gap: 10px;
  margin-bottom: 11px;
  font-size: 12px;
}

.quick-info-row span {
  color: #777;
  font-weight: 700;
}

.quick-info-row strong {
  color: #121212;
  text-align: right;
  font-weight: 800;
}

.quick-genres {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-top: 14px;
}

.quick-genres a {
  padding: 5px 8px;
  color: #DC143C;
  background: #F5F4EE;
  border: 1px solid #121212;
  font-size: 11px;
  font-weight: 900;
  text-decoration: none;
}

.quick-genres a:hover {
  color: #fff;
  background: #DC143C;
}

.store-link {
  display: block;
  padding: 12px;
  color: #fff;
  background: #DC143C;
  border: 2px solid #121212;
  box-shadow: 3px 3px 0 #121212;
  font-size: 13px;
  font-weight: 900;
  text-align: center;
  text-decoration: none;
}

.store-link:hover {
  color: #fff;
  background: #121212;
}

.loading-state {
  display: grid;
  gap: 14px;
  padding: 30px 0;
}

.skeleton {
  border-radius: 2px;
  background: linear-gradient(90deg, #243447 25%, #2b4055 50%, #243447 75%);
  background-size: 200% 100%;
  animation: skeleton-loading 1.5s infinite;
}

.skeleton-title {
  width: 45%;
  height: 30px;
}

.skeleton-hero {
  width: 100%;
  aspect-ratio: 16 / 9;
}

.skeleton-content {
  width: 100%;
  height: 150px;
}

.error-state {
  padding: 50px 20px;
  color: #121212;
  text-align: center;
}

@keyframes skeleton-loading {
  to {
    background-position: -200% 0;
  }
}

.reviews-section {
  padding: 18px;
  color: #121212;
  background: #fff;
  border: 2px solid #121212;
  box-shadow: 5px 5px 0 #DC143C;
}

.review-summary {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 18px;
}

.review-summary strong {
  color: #DC143C;
  font-size: 25px;
  font-weight: 1000;
}

.review-summary span,
.review-empty,
.review-login-note {
  color: #666;
  font-size: 12px;
}

.review-form {
  display: grid;
  gap: 10px;
  margin-bottom: 22px;
  padding: 16px;
  background: #F5F4EE;
  border: 2px solid #121212;
}

.review-form h3 {
  margin: 0 0 4px;
  color: #121212;
  font-size: 16px;
  font-weight: 1000;
}

.review-form label {
  color: #121212;
  font-size: 12px;
  font-weight: 800;
}

.review-form select,
.review-form textarea {
  width: 100%;
  padding: 10px;
  border: 2px solid #121212;
  border-radius: 0;
  color: #121212;
  background: #fff;
  font: inherit;
  font-size: 13px;
}

.review-form textarea {
  resize: vertical;
}

.review-form-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.review-form-footer small {
  color: #666;
  font-size: 11px;
}

.review-form-footer button {
  padding: 10px 18px;
  border: 2px solid #121212;
  border-radius: 0;
  color: #fff;
  background: #DC143C;
  box-shadow: 3px 3px 0 #121212;
  font-weight: 900;
  cursor: pointer;
  transition: .18s ease;
}

.review-form-footer button:hover {
  background: #121212;
  box-shadow: 4px 4px 0 #DC143C;
}

.review-form-footer button:disabled {
  cursor: not-allowed;
  opacity: .5;
}

.review-message {
  margin: 0;
  color: #ffb4a8;
  font-size: 12px;
}

.review-login-note a {
  color: #DC143C;
  font-weight: 900;
}

.review-card {
  padding: 16px;
  margin-top: 12px;
  background: #F5F4EE;
  border: 1.5px solid #121212;
  box-shadow: 3px 3px 0 #121212;
}

.review-user {
  display: flex;
  align-items: center;
  gap: 10px;
}

.review-user img,
.review-avatar-placeholder {
  width: 38px;
  height: 38px;
  border-radius: 50%;
  object-fit: cover;
}

.review-avatar-placeholder {
  display: grid;
  place-items: center;
  color: #fff;
  background: #DC143C;
  border: 2px solid #121212;
  font-weight: 900;
}

.review-user strong {
  display: block;
  color: #121212;
  font-size: 13px;
  font-weight: 900;
}

.review-user small {
  color: #777;
  font-size: 11px;
}

.review-stars {
  margin-top: 10px;
  color: #DC143C;
  letter-spacing: 2px;
}

.review-text {
  margin: 8px 0;
  color: #292929;
  font-size: 13px;
  line-height: 1.6;
  white-space: pre-line;
  overflow-wrap: anywhere;
}

.review-delete-button {
  padding: 5px 0;
  border: 0;
  color: #DC143C;
  background: transparent;
  font-size: 11px;
  font-weight: 900;
  cursor: pointer;
}

@media (max-width: 850px) {
  .hero-section {
    grid-template-columns: minmax(0, 1.7fr) minmax(230px, 1fr);
  }

  .purchase-strip .purchase-card {
    grid-template-columns: minmax(0, 1fr) 170px;
  }

  .purchase-heading {
    grid-column: 1 / -1;
  }

  .purchase-actions {
    grid-column: 1 / -1;
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .purchase-note,
  .view-cart-link {
    grid-column: 1 / -1;
  }

  .detail-layout {
    grid-template-columns: minmax(0, 1fr) 240px;
    gap: 16px;
  }
}

@media (max-width: 640px) {
  .detail-container {
    width: calc(100% - 24px);
    padding-top: 20px;
  }

  .game-title {
    font-size: 23px;
  }

  .hero-section,
  .detail-layout {
    grid-template-columns: minmax(0, 1fr);
  }

  .game-summary {
    padding: 14px;
  }

  .purchase-strip .purchase-card {
    grid-template-columns: minmax(0, 1fr);
    gap: 12px;
    padding: 16px;
  }

  .purchase-heading,
  .purchase-actions {
    grid-column: auto;
  }

  .price-area {
    justify-content: flex-start;
  }

  .purchase-actions {
    grid-template-columns: minmax(0, 1fr);
  }

  .purchase-note,
  .view-cart-link {
    grid-column: auto;
  }

  .requirements-grid {
    grid-template-columns: minmax(0, 1fr);
  }

  .content-section {
    padding: 16px;
  }
}
</style>
