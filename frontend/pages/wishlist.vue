<template>
  <div class="wishlist-page">
    <TheHeader />

    <main class="wishlist-container">
      <div class="wishlist-profile">
        <div class="profile-avatar">
          <img
            v-if="authStore.user?.avatar"
            :src="authStore.user.avatar"
            :alt="wishlistUserName"
          />
          <span v-else>{{ wishlistUserName.charAt(0).toUpperCase() }}</span>
        </div>

        <div class="profile-heading">
          <div class="breadcrumb">
            <NuxtLink to="/games">{{ t('header.store') }}</NuxtLink>
            <span>/</span>
            <span>{{ t('wishlist.title') }}</span>
          </div>
          <h1>{{ t('wishlist.title') }} <span>{{ wishlistUserName }}</span></h1>
          <p>{{ t('wishlist.subtitle') }}</p>
        </div>

        <div
          v-if="authStore.isAuthenticated && wishlistStore.items.length"
          class="profile-count"
        >
          <strong>{{ wishlistStore.totalCount }}</strong>
          <span>{{ t('wishlist.gamesCount') }}</span>
        </div>
      </div>

      <section v-if="!authStore.isAuthenticated" class="wishlist-message">
        <div class="message-icon">♡</div>
        <h2>{{ t('wishlist.signInTitle') }}</h2>
        <p>{{ t('wishlist.signInDescription') }}</p>
        <ComicButton to="/login" variant="primary">{{ t('header.signIn') }}</ComicButton>
      </section>

      <section v-else-if="wishlistStore.failed" class="wishlist-message" role="alert">
        <p>{{ t('common.loadFailed') }}</p>
        <ComicButton variant="primary" size="sm" @click="wishlistStore.fetchWishlist(true)">{{ t('catalog.tryAgain') }}</ComicButton>
      </section>
      <section v-else-if="wishlistStore.isLoading" class="wishlist-message">
        <div class="loading-spinner"></div>
        <p>{{ t('wishlist.loading') }}</p>
      </section>

      <section
        v-else-if="wishlistStore.items.length === 0"
        class="wishlist-message"
      >
        <div class="message-icon">♡</div>
        <h2>{{ t('wishlist.emptyTitle') }}</h2>
        <p>{{ t('wishlist.emptyDescription') }}</p>
        <ComicButton to="/games" variant="primary">
          {{ t('wishlist.browseStore') }}
        </ComicButton>
      </section>

      <section v-else class="wishlist-content">
        <div class="wishlist-toolbar">
          <div class="search-box">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor">
              <circle cx="11" cy="11" r="7" />
              <path d="m16 16 4 4" />
            </svg>
            <input
              v-model="searchQuery"
              type="search"
              :placeholder="t('wishlist.searchPlaceholder')"
              :aria-label="t('wishlist.searchAria')"
            />
          </div>

          <div class="toolbar-controls">
            <select v-model="filterType" :aria-label="t('wishlist.filterAria')">
              <option value="all">{{ t('catalog.allGames') }}</option>
              <option value="discounted">{{ t('wishlist.discounted') }}</option>
              <option value="free">{{ t('freeToPlay') }}</option>
            </select>

            <select v-model="sortType" :aria-label="t('wishlist.sortAria')">
              <option value="recent">{{ t('wishlist.recentlyAdded') }}</option>
              <option value="oldest">{{ t('wishlist.oldestAdded') }}</option>
              <option value="name">{{ t('wishlist.sortName') }}</option>
              <option value="price-low">{{ t('catalog.priceLowHigh') }}</option>
              <option value="price-high">{{ t('catalog.priceHighLow') }}</option>
            </select>

            <button class="share-button" @click="shareWishlist">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor">
                <circle cx="18" cy="5" r="3" />
                <circle cx="6" cy="12" r="3" />
                <circle cx="18" cy="19" r="3" />
                <path d="m8.7 10.7 6.6-4.4M8.7 13.3l6.6 4.4" />
              </svg>
              <span>{{ t('wishlist.share') }}</span>
            </button>
          </div>
        </div>

        <div class="wishlist-list-heading">
          {{ wishlistItemCount }}
        </div>

        <div v-if="filteredGames.length" class="wishlist-list">
          <article
            v-for="(game, index) in filteredGames"
            :key="game.id"
            class="wishlist-row"
          >
            <span class="game-number">{{ index + 1 }}</span>

            <NuxtLink
              :to="`/games/${game.slug}`"
              class="game-cover"
            >
              <img
                v-if="game.header_image_url || game.cover_image_url"
                :src="game.header_image_url || game.cover_image_url"
                :alt="game.name"
                loading="lazy"
              />
              <div v-else class="cover-placeholder">
                {{ game.name }}
              </div>
            </NuxtLink>

            <div class="game-information">
              <NuxtLink
                :to="`/games/${game.slug}`"
                class="game-title"
              >
                {{ game.name }}
              </NuxtLink>

              <p class="game-developer">
                {{ game.developer || game.publisher || t('wishlist.gameFallback') }}
              </p>

              <div
                v-if="game.rating_count && game.rating_count > 0"
                class="game-reviews"
              >
                <span class="review-score">
              {{ formatRating(game.rating_average || 0, game.rating_count) }}
                </span>
                <span>
              {{ formatNumber(game.rating_count) }} {{ t('reviews') }}
                </span>
              </div>

              <div class="game-tags">
                <span
                  v-for="genre in (game.genres || []).slice(0, 3)"
                  :key="genre.id"
                >
                  {{ genre.name }}
                </span>
                <span
                  v-for="tag in (game.tags || []).slice(0, 2)"
                  :key="`tag-${tag.id}`"
                  class="secondary-tag"
                >
                  {{ tag.name }}
                </span>
                <span v-if="game.is_free" class="free-tag">
                  {{ t('freeToPlay') }}
                </span>
              </div>

              <span class="mobile-added">
                {{ addedLabel(game.wishlist_created_at) }}
              </span>
            </div>

            <div class="game-added">
              {{ formatWishlistDate(game.wishlist_created_at) }}
            </div>

            <div class="game-price">
              <span v-if="game.is_free" class="free-price">{{ t('free') }}</span>
              <template v-else>
                <span v-if="hasDiscount(game)" class="discount-label">
                  -{{ discountPercent(game) }}%
                </span>
                <div class="price-values">
                  <span v-if="hasDiscount(game)" class="old-price">
                    {{ formatRupiah(game.price) }}
                  </span>
                  <strong>
                    {{ formatRupiah(currentPrice(game)) }}
                  </strong>
                </div>
              </template>
            </div>

            <div class="game-actions">
              <ComicButton
                :to="`/games/${game.slug}`"
                variant="cream"
                size="sm"
              >
                {{ t('wishlist.viewGame') }}
              </ComicButton>

              <button
                class="remove-button"
                :title="t('wishlist.removeAria')"
                :aria-label="t('wishlist.removeAria')"
                  :disabled="wishlistStore.pending"
                  @click="wishlistStore.removeFromWishlist(game.id)"
              >
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor">
                  <path
                    d="M4 7h16M10 11v6m4-6v6M5 7l1 14h12l1-14M9 7V4h6v3"
                    stroke-width="1.8"
                    stroke-linecap="round"
                    stroke-linejoin="round"
                  />
                </svg>
              </button>
            </div>
          </article>
        </div>

        <div v-else class="no-results">
          <h3>{{ t('catalog.noGamesFound') }}</h3>
          <p>{{ t('catalog.noGamesHint') }}</p>
          <ComicButton variant="cream" size="sm" @click="resetFilters">{{ t('catalog.clearFilters') }}</ComicButton>
        </div>

        <div class="wishlist-footer">
          <span>
            {{ showingText }}
          </span>
          <ComicButton
            variant="primary"
            size="sm"
            :disabled="wishlistStore.pending"
            @click="wishlistStore.clearWishlist()"
          >
            {{ t('wishlist.clearWishlist') }}
          </ComicButton>
        </div>
      </section>
    </main>

    <TheFooter />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useWishlistStore } from '~/stores/wishlist'
