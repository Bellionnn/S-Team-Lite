
<template>
  <header class="steam-header" :class="{ 'nav-floating': isStoreNavFloating, 'mobile-nav-open': mobileNavOpen }">
    <!-- TOP NAVIGATION -->
    <div class="top-bar">
      <div class="top-inner">
        <NuxtLink to="/" class="brand">
          
          <span class="brand-name"><span style="color:var(--gs-color-accent)">[GS]</span> <span style="color:var(--gs-color-text-on-accent)">Game Store</span></span>
        </NuxtLink>

        <button
          class="nav-hamburger"
          type="button"
          :aria-expanded="mobileNavOpen"
          aria-controls="mobile-store-menu"
          :aria-label="mobileNavOpen ? t('header.closeMenu') : t('header.openMenu')"
          @click="toggleMobileNav"
        >
          <span class="nav-hamburger-bar" aria-hidden="true" />
          <span class="nav-hamburger-bar" aria-hidden="true" />
          <span class="nav-hamburger-bar" aria-hidden="true" />
        </button>

        <nav class="main-nav">
          <NuxtLink to="/games" :class="{ active: route.path === '/games' || route.path.startsWith('/games/') }">{{ t('header.store') }}</NuxtLink>
          <NuxtLink to="/community" :class="{ active: route.path === '/community' }">{{ t('header.community') }}</NuxtLink>
          <NuxtLink to="/about" :class="{ active: route.path === '/about' }">{{ t('header.about') }}</NuxtLink>
          <NuxtLink to="/support" :class="{ active: route.path === '/support' }">{{ t('header.support') }}</NuxtLink>
        </nav>

        <div class="utility-actions">

          <template v-if="authStore.isAuthenticated">
            <div class="utility-dropdown">
<button
                class="utility-button notification-button"
                type="button"
                :aria-label="t('header.notifications')"
                :aria-expanded="activeUtilityMenu === 'notifications'"
                aria-haspopup="true"
                aria-controls="utility-notifications"
                data-utility-trigger="notifications"
                @click="toggleUtilityMenu('notifications')"
              >
                <svg viewBox="0 0 24 24" aria-hidden="true">
                  <path d="M18 9a6 6 0 0 0-12 0c0 7-3 7-3 9h18c0-2-3-2-3-9M10 21h4" />
                </svg>
                <span class="notification-dot"></span>
              </button>

<Transition name="header-pop">
                <div
                  v-if="activeUtilityMenu === 'notifications'"
                  id="utility-notifications"
                  class="utility-menu notification-menu"
                  tabindex="-1"
                  @keydown="onMenuKeydown($event, $event.currentTarget)"
                >
                  <strong>{{ t('header.notifications') }}</strong>
                  <p>{{ t('header.caughtUp') }}</p>
                  <span class="notification-demo">{{ t('header.demoNotifications') }}</span>
                </div>
              </Transition>
            </div>

            <div class="profile-dropdown">
<button
  class="profile-trigger"
  type="button"
  :aria-expanded="activeUtilityMenu === 'account' || activeUtilityMenu === 'account-language'"
  aria-haspopup="true"
  aria-controls="utility-account"
  data-utility-trigger="account"
  @click="toggleUtilityMenu('account')"
>
  <span class="profile-name">
    {{ authStore.user?.display_name || authStore.user?.name || 'Player' }}
  </span>
</button>

            <NuxtLink :to="profilePath" class="profile-avatar-link" :aria-label="t('header.viewProfile')">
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

<Transition name="header-pop">
              <div
                v-if="activeUtilityMenu === 'account' || activeUtilityMenu === 'account-language'"
                id="utility-account"
                class="profile-menu"
                tabindex="-1"
                @keydown="onMenuKeydown($event, $event.currentTarget)"
              >
                <NuxtLink :to="profilePath" @click="activeUtilityMenu = ''">
                  {{ authStore.isAdmin ? t('admin.dashboard') : t('header.viewProfile') }}
                </NuxtLink>

<NuxtLink to="/game-orders" @click="activeUtilityMenu = ''">
                  {{ t('gameOrders.title') }}
                </NuxtLink>

                <NuxtLink to="/rewards" @click="activeUtilityMenu = ''">
                  {{ t('header.rewards') }}
                </NuxtLink>

                <NuxtLink to="/my-vouchers" @click="activeUtilityMenu = ''">
                  {{ t('header.myVouchers') }}
                </NuxtLink>

                <NuxtLink to="/redeem-code" @click="activeUtilityMenu = ''">
                  {{ t('header.redeemCode') }}
                </NuxtLink>

                <NuxtLink to="/bug-report" @click="activeUtilityMenu = ''">
                  {{ t('header.bugReport') }}
                </NuxtLink>

                <NuxtLink to="/language-preferences" @click="activeUtilityMenu = ''">
                  {{ t('manageLanguagePreferences') }}
                </NuxtLink>

                <button
                  type="button"
                  class="profile-menu-button"
                  @click="activeUtilityMenu = activeUtilityMenu === 'account-language' ? 'account' : 'account-language'"
                >
                  {{ t('header.changeLanguage') }}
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
                  {{ t('header.adminPanel') }}
                </NuxtLink>

                <div class="profile-menu-divider"></div>

                <button
                  type="button"
                  class="profile-menu-button signout-button"
                  @click="authStore.logout()"
                >
{{ t('header.signOut') }}
                </button>
              </div>
              </Transition>
            </div>
          </template>

          <template v-else>
            <div class="utility-dropdown">
<button
                type="button"
                class="guest-signin"
                :aria-expanded="activeUtilityMenu === 'signin'"
                aria-haspopup="true"
                aria-controls="utility-signin"
                data-utility-trigger="signin"
                @click="toggleUtilityMenu('signin')"
              >
                {{ t('header.signIn') }} <span>▾</span>
              </button>

              <Transition name="header-pop">
                <div
                  v-if="activeUtilityMenu === 'signin'"
                  id="utility-signin"
                  class="utility-menu signin-menu"
                  tabindex="-1"
                  @keydown="onMenuKeydown($event, $event.currentTarget)"
                >
                  <strong>{{ t('header.signInTitle') }}</strong>
                  <NuxtLink to="/login" @click="activeUtilityMenu = ''">
                    {{ t('header.user') }}
                  </NuxtLink>
                  <NuxtLink to="/admin/login" @click="activeUtilityMenu = ''">
                    {{ t('header.admin') }}
                  </NuxtLink>
                </div>
              </Transition>
            </div>

            <div class="utility-dropdown">
<button
                class="utility-button language-button"
                type="button"
                :aria-expanded="activeUtilityMenu === 'language'"
                aria-haspopup="true"
                aria-controls="utility-language"
                data-utility-trigger="language"
                @click="toggleUtilityMenu('language')"
              >
                {{ selectedLanguage }} <span>▾</span>
              </button>

              <Transition name="header-pop">
                <div
                  v-if="activeUtilityMenu === 'language'"
                  id="utility-language"
                  class="utility-menu language-menu"
                  tabindex="-1"
                  @keydown="onMenuKeydown($event, $event.currentTarget)"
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
              </Transition>
            </div>
          </template>
        </div>
      </div>
    </div>

        <!-- STORE NAVIGATION -->
    <div class="store-nav-wrap" :class="{ 'is-floating': isStoreNavFloating, 'is-visible': isStoreNavVisible, 'is-transitioning': isStoreNavTransitioning }" @transitionend="endStoreNavTransition" @focusin="revealStoreNav">
      <nav class="store-nav">
        <div class="dropdown-wrap">
<button class="nav-item" :class="{ 'menu-active': activeMenu === 'browse' }" :aria-expanded="activeMenu === 'browse'" aria-haspopup="true" aria-controls="mega-menu" data-menu-trigger="browse" @click="toggleMenu('browse')">
            {{ t('header.browse') }} <span class="nav-arrow" aria-hidden="true"></span>
          </button>
        </div>

        <div class="dropdown-wrap">
<button class="nav-item" :class="{ 'menu-active': activeMenu === 'recommendations' }" :aria-expanded="activeMenu === 'recommendations'" aria-haspopup="true" aria-controls="mega-menu" data-menu-trigger="recommendations" @click="toggleMenu('recommendations')">
            {{ t('header.recommendations') }} <span class="nav-arrow" aria-hidden="true"></span>
          </button>
        </div>

        <div class="dropdown-wrap">
