
<template>
  <div class="steam-home">
    <TheHeader />

    <!-- PUBLISHER PROMOTION BANNER -->
    <section v-if="activePublisherBanner" class="publisher-banner-section">
      <NuxtLink
        :to="activePublisherBanner.link_url || '/games'"
        class="publisher-banner-link"
        :aria-label="activePublisherBanner.title"
      >
        <img
        :src="activePublisherBanner.image_url"
        :alt="activePublisherBanner.title"
        />
      </NuxtLink>
    </section>
      <main class="store-container">


      <!-- FEATURED -->
      <section class="featured-section">
        <div class="section-heading">
          <h1>{{ t('featuredTitle') }}</h1>
        </div>

        <div v-if="loading" class="featured-loading">
          {{ t('loading') }}
        </div>

        <template v-else-if="selectedGame">
          <div
            class="featured-stage">
            <!-- PREVIOUS PREVIEW -->
            <button
              v-if="featuredGames.length > 1"
              class="side-preview previous-preview"
              @click="previousFeatured"
              :aria-label="t('previousGame')"
            >
              <img
                :src="featuredGames[previousIndex].header_image_url || featuredGames[previousIndex].cover_image_url"
                :alt="featuredGames[previousIndex].name"
              />
              <span class="preview-arrow">‹</span>
            </button>

            <!-- MAIN FEATURE -->
            <Transition name="featured-fade">
              <div
                :key="selectedGame.id"
                class="featured-card"
                @mouseenter="isFeaturedHovered = true"
                @mouseleave="isFeaturedHovered = false"
              >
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
                    {{ Number(selectedGame.rating_count) > 0 ? t('userReviews') : t('newRelease') }}
                  </span>
                  <span v-if="Number(selectedGame.rating_count) > 0">
                    ({{ formatNumber(selectedGame.rating_count) }} {{ t('reviewsSuffix') }})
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
                    {{ t('gamePreview') }}
                  </div>
                </div>

                <div class="feature-ranking">
                  <span>↗</span>
                  <div>
                    <strong>{{ t('featuredGame') }}</strong>
                    <p>{{ t('discoverStore') }}</p>
                  </div>
                </div>

                <div class="feature-price">
                  <span v-if="selectedGame.is_free" class="free-label home-free-price">
                    {{ t('freeToPlay') }}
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

                  <strong v-else class="home-regular-price">
                    {{ formatRupiah(selectedGame.price) }}
                  </strong>
                </div>
              </div>
              </div>
            </Transition>

            <div class="featured-info-bubble" :class="{ 'is-visible': isFeaturedHovered }">
              <strong class="info-game-title">{{ selectedGame.name }}</strong>
              <div class="info-release">{{ t('releaseDate') }}: {{ featuredReleaseDate }}</div>
              <p class="info-description">
                {{ selectedGame.short_description || selectedGame.description || t('noDescription') }}
              </p>
              <div class="info-reviews">
                <strong>{{ t('userReviews') }}</strong>
                <span v-if="Number(selectedGame.rating_count) > 0">
                  {{ formatRating(selectedGame.rating_average, selectedGame.rating_count) }} · {{ formatNumber(selectedGame.rating_count) }} {{ t('reviews') }}
                </span>
                <span v-else>{{ t('noUserReviews') }}</span>
              </div>
              <div class="info-tags">
                <span v-for="tag in selectedGame.tags || []" :key="tag.id">{{ tag.name }}</span>
                <span v-if='!selectedGame.tags?.length'>{{ t('noTags') }}</span>
              </div>
            </div>

            <!-- NEXT PREVIEW -->
            <button
              v-if="featuredGames.length > 1"
              class="side-preview next-preview"
              @click="nextFeatured"
              :aria-label="t('nextGame')"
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
              :aria-label="`${t('goToGame')} ${game.name}`"
              @click="selectedIndex = index"
            />
          </div>
        </template>

        <div v-else class="empty-featured">
          <h2>{{ t('noFeatured') }}</h2>
          <p>{{ t('publishedAppear') }}</p>
          <NuxtLink to='/games'>{{ t('browseGames') }}</NuxtLink>
        </div>
      </section>

      <!-- DISCOUNTS -->
      <section id="discounts" class="store-section">
        <div class="section-heading">
          <h2>{{ t('discountsTitle') }}</h2>
          <NuxtLink to='/games'>{{ t('exploreStore') }}</NuxtLink>
        </div>

        <div v-if="specialOffers.length" class="home-carousel-block">
  <div class="home-carousel-shell">
    <button type="button" class="home-carousel-arrow" :aria-label="t('previousDiscounts')" @click="discountsIndex = (discountsIndex - 1 + specialOffers.length) % specialOffers.length">‹</button>
    <div class="discounts-layout home-carousel-track">
      <NuxtLink
        v-for="(game, index) in visibleCarouselItems(specialOffers, discountsIndex, 5)"
        :key="game.id"
        :to="`/games/${game.slug}`"
        class="discount-card"
        :class="`discount-card-${index + 1}`"
      >
        <div class="discount-image">
          <img v-if="game.header_image_url || game.cover_image_url" :src="game.header_image_url || game.cover_image_url" :alt="game.name" loading="lazy" />
          <div v-else class="no-image">{{ game.name }}</div>
          <span class="deal-label">{{ index === 2 ? t('todaysDeal') : t('specialDeal') }}</span>
        </div>
        <div class="discount-info">
          <div class="home-price-row discount-price-row">
            <span class="home-discount">-{{ discountPercent(game) }}%</span>
            <div class="home-price-bar">
              <del>{{ formatRupiah(game.price) }}</del>
              <strong>{{ formatRupiah(game.discount_price) }}</strong>
            </div>
          </div>
        </div>
      </NuxtLink>
    </div>
    <button type="button" class="home-carousel-arrow" :aria-label="t('nextDiscounts')" @click="discountsIndex = (discountsIndex + 1) % specialOffers.length">›</button>
  </div>
  <div v-if="specialOffers.length > 5" class="home-carousel-dots">
    <button v-for="(_, dotIndex) in specialOffers" :key="dotIndex" type="button" class="home-carousel-dot" :class="{ active: discountsIndex === dotIndex }" :aria-label="`${t('discountsTitle')} ${dotIndex + 1}`" @click="discountsIndex = dotIndex"></button>
  </div>
</div>        <div v-else class="empty-section">
          {{ t('noDiscounts') }}
        </div>
      </section>

      <!-- RECOMMENDED FRANCHISE -->
      <section v-if="authStore.isAuthenticated" class="store-section">
        <div class="section-heading">
          <h2>{{ t('franchiseTitle') }}</h2>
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
              <p>{{ game.developer || game.publisher || '[GS] Game Store Game' }}</p>
              <strong>
                {{ game.is_free ? t('free') : formatRupiah(hasDiscount(game) ? game.discount_price : game.price) }}
              </strong>
            </div>
          </NuxtLink>
        </div>

        <div v-else class="empty-section">
          {{ t('noRelatedGames') }}
        </div>
      </section>

      <!-- YOUR PERSONAL CALENDAR -->
      <section id="calendar" class="store-section">
  <div class="section-heading calendar-section-heading">
  <div class="calendar-heading-copy">
    <h2>{{ t('calendarTitle') }}</h2>
    <span>{{ t('calendarDescription') }}</span>
  </div>
  <NuxtLink v-if="calendarAllGames.length" to="/games" class="calendar-explore-button">{{ t('exploreMore') }}</NuxtLink>
</div>

  <div v-if="calendarAllGames.length" class="calendar-board">

    <div class="calendar-panel-row">
      <button
        type="button"
        class="calendar-nav-arrow"
        :disabled="calendarPage === 0"
        :aria-label="t('previousDates')"
        @click="calendarPage = 0"
      >‹</button>
      <div class="calendar-panels-scroll">
        <div class="calendar-panels">
        <article
          v-for="panel in calendarVisiblePanels"
          :key="panel.key"
          class="calendar-panel"
          :class="calendarPage === 0 ? 'calendar-panel-released' : 'calendar-panel-upcoming'"
        >
          <div class="calendar-panel-date">
            <strong>{{ formatCalendarPanelDate(panel.date, 'weekday') }} {{ formatCalendarPanelDate(panel.date, 'date') }}</strong>
          </div>

          <div class="calendar-panel-games">
            <NuxtLink
              v-for="game in panel.games.slice(0, 2)"
              :key="game.id"
              :to="`/games/${game.slug}`"
              class="calendar-panel-game"
              :title="game.name"
            >
              <img
                v-if="game.header_image_url || game.cover_image_url"
                :src="game.header_image_url || game.cover_image_url"
                :alt="game.name"
                loading="lazy"
              />
              <span v-else>{{ game.name }}</span>
            </NuxtLink>

            <span v-if="panel.games.length > 2" class="calendar-more">
              +{{ panel.games.length - 2 }} {{ t('more') }}
            </span>

            <span v-if="!panel.games.length" class="calendar-no-games">
              {{ t('noReleases') }}
            </span>
          </div>
        </article>
        </div>
      </div>
      <button
        type="button"
        class="calendar-nav-arrow"
        :disabled="calendarPage === 1"
        :aria-label="t('nextDates')"
        @click="calendarPage = 1"
      >›</button>
    </div>

    <div class="calendar-navigation">

      <div class="calendar-pagination">
        <button
          type="button"
          class="calendar-page-capsule"
          :class="{ 'is-active': calendarPage === 0 }"
          :aria-label="t('recentlyReleasedDates')"
          @click="calendarPage = 0"
        ></button>
        <button
          type="button"
          class="calendar-page-capsule"
          :class="{ 'is-active': calendarPage === 1 }"
          :aria-label="t('upcomingReleaseDates')"
          @click="calendarPage = 1"
        ></button>
      </div></div>
  </div>

  <div v-else class="empty-section">
    {{ t('noReleaseDates') }}
  </div>
</section>

            <!-- STEAM STYLE RECOMMENDATIONS -->

      <section v-if="authStore.isAuthenticated" class="store-section steam-recommendations-section">
        <div class="section-heading">
          <h2>{{ t('recommendedBasedTitle') }}</h2>
          <NuxtLink to="/games" class="recommendation-explore-button">{{ t('customizeExploreTags') }}</NuxtLink>
        </div>

        <div class="recommendation-carousel">
          <button
            v-if="recommendationPool.length > 5"
            class="recommendation-arrow recommendation-arrow-left"
            type="button"
            :aria-label="t('previousRecommendations')"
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
                <span v-if="game.is_free" class="home-free-price">{{ t('freeToPlay') }}</span>
                <div v-else-if="hasDiscount(game)" class="home-price-row">
                  <span class="home-discount">-{{ discountPercent(game) }}%</span>
                  <div class="home-price-bar">
                    <del>{{ formatRupiah(game.price) }}</del>
                    <strong>{{ formatRupiah(game.discount_price) }}</strong>
                  </div>
                </div>
                <strong v-else class="home-regular-price">{{ formatRupiah(game.price) }}</strong>
              </div>
            </NuxtLink>
          </div>

          <button
            v-if="recommendationPool.length > 5"
            class="recommendation-arrow recommendation-arrow-right"
            type="button"
            :aria-label="t('nextRecommendations')"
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
            :aria-label="`${t('showRecommendation')} ${index + 1}`"
            @click="recommendationCarouselIndex = index"
          />
        </div>
      </section>

      <section v-if="authStore.isAuthenticated" class="store-section steam-recommendations-section">
        <div class="section-heading">
          <h2>{{ t('becauseYouPlayed') }} {{ recommendationBaseGame?.name || t('theseGames') }}</h2>
        </div>

        <div v-if="becauseYouPlayedGames.length" class="home-carousel-block">
  <div class="home-carousel-shell">
    <button type="button" class="home-carousel-arrow" :aria-label="t('previousGames')" @click="becausePlayedIndex = (becausePlayedIndex - 1 + becauseYouPlayedGames.length) % becauseYouPlayedGames.length">‹</button>
    <div class="because-played-grid home-carousel-track because-played-track">
      <NuxtLink v-for="game in visibleCarouselItems(becauseYouPlayedGames, becausePlayedIndex, 4)" :key="game.id" :to="`/games/${game.slug}`" class="because-played-card">
        <div class="because-played-image">
          <img v-if="game.header_image_url || game.cover_image_url" :src="game.header_image_url || game.cover_image_url" :alt="game.name" loading="lazy" />
          <div v-else class="no-image">{{ game.name }}</div>
        </div>
        <div class="because-played-tags">
          <span v-for="genre in (game.genres || []).slice(0, 5)" :key="genre.id">{{ genre.name }}</span>
          <span v-if="game.is_free">{{ t('freeToPlay') }}</span>
        </div>
        <div class="because-played-footer">
          <span v-if="game.is_free" class="home-free-price">{{ t('freeToPlay') }}</span>
          <div v-else-if="hasDiscount(game)" class="home-price-row">
            <span class="home-discount">-{{ discountPercent(game) }}%</span>
            <div class="home-price-bar">
              <del>{{ formatRupiah(game.price) }}</del>
              <strong>{{ formatRupiah(game.discount_price) }}</strong>
            </div>
          </div>
          <strong v-else class="home-regular-price">{{ formatRupiah(game.price) }}</strong>
        </div>
      </NuxtLink>
    </div>
    <button type="button" class="home-carousel-arrow" :aria-label="t('nextGames')" @click="becausePlayedIndex = (becausePlayedIndex + 1) % becauseYouPlayedGames.length">›</button>
  </div>
  <div v-if="becauseYouPlayedGames.length > 4" class="home-carousel-dots">
    <button v-for="(_, dotIndex) in becauseYouPlayedGames" :key="dotIndex" type="button" class="home-carousel-dot" :class="{ active: becausePlayedIndex === dotIndex }" :aria-label="`${t('goToGame')} ${dotIndex + 1}`" @click="becausePlayedIndex = dotIndex"></button>
  </div>