import { useAuthStore } from '~/stores/auth'
import { useFormat } from '~/composables/useFormat'
import ComicButton from '~/components/comic/ComicButton.vue'

const wishlistStore = useWishlistStore()
const authStore = useAuthStore()
const { formatRupiah, formatRating, formatNumber, locale, gamePrice: currentPrice } = useFormat()
const { showToast } = useToast()
const { t } = useLanguage()

const searchQuery = ref('')
const filterType = ref('all')
const sortType = ref('recent')

const wishlistUserName = computed(() =>
  authStore.user?.display_name ||
  authStore.user?.name ||
  t('wishlist.defaultUser')
)

const hasDiscount = (game: {
  is_free: boolean
  price: number
  discount_price: number
}) =>
  !game.is_free &&
  game.discount_price > 0 &&
  game.discount_price < game.price


const discountPercent = (game: {
  is_free: boolean
  price: number
  discount_price: number
}) => {
  if (!hasDiscount(game) || game.price <= 0) return 0

  return Math.round(
    ((game.price - game.discount_price) / game.price) * 100
  )
}

const formatWishlistDate = (date?: string) => {
  if (!date) return '—'

  const parsed = new Date(date)
  if (Number.isNaN(parsed.getTime())) return '—'

  return parsed.toLocaleDateString(locale.value, {
    day: 'numeric',
    month: 'short',
    year: 'numeric'
  })
}