<button class="nav-item" :class="{ 'menu-active': activeMenu === 'categories' }" :aria-expanded="activeMenu === 'categories'" aria-haspopup="true" aria-controls="mega-menu" data-menu-trigger="categories" @click="toggleMenu('categories')">
            {{ t('header.categories') }} <span class="nav-arrow" aria-hidden="true"></span>
          </button>
        </div>

        <div class="dropdown-wrap">
<button class="nav-item" :class="{ 'menu-active': activeMenu === 'ways' }" :aria-expanded="activeMenu === 'ways'" aria-haspopup="true" aria-controls="mega-menu" data-menu-trigger="ways" @click="toggleMenu('ways')">
            {{ t('header.waysToPlay') }} <span class="nav-arrow" aria-hidden="true"></span>
          </button>
        </div>

        <div class="dropdown-wrap">
<button class="nav-item" :class="{ 'menu-active': activeMenu === 'special' }" :aria-expanded="activeMenu === 'special'" aria-haspopup="true" aria-controls="mega-menu" data-menu-trigger="special" @click="toggleMenu('special')">
            {{ t('header.specialSections') }} <span class="nav-arrow" aria-hidden="true"></span>
          </button>
        </div>

        <div ref="searchBoxRef" class="search-autocomplete">
          <form class="store-search" @submit.prevent="submitSearch">
            <input
              v-model="searchQuery"
              type="search"
              :placeholder="t('header.search')"
              role="combobox"
              aria-autocomplete="list"
              aria-haspopup="listbox"
              :aria-expanded="searchOpen"
              aria-controls="store-search-list"
              :aria-activedescendant="highlightedOptionId"
              @focus="openSearch"
              @input="onSearchInput"
              @keydown="onSearchKeydown"
            />
            <button type="submit" :aria-label="t('header.search')">
              <svg viewBox="0 0 24 24" aria-hidden="true">
                <circle cx="10.8" cy="10.8" r="6.3" />
                <path d="m15.5 15.5 5 5" />
              </svg>
            </button>
          </form>

          <Transition name="search-dropdown">
            <div
              v-if="searchOpen"
              id="store-search-list"
              class="search-dropdown"
              role="listbox"
              :aria-label="trimmedQuery ? t('search.resultsFor') : t('search.popularGames')"
            >
              <p class="search-dropdown-label">
                {{ trimmedQuery ? `${t('search.resultsFor')} “${trimmedQuery}”` : t('search.popularGames') }}
              </p>

              <p v-if="searchLoading" class="search-dropdown-state" role="status">{{ t('genres.loading') }}</p>

              <div v-else-if="searchError" class="search-dropdown-state search-dropdown-state--error" role="alert">
                <span>{{ t('search.loadFailed') }}</span>
                <button type="button" class="search-retry" @click="fetchSearchResults(trimmedQuery)">{{ t('catalog.tryAgain') }}</button>
              </div>

              <template v-else-if="searchResults.length">
                <NuxtLink
                  v-for="(game, index) in searchResults"
                  :id="`search-result-${game.id}`"
                  :key="game.id"
                  :to="`/games/${game.slug}`"
                  class="search-result"
                  :class="{ active: highlightedIndex === index }"
                  role="option"
                  :aria-selected="highlightedIndex === index"
                  @click="closeSearch"
                  @mouseenter="highlightedIndex = index"
                >
                  <span class="search-result-cover">
                    <img v-if="game.cover_image_url || game.header_image_url" :src="game.cover_image_url || game.header_image_url" :alt="game.name" loading="lazy" />
                    <span v-else class="search-result-placeholder">{{ game.name }}</span>
                  </span>
                  <span class="search-result-info">
                    <strong>{{ game.name }}</strong>
                    <span v-if="genreText(game)">{{ genreText(game) }}</span>
                  </span>
                  <span class="search-result-price">
                    <ComicBadge v-if="game.is_free" variant="black">{{ t('freeToPlay') }}</ComicBadge>
                    <template v-else-if="hasDiscount(game)">
                      <ComicBadge variant="primary">-{{ discountPercent(game) }}%</ComicBadge>
                      <span class="search-price-stack">
                        <del>{{ formatRupiah(game.price) }}</del>
                        <strong>{{ formatRupiah(game.discount_price) }}</strong>
                      </span>
                    </template>
                    <strong v-else>{{ formatRupiah(game.price) }}</strong>
                  </span>
                </NuxtLink>
              </template>

              <p v-else class="search-dropdown-state">{{ t('search.noResults') }}</p>

              <NuxtLink v-if="trimmedQuery" :to="searchAllHref" class="search-view-all" @click="closeSearch">
                {{ t('search.viewAllResults') }} →
              </NuxtLink>
            </div>
          </Transition>
        </div>

        <NuxtLink v-if="authStore.isAuthenticated" to="/wishlist" class="wishlist-link">
          <span>★</span> {{ t('header.wishlist') }}
        </NuxtLink>
        <NuxtLink v-if="authStore.isAuthenticated" to="/library" class="wishlist-link">
          <span>🎮</span> {{ t('header.library') }}
        </NuxtLink>
        <NuxtLink v-if="authStore.isAuthenticated" to="/game-cart" class="game-cart-link">
          <span>🛒</span> {{ t('header.gameCart') }}
        </NuxtLink>
      </nav>

      <Transition name="mega-fade">
        <div v-if="activeMenu" id="mega-menu" ref="megaPanel" class="mega-panel" role="group" aria-label="Store sections" tabindex="-1" @click.stop @keydown="onMenuKeydown($event, megaPanel)">
          <div class="mega-inner">

            <!-- BROWSE -->
            <div v-if="activeMenu === 'browse'" class="mega-browse">
              <div class="mega-left-links gs-stagger">
                <NuxtLink to="/" @click="closeStoreMenu">{{ t('header.storeHome') }}</NuxtLink>
                <NuxtLink to="/games?sort=latest" @click="closeStoreMenu">{{ t('header.newReleases') }}</NuxtLink>
                <NuxtLink to="/#calendar" @click="closeStoreMenu">{{ t('calendarTitle') }}</NuxtLink>
                <NuxtLink to="/games" @click="closeStoreMenu">{{ t('catalog.allGames') }}</NuxtLink>
              </div>

              <div class="mega-browse-center gs-stagger">
                <NuxtLink to="/games?sort=popular" class="mega-feature-link" @click="closeStoreMenu">
  <img v-if="storeGames[0]?.cover_image_url" :src="storeGames[0].cover_image_url" alt="" />
                  <span>{{ t('catalog.mostPopular') }}</span>
</NuxtLink>
                <NuxtLink to="/#discounts" class="mega-feature-link" @click="closeStoreMenu">
  <img v-if="storeGames[1]?.cover_image_url" :src="storeGames[1].cover_image_url" alt="" />
  <span>{{ t('header.discountsEvents') }}</span>
