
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
          <ComicButton class="section-cta" data-section-cta="games" variant="primary" size="sm" to="/games">ALL GAMES</ComicButton>
        </div>

        <div v-if="loading" class="featured-loading" role="status" aria-live="polite">
          {{ t('loading') }}
        </div>

        <template v-else-if="selectedGame">
          <div
            ref="featuredStage"
            class="featured-stage"
            @focusin="onFeaturedFocusIn"
            @focusout="onFeaturedFocusOut">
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
              <span class="preview-arrow">&lsaquo;</span>
            </button>

            <!-- MAIN FEATURE -->
            <Transition name="featured-fade">
              <HalftoneCard
                :key="selectedGame.id"
                class="featured-card"
                @mouseenter="isFeaturedHovered = true"
                @mouseleave="isFeaturedHovered = false"
              >
              <template #media>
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
              <GameRibbon :game="selectedGame" />
              </template>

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

                <div v-if="selectedGame.genres?.length" class="ds-featured-genres">
                  <ComicBadge v-for="genre in selectedGame.genres.slice(0, 3)" :key="genre.id" variant="cream">
                    {{ genre.name }}
                  </ComicBadge>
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
                  <span>&nearr;</span>
                  <div>
                    <strong>{{ t('featuredGame') }}</strong>
                    <p>{{ t('discoverStore') }}</p>
                  </div>
                </div>

                <div class="feature-price">
                  <div class="ds-price-block">
                    <ComicBadge v-if="selectedGame.is_free" variant="black">
                      {{ t('freeToPlay') }}
                    </ComicBadge>

                    <template v-else-if="hasDiscount(selectedGame)">
                      <ComicBadge variant="primary">
                        -{{ discountPercent(selectedGame) }}%
                      </ComicBadge>
                      <span class="ds-price-stack">
                        <del>{{ formatRupiah(basePrice(selectedGame)) }}</del>
                        <strong>{{ formatRupiah(effectivePrice(selectedGame)) }}</strong>
                      </span>
                    </template>

                    <strong v-else class="ds-regular-price">
                      {{ formatRupiah(basePrice(selectedGame)) }}
                    </strong>
                  </div>
                  <ComicButton variant="primary" size="sm" :to="`/games/${selectedGame.slug}`">{{ t('gameDetail.addToCart') }}</ComicButton>
                </div>
              </div>
              </HalftoneCard>
            </Transition>

            <div class="featured-info-bubble" :class="{ 'is-visible': isBubbleVisible }" :aria-hidden="isBubbleVisible ? 'false' : 'true'">
              <strong class="info-game-title">{{ selectedGame.name }}</strong>
              <div class="info-release">{{ t('releaseDate') }}: {{ featuredReleaseDate }}</div>
              <p class="info-description">
                {{ selectedGame.short_description || selectedGame.description || t('noDescription') }}
              </p>
              <div class="info-reviews">
                <strong>{{ t('userReviews') }}</strong>
                <span v-if="Number(selectedGame.rating_count) > 0">
                  {{ formatRating(selectedGame.rating_average, selectedGame.rating_count) }} Â· {{ formatNumber(selectedGame.rating_count) }} {{ t('reviews') }}
                </span>
                <span v-else>{{ t('noUserReviews') }}</span>
              </div>
              <div class="info-tags">
                <ComicBadge v-for="tag in selectedGame.tags || []" :key="tag.id" variant="ghost">{{ tag.name }}</ComicBadge>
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
              <span class="preview-arrow">&rsaquo;</span>
            </button>
          </div>

          <!-- CAROUSEL DOTS -->
          <div v-if="featuredGames.length > 1" class="carousel-dots">
            <button
              v-for="(game, index) in featuredGames"
              :key="game.id"
              type="button"
              :class="{ selected: selectedIndex === index }"
              :aria-label="`${t('goToGame')} ${game.name}`"
              @click="selectedIndex = index"
            />
            <button
              v-if="!prefersReducedMotion"
              type="button"
              class="carousel-autoplay-toggle"
              :aria-label="isAutoplayPausedByUser ? t('playSlideshow') : t('pauseSlideshow')"
              :title="isAutoplayPausedByUser ? t('playSlideshow') : t('pauseSlideshow')"
              @click="toggleAutoplay"
            >
              <span aria-hidden="true">{{ isAutoplayPausedByUser ? '▶' : '❚❚' }}</span>
            </button>
          </div>
        </template>

        <div v-else class="empty-featured">
          <h2>{{ t('noFeatured') }}</h2>
          <p>{{ t('publishedAppear') }}</p>
          <ComicButton variant="primary" size="sm" to="/games">{{ t('browseGames') }}</ComicButton>
        </div>
      </section>

      <!-- DISCOUNTS -->
      <section id="discounts" class="store-section">
        <div class="section-heading">
          <h2>{{ t('discountsTitle') }}</h2>
          <ComicButton class="section-cta" data-section-cta="explore" variant="primary" size="sm" to="/explore">EXPLORE THE STORE</ComicButton>
        </div>

        <div v-if="loading" class="home-carousel-block discounts-loading" aria-hidden="true"></div>
        <div v-else-if="specialOffers.length" class="home-carousel-block">
  <div class="home-carousel-shell">
    <button type="button" class="home-carousel-arrow" :aria-label="t('previousDiscounts')" @click="discountsIndex = (discountsIndex - 1 + specialOffers.length) % specialOffers.length">&lsaquo;</button>
    <div class="discounts-layout home-carousel-track">
      <HalftoneCard
        v-for="(game, index) in visibleCarouselItems(specialOffers, discountsIndex, 5)"
        :key="game.id"
        class="ds-game-card discount-card"
        :class="`discount-card-${index + 1}`"
      >
        <template #media>
          <NuxtLink :to="`/games/${game.slug}`" class="ds-card-media-link" :aria-label="game.name">
            <img v-if="game.header_image_url || game.cover_image_url" :src="game.header_image_url || game.cover_image_url" :alt="game.name" loading="lazy" />
            <div v-else class="no-image">{{ game.name }}</div>
          </NuxtLink>
          <GameRibbon :game="game" />
          <ComicBadge class="ds-card-badge ds-card-badge--deal" variant="primary">{{ index === 2 ? t('todaysDeal') : t('specialDeal') }}</ComicBadge>
          <ComicBadge v-if="hasDiscount(game)" class="ds-card-badge" variant="cream">-{{ discountPercent(game) }}%</ComicBadge>
        </template>
        <NuxtLink :to="`/games/${game.slug}`" class="ds-card-title">{{ game.name }}</NuxtLink>
        <div v-if="game.genres?.length" class="ds-card-genres">
          <ComicBadge v-for="genre in game.genres.slice(0, 2)" :key="genre.id" variant="cream">{{ genre.name }}</ComicBadge>
        </div>
        <template #footer>
          <div class="ds-card-footer">
            <div class="ds-price-block">
              <span class="ds-price-stack">
                <del>{{ formatRupiah(basePrice(game)) }}</del>
                <strong>{{ formatRupiah(effectivePrice(game)) }}</strong>
              </span>
            </div>
            <ComicButton class="ds-card-cta" variant="primary" size="sm" :to="`/games/${game.slug}`">{{ t('gameDetail.addToCart') }}</ComicButton>
          </div>
        </template>
      </HalftoneCard>
    </div>
    <button type="button" class="home-carousel-arrow" :aria-label="t('nextDiscounts')" @click="discountsIndex = (discountsIndex + 1) % specialOffers.length">&rsaquo;</button>
  </div>
  <div v-if="specialOffers.length > 5" class="home-carousel-dots">
    <button v-for="(_, dotIndex) in specialOffers" :key="dotIndex" type="button" class="home-carousel-dot" :class="{ active: discountsIndex === dotIndex }" :aria-label="`${t('discountsTitle')} ${dotIndex + 1}`" @click="discountsIndex = dotIndex"></button>
  </div>
</div>        <div v-else class="empty-section">
          {{ t('noDiscounts') }}
        </div>
      </section>

      <!-- HOME FEATURE PANELS: RECOMMENDED FRANCHISE, EARLY ACCESS, DEMO -->
      <div class="store-section home-panel-row" data-testid="home-panel-row">
        <section
          v-for="panel in homePanels"
          :key="panel.key"
          class="home-panel"
          :data-testid="`home-panel-${panel.key}`"
          :data-panel="panel.key"
        >
          <div class="home-panel-header">
            <h2>{{ panel.title }}</h2>
            <ComicButton
              class="section-cta"
              :data-section-cta="panel.ctaKey"
              variant="primary"
              size="sm"
              :to="panel.ctaTo"
            >
              {{ panel.ctaLabel }}
            </ComicButton>
          </div>

          <div class="home-panel-body" :aria-busy="loading ? 'true' : 'false'">
            <Transition name="panel-swap" mode="out-in">
              <div :key="panel.contentKey" class="panel-content-stage">
                <template v-if="loading">
                  <article
                    v-for="n in 3"
                    :key="`panel-skeleton-${n}`"
                    class="panel-game-card panel-skeleton-card"
                    aria-hidden="true"
                  >
                    <span class="panel-skeleton-cover"></span>
                    <span class="panel-skeleton-lines"><i></i><i></i><i></i></span>
                  </article>
                </template>

                <template v-else-if="panel.visible.length">
                  <article
                    v-for="game in panel.visible"
                    :key="`${panel.key}-${game.id}`"
                    class="panel-game-card"
                    :data-game-slug="game.slug"
                    :data-content-type="game.content_type || 'full'"
                  >
                    <div class="panel-game-cover">
                      <NuxtLink :to="`/games/${game.slug}`" class="panel-game-cover-link" :aria-label="game.name">
                        <img
                          v-if="panelImage(game)"
                          :src="panelImage(game)"
                          :alt="game.name"
                          loading="lazy"
                        />
                        <span v-else class="panel-game-cover-fallback">{{ game.name }}</span>
                      </NuxtLink>
                      <GameRibbon :game="game" />
                    </div>

                    <div class="panel-game-info">
                      <NuxtLink :to="`/games/${game.slug}`" class="panel-game-title">{{ game.name }}</NuxtLink>
                      <span class="panel-game-genre">{{ panelGenre(game) }}</span>
                      <div class="panel-game-bottom">
                        <span class="panel-game-price">
                          <strong v-if="panelIsFree(game)" class="panel-price-free">{{ t('free') }}</strong>
                          <template v-else-if="hasDiscount(game)">
                            <del>{{ formatRupiah(basePrice(game)) }}</del>
                            <strong>{{ formatRupiah(effectivePrice(game)) }}</strong>
                          </template>
                          <strong v-else>{{ formatRupiah(effectivePrice(game)) }}</strong>
                        </span>
                        <ComicButton
                          class="panel-game-action"
                          :data-panel-action="panel.actionKind"
                          variant="primary"
                          size="sm"
                          :to="`/games/${game.slug}`"
                        >
                          {{ panel.actionLabel }}
                        </ComicButton>
                      </div>
                    </div>
                  </article>
                </template>

                <div
                  v-else
                  class="panel-empty"
                  :data-testid="`${panel.key}-panel-empty`"
                >
                  <strong>{{ panel.emptyTitle }}</strong>
                  <p>{{ panel.emptyText }}</p>
                </div>
              </div>
            </Transition>
          </div>

          <div class="home-panel-footer">
            <button
              type="button"
              class="panel-arrow"
              :disabled="!panel.canSlide"
              :aria-label="`${t('previousGames')} ${panel.title}`"
              :data-panel-prev="panel.key"
              @click="slidePanel(panel.key, -1)"
            >&lsaquo;</button>
            <span class="panel-range" aria-hidden="true">{{ panel.rangeLabel }}</span>
            <span class="panel-range-live" role="status" aria-live="polite" aria-atomic="true">{{ panel.announcement }}</span>
            <button
              type="button"
              class="panel-arrow"
              :disabled="!panel.canSlide"
              :aria-label="`${t('nextGames')} ${panel.title}`"
              :data-panel-next="panel.key"
              @click="slidePanel(panel.key, 1)"
            >&rsaquo;</button>
          </div>
        </section>
      </div>

      <!-- YOUR PERSONAL CALENDAR -->
      <section id="calendar" class="store-section">
  <div class="section-heading calendar-section-heading">
  <div class="calendar-heading-copy">
    <h2>{{ t('calendarTitle') }}</h2>
    <span>{{ t('calendarDescription') }}</span>
  </div>
  <div class="budget-filter-controls">
    <ComicButton class="section-cta" data-section-cta="releases" variant="primary" size="sm" to="/releases">RELEASE CALENDAR</ComicButton>
  </div>
</div>

  <div v-if="calendarAllGames.length" class="calendar-board">

    <div class="calendar-panel-row">
      <button
        type="button"
        class="calendar-nav-arrow"
        :disabled="calendarPage <= 0"
        :aria-label="t('previousDates')"
        @click="calendarPage = Math.max(0, calendarPage - 1)"
      >&lsaquo;</button>
      <div class="calendar-panels-scroll">
        <div class="calendar-panels">
        <article
          v-for="panel in calendarVisiblePanels"
          :key="panel.key"
          class="calendar-panel"
          :class="panel.isPast ? 'calendar-panel-released' : 'calendar-panel-upcoming'"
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
                v-if="(game.header_image_url || game.cover_image_url) && !calendarImageFailures.has(game.id)"
                :src="game.header_image_url || game.cover_image_url"
                :alt="game.name"
                loading="lazy"
                @error="handleCalendarImageError(game.id)"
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
        :disabled="calendarPage >= calendarMaxPage"
        :aria-label="t('nextDates')"
        @click="calendarPage = Math.min(calendarMaxPage, calendarPage + 1)"
      >&rsaquo;</button>
    </div>

    <div class="calendar-navigation">

      <div class="calendar-pagination">
        <button
          v-for="pageNumber in calendarMaxPage + 1"
          :key="pageNumber - 1"
          type="button"
          class="calendar-page-capsule"
          :class="{ 'is-active': calendarPage === pageNumber - 1 }"
          :aria-label="pageNumber === 1
            ? t('recentlyReleasedDates')
            : `${t('upcomingReleaseDates')} ${pageNumber - 1}`"
          @click="calendarPage = pageNumber - 1"
        ></button>
      </div></div>
  </div>

  <div v-else class="empty-section">
    {{ t('noReleaseDates') }}
  </div>
