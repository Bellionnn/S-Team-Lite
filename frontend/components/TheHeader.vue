
<template>
  <header class="steam-header" :class="{ 'nav-floating': isStoreNavFloating }">
    <!-- TOP NAVIGATION -->
    <div class="top-bar">
      <div class="top-inner">
        <NuxtLink to="/" class="brand">
          
          <span class="brand-name"><span style="color:#DC143C">[GS]</span> <span style="color:#121212">Game Store</span></span>
        </NuxtLink>

        <nav class="main-nav">
          <NuxtLink to="/" :class="{ active: route.path === '/' }">STORE</NuxtLink>
          <NuxtLink to="/community" :class="{ active: route.path === '/community' }">COMMUNITY</NuxtLink>
          <NuxtLink to="/about" :class="{ active: route.path === '/about' }">ABOUT</NuxtLink>
          <NuxtLink to="/games">SUPPORT</NuxtLink>
        </nav>

        <div class="utility-actions">
          <button
            class="utility-button install-button"
            type="button"
            @click="showInstallNotice"
          >
            <span aria-hidden="true">⇩</span> Install App
          </button>

          <template v-if="authStore.isAuthenticated">
            <div class="utility-dropdown">
              <button
                class="utility-button notification-button"
                type="button"
                aria-label="Notifications"
                @click="toggleUtilityMenu('notifications')"
              >
                <svg viewBox="0 0 24 24" aria-hidden="true">
                  <path d="M18 9a6 6 0 0 0-12 0c0 7-3 7-3 9h18c0-2-3-2-3-9M10 21h4" />
                </svg>
                <span class="notification-dot"></span>
              </button>

              <div
                v-if="activeUtilityMenu === 'notifications'"
                class="utility-menu notification-menu"
              >
                <strong>Notifications</strong>
                <p>You are all caught up!</p>
                <span class="notification-demo">Demo notification center</span>
              </div>
            </div>

            <div class="profile-dropdown">
              <button
  class="profile-trigger"
  type="button"
  @click="toggleUtilityMenu('account')"
>
  <span class="profile-name">
    {{ authStore.user?.display_name || authStore.user?.name || 'Player' }}
  </span>
</button>

<NuxtLink to="/profile" class="profile-avatar-link" aria-label="View profile">
  <img
    v-if="authStore.user?.avatar"
    :src="authStore.user.avatar"
    :alt="authStore.user.display_name || authStore.user.name || 'Profile'"
    class="profile-avatar"
  />
  <span v-else class="profile-avatar profile-avatar-fallback">
    {{ accountInitials }}
  </span>
</NuxtLink>

              <div
                v-if="activeUtilityMenu === 'account' || activeUtilityMenu === 'account-language'"
                class="profile-menu"
              >
                <NuxtLink to="/profile" @click="activeUtilityMenu = ''">
                  View my profile
                </NuxtLink>

                <NuxtLink to="/account" @click="activeUtilityMenu = ''">
                  Account details
                </NuxtLink>

                <NuxtLink to="/store-preferences" @click="activeUtilityMenu = ''">
                  Store preference
                </NuxtLink>

                <button
                  type="button"
                  class="profile-menu-button"
                  @click="activeUtilityMenu = activeUtilityMenu === 'account-language' ? 'account' : 'account-language'"
                >
                  Change language
                  <span>▸</span>
                </button>

                <div
                  v-if="activeUtilityMenu === 'account-language'"
                  class="profile-language-list"
                >
                  <button
                    v-for="language in ['English', 'Bahasa Indonesia', '日本語']"
                    :key="language"
                    type="button"
                    @click="chooseLanguage(language)"
                  >
                    {{ language }}
                  </button>
                </div>

                <NuxtLink
                  v-if="authStore.isAdmin"
                  to="/admin"
                  class="profile-admin-link"
                  @click="activeUtilityMenu = ''"
                >
                  Admin Panel
                </NuxtLink>

                <div class="profile-menu-divider"></div>

                <button
                  type="button"
                  class="profile-menu-button signout-button"
                  @click="authStore.logout"
                >
                  Sign out of account
                </button>
              </div>
            </div>
          </template>

          <template v-else>
            <div class="utility-dropdown">
              <button
                type="button"
                class="guest-signin"
                @click="toggleUtilityMenu('signin')"
              >
                Sign in <span>▾</span>
              </button>

              <div
                v-if="activeUtilityMenu === 'signin'"
                class="utility-menu signin-menu"
              >
                <strong>Sign in to [GS] Game Store</strong>
                <NuxtLink to="/login" @click="activeUtilityMenu = ''">
                  User
                </NuxtLink>
                <NuxtLink to="/admin/login" @click="activeUtilityMenu = ''">
                  Admin
                </NuxtLink>
              </div>
            </div>

            <div class="utility-dropdown">
              <button
                class="utility-button language-button"
                type="button"
                @click="toggleUtilityMenu('language')"
              >
                {{ selectedLanguage }} <span>▾</span>
              </button>

              <div
                v-if="activeUtilityMenu === 'language'"
                class="utility-menu language-menu"
              >
                <button
                  v-for="language in ['English', 'Bahasa Indonesia', '日本語']"
                  :key="language"
                  type="button"
                  @click="chooseLanguage(language)"
                >
                  {{ language }}
                </button>
              </div>
            </div>
          </template>
        </div>
        <div v-if="toastMessage" class="header-toast" role="status">
          <span>{{ toastMessage }}</span>
          <button type="button" aria-label="Close" @click="toastMessage = ''">×</button>
        </div>
      </div>
    </div>

        <!-- STORE NAVIGATION -->
    <div class="store-nav-wrap" :class="{ 'is-floating': isStoreNavFloating, 'is-visible': isStoreNavVisible }">
      <nav class="store-nav">
        <div class="dropdown-wrap">
          <button class="nav-item" :class="{ 'menu-active': activeMenu === 'browse' }" @click="toggleMenu('browse')">
            Browse <span class="nav-arrow" aria-hidden="true"></span>
          </button>
        </div>

        <div class="dropdown-wrap">
          <button class="nav-item" :class="{ 'menu-active': activeMenu === 'recommendations' }" @click="toggleMenu('recommendations')">
            Recommendations <span class="nav-arrow" aria-hidden="true"></span>
          </button>
        </div>

        <div class="dropdown-wrap">
          <button class="nav-item" :class="{ 'menu-active': activeMenu === 'categories' }" @click="toggleMenu('categories')">
            Categories <span class="nav-arrow" aria-hidden="true"></span>
          </button>
        </div>

        <div class="dropdown-wrap">
          <button class="nav-item" :class="{ 'menu-active': activeMenu === 'ways' }" @click="toggleMenu('ways')">
            Ways to Play <span class="nav-arrow" aria-hidden="true"></span>
          </button>
        </div>

        <div class="dropdown-wrap">
          <button class="nav-item" :class="{ 'menu-active': activeMenu === 'special' }" @click="toggleMenu('special')">
            Special Sections <span class="nav-arrow" aria-hidden="true"></span>
          </button>
        </div>

        <form class="store-search" @submit.prevent="searchStore">
          <input v-model="searchQuery" type="search" placeholder="Search the store" />
          <button type="submit" aria-label="Search">
            <svg viewBox="0 0 24 24" aria-hidden="true">
              <circle cx="10.8" cy="10.8" r="6.3" />
              <path d="m15.5 15.5 5 5" />
            </svg>
          </button>
        </form>

        <NuxtLink v-if="authStore.isAuthenticated" to="/wishlist" class="wishlist-link">
          <span>★</span> Wishlist
        </NuxtLink>
        <NuxtLink v-if="authStore.isAuthenticated" to="/library" class="wishlist-link">
          <span>🎮</span> Library
        </NuxtLink>
        <NuxtLink v-if="authStore.isAuthenticated" to="/game-cart" class="game-cart-link">
          <span>🛒</span> Game Cart
        </NuxtLink>
      </nav>

      <Transition name="mega-fade">
        <div v-if="activeMenu" class="mega-panel" @click.stop>
          <div class="mega-inner">

            <!-- BROWSE -->
            <div v-if="activeMenu === 'browse'" class="mega-browse">
              <div class="mega-left-links">
                <NuxtLink to="/" @click="closeStoreMenu">Store Home</NuxtLink>
                <NuxtLink to="/games?sort=latest" @click="closeStoreMenu">New Releases</NuxtLink>
                <NuxtLink to="/games?sort=latest" @click="closeStoreMenu">Upcoming Releases</NuxtLink>
                <NuxtLink to="/games?sort=popular" @click="closeStoreMenu">All Charts &amp; Stats</NuxtLink>
              </div>

              <div class="mega-browse-center">
                <NuxtLink to="/games?sort=popular" class="mega-feature-link" @click="closeStoreMenu">
  <img v-if="storeGames[0]?.cover_image_url" :src="storeGames[0].cover_image_url" alt="" />
  <span>Top Sellers</span>
