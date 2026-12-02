
<template>
  <header class="steam-header">
    <!-- TOP NAVIGATION -->
    <div class="top-bar">
      <div class="top-inner">
        <NuxtLink to="/" class="brand">
          <span class="brand-icon">D</span>
          <span class="brand-name">DUKA<span>MARKET</span></span>
        </NuxtLink>

        <nav class="main-nav">
          <NuxtLink to="/" :class="{ active: route.path === '/' }">STORE</NuxtLink>
          <NuxtLink to="/games">COMMUNITY</NuxtLink>
          <NuxtLink to="/games">ABOUT</NuxtLink>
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

          <template v-if="true">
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
            <NuxtLink to="/login" class="guest-signin">
              Sign in
            </NuxtLink>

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
    <div class="store-nav-wrap">
      <nav class="store-nav">
        <div class="dropdown-wrap">
          <button class="nav-item" @click="toggleMenu('browse')">
            Browse <span>⌄</span>
          </button>
          <div v-if="activeMenu === 'browse'" class="dropdown-menu">
            <NuxtLink to="/games">All Games</NuxtLink>
            <NuxtLink to="/games?sort=latest">New Releases</NuxtLink>
            <NuxtLink to="/games?sort=popular">Top Sellers</NuxtLink>
            <NuxtLink to="/games?is_free=true">Free to Play</NuxtLink>
          </div>
        </div>

        <div class="dropdown-wrap">
          <button class="nav-item" @click="toggleMenu('recommendations')">
            Recommendations <span>⌄</span>
          </button>
          <div v-if="activeMenu === 'recommendations'" class="dropdown-menu">
            <NuxtLink to="/games?sort=popular">Popular Games</NuxtLink>
            <NuxtLink to="/games?sort=latest">Recently Released</NuxtLink>
            <NuxtLink to="/games?is_free=true">Free Games</NuxtLink>
          </div>
        </div>

        <div class="dropdown-wrap">
          <button class="nav-item" @click="toggleMenu('categories')">
            Categories <span>⌄</span>
          </button>
          <div v-if="activeMenu === 'categories'" class="dropdown-menu category-menu">
            <NuxtLink to="/games">All Categories</NuxtLink>
            <NuxtLink
              v-for="genre in genres"
              :key="genre.id"
              :to="`/games?genre=${genre.slug}`"
            >
              {{ genre.name }}
            </NuxtLink>
            <p v-if="!genres.length" class="dropdown-empty">No categories available</p>
          </div>
        </div>

        <div class="dropdown-wrap">
          <button class="nav-item" @click="toggleMenu('ways')">
            Ways to Play <span>⌄</span>
          </button>
          <div v-if="activeMenu === 'ways'" class="dropdown-menu">
            <NuxtLink to="/games">All Games</NuxtLink>
            <NuxtLink to="/games?is_free=true">Free to Play</NuxtLink>
          </div>
        </div>

        <div class="dropdown-wrap">
          <button class="nav-item" @click="toggleMenu('special')">
            Special Sections <span>⌄</span>
          </button>
          <div v-if="activeMenu === 'special'" class="dropdown-menu">
            <NuxtLink to="/games?sort=latest">New Releases</NuxtLink>
            <NuxtLink to="/games?sort=popular">Popular Games</NuxtLink>
            <NuxtLink to="/games?is_free=true">Free Games</NuxtLink>
          </div>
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

        <NuxtLink to="/wishlist" class="wishlist-link">
          <span>★</span> Wishlist
        </NuxtLink>
      </nav>
    </div>
  </header>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useAuthStore } from '~/stores/auth'

interface Genre {
  id: number
  name: string
  slug: string
}

interface GenreResponse {
  data: Genre[]
}

const authStore = useAuthStore()
const route = useRoute()
const { apiFetch } = useApi()

const genres = ref<Genre[]>([])
const searchQuery = ref('')
const activeMenu = ref('')
const activeUtilityMenu = ref('')
const selectedLanguage = ref('English')
const toastMessage = ref('')

const accountInitials = computed(() => {
  const name = authStore.user?.display_name || authStore.user?.name || 'User'
  return name.trim().slice(0, 2).toUpperCase()
})

const toggleMenu = (menu: string) => {
  activeMenu.value = activeMenu.value === menu ? '' : menu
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
  toastMessage.value = 'DukaMarket berhasil diunduh!'
}

const chooseLanguage = (language: string) => {
  selectedLanguage.value = language
  activeUtilityMenu.value = ''
  toastMessage.value = `Bahasa dipilih: ${language} (Demo)`
}

onMounted(async () => {
  try {
    const response = await apiFetch<GenreResponse>('/genres')
    genres.value = response.data || []
  } catch {
    genres.value = []
  }
})
</script>

<style scoped>
.steam-header {
  position: relative;
  z-index: 100;
  color: #dcdedf;
  font-family: Arial, Helvetica, sans-serif;
}

.top-bar {
  min-height: 100px;
  background: #171d25;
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
  background: #17628b;
  color: #b9e3f5;
  font-size: 28px;
  font-weight: 900;
  font-style: italic;
}

.brand-name {
  font-size: 21px;
  font-weight: 900;
  letter-spacing: 1px;
}

.brand-name span {
  color: #66c0f4;
}

.main-nav {
  display: flex;
  align-items: center;
  gap: 14px;
}

.main-nav a {
  position: relative;
  padding: 8px 0;
  color: #dcdedf;
  font-size: 15px;
  font-weight: 700;
  text-decoration: none;
}