</NuxtLink>
              </div>

              <div class="mega-link-column gs-stagger">
                <h3>{{ t('header.topDestinations') }}</h3>
                <NuxtLink to="/games?is_free=true" @click="closeStoreMenu">{{ t('header.freeToPlay') }}</NuxtLink>
                <NuxtLink to="/demos" @click="closeStoreMenu">{{ t('header.demos') }}</NuxtLink>
                <NuxtLink to="/early-access" @click="closeStoreMenu">{{ t('header.earlyAccess') }}</NuxtLink>
                <NuxtLink to="/games?sort=latest" @click="closeStoreMenu">{{ t('header.newsUpdates') }}</NuxtLink>
              </div>

              <div class="mega-link-column gs-stagger">
                <h3>{{ t('header.myAccount') }}</h3>
                <NuxtLink to="/language-preferences" @click="closeStoreMenu">{{ t('manageLanguagePreferences') }}</NuxtLink>
                <NuxtLink to="/wishlist" @click="closeStoreMenu">{{ t('header.myWishlist') }}</NuxtLink>
                <NuxtLink to="/library" @click="closeStoreMenu">{{ t('footer.collection') }}</NuxtLink>
                <NuxtLink to="/my-vouchers" @click="closeStoreMenu">{{ t('header.myVouchers') }}</NuxtLink>
                <NuxtLink to="/redeem-code" @click="closeStoreMenu">{{ t('header.redeemCode') }}</NuxtLink>
                <NuxtLink to="/bug-report" @click="closeStoreMenu">{{ t('header.bugReport') }}</NuxtLink>
              </div>
            </div>

            <!-- RECOMMENDATIONS -->
            <div v-else-if="activeMenu === 'recommendations'" class="mega-recommendations">
              <div class="mega-recommended gs-stagger">
                <h3>{{ t('header.recommendedForYou') }}</h3>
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
                <p v-if="!storeGames.length" class="mega-muted">{{ t('header.noGames') }}</p>
              </div>

              <div class="mega-calendar gs-stagger">
                <h3>{{ t('header.personalCalendar') }}</h3>
                <div class="mega-calendar-content">
                  <p>{{ t('header.calendarDescription') }}</p>
                  <NuxtLink to="/#calendar" @click="closeStoreMenu">
                    {{ t('header.exploreCalendar') }} <span>›</span>
                  </NuxtLink>
                </div>
              </div>

              <div class="mega-link-column mega-recommendation-links gs-stagger">
                <NuxtLink to="/games?sort=popular" @click="closeStoreMenu">{{ t('catalog.mostPopular') }}</NuxtLink>
                <NuxtLink v-if="authStore.isAuthenticated" to="/#community-reviews" @click="closeStoreMenu">{{ t('header.communityRecommendations') }}</NuxtLink>
                <NuxtLink to="/games?sort=latest" @click="closeStoreMenu">{{ t('header.newReleases') }}</NuxtLink>
                <NuxtLink to="/#community-reviews" @click="closeStoreMenu">{{ t('header.interactiveRecommender') }}</NuxtLink>
              </div>
            </div>

            <!-- CATEGORIES -->
            <div v-else-if="activeMenu === 'categories'" class="mega-categories">
              <h3 class="mega-section-title">{{ t('header.topCategories') }}</h3>

              <div class="mega-category-cards gs-stagger">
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
                  <div class="mega-tags-grid gs-stagger" :class="{ expanded: showAllTags }">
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
                    {{ t('header.viewAllTags') }} ›
                  </NuxtLink>
                </div>

                <button
                  class="mega-tags-toggle"
                  type="button"
                  :aria-label="showAllTags ? t('header.collapseGenres') : t('header.expandGenres')"
                  @click="showAllTags = !showAllTags"
                >
                  <span>{{ showAllTags ? "⌃" : "⌄" }}</span>
                  <span>{{ showAllTags ? t('header.collapse') : t('header.expand') }}</span>
                </button>
              </div>
            </div>

            <!-- WAYS TO PLAY -->
            <div v-else-if="activeMenu === 'ways'" class="mega-ways">
              <div class="mega-ways-main">
                <h3>{{ t('header.waysToPlayGames') }}</h3>
                <div class="mega-way-buttons gs-stagger">
                <NuxtLink to="/deck-compatibility" @click="closeStoreMenu"><span>{{ t('header.greatOnDeck') }}</span></NuxtLink>
                  <NuxtLink
                    v-for="item in [
                      { key: 'header.remotePlay', href: '/games?tag=remote-play' },
                      { key: 'header.vrTitles', href: '/games?tag=vr' },
                      { key: 'header.controllerFriendly', href: '/games?tag=controller-friendly' },
                      { key: 'header.cooperative', href: '/games?tag=cooperative' }
                    ]"
                    :key="item.key"
                    :to="item.href"
                    @click="closeStoreMenu"
                  ><span>{{ t(item.key) }}</span></NuxtLink>
                </div>
              </div>

              <div class="mega-link-column mega-ways-links gs-stagger">
                <NuxtLink
                  v-for="item in [
                    { key: 'header.localNetwork', href: '/games?tag=lan' },
                    { key: 'header.localMultiplayer', href: '/games?tag=local-multiplayer' },
                    { key: 'header.massivelyMultiplayer', href: '/games?tag=mmo' },
                    { key: 'header.multiplayer', href: '/games?tag=multiplayer' },
                    { key: 'header.onlineCompetitive', href: '/games?tag=competitive' },
                    { key: 'header.singleplayer', href: '/games?tag=single-player' }
                  ]"
                  :key="item.key"
                  :to="item.href"
                  @click="closeStoreMenu"
                >{{ t(item.key) }}</NuxtLink>
              </div>
            </div>

            <!-- SPECIAL SECTIONS -->
            <div v-else-if="activeMenu === 'special'" class="mega-special">
              <div class="mega-special-main gs-stagger">
                <h3>{{ t('header.specialSelection') }}</h3>
                <div class="mega-way-buttons gs-stagger">
                  <NuxtLink to="/demos" @click="closeStoreMenu"><span>{{ t('header.demos') }}</span></NuxtLink>
                  <NuxtLink to="/early-access" @click="closeStoreMenu"><span>{{ t('header.earlyAccess') }}</span></NuxtLink>
                  <NuxtLink to="/games?tag=dlc" @click="closeStoreMenu"><span>{{ t('header.dlc') }}</span></NuxtLink>
                  <NuxtLink to="/#discounts" @click="closeStoreMenu"><span>{{ t('header.saleEvents') }}</span></NuxtLink>
                </div>
              </div>

              <div class="mega-link-column gs-stagger">
                <NuxtLink to="/seasonal-sales" @click="closeStoreMenu">{{ t('seasonalSales.title') }}</NuxtLink>
                <NuxtLink to="/rewards" @click="closeStoreMenu">{{ t('header.gsRewards') }}</NuxtLink>
              </div>

              <div class="mega-link-column gs-stagger">
                <NuxtLink to="/games?platform=mac" @click="closeStoreMenu">macOS</NuxtLink>
                <NuxtLink to="/games?platform=linux" @click="closeStoreMenu">Linux</NuxtLink>
              </div>
            </div>

          </div>
        </div>
      </Transition>
    </div>

    <Teleport to="body">
      <Transition name="nav-sheet-backdrop">
        <div
          v-if="mobileNavOpen"
          class="mobile-nav-backdrop"
          aria-hidden="true"
          @click="closeMobileNav"
        />
      </Transition>
      <Transition name="nav-sheet">
        <div
          v-if="mobileNavOpen"
          id="mobile-store-menu"
          ref="mobileNavPanel"
          class="mobile-nav-sheet"
          role="dialog"
          aria-modal="true"
          :aria-label="t('header.menu')"
          tabindex="-1"
        >
          <div class="mobile-nav-sheet__head">
            <strong>{{ t('header.menu') }}</strong>
            <button
              type="button"
              class="mobile-nav-sheet__close"
              :aria-label="t('header.closeMenu')"
              @click="closeMobileNav"
            >
              <span aria-hidden="true">&times;</span>
            </button>
          </div>
          <nav class="mobile-nav-links" :aria-label="t('header.menu')">
            <NuxtLink to="/games" :class="{ active: route.path === '/games' || route.path.startsWith('/games/') }" @click="closeMobileNav">{{ t('header.store') }}</NuxtLink>
            <NuxtLink to="/community" :class="{ active: route.path === '/community' }" @click="closeMobileNav">{{ t('header.community') }}</NuxtLink>
            <NuxtLink to="/about" :class="{ active: route.path === '/about' }" @click="closeMobileNav">{{ t('header.about') }}</NuxtLink>
            <NuxtLink to="/support" :class="{ active: route.path === '/support' }" @click="closeMobileNav">{{ t('header.support') }}</NuxtLink>
          </nav>
        </div>
      </Transition>
    </Teleport>
  </header>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useAuthStore } from '~/stores/auth'
import ComicBadge from '~/components/comic/ComicBadge.vue'
import { useDialogFocus } from '~/composables/useDialogFocus'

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
  header_image_url?: string
  genres?: Genre[]
}

interface StoreGameResponse {
  data: StoreGame[]
}
const authStore = useAuthStore()
const route = useRoute()
const { apiFetch } = useApi()
const { formatRupiah, calcDiscountPercent } = useFormat()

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
const mobileNavOpen = ref(false)
const mobileNavPanel = ref<HTMLElement | null>(null)
const megaPanel = ref<HTMLElement | null>(null)
// Menghubungkan header dengan pengaturan bahasa global.
const { language: selectedLanguage, setLanguage, t } = useLanguage()
const toast = useToast()
const profilePath = computed(() => authStore.isAdmin ? '/admin' : '/profile')

const closeMobileNav = () => {
  mobileNavOpen.value = false
}

const handleMobileNavResize = () => {
  if (mobileNavOpen.value && window.innerWidth > 600) closeMobileNav()
}

const toggleMobileNav = () => {
  if (mobileNavOpen.value) {
    closeMobileNav()
    return
  }
  closeStoreMenu()
  activeUtilityMenu.value = ''
  closeSearch()
  mobileNavOpen.value = true
}

useDialogFocus(mobileNavOpen, mobileNavPanel, closeMobileNav)