</NuxtLink>
                <NuxtLink to="/games?sort=latest" class="mega-feature-link" @click="closeStoreMenu">
  <img v-if="storeGames[1]?.cover_image_url" :src="storeGames[1].cover_image_url" alt="" />
  <span>Discount &amp; Events</span>
</NuxtLink>
              </div>

              <div class="mega-link-column">
                <h3>Top Destinations</h3>
                <NuxtLink to="/games?is_free=true" @click="closeStoreMenu">Free to Play</NuxtLink>
                <NuxtLink to="/games" @click="closeStoreMenu">Demos</NuxtLink>
                <NuxtLink to="/games?sort=latest" @click="closeStoreMenu">News &amp; Updates</NuxtLink>
                <NuxtLink to="/games" @click="closeStoreMenu">Point Shop</NuxtLink>
                <NuxtLink to="/games" @click="closeStoreMenu">Gift Cards</NuxtLink>
              </div>

              <div class="mega-link-column">
                <h3>My Account</h3>
                <NuxtLink to="/profile" @click="closeStoreMenu">My Preferences</NuxtLink>
                <NuxtLink to="/wishlist" @click="closeStoreMenu">My Wishlist</NuxtLink>
                <NuxtLink to="/profile" @click="closeStoreMenu">My Family</NuxtLink>
              </div>
            </div>

            <!-- RECOMMENDATIONS -->
            <div v-else-if="activeMenu === 'recommendations'" class="mega-recommendations">
              <div class="mega-recommended">
                <h3>Recommended for You</h3>
                <NuxtLink
                  v-for="game in storeGames.slice(0, 3)"
                  :key="game.id"
                  :to="`/games/${game.slug}`"
                  class="mega-game-row"
                  @click="closeStoreMenu"
                >
                  <img v-if="game.cover_image_url" :src="game.cover_image_url" :alt="game.name" />
                  <div class="mega-game-placeholder" v-else>GAME</div>
                  <div class="mega-game-info">
                    <strong>{{ game.name }}</strong>
                    <span>{{ storeGamePrice(game) }}</span>
                  </div>
                </NuxtLink>
                <p v-if="!storeGames.length" class="mega-muted">No games available yet</p>
              </div>

              <div class="mega-calendar">
                <h3>Your Personal Calendar</h3>
                <div class="mega-calendar-content">
                  <p>Keep track of upcoming releases and events.</p>
                  <NuxtLink to="/games?sort=latest" @click="closeStoreMenu">
                    Explore my calendar <span>›</span>
                  </NuxtLink>
                </div>
              </div>

              <div class="mega-link-column mega-recommendation-links">
                <NuxtLink to="/games?sort=popular" @click="closeStoreMenu">Your Discovery Queue</NuxtLink>
                <NuxtLink to="/games?sort=popular" @click="closeStoreMenu">Community Recommendations</NuxtLink>
                <NuxtLink to="/games?sort=latest" @click="closeStoreMenu">New Release Queue</NuxtLink>
                <NuxtLink to="/games" @click="closeStoreMenu">Interactive Recommender</NuxtLink>
                <NuxtLink to="/games?sort=popular" @click="closeStoreMenu">Popular Among Friends</NuxtLink>
                <NuxtLink to="/games" @click="closeStoreMenu">Steam Curators</NuxtLink>
                <NuxtLink to="/games" @click="closeStoreMenu">DLC for You</NuxtLink>
              </div>
            </div>

            <!-- CATEGORIES -->
            <div v-else-if="activeMenu === 'categories'" class="mega-categories">
              <h3 class="mega-section-title">Your Top Categories</h3>

              <div class="mega-category-cards">
                <NuxtLink
                  v-for="category in topCategories"
                  :key="category.id"
                  :to="`/games?genre=${category.slug}`"
                  class="mega-category-card"
                  @click="closeStoreMenu"
                >
                  <img
                    v-if="category.game && category.game.cover_image_url"
                    :src="category.game.cover_image_url"
                    :alt="category.name"
                  />
                  <div v-else class="mega-category-placeholder"></div>
                  <span>{{ category.name }}</span>
                </NuxtLink>
              </div>

                            <div class="mega-tags">
                <div class="mega-tags-row">
                  <div class="mega-tags-grid" :class="{ expanded: showAllTags }">
                    <NuxtLink
                      v-for="genre in genres"
                      :key="genre.id"
                      :to="`/games?genre=${genre.slug}`"
                      @click="closeStoreMenu"
                    >
                      {{ genre.name }}
                    </NuxtLink>
                  </div>
                  <NuxtLink class="mega-tags-view-all" to="/games" @click="closeStoreMenu">
                    View all tags ›
                  </NuxtLink>
                </div>

                <button
                  class="mega-tags-toggle"
                  type="button"
                  :aria-label="showAllTags ? 'Collapse genres and themes' : 'Expand genres and themes'"
                  @click="showAllTags = !showAllTags"
                >
                  <span>{{ showAllTags ? "⌃" : "⌄" }}</span>
                  <span>{{ showAllTags ? "Collapse" : "Expand" }}</span>
                </button>
              </div>
            </div>

            <!-- WAYS TO PLAY -->
            <div v-else-if="activeMenu === 'ways'" class="mega-ways">
              <div class="mega-ways-main">
                <h3>Ways to Play Games</h3>
                <div class="mega-way-buttons">
                  <NuxtLink to="/games" @click="closeStoreMenu"><span>Great on Deck</span></NuxtLink>
                  <NuxtLink to="/games" @click="closeStoreMenu"><span>Remote Play</span></NuxtLink>
                  <NuxtLink to="/games" @click="closeStoreMenu"><span>VR Titles</span></NuxtLink>
                  <NuxtLink to="/games" @click="closeStoreMenu"><span>Controller-Friendly</span></NuxtLink>
                  <NuxtLink to="/games" @click="closeStoreMenu"><span>Co-operative</span></NuxtLink>
                </div>
              </div>

              <div class="mega-link-column mega-ways-links">
                <NuxtLink to="/games" @click="closeStoreMenu">Local Area Network</NuxtLink>
                <NuxtLink to="/games" @click="closeStoreMenu">Local Multiplayer &amp; Party</NuxtLink>
                <NuxtLink to="/games" @click="closeStoreMenu">Massively Multiplayer</NuxtLink>
                <NuxtLink to="/games" @click="closeStoreMenu">Multiplayer</NuxtLink>
                <NuxtLink to="/games" @click="closeStoreMenu">Online Competitive</NuxtLink>
                <NuxtLink to="/games" @click="closeStoreMenu">Singleplayer</NuxtLink>
              </div>
            </div>

            <!-- SPECIAL SECTIONS -->
            <div v-else-if="activeMenu === 'special'" class="mega-special">
              <div class="mega-special-main">
                <h3>Special Selection</h3>
                <div class="mega-way-buttons">
                  <NuxtLink to="/games" @click="closeStoreMenu"><span>Demos</span></NuxtLink>
                  <NuxtLink to="/games" @click="closeStoreMenu"><span>DLC</span></NuxtLink>
                  <NuxtLink to="/games?sort=latest" @click="closeStoreMenu"><span>Sale Events</span></NuxtLink>
                </div>
              </div>

              <div class="mega-link-column">
                <NuxtLink to="/games" @click="closeStoreMenu">Software</NuxtLink>
                <NuxtLink to="/games" @click="closeStoreMenu">Soundtracks</NuxtLink>
                <NuxtLink to="/games" @click="closeStoreMenu">Early Access</NuxtLink>
                <div class="mega-link-divider"></div>
                <NuxtLink to="/games" @click="closeStoreMenu">For PC Cafes</NuxtLink>
                <NuxtLink to="/games" @click="closeStoreMenu">macOS</NuxtLink>
                <NuxtLink to="/games" @click="closeStoreMenu">SteamOS + Linux</NuxtLink>
              </div>

              <div class="mega-link-column">
                <NuxtLink to="/games?sort=latest" @click="closeStoreMenu">Steam Next Fest</NuxtLink>
                <NuxtLink to="/games?sort=popular" @click="closeStoreMenu">The Steam Awards</NuxtLink>
                <NuxtLink to="/games" @click="closeStoreMenu">Steam Replay</NuxtLink>
                <NuxtLink to="/games" @click="closeStoreMenu">Steam Labs</NuxtLink>
              </div>
            </div>

          </div>
        </div>
      </Transition>
    </div>
  </header>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useAuthStore } from '~/stores/auth'