</div>        <div v-else class="empty-section">
          {{ t('personalizedRecommendationsEmpty') }}
        </div>
      </section>

      <NuxtLink :to="authStore.isAuthenticated ? '/games' : '/login'" class="discovery-queue-banner">
        <div class="discovery-queue-content">
          <span>{{ t('discoveryQueueTitle') }}</span>
          <p>{{ t('discoveryQueueDescription') }}</p>
        </div>
          <div class="discovery-queue-action">{{ authStore.isAuthenticated ? t('exploreGames') + ' →' : t('discoverySignIn') }}</div>
      </NuxtLink>

      <div class="recommendation-tag-sections">
        <section
          v-for="tagSection in recommendationTagSections"
          :key="tagSection.name"
          class="recommendation-tag-panel"
        >
          <div class="recommendation-tag-heading">
            <h2>{{ tagSection.name }}</h2>
            <p>{{ t('recommendedTagDescription') }}</p>
          </div>

          <div class="recommendation-tag-content">
            <div class="recommendation-tag-grid">
            <NuxtLink
              v-for="game in tagSection.games.slice(0, 4)"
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
                <div v-else class="no-image"></div>
              </div>
              <div class="recommendation-tag-info">
                
                
                <span v-if="game.is_free" class="recommendation-tag-free">{{ t('freeToPlay') }}</span>
                <div v-else-if="hasDiscount(game)" class="recommendation-tag-price-row">
                  <span class="recommendation-tag-discount">-{{ discountPercent(game) }}%</span>
                  <div class="recommendation-tag-price-bar">
                    <del>{{ formatRupiah(game.price) }}</del>
                    <strong>{{ formatRupiah(game.discount_price) }}</strong>
                  </div>
                </div>
                <strong v-else class="recommendation-tag-regular">{{ formatRupiah(game.price) }}</strong>
              </div>
            </NuxtLink>
            </div>
          </div>

          <NuxtLink
            :to="`/games?genre=${tagSection.slug}`"
            class="recommendation-tag-see-more"
          >
            {{ t('seeMore') }}
          </NuxtLink>
        </section>
      </div>
<!-- POPULAR NEW RELEASES -->
      <section class="store-section popular-new-releases-section">
        <div class="steam-section-heading">
          <h2>{{ t('popularNewReleases') }}</h2>
          <NuxtLink to="/games">{{ t('browseAll') }}</NuxtLink>
        </div>

        <div class="catalog-tabs">
          <button
            v-for="tab in catalogTabs"
            :key="tab.id"
            type="button"
            :class="{ active: selectedCatalogTab === tab.id }"
            @click="selectedCatalogTab = tab.id"
          >
            {{ tab.label() }}
          </button>
        </div>

        <div class="catalog-layout">
          <div class="catalog-game-list">
            <NuxtLink
              v-for="game in catalogGames.slice(0, 10)"
              :key="game.id"
              :to="`/games/${game.slug}`"`r`n              class="catalog-game-row"
              :class="{ active: selectedCatalogGame?.id === game.id }"
              @mouseenter="selectCatalogGame(game)"
              @focus="selectCatalogGame(game)"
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
                <span>{{ game.genres?.map(genre => genre.name).join(', ') || t('digitalGame') }}</span>
                <small v-if="game.release_date">{{ t('released') }} {{ formatReleaseDate(game.release_date, 'month') }}</small>
              </div>
              <div class="catalog-row-price">
                <span v-if="game.is_free" class="home-free-price">{{ t('freeToPlay') }}</span>
                <div v-else-if="hasDiscount(game)" class="home-price-row">
                  <span class="home-discount">-{{ discountPercent(game) }}%</span>
                  <div class="home-price-bar">
                    <del>{{ formatRupiah(game.price) }}</del>
                    <strong>{{ formatRupiah(game.discount_price) }}</strong>
                  </div>
                </div>
                <strong v-else class="home-regular-price">{{ formatRupiah(game.price) }}</strong>
              </div>
            </NuxtLink>

            <div v-if="!catalogGames.length" class="empty-section">
              {{ t('noGamesInCategory') }}
            </div>
          </div>

          <aside v-if="selectedCatalogGame" class="catalog-detail-panel">
            <NuxtLink :to="`/games/${selectedCatalogGame.slug}`" class="catalog-detail-link">
              <h3>{{ selectedCatalogGame.name }}</h3>
              <p>{{ t('overallUserReviews') }}</p>
              <strong class="catalog-rating">
              {{ formatRating(selectedCatalogGame.rating_average, selectedCatalogGame.rating_count) }}
                <span v-if="selectedCatalogGame.rating_count">({{ formatNumber(selectedCatalogGame.rating_count) }} {{ t('reviews') }})</span>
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
                {{ selectedCatalogGame.name }} - {{ t('availableOnGameStore') }}
              </p>
              <div class="catalog-detail-bottom">
                <span v-if="selectedCatalogGame.is_free">{{ t('freeToPlay') }}</span>
                <strong v-else>{{ formatRupiah(hasDiscount(selectedCatalogGame) ? selectedCatalogGame.discount_price : selectedCatalogGame.price) }}</strong>
              </div>
            </NuxtLink>
          </aside>
        </div>

        <div class="popular-new-releases-see-more">
          <span>{{ t('seeMoreLabel') }}</span>
          <NuxtLink to="/games?sort=latest">{{ t('popularNewReleases') }}</NuxtLink>
          <span>{{ t('or') }}</span>
          <NuxtLink to="/games">{{ t('allNewReleases') }}</NuxtLink>
        </div>
      </section>

      <!-- BROWSE BY CATEGORY -->
      <section class="store-section browse-category-section">
        <div class="steam-section-heading">
          <h2>{{ t('browseByCategory') }}</h2>
          <NuxtLink to="/games">{{ t('viewAll') }}</NuxtLink>
        </div>
        <div class="home-carousel-block">
  <div class="home-carousel-shell">
    <button type="button" class="home-carousel-arrow" :aria-label="t('previousCategories')" @click="categoryIndex = (categoryIndex - 1 + storeCategories.length) % storeCategories.length">‹</button>
    <div class="category-card-grid home-carousel-track">
      <NuxtLink v-for="category in visibleCarouselItems(storeCategories, categoryIndex, 5)" :key="category.slug" :to="`/games?genre=${category.slug}`" class="store-category-card" :style="{ backgroundImage: category.image ? `linear-gradient(0deg, rgba(5,15,25,.75), rgba(5,15,25,.12)), url('${category.image}')` : '' }">
        <span>{{ category.name }}</span>
      </NuxtLink>
    </div>
    <button type="button" class="home-carousel-arrow" :aria-label="t('nextCategories')" @click="categoryIndex = (categoryIndex + 1) % storeCategories.length">›</button>
  </div>
  <div v-if="storeCategories.length > 5" class="home-carousel-dots">
    <button v-for="(_, dotIndex) in storeCategories" :key="dotIndex" type="button" class="home-carousel-dot" :class="{ active: categoryIndex === dotIndex }" :aria-label="t('goToCategory').replace('{number}', String(dotIndex + 1))" @click="categoryIndex = dotIndex"></button>
  </div>
        </div>
      </section>

      <!-- DEVELOPERS AND PUBLISHERS -->
      <section v-if="authStore.isAuthenticated" class="store-section developer-spotlight-section">
        <div class="steam-section-heading">
          <div>
            <h2>{{ t('developersPublishersTitle') }}</h2>
            <p>{{ t('creatorsFromStore') }}</p>
          </div>
        </div>
        <div class="home-carousel-block">
          <div class="home-carousel-shell">
            <button type="button" class="home-carousel-arrow" :aria-label="t('previousDevelopers')" @click="developerIndex = (developerIndex - 1 + developerSpotlights.length) % developerSpotlights.length">‹</button>
            <div class="developer-spotlight-grid home-carousel-track">
              <article v-for="studio in visibleCarouselItems(developerSpotlights, developerIndex, 5)" :key="studio.name" class="developer-spotlight-card">
  <NuxtLink :to="`/games/${studio.games[0].slug}`" class="developer-game-image">
    <img
      v-if="studio.games[0].header_image_url || studio.games[0].cover_image_url"
      :src="studio.games[0].header_image_url || studio.games[0].cover_image_url"
      :alt="studio.games[0].name"
      loading="lazy"
    />
    <span v-else class="developer-game-placeholder">{{ studio.games[0].name }}</span>
  </NuxtLink>

  <div class="developer-card-info">
    <div class="developer-avatar" aria-hidden="true">
      {{ studio.name.trim().charAt(0).toUpperCase() }}
    </div>

    <strong class="developer-card-name">{{ studio.name }}</strong>

    <button type="button" @click="toggleFollowStudio(studio.name)">
      {{ followedStudios.includes(studio.name) ? t('following') : t('follow') }}
    </button>
  </div>

  <div class="developer-game-price">
  <span v-if="studio.games[0].is_free" class="home-free-price">{{ t('free') }}</span>
  <div v-else-if="hasDiscount(studio.games[0])" class="home-price-row">
    <span class="home-discount">-{{ discountPercent(studio.games[0]) }}%</span>
    <div class="home-price-bar">
      <del>{{ formatRupiah(studio.games[0].price) }}</del>
      <strong>{{ formatRupiah(studio.games[0].discount_price) }}</strong>
    </div>
  </div>
  <strong v-else class="home-regular-price">{{ formatRupiah(studio.games[0].price) }}</strong>
</div>
</article>
            </div>
            <button type="button" class="home-carousel-arrow" :aria-label="t('nextDevelopers')" @click="developerIndex = (developerIndex + 1) % developerSpotlights.length">›</button>
          </div>
          <div v-if="developerSpotlights.length > 5" class="home-carousel-dots">
            <button v-for="(_, dotIndex) in developerSpotlights" :key="dotIndex" type="button" class="home-carousel-dot" :class="{ active: developerIndex === dotIndex }" :aria-label="t('goToDeveloper').replace('{number}', String(dotIndex + 1))" @click="developerIndex = dotIndex"></button>
          </div>
        </div>
      </section>
      <!-- COMMUNITY RECOMMENDS -->
      <section v-if="authStore.isAuthenticated" id="community-reviews" class="store-section community-recommends-section">
        <div class="steam-section-heading">
          <h2>{{ t('communityRecommendsTitle') }}</h2>
          <NuxtLink to="/games?sort=popular">{{ t('exploreMoreGames') }}</NuxtLink>
        </div>

        <div v-if="communityGames.length" class="community-featured-review">
  <div class="community-game-switcher">
    <button type="button" @click="previousCommunityGame" :aria-label="t('previousGame')">‹</button>