</section>

            <!-- STEAM STYLE RECOMMENDATIONS -->

      <section class="store-section steam-recommendations-section">
        <div class="section-heading">
          <h2>{{ t('recommendedBasedTitle') }}</h2>
          <ComicButton class="section-cta" data-section-cta="genres" variant="primary" size="sm" to="/genres">EXPLORE GENRES</ComicButton>
        </div>

        <div class="recommendation-carousel">
          <button
            v-if="recommendationPool.length > 5"
            class="recommendation-arrow recommendation-arrow-left"
            type="button"
            :aria-label="t('previousRecommendations')"
            @click="previousRecommendation"
          >
            &lsaquo;
          </button>

          <div class="recommendation-track">
            <HalftoneCard
              v-for="game in recommendationVisibleGames"
              :key="game.id"
              class="ds-game-card recommendation-feature-card"
            >
              <template #media>
                <NuxtLink :to="`/games/${game.slug}`" class="ds-card-media-link" :aria-label="game.name">
                  <img
                    v-if="game.header_image_url || game.cover_image_url"
                    :src="game.header_image_url || game.cover_image_url"
                    :alt="game.name"
                    loading="lazy"
                  />
                  <div v-else class="no-image">{{ game.name }}</div>
                </NuxtLink>
                <GameRibbon :game="game" />
                <ComicBadge v-if="hasDiscount(game)" class="ds-card-badge" variant="primary">-{{ discountPercent(game) }}%</ComicBadge>
                <ComicBadge v-else-if="game.is_free" class="ds-card-badge" variant="black">{{ t('freeToPlay') }}</ComicBadge>
              </template>
              <NuxtLink :to="`/games/${game.slug}`" class="ds-card-title">{{ game.name }}</NuxtLink>
              <div v-if="game.genres?.length" class="ds-card-genres">
                <ComicBadge v-for="genre in game.genres.slice(0, 2)" :key="genre.id" variant="cream">{{ genre.name }}</ComicBadge>
              </div>
              <template #footer>
                <div class="ds-card-footer">
                  <div class="ds-price-block">
                    <strong v-if="game.is_free" class="ds-free-price">{{ t('freeToPlay') }}</strong>
                    <template v-else-if="hasDiscount(game)">
                      <span class="ds-price-stack">
                        <del>{{ formatRupiah(basePrice(game)) }}</del>
                        <strong>{{ formatRupiah(effectivePrice(game)) }}</strong>
                      </span>
                    </template>
                    <strong v-else class="ds-regular-price">{{ formatRupiah(basePrice(game)) }}</strong>
                  </div>
                  <ComicButton class="ds-card-cta" variant="primary" size="sm" :to="`/games/${game.slug}`">{{ t('gameDetail.addToCart') }}</ComicButton>
                </div>
              </template>
            </HalftoneCard>
          </div>

          <button
            v-if="recommendationPool.length > 5"
            class="recommendation-arrow recommendation-arrow-right"
            type="button"
            :aria-label="t('nextRecommendations')"
            @click="nextRecommendation"
          >
            &rsaquo;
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

      <section class="store-section steam-recommendations-section">
        <div class="section-heading">
          <h2>{{ t('becauseYouPlayed') }} {{ recommendationBaseGame?.name || t('theseGames') }}</h2>
          <ComicButton class="section-cta" data-section-cta="similar-games" variant="primary" size="sm" to="/similar-games">SIMILAR GAMES</ComicButton>
        </div>

        <div v-if="becauseYouPlayedGames.length" class="home-carousel-block">
  <div class="home-carousel-shell">
    <button type="button" class="home-carousel-arrow" :aria-label="t('previousGames')" @click="becausePlayedIndex = (becausePlayedIndex - 1 + becauseYouPlayedGames.length) % becauseYouPlayedGames.length">&lsaquo;</button>
    <div class="because-played-grid home-carousel-track because-played-track">
      <HalftoneCard v-for="game in visibleCarouselItems(becauseYouPlayedGames, becausePlayedIndex, 4)" :key="game.id" class="ds-game-card because-played-card">
        <template #media>
          <NuxtLink :to="`/games/${game.slug}`" class="ds-card-media-link" :aria-label="game.name">
            <img v-if="game.header_image_url || game.cover_image_url" :src="game.header_image_url || game.cover_image_url" :alt="game.name" loading="lazy" />
            <div v-else class="no-image">{{ game.name }}</div>
          </NuxtLink>
          <GameRibbon :game="game" />
          <ComicBadge v-if="hasDiscount(game)" class="ds-card-badge" variant="primary">-{{ discountPercent(game) }}%</ComicBadge>
          <ComicBadge v-else-if="game.is_free" class="ds-card-badge" variant="black">{{ t('freeToPlay') }}</ComicBadge>
        </template>
        <NuxtLink :to="`/games/${game.slug}`" class="ds-card-title">{{ game.name }}</NuxtLink>
        <div class="ds-card-genres">
          <ComicBadge v-for="genre in (game.genres || []).slice(0, 5)" :key="genre.id" variant="cream">{{ genre.name }}</ComicBadge>
        </div>
        <template #footer>
          <div class="ds-card-footer">
            <div class="ds-price-block">
              <strong v-if="game.is_free" class="ds-free-price">{{ t('freeToPlay') }}</strong>
              <template v-else-if="hasDiscount(game)">
                <span class="ds-price-stack">
                  <del>{{ formatRupiah(basePrice(game)) }}</del>
                  <strong>{{ formatRupiah(effectivePrice(game)) }}</strong>
                </span>
              </template>
              <strong v-else class="ds-regular-price">{{ formatRupiah(basePrice(game)) }}</strong>
            </div>
            <ComicButton class="ds-card-cta" variant="primary" size="sm" :to="`/games/${game.slug}`">{{ t('gameDetail.addToCart') }}</ComicButton>
          </div>
        </template>
      </HalftoneCard>
    </div>
    <button type="button" class="home-carousel-arrow" :aria-label="t('nextGames')" @click="becausePlayedIndex = (becausePlayedIndex + 1) % becauseYouPlayedGames.length">&rsaquo;</button>
  </div>
  <div v-if="becauseYouPlayedGames.length > 4" class="home-carousel-dots">
    <button v-for="(_, dotIndex) in becauseYouPlayedGames" :key="dotIndex" type="button" class="home-carousel-dot" :class="{ active: becausePlayedIndex === dotIndex }" :aria-label="`${t('goToGame')} ${dotIndex + 1}`" @click="becausePlayedIndex = dotIndex"></button>
  </div>
</div>        <div v-else class="empty-section">
          {{ t('personalizedRecommendationsEmpty') }}
        </div>
      </section>

      <NuxtLink to="/explore" class="discovery-queue-banner">
        <div class="discovery-queue-content">
          <span>{{ t('discoveryQueueTitle') }}</span>
          <p>{{ t('discoveryQueueDescription') }}</p>
        </div>
          <div class="discovery-queue-action">{{ t('exploreGames') }} &rarr;</div>
      </NuxtLink>

      <!-- TAG-BASED RECOMMENDATIONS -->
      <section class="store-section tag-recommendations-section">
        <div class="steam-section-heading">
          <h2>TAG-BASED RECOMMENDATIONS</h2>
          <ComicButton class="section-cta" data-section-cta="tags" variant="primary" size="sm" to="/tags">EXPLORE TAGS</ComicButton>
        </div>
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
            <HalftoneCard
              v-for="game in tagSection.games.slice(0, 4)"
              :key="game.id"
              class="ds-game-card recommendation-tag-card"
            >
              <template #media>
                <NuxtLink :to="`/games/${game.slug}`" class="ds-card-media-link" :aria-label="game.name">
                  <img
                    v-if="game.header_image_url || game.cover_image_url"
                    :src="game.header_image_url || game.cover_image_url"
                    :alt="game.name"
                    loading="lazy"
                  />
                  <div v-else class="no-image"></div>
                </NuxtLink>
                <GameRibbon :game="game" />
                <ComicBadge v-if="hasDiscount(game)" class="ds-card-badge" variant="primary">-{{ discountPercent(game) }}%</ComicBadge>
                <ComicBadge v-else-if="game.is_free" class="ds-card-badge" variant="black">{{ t('freeToPlay') }}</ComicBadge>
              </template>
              <NuxtLink :to="`/games/${game.slug}`" class="ds-card-title">{{ game.name }}</NuxtLink>
              <template #footer>
                <div class="ds-card-footer">
                  <div class="ds-price-block">
                    <strong v-if="game.is_free" class="ds-free-price">{{ t('freeToPlay') }}</strong>
                    <template v-else-if="hasDiscount(game)">
                      <span class="ds-price-stack">
                        <del>{{ formatRupiah(basePrice(game)) }}</del>
                        <strong>{{ formatRupiah(effectivePrice(game)) }}</strong>
                      </span>
                    </template>
                    <strong v-else class="ds-regular-price">{{ formatRupiah(basePrice(game)) }}</strong>
                  </div>
                  <ComicButton class="ds-card-cta" variant="primary" size="sm" :to="`/games/${game.slug}`">{{ t('gameDetail.addToCart') }}</ComicButton>
                </div>
              </template>
            </HalftoneCard>
            </div>
          </div>

          <ComicButton
            class="ds-see-more"
            variant="primary"
            size="sm"
            :to="`/genres?genre=${tagSection.slug}`"
          >
            {{ t('seeMore') }}
          </ComicButton>
        </section>
        </div>
      </section>
<!-- POPULAR NEW RELEASES -->
      <section class="store-section popular-new-releases-section">
        <div class="steam-section-heading">
          <h2>{{ t('popularNewReleases') }}</h2>
          <ComicButton class="section-cta" data-section-cta="new-releases" variant="primary" size="sm" to="/new-releases">NEW RELEASES</ComicButton>
        </div>

        <div ref="catalogTabsEl" class="catalog-tabs" role="group" :aria-label="t('popularNewReleases')">
          <span
            class="catalog-tab-indicator"
            aria-hidden="true"
            :style="catalogTabIndicatorStyle"
          />
          <button
            v-for="tab in catalogTabs"
            :key="tab.id"
            type="button"
            :class="{ active: selectedCatalogTab === tab.id }"
            :aria-pressed="selectedCatalogTab === tab.id"
            @click="selectedCatalogTab = tab.id"
          >
            {{ tab.label() }}
          </button>
        </div>

        <div ref="catalogStageEl" class="catalog-swap-stage" :style="{ minHeight: catalogStageHeight + 'px' }">
          <Transition name="catalog-swap" mode="in-out" :key="selectedCatalogTab" @after-leave="updateCatalogStageHeight">
            <div class="catalog-layout">
            <div class="catalog-game-list gs-stagger">
            <NuxtLink
              v-for="game in catalogGames.slice(0, 10)"
              :key="game.id"
              :to="`/games/${game.slug}`"
              class="catalog-game-row"
              :class="{ active: selectedCatalogGame?.id === game.id }"
              @mouseenter="selectCatalogGame(game)"
              @focus="selectCatalogGame(game)"
            >
              <div class="catalog-row-image" style="position:relative;">
                <img
                  v-if="game.header_image_url || game.cover_image_url"
                  :src="game.header_image_url || game.cover_image_url"
                  :alt="game.name"
                  loading="lazy"
                />
                <span v-else>{{ game.name }}</span>
                <GameRibbon :game="game" />
              </div>
              <div class="catalog-row-info">
                <strong>{{ game.name }}</strong>
                <span>{{ game.genres?.map(genre => genre.name).join(', ') || t('digitalGame') }}</span>
                <small v-if="game.release_date">{{ t('released') }} {{ formatReleaseDate(game.release_date, 'month') }}</small>
              </div>
              <div class="catalog-row-price">
                <ComicBadge v-if="game.is_free" variant="black">{{ t('freeToPlay') }}</ComicBadge>
                <template v-else-if="hasDiscount(game)">
                  <ComicBadge variant="primary">-{{ discountPercent(game) }}%</ComicBadge>
                  <span class="ds-price-stack">
                    <del>{{ formatRupiah(basePrice(game)) }}</del>
                    <strong>{{ formatRupiah(effectivePrice(game)) }}</strong>
                  </span>
                </template>
                <strong v-else class="ds-regular-price">{{ formatRupiah(basePrice(game)) }}</strong>
              </div>
            </NuxtLink>

            <div v-if="!catalogGames.length" class="empty-section">
              {{ t('noGamesInCategory') }}
            </div>
          </div>

          <HalftoneCard v-if="selectedCatalogGame" class="catalog-detail-panel">
            <template #media>
              <NuxtLink :to="`/games/${selectedCatalogGame.slug}`" class="ds-card-media-link" :aria-label="selectedCatalogGame.name">
                <img
                  v-if="selectedCatalogGame.header_image_url || selectedCatalogGame.cover_image_url"
                  :src="selectedCatalogGame.header_image_url || selectedCatalogGame.cover_image_url"
                  :alt="selectedCatalogGame.name"
                  loading="lazy"
                />
                <span v-else class="ds-card-title">{{ selectedCatalogGame.name }}</span>
              </NuxtLink>
              <GameRibbon :game="selectedCatalogGame" />
              <ComicBadge v-if="hasDiscount(selectedCatalogGame)" class="ds-card-badge" variant="primary">-{{ discountPercent(selectedCatalogGame) }}%</ComicBadge>
              <ComicBadge v-else-if="selectedCatalogGame.is_free" class="ds-card-badge" variant="black">{{ t('freeToPlay') }}</ComicBadge>
            </template>
            <NuxtLink :to="`/games/${selectedCatalogGame.slug}`" class="ds-card-title">{{ selectedCatalogGame.name }}</NuxtLink>
            <p class="ds-card-meta">{{ t('overallUserReviews') }}</p>
            <strong class="catalog-rating">
            {{ formatRating(selectedCatalogGame.rating_average, selectedCatalogGame.rating_count) }}
              <span v-if="selectedCatalogGame.rating_count">({{ formatNumber(selectedCatalogGame.rating_count) }} {{ t('reviews') }})</span>
            </strong>
            <div v-if="selectedCatalogGame.genres?.length" class="ds-card-genres">
              <ComicBadge v-for="genre in selectedCatalogGame.genres.slice(0, 5)" :key="genre.id" variant="cream">
                {{ genre.name }}
              </ComicBadge>
            </div>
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
            <template #footer>
              <div class="ds-card-footer">
                <div class="ds-price-block">
                  <strong v-if="selectedCatalogGame.is_free" class="ds-free-price">{{ t('freeToPlay') }}</strong>
                  <span v-else-if="hasDiscount(selectedCatalogGame)" class="ds-price-stack">
                    <del>{{ formatRupiah(basePrice(selectedCatalogGame)) }}</del>
                    <strong>{{ formatRupiah(effectivePrice(selectedCatalogGame)) }}</strong>
                  </span>
                  <strong v-else class="ds-regular-price">{{ formatRupiah(basePrice(selectedCatalogGame)) }}</strong>
                </div>
                <ComicButton class="ds-card-cta" variant="primary" size="sm" :to="`/games/${selectedCatalogGame.slug}`">{{ t('gameDetail.addToCart') }}</ComicButton>
              </div>
            </template>
          </HalftoneCard>
        </div>
      </Transition>
        </div>
      </section>

      <!-- BROWSE BY CATEGORY -->
      <section class="store-section browse-category-section">
        <div class="steam-section-heading">
          <h2>{{ t('browseByCategory') }}</h2>
          <div class="budget-filter-controls">
            <ComicButton class="section-cta" data-section-cta="categories" variant="primary" size="sm" to="/categories">BROWSE CATEGORIES</ComicButton>
          </div>
        </div>
        <div class="home-carousel-block">
  <div class="home-carousel-shell">
    <button type="button" class="home-carousel-arrow" :aria-label="t('previousCategories')" @click="categoryIndex = (categoryIndex - 1 + storeCategories.length) % storeCategories.length">&lsaquo;</button>
    <div class="category-card-grid home-carousel-track">
      <NuxtLink v-for="category in visibleCarouselItems(storeCategories, categoryIndex, 5)" :key="category.slug" :to="`/genres?genre=${category.slug}`" class="store-category-card" :style="{ backgroundImage: category.image ? `linear-gradient(0deg, rgba(5,15,25,.75), rgba(5,15,25,.12)), url('${category.image}')` : '' }">
        <ComicBadge variant="cream">{{ category.name }}</ComicBadge>
      </NuxtLink>
    </div>
    <button type="button" class="home-carousel-arrow" :aria-label="t('nextCategories')" @click="categoryIndex = (categoryIndex + 1) % storeCategories.length">&rsaquo;</button>
  </div>
  <div v-if="storeCategories.length > 5" class="home-carousel-dots">
    <button v-for="(_, dotIndex) in storeCategories" :key="dotIndex" type="button" class="home-carousel-dot" :class="{ active: categoryIndex === dotIndex }" :aria-label="t('goToCategory').replace('{number}', String(dotIndex + 1))" @click="categoryIndex = dotIndex"></button>
  </div>
        </div>
      </section>

      <!-- DEVELOPERS AND PUBLISHERS -->
      <section class="store-section developer-spotlight-section">
        <div class="steam-section-heading">
          <div>
            <h2>{{ t('developersPublishersTitle') }}</h2>
            <p>{{ t('creatorsFromStore') }}</p>
          </div>
          <ComicButton class="section-cta" data-section-cta="developers" variant="primary" size="sm" to="/developers">DEVELOPERS &amp; PUBLISHERS</ComicButton>
        </div>
        <div class="home-carousel-block">
          <div class="home-carousel-shell">
            <button type="button" class="home-carousel-arrow" :aria-label="t('previousDevelopers')" @click="developerIndex = (developerIndex - 1 + developerSpotlights.length) % developerSpotlights.length">&lsaquo;</button>
            <div class="developer-spotlight-grid home-carousel-track">
              <HalftoneCard v-for="studio in visibleCarouselItems(developerSpotlights, developerIndex, 5)" :key="studio.name" class="ds-game-card developer-spotlight-card">
  <template #media>
  <NuxtLink :to="`/games/${studio.games[0].slug}`" class="developer-game-image ds-card-media-link">
    <img
      v-if="studio.games[0].header_image_url || studio.games[0].cover_image_url"
      :src="studio.games[0].header_image_url || studio.games[0].cover_image_url"
      :alt="studio.games[0].name"
      loading="lazy"
    />
    <span v-else class="developer-game-placeholder">{{ studio.games[0].name }}</span>
  </NuxtLink>
  <GameRibbon :game="studio.games[0]" />
  <ComicBadge v-if="hasDiscount(studio.games[0])" class="ds-card-badge" variant="primary">-{{ discountPercent(studio.games[0]) }}%</ComicBadge>
  <ComicBadge v-else-if="studio.games[0].is_free" class="ds-card-badge" variant="black">{{ t('freeToPlay') }}</ComicBadge>
  </template>

  <div class="developer-card-info">
    <div class="developer-avatar" aria-hidden="true">
      {{ studio.name.trim().charAt(0).toUpperCase() }}
    </div>

    <strong class="developer-card-name">{{ studio.name }}</strong>

    <ComicButton variant="cream" size="sm" @click="toggleFollowStudio(studio.name)">
      {{ followedStudios.includes(studio.name) ? t('following') : t('follow') }}
    </ComicButton>
  </div>

  <template #footer>
  <div class="ds-card-footer">
    <div class="ds-price-block ds-price-block--end">
      <strong v-if="studio.games[0].is_free" class="ds-free-price">{{ t('free') }}</strong>
      <span v-else-if="hasDiscount(studio.games[0])" class="ds-price-stack">
        <del>{{ formatRupiah(basePrice(studio.games[0])) }}</del>
        <strong>{{ formatRupiah(effectivePrice(studio.games[0])) }}</strong>
      </span>
      <strong v-else class="ds-regular-price">{{ formatRupiah(basePrice(studio.games[0])) }}</strong>
    </div>
  </div>
  </template>