interface Genre {
  id: number
  name: string
  slug: string
}

interface GenreResponse {
  data: Genre[]
}

interface StoreGame {
  id: number
  name: string
  slug: string
  price: number
  discount_price: number
  is_free: boolean
  cover_image_url?: string
  genres?: Genre[]
}

interface StoreGameResponse {
  data: StoreGame[]
}
const authStore = useAuthStore()
const route = useRoute()
const { apiFetch } = useApi()

const genres = ref<Genre[]>([])
const storeGames = ref<StoreGame[]>([])
const showAllTags = ref(false)

const topCategories = computed(() =>
  genres.value.slice(0, 6).map((genre) => ({
    ...genre,
    game: storeGames.value.find(game =>
      game.genres?.some(gameGenre => gameGenre.id === genre.id)
    )
  }))
)

const storeGamePrice = (game: StoreGame) => {
  if (game.is_free) return 'Free to Play'

  const price =
    game.discount_price > 0 && game.discount_price < game.price
      ? game.discount_price
      : game.price

  return new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency: 'IDR',
    maximumFractionDigits: 0
  }).format(price)
}
const searchQuery = ref('')
const activeMenu = ref('')
const activeUtilityMenu = ref('')
const selectedLanguage = useState<string>('gs_language', () => 'English')
const toastMessage = ref('')