<span>{{ t('gameOf').replace('{current}', formatNumber(communityIndex + 1)).replace('{total}', formatNumber(communityGames.length)) }}</span>
    <button type="button" @click="nextCommunityGame" :aria-label="t('nextGame')">›</button>
  </div>

  <div class="community-review-layout">
    <NuxtLink :to="`/games/${communityFeaturedGame.slug}`" class="community-featured-image">
      <img
        v-if="communityFeaturedGame.header_image_url || communityFeaturedGame.cover_image_url"
        :src="communityFeaturedGame.header_image_url || communityFeaturedGame.cover_image_url"
        :alt="communityFeaturedGame.name"
        loading="lazy"
      />
      <span v-else>{{ communityFeaturedGame.name }}</span>
    </NuxtLink>

    <div class="community-review-content">
      <NuxtLink :to="`/games/${communityFeaturedGame.slug}`" class="community-featured-title">
        {{ communityFeaturedGame.name }}
      </NuxtLink>

      <div v-if="communityCurrentReview" class="community-review-panel">
        <div class="community-review-score">{{ t('recommendedRating') }} {{ communityCurrentReview.rating }}/5</div>

        <p>
          {{
            communityReviewExpanded || communityCurrentReview.review_text.length <= 220
              ? communityCurrentReview.review_text
              : `${communityCurrentReview.review_text.slice(0, 220)}…`
          }}
        </p>

        <button
          v-if="communityCurrentReview.review_text.length > 220"
          type="button"
          class="community-read-review"
          @click="communityReviewExpanded = !communityReviewExpanded"
        >
          {{ communityReviewExpanded ? t('showLess') : t('readEntireReview') }}
        </button>

        <div class="community-reviewer">
          <img
            v-if="communityCurrentReview.user.avatar"
            :src="communityCurrentReview.user.avatar"
            :alt="communityCurrentReview.user.display_name || communityCurrentReview.user.name || t('player')"
          />
          <div class="community-reviewer-details">
            <strong>
              {{ communityCurrentReview.user.display_name || communityCurrentReview.user.name || t('player') }}
            </strong>
            <span>{{ formatCommunityReviewDate(communityCurrentReview.created_at) }}</span>
          </div>
        </div>

        <div v-if="communityReviews.length > 1" class="community-review-navigation">
          <button type="button" :aria-label="t('previousReview')" @click="moveCommunityReview(-1)">‹</button>
          <span>{{ communityReviewIndex + 1 }} / {{ communityReviews.length }} {{ t('reviewCount') }}</span>
          <button type="button" :aria-label="t('nextReview')" @click="moveCommunityReview(1)">›</button>
        </div>
      </div>

      <div v-else class="community-review-panel">
        <p v-if="communityReviewsLoading">{{ t('loadingCommunityReviews') }}</p>
        <p v-else>{{ t('noReviewsForGame') }}</p>
      </div>

      <div class="community-featured-price">
        <span v-if="communityFeaturedGame.is_free">{{ t('freeToPlay') }}</span>
        <template v-else-if="hasDiscount(communityFeaturedGame)">
          <del>{{ formatRupiah(communityFeaturedGame.price) }}</del>
          <strong>{{ formatRupiah(communityFeaturedGame.discount_price) }}</strong>
        </template>
        <strong v-else>{{ formatRupiah(communityFeaturedGame.price) }}</strong>
      </div>
    </div>
  </div>
  <div class="community-game-pagination">
    <button
      v-for="(_, index) in communityGames"
      :key="index"
      type="button"
      :class="{ active: index === communityIndex }"
:aria-label="t('goToGameNumber').replace('{number}', formatNumber(index + 1))"
      @click="selectCommunityGame(index)"
    ></button>
  </div>
</div>
<div v-else class="empty-section">{{ t('noCommunityRecommendations') }}</div>
      </section>
      <!-- GAMES UNDER RP 90.000 -->
      <section v-if="budgetGames.length" class="store-section budget-games-section">
  <div class="steam-section-heading">
    <h2>{{ t('under90k') }}</h2>
    <div class="budget-filter-controls">
      <span>{{ t('seeMoreLabel') }}</span>
      <NuxtLink to="/games?max_price=90000">{{ t('under90k') }}</NuxtLink>
      <NuxtLink to="/games?max_price=45000">{{ t('under45k') }}</NuxtLink>
    </div>
  </div>
  <div class="home-carousel-block">
    <div class="home-carousel-shell">
      <button type="button" class="home-carousel-arrow" :aria-label="t('previousBudgetGames')" @click="budgetIndex = (budgetIndex - 1 + budgetGames.length) % budgetGames.length">‹</button>
      <div class="budget-games-row home-carousel-track">
        <NuxtLink v-for="game in visibleCarouselItems(budgetGames, budgetIndex, 5)" :key="game.id" :to="`/games/${game.slug}`" class="budget-game-card">
          <div class="budget-game-image">
            <img v-if="game.header_image_url || game.cover_image_url" :src="game.header_image_url || game.cover_image_url" :alt="game.name" loading="lazy" />
            <span v-else>{{ game.name }}</span>
          </div>
          <div class="budget-game-info">
            
            <div v-if="hasDiscount(game)" class="home-price-row">
              <span class="home-discount">-{{ discountPercent(game) }}%</span>
              <div class="home-price-bar">
                <del>{{ formatRupiah(game.price) }}</del>
                <strong>{{ formatRupiah(game.discount_price) }}</strong>
              </div>
            </div>
            <strong v-else class="home-regular-price">{{ formatRupiah(game.price) }}</strong>
          </div>
        </NuxtLink>
      </div>
      <button type="button" class="home-carousel-arrow" :aria-label="t('nextBudgetGames')" @click="budgetIndex = (budgetIndex + 1) % budgetGames.length">›</button>
    </div>
    <div v-if="budgetGames.length > 5" class="home-carousel-dots">
<button v-for="(_, dotIndex) in budgetGames" :key="dotIndex" type="button" class="home-carousel-dot" :class="{ active: budgetIndex === dotIndex }" :aria-label="t('goToBudgetGame').replace('{number}', formatNumber(dotIndex + 1))" @click="budgetIndex = dotIndex"></button>
    </div>
  </div>
</section><div v-if="errorMessage" class="error-message">
        {{ errorMessage }}
      </div>
    </main>

    <TheFooter />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useAuthStore } from '~/stores/auth'

const authStore = useAuthStore()
const { t } = useLanguage() // Mengatur terjemahan halaman Store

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
  tags?: Array<{ id: number; name: string; slug: string }>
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
interface CommunityReview {
  id: number
  game_id: number
  rating: number
  review_text: string
  created_at: string
  user: {
    id: number
    name?: string
    display_name?: string
    avatar?: string
  }
}

interface CommunityReviewsResponse {
  data: CommunityReview[]
}
interface Slide {
  id: number
  title: string
  image_url: string
  link_url?: string
  order_num: number
  is_active: boolean
}

interface SlideListResponse {
  data: Slide[]
}

const { apiFetch } = useApi()
const { formatRupiah, calcDiscountPercent, locale, formatRating, formatNumber } = useFormat()

const featuredGames = ref<Game[]>([])
const newReleases = ref<Game[]>([])
const popularGames = ref<Game[]>([])
const allGames = ref<Game[]>([])
const publisherBanners = ref<Slide[]>([])
const activePublisherBanner = computed(() =>
  publisherBanners.value.find(slide => slide.is_active) || null
)

const loading = ref(true)
const errorMessage = ref('')
const selectedIndex = ref(0)
const isFeaturedHovered = ref(false)
let featuredTimer: ReturnType<typeof setInterval> | undefined

const startFeaturedTimer = () => {
  if (featuredTimer) clearInterval(featuredTimer)
  featuredTimer = setInterval(() => {
    if (!isFeaturedHovered.value && featuredGames.value.length > 1) {
      nextFeatured()
    }
  }, 5000)
}

const featuredReleaseDate = computed(() => {
  const value = selectedGame.value?.release_date
  if (!value) return 'Belum diumumkan'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return 'Belum diumumkan'
  return new Intl.DateTimeFormat(locale.value, {
    day: 'numeric',
    month: 'long',
    year: 'numeric'
  }).format(date)
})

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

const calendarAllGames = computed(() =>
  allGames.value
    .filter(game => {
      if (!game.release_date) return false
      return !Number.isNaN(new Date(game.release_date).getTime())
    })
    .sort((a, b) =>
      new Date(a.release_date!).getTime() - new Date(b.release_date!).getTime()
    )
)

const calendarPanels = computed(() => {
  const today = new Date()
  today.setHours(0, 0, 0, 0)

  const offsets = [
    ...Array.from({ length: 5 }, (_, index) => index - 5),
    ...Array.from({ length: 5 }, (_, index) => index + 1)
  ]

  return offsets.map(offset => {
    const date = new Date(today)
    date.setDate(today.getDate() + offset)

    const games = calendarAllGames.value.filter(game => {
      const release = new Date(game.release_date!)
      return (
        release.getFullYear() === date.getFullYear() &&
        release.getMonth() === date.getMonth() &&
        release.getDate() === date.getDate()
      )
    })

    return {
      key: `${date.getFullYear()}-${date.getMonth()}-${date.getDate()}`,
      date,
      games,
      isPast: offset < 0
    }
  })
})

const calendarPastPanels = computed(() =>
  calendarPanels.value.filter(panel => panel.isPast)
)

const calendarFuturePanels = computed(() =>
  calendarPanels.value.filter(panel => !panel.isPast)
)

const calendarPage = ref(0)

const calendarVisiblePanels = computed(() =>
  calendarPage.value === 0
    ? calendarPastPanels.value
    : calendarFuturePanels.value
)

const formatCalendarPanelDate = (
  date: Date,
  part: 'weekday' | 'date'
) => {
  return part === 'weekday'
    ? new Intl.DateTimeFormat(locale.value, { weekday: 'short' }).format(date)
    : new Intl.DateTimeFormat(locale.value, {
        day: '2-digit',
        month: '2-digit'
      }).format(date)
}

const recommendationCarouselIndex = ref(0)

const recommendationBaseGame = computed(() =>
  popularGames.value[0] || allGames.value[0] || null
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
  { id: 'new', label: () => t('popularNewReleases') },
  { id: 'top', label: () => t('topSellersTab') },
  { id: 'upcoming', label: () => t('popularUpcoming') },
  { id: 'specials', label: () => t('specialsTab') },
  { id: 'free', label: () => t('trendingFree') }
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
    .sort((a, b) =>
      Number(b.rating_average || 0) - Number(a.rating_average || 0) ||
      Number(b.rating_count || 0) - Number(a.rating_count || 0)
    )
    .slice(0, 8)
)
const under90Games = computed(() =>
  allGames.value
    .filter(game => {
      if (game.is_free) return false
      const price = Number(hasDiscount(game) ? game.discount_price : game.price)
      return price > 0 && price < 90000
    })
    .sort((a, b) =>
      Number(hasDiscount(a) ? a.discount_price : a.price) -
      Number(hasDiscount(b) ? b.discount_price : b.price)
    )
    .slice(0, 8)
)

const under45Games = computed(() =>
  under90Games.value.filter(game =>
    Number(hasDiscount(game) ? game.discount_price : game.price) < 45000
  )
)

const selectedBudgetFilter = ref(90000)
const budgetGames = computed(() =>
  selectedBudgetFilter.value === 45000
    ? under45Games.value
    : under90Games.value
)

const discountsIndex = ref(0)
const becausePlayedIndex = ref(0)
const categoryIndex = ref(0)
const developerIndex = ref(0)
const budgetIndex = ref(0)

const visibleCarouselItems = <T,>(items: T[], index: number, count = 5): T[] => {
  if (!items.length) return []
  return Array.from(
    { length: Math.min(count, items.length) },
    (_, offset) => items[(index + offset) % items.length]
  )
}

const moveCarousel = (current: { value: number }, total: number, direction: number) => {
  if (!total) return
  current.value = (current.value + direction + total) % total
}

const communityIndex = ref(0)

const communityFeaturedGame = computed(() =>
  communityGames.value[communityIndex.value] || communityGames.value[0] || null
)

const communityReviewIndex = ref(0)
const communityReviewExpanded = ref(false)
const communityReviews = ref<CommunityReview[]>([])
const communityReviewsLoading = ref(false)
let communityReviewRequest = 0

// Mengambil review asli berdasarkan game yang sedang dipilih.
const loadCommunityReviews = async () => {
  const game = communityFeaturedGame.value
  if (!game) {
    communityReviews.value = []
    return
  }

  const requestId = ++communityReviewRequest
  communityReviewsLoading.value = true

  try {
    const response = await apiFetch<CommunityReviewsResponse>(
      `/games/${encodeURIComponent(game.slug)}/reviews`
    )

    if (
      requestId === communityReviewRequest &&
      communityFeaturedGame.value?.slug === game.slug
    ) {
      communityReviews.value = response.data || []
      communityReviewIndex.value = 0
      communityReviewExpanded.value = false
    }
  } catch {
    if (requestId === communityReviewRequest) {
      communityReviews.value = []
    }
  } finally {
    if (requestId === communityReviewRequest) {
      communityReviewsLoading.value = false
    }
  }
}