const isStoreNavFloating = ref(false)
const isStoreNavVisible = ref(true)
const isStoreNavTransitioning = ref(false)
const prefersReducedMotion = ref(false)
let reducedMotionQuery: MediaQueryList | null = null
let storeNavTransitionTimer: ReturnType<typeof setTimeout> | undefined
let lastStoreNavScrollY = 0
let storeNavScrollDirection = 0
let storeNavScrollDistance = 0

const onReducedMotionChange = () => {
  prefersReducedMotion.value = reducedMotionQuery?.matches ?? false
}

const revealStoreNav = () => {
  if (!isStoreNavFloating.value || isStoreNavVisible.value) return
  isStoreNavVisible.value = true
  beginStoreNavTransition()
}

const endStoreNavTransition = (event?: TransitionEvent) => {
  if (event && (event.target !== event.currentTarget || !['transform', 'opacity'].includes(event.propertyName))) return
  if (storeNavTransitionTimer) {
    clearTimeout(storeNavTransitionTimer)
    storeNavTransitionTimer = undefined
  }
  isStoreNavTransitioning.value = false
}

const beginStoreNavTransition = () => {
  isStoreNavTransitioning.value = true
  if (storeNavTransitionTimer) clearTimeout(storeNavTransitionTimer)
  storeNavTransitionTimer = setTimeout(() => {
    storeNavTransitionTimer = undefined
    isStoreNavTransitioning.value = false
  }, 450)
}

const getStoreNavHideThreshold = () => {
  const banner = document.querySelector<HTMLElement>('.publisher-banner-section')

  if (!banner) return 80

  const bannerRect = banner.getBoundingClientRect()

  return window.scrollY + bannerRect.top + bannerRect.height / 2
}
const isHeaderInteractionActive = () => {
  if (activeMenu.value || activeUtilityMenu.value || searchOpen.value || mobileNavOpen.value) return true
  const active = document.activeElement
  return active instanceof Element && !!active.closest('.steam-header')
}

const handleStoreNavScroll = () => {
  const currentY = window.scrollY
  const hideThreshold = getStoreNavHideThreshold()
  const previousFloating = isStoreNavFloating.value
  const previousVisible = isStoreNavVisible.value

  if (prefersReducedMotion.value || isHeaderInteractionActive()) {
    isStoreNavFloating.value = currentY >= 80
    isStoreNavVisible.value = true
    storeNavScrollDistance = 0
    lastStoreNavScrollY = currentY
    if (previousFloating !== isStoreNavFloating.value || previousVisible !== isStoreNavVisible.value) {
      if (!prefersReducedMotion.value) beginStoreNavTransition()
    }
    return
  }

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

  if (previousFloating !== isStoreNavFloating.value || previousVisible !== isStoreNavVisible.value) {
    beginStoreNavTransition()
  }

  lastStoreNavScrollY = currentY
}

const focusFirstInPanel = (panel: HTMLElement | null) => {
  if (!import.meta.client || !panel) return
  nextTick(() => {
    const focusable = panel.querySelector<HTMLElement>('a[href], button:not([disabled])')
    ;(focusable || panel)?.focus()
  })
}

const onMenuKeydown = (event: KeyboardEvent, panel: HTMLElement | null) => {
  if (!panel) return
  const focusable = Array.from(panel.querySelectorAll<HTMLElement>('a[href], button:not([disabled])'))
  if (!focusable.length) return

  const current = document.activeElement as HTMLElement | null
  const index = focusable.indexOf(current)

  if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
    event.preventDefault()
    const delta = event.key === 'ArrowDown' ? 1 : -1
    const nextIndex = index < 0
      ? (event.key === 'ArrowDown' ? 0 : focusable.length - 1)
      : (index + delta + focusable.length) % focusable.length
    focusable[nextIndex]?.focus()
  } else if (event.key === 'Home') {
    event.preventDefault()
    focusable[0]?.focus()
  } else if (event.key === 'End') {
    event.preventDefault()
    focusable[focusable.length - 1]?.focus()
  }
}

const accountInitials = computed(() => {
  const name = authStore.user?.display_name || authStore.user?.name || 'User'
  return name.trim().slice(0, 2).toUpperCase()
})

const toggleMenu = async (menu: string) => {
  activeUtilityMenu.value = ''
  if (mobileNavOpen.value) closeMobileNav()
  activeMenu.value = activeMenu.value === menu ? '' : menu
  if (activeMenu.value) {
    await nextTick()
    focusFirstInPanel(megaPanel.value)
  }
}

const closeStoreMenu = () => {
  activeMenu.value = ''
  showAllTags.value = false
}

const closeStoreMenuAndFocus = () => {
  if (!activeMenu.value) return
  const menu = activeMenu.value
  activeMenu.value = ''
  showAllTags.value = false
  document.querySelector<HTMLElement>(`[data-menu-trigger="${menu}"]`)?.focus()
}

const closeUtilityMenuAndFocus = () => {
  if (!activeUtilityMenu.value) return
  const menu = activeUtilityMenu.value === 'account-language' ? 'account' : activeUtilityMenu.value
  activeUtilityMenu.value = ''
  document.querySelector<HTMLElement>(`[data-utility-trigger="${menu}"]`)?.focus()
}

const handleEscape = (event: KeyboardEvent) => {
  if (event.key !== 'Escape') return
  // useDialogFocus menangani Escape + focus trap saat bottom sheet mobile terbuka.
  if (mobileNavOpen.value) return
  if (activeMenu.value) {
    event.preventDefault()
    closeStoreMenuAndFocus()
    return
  }
  if (activeUtilityMenu.value) {
    event.preventDefault()
    closeUtilityMenuAndFocus()
    return
  }
  if (searchOpen.value) {
    event.preventDefault()
    closeSearch()
    searchBoxRef.value?.querySelector<HTMLInputElement>('input')?.focus()
  }
}

const handleStoreMenuOutsideClick = (event: MouseEvent) => {
  const target = event.target as Node
  const menu = document.querySelector('.store-nav-wrap')

  if (menu && !menu.contains(target)) {
    closeStoreMenu()
  }
  if (searchBoxRef.value && !searchBoxRef.value.contains(target)) {
    closeSearch()
  }
}

const handleUtilityMenuOutsideClick = (event: MouseEvent) => {
  if (!activeUtilityMenu.value) return
  const target = event.target as Node
  const dropdowns = document.querySelectorAll('.utility-dropdown, .profile-dropdown')
  for (const dropdown of dropdowns) {
    if (dropdown.contains(target)) return
  }
  activeUtilityMenu.value = ''
}

// --- Homepage search autocomplete (Stage H) ---
// Sumber data: katalog publik yang sudah ada (/games, hanya game published).
// Fokus/input kosong memakai cache game populer yang sudah dimuat header;
// saat mengetik dipakai debounce 300ms dengan sequence guard agar respons
// lama tidak menimpa hasil terbaru.
const searchBoxRef = ref<HTMLElement | null>(null)
const searchOpen = ref(false)
const searchLoading = ref(false)
const searchError = ref(false)
const searchResults = ref<StoreGame[]>([])
const highlightedIndex = ref(-1)
let searchTimer: ReturnType<typeof setTimeout> | undefined
let searchEscapeGuard = false
let searchEscapeValue = ''
let searchEscapeGuardTimer: ReturnType<typeof setTimeout> | undefined
let searchSeq = 0

const trimmedQuery = computed(() => searchQuery.value.trim())
const searchAllHref = computed(() =>
  trimmedQuery.value ? { path: '/games', query: { q: trimmedQuery.value } } : '/games'
)
const highlightedOptionId = computed(() =>
  highlightedIndex.value >= 0 && searchResults.value[highlightedIndex.value]
    ? `search-result-${searchResults.value[highlightedIndex.value].id}`
    : undefined
)

const hasDiscount = (game: StoreGame) =>
  !game.is_free && game.discount_price > 0 && game.discount_price < game.price
const discountPercent = (game: StoreGame) => calcDiscountPercent(game.price, game.discount_price)
const genreText = (game: StoreGame) =>
  (game.genres || []).slice(0, 2).map(genre => genre.name).join(' · ')

async function fetchSearchResults(query: string) {
  const seq = ++searchSeq
  searchLoading.value = true
  searchError.value = false
  try {
    const response = await apiFetch<StoreGameResponse>('/games', {
      query: { page: 1, limit: 6, sort: 'popular', ...(query ? { q: query } : {}) }
    })
    if (seq !== searchSeq) return
    searchResults.value = response.data || []
  } catch {
    if (seq !== searchSeq) return
    searchError.value = true
    searchResults.value = []
  } finally {
    if (seq === searchSeq) searchLoading.value = false
  }
}