const isStoreNavFloating = ref(false)
const isStoreNavVisible = ref(true)
let lastStoreNavScrollY = 0
let storeNavScrollDirection = 0
let storeNavScrollDistance = 0

const getStoreNavHideThreshold = () => {
  const banner = document.querySelector<HTMLElement>('.publisher-banner-section')

  if (!banner) return 80

  const bannerRect = banner.getBoundingClientRect()

  return window.scrollY + bannerRect.top + bannerRect.height / 2
}
const handleStoreNavScroll = () => {
  const currentY = window.scrollY
  const hideThreshold = getStoreNavHideThreshold()

  const scrollDelta = currentY - lastStoreNavScrollY
  const direction = scrollDelta > 0 ? 1 : scrollDelta < 0 ? -1 : 0

  if (direction !== 0) {
    if (direction !== storeNavScrollDirection) {
      storeNavScrollDirection = direction
      storeNavScrollDistance = Math.abs(scrollDelta)
    } else {
      storeNavScrollDistance += Math.abs(scrollDelta)
    }
  }

  if (currentY < 80) {
    isStoreNavFloating.value = false
    isStoreNavVisible.value = true
    storeNavScrollDistance = 0
  } else {
    isStoreNavFloating.value = true

    if (currentY < hideThreshold || (direction < 0 && storeNavScrollDistance >= 3)) {
      isStoreNavVisible.value = true
    } else if (direction > 0 && storeNavScrollDistance >= 18) {
      isStoreNavVisible.value = false
    }
  }

  lastStoreNavScrollY = currentY
}

const accountInitials = computed(() => {
  const name = authStore.user?.display_name || authStore.user?.name || 'User'
  return name.trim().slice(0, 2).toUpperCase()
})

const toggleMenu = (menu: string) => {
  activeMenu.value = activeMenu.value === menu ? '' : menu
}

const closeStoreMenu = () => {
  activeMenu.value = ''
  showAllTags.value = false
}

const handleStoreMenuOutsideClick = (event: MouseEvent) => {
  const target = event.target as Node
  const menu = document.querySelector('.store-nav-wrap')

  if (menu && !menu.contains(target)) {
    closeStoreMenu()
  }
}
const searchStore = () => {
  const q = searchQuery.value.trim()
  navigateTo(q ? { path: '/games', query: { q } } : '/games')
  activeMenu.value = ''
}

const toggleUtilityMenu = (menu: string) => {
  activeUtilityMenu.value =
    activeUtilityMenu.value === menu ? '' : menu
}

const showInstallNotice = () => {
  activeUtilityMenu.value = ''
  toastMessage.value = '[GS] Game Store berhasil diunduh!'
}

const chooseLanguage = (language: string) => {
  selectedLanguage.value = language
  localStorage.setItem("gs_language", language)
  activeUtilityMenu.value = ''
  toastMessage.value = `Bahasa dipilih: ${language}`
}

onMounted(async () => {
  selectedLanguage.value = localStorage.getItem("gs_language") || "English"
  lastStoreNavScrollY = window.scrollY
  isStoreNavFloating.value = window.scrollY >= 80
  isStoreNavVisible.value = true

  window.addEventListener('scroll', handleStoreNavScroll, { passive: true })
  document.addEventListener('click', handleStoreMenuOutsideClick)

  try {
    const response = await apiFetch<GenreResponse>('/genres')
    genres.value = response.data || []
  } catch {
    genres.value = []
  }

  try {
    const gameResponse = await apiFetch<StoreGameResponse>('/games', {
      query: { page: 1, limit: 42, sort: 'popular' }
    })
    storeGames.value = gameResponse.data || []
  } catch {
    storeGames.value = []
  }
})

onBeforeUnmount(() => {
  window.removeEventListener('scroll', handleStoreNavScroll)
  document.removeEventListener('click', handleStoreMenuOutsideClick)
})
</script>

<style scoped>
.signin-menu {
  min-width: 190px;
}

.signin-menu strong {
  display: block;
  padding: 10px 13px;
  color: #E60012;
  font-size: 11px;
  font-weight: 600;
  text-transform: uppercase;
  border-bottom: 1px solid #D8D8D8;
}

.signin-menu a {
  display: block;
  padding: 10px 13px;
  color: #121212;
  font-size: 13px;
  text-decoration: none;
}

.signin-menu a:hover {
  color: #E60012;
  background: rgba(230, 0, 18, 0.08);
}

.steam-header {
  position: relative;
  z-index: 100;
  color: #121212;
  font-family: Arial, Helvetica, sans-serif;
  max-width: 100%;
  overflow-x: clip;
}

.top-bar {
  min-height: 100px;
  background: #FFFFFF;
  border-bottom: 4px solid #121212;
  box-shadow: 0 5px 0 #DC143C;
}

.top-inner {
  width: min(1200px, calc(100% - 40px));
  min-height: 100px;
  margin: auto;
  display: flex;
  align-items: center;
  gap: 42px;
}

.brand {
  display: flex;
  align-items: center;
  gap: 9px;
  flex-shrink: 0;
  color: #fff;
  text-decoration: none;
}

.brand-icon {
  display: grid;
  place-items: center;
  width: 48px;
  height: 44px;
  background: #E60012;
  color: #FFFFFF;
  border: 1.5px solid #121212;
  font-size: 28px;
  font-weight: 900;
  font-style: italic;
}

.brand-name {
  font-family: inherit;
  font-size: 24px;
  font-weight: 900;
  letter-spacing: -0.5px;
  text-transform: uppercase;
}