const filteredGames = computed(() => {
  const query = searchQuery.value.trim().toLowerCase()

  const games = wishlistStore.items.filter(game => {
    const searchableText = [
      game.name,
      game.developer,
      game.publisher,
      ...(game.genres || []).map(item => item.name),
      ...(game.tags || []).map(item => item.name)
    ].filter(Boolean).join(' ').toLowerCase()

    const matchesSearch = !query || searchableText.includes(query)

    const matchesFilter =
      filterType.value === 'all' ||
      (filterType.value === 'free' && game.is_free) ||
      (filterType.value === 'discounted' && hasDiscount(game))

    return matchesSearch && matchesFilter
  })

  return games.sort((a, b) => {
    switch (sortType.value) {
      case 'oldest':
        return new Date(a.wishlist_created_at || 0).getTime() -
          new Date(b.wishlist_created_at || 0).getTime()

      case 'name':
        return a.name.localeCompare(b.name)

      case 'price-low':
        return currentPrice(a) - currentPrice(b)

      case 'price-high':
        return currentPrice(b) - currentPrice(a)

      case 'recent':
      default:
        return new Date(b.wishlist_created_at || 0).getTime() -
          new Date(a.wishlist_created_at || 0).getTime()
    }
  })
})

const resetFilters = () => {
  searchQuery.value = ''
  filterType.value = 'all'
  sortType.value = 'recent'
}

const wishlistItemCount = computed(() =>
  t('wishlist.itemCount').replace(
    '{count}',
    String(filteredGames.value.length)
  )
)

const showingText = computed(() =>
  t('wishlist.showing')
    .replace('{shown}', String(filteredGames.value.length))
    .replace('{total}', String(wishlistStore.totalCount))
)

const addedLabel = (date?: string) =>
  t('wishlist.added').replace('{date}', formatWishlistDate(date))

const shareWishlist = async () => {
  try {
    const links = filteredGames.value.map(game => `${game.name} — ${new URL(`/games/${game.slug}`, window.location.origin)}`)
    if (!links.length) return
    await navigator.clipboard.writeText(links.join('\n'))
    showToast(t('wishlist.shareSuccess'), 'success')
  } catch {
    showToast(t('wishlist.shareError'), 'error')
  }
}

onMounted(() => {
  if (authStore.isAuthenticated) {
    void wishlistStore.fetchWishlist()
  }
})
</script>

<style scoped>
.wishlist-page {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
  color: var(--gs-color-text);
  background: var(--gs-color-background);
}

.wishlist-container {
  width: min(1200px, calc(100% - 40px));
  margin: 0 auto;
  padding: 30px 0 55px;
  flex: 1;
}

.wishlist-profile {
  display: flex;
  align-items: center;
  gap: 18px;
  margin-bottom: 28px;
  padding: 18px;
  background: var(--gs-color-surface-raised);
  border: 1px solid var(--gs-color-text);
  border-left: 5px solid var(--gs-color-accent);
  box-shadow: 4px 4px 0 rgba(42, 43, 46, 0.08);
}

.profile-avatar {
  display: grid;
  width: 66px;
  height: 66px;
  flex: 0 0 66px;
  place-items: center;
  overflow: hidden;
  color: var(--gs-color-text-on-accent);
  background: var(--gs-color-text);
  border: 2px solid var(--gs-color-text);
  font-size: 30px;
  font-weight: 900;
}

.profile-avatar img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.profile-heading {
  min-width: 0;
  flex: 1;
}

.breadcrumb {
  display: flex;
  gap: 9px;
  margin-bottom: 9px;
  color: var(--gs-color-text-muted);
  font-size: 10px;
  font-weight: 800;
  letter-spacing: 1px;
}

.breadcrumb a {
  color: var(--gs-color-accent);
  text-decoration: none;
}

.breadcrumb a:hover {
  color: var(--gs-color-text);
}