</HalftoneCard>
            </div>
            <button type="button" class="home-carousel-arrow" :aria-label="t('nextDevelopers')" @click="developerIndex = (developerIndex + 1) % developerSpotlights.length">&rsaquo;</button>
          </div>
          <div v-if="developerSpotlights.length > 5" class="home-carousel-dots">
            <button v-for="(_, dotIndex) in developerSpotlights" :key="dotIndex" type="button" class="home-carousel-dot" :class="{ active: developerIndex === dotIndex }" :aria-label="t('goToDeveloper').replace('{number}', String(dotIndex + 1))" @click="developerIndex = dotIndex"></button>
          </div>
        </div>
      </section>
      <!-- COMMUNITY RECOMMENDS -->
      <section id="community-reviews" class="store-section community-recommends-section">
        <div class="steam-section-heading">
          <h2>{{ t('communityRecommendsTitle') }}</h2>
          <ComicButton class="section-cta" data-section-cta="community" variant="primary" size="sm" to="/community">COMMUNITY PICKS</ComicButton>
        </div>

        <HalftoneCard v-if="communityGames.length" class="community-featured-review">
  <div class="community-game-switcher">
    <button type="button" @click="previousCommunityGame" :aria-label="t('previousGame')">&lsaquo;</button>
<span>{{ t('gameOf').replace('{current}', formatNumber(communityIndex + 1)).replace('{total}', formatNumber(communityGames.length)) }}</span>
    <button type="button" @click="nextCommunityGame" :aria-label="t('nextGame')">&rsaquo;</button>
  </div>

  <div class="community-review-layout">
    <NuxtLink :to="`/games/${communityFeaturedGame.slug}`" class="community-featured-image" style="position:relative;">
      <img
        v-if="communityFeaturedGame.header_image_url || communityFeaturedGame.cover_image_url"
        :src="communityFeaturedGame.header_image_url || communityFeaturedGame.cover_image_url"
        :alt="communityFeaturedGame.name"
        loading="lazy"
      />
      <span v-else>{{ communityFeaturedGame.name }}</span>
      <GameRibbon :game="communityFeaturedGame" />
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

        <ComicButton
          v-if="communityCurrentReview.review_text.length > 220"
          variant="ghost"
          size="sm"
          class="community-read-review"
          @click="communityReviewExpanded = !communityReviewExpanded"
        >
          {{ communityReviewExpanded ? t('showLess') : t('readEntireReview') }}
        </ComicButton>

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
          <button type="button" :aria-label="t('previousReview')" @click="moveCommunityReview(-1)">&lsaquo;</button>
          <span>{{ communityReviewIndex + 1 }} / {{ communityReviews.length }} {{ t('reviewCount') }}</span>
          <button type="button" :aria-label="t('nextReview')" @click="moveCommunityReview(1)">&rsaquo;</button>
        </div>
      </div>

      <div v-else class="community-review-panel">
        <p v-if="communityReviewsLoading">{{ t('loadingCommunityReviews') }}</p>
        <p v-else>{{ t('noReviewsForGame') }}</p>
      </div>

      <div class="ds-community-price-row">
        <div class="ds-price-block">
          <ComicBadge v-if="communityFeaturedGame.is_free" variant="black">{{ t('freeToPlay') }}</ComicBadge>
          <template v-else-if="hasDiscount(communityFeaturedGame)">
            <ComicBadge variant="primary">-{{ discountPercent(communityFeaturedGame) }}%</ComicBadge>
            <span class="ds-price-stack">
              <del>{{ formatRupiah(basePrice(communityFeaturedGame)) }}</del>
              <strong>{{ formatRupiah(effectivePrice(communityFeaturedGame)) }}</strong>
            </span>
          </template>
          <strong v-else class="ds-regular-price">{{ formatRupiah(basePrice(communityFeaturedGame)) }}</strong>
        </div>
        <ComicButton variant="primary" size="sm" :to="`/games/${communityFeaturedGame.slug}`">{{ t('gameDetail.addToCart') }}</ComicButton>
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
</HalftoneCard>
<div v-else class="empty-section">{{ t('noCommunityRecommendations') }}</div>
      </section>
      <!-- GAME EVENTS -->
      <section v-if="homepageEvents.length" class="store-section game-events-section py-8">
        <div class="steam-section-heading mb-6">
          <h2>{{ t('gameEvents.title') }}</h2>
          <div class="budget-filter-controls">
            <ComicButton variant="primary" size="sm" to="/game-events">{{ t('common.viewAll') }}</ComicButton>
          </div>
        </div>
        <div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-4 gap-4 gs-stagger">
          <HalftoneCard
            v-for="event in homepageEvents.slice(0, 8)"
            :key="event.id"
            class="event-card flex flex-col h-full"
          >
            <template #media>
              <div class="relative aspect-[16/9] overflow-hidden bg-[#161618]">
                <NuxtLink :to="`/game-events/${event.slug}`" class="block h-full" :aria-label="event.title">
                  <img
                    v-if="event.banner_image_url"
                    :src="event.banner_image_url"
                    :alt="event.title"
                    class="h-full w-full object-cover"
                    loading="lazy"
                  />
                  <span v-else class="absolute inset-0 flex items-center justify-center bg-[#161618] text-[var(--gs-color-text-muted)] text-xs">
                    {{ t('gameEvents.noBanner') }}
                  </span>
                </NuxtLink>
                <ComicBadge
                  v-if="isEventActive(event)"
                  variant="primary"
                  class="absolute left-3 top-3 shadow"
                >
                  {{ t('gameEvents.active') }}
                </ComicBadge>
                <ComicBadge
                  v-else-if="isEventUpcoming(event)"
                  variant="cream"
                  class="absolute left-3 top-3 shadow text-[10px]"
                >
                  {{ t('gameEvents.upcoming') }}
                </ComicBadge>
              </div>
            </template>
            <NuxtLink :to="`/game-events/${event.slug}`" class="ds-card-title line-clamp-1">{{ event.title }}</NuxtLink>
            <template #footer>
              <div class="ds-card-footer">
                <div class="ds-price-block">
                  <span class="text-[10px] text-[var(--gs-color-text-muted)] uppercase tracking-wider">
                    {{ t('gameEvents.period') }}
                  </span>
                  <span class="text-sm font-semibold text-[var(--gs-color-text)] block">
                    {{ formatEventDate(event.start_date) }} &ndash; {{ formatEventDate(event.end_date) }}
                  </span>
                </div>
                <ComicButton variant="primary" size="sm" class="w-full" :to="`/game-events/${event.slug}`">
                  {{ t('gameEvents.viewGame') }}
                </ComicButton>
              </div>
            </template>
          </HalftoneCard>
        </div>
      </section>

      <!-- SEASONAL SALES -->
      <section v-if="homepageSales.length" class="store-section seasonal-sales-section py-8">
        <div class="steam-section-heading mb-6">
          <h2>{{ t('seasonalSales.title') }}</h2>
          <div class="budget-filter-controls">
            <ComicButton variant="primary" size="sm" to="/seasonal-sales">{{ t('common.viewAll') }}</ComicButton>
          </div>
        </div>
        <div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-4 gap-4 gs-stagger">
          <HalftoneCard
            v-for="sale in homepageSales.slice(0, 8)"
            :key="sale.id"
            class="sale-card flex flex-col h-full"
          >
            <template #media>
              <div class="relative aspect-[16/9] overflow-hidden bg-[#161618]">
                <NuxtLink :to="`/seasonal-sales/${sale.slug}`" class="block h-full" :aria-label="sale.name">
                  <img
                    v-if="sale.banner_image_url"
                    :src="sale.banner_image_url"
                    :alt="sale.name"
                    class="h-full w-full object-cover"
                    loading="lazy"
                  />
                  <span v-else class="absolute inset-0 flex items-center justify-center bg-[#161618] text-[var(--gs-color-text-muted)] text-xs">
                    {{ t('seasonalSales.noBanner') }}
                  </span>
                </NuxtLink>
                <ComicBadge
                  v-if="sale.discount_type === 'percentage'"
                  variant="primary"
                  class="absolute left-3 top-3 shadow"
                >
                  -{{ saleDiscountPercent(sale) }}%
                </ComicBadge>
                <ComicBadge
                  v-if="isSaleActive(sale)"
                  variant="cream"
                  class="absolute left-3 top-12 shadow text-[10px]"
                >
                  {{ t('seasonalSales.active') }}
                </ComicBadge>
              </div>
            </template>
            <NuxtLink :to="`/seasonal-sales/${sale.slug}`" class="ds-card-title line-clamp-1">{{ sale.name }}</NuxtLink>
            <template #footer>
              <div class="ds-card-footer">
                <div class="ds-price-block">
                  <span class="text-[10px] text-[var(--gs-color-text-muted)] uppercase tracking-wider">
                    {{ t('seasonalSales.period') }}
                  </span>
                  <span class="text-sm font-semibold text-[var(--gs-color-text)] block">
                    {{ formatEventDate(sale.starts_at) }} &ndash; {{ formatEventDate(sale.ends_at) }}
                  </span>
                </div>
                <ComicButton variant="primary" size="sm" class="w-full" :to="`/seasonal-sales/${sale.slug}`">
                  {{ t('seasonalSales.viewGame') }}
                </ComicButton>
              </div>
            </template>
          </HalftoneCard>
        </div>
      </section>

      <!-- GAMES UNDER RP 90.000 -->
      <section v-if="budgetGames.length" class="store-section budget-games-section">
  <div class="steam-section-heading budget-games-heading">
    <h2>{{ t('under90k') }}</h2>
    <div class="budget-filter-controls" role="group" aria-label="Budget filter">
      <button type="button" class="explore-tab" :class="{ 'is-active': selectedBudgetFilter === 90000 }" :aria-pressed="selectedBudgetFilter === 90000" data-home-budget="90000" @click="selectedBudgetFilter = 90000; budgetIndex = 0">{{ exploreCopy.budget.group90 }}</button>
      <button type="button" class="explore-tab" :class="{ 'is-active': selectedBudgetFilter === 40000 }" :aria-pressed="selectedBudgetFilter === 40000" data-home-budget="40000" @click="selectedBudgetFilter = 40000; budgetIndex = 0">{{ exploreCopy.budget.group40 }}</button>
    </div>
    <ComicButton class="section-cta" data-section-cta="budget-games" variant="primary" size="sm" to="/budget-games">BUDGET GAMES</ComicButton>
  </div>
  <div class="home-carousel-block">
    <div class="home-carousel-shell">
      <button type="button" class="home-carousel-arrow" :aria-label="t('previousBudgetGames')" @click="budgetIndex = (budgetIndex - 1 + budgetGames.length) % budgetGames.length">&lsaquo;</button>
      <div class="budget-games-row home-carousel-track">
        <HalftoneCard v-for="game in visibleCarouselItems(budgetGames, budgetIndex, 5)" :key="game.id" class="ds-game-card budget-game-card">
          <template #media>
            <NuxtLink :to="`/games/${game.slug}`" class="ds-card-media-link" :aria-label="game.name">
              <img v-if="game.header_image_url || game.cover_image_url" :src="game.header_image_url || game.cover_image_url" :alt="game.name" loading="lazy" />
              <span v-else class="ds-card-title">{{ game.name }}</span>
            </NuxtLink>
            <GameRibbon :game="game" />
            <ComicBadge v-if="hasDiscount(game)" class="ds-card-badge" variant="primary">-{{ discountPercent(game) }}%</ComicBadge>
            <ComicBadge v-else-if="game.is_free" class="ds-card-badge" variant="black">{{ t('freeToPlay') }}</ComicBadge>
          </template>
          <NuxtLink :to="`/games/${game.slug}`" class="ds-card-title">{{ game.name }}</NuxtLink>
          <template #footer>
            <div class="ds-card-footer">
              <div class="ds-price-block">
                <strong v-if="game.is_free" class="ds-free-price">{{ t('freeToPlay') }}</strong>
                <template v-else-if="hasDiscount(game)">
                  <span class="ds-price-stack">
                    <del>{{ formatRupiah(basePrice(game)) }}</del>
                    <strong>{{ formatRupiah(effectivePrice(game)) }}</strong>
                  </span>
                </template>
                <strong v-else class="ds-regular-price">{{ formatRupiah(basePrice(game)) }}</strong>
              </div>
              <ComicButton class="ds-card-cta" variant="primary" size="sm" :to="`/games/${game.slug}`">{{ t('gameDetail.addToCart') }}</ComicButton>
            </div>
          </template>
        </HalftoneCard>
      </div>
      <button type="button" class="home-carousel-arrow" :aria-label="t('nextBudgetGames')" @click="budgetIndex = (budgetIndex + 1) % budgetGames.length">&rsaquo;</button>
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
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import ComicBadge from '~/components/comic/ComicBadge.vue'
import ComicButton from '~/components/comic/ComicButton.vue'
import HalftoneCard from '~/components/comic/HalftoneCard.vue'
import { useSlidingTabs } from '~/composables/useSlidingTabs'
import { getBasePrice, getDiscountPercent, getEffectivePrice, hasEarlyAccessTag, hasEffectiveDiscount, isDemoGame } from '~/utils/explore'