.main-nav {
  display: flex;
  align-items: center;
  gap: 14px;
}

.main-nav a {
  position: relative;
  padding: 8px 0;
  color: #121212;
  font-family: "Arial Black", Arial, sans-serif;
  font-size: 15px;
  font-weight: 700;
  text-decoration: none;
}

.main-nav a:hover,
.main-nav a.active {
  color: #E60012;
}

.main-nav a.active::after {
  position: absolute;
  right: 0;
  bottom: 0;
  left: 0;
  height: 2px;
  background: #E60012;
  content: '';
}

.account-nav {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-left: auto;
  font-size: 11px;
  white-space: nowrap;
}

.account-nav a,
.account-nav button {
  color: #121212;
  text-decoration: none;
}

.account-nav a:hover,
.account-nav button:hover {
  color: #E60012;
}

.account-nav button {
  background: transparent;
}

.admin-link {
  color: #E60012 !important;
}

.account-name {
  max-width: 100px;
  overflow: hidden;
  color: #8f98a0;
  text-overflow: ellipsis;
}

.cart-link {
  padding: 5px 8px;
  background: #F0EEE6;
}

.store-nav-wrap {
  background: #FFFFFF;
  border-bottom: 1.5px solid #121212;
  box-shadow: 0 3px 8px rgba(18, 18, 18, 0.10);
  transition:
    transform 0.38s cubic-bezier(0.22, 0.61, 0.36, 1),
    opacity 0.28s ease;
  will-change: transform, opacity;
}

.store-nav-wrap.is-floating {
  position: fixed;
  top: 0;
  right: 0;
  left: 0;
  z-index: 110;
  transform: translate3d(0, -100%, 0);
  opacity: 0;
  pointer-events: none;
}

.store-nav-wrap.is-floating.is-visible {
  transform: translate3d(0, 0, 0);
  opacity: 1;
  pointer-events: auto;
}

.steam-header.nav-floating::after {
  display: block;
  height: 46px;
  content: '';
}

.store-nav {
  width: min(1200px, calc(100% - 40px));
  min-height: 46px;
  margin: auto;
  display: flex;
  align-items: center;
  gap: 22px;
}

.dropdown-wrap {
  position: relative;
  flex-shrink: 0;
}

.nav-item {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 14px 0;
  color: #121212;
  font-size: 13px;
  font-weight: 600;
  white-space: nowrap;
}

.nav-item span {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 10px;
  height: 14px;
  margin-left: 0;
  color: #121212;
  font-size: 16px;
  font-weight: 700;
  line-height: 1;
}

.nav-item:hover {
  color: #E60012;
}

.dropdown-menu {
  position: absolute;
  top: 100%;
  left: -10px;
  z-index: 120;
  display: flex;
  width: 190px;
  flex-direction: column;
  padding: 7px 0;
  background: #FFFFFF;
  border: 1px solid #121212;
  box-shadow: 0 6px 16px rgba(18, 18, 18, 0.16);
}

.dropdown-menu a {
  padding: 9px 13px;
  color: #121212;
  font-size: 12px;
  text-decoration: none;
}

.dropdown-menu a:hover {
  background: #F0EEE6;
  color: #E60012;
}

.category-menu {
  display: grid;
  width: 310px;
  grid-template-columns: repeat(2, minmax(0, 1fr));
}

.category-menu a:first-child {
  grid-column: 1 / -1;
}

.dropdown-empty {
  padding: 10px;
  color: #8f98a0;
  font-size: 11px;
}

.store-search {
  display: flex;
  height: 34px;
  min-width: 130px;
  flex: 1;
  overflow: hidden;
  border: 1px solid #121212;
  border-radius: 0;
  background: #FFFFFF;
}

.store-search input {
  width: 100%;
  min-width: 0;
  padding: 0 10px;
  outline: none;
  background: transparent;
  color: #121212;
  font-size: 13px;
  font-style: normal;
}

.store-search input::placeholder {
  color: #777777;
}

.store-search button {
  display: grid;
  width: 32px;
  flex-shrink: 0;
  place-items: center;
  background: #E60012;
  color: #FFFFFF;
}

.store-search button:hover {
  background: #B8000E;
}

.store-search svg {
  width: 17px;
  fill: none;
  stroke: white;
  stroke-width: 2.5;
}

.wishlist-link {
  flex-shrink: 0;
  color: #121212;
  font-size: 11px;
  text-decoration: none;
  white-space: nowrap;
}

.wishlist-link span {
  color: #E60012;
  font-size: 15px;
}

.wishlist-link:hover {
  color: #E60012;
}

.utility-actions {
  position: absolute;
  top: 5px;
  right: max(20px, calc((100% - 1200px) / 2));
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 5px;
  margin-left: 0;
  flex-shrink: 0;
  white-space: nowrap;
}

.utility-actions .utility-button,
.utility-actions .guest-signin {
  min-height: 26px;
  padding: 4px 8px;
  font-size: 11px;
}

.utility-actions .notification-button {
  width: 26px;
  min-height: 24px;
  padding: 3px;
}

.utility-actions .install-button {
  min-height: 22px;
}

.utility-actions .profile-avatar {
  width: 24px;
  height: 24px;
}

.utility-actions .profile-name {
  font-size: 12px;
}

.utility-button {
  position: relative;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 5px;
  min-height: 29px;
  padding: 5px 8px;
  background: #F0EEE6;
  color: #121212;
  font-size: 11px;
  text-decoration: none;
  white-space: nowrap;
  cursor: pointer;
}

.utility-button:hover {
  background: #E60012;
  color: #fff;
}

.install-button {
  background: #E60012;
  color: #fff;
}

.install-button:hover {
  background: #B8000E;
}

.notification-button {
  width: 31px;
  font-size: 16px;
}

.notification-dot {
  background: #E60012;
}

.utility-dropdown {
  position: relative;
}

.language-button {
  background: transparent;
}