function openSearch() {
  searchOpen.value = true
  highlightedIndex.value = -1
  if (!trimmedQuery.value) {
    if (storeGames.value.length) {
      searchSeq++
      searchLoading.value = false
      searchError.value = false
      searchResults.value = storeGames.value.slice(0, 6)
    } else {
      void fetchSearchResults('')
    }
  }
}

function onSearchInput(event?: Event) {
  if (searchEscapeGuard && !searchQuery.value) {
    searchQuery.value = searchEscapeValue
    const input = event?.target as HTMLInputElement | null
    if (input && input.value !== searchEscapeValue) input.value = searchEscapeValue
    return
  }
  searchOpen.value = true
  highlightedIndex.value = -1
  if (searchTimer) clearTimeout(searchTimer)
  const query = trimmedQuery.value
  searchTimer = setTimeout(() => { void fetchSearchResults(query) }, 300)
}

function closeSearch() {
  searchOpen.value = false
  highlightedIndex.value = -1
  if (searchTimer) clearTimeout(searchTimer)
  searchSeq++
}

function onSearchKeydown(event: KeyboardEvent) {
  if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
    event.preventDefault()
    if (!searchOpen.value) openSearch()
    if (!searchResults.value.length) return
    const delta = event.key === 'ArrowDown' ? 1 : -1
    highlightedIndex.value = Math.min(
      searchResults.value.length - 1,
      Math.max(0, highlightedIndex.value + delta)
    )
  } else if (event.key === 'Escape') {
    event.preventDefault()
    event.stopPropagation()
    searchEscapeValue = searchQuery.value
    searchEscapeGuard = true
    if (searchEscapeGuardTimer) clearTimeout(searchEscapeGuardTimer)
    searchEscapeGuardTimer = setTimeout(() => {
      searchEscapeGuard = false
      searchEscapeGuardTimer = undefined
    }, 0)
    closeSearch()
  }
}

function submitSearch() {
  const game = highlightedIndex.value >= 0 ? searchResults.value[highlightedIndex.value] : undefined
  closeSearch()
  activeMenu.value = ''
  if (game) {
    navigateTo(`/games/${game.slug}`)
    return
  }
  searchStore()
}

watch(() => route.fullPath, () => {
  closeSearch()
  closeStoreMenu()
  activeUtilityMenu.value = ''
  if (mobileNavOpen.value) closeMobileNav()
})
const searchStore = () => {
  const q = searchQuery.value.trim()
  navigateTo(q ? { path: '/games', query: { q } } : '/games')
  activeMenu.value = ''
}

const toggleUtilityMenu = async (menu: string) => {
  activeMenu.value = ''
  if (mobileNavOpen.value) closeMobileNav()
  activeUtilityMenu.value = activeUtilityMenu.value === menu ? '' : menu
  if (activeUtilityMenu.value) {
    await nextTick()
    const panel = document.getElementById(
      menu === 'account-language' ? 'utility-account' : `utility-${menu}`
    )
    focusFirstInPanel(panel)
  }
}

const chooseLanguage = (language: string) => {
  const menu = activeUtilityMenu.value === 'account-language' ? 'account' : activeUtilityMenu.value
  setLanguage(language)
  activeUtilityMenu.value = ''
  if (menu) {
    document.querySelector<HTMLElement>(`[data-utility-trigger="${menu}"]`)?.focus()
  }
}

onMounted(async () => {
  reducedMotionQuery = window.matchMedia('(prefers-reduced-motion: reduce)')
  prefersReducedMotion.value = reducedMotionQuery.matches
  reducedMotionQuery.addEventListener('change', onReducedMotionChange)

  lastStoreNavScrollY = window.scrollY
  isStoreNavFloating.value = window.scrollY >= 80
  isStoreNavVisible.value = true

  window.addEventListener('scroll', handleStoreNavScroll, { passive: true })
  window.addEventListener('resize', handleMobileNavResize)
  document.addEventListener('click', handleStoreMenuOutsideClick)
  document.addEventListener('click', handleUtilityMenuOutsideClick)
  document.addEventListener('keydown', handleEscape)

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
  window.removeEventListener('resize', handleMobileNavResize)
  document.removeEventListener('click', handleStoreMenuOutsideClick)
  document.removeEventListener('click', handleUtilityMenuOutsideClick)
  document.removeEventListener('keydown', handleEscape)
  if (reducedMotionQuery) {
    reducedMotionQuery.removeEventListener('change', onReducedMotionChange)
    reducedMotionQuery = null
  }
  if (searchTimer) clearTimeout(searchTimer)
  if (searchEscapeGuardTimer) clearTimeout(searchEscapeGuardTimer)
  if (storeNavTransitionTimer) clearTimeout(storeNavTransitionTimer)
  searchSeq++
})
</script>

<style scoped>
.signin-menu {
  min-width: 190px;
}

.signin-menu strong {
  display: block;
  padding: 10px 13px;
  color: var(--gs-color-text);
  font-size: 11px;
  font-weight: 600;
  text-transform: uppercase;
  border-bottom: 1px solid var(--gs-color-border);
}

.signin-menu a {
  display: block;
  padding: 10px 13px;
  color: var(--gs-color-text);
  font-size: 13px;
  text-decoration: none;
  transition: color 0.2s ease, background-color 0.2s ease;
}

.signin-menu a:hover {
  color: var(--gs-color-accent-hover);
  background: rgba(107, 31, 51, 0.08);
}

.steam-header {
  position: relative;
  /* Sejumlah halaman memberi z-index pada anak langsungnya; header harus tetap
     berada di atas konten agar dropdown profil/utilitas tidak tertutup. */
  z-index: 100 !important;
  color: var(--gs-color-text-on-accent);
  font-family: Arial, Helvetica, sans-serif;
  max-width: 100%;
  overflow-x: clip;
}

.top-bar {
  min-height: 100px;
  background: var(--gs-color-primary);
  border-bottom: 4px solid var(--gs-color-text-on-accent);
  box-shadow: 0 5px 0 var(--gs-color-accent);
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
  color: var(--gs-color-text-on-accent);
  text-decoration: none;
  transition: transform 0.2s ease;
}

.brand:hover {
  transform: translateY(-1px);
}

.brand-icon {
  display: grid;
  place-items: center;
  width: 48px;
  height: 44px;
  background: var(--gs-color-accent);
  color: var(--gs-color-text-on-accent);
  border: 1.5px solid var(--gs-color-text-on-accent);
  box-shadow: 3px 3px 0 var(--gs-color-text-on-accent);
  font-size: 28px;
  font-weight: 900;
  font-style: italic;
}

.brand-name span:first-child {
  color: var(--gs-color-secondary) !important;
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
  color: var(--gs-color-text-on-accent);
  font-family: "Arial Black", Arial, sans-serif;
  font-size: 15px;
  font-weight: 700;
  text-decoration: none;
  transition: color 0.2s ease, transform 0.2s ease;
}

.main-nav a:hover {
  color: var(--gs-color-secondary);
  transform: translateY(-1px);
}

.main-nav a.active {
  color: var(--gs-color-secondary);
}

.main-nav a.active::after {
  position: absolute;
  right: 0;
  bottom: 0;
  left: 0;
  height: 2px;
  background: var(--gs-color-secondary);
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
  color: var(--gs-color-text-on-accent);
  text-decoration: none;
}

.account-nav a:hover,
.account-nav button:hover {
  color: var(--gs-color-secondary);
}

.account-nav button {
  background: transparent;
}

.admin-link {
  color: var(--gs-color-secondary) !important;
}

.account-name {
  max-width: 100px;
  overflow: hidden;
  color: var(--gs-color-secondary);
  text-overflow: ellipsis;
}

.cart-link {
  padding: 5px 8px;
  background: var(--gs-color-primary);
}

.store-nav-wrap {
  background: var(--gs-color-primary);
  border-bottom: 1.5px solid var(--gs-color-text-on-accent);
  box-shadow: 0 3px 8px rgba(18, 18, 18, 0.10);
  transition:
    transform 0.38s cubic-bezier(0.22, 0.61, 0.36, 1),
    opacity 0.28s ease;
  will-change: auto;
}

.store-nav-wrap.is-transitioning {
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
  color: var(--gs-color-text-on-accent);
  font-size: 13px;
  font-weight: 600;
  white-space: nowrap;
  transition: color 0.2s ease, transform 0.2s ease;
}