.profile-heading h1 {
  margin: 0;
  color: var(--gs-color-text);
  font-family: Impact, "Arial Black", sans-serif;
  font-size: 27px;
  font-weight: 400;
  letter-spacing: .5px;
}

.profile-heading h1 span {
  color: var(--gs-color-accent);
}

.profile-heading p {
  margin-top: 7px;
  color: var(--gs-color-text-muted);
  font-size: 12px;
}

.profile-count {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 3px;
  padding: 0 8px;
}

.profile-count strong {
  color: var(--gs-color-accent);
  font-family: Impact, "Arial Black", sans-serif;
  font-size: 30px;
  font-weight: 400;
}

.profile-count span {
  color: var(--gs-color-text-muted);
  font-size: 9px;
  font-weight: 900;
  letter-spacing: 1.5px;
}

.wishlist-content {
  background: transparent;
}

.wishlist-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 15px;
  margin-bottom: 14px;
  background: var(--gs-color-surface-raised);
  border: 1px solid var(--gs-color-text);
}

.search-box {
  display: flex;
  min-width: 180px;
  max-width: 420px;
  height: 39px;
  flex: 1;
  align-items: center;
  gap: 9px;
  padding: 0 11px;
  background: var(--gs-color-surface);
  border: 1px solid var(--gs-color-text);
}

.search-box svg {
  width: 17px;
  height: 17px;
  flex: 0 0 17px;
  stroke-width: 2;
  color: var(--gs-color-text);
}

.search-box input {
  width: 100%;
  min-width: 0;
  border: 0;
  outline: 0;
  color: var(--gs-color-text);
  background: transparent;
  font-size: 12px;
}

.search-box input::placeholder {
  color: var(--gs-color-text-muted);
}

.search-box:focus-within {
  border-color: var(--gs-color-accent);
  box-shadow: inset 0 0 0 1px var(--gs-color-accent);
}

.toolbar-controls {
  display: flex;
  align-items: center;
  gap: 8px;
}

.toolbar-controls select {
  height: 39px;
  max-width: 165px;
  padding: 0 10px;
  border: 1px solid var(--gs-color-text);
  border-radius: 0;
  outline: none;
  color: var(--gs-color-text);
  background: var(--gs-color-surface);
  font-size: 11px;
  cursor: pointer;
}

.toolbar-controls select:focus {
  border-color: var(--gs-color-accent);
}

.share-button {
  display: flex;
  height: 39px;
  align-items: center;
  gap: 7px;
  padding: 0 12px;
  border: 1px solid var(--gs-color-text);
  color: var(--gs-color-text-on-accent);
  background: var(--gs-color-text);
  font-size: 11px;
  font-weight: 800;
  cursor: pointer;
}

.share-button svg {
  width: 16px;
  height: 16px;
  stroke-width: 2;
}

.share-button:hover {
  background: var(--gs-color-accent);
  border-color: var(--gs-color-accent);
}

.wishlist-list-heading {
  padding: 9px 13px;
  margin-bottom: 10px;
  color: var(--gs-color-text-on-accent);
  background: var(--gs-color-text);
  border-left: 4px solid var(--gs-color-accent);
  font-size: 10px;
  font-weight: 900;
  letter-spacing: 1px;
}

.wishlist-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.wishlist-row {
  position: relative;
  display: grid;
  grid-template-columns: 28px 230px minmax(0, 1fr);
  align-items: center;
  gap: 14px;
  min-height: 155px;
  padding: 14px;
  background: var(--gs-color-surface-raised);
  border: 1px solid var(--gs-color-text);
  box-shadow: 3px 3px 0 rgba(42, 43, 46, 0.08);
  transition: background .18s ease, transform .18s ease;
}

.wishlist-row:hover {
  background: var(--gs-color-surface);
  transform: translateY(-2px);
}

.game-number {
  color: var(--gs-color-text-muted);
  font-family: Impact, "Arial Black", sans-serif;
  font-size: 15px;
  text-align: center;
}

.game-cover {
  display: block;
  width: 230px;
  aspect-ratio: 460 / 215;
  overflow: hidden;
  background: var(--gs-color-surface-muted);
  border: 1px solid var(--gs-color-text);
}

.game-cover img {
  display: block;
  width: 100%;
  height: 100%;
  object-fit: cover;
  filter: grayscale(35%);
  transition: filter .2s ease, transform .2s ease;
}

.game-cover:hover img {
  filter: grayscale(0%);
  transform: scale(1.04);
}