const { t } = useLanguage() // Mengatur terjemahan halaman Store
const exploreCopy = useExploreCopy()
useTabKeyboard()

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
  base_price?: number
  effective_price?: number
  seasonal_sale_id?: number
  currency: string
  is_free: boolean
  content_type?: string
  base_game_id?: number | null
  base_game?: {
    id: number
    slug: string
    name?: string
    status?: string
  } | null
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
interface GameEvent {
  id: number
  title: string
  slug: string
  description?: string
  banner_image_url?: string
  start_date: string
  end_date: string
  status: string
}
interface SeasonalSale {
  id: number
  name: string
  slug: string
  description?: string
  banner_image_url?: string
  starts_at: string
  ends_at: string
  status: string
  discount_type: string
  discount_value: number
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
const demoGames = ref<Game[]>([])
const panelIndexes = ref<Record<string, number>>({ franchise: 0, 'early-access': 0, demo: 0 })
const publisherBanners = ref<Slide[]>([])
const activePublisherBanner = computed(() =>
  publisherBanners.value.find(slide => slide.is_active) || null
)

const homepageEvents = ref<GameEvent[]>([])
const homepageSales = ref<SeasonalSale[]>([])

const loading = ref(false)
const errorMessage = ref('')
const selectedIndex = ref(0)
const isFirstMount = ref(true)
const isFeaturedHovered = ref(false)
const isHeroFocusWithin = ref(false)
const isAutoplayPausedByUser = ref(false)
const prefersReducedMotion = ref(false)
const isDocumentVisible = ref(true)
const featuredStage = ref<HTMLElement | null>(null)
let featuredTimer: ReturnType<typeof setInterval> | undefined
let reducedMotionQuery: MediaQueryList | null = null

const isBubbleVisible = computed(() => isFeaturedHovered.value || isHeroFocusWithin.value)

const shouldAutoplay = computed(() =>
  !loading.value &&
  featuredGames.value.length > 1 &&
  !prefersReducedMotion.value &&
  !isAutoplayPausedByUser.value &&
  !isFeaturedHovered.value &&
  !isHeroFocusWithin.value &&
  isDocumentVisible.value
)

const stopFeaturedTimer = () => {
  if (featuredTimer) {
    clearInterval(featuredTimer)
    featuredTimer = undefined
  }
}

const startFeaturedTimer = () => {
  stopFeaturedTimer()
  if (!shouldAutoplay.value) return
  featuredTimer = setInterval(() => {
    if (shouldAutoplay.value) nextFeatured()
  }, 5000)
}

const toggleAutoplay = () => {
  isAutoplayPausedByUser.value = !isAutoplayPausedByUser.value
}

const isAutoplayToggleTarget = (target: EventTarget | null) =>
  target instanceof Element && Boolean(target.closest('.carousel-autoplay-toggle'))

const onFeaturedFocusIn = (event?: FocusEvent) => {
  if (isAutoplayToggleTarget(event?.target ?? null)) {
    isHeroFocusWithin.value = false
    return
  }
  isHeroFocusWithin.value = true
}

const onFeaturedFocusOut = (event: FocusEvent) => {
  const nextTarget = event.relatedTarget as Node | null
  if (
    nextTarget &&
    featuredStage.value?.contains(nextTarget) &&
    !isAutoplayToggleTarget(nextTarget)
  ) return
  isHeroFocusWithin.value = false
}

const onReducedMotionChange = (event: MediaQueryListEvent) => {
  prefersReducedMotion.value = event.matches
}

const handleVisibilityChange = () => {
  isDocumentVisible.value = document.visibilityState !== 'hidden'
}

watch(shouldAutoplay, (active) => {
  if (active) startFeaturedTimer()
  else stopFeaturedTimer()
})

watch(selectedIndex, () => {
  if (shouldAutoplay.value) startFeaturedTimer()
})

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

const isEventActive = (event: GameEvent): boolean => {
  const now = new Date()
  const start = new Date(event.start_date)
  const end = new Date(event.end_date)
  return event.status === 'published' && now >= start && now <= end
}

const isEventUpcoming = (event: GameEvent): boolean => {
  const now = new Date()
  const start = new Date(event.start_date)
  return event.status === 'published' && now < start
}

const isSaleActive = (sale: SeasonalSale): boolean => {
  const now = new Date()
  const start = new Date(sale.starts_at)
  const end = new Date(sale.ends_at)
  return sale.status === 'published' && now >= start && now <= end
}

const saleDiscountPercent = (sale: SeasonalSale): number => {
  if (sale.discount_type === 'percentage') return Number(sale.discount_value)
  return 0
}

const formatEventDate = (value: string): string => {
  if (!value) return ''
  const d = new Date(value)
  if (Number.isNaN(d.getTime())) return ''
  return new Intl.DateTimeFormat(locale.value, {
    day: 'numeric',
    month: 'short',
    year: 'numeric'
  }).format(d)
}

const specialOffers = computed(() =>
  allGames.value.filter(game => hasDiscount(game)).slice(0, 8)
)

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
    ...Array.from({ length: 46 }, (_, index) => index)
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

const calendarMaxPage = computed(() =>
  Math.ceil(calendarFuturePanels.value.length / 5)
)

const calendarVisiblePanels = computed(() => {
  if (calendarPage.value === 0) {
    return calendarPastPanels.value.slice(0, 5)
  }

  const start = (calendarPage.value - 1) * 5
  return calendarFuturePanels.value.slice(start, start + 5)
})

const calendarImageFailures = ref(new Set<number>())

const handleCalendarImageError = (gameId: number) => {
  calendarImageFailures.value = new Set(calendarImageFailures.value)
  calendarImageFailures.value.add(gameId)
}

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
const catalogTabsEl = ref<HTMLElement | null>(null)
const catalogStageEl = ref<HTMLElement | null>(null)
const catalogStageHeight = ref(0)
const { indicatorStyle: catalogTabIndicatorStyle } = useSlidingTabs(catalogTabsEl, selectedCatalogTab)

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

const updateCatalogStageHeight = () => {
  if (!catalogStageEl.value) return
  const layout = catalogStageEl.value.querySelector<HTMLElement>('.catalog-layout')
  if (layout) {
    catalogStageHeight.value = layout.offsetHeight
  }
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
      const price = effectivePrice(game)
      return price > 0 && price < 90000
    })
    .sort((a, b) => effectivePrice(a) - effectivePrice(b))
    .slice(0, 8)
)

const under40Games = computed(() =>
  allGames.value
    .filter(game => {
      if (game.is_free) return false
      const price = effectivePrice(game)
      return price > 0 && price < 40000
    })
    .sort((a, b) => effectivePrice(a) - effectivePrice(b))
    .slice(0, 8)
)

const selectedBudgetFilter = ref(90000)
const budgetGames = computed(() =>
  selectedBudgetFilter.value === 40000
    ? under40Games.value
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

const earlyAccessPanelGames = computed(() =>
  allGames.value.filter(game =>
    (game.content_type || 'full') === 'full' &&
    !isDemoGame(game as any) &&
    hasEarlyAccessTag(game as any)
  )
)

const demoPanelGames = computed(() => {
  const source = demoGames.value.length ? demoGames.value : allGames.value
  return source.filter(game =>
    (game.content_type || '').toLowerCase() === 'demo' &&
    Boolean(game.base_game_id)
  )
})

const panelImage = (game: Game) => game.header_image_url || game.cover_image_url || ''
const panelGenre = (game: Game) =>
  (game.genres || []).map(genre => genre.name).filter(Boolean).slice(0, 2).join(' / ') || t('digitalGame')
const panelIsFree = (game: Game) => Boolean(game.is_free) || effectivePrice(game) <= 0

const homePanels = computed(() => {
  const configs = [
    {
      key: 'franchise',
      title: 'Recommended Franchise',
      ctaKey: 'franchises',
      ctaLabel: 'VIEW FRANCHISES',
      ctaTo: '/franchises',
      actionKind: 'game',
      actionLabel: 'VIEW GAME',
      emptyTitle: 'Franchise data is not available yet',
      emptyText: 'The catalog has no dedicated franchise field, so studio collections are not shown as franchises here. Browse real developer collections on the Franchises page.',
      pool: [] as Game[]
    },
    {
      key: 'early-access',
      title: 'Early Access',
      ctaKey: 'early-access',
      ctaLabel: 'VIEW EARLY ACCESS',
      ctaTo: '/early-access',
      actionKind: 'game',
      actionLabel: 'VIEW GAME',
      emptyTitle: 'No Early Access games available',
      emptyText: 'Published full Early Access games will appear here.',
      pool: earlyAccessPanelGames.value
    },
    {
      key: 'demo',
      title: 'Demo',
      ctaKey: 'demos',
      ctaLabel: 'VIEW DEMOS',
      ctaTo: '/demos',
      actionKind: 'demo',
      actionLabel: 'TRY DEMO',
      emptyTitle: 'No demos available',
      emptyText: 'Published demos with a valid base game will appear here.',
      pool: demoPanelGames.value
    }
  ]

  return configs.map(config => {
    const total = config.pool.length
    const canSlide = total > 3
    const requestedIndex = panelIndexes.value[config.key] || 0
    const index = total ? requestedIndex % total : 0
    const visible = total
      ? Array.from({ length: Math.min(3, total) }, (_, offset) => config.pool[(index + offset) % total])
      : []

    return {
      ...config,
      index,
      total,
      visible,
      canSlide,
      contentKey: loading.value ? 'loading' : `${index}-${total}`,
      rangeLabel: total ? `${index + 1} / ${total}` : '0 / 0',
      announcement: loading.value || !total ? '' : `${index + 1} ${t('panelRangeOf')} ${total}`
    }
  })
})

const slidePanel = (key: string, direction: number) => {
  const panel = homePanels.value.find(item => item.key === key)
  if (!panel || !panel.canSlide) return
  const total = panel.pool.length
  const current = panelIndexes.value[key] || 0
  panelIndexes.value[key] = (current + direction + total) % total
}

const effectivePrice = (game: Game) => getEffectivePrice(game as any)
const basePrice = (game: Game) => getBasePrice(game as any)
const hasDiscount = (game: Game) => hasEffectiveDiscount(game as any)
const discountPercent = (game: Game) => getDiscountPercent(game as any)

const previousFeatured = () => {
  if (!featuredGames.value.length) return
  selectedIndex.value = previousIndex.value
}

const nextFeatured = () => {
  if (!featuredGames.value.length) return
  selectedIndex.value = nextIndex.value
}

const loadHomepage = async () => {
  if (!isFirstMount.value) {
    loading.value = true
  }
  isFirstMount.value = false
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
      query: { limit: 200, sort: 'latest' }
    }),
    apiFetch<GameListResponse>('/demos', {
      query: { limit: 12 }
    }),
    apiFetch<SlideListResponse>('/slides'),
    apiFetch('/game-events'),
    apiFetch('/seasonal-sales')
  ])

  const [
    featuredResult,
    latestResult,
    popularResult,
    allResult,
    demosResult,
    slidesResult,
    eventsResult,
    salesResult
  ] = results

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

  demoGames.value =
    demosResult.status === 'fulfilled'
      ? demosResult.value.data || []
      : []

  homepageEvents.value =
    eventsResult.status === 'fulfilled'
      ? (eventsResult.value.data || [])
      : []

  homepageSales.value =
    salesResult.status === 'fulfilled'
      ? (salesResult.value.data || [])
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
  void loadCommunityReviews()
}
onMounted(() => {
  if (import.meta.client) {
    reducedMotionQuery = window.matchMedia('(prefers-reduced-motion: reduce)')
    prefersReducedMotion.value = reducedMotionQuery.matches
    reducedMotionQuery.addEventListener('change', onReducedMotionChange)
    isDocumentVisible.value = document.visibilityState !== 'hidden'
    document.addEventListener('visibilitychange', handleVisibilityChange)
  }
  loadHomepage()
  nextTick().then(updateCatalogStageHeight)
})