.utility-menu {
  position: absolute;
  top: calc(100% + 8px);
  right: 0;
  z-index: 150;
  min-width: 190px;
  padding: 6px 0;
  border: 1px solid #121212;
  background: #FFFFFF;
  box-shadow: 0 5px 14px rgba(18, 18, 18, 0.12);
  color: #121212;
}

.notification-menu strong {
  display: block;
  margin-bottom: 12px;
  color: #E60012;
}

.notification-menu p {
  margin-bottom: 8px;
}

.notification-demo {
  color: #777777;
  font-size: 10px;
}

.language-menu {
  display: flex;
  flex-direction: column;
  padding: 5px 0;
}

.language-menu button {
  padding: 9px 12px;
  background: transparent;
  color: #121212;
  text-align: left;
  cursor: pointer;
}

.language-menu button:hover {
  background: #F0EEE6;
  color: #E60012;
}

.header-toast {
  border: 1px solid #121212;
  border-top: 3px solid #E60012;
  border-radius: 0;
  background: #FFFFFF;
  box-shadow: 0 5px 14px rgba(18, 18, 18, 0.12);
  color: #121212;
  font-size: 12px;
}

.header-toast button {
  background: transparent;
  color: #fff;
  font-size: 18px;
  cursor: pointer;
}


/* FULL WIDTH STEAM-STYLE MEGA MENUS */
.store-nav-wrap {
  position: relative;
}

.nav-arrow {
  flex: 0 0 7px;
  width: 7px !important;
  height: 7px !important;
  margin: -3px 0 0 2px !important;
  border-right: 1.5px solid currentColor;
  border-bottom: 1.5px solid currentColor;
  transform: rotate(45deg);
  transform-origin: center;
  transition: transform 0.24s ease;
}

.nav-item:hover .nav-arrow {
  transform: rotate(45deg) translateY(2px);
}

.nav-item.menu-active {
  color: #E60012;
}

.nav-item.menu-active .nav-arrow {
  transform: rotate(225deg);
}

.mega-panel {
  position: absolute;
  top: 100%;
  left: 0;
  z-index: 130;
  width: 100%;
  max-height: none;
  overflow: visible;
  isolation: isolate;
  color: #121212;
  background: rgba(255, 255, 255, 0.78);
  backdrop-filter: blur(18px);
  -webkit-backdrop-filter: blur(18px);
  border: 1.5px solid #121212;
  border-top: 2px solid #E60012;
  box-shadow: 0 12px 28px rgba(18, 18, 18, 0.18);
}

.mega-panel::before {
  position: absolute;
  inset: -25px 0 0;
  z-index: 0;
  content: '';
  pointer-events: none;
  background:
    radial-gradient(ellipse at 18% 10%, rgba(230, 0, 18, 0.18), transparent 58%),
    radial-gradient(ellipse at 82% 35%, rgba(18, 18, 18, 0.12), transparent 60%),
    linear-gradient(180deg, rgba(245, 244, 238, 0.96), rgba(255, 255, 255, 0.94));
  filter: blur(38px);
  transform: scale(1.04);
}

.mega-inner {
  position: relative;
  z-index: 1;
  width: min(1200px, calc(100% - 40px));
  margin: 0 auto;
  padding: 26px 0 30px;
}

.mega-fade-enter-active,
.mega-fade-leave-active {
  transition: opacity 0.24s ease, transform 0.24s ease;
}

.mega-fade-enter-from,
.mega-fade-leave-to {
  opacity: 0;
  transform: translateY(-9px);
}

.mega-panel h3 {
  margin: 0 0 13px;
  color: #E60012;
  font-size: 14px;
  font-weight: 600;
}

.mega-panel a {
  color: #121212;
  text-decoration: none;
}

.mega-link-column a,
.mega-left-links a,
.mega-recommendation-links a,
.mega-ways-links a {
  transition:
    color 0.2s ease,
    transform 0.2s ease,
    background 0.2s ease;
}

.mega-link-column a:hover,
.mega-left-links a:hover,
.mega-recommendation-links a:hover,
.mega-ways-links a:hover {
  color: #E60012;
  transform: translateY(2px);
}

/* Browse */
.mega-browse {
  display: grid;
  grid-template-columns: 1.05fr 2fr 1fr 0.9fr;
  gap: 26px;
}

.mega-left-links,
.mega-link-column {
  display: flex;
  flex-direction: column;
  align-items: stretch;
}

.mega-left-links a {
  padding: 13px 14px;
  border-bottom: 1px solid rgba(18, 18, 18, 0.12);
  background: rgba(255, 255, 255, 0.035);
  font-size: 13px;
}

.mega-browse-center {
  display: flex;
  flex-direction: column;
  gap: 15px;
}

.mega-feature-link {
  position: relative;
  display: flex;
  min-height: 105px;
  align-items: flex-end;
  justify-content: center;
  overflow: hidden;
  border: 1px solid #121212;
  background: #D8D8D8;
  box-shadow: 3px 3px 0 rgba(18, 18, 18, 0.15);
}

.mega-feature-link img {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  object-fit: cover;
  opacity: 0.82;
  transition: transform 0.45s ease, opacity 0.3s ease;
}

.mega-feature-link::after {
  position: absolute;
  inset: 0;
  content: '';
  background: linear-gradient(
    0deg,
    rgba(0, 0, 0, 0.48),
    rgba(0, 0, 0, 0.02) 75%
  );
  pointer-events: none;
}

.mega-feature-link span {
  position: relative;
  z-index: 1;
  display: block;
  width: fit-content;
  max-width: calc(100% - 30px);
  margin-bottom: 13px;
  padding: 9px 22px;
  background: rgba(255, 255, 255, 0.94);
  color: #121212;
  font-size: 16px;
  font-weight: 600;
  text-align: center;
  border-radius: 9px;
  transition: transform 0.28s ease;
}

.mega-feature-link:hover img {
  transform: scale(1.055);
  opacity: 1;
}

.mega-feature-link:hover span {
  transform: translateY(5px);
}

.mega-link-column {
  gap: 0;
}

.mega-link-column a {
  padding: 7px 9px;
  font-size: 12px;
}

.mega-link-column a:hover {
  background: transparent;
}