.nav-item span {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 10px;
  height: 14px;
  margin-left: 0;
  color: var(--gs-color-text-on-accent);
  font-size: 16px;
  font-weight: 700;
  line-height: 1;
}

.nav-item:hover {
  color: var(--gs-color-secondary);
  transform: translateY(-1px);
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
  background: var(--gs-color-surface-raised);
  border: 1px solid var(--gs-color-border);
  box-shadow: 0 6px 16px rgba(18, 18, 18, 0.16);
}

.dropdown-menu a {
  padding: 9px 13px;
  color: var(--gs-color-text);
  font-size: 12px;
  text-decoration: none;
}

.dropdown-menu a:hover {
  background: var(--gs-color-surface-muted);
  color: var(--gs-color-accent-hover);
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
  color: var(--gs-color-text-muted);
  font-size: 11px;
}

.store-search {
  display: flex;
  height: 34px;
  min-width: 130px;
  flex: 1;
  overflow: hidden;
  border: 1px solid var(--gs-color-border);
  border-radius: 0;
  background: var(--gs-color-surface-raised);
  transition: border-color 0.2s ease;
}

.store-search:focus-within {
  border-color: var(--gs-color-primary);
}

.store-search input {
  width: 100%;
  min-width: 0;
  padding: 0 10px;
  outline: none;
  background: transparent;
  color: var(--gs-color-text);
  font-size: 13px;
  font-style: normal;
}

.store-search input:focus-visible {
  outline: 2px solid var(--gs-color-focus);
  outline-offset: -2px;
}

.store-search input::placeholder {
  color: var(--gs-color-text-muted);
}

.store-search button {
  display: grid;
  width: 32px;
  flex-shrink: 0;
  place-items: center;
  background: var(--gs-color-accent);
  color: var(--gs-color-text-on-accent);
  transition: background-color 0.2s ease, transform 0.2s ease;
}

.store-search button:hover {
  background: var(--gs-color-accent-hover);
}

.store-search button:active {
  transform: scale(0.98);
}

.store-search button:focus-visible {
  outline: 3px solid var(--gs-color-text-on-accent);
  outline-offset: -3px;
}

.store-search svg {
  width: 17px;
  fill: none;
  stroke: var(--gs-color-text-on-accent);
  stroke-width: 2.5;
}

.wishlist-link {
  flex-shrink: 0;
  color: var(--gs-color-text-on-accent);
  font-size: 11px;
  text-decoration: none;
  white-space: nowrap;
  transition: color 0.2s ease, transform 0.2s ease;
}

.wishlist-link span {
  color: var(--gs-color-secondary);
  font-size: 15px;
}

.wishlist-link:hover {
  color: var(--gs-color-secondary);
  transform: translateY(-1px);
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
  background: var(--gs-color-primary);
  color: var(--gs-color-text-on-accent);
  font-size: 11px;
  text-decoration: none;
  white-space: nowrap;
  cursor: pointer;
  transition: background-color 0.2s ease, color 0.2s ease, transform 0.2s ease;
}

.utility-button:hover {
  background: var(--gs-color-accent);
  color: var(--gs-color-text-on-accent);
  transform: translateY(-1px);
}

.utility-button:active {
  transform: translateY(1px) scale(0.98);
}

.install-button {
  background: var(--gs-color-accent);
  color: var(--gs-color-text-on-accent);
}

.install-button:hover {
  background: var(--gs-color-accent-hover);
}

.notification-button {
  width: 31px;
  font-size: 16px;
}

.notification-dot {
  background: var(--gs-color-secondary);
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
  border: 1px solid var(--gs-color-border);
  background: var(--gs-color-surface-raised);
  box-shadow: 0 5px 14px rgba(18, 18, 18, 0.12);
  color: var(--gs-color-text);
}

.notification-menu strong {
  display: block;
  margin-bottom: 12px;
  color: var(--gs-color-text);
}

.notification-menu p {
  margin-bottom: 8px;
}

.notification-demo {
  color: var(--gs-color-text-muted);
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
  color: var(--gs-color-text);
  text-align: left;
  cursor: pointer;
  transition: color 0.2s ease, background-color 0.2s ease;
}

.language-menu button:hover {
  background: var(--gs-color-surface-muted);
  color: var(--gs-color-accent-hover);
}

.wishlist-link.router-link-active, .game-cart-link.router-link-active {
  box-shadow: inset 0 -3px var(--gs-color-secondary);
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
  color: var(--gs-color-secondary);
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
  color: var(--gs-color-text);
  background: var(--gs-color-surface-raised);
  /* Backdrop blur dihapus: panel memakai background solid opaque sehingga
     blur di belakang panel tidak terlihat, tetapi tetap membebani kompositor.
     Blur dekoratif tetap di ::before. */
  border: 1.5px solid var(--gs-color-text-on-accent);
  border-top: 2px solid var(--gs-color-accent);
  box-shadow: 0 12px 28px rgba(18, 18, 18, 0.18);
}

.mega-panel::before {
  position: absolute;
  inset: -25px 0 0;
  z-index: 0;
  content: '';
  pointer-events: none;
  background:
    radial-gradient(ellipse at 18% 10%, rgba(107, 31, 51, 0.18), transparent 58%),
    radial-gradient(ellipse at 82% 35%, rgba(18, 18, 18, 0.12), transparent 60%),
    linear-gradient(180deg, var(--gs-color-surface-raised), var(--gs-color-surface));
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
  transition: opacity 180ms ease, transform 220ms var(--gs-ease);
}

.mega-fade-enter-from,
.mega-fade-leave-to {
  opacity: 0;
  transform: translateY(-4px);
}

.mega-panel h3 {
  margin: 0 0 13px;
  color: var(--gs-color-text);
  font-size: 14px;
  font-weight: 600;
}

.mega-panel [aria-disabled] {
  color: var(--gs-color-text-muted);
  font-size: 12px;
  cursor: not-allowed;
}
.main-nav [aria-disabled] {
  color: var(--gs-color-secondary);
  font-size: 12px;
  cursor: not-allowed;
}
.mega-panel a {
  color: var(--gs-color-text);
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
  color: var(--gs-color-accent-hover);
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
  border: 1px solid var(--gs-color-border);
  background: var(--gs-color-surface-raised);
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
  background: var(--gs-color-surface-raised);
  color: var(--gs-color-text);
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
  background: var(--gs-color-surface-muted);
  transition: background-color 0.22s ease, transform 0.22s ease;
}

.mega-game-row:hover {
  background: rgba(107, 31, 51, 0.08);
  transform: translateX(2px);
}

.mega-game-row img,
.mega-game-placeholder {
  width: 92px;
  height: 54px;
  flex-shrink: 0;
  object-fit: cover;
  background: var(--gs-color-surface-raised);
}

.mega-game-placeholder {
  display: grid;
  place-items: center;
  color: var(--gs-color-text-muted);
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
  color: var(--gs-color-text);
  font-size: 12px;
  font-weight: 500;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.mega-game-info span {
  color: var(--gs-color-accent);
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
  background: var(--gs-color-surface-muted);
  text-align: center;
  transition: background 0.22s ease;
}

.mega-calendar-content:hover {
  background: rgba(107, 31, 51, 0.08);
}

.mega-calendar-content:hover p {
  color: var(--gs-color-text);
}

.mega-calendar-content p {
  color: var(--gs-color-text-muted);
  font-size: 13px;
  transition: color 0.22s ease;
}

.mega-calendar-content a {
  padding: 10px 16px;
  background: var(--gs-color-accent);
  color: var(--gs-color-text-on-accent);
  font-size: 12px;
  transition: transform 0.2s ease, background 0.2s ease;
}

.mega-calendar-content a:hover {
  background: var(--gs-color-accent-hover);
  transform: translateY(2px);
}

.mega-recommendation-links {
  padding-top: 27px;
}

.mega-muted {
  color: var(--gs-color-text-muted);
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
  background: var(--gs-color-surface-raised);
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
  background: repeating-conic-gradient(var(--gs-color-surface-muted) 0% 25%, var(--gs-color-surface-raised) 0% 50%) 50% / 8px 8px;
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
  background: var(--gs-color-surface-raised);
  border-radius: 8px;
  color: var(--gs-color-text);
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
  border-top: 1px solid rgba(107, 31, 51, 0.08);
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
  color: var(--gs-color-text);
  background: rgba(107, 31, 51, 0.08);
  border: 1px solid rgba(107, 31, 51, 0.12);
  border-radius: 999px;
  font-size: 11px;
  white-space: nowrap;
  transition: color 0.2s ease, background 0.2s ease, transform 0.2s ease;
}

.mega-tags-grid a:hover {
  color: var(--gs-color-accent-hover);
  background: rgba(107, 31, 51, 0.12);
  transform: translateY(2px);
}

.mega-tags-view-all {
  flex: 0 0 auto;
  padding: 7px 3px;
  color: var(--gs-color-accent) !important;
  font-size: 11px;
  white-space: nowrap;
  transition: color 0.2s ease, transform 0.2s ease;
}

.mega-tags-view-all:hover {
  color: var(--gs-color-accent-hover) !important;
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
  color: var(--gs-color-accent);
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
  color: var(--gs-color-accent-hover);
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
  background: var(--gs-color-primary);
  border: 1px solid var(--gs-color-text-on-accent);
  color: var(--gs-color-text-on-accent);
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
  color: var(--gs-color-secondary);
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
    position: static;
    width: 100%;
    flex-wrap: wrap;
    justify-content: space-between;
    margin-left: auto;
  }

  .store-nav {
    width: calc(100% - 20px);
    gap: 16px;
  }

  .store-search {
    min-width: 150px;
  }

  /* Di mobile utility-actions menjadi baris penuh; dropdown item kiri
     (Masuk/Notifikasi) harus menempel kiri agar tidak keluar viewport. */
  .utility-actions > .utility-dropdown:first-child .utility-menu {
    right: auto;
    left: 0;
    max-width: calc(100vw - 32px);
  }

  .utility-actions .utility-menu {
    max-width: calc(100vw - 32px);
  }
}