onUnmounted(() => {
  stopFeaturedTimer()
  if (import.meta.client) {
    reducedMotionQuery?.removeEventListener('change', onReducedMotionChange)
    document.removeEventListener('visibilitychange', handleVisibilityChange)
    reducedMotionQuery = null
  }
})
</script>

<style scoped>
.steam-home {
  position: relative;
  isolation: isolate;
  overflow-x: hidden;
  min-height: 100vh;
  background-color: var(--gs-color-background);
  background-image:
    radial-gradient(circle, rgba(42, 43, 46, 0.24) 1.6px, transparent 1.9px),
    linear-gradient(135deg, #ffffff70, transparent 55%);
  background-size: 12px 12px, 100% 100%;
  color: var(--gs-color-text);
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
  background: var(--gs-color-surface-raised);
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
  color: var(--gs-color-text);
  font-family: Impact, "Arial Black", sans-serif;
  font-size: 21px;
  font-weight: 400;
  letter-spacing: .3px;
  text-transform: uppercase;
}

.section-heading a:not(.comic-btn),
.steam-section-heading > a:not(.comic-btn) {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-height: 34px;
  padding: 7px 14px;
  border: 2px solid var(--gs-color-text);
  border-radius: 0;
  color: var(--gs-color-text-on-accent);
  background: var(--gs-color-accent);
  box-shadow: 3px 3px 0 var(--gs-color-text);
  font-family: "Arial Black", Arial, sans-serif;
  font-size: 11px;
  font-weight: 900;
  text-transform: uppercase;
  text-decoration: none;
  transition: transform .2s ease, background .2s ease, box-shadow .2s ease;
}

@media (hover: hover) and (pointer: fine) {
  .section-heading a:not(.comic-btn):hover,
  .steam-section-heading > a:not(.comic-btn):hover {
    color: var(--gs-color-text-on-accent);
    background: var(--gs-color-text);
    box-shadow: 3px 3px 0 var(--gs-color-accent);
    transform: translate(-1px, -1px);
  }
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
  background: var(--gs-color-surface-raised);
  color: var(--gs-color-text);
  border: 2px solid var(--gs-color-border);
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
  border-right: 14px solid var(--gs-color-border);
}

.featured-info-bubble::after {
  top: 26px;
  border-top-width: 10px;
  border-bottom-width: 10px;
  border-right: 12px solid var(--gs-color-text);
}
.info-game-title {
  display: block;
  margin-bottom: 7px;
  color: var(--gs-color-text);
  font-size: 17px;
}
.info-release {
  margin-bottom: 10px;
  color: var(--gs-color-text-muted);
  font-size: 11px;
}
.info-description {
  display: -webkit-box;
  overflow: hidden;
  margin: 0 0 12px;
  color: var(--gs-color-text-muted);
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
  background: var(--gs-color-surface-raised);
  color: var(--gs-color-accent);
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
  background: linear-gradient(135deg, var(--gs-color-surface-raised), var(--gs-color-surface-raised));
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
  background: var(--gs-color-surface-raised);
  border: 1px solid var(--gs-color-text);
  
  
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
    rgba(42, 43, 46, 0.35) 0px,
    rgba(42, 43, 46, 0.35) 2px,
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
  background: linear-gradient(135deg, var(--gs-color-surface-raised), var(--gs-color-surface-raised));
}

.featured-title {
  overflow: hidden;
  color: var(--gs-color-text);
  font-size: 20px;
  font-weight: 700;
  text-decoration: none;
  text-overflow: ellipsis;
}

.featured-title:hover {
  color: var(--gs-color-accent);
}

.review-line {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
  margin-top: 7px;
  color: var(--gs-color-text);
  font-size: 11px;
}

.review-status {
  color: var(--gs-color-accent);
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
  background: var(--gs-color-surface-raised);
}

.media-placeholder {
  display: grid;
  grid-column: 1 / -1;
  grid-row: 1 / -1;
  place-items: center;
  background: var(--gs-color-surface-raised);
  color: var(--gs-color-text-muted);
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
  color: var(--gs-color-accent);
  font-size: 35px;
  font-weight: bold;
}

.feature-ranking strong {
  color: var(--gs-color-accent);
  font-size: 13px;
}

.feature-ranking p {
  margin-top: 3px;
  color: var(--gs-color-text);
  font-size: 12px;
}

.feature-price {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 8px;
  margin-top: 16px;
  color: var(--gs-color-text);
  font-size: 13px;
}

.discount-badge {
  display: inline-block;
  padding: 6px 9px;
  background: var(--gs-color-accent);
  color: var(--gs-color-text-on-accent);
  border: 1px solid var(--gs-color-text);
  border-radius: var(--gs-radius-chip, var(--gs-radius-btn));
  font-size: 15px;
  font-weight: 800;
  transform: skewX(-5deg);
  box-shadow: 2px 2px 0 var(--gs-color-text);
}

.price-stack {
  display: inline-flex;
  flex-direction: row;
  align-items: center;
  gap: 6px;
  padding: 4px 8px;
  text-align: right;
  background: var(--gs-color-surface-raised);
}

.price-stack strong {
  color: var(--gs-color-text);
}

.price-stack strong {
  color: var(--gs-color-text);
  font-size: 12px;
}

.old-price {
  color: var(--gs-color-text-muted);
  font-size: 10px;
  text-decoration: line-through;
}

.free-label {
  color: var(--gs-color-accent);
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
  border: 2px solid var(--gs-color-text);
  background: var(--gs-color-surface-raised);
  box-shadow: 5px 5px 0 var(--gs-color-text);
  cursor: pointer;
}

.side-preview img {
  width: 100%;
  height: 100%;
  object-fit: cover;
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
  border: 2px solid var(--gs-color-text);
  border-radius: 999px;
  color: var(--gs-color-text-on-accent);
  background: var(--gs-color-accent);
  box-shadow: 3px 3px 0 var(--gs-color-text);
  font-size: 30px;
  font-weight: 900;
  line-height: 1;
  text-shadow: none;
  transition: background .2s ease, box-shadow .2s ease;
}

.previous-preview .preview-arrow {
  right: 8px;
}

.previous-preview:hover .preview-arrow {
  background: var(--gs-color-primary-hover);
}

.next-preview .preview-arrow {
  left: 8px;
}

.next-preview:hover .preview-arrow {
  background: var(--gs-color-primary-hover);
}

.carousel-dots {
  display: flex;
  align-items: center;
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
  background: var(--gs-color-surface-muted);
  cursor: pointer;
  transition: width .2s ease, background .2s ease;
}

.carousel-dots .carousel-autoplay-toggle {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 22px;
  margin-left: 6px;
  border: 1px solid var(--gs-color-border);
  border-radius: 999px;
  background: var(--gs-color-surface);
  color: var(--gs-color-text);
  font-size: 9px;
  line-height: 1;
  transition: background .2s ease, border-color .2s ease;
}

.carousel-dots .carousel-autoplay-toggle:hover {
  background: var(--gs-color-surface-muted);
  border-color: var(--gs-color-accent);
}

.discounts-loading {
  min-height: 402px;
  border-radius: var(--gs-radius-card, 14px 20px 14px 22px / 20px 14px 22px 16px);
  background: var(--gs-color-surface-raised);
}

@media (max-width: 1024px) {
  .discounts-loading {
    min-height: 764px;
  }
}

@media (max-width: 600px) {
  .discounts-loading {
    min-height: 1837px;
  }

  .carousel-dots .carousel-autoplay-toggle {
    width: 40px;
    height: 32px;
    font-size: 11px;
  }
}

.carousel-dots button.selected {
  width: 20px;
  height: 7px;
  background: var(--gs-color-accent);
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
  background: linear-gradient(135deg, var(--gs-color-surface-raised), var(--gs-color-surface-raised));
  box-shadow: 0 4px 15px #0005;
}

.discount-card {
  display: block;
  min-width: 0;
  overflow: hidden;
  background: transparent;
  color: var(--gs-color-text);
  text-decoration: none;
}

.discount-image {
  z-index: 0;
  isolation: isolate;
  position: relative;
  height: 210px;
  overflow: visible;
  background: var(--gs-color-surface-raised);
  border: 1px solid var(--gs-color-text);
  
  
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




.deal-label {
  position: absolute;
  top: 7px;
  left: 7px;
  padding: 3px 7px;
  border: 1px solid var(--gs-color-text);
  background: var(--gs-color-accent);
  color: var(--gs-color-text-on-accent);
  font-size: 10px;
  font-weight: 800;
  transform: skewX(-5deg);
  box-shadow: 2px 2px 0 var(--gs-color-text);
}

.discount-info {
  padding: 0 0 10px 10px;
}

.discount-info h3 {
  overflow: hidden;
  color: var(--gs-color-text);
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
  background: var(--gs-color-surface-raised);
  color: var(--gs-color-text);
  text-decoration: none;
  transition: background 0.2s;
}

.release-row:hover {
  background: var(--gs-color-surface-raised);
}

.release-image {
  z-index: 0;
  isolation: isolate;
  position: relative;
  height: 88px;
  overflow: visible;
  background: var(--gs-color-surface-raised);
  border: 1px solid var(--gs-color-text);
  
  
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
  color: var(--gs-color-text);
  font-size: 14px;
}

.release-info p {
  margin-top: 6px;
  color: var(--gs-color-accent);
  font-size: 11px;
}

.release-info span {
  display: block;
  margin-top: 5px;
  color: var(--gs-color-text-muted);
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
  background: var(--gs-color-surface-raised);
  color: var(--gs-color-text);
  text-decoration: none;
}

.popular-image {
  z-index: 0;
  isolation: isolate;
  position: relative;
  height: 170px;
  overflow: visible;
  background: var(--gs-color-surface-raised);
  border: 1px solid var(--gs-color-text);
  
  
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
  color: var(--gs-color-text);
  font-size: 12px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.popular-info p {
  color: var(--gs-color-text-muted);
  font-size: 10px;
}

.popular-info strong {
  font-size: 12px;
}

.empty-section,
.empty-featured {
  padding: 30px;
  background: var(--gs-color-surface-raised);
  color: var(--gs-color-text-muted);
  text-align: center;
  font-size: 12px;
}

.empty-featured h2 {
  margin-bottom: 8px;
  color: var(--gs-color-text);
  font-size: 19px;
}

.empty-featured a {
  display: inline-block;
  margin-top: 12px;
  color: var(--gs-color-accent);
}

.featured-loading {
  display: grid;
  min-height: 482px;
  place-items: center;
  border: 1px solid var(--gs-color-border);
  background: var(--gs-color-surface-raised);
  color: var(--gs-color-accent);
}

@media (max-width: 900px) {
  .featured-loading {
    min-height: 527px;
  }
}

@media (max-width: 600px) {
  .featured-loading {
    min-height: 921px;
  }
}

.no-image {
  display: grid;
  width: 100%;
  height: 100%;
  min-height: 100px;
  place-items: center;
  padding: 16px;
  background: linear-gradient(135deg, var(--gs-color-surface-raised), var(--gs-color-surface-raised));
  color: var(--gs-color-text);
  font-size: 13px;
  text-align: center;
}

.error-message {
  margin-top: 25px;
  padding: 13px;
  border: 1px solid var(--gs-color-danger);
  background: var(--gs-color-surface-muted);
  color: var(--gs-color-text);
  font-size: 12px;
}

/* HOME FEATURE PANELS: RECOMMENDED FRANCHISE, EARLY ACCESS, DEMO */
.home-panel-row {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 20px;
  align-items: stretch;
}

.home-panel {
  position: relative;
  display: flex;
  flex-direction: column;
  width: 100%;
  min-width: 0;
  aspect-ratio: 16 / 19;
  padding: 16px;
  overflow: hidden;
  border: 1.5px solid var(--gs-color-text);
  border-radius: var(--gs-radius-card, 14px 20px 14px 22px / 20px 14px 22px 16px);
  background:
    radial-gradient(rgba(42, 43, 46, 0.1) 0.7px, transparent 0.7px),
    var(--gs-color-surface-raised);
  background-size: 8px 8px, 100% 100%;
  box-shadow: 4px 4px 0 var(--gs-color-text);
  color: var(--gs-color-text);
  box-sizing: border-box;
}

.home-panel-header {
  display: flex;
  flex-shrink: 0;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-bottom: 12px;
  padding-bottom: 10px;
  border-bottom: 1.5px dashed var(--gs-color-border);
}

.home-panel-header h2 {
  margin: 0;
  color: var(--gs-color-text);
  font-family: Impact, "Arial Black", sans-serif;
  font-size: 18px;
  font-weight: 400;
  letter-spacing: .3px;
  line-height: 1.05;
  text-transform: uppercase;
}

.home-panel-header .section-cta {
  flex-shrink: 0;
  white-space: nowrap;
}

.home-panel-body {
  display: flex;
  flex: 1 1 auto;
  min-height: 0;
  flex-direction: column;
  gap: 10px;
}

.panel-content-stage {
  display: flex;
  flex: 1 1 auto;
  min-height: 0;
  flex-direction: column;
  gap: 10px;
}

.panel-swap-enter-active,
.panel-swap-leave-active {
  transition: opacity 180ms ease, transform 180ms ease;
}

.panel-swap-enter-from {
  opacity: 0;
  transform: translateY(4px);
}

.panel-swap-leave-to {
  opacity: 0;
  transform: translateY(-4px);
}

.panel-skeleton-card {
  pointer-events: none;
}

.panel-skeleton-cover {
  flex: 0 0 auto;
  width: 78px;
  height: 92px;
  border-radius: 6px;
  background: var(--gs-color-surface-muted);
}

.panel-skeleton-lines {
  display: flex;
  flex: 1 1 auto;
  min-width: 0;
  flex-direction: column;
  gap: 8px;
}

.panel-skeleton-lines i {
  display: block;
  height: 10px;
  border-radius: 4px;
  background: var(--gs-color-surface-muted);
}

.panel-skeleton-lines i:nth-child(1) {
  width: 78%;
}

.panel-skeleton-lines i:nth-child(2) {
  width: 55%;
}

.panel-skeleton-lines i:nth-child(3) {
  width: 65%;
  margin-top: auto;
}

.panel-game-card {
  display: flex;
  flex: 1 1 0;
  min-height: 0;
  align-items: center;
  gap: 10px;
  padding: 8px;
  border: 1px solid var(--gs-color-border);
  border-radius: 10px 12px 10px 12px;
  background: var(--gs-color-surface);
}

.panel-game-cover {
  position: relative;
  flex: 0 0 auto;
  width: 78px;
  height: 92px;
  overflow: hidden;
  border: 1px solid var(--gs-color-text);
  border-radius: 6px;
  background: var(--gs-color-surface-muted);
}

.panel-game-cover-link {
  display: block;
  width: 100%;
  height: 100%;
}

.panel-game-cover :deep(.game-ribbon) {
  top: 18px;
  left: -40px;
}

.panel-game-cover img {
  display: block;
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.panel-game-cover-fallback {
  display: flex;
  width: 100%;
  height: 100%;
  align-items: center;
  justify-content: center;
  padding: 4px;
  color: var(--gs-color-text-muted);
  font-size: 9px;
  line-height: 1.2;
  text-align: center;
}

.panel-game-info {
  display: flex;
  flex: 1 1 auto;
  min-width: 0;
  min-height: 0;
  flex-direction: column;
  gap: 3px;
}

.panel-game-title {
  display: -webkit-box;
  overflow: hidden;
  color: var(--gs-color-text);
  font-size: 13px;
  font-weight: 800;
  line-height: 1.2;
  text-decoration: none;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
}

.panel-game-title:hover,
.panel-game-title:focus-visible {
  color: var(--gs-color-accent);
}

.panel-game-genre {
  overflow: hidden;
  color: var(--gs-color-text-muted);
  font-size: 10.5px;
  line-height: 1.25;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.panel-game-bottom {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  margin-top: auto;
}

.panel-game-price {
  display: inline-flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 5px;
  font-size: 12px;
  line-height: 1.15;
  white-space: nowrap;
}

.panel-game-price del {
  color: var(--gs-color-text-muted);
  font-size: 10px;
}

.panel-game-price strong {
  color: var(--gs-color-text);
}

.panel-price-free {
  color: var(--gs-color-primary) !important;
}

.panel-game-action {
  flex-shrink: 0;
}

.panel-empty {
  display: flex;
  flex: 1;
  flex-direction: column;
  justify-content: center;
  gap: 8px;
  padding: 18px;
  border: 1.5px dashed var(--gs-color-border);
  border-radius: 10px;
  background: var(--gs-color-surface);
  text-align: center;
}

.panel-empty strong {
  color: var(--gs-color-text);
  font-family: Impact, "Arial Black", sans-serif;
  font-size: 16px;
  letter-spacing: .3px;
  line-height: 1.15;
  text-transform: uppercase;
}

.panel-empty p {
  margin: 0;
  color: var(--gs-color-text-muted);
  font-size: 12px;
  line-height: 1.45;
}

.home-panel-footer {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  margin-top: 12px;
}

.panel-arrow {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 32px;
  height: 32px;
  padding: 0;
  border: 1.5px solid var(--gs-color-text);
  border-radius: 50%;
  color: var(--gs-color-text-on-accent);
  background: var(--gs-color-accent);
  box-shadow: 2px 2px 0 var(--gs-color-text);
  font-size: 20px;
  font-weight: 900;
  line-height: 1;
  cursor: pointer;
  transition: transform .15s ease, background .15s ease;
}

.panel-arrow:focus-visible:not(:disabled) {
  background: var(--gs-color-accent-hover);
  transform: translateY(-1px);
}

.panel-arrow:disabled {
  opacity: 0.45;
  cursor: not-allowed;
  background: var(--gs-color-text-muted);
  color: var(--gs-color-surface);
  box-shadow: 2px 2px 0 var(--gs-color-border);
}

.panel-range {
  color: var(--gs-color-text-muted);
  font-size: 11px;
  font-weight: 700;
  letter-spacing: .04em;
}

.panel-range-live {
  position: absolute;
  width: 1px;
  height: 1px;
  padding: 0;
  margin: -1px;
  overflow: hidden;
  clip: rect(0, 0, 0, 0);
  white-space: nowrap;
  border: 0;
}

@media (hover: hover) and (pointer: fine) {
  .panel-arrow:hover:not(:disabled) {
    background: var(--gs-color-accent-hover);
    transform: translateY(-1px);
  }
}

@media (max-width: 600px) {
  .panel-arrow {
    width: 44px;
    height: 44px;
    font-size: 22px;
  }
}

@media (max-width: 1024px) {
  .home-panel-row {
    grid-template-columns: 1fr;
    justify-items: center;
    gap: 20px;
  }

  .home-panel {
    max-width: 460px;
  }
}

@media (max-width: 480px) {
  .home-panel {
    padding: 13px;
  }

  .home-panel-header h2 {
    font-size: 16px;
  }

  .panel-game-cover {
    width: 70px;
    height: 86px;
  }
}

.calendar-game-image {
  z-index: 0;
  isolation: isolate;
  position: relative;
  width: 100%;
  aspect-ratio: 16 / 9;
  overflow: visible;
  background: var(--gs-color-surface-raised);
  border: 1px solid var(--gs-color-text);
  
  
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
  color: var(--gs-color-text-muted);
  font-size: 10px;
  text-align: center;
}

.calendar-info {
  min-width: 0;
}
.franchise-info h3,
.calendar-info h3 {
  color: var(--gs-color-text);
  font-size: 13px;
}

.franchise-info p,
.calendar-info p {
  color: var(--gs-color-text-muted);
  font-size: 11px;
}

.franchise-info strong {
  color: var(--gs-color-text);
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
  border: 1px solid var(--gs-color-text);
  color: var(--gs-color-text);
  background: var(--gs-color-surface-raised);
  box-shadow: 3px 3px 0 var(--gs-color-text);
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
  color: var(--gs-color-text);
  font-size: 14px;
  font-weight: 700;
}

.calendar-group-heading span {
  display: block;
  margin-top: 3px;
  color: var(--gs-color-text-muted);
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
  background: linear-gradient(160deg, var(--gs-color-surface-raised), var(--gs-color-surface-raised));
}

.calendar-panel-upcoming {
  background: linear-gradient(160deg, var(--gs-color-secondary), var(--gs-color-surface-muted));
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
  color: var(--gs-color-text);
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


.calendar-panel-game span {
  display: flex;
  width: 100%;
  height: 100%;
  align-items: center;
  justify-content: center;
  padding: 5px;
  color: var(--gs-color-text);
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
  color: var(--gs-color-text);
  font-size: 10px;
  font-weight: 700;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.calendar-no-games {
  padding: 8px 0;
  color: var(--gs-color-text-muted);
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
  border: 2px solid var(--gs-color-text);
  border-radius: 0;
  color: var(--gs-color-text-on-accent) !important;
  background: var(--gs-color-accent);
  box-shadow: 3px 3px 0 var(--gs-color-text);
  font-family: "Arial Black", Arial, sans-serif;
  font-size: 11px;
  font-weight: 900;
  text-transform: uppercase;
  text-decoration: none !important;
  transition: transform .2s ease, background .2s ease, box-shadow .2s ease;
}

@media (hover: hover) and (pointer: fine) {
  .section-heading .calendar-explore-button:hover {
    color: var(--gs-color-text-on-accent) !important;
    background: var(--gs-color-text);
    box-shadow: 3px 3px 0 var(--gs-color-accent);
    transform: translate(-1px, -1px);
  }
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
  border: 2px solid var(--gs-color-text);
  border-radius: 999px;
  background: var(--gs-color-accent);
  color: var(--gs-color-text-on-accent);
  box-shadow: 3px 3px 0 var(--gs-color-text);
  font-size: 30px;
  font-weight: 900;
  line-height: 1;
  cursor: pointer;
  transition: background .2s ease, box-shadow .2s ease;
  transform: translateY(-50%);
}

.calendar-panel-row .calendar-nav-arrow:first-child { left: -38px; }
.calendar-panel-row .calendar-nav-arrow:last-child { right: -38px; }

.calendar-nav-arrow:hover:not(:disabled) {
  color: var(--gs-color-text-on-accent);
  background: var(--gs-color-text);
  box-shadow: 4px 4px 0 var(--gs-color-accent);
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
  background: var(--gs-color-surface-muted);
  cursor: pointer;
  transition: width .2s ease, background .2s ease;
}

.calendar-page-capsule.is-active {
  width: 20px;
  height: 7px;
  background: var(--gs-color-accent);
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
  color: var(--gs-color-text);
}

.steam-recommendations-section .section-heading a:not(.comic-btn),
.recommendation-tag-heading > a:not(.comic-btn) {
  color: var(--gs-color-text-on-accent);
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
  color: var(--gs-color-text);
  text-decoration: none;
  background: transparent;
  transition: box-shadow .25s ease;
}

.recommendation-feature-card:hover {
  box-shadow: 4px 4px 0 var(--gs-color-text);
}

.because-played-card {
  transition: transform .2s ease;
}

@media (hover: hover) and (pointer: fine) {
  .because-played-card:hover {
    transform: translateY(-3px);
  }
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
  background: var(--gs-color-surface-raised);
  border: 1px solid var(--gs-color-text);
  
  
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
  background: var(--gs-color-accent);
  color: var(--gs-color-text-on-accent);
  border: 1px solid var(--gs-color-text);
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
  background: var(--gs-color-surface-raised);
  color: var(--gs-color-text);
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
  color: var(--gs-color-text-muted);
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
  border: 2px solid var(--gs-color-text);
  border-radius: 999px;
  background: var(--gs-color-accent);
  color: var(--gs-color-text-on-accent);
  box-shadow: 3px 3px 0 var(--gs-color-text);
  font-size: 30px;
  font-weight: 900;
  line-height: 1;
  cursor: pointer;
  transition: background .2s ease, box-shadow .2s ease;
  transform: translateY(-50%);
}

.recommendation-arrow-left { left: -38px; }
.recommendation-arrow-right { right: -38px; }

.recommendation-arrow:hover {
  color: var(--gs-color-text-on-accent);
  background: var(--gs-color-text);
  box-shadow: 4px 4px 0 var(--gs-color-accent);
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
  background: var(--gs-color-surface-muted);
  cursor: pointer;
  transition: width .2s ease, background .2s ease;
}

.recommendation-dots button.active {
  width: 20px;
  height: 7px;
  background: var(--gs-color-accent);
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
  color: var(--gs-color-text);
  background: transparent;
  text-decoration: none;
  transition: transform .2s ease;
}

.because-played-image {
  width: 100%;
  aspect-ratio: 16 / 9;
  overflow: hidden;
  background: var(--gs-color-surface-raised);
}

.because-played-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 5px;
  min-height: 55px;
  align-content: flex-start;
  padding: 8px;
  border: 1px solid var(--gs-color-text);
  border-top: 0;
  background: var(--gs-color-background);
}

.because-played-tags span {
  padding: 4px 7px;
  border: 1px solid var(--gs-color-text);
  color: var(--gs-color-text);
  background: var(--gs-color-surface-raised);
  box-shadow: 2px 2px 0 var(--gs-color-text);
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
  color: var(--gs-color-text);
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
  border: 2px solid var(--gs-color-text);
  color: var(--gs-color-text);
  text-decoration: none;
  background:
    radial-gradient(rgba(42, 43, 46, 0.1) 0.8px, transparent 0.8px),
    var(--gs-color-background);
  background-size: 6px 6px;
  box-shadow: 6px 6px 0 var(--gs-color-text);
  transition: transform .2s ease, box-shadow .2s ease;
}

@media (hover: hover) and (pointer: fine) {
  .discovery-queue-banner:hover {
    transform: translate(-2px, -2px);
    box-shadow: 8px 8px 0 var(--gs-color-text);
  }
}

.discovery-queue-content span {
  display: block;
  margin-bottom: 7px;
  color: var(--gs-color-text);
  font-family: Impact, "Arial Black", sans-serif;
  font-size: 21px;
  font-weight: 400;
  text-transform: uppercase;
  letter-spacing: .3px;
}



.discovery-queue-action {
  flex-shrink: 0;
  padding: 10px 16px;
  border: 2px solid var(--gs-color-text);
  background: var(--gs-color-accent);
  color: var(--gs-color-text-on-accent);
  box-shadow: 3px 3px 0 var(--gs-color-text);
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
  background: var(--gs-color-surface-raised);
}

.recommendation-tag-heading {
  width: 100%;
  flex-shrink: 0;
}

.recommendation-tag-heading h2 {
  color: var(--gs-color-text);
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
  color: var(--gs-color-text);
  background: transparent;
  text-decoration: none;
  transition: background .2s ease;
}

.recommendation-tag-card:hover .recommendation-tag-image {
  box-shadow: 5px 5px 0 var(--gs-color-text);
}

.recommendation-tag-image {
  width: 100%;
  aspect-ratio: 16 / 9;
  flex-shrink: 0;
  overflow: hidden;
  background: var(--gs-color-surface-raised);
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
  color: var(--gs-color-text);
  font-size: 13px;
  font-weight: 600;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.recommendation-tag-info p {
  overflow: hidden;
  color: var(--gs-color-text-muted);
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
  background: var(--gs-color-accent);
  color: var(--gs-color-text-on-accent);
  border: 1px solid var(--gs-color-text);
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
  background: var(--gs-color-surface-raised);
  white-space: nowrap;
  border-radius: 0;
}

.recommendation-tag-price-bar del {
  color: var(--gs-color-text-muted);
  font-size: 10px;
}

.recommendation-tag-price-bar strong {
  display: inline-flex;
  align-items: center;
  padding: 0;
  background: transparent;
  color: var(--gs-color-text);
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
  background: var(--gs-color-surface-raised);
  color: var(--gs-color-text);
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
  border: 2px solid var(--gs-color-text);
  border-radius: 0;
  color: var(--gs-color-text-on-accent);
  background: var(--gs-color-accent);
  box-shadow: 3px 3px 0 var(--gs-color-text);
  font-family: "Arial Black", Arial, sans-serif;
  font-size: 11px;
  font-weight: 700;
  text-transform: uppercase;
  text-decoration: none;
  transition: transform .2s ease, background .2s ease, box-shadow .2s ease;
}

@media (hover: hover) and (pointer: fine) {
  .recommendation-tag-see-more:hover {
    color: var(--gs-color-text-on-accent);
    background: var(--gs-color-text);
    box-shadow: 3px 3px 0 var(--gs-color-accent);
    transform: translate(-1px, -1px);
  }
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
  color: var(--gs-color-text);
}

.steam-section-heading > a:not(.comic-btn) {
  color: var(--gs-color-text-on-accent);
  font-size: 11px;
  font-weight: 900;
  text-decoration: none;
}
.catalog-tabs {
  position: relative;
  display: flex;
  flex-wrap: wrap;
  gap: 3px;
  margin-bottom: 12px;
  background: var(--gs-color-surface-raised);
}
.catalog-tab-indicator {
  position: absolute;
  z-index: 0;
  left: var(--tab-indicator-left, 0);
  top: var(--tab-indicator-top, 0);
  width: var(--tab-indicator-width, 0);
  height: var(--tab-indicator-height, 0);
  background: var(--gs-color-accent);
  box-shadow: 3px 3px 0 var(--gs-color-primary);
  pointer-events: none;
  transition:
    left 180ms var(--gs-ease),
    top 180ms var(--gs-ease),
    width 180ms var(--gs-ease),
    height 180ms var(--gs-ease);
}
.catalog-tabs button {
  position: relative;
  z-index: 1;
  padding: 11px 15px;
  border: 0;
  color: var(--gs-color-text-muted);
  background: transparent;
  font-size: 13px;
  cursor: pointer;
}
@media (hover: hover) and (pointer: fine) {
  .catalog-tabs button:not(.active):hover {
    color: var(--gs-color-text);
    background: transparent;
    transform: translateY(-1px);
  }
}
.catalog-tabs button.active {
  color: var(--gs-color-text-on-accent);
  background: transparent;
}
.catalog-swap-stage {
  position: relative;
  overflow: hidden;
}
.catalog-swap-enter-active,
.catalog-swap-leave-active {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  transition: opacity 120ms ease, transform 180ms var(--gs-ease);
}
.catalog-swap-enter-from {
  opacity: 0;
  transform: translateY(6px);
}
.catalog-swap-leave-to {
  opacity: 0;
  transform: translateY(-4px);
  pointer-events: none;
}
.popular-new-releases-see-more {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 12px;
  margin-top: 16px;
  padding: 0;
  border: 0;
  color: var(--gs-color-text);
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
  border: 2px solid var(--gs-color-text);
  border-radius: 0;
  color: var(--gs-color-text-on-accent);
  background: var(--gs-color-accent);
  box-shadow: 3px 3px 0 var(--gs-color-text);
  font-family: "Arial Black", Arial, sans-serif;
  font-size: 11px;
  font-weight: 900;
  text-transform: uppercase;
  text-decoration: none;
  transition: transform .2s ease, background .2s ease, box-shadow .2s ease;
}

@media (hover: hover) and (pointer: fine) {
  .popular-new-releases-see-more a:hover {
    color: var(--gs-color-text-on-accent);
    background: var(--gs-color-text);
    box-shadow: 3px 3px 0 var(--gs-color-accent);
    transform: translate(-1px, -1px);
  }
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
  color: var(--gs-color-text);
  background: var(--gs-color-surface-raised);
  text-align: left;
  cursor: pointer;
}
.catalog-game-row:hover,
.catalog-game-row.active {
  border-color: var(--gs-color-accent);
  background: var(--gs-color-surface-raised);
}

.catalog-game-row:hover {
  box-shadow: 4px 4px 0 var(--gs-color-text);
}
.catalog-row-image {
  z-index: 0;
  isolation: isolate;
  position: relative;
  height: 66px;
  overflow: visible;
  background: var(--gs-color-surface-raised);
  border: 1px solid var(--gs-color-text);
  
  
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

.catalog-row-info {
  display: flex;
  min-width: 0;
  flex-direction: column;
  gap: 5px;
}
.catalog-row-info strong {
  overflow: hidden;
  color: var(--gs-color-text);
  font-size: 14px;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.catalog-row-info span,
.catalog-row-info small {
  overflow: hidden;
  color: var(--gs-color-text-muted);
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
  color: var(--gs-color-text-muted);
  font-size: 10px;
}
.catalog-discount {
  padding: 5px;
  color: var(--gs-color-text-on-accent);
  background: var(--gs-color-accent);
  font-weight: 700;
}
.catalog-detail-panel {
  min-width: 0;
  padding: 12px;
  background: var(--gs-color-surface-raised);
}
.catalog-detail-link {
  color: inherit;
  text-decoration: none;
}
.catalog-detail-link h3 {
  margin-bottom: 8px;
  color: var(--gs-color-text);
  font-size: 17px;
}
.catalog-detail-link > p {
  margin: 6px 0;
  color: var(--gs-color-text-muted);
  font-size: 11px;
}
.catalog-rating {
  color: var(--gs-color-accent);
  font-size: 12px;
}
.catalog-rating span {
  color: var(--gs-color-text-muted);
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
  color: var(--gs-color-text-muted);
  background: var(--gs-color-surface-raised);
  border: 1px solid var(--gs-color-border);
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
  color: var(--gs-color-text);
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
  color: var(--gs-color-text);
  background-color: var(--gs-color-text-on-accent);
  background-position: center;
  background-size: cover;
  text-decoration: none;
  transition: filter .2s, transform .2s;
}
.store-category-card span {
  padding: 7px 12px;
  color: var(--gs-color-text);
  background: var(--gs-color-surface-muted);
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
  background: var(--gs-color-surface-raised);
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
  box-shadow: 5px 5px 0 var(--gs-color-text);
}


.developer-game-placeholder {
  display: flex;
  width: 100%;
  height: 100%;
  align-items: center;
  justify-content: center;
  padding: 12px;
  color: var(--gs-color-text);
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
  color: var(--gs-color-text-muted);
  font-size: 10px;
}

.developer-game-price strong {
  color: var(--gs-color-text);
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
  background: var(--gs-color-surface-raised);
  color: var(--gs-color-text);
}

.developer-avatar {
  display: flex;
  grid-column: 2;
  grid-row: 1;
  width: 42px;
  height: 42px;
  align-items: center;
  justify-content: center;
  background: var(--gs-color-surface-raised);
  color: var(--gs-color-text);
  font-size: 19px;
  font-weight: 700;
  text-transform: uppercase;
}

.developer-card-name {
  grid-column: 3;
  grid-row: 1;
  overflow: hidden;
  color: var(--gs-color-text);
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
  border: 1px solid var(--gs-color-border);
  border-radius: 2px;
  background: var(--gs-color-surface-raised);
  color: var(--gs-color-text);
  font-size: 10px;
  font-weight: 600;
  cursor: pointer;
  white-space: nowrap;
}

.developer-card-info button:hover {
  background: var(--gs-color-surface-raised);
}
.community-feature {
  display: grid;
  grid-template-columns: 32px minmax(0, 1.5fr) minmax(250px, 1fr) 32px;
  gap: 10px;
  align-items: stretch;
  background: var(--gs-color-surface-raised);
}
.community-arrow {
  border: 0;
  color: var(--gs-color-text);
  background: transparent;
  font-size: 38px;
  cursor: pointer;
  transition: color .2s ease, background .2s ease;
}
.community-arrow:hover {
  color: var(--gs-color-accent);
  background: var(--gs-color-surface-raised);
}
.community-feature-image {
  display: block;
  min-height: 280px;
  overflow: hidden;
  background: var(--gs-color-surface-raised);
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
  color: var(--gs-color-text);
}
.community-eyebrow {
  color: var(--gs-color-accent);
  font-size: 10px;
  font-weight: 700;
  letter-spacing: .1em;
}
.community-feature-info h3 {
  color: var(--gs-color-text);
  font-size: 19px;
}
.community-feature-info p {
  display: -webkit-box;
  overflow: hidden;
  color: var(--gs-color-text-muted);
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
  color: var(--gs-color-accent);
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
  .catalog-tab-indicator {
    display: none;
  }
  .catalog-tabs button.active {
    color: var(--gs-color-text);
    background: var(--gs-color-surface-raised);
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
  background: var(--gs-color-surface-raised) !important;
}

.discount-price-row .home-price-bar {
  background: var(--gs-color-surface-raised);
  padding: 4px 6px;
}

.discount-price-row .home-price-bar strong {
  color: var(--gs-color-text);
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



@media (hover: hover) and (pointer: fine) {
  .budget-game-card:hover {
    transform: translateY(-3px);
    background: var(--gs-color-surface-raised);
  }
}

.budget-game-image {
  z-index: 0;
  isolation: isolate;
  position: relative;
  width: 100%;
  aspect-ratio: 16 / 9;
  overflow: visible;
  background: var(--gs-color-surface-raised);
  border: 1px solid var(--gs-color-text);
  
  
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

.budget-game-card:hover .budget-game-image img {
  box-shadow: 4px 4px 0 var(--gs-color-text);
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
  color: var(--gs-color-text);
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
  color: var(--gs-color-text);
}

.budget-game-info .home-regular-price {
  align-self: flex-end;
  width: auto;
  padding: 0;
  color: var(--gs-color-text);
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
  background: var(--gs-color-surface-raised) !important;
  border: 0;
  border-radius: 0;
  box-shadow: none;
}

.budget-games-section .budget-game-info .home-regular-price {
  position: static;
  color: var(--gs-color-text);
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
  border: 2px solid var(--gs-color-text);
  border-radius: 999px;
  color: var(--gs-color-text-on-accent);
  background: var(--gs-color-accent);
  box-shadow: 3px 3px 0 var(--gs-color-text);
  font-size: 30px;
  font-weight: 900;
  line-height: 1;
  cursor: pointer;
  transition: transform .2s ease, background .2s ease, box-shadow .2s ease;
  transform: translateY(-50%);
  transition: background .2s ease, box-shadow .2s ease;
}

.home-carousel-arrow:first-child { left: -38px; }
.home-carousel-arrow:last-child { right: -38px; }

.home-carousel-arrow:hover {
  color: var(--gs-color-text-on-accent);
  background: var(--gs-color-text);
  box-shadow: 4px 4px 0 var(--gs-color-accent);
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
  background: var(--gs-color-surface-muted);
  cursor: pointer;
  transition: width .2s ease, background .2s ease;
}

.home-carousel-dot:hover {
  background: var(--gs-color-accent);
}

.home-carousel-dot.active {
  width: 20px;
  height: 7px;
  background: var(--gs-color-accent);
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
  background: var(--gs-color-surface-raised);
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
  border: 2px solid var(--gs-color-text);
  border-radius: 999px;
  background: var(--gs-color-accent);
  color: var(--gs-color-text-on-accent);
  box-shadow: 3px 3px 0 var(--gs-color-text);
  font-family: Arial, sans-serif;
  font-size: 30px;
  font-weight: 900;
  line-height: 1;
  cursor: pointer;
  pointer-events: auto;
}

.community-game-switcher button:hover {
  background: var(--gs-color-text);
  color: var(--gs-color-text-on-accent);
  box-shadow: 4px 4px 0 var(--gs-color-accent);
}

.community-review-navigation button {
  border: 0;
  background: transparent;
  color: var(--gs-color-text);
  cursor: pointer;
  font-size: 15px;
}

.community-review-navigation button:hover {
  color: var(--gs-color-text);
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
  background: var(--gs-color-surface-muted);
  cursor: pointer;
  transition: width .2s ease, background .2s ease;
}

.community-game-pagination button.active {
  width: 20px;
  height: 7px;
  background: var(--gs-color-accent);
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
  background: var(--gs-color-surface-raised);
  color: var(--gs-color-text);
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
  color: var(--gs-color-text);
  font-size: 18px;
  font-weight: 600;
  text-decoration: none;
}

.community-featured-title:hover {
  color: var(--gs-color-accent);
}

.community-review-panel {
  display: flex;
  flex: 1;
  flex-direction: column;
  padding: 14px;
  background: var(--gs-color-surface-raised);
  color: var(--gs-color-text);
}

.community-review-score {
  margin-bottom: 9px;
  color: var(--gs-color-accent);
  font-size: 11px;
  font-weight: 600;
  text-transform: uppercase;
}

.community-review-panel p {
  margin: 0;
  color: var(--gs-color-text);
  font-size: 13px;
  line-height: 1.6;
}

.community-read-review {
  align-self: flex-start;
  margin-top: 8px;
  padding: 0;
  border: 0;
  background: transparent;
  color: var(--gs-color-accent);
  cursor: pointer;
  transition: color .2s ease, transform .2s ease;
  font-size: 12px;
}

@media (hover: hover) and (pointer: fine) {
  .community-read-review:hover {
    color: var(--gs-color-text);
    transform: translateX(2px);
  }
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
  color: var(--gs-color-text);
  font-size: 12px;
}

.community-reviewer-details span,
.community-review-helpful {
  color: var(--gs-color-text-muted);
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
  border-top: 1px solid var(--gs-color-border);
  color: var(--gs-color-text-muted);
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
  background: var(--gs-color-surface-raised);
  color: var(--gs-color-text);
  font-size: 16px;
  cursor: pointer;
}

.community-review-navigation button:hover {
  background: var(--gs-color-surface-raised);
  color: var(--gs-color-text);
}

.community-featured-price {
  display: inline-flex;
  align-self: flex-end;
  align-items: center;
  gap: 6px;
  width: fit-content;
  margin-top: 2px;
  padding: 5px 8px;
  background: var(--gs-color-surface-raised);
  color: var(--gs-color-text);
  font-size: 12px;
  font-weight: 600;
  white-space: nowrap;
}

.community-featured-price del {
  color: var(--gs-color-text-muted);
  font-size: 10px;
}

.community-featured-price strong {
  color: var(--gs-color-text);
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
  background: var(--gs-color-surface-muted);
  cursor: pointer;
  transition: width .2s ease, background .2s ease;
}

.community-game-pagination button.active {
  width: 20px;
  height: 7px;
  background: var(--gs-color-accent);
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

.budget-games-heading {
  flex-wrap: wrap;
}

.budget-games-heading > h2 {
  flex: 1 1 auto;
}

@media (max-width: 750px) {
  .budget-games-heading > h2 {
    order: 1;
  }

  .budget-games-heading > .section-cta {
    order: 2;
    margin-left: auto;
  }

  .budget-games-heading > .budget-filter-controls {
    order: 3;
    width: 100%;
    margin-left: 0;
    justify-content: flex-start;
  }
}

.budget-filter-controls > span {
  color: var(--gs-color-text);
  font-family: "Arial Black", Arial, sans-serif;
  font-size: 13px;
}

.budget-filter-controls a:not(.comic-btn) {
  display: inline-flex;
  flex: 0 0 auto;
  align-items: center;
  justify-content: center;
  width: fit-content;
  min-width: 0;
  min-height: 34px;
  padding: 6px 12px;
  border: 2px solid var(--gs-color-text);
  border-radius: 0;
  color: var(--gs-color-text-on-accent);
  background: var(--gs-color-accent);
  box-shadow: 3px 3px 0 var(--gs-color-text);
  font-family: "Arial Black", Arial, sans-serif;
  font-size: 11px;
  font-weight: 900;
  line-height: 1.2;
  text-transform: uppercase;
  white-space: nowrap;
  text-decoration: none;
  transition: transform .2s ease, background .2s ease, box-shadow .2s ease;
}

@media (hover: hover) and (pointer: fine) {
  .budget-filter-controls a:not(.comic-btn):hover {
    border-color: var(--gs-color-text);
    color: var(--gs-color-text-on-accent);
    background: var(--gs-color-text);
    box-shadow: 3px 3px 0 var(--gs-color-accent);
    transform: translate(-1px, -1px);
  }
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
  border: 2px solid var(--gs-color-text);
  border-radius: 0;
  color: var(--gs-color-text-on-accent) !important;
  background: var(--gs-color-accent) !important;
  box-shadow: 3px 3px 0 var(--gs-color-text);
  font-family: "Arial Black", Arial, sans-serif;
  font-size: 11px;
  font-weight: 900;
  text-transform: uppercase;
  text-decoration: none !important;
  transition: transform .2s ease, background .2s ease, box-shadow .2s ease;
}

@media (hover: hover) and (pointer: fine) {
  .steam-recommendations-section .section-heading .recommendation-explore-button:hover {
    background: var(--gs-color-text) !important;
    color: var(--gs-color-text-on-accent) !important;
    box-shadow: 3px 3px 0 var(--gs-color-accent);
    transform: translate(-1px, -1px);
  }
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


/* Hover gambar lain */

.community-featured-image:hover {
  box-shadow: 4px 4px 0 var(--gs-color-text);
}


/* Speed-Line Reveal untuk Recommended Tag */

/* Gentle Tilt untuk Because You Played */


/* Soft Pop-up untuk Recommended Based */
.recommendation-feature-image {
  transition: transform .3s cubic-bezier(.2, .75, .25, 1);
}


/* Impact panel untuk Recommended Franchise */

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
  transition: box-shadow .3s ease;
}
/* Penyempurnaan hover Browse by Category */
.store-category-card {
  overflow: hidden;
  border: 2px solid var(--gs-color-border);
  border-radius: 12px;
  background-size: 100% auto;
  box-shadow: 3px 3px 0 var(--gs-color-text);
  transition: box-shadow .3s ease;
  transform: none !important;
}

.store-category-card:hover {
  transform: none !important;
  box-shadow: 5px 5px 0 var(--gs-color-text);
}

.store-category-card span {
  border: 1.5px solid var(--gs-color-border);
  border-radius: 7px;
  transition: transform .35s ease;
}

@media (hover: hover) and (pointer: fine) {
  .store-category-card:hover span {
    transform: translateY(4px);
  }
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
  color: var(--gs-color-text) !important;
  background: var(--gs-color-surface-raised) !important;
  border: none !important;
  box-shadow: none !important;
}

/* Perbaikan warna harga saat hover */
.budget-games-section .budget-game-card:hover .budget-game-info .home-price-bar,
.budget-games-section .budget-game-card:hover .budget-game-info .home-regular-price {
  background: var(--gs-color-surface-raised) !important;
  color: var(--gs-color-text) !important;
}
/* Jembatan token: teks di atas aksen (Burgundy/Forest) pakai token teks-di-atas-aksen.
   --manga-on-accent / --gs-color-text-on-accent = Warm Cream (#F2E8D5). */
.section-heading a:not(.comic-btn),
.steam-section-heading > a:not(.comic-btn),
.discount-badge,
.preview-arrow,
.deal-label,
.calendar-nav-arrow,
.home-discount,
.recommendation-arrow,
.discovery-queue-action,
.recommendation-tag-discount,
.recommendation-tag-see-more,
.popular-new-releases-see-more a:not(.comic-btn),
.home-carousel-arrow,
.community-game-switcher button,
.budget-filter-controls a:not(.comic-btn) {
  color: var(--gs-color-text-on-accent);
}

.section-heading .calendar-explore-button,
.steam-recommendations-section .section-heading .recommendation-explore-button {
  color: var(--gs-color-text-on-accent) !important;
}

/* Stage G â€” design-system ds-cards integration.
   Halftone shadow lives outside the card, so converted cards must not clip it
   and keep the HalftoneCard hover lift above the older transform resets. */
.steam-home .ds-game-card {
  background: var(--gs-color-surface);
  overflow: visible;
  display: flex;
  flex-direction: column;
  height: 100%;
  min-width: 0;
}

.ds-game-card :deep(.halftone-card__body) { flex: 1 1 auto; }
@media (hover: hover) and (pointer: fine) {
  .steam-home .ds-game-card:hover { transform: translateY(-3px) !important; }
  .budget-games-section .budget-game-card.ds-game-card:hover { transform: translateY(-3px) !important; }
}

.budget-games-section .budget-game-card.ds-game-card {
  background: var(--gs-color-surface) !important;
  box-shadow: none !important;
}

.steam-recommendations-section .recommendation-feature-card.ds-game-card {
  background: var(--gs-color-surface) !important;
  border: 1px solid var(--gs-color-border) !important;
  box-shadow: none !important;
}

.ds-card-media-link {
  display: block;
  width: 100%;
  height: 100%;
  color: inherit;
  text-decoration: none;
}

.ds-card-media-link img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  display: block;
}

.ds-card-badge {
  position: absolute;
  top: 0.6rem;
  right: 0.6rem;
  z-index: 2;
}

.ds-card-badge--deal {
  right: 0.6rem;
  left: auto;
  top: auto;
  bottom: 0.6rem;
}

.ds-card-title {
  display: block;
  overflow: hidden;
  color: var(--gs-color-text);
  font-family: var(--gs-font-heading);
  font-size: 0.95rem;
  line-height: 1.3;
  text-decoration: none;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.ds-card-title:hover { color: var(--gs-color-accent); }

.ds-card-meta {
  margin-top: 0.2rem;
  color: var(--gs-color-text-muted);
  font-size: 0.78rem;
  letter-spacing: 0.04em;
}

.ds-card-genres {
  display: flex;
  flex-wrap: wrap;
  gap: 0.4rem;
  align-content: flex-start;
  min-height: 1.55rem;
  margin-top: 0.45rem;
}

.ds-card-footer {
  display: flex;
  flex-direction: column;
  gap: 0.55rem;
  width: 100%;
  min-width: 0;
}

.ds-card-cta { align-self: flex-end; }

.ds-price-block {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 0.45rem;
  min-width: 0;
  min-height: 2rem;
}

.ds-price-block--end {
  justify-content: flex-end;
  margin-left: auto;
}

.ds-price-stack {
  display: inline-flex;
  flex-direction: column;
  line-height: 1.2;
}

.ds-price-stack del {
  color: var(--gs-color-text-muted);
  font-size: 0.68rem;
}

.ds-price-stack strong,
.ds-regular-price,
.ds-free-price {
  font-family: var(--gs-font-heading);
  color: var(--gs-color-accent);
  font-size: 0.95rem;
}

.catalog-row-price .ds-price-stack { align-items: flex-end; text-align: right; }

.ds-see-more { align-self: flex-end; }

.store-category-card :deep(.comic-badge) {
  padding: 0.45rem 0.8rem;
  font-size: 0.8rem;
}

/* Preserve the previous fixed media heights on the two sections that did not
   use a 16/9 ratio; HalftoneCard media keeps object-fit: cover. */
.discount-card.ds-game-card :deep(.halftone-card__media) {
  aspect-ratio: auto;
  height: 175px;
}

.franchise-card.ds-game-card :deep(.halftone-card__media) {
  aspect-ratio: auto;
  height: 150px;
}

/* Featured hero keeps its two-column stage inside HalftoneCard. */
.steam-home .featured-card { border-radius: var(--gs-radius-card, 14px 20px 14px 22px / 20px 14px 22px 16px); }
.featured-card :deep(.halftone-card__media) {
  aspect-ratio: auto;
  height: 100%;
  min-height: 460px;
  border-radius: inherit;
}
.featured-card :deep(.halftone-card__body) { padding: 0; min-width: 0; }
.steam-home .featured-card:hover { transform: none; }
.featured-cover { height: 100%; }
.featured-details { height: 100%; box-sizing: border-box; }
.ds-featured-genres {
  display: flex;
  flex-wrap: wrap;
  gap: 0.4rem;
  margin-top: 0.6rem;
}
.featured-details .feature-price { flex-wrap: wrap; }

/* Catalog detail panel inside HalftoneCard. */
.steam-home .catalog-detail-panel { background: var(--gs-color-surface-raised); }
.catalog-detail-panel :deep(.halftone-card__body) { padding: 0.9rem 0.2rem 0.2rem; }
.catalog-detail-panel :deep(.halftone-card__footer) { padding: 0.5rem 0.2rem 0.2rem; }
.steam-home .catalog-detail-panel:hover { transform: none; }

/* Community featured review inside HalftoneCard; switcher arrows unchanged. */
.steam-home .community-featured-review { background: var(--gs-color-surface-raised); padding: 0; }
.community-featured-review :deep(.halftone-card__body) { padding: 0; }
.community-review-layout { padding: 12px; }
.community-game-pagination { padding-bottom: 12px; }
.ds-community-price-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 0.6rem;
}

/* Developer spotlight keeps its compact info grid inside HalftoneCard. */
.developer-spotlight-card :deep(.halftone-card__body) { padding: 0.55rem 0.65rem 0.1rem; }
.developer-spotlight-card :deep(.halftone-card__footer) { padding: 0.35rem 0.65rem 0.75rem; }

/* Stage H â€” hover motion for Browse by Category & Popular New Releases.
   Transform/shadow/border only: no size, position, or carousel changes,
   no darkening overlay, and carousel arrows stay perfectly still. */
.browse-category-section .store-category-card {
  transition: transform 280ms var(--gs-ease, ease), box-shadow 280ms var(--gs-ease, ease), border-color 280ms ease, background-size 450ms var(--gs-ease, ease);
}

.browse-category-section .store-category-card:focus-visible {
  transform: translateY(-4px) !important;
  border-color: var(--gs-color-text);
  background-size: 110% auto;
  box-shadow: 7px 7px 0 rgba(42, 43, 46, 0.25);
}

@media (hover: hover) and (pointer: fine) {
  .browse-category-section .store-category-card:hover {
    transform: translateY(-4px) !important;
    border-color: var(--gs-color-text);
    background-size: 110% auto;
    box-shadow: 7px 7px 0 rgba(42, 43, 46, 0.25);
  }
}

.browse-category-section .store-category-card span {
  transition: transform 280ms var(--gs-ease, ease), background-color 200ms ease, border-color 200ms ease;
}

.browse-category-section .store-category-card:focus-visible span {
  transform: translateY(-2px);
  border-color: var(--gs-color-accent);
}

@media (hover: hover) and (pointer: fine) {
  .browse-category-section .store-category-card:hover span {
    transform: translateY(-2px);
    border-color: var(--gs-color-accent);
  }
}

.popular-new-releases-section .catalog-game-row {
  transition: transform 280ms var(--gs-ease, ease), box-shadow 280ms var(--gs-ease, ease), border-color 200ms ease, background-color 200ms ease;
}

.popular-new-releases-section .catalog-game-row:focus-visible {
  transform: translateY(-2px);
  box-shadow: 5px 5px 0 rgba(42, 43, 46, 0.22);
}

@media (hover: hover) and (pointer: fine) {
  .popular-new-releases-section .catalog-game-row:hover {
    transform: translateY(-2px);
    box-shadow: 5px 5px 0 rgba(42, 43, 46, 0.22);
  }
}

.popular-new-releases-section .catalog-row-image {
  overflow: hidden;
  border-radius: 6px;
}

.popular-new-releases-section .catalog-game-row:focus-visible .catalog-row-image img {
  transform: scale(1.05);
}

@media (hover: hover) and (pointer: fine) {
  .popular-new-releases-section .catalog-game-row:hover .catalog-row-image img {
    transform: scale(1.05);
  }
}

@media (hover: hover) and (pointer: fine) {
  .popular-new-releases-section .catalog-detail-panel:hover {
    transform: translateY(-3px) !important;
  }
}

.steam-home .home-carousel-arrow {
  transition: background-color 200ms ease, box-shadow 200ms ease, color 200ms ease;
}

.steam-home .home-carousel-arrow:focus-visible {
  transform: translateY(-50%) !important;
}

@media (hover: hover) and (pointer: fine) {
  .steam-home .home-carousel-arrow:hover {
    transform: translateY(-50%) !important;
  }
}

@media (prefers-reduced-motion: reduce) {
  .browse-category-section .store-category-card,
  .browse-category-section .store-category-card span,
  .popular-new-releases-section .catalog-game-row,
  .popular-new-releases-section .catalog-row-image img {
    transition: none;
  }

  .browse-category-section .store-category-card:hover,
  .browse-category-section .store-category-card:focus-visible,
  .popular-new-releases-section .catalog-game-row:hover,
  .popular-new-releases-section .catalog-game-row:focus-visible,
  .popular-new-releases-section .catalog-detail-panel:hover,
  .steam-home .ds-game-card:hover,
  .budget-games-section .budget-game-card.ds-game-card:hover {
    transform: none !important;
  }

  .browse-category-section .store-category-card:hover,
  .browse-category-section .store-category-card:focus-visible {
    background-size: 100% auto;
  }

  .popular-new-releases-section .catalog-game-row:hover .catalog-row-image img,
  .popular-new-releases-section .catalog-game-row:focus-visible .catalog-row-image img {
    transform: none;
  }

  .catalog-tab-indicator,
  .catalog-swap-enter-active,
  .catalog-swap-leave-active {
    transition: none;
  }

  .catalog-swap-enter-from,
  .catalog-swap-leave-to {
    transform: none;
  }

  .panel-swap-enter-active,
  .panel-swap-leave-active {
    transition: none;
  }

  .panel-swap-enter-from,
  .panel-swap-leave-to {
    transform: none;
  }
}
</style>