.main-nav a:hover,
.main-nav a.active {
  color: #1a9fff;
}

.main-nav a.active::after {
  position: absolute;
  right: 0;
  bottom: 0;
  left: 0;
  height: 2px;
  background: #1a9fff;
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
  color: #c6d4df;
  text-decoration: none;
}

.account-nav a:hover,
.account-nav button:hover {
  color: #fff;
}

.account-nav button {
  background: transparent;
}

.admin-link {
  color: #a4d007 !important;
}

.account-name {
  max-width: 100px;
  overflow: hidden;
  color: #8f98a0;
  text-overflow: ellipsis;
}

.cart-link {
  padding: 5px 8px;
  background: #263747;
}

.store-nav-wrap {
  background: linear-gradient(90deg, #1b354a, #19364d 70%, #172b3d);
  box-shadow: 0 2px 8px #0005;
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
  padding: 14px 0;
  color: #e5e5e5;
  font-size: 13px;
  white-space: nowrap;
}

.nav-item span {
  margin-left: 3px;
  color: #c6d4df;
}

.nav-item:hover {
  color: #66c0f4;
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
  background: #171d25;
  border: 1px solid #34495a;
  box-shadow: 0 8px 20px #0009;
}

.dropdown-menu a {
  padding: 9px 13px;
  color: #c7d5e0;
  font-size: 12px;
  text-decoration: none;
}

.dropdown-menu a:hover {
  background: #29445b;
  color: #fff;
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
  border: 1px solid #101c28;
  border-radius: 3px;
  background: #316282;
}

.store-search input {
  width: 100%;
  min-width: 0;
  padding: 0 10px;
  outline: none;
  background: transparent;
  color: #fff;
  font-size: 13px;
  font-style: italic;
}

.store-search input::placeholder {
  color: #c7d5e0;
}

.store-search button {
  display: grid;
  width: 32px;
  flex-shrink: 0;
  place-items: center;
  background: #1a9fff;
}

.store-search button:hover {
  background: #42b4ff;
}

.store-search svg {
  width: 17px;
  fill: none;
  stroke: white;
  stroke-width: 2.5;
}

.wishlist-link {
  flex-shrink: 0;
  color: #e5e5e5;
  font-size: 11px;
  text-decoration: none;
  white-space: nowrap;
}

.wishlist-link span {
  color: white;
  font-size: 15px;
}

.wishlist-link:hover {
  color: #66c0f4;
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
  background: #263747;
  color: #c6d4df;
  font-size: 11px;
  text-decoration: none;
  white-space: nowrap;
  cursor: pointer;
}

.utility-button:hover {
  background: #36536b;
  color: #fff;
}

.install-button {
  background: #5c7e10;
  color: #fff;
}

.install-button:hover {
  background: #789b20;
}

.notification-button {
  width: 31px;
  font-size: 16px;
}

.notification-dot {
  position: absolute;
  top: 4px;
  right: 4px;
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: #66c0f4;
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
  padding: 13px;
  border: 1px solid #34495a;
  background: #171d25;
  box-shadow: 0 8px 20px #0009;
  color: #c7d5e0;
  font-size: 12px;
}

.notification-menu strong {
  display: block;
  margin-bottom: 12px;
  color: #fff;
}

.notification-menu p {
  margin-bottom: 8px;
}

.notification-demo {
  color: #8f98a0;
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
  color: #c7d5e0;
  text-align: left;
  cursor: pointer;
}

.language-menu button:hover {
  background: #29445b;
  color: #fff;
}

.header-toast {
  position: absolute;
  top: 75px;
  right: 16px;
  z-index: 200;
  display: flex;
  align-items: center;
  gap: 15px;
  max-width: min(360px, calc(100vw - 32px));
  padding: 12px 15px;
  border: 1px solid #47718c;
  border-radius: 3px;
  background: #1b354a;
  box-shadow: 0 5px 18px #0008;
  color: #fff;
  font-size: 12px;
}

.header-toast button {
  background: transparent;
  color: #fff;
  font-size: 18px;
  cursor: pointer;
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
  color: #c6d4df;
  font-size: 11px;
  text-decoration: none;
  white-space: nowrap;
}

.guest-signin:hover {
  color: #fff;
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
  color: #c6d4df;
  cursor: pointer;
}

.profile-trigger:hover {
  background: #263747;
  color: #fff;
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
  background: #36536b;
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
  border: 1px solid #34495a;
  background: #171d25;
  box-shadow: 0 8px 20px #0009;
}

.profile-menu a,
.profile-menu-button {
  display: flex;
  align-items: center;
  justify-content: space-between;
  width: 100%;
  padding: 9px 12px;
  background: transparent;
  color: #c7d5e0;
  font-size: 11px;
  text-align: left;
  text-decoration: none;
  cursor: pointer;
}

.profile-menu a:hover,
.profile-menu-button:hover {
  background: #29445b;
  color: #fff;
}

.profile-language-list {
  display: flex;
  flex-direction: column;
  padding: 3px 0 3px 10px;
  background: #111820;
}

.profile-language-list button {
  padding: 7px 12px;
  background: transparent;
  color: #aebdca;
  font-size: 10px;
  text-align: left;
  cursor: pointer;
}

.profile-language-list button:hover {
  color: #fff;
}

.profile-menu .profile-admin-link {
  color: #a4d007;
}

.profile-menu-divider {
  height: 1px;
  margin: 4px 0;
  background: #34495a;
}

.profile-menu .signout-button {
  color: #e4a6a6;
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
</style>