/* ACCOUNT MENU */
.guest-signin {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-height: 29px;
  padding: 5px 9px;
  color: var(--gs-color-text-on-accent);
  font-size: 11px;
  text-decoration: none;
  white-space: nowrap;
  transition: color 0.2s ease, transform 0.2s ease;
}

.guest-signin:hover {
  color: var(--gs-color-secondary);
  transform: translateY(-1px);
}

.guest-signin:active {
  transform: translateY(1px) scale(0.98);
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
  color: var(--gs-color-text-on-accent);
  cursor: pointer;
  transition: background-color 0.2s ease, color 0.2s ease, transform 0.2s ease;
}

.profile-trigger:hover {
  background: var(--gs-color-primary);
  color: var(--gs-color-secondary);
  transform: translateY(-1px);
}

.profile-trigger:active {
  transform: translateY(1px) scale(0.98);
}
.profile-avatar-link {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  text-decoration: none;
  transition: transform 0.2s ease;
}

.profile-avatar-link:hover {
  transform: translateY(-1px);
}

.profile-avatar {
  display: grid;
  width: 27px;
  height: 27px;
  flex-shrink: 0;
  place-items: center;
  border-radius: 50%;
  object-fit: cover;
  background: var(--gs-color-accent);
}

.profile-avatar-fallback {
  color: var(--gs-color-text-on-accent);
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
  color: var(--gs-color-secondary);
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
  border: 1px solid var(--gs-color-border);
  background: var(--gs-color-surface-raised);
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
  color: var(--gs-color-text);
  font-size: 11px;
  text-align: left;
  text-decoration: none;
  cursor: pointer;
  transition: color 0.2s ease, background-color 0.2s ease;
}

.profile-menu a:hover,
.profile-menu-button:hover {
  background: var(--gs-color-surface-muted);
  color: var(--gs-color-accent-hover);
}

.profile-language-list {
  display: flex;
  flex-direction: column;
  padding: 3px 0 3px 10px;
  background: var(--gs-color-surface-raised);
}

.profile-language-list button {
  padding: 7px 12px;
  background: transparent;
  color: var(--gs-color-text-muted);
  font-size: 10px;
  text-align: left;
  cursor: pointer;
  transition: color 0.2s ease;
}

.profile-language-list button:hover {
  color: var(--gs-color-accent-hover);
}

.profile-menu .profile-admin-link {
  color: var(--gs-color-accent);
}

.profile-menu-divider {
  height: 1px;
  margin: 4px 0;
  background: var(--gs-color-border);
}

.profile-menu .signout-button {
  color: var(--gs-color-accent);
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
  color: var(--gs-color-text-on-accent);
  font-size: 11px;
  text-decoration: none;
  white-space: nowrap;
  transition: color 0.2s ease, transform 0.2s ease;
}

.game-cart-link span {
  font-size: 12px;
}

.game-cart-link:hover {
  color: var(--gs-color-secondary);
  transform: translateY(-1px);
}
.brand:focus-visible,
.main-nav a:focus-visible,
.utility-button:focus-visible,
.guest-signin:focus-visible,
.profile-trigger:focus-visible,
.profile-avatar-link:focus-visible,
.nav-item:focus-visible,
.wishlist-link:focus-visible,
.game-cart-link:focus-visible {
  outline: 3px solid var(--gs-color-text-on-accent);
  outline-offset: 3px;
}

/* Stage H — homepage search autocomplete (Warm Light, design-system) */
.search-autocomplete {
  position: relative;
  flex: 1;
  min-width: 130px;
}

.search-autocomplete .store-search {
  width: 100%;
}

.search-dropdown {
  position: absolute;
  top: calc(100% + 8px);
  right: 0;
  left: 0;
  z-index: 200;
  min-width: min(430px, calc(100vw - 32px));
  max-height: min(500px, 72vh);
  overflow-y: auto;
  overflow-x: hidden;
  color: var(--gs-color-text);
  background: var(--gs-color-surface-raised);
  border: 1.5px solid var(--gs-color-border);
  border-radius: var(--gs-radius-card, 14px 20px 14px 22px / 20px 14px 22px 16px);
  box-shadow: 7px 7px 0 rgba(42, 43, 46, 0.22);
}

.search-dropdown-enter-active,
.search-dropdown-leave-active {
  transition: opacity 180ms ease, transform 180ms ease;
}

.search-dropdown-enter-from,
.search-dropdown-leave-to {
  opacity: 0;
  transform: translateY(-4px);
}

.search-dropdown-label {
  margin: 0;
  padding: 10px 14px 8px;
  color: var(--gs-color-text-muted);
  font-family: var(--gs-font-heading);
  font-size: 11px;
  font-weight: 800;
  letter-spacing: 0.1em;
  text-transform: uppercase;
  border-bottom: 1px solid var(--gs-color-border);
}

.search-result {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 9px 12px;
  color: var(--gs-color-text);
  text-decoration: none;
  border-bottom: 1px solid var(--gs-color-border);
  transition: background-color 160ms ease;
}

.search-result:hover,
.search-result.active {
  background: var(--gs-color-surface-muted);
}

.search-result-cover {
  width: 92px;
  height: 54px;
  flex-shrink: 0;
  overflow: hidden;
  border: 1px solid var(--gs-color-border);
  border-radius: 8px;
  background: var(--gs-color-surface-muted);
}

.search-result-cover img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  display: block;
  transition: transform 300ms var(--gs-ease, ease);
}

.search-result:hover .search-result-cover img,
.search-result.active .search-result-cover img {
  transform: scale(1.05);
}

.search-result-placeholder {
  display: grid;
  place-items: center;
  width: 100%;
  height: 100%;
  padding: 4px;
  color: var(--gs-color-text-muted);
  font-size: 10px;
  font-weight: 700;
  text-align: center;
}

.search-result-info {
  display: flex;
  min-width: 0;
  flex: 1;
  flex-direction: column;
  gap: 3px;
}