.cover-placeholder {
  display: flex;
  width: 100%;
  height: 100%;
  align-items: center;
  justify-content: center;
  padding: 10px;
  color: var(--gs-color-text);
  background-color: var(--gs-color-surface-muted);
  background-image: radial-gradient(rgba(42, 43, 46, 0.3) 1px, transparent 1px);
  background-size: 7px 7px;
  font-size: 12px;
  font-weight: 800;
  text-align: center;
}

.game-information {
  min-width: 0;
  align-self: stretch;
  padding: 2px 190px 42px 0;
}

.game-title {
  color: var(--gs-color-text);
  font-size: 15px;
  font-weight: 900;
  text-decoration: none;
}

.game-title:hover {
  color: var(--gs-color-accent);
}

.game-developer {
  margin: 5px 0 8px;
  color: var(--gs-color-text-muted);
  font-size: 10px;
}

.game-reviews {
  display: flex;
  align-items: center;
  gap: 7px;
  margin-bottom: 8px;
  color: var(--gs-color-text-muted);
  font-size: 10px;
}

.review-score {
  color: var(--gs-color-text);
  font-weight: 900;
}

.game-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 5px;
}

.game-tags span {
  padding: 4px 7px;
  color: var(--gs-color-text);
  background: var(--gs-color-surface-muted);
  border: 1px solid var(--gs-color-border);
  font-size: 9px;
  font-weight: 700;
}

.game-tags .secondary-tag {
  color: var(--gs-color-text-muted);
  background: var(--gs-color-surface);
  border-color: var(--gs-color-border);
}

.game-tags .free-tag {
  color: var(--gs-color-text-on-accent);
  background: var(--gs-color-text);
  border-color: var(--gs-color-text);
}

.game-added {
  position: absolute;
  top: 15px;
  right: 16px;
  color: var(--gs-color-text-muted);
  font-size: 10px;
  text-align: right;
}

.mobile-added {
  display: none;
}

.game-price {
  position: absolute;
  right: 155px;
  bottom: 13px;
  display: flex;
  flex-direction: row;
  align-items: center;
  gap: 9px;
  font-size: 12px;
}

.game-price strong {
  color: var(--gs-color-text);
  font-size: 14px;
  font-weight: 900;
}

.game-price .old-price {
  color: var(--gs-color-text-muted);
  font-size: 10px;
  text-decoration: line-through;
}

.game-price .discount-label {
  order: -1;
  padding: 5px 7px;
  color: var(--gs-color-text-on-accent);
  background: var(--gs-color-accent);
  font-family: Impact, "Arial Black", sans-serif;
  font-size: 12px;
}

.price-values {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 1px;
}

.free-price {
  color: var(--gs-color-text);
  font-weight: 900;
}

.game-actions {
  position: absolute;
  right: 14px;
  bottom: 12px;
  display: flex;
  justify-content: flex-end;
  align-items: center;
  gap: 7px;
}

.view-button {
  padding: 9px 12px;
  color: var(--gs-color-text-on-accent);
  background: var(--gs-color-accent);
  border: 1px solid var(--gs-color-text);
  font-size: 10px;
  font-weight: 900;
  text-decoration: none;
  white-space: nowrap;
}

.view-button:hover {
  color: var(--gs-color-text-on-accent);
  background: var(--gs-color-accent-hover);
}

.remove-button {
  display: grid;
  width: 34px;
  height: 34px;
  flex: 0 0 34px;
  place-items: center;
  border: 1px solid var(--gs-color-text);
  color: var(--gs-color-text);
  background: var(--gs-color-surface);
  cursor: pointer;
}

.remove-button svg {
  width: 16px;
  height: 16px;
}

.remove-button:hover {
  color: var(--gs-color-text-on-accent);
  border-color: var(--gs-color-accent);
  background: var(--gs-color-accent);
}

.wishlist-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 15px 16px;
  margin-top: 12px;
  color: var(--gs-color-text-muted);
  background: var(--gs-color-surface-raised);
  border: 1px solid var(--gs-color-text);
  font-size: 10px;
}

.clear-button {
  padding: 9px 13px;
  border: 1px solid var(--gs-color-text);
  border-radius: 0;
  color: var(--gs-color-text-on-accent);
  background: var(--gs-color-text);
  font-size: 10px;
  font-weight: 900;
  cursor: pointer;
}

.clear-button:hover {
  color: var(--gs-color-text-on-accent);
  background: var(--gs-color-accent);
  border-color: var(--gs-color-accent);
}