// Memformat tanggal review dari backend.
const formatCommunityReviewDate = (date: string) => {
  const value = new Date(date)
  if (Number.isNaN(value.getTime())) return ''
  return new Intl.DateTimeFormat(locale.value, {
    day: 'numeric',
    month: 'short',
    year: 'numeric'
  }).format(value)
}

const communityCurrentReview = computed(() =>
  communityReviews.value[communityReviewIndex.value] || null
)

const moveCommunityReview = (direction: number) => {
  const total = communityReviews.value.length
  if (!total) return
  communityReviewIndex.value = (communityReviewIndex.value + direction + total) % total
  communityReviewExpanded.value = false
}

// Memilih game melalui kapsul pagination.
const selectCommunityGame = (index: number) => {
  if (index < 0 || index >= communityGames.value.length) return
  communityIndex.value = index
  communityReviewIndex.value = 0
  communityReviewExpanded.value = false
  void loadCommunityReviews()
}

const previousCommunityGame = () => {
  if (!communityGames.value.length) return
  communityIndex.value =
    (communityIndex.value - 1 + communityGames.value.length) % communityGames.value.length
  communityReviewIndex.value = 0
  communityReviewExpanded.value = false
  void loadCommunityReviews()
}

const nextCommunityGame = () => {
  if (!communityGames.value.length) return
  communityIndex.value =
    (communityIndex.value + 1) % communityGames.value.length
  communityReviewIndex.value = 0
  communityReviewExpanded.value = false
  void loadCommunityReviews()
}
const recommendedFranchise = computed(() =>
  franchiseGames.value
)

const formatReleaseDate = (value?: string, part: 'day' | 'month' = 'day') => {
  if (!value) return ''

  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return ''

  return part === 'day'
    ? new Intl.DateTimeFormat(locale.value, { day: '2-digit' }).format(date)
    : new Intl.DateTimeFormat(locale.value, { month: 'short', year: 'numeric' }).format(date)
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
    }),
    apiFetch<SlideListResponse>('/slides')
  ])

  const [featuredResult, latestResult, popularResult, allResult, slidesResult] = results

  publisherBanners.value =
    slidesResult.status === 'fulfilled'
      ? slidesResult.value.data || []
      : []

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

  if (results.slice(0, 4).every(result => result.status === 'rejected')) {
    errorMessage.value =
      'Unable to load store data. Please make sure the backend is running.'
  }

  selectedIndex.value = 0
  loading.value = false
}
onMounted(() => {
  loadHomepage()
  startFeaturedTimer()
})

onUnmounted(() => {
  if (featuredTimer) clearInterval(featuredTimer)
})
</script>

<style scoped>
.steam-home {
  position: relative;
  isolation: isolate;
  min-height: 100vh;
  background-color: var(--manga-paper);
  background-image:
    radial-gradient(circle, rgba(18, 18, 18, 0.24) 1.6px, transparent 1.9px),
    linear-gradient(135deg, #ffffff70, transparent 55%);
  background-size: 12px 12px, 100% 100%;
  color: var(--manga-ink);
  font-family: Arial, Helvetica, sans-serif;
}

.store-container {
  width: min(1200px, calc(100% - 40px));
  margin: 0 auto;
  padding: 24px 0 65px;
}

.publisher-banner-section {
  width: 100%;
  margin: 0;
}

.publisher-banner-link {
  display: block;
  width: 100%;
  height: 460px;
  overflow: hidden;
  background: var(--manga-white);
  line-height: 0;
}

.publisher-banner-link img {
  display: block;
  width: 100%;
  height: 100%;
  object-fit: cover;
  object-position: center;
  transition: filter 0.2s ease;
}

.publisher-banner-link:hover img {
  filter: brightness(1.06);
}
.section-heading {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 15px;
  margin-bottom: 15px;
}

.section-heading h1,
.section-heading h2,
.steam-section-heading h2,
.recommendation-tag-heading h2 {
  color: var(--manga-ink);
  font-family: Impact, "Arial Black", sans-serif;
  font-size: 21px;
  font-weight: 400;
  letter-spacing: .3px;
  text-transform: uppercase;
}

.section-heading a,
.steam-section-heading > a {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-height: 34px;
  padding: 7px 14px;
  border: 2px solid var(--manga-ink);
  border-radius: 0;
  color: var(--manga-white);
  background: var(--manga-crimson);
  box-shadow: 3px 3px 0 var(--manga-ink);
  font-family: "Arial Black", Arial, sans-serif;
  font-size: 11px;
  font-weight: 900;
  text-transform: uppercase;
  text-decoration: none;
  transition: transform .2s ease, background .2s ease, box-shadow .2s ease;
}

.section-heading a:hover,
.steam-section-heading > a:hover {
  color: var(--manga-white);
  background: var(--manga-ink);
  box-shadow: 3px 3px 0 var(--manga-crimson);
  transform: translate(-1px, -1px);
}

.featured-section {
  margin-bottom: 52px;
}

.featured-fade-enter-active,
.featured-fade-leave-active {
  transition:
    transform 0.65s cubic-bezier(0.22, 1, 0.36, 1),
    opacity 0.5s ease;
  will-change: transform, opacity;
}

.featured-fade-enter-from {
  opacity: 0;
  transform: translate3d(90px, 0, 0);
}

.featured-fade-leave-active {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  z-index: 1;
  pointer-events: none;
}

.featured-fade-leave-to {
  opacity: 0;
  transform: translate3d(-90px, 0, 0);
}
.featured-info-bubble {
  position: absolute;
  top: 20px;
  right: max(-310px, calc((1240px - 100vw) / 2));
  left: auto;
  z-index: 5;
  width: 290px;
  padding: 16px;
  background: var(--manga-white);
  color: var(--manga-ink);
  border: 2px solid var(--manga-line);
  border-radius: 5px;
  box-shadow: 0 8px 24px #000b;
  opacity: 0;
  visibility: hidden;
  transform: translateX(14px);
  transition: opacity 0.28s ease, transform 0.28s ease, visibility 0s linear 0.28s;
  pointer-events: none;
}

.featured-info-bubble.is-visible {
  opacity: 1;
  visibility: visible;
  transform: translateX(0);
  transition-delay: 0.22s, 0.22s, 0.22s;
}

.featured-info-bubble::before,
.featured-info-bubble::after {
  content: '';
  position: absolute;
  top: 24px;
  right: 100%;
  border-top: 12px solid transparent;
  border-bottom: 12px solid transparent;
}

.featured-info-bubble::before {
  border-right: 14px solid var(--manga-line);
}

.featured-info-bubble::after {
  top: 26px;
  border-top-width: 10px;
  border-bottom-width: 10px;
  border-right: 12px solid #1b2838;
}
.info-game-title {
  display: block;
  margin-bottom: 7px;
  color: var(--manga-ink);
  font-size: 17px;
}
.info-release {
  margin-bottom: 10px;
  color: #66645f;
  font-size: 11px;
}
.info-description {
  display: -webkit-box;
  overflow: hidden;
  margin: 0 0 12px;
  color: #66645f;
  font-size: 12px;
  line-height: 1.5;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 4;
}
.info-reviews {
  display: flex;
  flex-direction: column;
  gap: 4px;
  margin-bottom: 12px;
  font-size: 11px;
}
.info-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 5px;
}
.info-tags span {
  padding: 4px 7px;
  border-radius: 3px;
  background: var(--manga-white);
  color: var(--manga-crimson);
  font-size: 10px;
}
.featured-stage {
  position: relative;
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  min-height: 460px;
}

.featured-card {
  position: relative;
  grid-area: 1 / 1;
  align-self: stretch;
  z-index: 2;
  display: grid;
  grid-template-columns: minmax(0, 2fr) minmax(300px, 0.9fr);
  min-height: 460px;
  background: linear-gradient(135deg, var(--manga-white), var(--manga-white));
  box-shadow: 0 5px 18px #0008;
}

.featured-cover {
  z-index: 0;
  isolation: isolate;
  position: relative;
  display: block;
  min-width: 0;
  min-height: 460px;
  overflow: visible;
  background: var(--manga-white);
  border: 1px solid var(--manga-ink);
  
  
}

/* Arsiran manga pada sisi kanan dan bawah gambar. */
.featured-cover::after,
.discount-image::after,
.popular-image::after,
.calendar-game-image::after,
.recommendation-feature-image::after,
.release-image::after,
.budget-game-image::after,
.catalog-row-image::after {
  content: "";
  position: absolute;
  top: 4px;
  right: -5px;
  bottom: -5px;
  left: 4px;
  z-index: -1;
  pointer-events: none;
  background: repeating-linear-gradient(
    45deg,
    #121212 0px,
    #121212 2px,
    transparent 2px,
    transparent 4px
  );
}
.featured-cover img {
  display: block;
  width: 100%;
  height: 100%;
  min-height: 460px;
  object-fit: cover;
  clip-path: inset(0);
}

.featured-details {
  display: flex;
  min-width: 0;
  flex-direction: column;
  padding: 19px;
  background: linear-gradient(135deg, var(--manga-white), var(--manga-white));
}

.featured-title {
  overflow: hidden;
  color: var(--manga-ink);
  font-size: 20px;
  font-weight: 700;
  text-decoration: none;
  text-overflow: ellipsis;
}

.featured-title:hover {
  color: var(--manga-crimson);
}

.review-line {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
  margin-top: 7px;
  color: var(--manga-ink);
  font-size: 11px;
}

.review-status {
  color: var(--manga-crimson);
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
  background: var(--manga-white);
}

.media-placeholder {
  display: grid;
  grid-column: 1 / -1;
  grid-row: 1 / -1;
  place-items: center;
  background: var(--manga-white);
  color: #66645f;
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
  color: var(--manga-crimson);
  font-size: 35px;
  font-weight: bold;
}

.feature-ranking strong {
  color: var(--manga-crimson);
  font-size: 13px;
}

.feature-ranking p {
  margin-top: 3px;
  color: var(--manga-ink);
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
  padding: 6px 9px;
  background: var(--manga-crimson);
  color: var(--manga-white);
  border: 1px solid var(--manga-ink);
  font-size: 15px;
  font-weight: 800;
  transform: skewX(-5deg);
  box-shadow: 2px 2px 0 var(--manga-ink);
}

.price-stack {
  display: inline-flex;
  flex-direction: row;
  align-items: center;
  gap: 6px;
  padding: 4px 8px;
  text-align: right;
  background: var(--manga-white);
}

.price-stack strong {
  color: var(--manga-ink);
}

.price-stack strong {
  color: var(--manga-ink);
  font-size: 12px;
}

.old-price {
  color: #66645f;
  font-size: 10px;
  text-decoration: line-through;
}

.free-label {
  color: var(--manga-crimson);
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
  border: 2px solid var(--manga-ink);
  background: var(--manga-white);
  box-shadow: 5px 5px 0 var(--manga-ink);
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
  z-index: 2;
  display: grid;
  place-items: center;
  width: 34px;
  height: 48px;
  padding: 0;
  border: 2px solid var(--manga-ink);
  border-radius: 999px;
  color: var(--manga-white);
  background: var(--manga-crimson);
  box-shadow: 3px 3px 0 var(--manga-ink);
  font-size: 30px;
  font-weight: 900;
  line-height: 1;
  text-shadow: none;
  transition: transform .22s ease, background .2s ease, box-shadow .2s ease;
}

.previous-preview .preview-arrow {
  right: 8px;
}

.previous-preview:hover .preview-arrow {
  transform: translateX(5px) scale(1.08);
}

.next-preview .preview-arrow {
  left: 8px;
}

.next-preview:hover .preview-arrow {
  transform: translateX(-5px) scale(1.08);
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
  border: 0;
  border-radius: 999px;
  background: #d0d0d0;
  cursor: pointer;
  transition: width .2s ease, background .2s ease;
}

.carousel-dots button.selected {
  width: 20px;
  height: 7px;
  background: var(--manga-crimson);
}

.store-section {
  margin-top: 46px;
}

.discounts-layout {
  display: grid;
  grid-template-columns: repeat(5, minmax(0, 1fr));
  flex: 1;
  min-width: 0;
  gap: 12px;
  align-items: start;
  padding: 16px;
  background: linear-gradient(135deg, var(--manga-white), var(--manga-white));
  box-shadow: 0 4px 15px #0005;
}

.discount-card {
  display: block;
  min-width: 0;
  overflow: hidden;
  background: transparent;
  color: var(--manga-ink);
  text-decoration: none;
}

.discount-image {
  z-index: 0;
  isolation: isolate;
  position: relative;
  height: 210px;
  overflow: visible;
  background: var(--manga-white);
  border: 1px solid var(--manga-ink);
  
  
}