.search-result-info strong {
  overflow: hidden;
  font-family: var(--gs-font-heading);
  font-size: 14px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.search-result-info > span {
  overflow: hidden;
  color: var(--gs-color-text-muted);
  font-size: 11px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.search-result-price {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  gap: 8px;
  font-size: 12px;
}

.search-price-stack {
  display: inline-flex;
  flex-direction: column;
  line-height: 1.25;
  text-align: right;
}

.search-price-stack del {
  color: var(--gs-color-text-muted);
  font-size: 10px;
}

.search-price-stack strong {
  color: var(--gs-color-accent);
}

.search-dropdown-state {
  margin: 0;
  padding: 18px 14px;
  color: var(--gs-color-text-muted);
  font-size: 12px;
  text-align: center;
}

.search-dropdown-state--error {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 10px;
  flex-wrap: wrap;
}

.search-retry {
  padding: 4px 10px;
  color: var(--gs-color-text-on-accent);
  background: var(--gs-color-accent);
  border: 1.5px solid var(--gs-color-text);
  border-radius: var(--gs-radius-btn, 10px 14px 10px 16px / 14px 10px 16px 12px);
  font-weight: 800;
  cursor: pointer;
}

.search-view-all {
  display: block;
  padding: 11px 14px;
  color: var(--gs-color-accent);
  font-family: var(--gs-font-heading);
  font-size: 12px;
  font-weight: 800;
  text-align: center;
  text-decoration: none;
  background: var(--gs-color-surface);
  transition: background-color 160ms ease, color 160ms ease;
}

.search-view-all:hover {
  color: var(--gs-color-text-on-accent);
  background: var(--gs-color-accent);
}

.header-pop-enter-active,
.header-pop-leave-active {
  transition: opacity 140ms ease, transform 140ms var(--gs-ease, cubic-bezier(0.22, 1, 0.36, 1));
}
.header-pop-enter-from,
.header-pop-leave-to {
  opacity: 0;
  transform: translateY(-4px);
}

@media (max-width: 850px) {
  .store-nav {
    flex-wrap: wrap;
    overflow: visible;
  }

  .search-autocomplete {
    flex: 1 1 100%;
    min-width: 0;
  }
}

.mega-panel a:focus-visible,
.utility-menu a:focus-visible,
.profile-menu a:focus-visible,
.profile-menu button:focus-visible,
.nav-item:focus-visible,
.profile-trigger:focus-visible,
.utility-button:focus-visible,
.guest-signin:focus-visible,
.search-retry:focus-visible,
.search-view-all:focus-visible {
  outline: 2px solid var(--gs-color-accent-hover);
  outline-offset: 2px;
}

.nav-hamburger {
  display: none;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 5px;
  width: 44px;
  height: 44px;
  margin-left: auto;
  padding: 0;
  border: 1.5px solid rgba(242, 232, 213, 0.65);
  border-radius: 8px;
  background: transparent;
  color: var(--gs-color-text-on-accent);
  cursor: pointer;
  flex-shrink: 0;
  transition: background-color 160ms ease, border-color 160ms ease;
}

.nav-hamburger:hover {
  border-color: var(--gs-color-secondary);
  background: rgba(242, 232, 213, 0.08);
}

.nav-hamburger:focus-visible {
  outline: 2px solid var(--gs-color-text-on-accent);
  outline-offset: 2px;
}

.nav-hamburger-bar {
  display: block;
  width: 20px;
  height: 2px;
  border-radius: 2px;
  background: var(--gs-color-text-on-accent);
  transition: transform 220ms var(--gs-ease), opacity 160ms ease;
}

.nav-hamburger[aria-expanded="true"] .nav-hamburger-bar:nth-child(1) {
  transform: translateY(7px) rotate(45deg);
}

.nav-hamburger[aria-expanded="true"] .nav-hamburger-bar:nth-child(2) {
  opacity: 0;
  transform: scaleX(0.4);
}

.nav-hamburger[aria-expanded="true"] .nav-hamburger-bar:nth-child(3) {
  transform: translateY(-7px) rotate(-45deg);
}

.mobile-nav-backdrop {
  position: fixed;
  inset: 0;
  /* Di bawah header (z-index 100) agar tombol X pada top bar tetap bisa diklik;
     konten halaman tetap tertutup dan gelap. Sheet sendiri di atas segalanya. */
  z-index: 90;
  background: rgba(42, 43, 46, 0.55);
}

.mobile-nav-sheet {
  position: fixed;
  right: 0;
  bottom: 0;
  left: 0;
  z-index: 1401;
  max-height: min(80vh, 520px);
  overflow-y: auto;
  padding: 0.9rem 1.1rem calc(1.1rem + env(safe-area-inset-bottom, 0px));
  border-top: 3px solid var(--gs-color-accent);
  border-radius: 18px 18px 0 0;
  background: var(--gs-color-surface-raised);
  box-shadow: 0 -12px 32px rgba(18, 18, 18, 0.28);
  color: var(--gs-color-text);
  outline: none;
}

.mobile-nav-sheet__head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  margin-bottom: 0.45rem;
  padding-bottom: 0.35rem;
  border-bottom: 1px solid var(--gs-color-border);
  color: var(--gs-color-text-muted);
  font-family: var(--gs-font-heading);
  font-size: 0.78rem;
  font-weight: 800;
  letter-spacing: 0.08em;
  text-transform: uppercase;
}

.mobile-nav-sheet__close {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 44px;
  height: 44px;
  padding: 0;
  border: 1.5px solid var(--gs-color-border);
  border-radius: 999px;
  background: var(--gs-color-surface);
  color: var(--gs-color-text);
  font-size: 1.5rem;
  line-height: 1;
  cursor: pointer;
  transition: transform 160ms var(--gs-ease-spring), background-color 160ms ease, color 160ms ease;
}

.mobile-nav-sheet__close:hover {
  background: var(--gs-color-accent);
  color: var(--gs-color-text-on-accent);
  transform: scale(1.04);
}

.mobile-nav-sheet__close:focus-visible {
  outline: 2px solid var(--gs-color-focus);
  outline-offset: 2px;
}

.mobile-nav-links {
  display: flex;
  flex-direction: column;
}

.mobile-nav-links a {
  display: flex;
  align-items: center;
  min-height: 52px;
  padding: 0.35rem 0.6rem;
  border-bottom: 1px solid var(--gs-color-border);
  border-left: 4px solid transparent;
  color: var(--gs-color-text);
  font-family: "Arial Black", Arial, sans-serif;
  font-size: 15px;
  font-weight: 800;
  letter-spacing: 0.02em;
  text-decoration: none;
  transition: color 140ms ease, background-color 140ms ease, border-color 140ms ease;
}

.mobile-nav-links a:last-child {
  border-bottom: 0;
}

.mobile-nav-links a:hover {
  background: var(--gs-color-surface-muted);
  color: var(--gs-color-accent);
}

.mobile-nav-links a.active {
  border-left-color: var(--gs-color-accent);
  color: var(--gs-color-accent);
}

.mobile-nav-links a:focus-visible {
  outline: 2px solid var(--gs-color-focus);
  outline-offset: -2px;
}

.nav-sheet-enter-active,
.nav-sheet-leave-active {
  transition: transform 260ms var(--gs-ease), opacity 200ms ease;
}

.nav-sheet-enter-from,
.nav-sheet-leave-to {
  opacity: 0;
  transform: translateY(100%);
}

.nav-sheet-backdrop-enter-active,
.nav-sheet-backdrop-leave-active {
  transition: opacity 200ms ease;
}

.nav-sheet-backdrop-enter-from,
.nav-sheet-backdrop-leave-to {
  opacity: 0;
}

@media (max-width: 600px) {
  .nav-hamburger {
    display: inline-flex;
  }

  .main-nav {
    display: none;
  }

  .steam-header.mobile-nav-open .store-nav-wrap {
    visibility: hidden;
    pointer-events: none;
  }
}

@media (prefers-reduced-motion: reduce) {
  .mega-fade-enter-active,
  .mega-fade-leave-active {
    transition: none;
  }

  .mega-fade-enter-from,
  .mega-fade-leave-to {
    transform: none;
  }

  .search-dropdown-enter-active,
  .search-dropdown-leave-active,
  .search-result,
  .search-result-cover img,
  .header-pop-enter-active,
  .header-pop-leave-active {
    transition: none;
  }

  .search-result:hover .search-result-cover img,
  .search-result.active .search-result-cover img {
    transform: none;
  }

  .header-pop-enter-from,
  .header-pop-leave-to {
    transform: none;
  }

  .store-nav-wrap,
  .store-nav-wrap.is-transitioning,
  .nav-hamburger,
  .nav-hamburger-bar,
  .mobile-nav-sheet__close,
  .mobile-nav-links a,
  .nav-sheet-enter-active,
  .nav-sheet-leave-active,
  .nav-sheet-backdrop-enter-active,
  .nav-sheet-backdrop-leave-active {
    transition: none;
  }

  .nav-sheet-enter-from,
  .nav-sheet-leave-to {
    transform: none;
  }

  .nav-item:hover,
  .main-nav a:hover,
  .brand:hover,
  .guest-signin:hover,
  .game-cart-link:hover,
  .mega-link-column a:hover,
  .mega-left-links a:hover,
  .mega-recommendation-links a:hover,
  .mega-ways-links a:hover,
  .mobile-nav-sheet__close:hover {
    transform: none;
  }
}


</style>