/* Recommendations */
.mega-recommendations {
  display: grid;
  grid-template-columns: 1.25fr 1fr 1fr;
  gap: 28px;
}

.mega-game-row {
  display: flex;
  min-height: 65px;
  align-items: center;
  gap: 12px;
  margin-bottom: 7px;
  padding: 6px;
  background: rgba(255, 255, 255, 0.055);
  transition: background 0.22s ease;
}

.mega-game-row:hover {
  background: rgba(230, 0, 18, 0.08);
}

.mega-game-row img,
.mega-game-placeholder {
  width: 92px;
  height: 54px;
  flex-shrink: 0;
  object-fit: cover;
  background: #D8D8D8;
}

.mega-game-placeholder {
  display: grid;
  place-items: center;
  color: #8f98a0;
  font-size: 11px;
}

.mega-game-info {
  display: flex;
  min-width: 0;
  flex-direction: column;
  gap: 7px;
}

.mega-game-info strong {
  overflow: hidden;
  color: #121212;
  font-size: 12px;
  font-weight: 500;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.mega-game-info span {
  color: #E60012;
  font-size: 11px;
}

.mega-calendar-content {
  display: flex;
  min-height: 190px;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 20px;
  padding: 22px;
  background: rgba(255, 255, 255, 0.055);
  text-align: center;
  transition: background 0.22s ease;
}

.mega-calendar-content:hover {
  background: rgba(230, 0, 18, 0.08);
}

.mega-calendar-content p {
  color: #777777;
  font-size: 13px;
}

.mega-calendar-content a {
  padding: 10px 16px;
  background: #E60012;
  color: #fff;
  font-size: 12px;
  transition: transform 0.2s ease, background 0.2s ease;
}

.mega-calendar-content a:hover {
  background: #B8000E;
  transform: translateY(2px);
}

.mega-recommendation-links {
  padding-top: 27px;
}

.mega-muted {
  color: #8f98a0;
  font-size: 12px;
}

/* Categories */
.mega-section-title {
  margin-bottom: 16px !important;
}

.mega-category-cards {
  display: grid;
  grid-template-columns: repeat(6, minmax(0, 1fr));
  gap: 12px;
  overflow: visible;
  padding: 2px 2px 9px;
}

.mega-category-card {
  position: relative;
  display: block;
  width: 100%;
  min-width: 0;
  height: 124px;
  overflow: hidden;
  border-radius: 7px;
  background: #D8D8D8;
}

.mega-category-card img,
.mega-category-placeholder {
  width: 100%;
  height: 100%;
  border-radius: 5px;
  object-fit: cover;
  transition: transform 0.38s ease;
}

.mega-category-placeholder {
  background: repeating-conic-gradient(#D8D8D8 0% 25%, #F5F4EE 0% 50%) 50% / 8px 8px;
}

.mega-category-card:hover img,
.mega-category-card:hover .mega-category-placeholder {
  transform: scale(1.07);
}

.mega-category-card span {
  position: absolute;
  z-index: 2;
  right: auto;
  bottom: 8px;
  left: 50%;
  display: block;
  width: max-content;
  max-width: calc(100% - 18px);
  padding: 7px 16px;
  overflow: hidden;
  background: rgba(255, 255, 255, 0.96);
  border-radius: 8px;
  color: #121212;
  font-size: 12px;
  font-weight: 600;
  text-align: center;
  text-overflow: ellipsis;
  white-space: nowrap;
  pointer-events: none;
  transform: translateX(-50%);
  transition: transform 0.38s ease;
}

.mega-category-card:hover span {
  transform: translate(-50%, 5px);
}

.mega-tags {
  margin-top: 19px;
  padding: 15px 0 4px;
  border-top: 1px solid rgba(230, 0, 18, 0.08);
}

.mega-tags-row {
  display: flex;
  align-items: flex-start;
  gap: 14px;
  width: 100%;
}

.mega-tags-grid {
  display: flex;
  flex: 1;
  flex-wrap: nowrap;
  gap: 7px;
  min-width: 0;
  max-height: 36px;
  overflow: hidden;
  transition: max-height 0.3s ease;
}

.mega-tags-grid.expanded {
  flex-wrap: wrap;
  max-height: 150px;
}

.mega-tags-grid a {
  display: inline-flex;
  flex: 0 0 auto;
  align-items: center;
  padding: 7px 13px;
  color: #121212;
  background: rgba(230, 0, 18, 0.08);
  border: 1px solid rgba(230, 0, 18, 0.12);
  border-radius: 999px;
  font-size: 11px;
  white-space: nowrap;
  transition: color 0.2s ease, background 0.2s ease, transform 0.2s ease;
}

.mega-tags-grid a:hover {
  color: #E60012;
  background: rgba(230, 0, 18, 0.12);
  transform: translateY(2px);
}

.mega-tags-view-all {
  flex: 0 0 auto;
  padding: 7px 3px;
  color: #E60012 !important;
  font-size: 11px;
  white-space: nowrap;
  transition: color 0.2s ease, transform 0.2s ease;
}

.mega-tags-view-all:hover {
  color: #B8000E !important;
  transform: translateY(2px);
}

.mega-tags-toggle {
  display: flex;
  width: 100%;
  justify-content: flex-end;
  align-items: center;
  gap: 6px;
  margin-top: 7px;
  padding: 3px 5px;
  color: #E60012;
  font-size: 12px;
  background: transparent;
  border: 0;
  cursor: pointer;
}

.mega-tags-toggle span {
  display: inline-block;
  transition: transform 0.25s ease, color 0.2s ease;
}

.mega-tags-toggle:hover span {
  color: #E60012;
  transform: translateY(2px);
}

/* Ways to Play and Special Sections */
.mega-ways,
.mega-special {
  display: grid;
  grid-template-columns: 2fr 1fr;
  gap: 35px;
}

.mega-special {
  grid-template-columns: 1.5fr 1fr 1fr;
}

.mega-way-buttons {
  display: grid;
  grid-template-columns: repeat(6, minmax(0, 1fr));
  gap: 12px;
}

.mega-way-buttons a {
  display: flex;
  min-height: 65px;
  align-items: center;
  justify-content: center;
  padding: 12px;
  background: #F5F4EE;
  border: 1px solid #121212;
  color: #121212;
  font-size: 12px;
  text-align: center;
  text-decoration: none;
  transition: color 0.2s ease, background 0.2s ease;
}

.mega-way-buttons a span {
  display: inline-block;
  transition: transform 0.28s ease;
}

.mega-way-buttons a:hover {
  color: #E60012;
}

.mega-way-buttons a:hover span {
  transform: translateY(5px);
}

.mega-way-buttons a:nth-child(-n+3) {
  grid-column: span 2;
}

.mega-way-buttons a:nth-child(4) {
  grid-column: 1 / span 3;
}

.mega-way-buttons a:nth-child(5) {
  grid-column: 4 / span 3;
}

.mega-special-main .mega-way-buttons a:nth-child(1),
.mega-special-main .mega-way-buttons a:nth-child(2) {
  grid-column: span 3;
}

.mega-special-main .mega-way-buttons a:nth-child(3) {
  grid-column: 1 / -1;
}.mega-link-divider {
  height: 1px;
  margin: 8px 0;
  background: rgba(18, 18, 18, 0.12);
}

@media (max-width: 850px) {
  .mega-browse,
  .mega-recommendations,
  .mega-ways,
  .mega-special {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .mega-category-cards {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }

  .mega-tags-grid {
    grid-template-columns: repeat(4, minmax(0, 1fr));
  }
}

@media (max-width: 600px) {
  .mega-inner {
  position: relative;
  z-index: 1;
  width: min(1200px, calc(100% - 40px));
  margin: 0 auto;
  padding: 26px 0 30px;
}

  .mega-browse,
  .mega-recommendations,
  .mega-ways,
  .mega-special {
    grid-template-columns: 1fr;
    gap: 20px;
  }

  .mega-way-buttons {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .mega-way-buttons a {
    grid-column: auto !important;
  }

  .mega-tags-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
@media (max-width: 850px) {
  .top-inner {
    gap: 20px;
  }

  .main-nav {
    gap: 10px;
  }

  .main-nav a {
    font-size: 11px;
  }

  .store-nav {
    gap: 12px;
    overflow-x: auto;
  }
}

@media (max-width: 600px) {
  .top-bar,
  .top-inner {
    min-height: 65px;
  }

  .top-inner {
    flex-wrap: wrap;
    gap: 10px;
    padding: 10px 0;
  }

  .brand-icon {
    width: 34px;
    height: 32px;
  }

  .brand-name {
    font-size: 15px;
  }

  .main-nav {
    gap: 12px;
  }

  .main-nav a {
    font-size: 10px;
  }

  .account-nav {
    display: flex;
    margin-left: 0;
  }

  .utility-actions {
    margin-left: auto;
  }

  .store-nav {
    width: calc(100% - 20px);
    gap: 16px;
  }

  .store-search {
    min-width: 150px;
  }
}

/* ACCOUNT MENU */
.guest-signin {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-height: 29px;
  padding: 5px 9px;
  color: #121212;
  font-size: 11px;
  text-decoration: none;
  white-space: nowrap;
}

.guest-signin:hover {
  color: #E60012;
}

.profile-dropdown {
  position: relative;
  display: flex;
  align-items: center;
  gap: 7px;
}

.profile-trigger {
  display: flex;
  align-items: center;
  gap: 7px;
  min-height: 34px;
  padding: 2px 5px;
  background: transparent;
  color: #121212;
  cursor: pointer;
}

.profile-trigger:hover {
  background: #F0EEE6;
  color: #E60012;
}
.profile-avatar-link {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  text-decoration: none;
}

.profile-avatar {
  display: grid;
  width: 27px;
  height: 27px;
  flex-shrink: 0;
  place-items: center;
  border-radius: 50%;
  object-fit: cover;
  background: #E60012;
}

.profile-avatar-fallback {
  color: #fff;
  font-size: 10px;
  font-weight: 700;
}

.profile-name {
  max-width: 110px;
  overflow: hidden;
  font-size: 11px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.profile-caret {
  color: #8f98a0;
  font-size: 10px;
}

.profile-menu {
  position: absolute;
  top: calc(100% + 7px);
  right: 0;
  z-index: 160;
  display: flex;
  width: 190px;
  flex-direction: column;
  padding: 5px 0;
  border: 1px solid #121212;
  background: #FFFFFF;
  box-shadow: 0 5px 14px rgba(18, 18, 18, 0.12);
}

.profile-menu a,
.profile-menu-button {
  display: flex;
  align-items: center;
  justify-content: space-between;
  width: 100%;
  padding: 9px 12px;
  background: transparent;
  color: #121212;
  font-size: 11px;
  text-align: left;
  text-decoration: none;
  cursor: pointer;
}

.profile-menu a:hover,
.profile-menu-button:hover {
  background: #F0EEE6;
  color: #E60012;
}

.profile-language-list {
  display: flex;
  flex-direction: column;
  padding: 3px 0 3px 10px;
  background: #F5F4EE;
}

.profile-language-list button {
  padding: 7px 12px;
  background: transparent;
  color: #777777;
  font-size: 10px;
  text-align: left;
  cursor: pointer;
}

.profile-language-list button:hover {
  color: #fff;
}

.profile-menu .profile-admin-link {
  color: #E60012;
}

.profile-menu-divider {
  height: 1px;
  margin: 4px 0;
  background: #D8D8D8;
}

.profile-menu .signout-button {
  color: #E60012;
}

.notification-button svg {
  width: 16px;
  height: 16px;
  fill: none;
  stroke: currentColor;
  stroke-width: 1.7;
  stroke-linecap: round;
  stroke-linejoin: round;
}
.game-cart-link {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  flex-shrink: 0;
  color: #121212;
  font-size: 11px;
  text-decoration: none;
  white-space: nowrap;
}

.game-cart-link span {
  font-size: 12px;
}

.game-cart-link:hover {
  color: #E60012;
}
</style>