.discount-image img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  transition: transform .35s cubic-bezier(.2, .75, .25, 1);
  clip-path: inset(0);
}

.discount-image {
  transition: transform .35s cubic-bezier(.2, .75, .25, 1);
}

.discount-card:hover .discount-image {
  transform: rotate(-0.6deg);
}

.discount-card:hover .discount-image img {
  transform: scale(1.055);
  clip-path: inset(2%);
}



.deal-label {
  position: absolute;
  top: 7px;
  left: 7px;
  padding: 3px 7px;
  border: 1px solid var(--manga-ink);
  background: var(--manga-crimson);
  color: var(--manga-white);
  font-size: 10px;
  font-weight: 800;
  transform: skewX(-5deg);
  box-shadow: 2px 2px 0 var(--manga-ink);
}

.discount-info {
  padding: 0 0 10px 10px;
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
  justify-content: flex-end;
  width: calc(100% + 10px);
  gap: 0;
  margin-top: 0;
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
  background: var(--manga-white);
  color: var(--manga-ink);
  text-decoration: none;
  transition: background 0.2s;
}

.release-row:hover {
  background: var(--manga-white);
}

.release-image {
  z-index: 0;
  isolation: isolate;
  position: relative;
  height: 88px;
  overflow: visible;
  background: var(--manga-white);
  border: 1px solid var(--manga-ink);
  
  
}

.release-image img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  clip-path: inset(0);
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
  color: var(--manga-crimson);
  font-size: 11px;
}

.release-info span {
  display: block;
  margin-top: 5px;
  color: #66645f;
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
  background: var(--manga-white);
  color: var(--manga-ink);
  text-decoration: none;
}

.popular-image {
  z-index: 0;
  isolation: isolate;
  position: relative;
  height: 170px;
  overflow: visible;
  background: var(--manga-white);
  border: 1px solid var(--manga-ink);
  
  
}

.popular-image img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  transition: transform 0.3s;
  clip-path: inset(0);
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
  color: #66645f;
  font-size: 10px;
}

.popular-info strong {
  font-size: 12px;
}

.empty-section,
.empty-featured {
  padding: 30px;
  background: var(--manga-white);
  color: #66645f;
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
  color: var(--manga-crimson);
}

.featured-loading {
  display: grid;
  min-height: 300px;
  place-items: center;
  background: var(--manga-white);
  color: var(--manga-crimson);
}

.no-image {
  display: grid;
  width: 100%;
  height: 100%;
  min-height: 100px;
  place-items: center;
  padding: 16px;
  background: linear-gradient(135deg, var(--manga-white), var(--manga-white));
  color: var(--manga-ink);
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
  background: var(--manga-white);
  color: var(--manga-ink);
  text-decoration: none;
}