.no-results,
.wishlist-message {
  position: relative;
  display: flex;
  min-height: 300px;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 40px 20px;
  overflow: hidden;
  background: var(--gs-color-surface-raised);
  border: 1px solid var(--gs-color-text);
  text-align: center;
}

.no-results h3,
.wishlist-message h2 {
  margin: 0;
  color: var(--gs-color-text);
  font-family: Impact, "Arial Black", sans-serif;
  font-size: 22px;
  font-weight: 400;
  text-transform: uppercase;
}

.no-results p,
.wishlist-message p {
  margin: 10px 0 20px;
  color: var(--gs-color-text-muted);
  font-size: 12px;
}

.no-results button:not(.comic-btn) {
  padding: 10px 16px;
  border: 1px solid var(--gs-color-text);
  color: var(--gs-color-text-on-accent);
  background: var(--gs-color-text);
  font-size: 11px;
  font-weight: 800;
  cursor: pointer;
}

.no-results button:not(.comic-btn):hover {
  background: var(--gs-color-accent);
  border-color: var(--gs-color-accent);
}

.message-icon {
  margin-bottom: 15px;
  color: var(--gs-color-accent);
  font-size: 42px;
}

.primary-link {
  padding: 12px 24px;
  color: var(--gs-color-text-on-accent);
  background: var(--gs-color-accent);
  border: 1px solid var(--gs-color-text);
  font-size: 12px;
  font-weight: 900;
  text-decoration: none;
}

.primary-link:hover {
  background: var(--gs-color-accent-hover);
}

.loading-spinner {
  width: 32px;
  height: 32px;
  margin-bottom: 16px;
  border: 3px solid var(--gs-color-surface-muted);
  border-top-color: var(--gs-color-accent);
  border-radius: 50%;
  animation: spin .8s linear infinite;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}

@media (max-width: 1000px) {
  .wishlist-row {
    grid-template-columns: 24px 190px minmax(0, 1fr);
    min-height: 150px;
  }

  .game-cover {
    width: 190px;
  }

  .game-information {
    padding-right: 145px;
  }

  .game-price {
    right: 145px;
  }

  .view-button {
    padding: 8px;
  }
}

@media (max-width: 760px) {
  .wishlist-container {
    width: calc(100% - 28px);
    padding-top: 22px;
  }

  .wishlist-profile {
    gap: 13px;
    padding: 13px;
  }

  .profile-avatar {
    width: 54px;
    height: 54px;
    flex-basis: 54px;
    font-size: 23px;
  }

  .profile-heading h1 {
    font-size: 20px;
  }

  .profile-heading p {
    font-size: 10px;
  }

  .profile-count strong {
    font-size: 22px;
  }

  .wishlist-toolbar {
    align-items: stretch;
    flex-direction: column;
  }

  .search-box {
    max-width: none;
  }

  .toolbar-controls {
    flex-wrap: wrap;
  }

  .toolbar-controls select {
    min-width: 0;
    max-width: none;
    flex: 1;
  }

  .wishlist-row {
    grid-template-columns: 18px 112px minmax(0, 1fr);
    gap: 10px;
    min-height: 150px;
    padding: 12px;
  }

  .game-cover {
    grid-column: 2;
    grid-row: 1 / span 3;
    width: 112px;
    align-self: start;
  }

  .game-information {
    grid-column: 3;
    padding: 0;
  }

  .game-title {
    font-size: 13px;
  }

  .game-added {
    display: none;
  }

  .mobile-added {
    display: block;
    margin-top: 8px;
    color: var(--gs-color-text-muted);
    font-size: 9px;
  }

  .game-price {
    position: static;
    grid-column: 3;
    align-items: flex-start;
    margin-top: 5px;
  }

  .game-actions {
    position: static;
    grid-column: 3;
    justify-content: flex-start;
    margin-top: 5px;
  }

  .game-number {
    grid-column: 1;
    grid-row: 1;
    align-self: start;
    padding-top: 5px;
  }
}

@media (max-width: 420px) {
  .wishlist-row {
    grid-template-columns: 15px 92px minmax(0, 1fr);
    gap: 8px;
    padding: 10px 8px;
  }

  .game-cover {
    width: 92px;
  }

  .toolbar-controls select {
    font-size: 10px;
  }

  .share-button {
    padding: 0 9px;
  }

  .profile-count {
    display: none;
  }

  .wishlist-footer {
    align-items: flex-start;
    flex-direction: column;
  }
}
</style>