.franchise-image {
  height: 150px;
  overflow: hidden;
  background: var(--manga-white);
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

.calendar-game-image {
  z-index: 0;
  isolation: isolate;
  position: relative;
  width: 100%;
  aspect-ratio: 16 / 9;
  overflow: visible;
  background: var(--manga-white);
  border: 1px solid var(--manga-ink);
  
  
}

.calendar-game-image img {
  display: block;
  width: 100%;
  height: 100%;
  object-fit: cover;
  transition: transform 0.25s ease;
  clip-path: inset(0);
}



.calendar-game-image span {
  display: flex;
  width: 100%;
  height: 100%;
  align-items: center;
  justify-content: center;
  padding: 5px;
  color: #66645f;
  font-size: 10px;
  text-align: center;
}

.calendar-info {
  min-width: 0;
}
.franchise-info h3,
.calendar-info h3 {
  color: white;
  font-size: 13px;
}

.franchise-info p,
.calendar-info p {
  color: #66645f;
  font-size: 11px;
}

.franchise-info strong {
  color: var(--manga-ink);
  font-size: 12px;
}

.calendar-section-heading {
  justify-content: space-between;
  align-items: center;
  text-align: left;
  width: 100%;
}

.calendar-heading-copy {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 4px;
}

.calendar-heading-copy h2 {
  margin: 0;
}

.calendar-heading-copy span,
.discovery-queue-content p,
.recommendation-tag-heading p,
.steam-section-heading p {
  position: relative;
  display: inline-block;
  margin: 5px 5px 7px 0;
  padding: 7px 12px;
  border: 1px solid var(--manga-ink);
  color: var(--manga-ink);
  background: var(--manga-white);
  box-shadow: 3px 3px 0 var(--manga-ink);
  font-family: "Arial Black", Arial, sans-serif;
  font-size: 12px;
  font-style: italic;
  font-weight: 400;
  letter-spacing: .3px;
  text-transform: uppercase;
  transform: skewX(-5deg);
}
.calendar-board {
  display: flex;
  flex-direction: column;
  gap: 12px;
  width: 100%;
  min-width: 0;
}

.calendar-group-heading {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 2px;
}

.calendar-group-heading h3 {
  margin: 0;
  color: var(--manga-ink);
  font-size: 14px;
  font-weight: 700;
}

.calendar-group-heading span {
  display: block;
  margin-top: 3px;
  color: #66645f;
  font-size: 11px;
}

.calendar-panels-scroll {
  width: 100%;
  min-width: 0;
}

.calendar-panels {
  display: grid;
  grid-template-columns: repeat(5, minmax(0, 1fr));
  gap: 8px;
  width: 100%;
  min-width: 0;
}

.calendar-panel {
  display: flex;
  flex-direction: column;
  min-width: 0;
  min-height: 250px;
  padding: 14px 12px;
  border: 1px solid rgba(255, 255, 255, 0.09);
  border-radius: 0;
  box-shadow: none;
}

.calendar-panel-released {
  background: linear-gradient(160deg, var(--manga-white), var(--manga-white));
}

.calendar-panel-upcoming {
  background: linear-gradient(160deg, #70456f, #493052);
}

.calendar-panel-date {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 24px;
  margin-bottom: 10px;
  text-align: center;
}

.calendar-panel-date strong {
  color: var(--manga-ink);
  font-size: 13px;
  font-weight: 800;
  line-height: 1.2;
  white-space: nowrap;
}

.calendar-panel-games {
  display: flex;
  flex-direction: column;
  align-items: stretch;
  gap: 6px;
  min-width: 0;
}

.calendar-panel-game {
  display: block;
  width: 100%;
  aspect-ratio: 16 / 9;
  overflow: hidden;
  background: rgba(0, 0, 0, 0.28);
  border-radius: 2px;
  text-decoration: none;
}

.calendar-panel-game img {
  display: block;
  width: 100%;
  height: 100%;
  object-fit: cover;
  transition: transform 0.2s ease;
}

.calendar-game-image {
  transition: transform .4s cubic-bezier(.2, .7, .2, 1);
}

.calendar-game-image:hover {
  transform: translateX(5px);
}

.calendar-game-image:hover img {
  transform: scale(1.035);
  clip-path: inset(1%);
}

.calendar-panel-game:hover img {
  transform: translateX(5px) scale(1.04);
  clip-path: inset(2%);
}

.calendar-panel-game span {
  display: flex;
  width: 100%;
  height: 100%;
  align-items: center;
  justify-content: center;
  padding: 5px;
  color: var(--manga-ink);
  font-size: 10px;
  text-align: center;
}

.calendar-more {
  display: block;
  width: fit-content;
  max-width: 100%;
  padding: 4px 8px;
  overflow: hidden;
  border-radius: 2px;
  background: rgba(0, 0, 0, 0.28);
  color: var(--manga-ink);
  font-size: 10px;
  font-weight: 700;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.calendar-no-games {
  padding: 8px 0;
  color: rgba(255, 255, 255, 0.65);
  font-size: 10px;
}

.calendar-group-heading {
  display: flex;
  justify-content: flex-end;
  margin-bottom: 10px;
}

.section-heading .calendar-explore-button {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-height: 34px;
  padding: 7px 14px;
  border: 2px solid var(--manga-ink);
  border-radius: 0;
  color: var(--manga-white) !important;
  background: var(--manga-crimson);
  box-shadow: 3px 3px 0 var(--manga-ink);
  font-family: "Arial Black", Arial, sans-serif;
  font-size: 11px;
  font-weight: 900;
  text-transform: uppercase;
  text-decoration: none !important;
  transition: transform .2s ease, background .2s ease, box-shadow .2s ease;
}

.section-heading .calendar-explore-button:hover {
  color: var(--manga-white) !important;
  background: var(--manga-ink);
  box-shadow: 3px 3px 0 var(--manga-crimson);
  transform: translate(-1px, -1px);
}

.calendar-panel-row {
  position: relative;
  display: flex;
  align-items: center;
  gap: 0;
  width: 100%;
  min-width: 0;
}

.calendar-panel-row .calendar-panels-scroll {
  flex: 1;
  min-width: 0;
}

.calendar-navigation {
  display: flex;
  align-items: center;
  justify-content: center;
  margin-top: 8px;
}

.calendar-nav-arrow {
  position: absolute;
  top: 50%;
  z-index: 5;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 34px;
  height: 48px;
  padding: 0;
  border: 2px solid var(--manga-ink);
  border-radius: 999px;
  background: var(--manga-crimson);
  color: var(--manga-white);
  box-shadow: 3px 3px 0 var(--manga-ink);
  font-size: 30px;
  font-weight: 900;
  line-height: 1;
  cursor: pointer;
  transform: translateY(-50%);
}

.calendar-panel-row .calendar-nav-arrow:first-child { left: -38px; }
.calendar-panel-row .calendar-nav-arrow:last-child { right: -38px; }

.calendar-nav-arrow:hover:not(:disabled) {
  color: var(--manga-white);
  background: var(--manga-ink);
  box-shadow: 4px 4px 0 var(--manga-crimson);
}

.calendar-nav-arrow:disabled {
  opacity: 0.3;
  cursor: default;
}

.calendar-pagination {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  padding: 0;
  border: 0;
  background: transparent;
}

.calendar-page-capsule {
  width: 13px;
  height: 7px;
  padding: 0;
  border: 0;
  border-radius: 999px;
  background: #d0d0d0;
  cursor: pointer;
  transition: width .2s ease, background .2s ease;
}

.calendar-page-capsule.is-active {
  width: 20px;
  height: 7px;
  background: var(--manga-crimson);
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

  /* Sembunyikan panel informasi pada layar sempit. */
  .featured-info-bubble {
    display: none;
  }

  .steam-home {
    overflow-x: clip;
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
  color: var(--manga-ink);
}

.steam-recommendations-section .section-heading a,
.recommendation-tag-heading > a {
  color: var(--manga-white);
  font-family: "Arial Black", Arial, sans-serif;
  font-size: 11px;
  font-weight: 900;
  text-decoration: none;
}

.recommendation-carousel {
  position: relative;
  display: flex;
  align-items: center;
  gap: 0;
  width: 100%;
  min-width: 0;
}

.recommendation-track {
  display: grid;
  grid-template-columns: repeat(5, minmax(0, 1fr));
  flex: 1;
  width: 100%;
  gap: 10px;
  min-width: 0;
}

.recommendation-feature-card {
  display: block;
  min-width: 0;
  color: var(--manga-ink);
  text-decoration: none;
  background: transparent;
  transition: box-shadow .25s ease;
}

.recommendation-feature-card:hover {
  box-shadow: 4px 4px 0 var(--manga-ink);
}

.because-played-card {
  transition: transform .2s ease;
}

.because-played-card:hover {
  transform: translateY(-3px);
}

.recommendation-tag-card {
  transition: none;
}

.recommendation-feature-image {
  z-index: 0;
  isolation: isolate;
  position: relative;
  width: 100%;
  aspect-ratio: 16 / 9;
  overflow: visible;
  background: var(--manga-white);
  border: 1px solid var(--manga-ink);
  
  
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
  justify-content: flex-end;
  align-items: center;
  min-height: 0;
  padding: 0;
  background: transparent;
  color: #dbe7f1;
  font-size: 12px;
  width: 100%;
  box-sizing: border-box;
}

.home-price-row {
  display: flex;
  align-items: stretch;
  align-self: flex-start;
  width: fit-content;
  max-width: 100%;
  gap: 0;
}

.steam-recommendations-section .recommendation-feature-card,
.steam-recommendations-section .recommendation-feature-price,
.steam-recommendations-section .home-price-row {
  background: transparent !important;
  box-shadow: none !important;
  border: 0 !important;
}

.home-discount {
  display: flex;
  align-items: center;
  padding: 4px 7px;
  background: var(--manga-crimson);
  color: var(--manga-white);
  border: 1px solid var(--manga-ink);
  font-size: 12px;
  font-weight: 800;
  white-space: nowrap;
  border-radius: 0;
  transform: skewX(-4deg);
}

.home-price-bar,
.home-regular-price,
.home-free-price {
  display: inline-flex;
  align-items: center;
  width: fit-content;
  padding: 4px 6px;
  background: var(--manga-white);
  color: var(--manga-ink);
  font-size: 12px;
  font-weight: 600;
  white-space: nowrap;
  border-radius: 0;
}

.home-price-bar {
  gap: 5px;
}

.home-price-bar del,
.recommendation-tag-info del {
  color: #66645f;
  font-size: 10px;
}

.because-played-footer .home-price-row,
.because-played-footer .home-regular-price,
.because-played-footer .home-free-price {
  align-self: flex-end;
}

.recommendation-arrow {
  position: absolute;
  top: 50%;
  z-index: 5;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 34px;
  height: 48px;
  padding: 0;
  border: 2px solid var(--manga-ink);
  border-radius: 999px;
  background: var(--manga-crimson);
  color: var(--manga-white);
  box-shadow: 3px 3px 0 var(--manga-ink);
  font-size: 30px;
  font-weight: 900;
  line-height: 1;
  cursor: pointer;
  transform: translateY(-50%);
}

.recommendation-arrow-left { left: -38px; }
.recommendation-arrow-right { right: -38px; }

.recommendation-arrow:hover {
  color: var(--manga-white);
  background: var(--manga-ink);
  box-shadow: 4px 4px 0 var(--manga-crimson);
}

.recommendation-dots {
  display: flex;
  justify-content: center;
  gap: 6px;
  margin-top: 13px;
}

.recommendation-dots button {
  width: 13px;
  height: 7px;
  padding: 0;
  border: 0;
  border-radius: 999px;
  background: #d0d0d0;
  cursor: pointer;
  transition: width .2s ease, background .2s ease;
}

.recommendation-dots button.active {
  width: 20px;
  height: 7px;
  background: var(--manga-crimson);
}

.because-played-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  flex: 1;
  min-width: 0;
  gap: 12px;
}

.because-played-card {
  min-width: 0;
  color: var(--manga-ink);
  background: transparent;
  text-decoration: none;
  transition: transform .2s ease;
}

.because-played-image {
  width: 100%;
  aspect-ratio: 16 / 9;
  overflow: hidden;
  background: var(--manga-white);
}

.because-played-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 5px;
  min-height: 55px;
  align-content: flex-start;
  padding: 8px;
  border: 1px solid var(--manga-ink);
  border-top: 0;
  background: var(--manga-paper);
}

.because-played-tags span {
  padding: 4px 7px;
  border: 1px solid var(--manga-ink);
  color: var(--manga-ink);
  background: var(--manga-white);
  box-shadow: 2px 2px 0 var(--manga-ink);
  font-size: 10px;
  font-weight: 700;
}

.because-played-footer {
  display: flex;
  flex-direction: column;
  flex-wrap: nowrap;
  align-items: flex-end;
  justify-content: flex-start;
  gap: 0;
  padding: 0 0 10px 0;
  background: transparent;
  font-size: 11px;

  padding-top: 0;

  margin-top: 0;

  box-sizing: border-box;

  width: 100%;
}

.because-played-footer h3 {
  width: 100%;
  overflow: hidden;
  color: var(--manga-ink);
  font-size: 13px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.discovery-queue-banner {
  position: relative;
  isolation: isolate;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 20px;
  min-height: 130px;
  margin: 42px 0;
  padding: 28px 40px;
  border: 2px solid var(--manga-ink);
  color: var(--manga-ink);
  text-decoration: none;
  background:
    radial-gradient(#12121218 0.8px, transparent 0.8px),
    var(--manga-paper);
  background-size: 6px 6px;
  box-shadow: 6px 6px 0 var(--manga-ink);
  transition: transform .2s ease, box-shadow .2s ease;
}

.discovery-queue-banner:hover {
  transform: translate(-2px, -2px);
  box-shadow: 8px 8px 0 var(--manga-ink);
}

.discovery-queue-content span {
  display: block;
  margin-bottom: 7px;
  color: var(--manga-ink);
  font-family: Impact, "Arial Black", sans-serif;
  font-size: 21px;
  font-weight: 400;
  text-transform: uppercase;
  letter-spacing: .3px;
}



.discovery-queue-action {
  flex-shrink: 0;
  padding: 10px 16px;
  border: 2px solid var(--manga-ink);
  background: var(--manga-crimson);
  color: var(--manga-white);
  box-shadow: 3px 3px 0 var(--manga-ink);
  font-family: "Arial Black", Arial, sans-serif;
  font-size: 12px;
  font-weight: 900;
  text-transform: uppercase;
}

.recommendation-tag-sections {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 18px;
  margin-top: 20px;
}

.recommendation-tag-panel {
  display: flex;
  min-width: 0;
  flex-direction: column;
  align-items: stretch;
  gap: 10px;
}

.recommendation-tag-content {
  box-sizing: border-box;
  display: flex;
  width: 100%;
  min-width: 0;
  flex-direction: column;
  gap: 12px;
  padding: 12px;
  overflow: hidden;
  background: var(--manga-white);
}

.recommendation-tag-heading {
  width: 100%;
  flex-shrink: 0;
}

.recommendation-tag-heading h2 {
  color: var(--manga-ink);
}



.recommendation-tag-grid {
  display: grid;
  flex: 1;
  min-height: 0;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  grid-template-rows: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.recommendation-tag-card {
  display: flex;
  min-width: 0;
  min-height: 0;
  flex-direction: column;
  overflow: hidden;
  color: var(--manga-ink);
  background: transparent;
  text-decoration: none;
  transition: background .2s ease;
}

.recommendation-tag-card:hover .recommendation-tag-image {
  box-shadow: 5px 5px 0 var(--manga-ink);
}

.recommendation-tag-image {
  width: 100%;
  aspect-ratio: 16 / 9;
  flex-shrink: 0;
  overflow: hidden;
  background: var(--manga-white);
  box-shadow: 0 0 0 transparent;
  transition: box-shadow .3s ease;
  margin-bottom: 0;
}

.recommendation-tag-image img {
  display: block;
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.recommendation-tag-info {
  display: flex;
  min-width: 0;
  flex: 1;
  flex-direction: column;
  justify-content: flex-start;
  gap: 0;
  padding: 0 0 8px 0;

  align-items: flex-end;

  padding-top: 0;

  margin-top: 0;

  box-sizing: border-box;

  width: 100%;
}

.recommendation-tag-info h3 {
  overflow: hidden;
  color: var(--manga-ink);
  font-size: 13px;
  font-weight: 600;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.recommendation-tag-info p {
  overflow: hidden;
  color: #66645f;
  font-size: 11px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.recommendation-tag-price-row {
  display: flex;
  align-self: flex-end;
  align-items: stretch;
  width: fit-content;
  max-width: 100%;
  gap: 0;

  margin-right: 0;
}

.recommendation-tag-discount {
  display: flex;
  align-items: center;
  padding: 4px 7px;
  background: var(--manga-crimson);
  color: var(--manga-white);
  border: 1px solid var(--manga-ink);
  font-size: 12px;
  font-weight: 800;
  white-space: nowrap;
  border-radius: 0;
  transform: skewX(-4deg);
}

.recommendation-tag-price-bar {
  display: flex;
  align-items: center;
  gap: 5px;
  width: fit-content;
  max-width: 100%;
  padding: 4px 6px;
  background: var(--manga-white);
  white-space: nowrap;
  border-radius: 0;
}

.recommendation-tag-price-bar del {
  color: #66645f;
  font-size: 10px;
}

.recommendation-tag-price-bar strong {
  display: inline-flex;
  align-items: center;
  padding: 0;
  background: transparent;
  color: var(--manga-ink);
  font-size: 12px;
  font-weight: 600;
  white-space: nowrap;
}

.recommendation-tag-regular,
.recommendation-tag-free {
  display: inline-flex;
  align-self: flex-end;
  align-items: center;
  width: fit-content;
  padding: 4px 6px;
  background: var(--manga-white);
  color: var(--manga-ink);
  font-size: 12px;
  font-weight: 600;
  white-space: nowrap;
  border-radius: 0;
}

.recommendation-tag-see-more {
  display: flex;
  min-height: 28px;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  padding: 0 18px;
  align-self: flex-end;
  border: 2px solid var(--manga-ink);
  border-radius: 0;
  color: var(--manga-white);
  background: var(--manga-crimson);
  box-shadow: 3px 3px 0 var(--manga-ink);
  font-family: "Arial Black", Arial, sans-serif;
  font-size: 11px;
  font-weight: 700;
  text-transform: uppercase;
  text-decoration: none;
  transition: transform .2s ease, background .2s ease, box-shadow .2s ease;
}

.recommendation-tag-see-more:hover {
  color: var(--manga-white);
  background: var(--manga-ink);
  box-shadow: 3px 3px 0 var(--manga-crimson);
  transform: translate(-1px, -1px);
}

@media (max-width: 600px) {
  .recommendation-tag-sections {
    grid-template-columns: 1fr;
  }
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


  .because-played-grid {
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
  color: var(--manga-ink);
}

.steam-section-heading > a {
  color: var(--manga-white);
  font-size: 11px;
  font-weight: 900;
  text-decoration: none;
}
.catalog-tabs {
  display: flex;
  flex-wrap: wrap;
  gap: 3px;
  margin-bottom: 12px;
  background: var(--manga-white);
}
.catalog-tabs button {
  padding: 11px 15px;
  border: 0;
  color: #66645f;
  background: transparent;
  font-size: 13px;
  cursor: pointer;
}
.catalog-tabs button.active,
.catalog-tabs button:hover {
  color: var(--manga-ink);
  background: var(--manga-white);
}
.popular-new-releases-see-more {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 12px;
  margin-top: 16px;
  padding: 0;
  border: 0;
  color: var(--manga-ink);
  background: transparent;
  font-family: "Arial Black", Arial, sans-serif;
  font-size: 11px;
  text-transform: uppercase;
}
.popular-new-releases-see-more a {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-height: 34px;
  padding: 7px 14px;
  border: 2px solid var(--manga-ink);
  border-radius: 0;
  color: var(--manga-white);
  background: var(--manga-crimson);
  box-shadow: 3px 3px 0 var(--manga-ink);
  font-family: "Arial Black", Arial, sans-serif;
  font-size: 11px;
  font-weight: 900;
  text-transform: uppercase;
  text-decoration: none;
  transition: transform .2s ease, background .2s ease, box-shadow .2s ease;
}

.popular-new-releases-see-more a:hover {
  color: var(--manga-white);
  background: var(--manga-ink);
  box-shadow: 3px 3px 0 var(--manga-crimson);
  transform: translate(-1px, -1px);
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
  color: var(--manga-ink);
  background: var(--manga-white);
  text-align: left;
  cursor: pointer;
}
.catalog-game-row:hover,
.catalog-game-row.active {
  border-color: var(--manga-crimson);
  background: var(--manga-white);
}

.catalog-game-row:hover {
  box-shadow: 4px 4px 0 var(--manga-ink);
}
.catalog-row-image {
  z-index: 0;
  isolation: isolate;
  position: relative;
  height: 66px;
  overflow: visible;
  background: var(--manga-white);
  border: 1px solid var(--manga-ink);
  
  
}
.catalog-row-image img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  clip-path: inset(0);
  transition: transform .3s cubic-bezier(.2, .75, .25, 1);
}

.catalog-row-image {
  transition: transform .3s cubic-bezier(.2, .75, .25, 1);
}

.catalog-game-row:hover .catalog-row-image {
  transform: translateX(3px) rotate(-0.5deg);
}

.catalog-game-row:hover .catalog-row-image img {
  transform: scale(1.06);
  clip-path: inset(2%);
}
.catalog-row-info {
  display: flex;
  min-width: 0;
  flex-direction: column;
  gap: 5px;
}
.catalog-row-info strong {
  overflow: hidden;
  color: var(--manga-ink);
  font-size: 14px;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.catalog-row-info span,
.catalog-row-info small {
  overflow: hidden;
  color: #66645f;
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
  color: #66645f;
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
  background: var(--manga-white);
}
.catalog-detail-link {
  color: inherit;
  text-decoration: none;
}
.catalog-detail-link h3 {
  margin-bottom: 8px;
  color: var(--manga-ink);
  font-size: 17px;
}
.catalog-detail-link > p {
  margin: 6px 0;
  color: #66645f;
  font-size: 11px;
}
.catalog-rating {
  color: var(--manga-crimson);
  font-size: 12px;
}
.catalog-rating span {
  color: #66645f;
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
  color: #66645f;
  background: var(--manga-white);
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
  color: var(--manga-ink);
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
  color: var(--manga-ink);
  background-color: var(--manga-white);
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
  overflow: hidden;
  background: transparent;
}

.developer-game-image {
  display: block;
  box-sizing: border-box;
  width: 100%;
  aspect-ratio: 16 / 9;
  overflow: hidden;
  background: var(--manga-white);
  box-shadow: 0 0 0 transparent;
  transition: box-shadow .3s ease;
}

.developer-game-image img {
  display: block;
  width: 100%;
  height: 100%;
  object-fit: cover;
  transition: transform 0.25s ease;
}

.developer-game-image:hover {
  box-shadow: 5px 5px 0 var(--manga-ink);
}

.developer-game-image:hover img {
  transform: translateX(6px) scale(1.04);
}

.developer-game-placeholder {
  display: flex;
  width: 100%;
  height: 100%;
  align-items: center;
  justify-content: center;
  padding: 12px;
  color: var(--manga-ink);
  text-align: center;
}

/* Harga developer mengikuti tata letak Recommended Based on the Games You Play */
.developer-game-price {
  display: flex;
  width: 100%;
  align-items: center;
  justify-content: flex-end;
  margin-left: auto;
  padding: 0;
  background: transparent;
}

.developer-game-price .home-price-row,
.developer-game-price .home-regular-price,
.developer-game-price .home-free-price {
  align-self: flex-end;
  margin-left: auto;
  margin-right: 0;
}

.developer-game-price .home-price-bar,
.developer-game-price .home-regular-price,
.developer-game-price .home-free-price {
  width: fit-content;
  min-height: 0;
  padding: 4px 6px;
}

.developer-game-price del {
  color: #66645f;
  font-size: 10px;
}

.developer-game-price strong {
  color: var(--manga-ink);
  font-size: 12px;
  font-weight: 600;
}

.developer-card-info {
  position: relative;
  display: grid;
  box-sizing: border-box;
  width: 100%;
  min-height: 94px;
  grid-template-columns: minmax(0, 1fr) 42px 130px minmax(0, 1fr);
  grid-template-rows: 42px 30px;
  column-gap: 9px;
  row-gap: 5px;
  align-items: center;
  justify-items: start;
  padding: 9px;
  background: var(--manga-white);
  color: var(--manga-ink);
}

.developer-avatar {
  display: flex;
  grid-column: 2;
  grid-row: 1;
  width: 42px;
  height: 42px;
  align-items: center;
  justify-content: center;
  background: var(--manga-white);
  color: var(--manga-ink);
  font-size: 19px;
  font-weight: 700;
  text-transform: uppercase;
}

.developer-card-name {
  grid-column: 3;
  grid-row: 1;
  overflow: hidden;
  color: var(--manga-ink);
  font-size: 12px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.developer-card-info button {
  grid-column: 3;
  grid-row: 2;
  justify-self: end;
  margin-right: 0;
  padding: 5px 12px;
  border: 1px solid var(--manga-line);
  border-radius: 2px;
  background: var(--manga-white);
  color: var(--manga-ink);
  font-size: 10px;
  font-weight: 600;
  cursor: pointer;
  white-space: nowrap;
}

.developer-card-info button:hover {
  background: var(--manga-white);
}
.community-feature {
  display: grid;
  grid-template-columns: 32px minmax(0, 1.5fr) minmax(250px, 1fr) 32px;
  gap: 10px;
  align-items: stretch;
  background: var(--manga-white);
}
.community-arrow {
  border: 0;
  color: var(--manga-ink);
  background: transparent;
  font-size: 38px;
  cursor: pointer;
}
.community-arrow:hover {
  color: var(--manga-ink);
  background: var(--manga-white);
}
.community-feature-image {
  display: block;
  min-height: 280px;
  overflow: hidden;
  background: var(--manga-white);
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
  color: var(--manga-ink);
}
.community-eyebrow {
  color: var(--manga-crimson);
  font-size: 10px;
  font-weight: 700;
  letter-spacing: .1em;
}
.community-feature-info h3 {
  color: var(--manga-ink);
  font-size: 19px;
}
.community-feature-info p {
  display: -webkit-box;
  overflow: hidden;
  color: #66645f;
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
  color: var(--manga-crimson);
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

.steam-recommendations-section .recommendation-feature-price .home-price-row,
.steam-recommendations-section .recommendation-feature-price .home-free-price {
  align-self: flex-end;
  margin-left: auto;
  margin-right: 0;
}

.steam-recommendations-section .recommendation-feature-price .home-price-bar {
  background: var(--manga-white) !important;
}

.discount-price-row .home-price-bar {
  background: var(--manga-white);
  padding: 4px 6px;
}

.discount-price-row .home-price-bar strong {
  color: var(--manga-ink);
}

/* Discounts: harga rata kanan tepat mengikuti tepi gambar */
.discount-info .discount-price-row {
  width: calc(100% + 10px);
  margin-top: 0;
  margin-right: 0;
  justify-content: flex-end;
}
.budget-games-section {
  margin-top: 34px;
}

.budget-games-row {
  display: grid;
  grid-template-columns: repeat(5, minmax(0, 1fr));
  flex: 1;
  min-width: 0;
  gap: 14px;
}



.budget-game-card:hover {
  transform: translateY(-3px);
  background: var(--manga-white);
}

.budget-game-image {
  z-index: 0;
  isolation: isolate;
  position: relative;
  width: 100%;
  aspect-ratio: 16 / 9;
  overflow: visible;
  background: var(--manga-white);
  border: 1px solid var(--manga-ink);
  
  
}

.budget-game-image img {
  display: block;
  width: 100%;
  height: 100%;
  object-fit: cover;
  clip-path: inset(0);
}

.budget-game-image {
  transition: transform .35s cubic-bezier(.2, .75, .25, 1);
}

.budget-game-card:hover .budget-game-image {
  transform: translateX(3px) rotate(-0.5deg);
}

.budget-game-card:hover .budget-game-image img {
  transform: scale(1.055);
  clip-path: inset(1%);
  box-shadow: 4px 4px 0 var(--manga-ink);
}

.budget-game-info {
  display: flex;
  min-height: 76px;
  flex-direction: column;
  align-items: flex-start;
  justify-content: space-between;
  gap: 10px;
  padding: 10px 0 10px 10px;
}

.budget-game-info > strong:first-child {
  display: -webkit-box;
  overflow: hidden;
  width: 100%;
  color: var(--manga-ink);
  font-size: 12px;
  line-height: 1.4;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
  line-clamp: 2;
}

.budget-game-info .home-price-row {
  align-self: flex-end;
  margin-left: auto;
}

.budget-game-info .home-price-bar {
  background: transparent;
  padding: 0;
}

.budget-game-info .home-price-bar strong {
  color: var(--manga-ink);
}

.budget-game-info .home-regular-price {
  align-self: flex-end;
  width: auto;
  padding: 0;
  color: var(--manga-ink);
  background: transparent;
  font-size: 12px;
}
.budget-games-section .budget-game-card {
  position: relative;
}

.budget-games-section .budget-game-info {
  display: flex;
  min-height: 0;
  align-items: flex-end;
  justify-content: flex-start;
  padding: 0;
  background: transparent;
}

.budget-games-section .budget-game-info .home-price-row {
  position: static;
  display: flex;
  align-items: center;
  justify-content: flex-end;
  align-self: flex-end;
  margin: 0;
  padding: 0;
  gap: 5px;
}

.budget-games-section .budget-game-info .home-price-bar,
.budget-games-section .budget-game-info .home-regular-price {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: fit-content;
  min-height: 0;
  margin: 0;
  padding: 4px 6px !important;
  background: var(--manga-white) !important;
  border: 0;
  border-radius: 0;
  box-shadow: none;
}

.budget-games-section .budget-game-info .home-regular-price {
  position: static;
  color: var(--manga-ink);
  font-size: 12px;
}

@media (max-width: 900px) {
  .budget-games-row {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }
}

@media (max-width: 650px) {
  .budget-games-row {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

/* HOMEPAGE CAROUSEL CONTROLS */
.home-carousel-block {
  width: 100%;
  min-width: 0;
}

.home-carousel-shell {
  position: relative;
  display: flex;
  align-items: stretch;
  gap: 0;
  width: 100%;
  min-width: 0;
}

.home-carousel-track {
  flex: 1 1 100%;
  width: 100%;
  min-width: 0;
}

.home-carousel-arrow {
  position: absolute;
  top: 50%;
  z-index: 5;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 34px;
  height: 48px;
  min-height: 48px;
  padding: 0;
  border: 2px solid var(--manga-ink);
  border-radius: 999px;
  color: var(--manga-white);
  background: var(--manga-crimson);
  box-shadow: 3px 3px 0 var(--manga-ink);
  font-size: 30px;
  font-weight: 900;
  line-height: 1;
  cursor: pointer;
  transform: translateY(-50%);
  transition: background .2s ease, box-shadow .2s ease;
}

.home-carousel-arrow:first-child { left: -38px; }
.home-carousel-arrow:last-child { right: -38px; }

.home-carousel-arrow:hover {
  color: var(--manga-white);
  background: var(--manga-ink);
  box-shadow: 4px 4px 0 var(--manga-crimson);
}

.home-carousel-dots {
  display: flex;
  justify-content: center;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
  margin-top: 13px;
}

.home-carousel-dot {
  width: 13px;
  height: 7px;
  padding: 0;
  border: 0;
  border-radius: 999px;
  background: #d0d0d0;
  cursor: pointer;
  transition: width .2s ease, background .2s ease;
}

.home-carousel-dot:hover {
  background: var(--manga-crimson);
}

.home-carousel-dot.active {
  width: 20px;
  height: 7px;
  background: var(--manga-crimson);
}

.home-carousel-navigation {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  margin-bottom: 10px;
}


.calendar-list {
  min-width: 0;
}

.category-card-grid,
.developer-spotlight-grid {
  flex: 1;
  min-width: 0;
}

.discounts-layout .discount-image,
.discounts-layout .discount-card-3 .discount-image {
  height: 175px;
}

.community-cards-grid {
  display: grid;
  grid-template-columns: repeat(5, minmax(0, 1fr));
  flex: 1;
  min-width: 0;
  gap: 12px;
}

.community-featured-review {
  position: relative;
  width: 100%;
  padding: 12px;
  background: var(--manga-white);
  box-sizing: border-box;
}

.community-game-switcher {
  position: absolute;
  top: calc(50% - 16px);
  left: -38px;
  z-index: 10;
  display: flex;
  width: calc(100% + 76px);
  height: 48px;
  align-items: center;
  justify-content: space-between;
  transform: translateY(-50%);
  pointer-events: none;
}

.community-game-switcher span {
  display: none;
}

.community-game-switcher button {
  display: flex;
  width: 34px;
  height: 48px;
  align-items: center;
  justify-content: center;
  padding: 0;
  border: 2px solid var(--manga-ink);
  border-radius: 999px;
  background: var(--manga-crimson);
  color: var(--manga-white);
  box-shadow: 3px 3px 0 var(--manga-ink);
  font-family: Arial, sans-serif;
  font-size: 30px;
  font-weight: 900;
  line-height: 1;
  cursor: pointer;
  pointer-events: auto;
}

.community-game-switcher button:hover {
  background: var(--manga-ink);
  color: var(--manga-white);
  box-shadow: 4px 4px 0 var(--manga-crimson);
}

.community-review-navigation button {
  border: 0;
  background: transparent;
  color: var(--manga-ink);
  cursor: pointer;
  font-size: 15px;
}

.community-review-navigation button:hover {
  color: var(--manga-ink);
}

.community-game-pagination {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 5px;
  margin-top: 12px;
}

.community-game-pagination button {
  width: 13px;
  height: 7px;
  padding: 0;
  border: 0;
  border-radius: 999px;
  background: #d0d0d0;
  cursor: pointer;
  transition: width .2s ease, background .2s ease;
}

.community-game-pagination button.active {
  width: 20px;
  height: 7px;
  background: var(--manga-crimson);
}
.community-review-layout {
  display: grid;
  grid-template-columns: minmax(260px, 42%) minmax(0, 1fr);
  gap: 16px;
  align-items: stretch;
}

.community-featured-image {
  display: flex;
  min-height: 300px;
  overflow: hidden;
  align-items: center;
  justify-content: center;
  background: var(--manga-white);
  color: var(--manga-ink);
  text-decoration: none;
}

.community-featured-image img {
  display: block;
  width: 100%;
  height: 100%;
  min-height: 300px;
  object-fit: cover;
}

.community-review-content {
  display: flex;
  min-width: 0;
  flex-direction: column;
  gap: 10px;
}

.community-featured-title {
  color: var(--manga-ink);
  font-size: 18px;
  font-weight: 600;
  text-decoration: none;
}

.community-featured-title:hover {
  color: var(--manga-crimson);
}

.community-review-panel {
  display: flex;
  flex: 1;
  flex-direction: column;
  padding: 14px;
  background: var(--manga-white);
  color: var(--manga-ink);
}

.community-review-score {
  margin-bottom: 9px;
  color: var(--manga-crimson);
  font-size: 11px;
  font-weight: 600;
  text-transform: uppercase;
}

.community-review-panel p {
  margin: 0;
  color: var(--manga-ink);
  font-size: 13px;
  line-height: 1.6;
}

.community-read-review {
  align-self: flex-start;
  margin-top: 8px;
  padding: 0;
  border: 0;
  background: transparent;
  color: var(--manga-crimson);
  cursor: pointer;
  font-size: 12px;
}

.community-read-review:hover {
  color: var(--manga-ink);
}

.community-reviewer {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-top: auto;
  padding-top: 16px;
}

.community-reviewer > img {
  width: 42px;
  height: 42px;
  flex: 0 0 42px;
  border-radius: 2px;
  object-fit: cover;
}

.community-reviewer-details {
  display: flex;
  min-width: 105px;
  flex-direction: column;
  gap: 4px;
}

.community-reviewer-details strong {
  color: var(--manga-ink);
  font-size: 12px;
}

.community-reviewer-details span,
.community-review-helpful {
  color: #66645f;
  font-size: 10px;
}

.community-review-helpful {
  margin-left: auto;
  text-align: right;
}

.community-review-navigation {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 14px;
  margin-top: 14px;
  padding-top: 10px;
  border-top: 1px solid #263747;
  color: #66645f;
  font-size: 11px;
}

.community-review-navigation button {
  display: flex;
  width: 28px;
  height: 28px;
  align-items: center;
  justify-content: center;
  padding: 0;
  border: 0;
  border-radius: 50%;
  background: var(--manga-white);
  color: var(--manga-ink);
  font-size: 16px;
  cursor: pointer;
}

.community-review-navigation button:hover {
  background: var(--manga-white);
  color: var(--manga-ink);
}

.community-featured-price {
  display: inline-flex;
  align-self: flex-end;
  align-items: center;
  gap: 6px;
  width: fit-content;
  margin-top: 2px;
  padding: 5px 8px;
  background: var(--manga-white);
  color: var(--manga-ink);
  font-size: 12px;
  font-weight: 600;
  white-space: nowrap;
}

.community-featured-price del {
  color: #66645f;
  font-size: 10px;
}

.community-featured-price strong {
  color: var(--manga-ink);
  font-weight: 600;
}

@media (max-width: 760px) {
  .community-game-pagination {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 5px;
  margin-top: 12px;
}

.community-game-pagination button {
  width: 13px;
  height: 7px;
  padding: 0;
  border: 0;
  border-radius: 999px;
  background: #d0d0d0;
  cursor: pointer;
  transition: width .2s ease, background .2s ease;
}

.community-game-pagination button.active {
  width: 20px;
  height: 7px;
  background: var(--manga-crimson);
}
.community-review-layout {
    grid-template-columns: 1fr;
  }

  .community-featured-image,
  .community-featured-image img {
    min-height: 190px;
    max-height: 260px;
  }

  .community-review-helpful {
    max-width: 110px;
  }
}
.budget-filter-controls {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  flex-wrap: wrap;
  gap: 8px;
}

.budget-filter-controls > span {
  color: var(--manga-ink);
  font-family: "Arial Black", Arial, sans-serif;
  font-size: 13px;
}

.budget-filter-controls a {
  display: inline-flex;
  flex: 0 0 auto;
  align-items: center;
  justify-content: center;
  width: fit-content;
  min-width: 0;
  min-height: 34px;
  padding: 6px 12px;
  border: 2px solid var(--manga-ink);
  border-radius: 0;
  color: var(--manga-white);
  background: var(--manga-crimson);
  box-shadow: 3px 3px 0 var(--manga-ink);
  font-family: "Arial Black", Arial, sans-serif;
  font-size: 11px;
  font-weight: 900;
  line-height: 1.2;
  text-transform: uppercase;
  white-space: nowrap;
  text-decoration: none;
  transition: transform .2s ease, background .2s ease, box-shadow .2s ease;
}

.budget-filter-controls a:hover {
  border-color: var(--manga-ink);
  color: var(--manga-white);
  background: var(--manga-ink);
  box-shadow: 3px 3px 0 var(--manga-crimson);
  transform: translate(-1px, -1px);
}

@media (max-width: 1100px) {
  .discounts-layout,
  .category-card-grid,
  .developer-spotlight-grid,
  .community-cards-grid,
  .budget-games-row {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }
}

@media (max-width: 750px) {
  .discounts-layout,
  .category-card-grid,
  .developer-spotlight-grid,
  .community-cards-grid,
  .budget-games-row {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .because-played-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .home-carousel-shell {
    gap: 5px;
  }


  .budget-filter-controls {
    justify-content: flex-start;
  }
}

@media (max-width: 450px) {
  .discounts-layout,
  .category-card-grid,
  .developer-spotlight-grid,
  .community-cards-grid,
  .budget-games-row,
  .because-played-grid {
    grid-template-columns: 1fr;
  }

  .discounts-layout {
    padding: 10px;
  }
}

@media (max-width: 600px) {
  .calendar-row {
    grid-template-columns: 48px 82px minmax(0, 1fr);
    gap: 10px;
    padding: 9px;
  }

  .calendar-status {
    display: none;
  }

  .calendar-date {
    min-height: 52px;
  }

  .calendar-date strong {
    font-size: 19px;
  }
}.steam-recommendations-section .section-heading .recommendation-explore-button {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-height: 34px;
  padding: 7px 14px;
  border: 2px solid var(--manga-ink);
  border-radius: 0;
  color: var(--manga-white) !important;
  background: var(--manga-crimson) !important;
  box-shadow: 3px 3px 0 var(--manga-ink);
  font-family: "Arial Black", Arial, sans-serif;
  font-size: 11px;
  font-weight: 900;
  text-transform: uppercase;
  text-decoration: none !important;
  transition: transform .2s ease, background .2s ease, box-shadow .2s ease;
}

.steam-recommendations-section .section-heading .recommendation-explore-button:hover {
  background: var(--manga-ink) !important;
  color: var(--manga-white) !important;
  box-shadow: 3px 3px 0 var(--manga-crimson);
  transform: translate(-1px, -1px);
}

/* Transisi gambar homepage dengan karakter Manga berbeda */
.discount-image img,
.release-image img {
  transition: transform .35s cubic-bezier(.2, .75, .25, 1);
}

.budget-game-image img {
  transition: transform .35s cubic-bezier(.2, .75, .25, 1), box-shadow .3s ease;
}

.calendar-panel-game img {
  transition: transform .3s ease-out;
}

.recommendation-tag-image img {
  transition: transform .2s cubic-bezier(.3, .7, .2, 1);
}

.recommendation-feature-image img {
  transition: transform .3s cubic-bezier(.2, .75, .25, 1);
}

.calendar-game-image img {
  transition: transform .4s cubic-bezier(.2, .7, .2, 1);
}

.developer-game-image img {
  transition: transform .35s cubic-bezier(.2, .7, .2, 1);
}

.because-played-image img {
  transition: transform .35s cubic-bezier(.2, .7, .3, 1);
}

.franchise-image img {
  transition: transform .22s cubic-bezier(.2, .8, .3, 1);
}

.catalog-row-image img,
.catalog-detail-image,
.catalog-detail-media img {
  transition: transform .25s ease-out;
}

.community-featured-image img {
  transition: transform .3s cubic-bezier(.2, .75, .25, 1);
}

.featured-cover img,
.side-preview img {
  transition: transform .25s cubic-bezier(.2, .8, .2, 1);
}

/* Manga impact tilt pada Featured */
.featured-cover {
  transition: transform .25s cubic-bezier(.2, .8, .2, 1);
}

.featured-cover:hover {
  transform: translateX(2px) rotate(-0.7deg);
}

.featured-cover:hover img {
  transform: scale(1.035);
  clip-path: inset(2%);
}

/* Hover gambar lain */
.catalog-detail-link:hover .catalog-detail-image,
.catalog-detail-link:hover .catalog-detail-media img,
.side-preview:hover img {
  transform: scale(1.04);
  clip-path: inset(2%);
}

.community-featured-image:hover {
  box-shadow: 4px 4px 0 var(--manga-ink);
}

.community-featured-image:hover img {
  transform: rotate(-0.6deg) scale(1.045);
  clip-path: inset(1%);
}

/* Speed-Line Reveal untuk Recommended Tag */
.recommendation-tag-card:hover .recommendation-tag-image img {
  transform: translateX(7px) scale(1.055);
  clip-path: inset(0 0 0 2%);
}

/* Gentle Tilt untuk Because You Played */
.because-played-card:hover .because-played-image img {
  transform: rotate(1.2deg) scale(1.035);
  clip-path: inset(1%);
}

/* Soft Pop-up untuk Recommended Based */
.recommendation-feature-image {
  transition: transform .3s cubic-bezier(.2, .75, .25, 1);
}

.recommendation-feature-card:hover .recommendation-feature-image {
  transform: translateX(3px) rotate(-0.5deg);
}

.recommendation-feature-card:hover .recommendation-feature-image img {
  transform: scale(1.045);
  clip-path: inset(1%);
}

/* Impact panel untuk Recommended Franchise */
.franchise-card:hover .franchise-image img {
  transform: scale(1.07);
  clip-path: inset(0 0 3% 0);
}

/* Menghilangkan gerakan kartu ke atas */
.recommendation-feature-card:hover,
.because-played-card:hover,
.recommendation-tag-card:hover,
.store-category-card:hover,
.budget-game-card:hover {
  transform: none !important;
}

/* Kategori memakai background image, jadi zoom melalui ukuran background */
.store-category-card {
  transition: filter .2s ease, background-size .3s ease;
}

.store-category-card:hover {
  background-size: 108% auto;
}
/* Penyempurnaan hover Browse by Category */
.store-category-card {
  overflow: hidden;
  border: none;
  border-radius: 12px;
  background-size: 100% auto;
  box-shadow: 0 0 0 transparent;
  transition: background-size .65s cubic-bezier(.2, .75, .25, 1), filter .4s ease, box-shadow .3s ease;
  transform: none !important;
}

.store-category-card:hover {
  background-size: 112% auto;
  filter: brightness(1.08);
  transform: none !important;
  box-shadow: 5px 5px 0 var(--manga-ink);
}

.store-category-card span {
  border: none;
  border-radius: 7px;
  transition: transform .35s ease;
}

.store-category-card:hover span {
  transform: translateY(4px);
}
/* Hilangkan bar harga saat hover budget game */
.budget-games-section .budget-game-card:hover .home-price-bar,
.budget-games-section .budget-game-card:hover .home-regular-price {
  background: transparent !important;
  border: none !important;
  box-shadow: none !important;
}
/* Koreksi final tampilan harga Under Rp 90.000 */
.budget-games-section .budget-game-card,
.budget-games-section .budget-game-card:hover {
  background: transparent !important;
  transform: none !important;
  box-shadow: none !important;
}

.budget-games-section .budget-game-info {
  display: flex;
  min-height: 0;
  width: 100%;
  margin: 0;
  padding: 0;
  align-items: flex-end;
  justify-content: flex-start;
  background: transparent !important;
}

.budget-games-section .budget-game-info .home-price-row {
  display: flex;
  width: 100%;
  margin: 0;
  padding: 0;
  justify-content: flex-end;
  align-items: center;
  background: transparent !important;
}

.budget-games-section .budget-game-info .home-price-bar,
.budget-games-section .budget-game-info .home-regular-price {
  width: fit-content;
  margin: 0;
  padding: 4px 8px !important;
  color: var(--manga-ink) !important;
  background: var(--manga-white) !important;
  border: none !important;
  box-shadow: none !important;
}

/* Perbaikan warna harga saat hover */
.budget-games-section .budget-game-card:hover .budget-game-info .home-price-bar,
.budget-games-section .budget-game-card:hover .budget-game-info .home-regular-price {
  background: var(--manga-white) !important;
  color: var(--manga-ink) !important;
}
</style>
