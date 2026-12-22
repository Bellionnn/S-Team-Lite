
<template>
  <div class="min-h-screen bg-[var(--gs-color-background)] text-[var(--gs-color-text)]" style="background-image: radial-gradient(circle, rgba(242,234,217,0.10) 1.6px, transparent 1.9px); background-size: 12px 12px; background-attachment: fixed;">
    <TheHeader />

    <main class="mx-auto w-[calc(100%-40px)] max-w-[1200px] pb-16 pt-7">
      <!-- Catalog title -->
      <div class="mb-6">
        <NuxtLink
          to="/explore"
          data-testid="back-link"
          class="mb-2 inline-flex items-center gap-1 text-xs font-black uppercase tracking-wide text-[var(--gs-color-accent)] hover:underline"
        >
          &larr; {{ exploreCopy.shared.backToExplore }}
        </NuxtLink>
        <h1 class="break-words text-2xl font-black text-[var(--gs-color-text)]">
          {{ catalogTitle }}
        </h1>
        <p class="mt-1 text-sm font-semibold text-[var(--gs-color-text-muted)]">
          {{ exploreCopy.games.desc }}
        </p>
      </div>
      <!-- Main catalog layout -->
      <div class="grid grid-cols-1 gap-6 lg:grid-cols-[minmax(0,1fr)_240px]">

        <!-- Sidebar -->
        <aside ref="filterPanel" tabindex="-1" class="order-2 min-w-0 space-y-1">
<!-- 1. Narrow by Price -->
          <details class="sidebar-accordion group" open>
            <summary class="block w-full cursor-pointer list-none border-2 border-[var(--gs-color-border)] bg-[var(--gs-color-accent)] px-2 py-2 text-[11px] font-black uppercase leading-4 text-[var(--gs-color-text-on-accent)] shadow-[3px_3px_0_var(--gs-color-accent)] transition-all duration-200 hover:bg-[var(--gs-color-accent-hover)] hover:-translate-y-0.5">
              {{ t('narrowByPrice') }}
            </summary>
            <div class="space-y-3 border-x-2 border-b-2 border-[var(--gs-color-border)] bg-[var(--gs-color-surface)] px-2 py-3 text-xs font-semibold text-[var(--gs-color-text-muted)]">
              <div>
                <div class="mb-2 flex justify-between font-black">
                  <span>{{ t('anyPrice') }}</span>
                  <span>{{ formatRupiah(sidebarSelections.maxPrice) }}</span>
                </div>
                <input
                  v-model.number="sidebarSelections.maxPrice"
                  type="range"
                  min="0"
                  max="1000000"
                  step="10000"
                  :aria-label="t('maxPriceLabel')"
                  :aria-valuetext="formatRupiah(sidebarSelections.maxPrice)"
                  class="w-full cursor-pointer accent-[var(--gs-color-accent)]"
                  @change="filters.minPrice = ''; filters.maxPrice = sidebarSelections.maxPrice === 1000000 ? '' : String(sidebarSelections.maxPrice); filters.pricePreset = ''; applyFilters()"
                />
                <div class="mt-1 flex justify-between text-[10px] text-[var(--gs-color-text-muted)]">
                  <span>{{ t('free') }}</span>
                  <span>Rp1.000.000+</span>
                </div>
              </div>

              <select
                v-model="filters.pricePreset"
                :aria-label="t('pricePresetLabel')"
                class="w-full border-2 border-[var(--gs-color-border)] bg-[var(--gs-color-surface-raised)] px-2 py-1.5 text-xs font-bold text-[var(--gs-color-text)] outline-none focus:border-[var(--gs-color-accent)]"
                @change="applyPricePreset"
              >
                <option value="">{{ t('allPrices') }}</option>
                <option value="free">{{ t('freeToPlay') }}</option>
                <option value="paid">{{ t('paidGames') }}</option>
                <option value="under50">{{ t('underPrice50k') }}</option>
                <option value="50to100">{{ t('price50k100k') }}</option>
                <option value="100to250">{{ t('price100k250k') }}</option>
                <option value="over250">{{ t('overPrice250k') }}</option>
              </select>

              <label class="flex cursor-pointer items-center gap-2">
                  <input type="checkbox" v-model="filters.onSale" class="accent-[var(--gs-color-accent)]" @change="applyFilters" />
                  <span>{{ t('discountsEvents') }}</span>
              </label>
              <label class="flex cursor-pointer items-center gap-2">
                  <input :checked="filters.priceType === 'paid'" type="checkbox" class="accent-[var(--gs-color-accent)]" @change="togglePaid" />
                <span>{{ t('hideFreeItems') }}</span>
              </label>
            </div>
</details>
<!-- Rating Filter -->
          <details class="sidebar-accordion group" open>
            <summary class="block w-full cursor-pointer list-none border-2 border-[var(--gs-color-border)] bg-[var(--gs-color-accent)] px-2 py-2 text-[11px] font-black uppercase leading-4 text-[var(--gs-color-text-on-accent)] shadow-[3px_3px_0_var(--gs-color-accent)] transition-all duration-200 hover:bg-[var(--gs-color-accent-hover)] hover:-translate-y-0.5">
              {{ t('catalog.ratingFilter') }}
            </summary>
            <div class="space-y-2 border-x-2 border-b-2 border-[var(--gs-color-border)] bg-[var(--gs-color-surface)] px-2 py-3 text-xs font-semibold text-[var(--gs-color-text-muted)]">
              <label v-for="rating in [4.5, 4.0, 3.5, 3.0, 2.5, 2.0]" :key="rating" class="flex cursor-pointer items-center gap-2">
                <input
                  type="radio"
                  :value="String(rating)"
                  v-model="filters.minRating"
                  class="accent-[var(--gs-color-accent)]"
                  @change="applyFilters"
                />
                <span>{{ rating }}+ {{ t('catalog.stars') }}</span>
              </label>
              <label class="flex cursor-pointer items-center gap-2">
                <input
                  type="radio"
                  value=""
                  v-model="filters.minRating"
                  class="accent-[var(--gs-color-accent)]"
                  @change="applyFilters"
                />
                <span>{{ t('catalog.anyRating') }}</span>
              </label>
            </div>
</details>
<!-- 3. Narrow by Genre -->
           <details class="sidebar-accordion group" open>
            <summary class="block w-full cursor-pointer list-none border-2 border-[var(--gs-color-border)] bg-[var(--gs-color-accent)] px-2 py-2 text-[11px] font-black uppercase leading-4 text-[var(--gs-color-text-on-accent)] shadow-[3px_3px_0_var(--gs-color-accent)] transition-all duration-200 hover:bg-[var(--gs-color-accent-hover)] hover:-translate-y-0.5">
              {{ t('narrowByGenre') }}
            </summary>
            <div class="space-y-2 border-x-2 border-b-2 border-[var(--gs-color-border)] bg-[var(--gs-color-surface)] px-2 py-3">
              <input
                v-model="sidebarSelections.tagSearch"
                type="search"
                :placeholder="t('searchMoreGenres')"
                class="w-full border-2 border-[var(--gs-color-border)] bg-[var(--gs-color-surface-raised)] px-2 py-1.5 text-xs outline-none focus:border-[var(--gs-color-accent)]"
              />
              <div class="max-h-64 space-y-2 overflow-y-auto pr-1 text-xs font-semibold text-[var(--gs-color-text-muted)]">
                <label
                  v-for="genre in genres"
                  v-show="genre.name.toLowerCase().includes(sidebarSelections.tagSearch.toLowerCase()) || optionLabel(genre.slug).toLowerCase().includes(sidebarSelections.tagSearch.toLowerCase())"
                  :key="genre.slug"
                  class="flex cursor-pointer items-center gap-2"
                >
                  <input
                    type="radio"
                    :value="genre.slug"
                    v-model="filters.genre"
                    class="accent-[var(--gs-color-accent)]"
                    @change="applyFilters"
                  />
                  <span>{{ genre.name }}</span>
                </label>
                <label class="flex cursor-pointer items-center gap-2">
                  <input
                    type="radio"
                    value=""
                    v-model="filters.genre"
                    class="accent-[var(--gs-color-accent)]"
                    @change="applyFilters"
                  />
                  <span>{{ t('catalog.allGenres') }}</span>
                </label>
              </div>
            </div>
          </details>
<!-- 4. Narrow by Tag -->
          <details class="sidebar-accordion group" open>
            <summary class="block w-full cursor-pointer list-none border-2 border-[var(--gs-color-border)] bg-[var(--gs-color-accent)] px-2 py-2 text-[11px] font-black uppercase leading-4 text-[var(--gs-color-text-on-accent)] shadow-[3px_3px_0_var(--gs-color-accent)] transition-all duration-200 hover:bg-[var(--gs-color-accent-hover)] hover:-translate-y-0.5">
              {{ t('narrowByTag') }}
            </summary>
            <div class="space-y-2 border-x-2 border-b-2 border-[var(--gs-color-border)] bg-[var(--gs-color-surface)] px-2 py-3">
              <input
                v-model="sidebarSelections.tagSearch"
                type="search"
                :placeholder="t('searchMoreTags')"
                class="w-full border-2 border-[var(--gs-color-border)] bg-[var(--gs-color-surface-raised)] px-2 py-1.5 text-xs outline-none focus:border-[var(--gs-color-accent)]"
              />
              <div class="max-h-64 space-y-2 overflow-y-auto pr-1 text-xs font-semibold text-[var(--gs-color-text-muted)]">
                <label
                  v-for="tag in tags"
                  v-show="tag.name.toLowerCase().includes(sidebarSelections.tagSearch.toLowerCase()) || optionLabel(tag.slug).toLowerCase().includes(sidebarSelections.tagSearch.toLowerCase())"
                  :key="tag.slug"
                  class="flex cursor-pointer items-center gap-2"
                >
                  <input
                    type="radio"
                    :value="tag.slug"
                    v-model="filters.tag"
                    class="accent-[var(--gs-color-accent)]"
                    @change="applyFilters"
                  />
                  <span>{{ tag.name }}</span>
                </label>
                <label class="flex cursor-pointer items-center gap-2">
                  <input
                    type="radio"
                    value=""
                    v-model="filters.tag"
                    class="accent-[var(--gs-color-accent)]"
                    @change="applyFilters"
                  />
                  <span>{{ t('catalog.allTags') }}</span>
                </label>
              </div>
            </div>
           </details>
           <details class="sidebar-accordion group" open>
             <summary class="block w-full cursor-pointer list-none border-2 border-[var(--gs-color-border)] bg-[var(--gs-color-accent)] px-2 py-2 text-[11px] font-black uppercase leading-4 text-[var(--gs-color-text-on-accent)] shadow-[3px_3px_0_var(--gs-color-accent)] transition-all duration-200 hover:bg-[var(--gs-color-accent-hover)] hover:-translate-y-0.5">
               {{ exploreCopy.releases.statusLabel }}
             </summary>
             <div class="space-y-2 border-x-2 border-b-2 border-[var(--gs-color-border)] bg-[var(--gs-color-surface)] px-2 py-3 text-xs font-semibold text-[var(--gs-color-text-muted)]">
               <label class="flex cursor-pointer items-center gap-2">
                 <input type="radio" value="" v-model="filters.releaseStatus" class="accent-[var(--gs-color-accent)]" data-testid="browse-status-all" @change="applyFilters" />
                 <span>{{ exploreCopy.releases.statusAll }}</span>
               </label>
               <label class="flex cursor-pointer items-center gap-2">
                 <input type="radio" value="upcoming" v-model="filters.releaseStatus" class="accent-[var(--gs-color-accent)]" data-testid="browse-status-upcoming" @change="applyFilters" />
                 <span>{{ exploreCopy.releases.statusUpcoming }}</span>
               </label>
               <label class="flex cursor-pointer items-center gap-2">
                 <input type="radio" value="released" v-model="filters.releaseStatus" class="accent-[var(--gs-color-accent)]" data-testid="browse-status-released" @change="applyFilters" />
                 <span>{{ exploreCopy.releases.statusReleased }}</span>
               </label>
             </div>
           </details>
           </aside>

        <!-- Game catalog -->
        <section class="order-1 min-w-0">
      <!-- Search and sorting -->
      <div class="mb-3 store-game-search-bar flex items-center gap-2 border-2 border-[var(--gs-color-border)] bg-[var(--gs-color-surface)] p-2 shadow-[4px_4px_0_var(--gs-color-accent)]">
        <form
          class="flex min-w-0 flex-1 items-center gap-1.5"
          @submit.prevent="applyFilters"
        >
          <input
            v-model="searchInput"
            type="search"
            :placeholder="t('catalog.searchPlaceholder')"
            class="w-[34%] min-w-0 flex-none border-2 border-[var(--gs-color-border)] bg-[var(--gs-color-surface-raised)] px-2 py-1.5 text-xs font-semibold text-[var(--gs-color-text)] outline-none placeholder:text-[var(--gs-color-text-muted)] focus:border-[var(--gs-color-accent)]"
          />

          <ComicButton type="submit" variant="primary" size="sm">
            {{ t('catalog.search') }}
          </ComicButton>
        </form>

        <div class="flex flex-none items-center gap-1.5">
          <label for="game-sort" class="whitespace-nowrap text-[10px] font-black uppercase text-[var(--gs-color-text)]">
            {{ t('catalog.sortBy') }}
          </label>

<select
            id="game-sort"
            v-model="filters.sort"
            class="border-2 border-[var(--gs-color-border)] bg-[var(--gs-color-surface-raised)] px-2 py-1.5 text-[10px] font-bold text-[var(--gs-color-text)] outline-none focus:border-[var(--gs-color-accent)]"
            @change="applyFilters"
          >
            <option value="latest">{{ t('header.newReleases') }}</option>
            <option value="release_date">{{ exploreCopy.releases.sortNewest }}</option>
            <option value="release_date_asc">{{ exploreCopy.releases.sortUpcoming }}</option>
            <option value="popular">{{ t('catalog.mostPopular') }}</option>
            <option value="rating">{{ t('catalog.highestRating') }}</option>
            <option value="price_asc">{{ t('catalog.priceLowHigh') }}</option>
            <option value="price_desc">{{ t('catalog.priceHighLow') }}</option>
            <option value="name">{{ t('catalog.nameAZ') }}</option>
          </select>
        </div>
      </div>

      <!-- Search results information -->
      <div class="mb-5 flex items-stretch gap-1.5">
        <div class="flex min-w-0 flex-1 items-center border-2 border-[var(--gs-color-border)] bg-[var(--gs-color-surface)] px-3 py-2 shadow-[3px_3px_0_var(--gs-color-accent)]">
          <p class="text-[13px] font-semibold leading-5 text-[var(--gs-color-text-muted)]">
              <span aria-live="polite">{{ loading ? t('genres.loading') : errorMessage ? '—' : t('catalog.resultsSummary').replace('{count}', formatNumber(pagination.total)) }}</span>
          </p>
        </div>

        <button
          type="button"
            :aria-label="t('catalog.searchSettings')"
            @click="filterPanel?.focus()"
          :title="t('catalog.searchSettings')"
          class="flex w-12 shrink-0 self-stretch items-center justify-center border-2 border-[var(--gs-color-border)] bg-[var(--gs-color-surface)] text-[var(--gs-color-text)] shadow-[3px_3px_0_var(--gs-color-accent)] transition hover:bg-[var(--gs-color-accent-hover)] hover:text-[var(--gs-color-text-on-accent)]"
        >
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" class="h-5 w-5">
            <circle cx="12" cy="12" r="3" />
            <path d="M19.4 15a1.7 1.7 0 0 0 .34 1.88l.06.06-1.7 1.7-.06-.06a1.7 1.7 0 0 0-1.88-.34 1.7 1.7 0 0 0-1.03 1.56V20h-2.4v-.2a1.7 1.7 0 0 0-1.03-1.56 1.7 1.7 0 0 0-1.88.34l-.06.06-1.7-1.7.06-.06A1.7 1.7 0 0 0 8.4 15a1.7 1.7 0 0 0-1.56-1.03H6v-2.4h.84A1.7 1.7 0 0 0 8.4 10a1.7 1.7 0 0 0-.34-1.88L8 8.06l1.7-1.7.06.06a1.7 1.7 0 0 0 1.88.34A1.7 1.7 0 0 0 12.67 5.2V5h2.4v.2a1.7 1.7 0 0 0 1.03 1.56 1.7 1.7 0 0 0 1.88-.34l.06-.06 1.7 1.7-.06.06A1.7 1.7 0 0 0 19.4 10a1.7 1.7 0 0 0 1.56 1.03h.04v2.4h-.04A1.7 1.7 0 0 0 19.4 15Z" />
          </svg>
        </button>
      </div>

<!-- Active filters -->
          <div
          v-if="filters.genre || filters.tag || filters.priceType || filters.minPrice || filters.maxPrice || filters.minRating || filters.onSale || filters.platform || filters.releaseStatus || filters.developer || filters.publisher || route.query.q"
            class="mb-4 flex flex-wrap items-center gap-2 text-xs"
          >
        <span class="font-bold text-[var(--gs-color-text-muted)]">{{ t('catalog.activeFilters') }}</span>
        <span v-if="route.query.q" class="break-all">{{ route.query.q }}</span>
        <span v-if="filters.minPrice">≥ {{ formatRupiah(Number(filters.minPrice)) }}</span>
        <span v-if="filters.maxPrice">≤ {{ formatRupiah(Number(filters.maxPrice)) }}</span>

            <span
              v-if="filters.genre"
              class="border border-[var(--gs-color-border)] bg-[var(--gs-color-surface)] px-2 py-1 font-bold text-[var(--gs-color-accent)] shadow-[2px_2px_0_var(--gs-color-accent)] rounded-[var(--gs-radius-chip,_var(--gs-radius-btn))]"
            >
              {{ genres.find(g => g.slug === filters.genre)?.name || filters.genre }}
            </span>

            <span
              v-if="filters.tag"
              class="border border-[var(--gs-color-border)] bg-[var(--gs-color-surface)] px-2 py-1 font-bold text-[var(--gs-color-accent)] shadow-[2px_2px_0_var(--gs-color-accent)] rounded-[var(--gs-radius-chip,_var(--gs-radius-btn))]"
            >
              {{ tags.find(t => t.slug === filters.tag)?.name || filters.tag }}
            </span>

            <span
              v-if="filters.priceType"
              class="border border-[var(--gs-color-border)] bg-[var(--gs-color-surface)] px-2 py-1 font-bold text-[var(--gs-color-accent)] shadow-[2px_2px_0_var(--gs-color-accent)] rounded-[var(--gs-radius-chip,_var(--gs-radius-btn))]"
            >
              {{ filters.priceType === 'free' ? t('catalog.freeGames') : t('paidGames') }}
            </span>

            <span
              v-if="filters.onSale"
              class="border border-[var(--gs-color-border)] bg-[var(--gs-color-surface)] px-2 py-1 font-bold text-[var(--gs-color-accent)] shadow-[2px_2px_0_var(--gs-color-accent)] rounded-[var(--gs-radius-chip,_var(--gs-radius-btn))]"
            >
              {{ t('catalog.onSale') }}
            </span>

            <span
              v-if="filters.minRating"
              class="border border-[var(--gs-color-border)] bg-[var(--gs-color-surface)] px-2 py-1 font-bold text-[var(--gs-color-accent)] shadow-[2px_2px_0_var(--gs-color-accent)] rounded-[var(--gs-radius-chip,_var(--gs-radius-btn))]"
            >
              {{ filters.minRating }}+ {{ t('catalog.stars') }}
            </span>

            <span
              v-if="filters.platform"
              class="border border-[var(--gs-color-border)] bg-[var(--gs-color-surface)] px-2 py-1 font-bold text-[var(--gs-color-accent)] shadow-[2px_2px_0_var(--gs-color-accent)] rounded-[var(--gs-radius-chip,_var(--gs-radius-btn))]"
            >
              {{ platformLabel(filters.platform) }}
            </span>

            <span
              v-if="filters.releaseStatus"
              class="border border-[var(--gs-color-border)] bg-[var(--gs-color-surface)] px-2 py-1 font-bold text-[var(--gs-color-accent)] shadow-[2px_2px_0_var(--gs-color-accent)] rounded-[var(--gs-radius-chip,_var(--gs-radius-btn))]"
            >
              {{ filters.releaseStatus === 'upcoming' ? exploreCopy.releases.statusUpcoming : exploreCopy.releases.statusReleased }}
            </span>

            <span
              v-if="filters.developer"
              class="border border-[var(--gs-color-border)] bg-[var(--gs-color-surface)] px-2 py-1 font-bold text-[var(--gs-color-accent)] shadow-[2px_2px_0_var(--gs-color-accent)] rounded-[var(--gs-radius-chip,_var(--gs-radius-btn))]"
            >
              {{ exploreCopy.shared.developer }}: {{ filters.developer }}
            </span>

            <span
              v-if="filters.publisher"
              class="border border-[var(--gs-color-border)] bg-[var(--gs-color-surface)] px-2 py-1 font-bold text-[var(--gs-color-accent)] shadow-[2px_2px_0_var(--gs-color-accent)] rounded-[var(--gs-radius-chip,_var(--gs-radius-btn))]"
            >
              {{ exploreCopy.shared.publisher }}: {{ filters.publisher }}
            </span>

            <ComicButton variant="ghost" size="sm" @click="resetFilters">
              {{ t('catalog.clearAll') }}
            </ComicButton>
          </div>

          <!-- Loading -->
          <div
            v-if="loading"
            class="space-y-2" role="status" :aria-label="t('genres.loading')"
          >
            <div
              v-for="n in 8"
              :key="n"
              class="animate-pulse flex gap-3 border-2 border-[var(--gs-color-border)] bg-[var(--gs-color-surface)] p-3"
            >
              <div class="aspect-video w-1/3 max-w-[184px] bg-[var(--gs-color-surface-muted)]"></div>
              <div class="flex-1 space-y-2 p-3">
                <div class="h-3 rounded bg-[var(--gs-color-surface-muted)]"></div>
                <div class="h-2 w-2/3 rounded bg-[var(--gs-color-surface-muted)]"></div>
              </div>
            </div>
          </div>

          <!-- Error -->
          <div
            v-else-if="errorMessage"
            class="gs-error text-center" role="alert"
          >
            <p class="font-bold text-[var(--gs-color-accent)]">
              {{ t('catalog.failedToLoad') }}
            </p>

            <p class="mt-2 text-sm font-semibold text-[var(--gs-color-text-muted)]">
              {{ errorMessage }}
            </p>

            <button
              type="button"
              class="mt-5 bg-[var(--gs-color-accent)] px-5 py-2 text-sm font-bold text-[var(--gs-color-text-on-accent)] hover:bg-[var(--gs-color-accent-hover)]"
              @click="loadGames"
            >
              {{ t('catalog.tryAgain') }}
            </button>
          </div>

          <!-- Games -->
          <div
            v-else-if="games.length"
            class="steam-search-results flex flex-col gap-1"
          >
            <div v-for="game in games" :key="game.id" class="relative min-w-0">
            <NuxtLink
              :to="`/games/${game.slug}`"
              class="group relative z-0 flex min-w-0 flex-col gap-3 overflow-visible border-2 border-[var(--gs-color-border)] bg-[var(--gs-color-surface)] p-3 shadow-[3px_3px_0_var(--gs-color-accent)] transition-all duration-200 hover:z-50 hover:-translate-x-1 hover:-translate-y-1 hover:bg-[var(--gs-color-surface)] hover:shadow-[7px_7px_0_var(--gs-color-accent)] sm:flex-row sm:items-center sm:gap-4" @mouseenter="startGameHover(game)" @mouseleave="stopGameHover" @click="onGameCardClick(game, $event)"
            >
              <!-- Game image -->
              <div class="relative aspect-video w-full shrink-0 overflow-hidden border-2 border-[var(--gs-color-border)] bg-[var(--gs-color-surface)] sm:w-[184px]">
                <img
                  v-if="game.cover_image_url"
                  :src="game.cover_image_url"
                  :alt="game.name"
                  loading="lazy"
                  class="h-full w-full object-cover"
                />
                <div
                  v-else
                  class="flex h-full items-center justify-center bg-[var(--gs-color-surface)] px-3 text-center text-sm font-black text-[var(--gs-color-text)]"
                >
                  {{ game.name }}
                </div>

                <GameRibbon :game="game" />
                <span
                  v-if="hasDiscount(game)"
                  class="absolute right-1.5 top-1.5 z-[20] border-2 border-[var(--gs-color-border)] bg-[var(--gs-color-accent)] px-2 py-1 text-xs font-black text-[var(--gs-color-text-on-accent)] shadow-[2px_2px_0_var(--gs-color-accent)] rounded-[var(--gs-radius-chip,_var(--gs-radius-btn))]"
                >
                  -{{ discountPercent(game) }}%
                </span>
              </div>

              <!-- Game hover popup -->
              <div
                v-if="hoveredGameId === game.id"
                class="absolute left-[calc(100%+12px)] top-0 z-[100] hidden w-[240px] lg:block border-2 border-[var(--gs-color-border)] bg-[var(--gs-color-surface)] p-3 text-[var(--gs-color-text)] shadow-[5px_5px_0_var(--gs-color-accent)]"
              >
                <span class="absolute right-full top-8 h-0 w-0 border-y-[11px] border-y-transparent border-r-[12px] border-r-[var(--gs-color-border)]"></span>
                <span class="absolute right-full top-[33px] h-0 w-0 border-y-[8px] border-y-transparent border-r-[9px] border-r-[var(--gs-color-surface)]"></span>
                <h3 class="text-base font-black leading-tight text-[var(--gs-color-text)]">
                  {{ game.name }}
                </h3>

                <p class="mt-1 text-[11px] font-semibold text-[var(--gs-color-text-muted)]">
                  {{ t('catalog.releaseDateLabel') }}
                  {{ game.release_date ? formatReleaseDate(game.release_date) : t('catalog.comingSoon') }}
                </p>

                <div class="mt-3 aspect-video w-full overflow-hidden border-2 border-[var(--gs-color-border)] bg-[var(--gs-color-surface)]">
                  <img
                    v-if="getActiveScreenshot(game)"
                    :key="getActiveScreenshot(game)?.id"
                    :src="getActiveScreenshot(game)?.url"
                    :alt="getActiveScreenshot(game)?.caption || game.name"
                    class="h-full w-full object-cover"
                  />
                  <div
                    v-else
                    class="flex h-full items-center justify-center px-4 text-center text-xs text-[var(--gs-color-text-muted)]"
                  >
                    {{ t('catalog.noScreenshots') }}
                  </div>
                </div>

                <div class="mt-3 border-2 border-[var(--gs-color-border)] bg-[var(--gs-color-surface)] px-3 py-2">
                  <p class="text-[11px] font-semibold text-[var(--gs-color-text-muted)]">
                    {{ t('userReviews') }}:
                  </p>

                  <p
                    v-if="game.rating_count > 0"
                    class="mt-1 text-sm font-black text-[var(--gs-color-accent)]"
                  >
                    {{ formatRating(game.rating_average, game.rating_count) }}
                    <span class="font-normal text-[var(--gs-color-text-muted)]">
                    ({{ formatNumber(game.rating_count) }} {{ t('reviews') }})
                    </span>
                  </p>

                  <p v-else class="mt-1 text-sm font-semibold text-[var(--gs-color-text-muted)]">
                    {{ t('noUserReviews') }}
                  </p>
                </div>

                <div class="mt-3">
                  <p class="mb-2 text-[11px] font-semibold text-[var(--gs-color-text-muted)]">
                    {{ t('catalog.userTagsLabel') }}
                  </p>

                  <div v-if="game.tags?.length" class="flex flex-wrap gap-1.5">
                    <span
                      v-for="tag in game.tags"
                      :key="tag.id"
                      class="border border-[var(--gs-color-border)] bg-[var(--gs-color-surface)] px-2 py-1 text-[11px] font-bold text-[var(--gs-color-text)] rounded-[var(--gs-radius-chip,_var(--gs-radius-btn))]"
                    >
                      {{ tag.name }}
                    </span>
                  </div>

                  <p v-else class="text-[11px] text-[var(--gs-color-text-muted)]">
                    {{ t('noTags') }}
                  </p>
                </div>
              </div>

              <!-- Game details -->
              <div class="flex min-w-0 flex-1 flex-col justify-between gap-4">
                <div class="min-w-0">
                  <h3 class="line-clamp-1 text-base font-black text-[var(--gs-color-text)] group-hover:text-[var(--gs-color-accent)]">
                    {{ game.name }}
                  </h3>


                </div>

                <div class="flex flex-wrap items-end gap-2">
                  <div class="min-w-0 flex-auto flex flex-wrap items-center gap-3 text-xs font-semibold text-[var(--gs-color-text-muted)]">
                    <div class="flex flex-wrap items-center gap-2">
                      <span
                        v-for="platform in (game.platforms || [])"
                        :key="platform"
                      >
                        {{ platformLabel(platform) }}
                      </span>
                    </div>

                    <span class="whitespace-nowrap justify-self-start">
                      {{ game.release_date ? formatReleaseDate(game.release_date) : t('catalog.releaseDateTba') }}
                    </span>

                    <span>
                      {{ formatRating(game.rating_average, game.rating_count) }}
                      <template v-if="game.rating_count"> · {{ formatNumber(game.rating_count) }} {{ t('reviews') }}</template>
                    </span>
                  </div>

                  <div class="w-[150px] shrink-0 flex items-center justify-end">
                    <span
                      v-if="game.is_free"
                      class="catalog-free-price"
                    >
                      {{ t('freeToPlay') }}
                    </span>

                    <div
                      v-else-if="hasDiscount(game)"
                      class="flex items-center gap-2"
                    >
                      <span class="border border-[var(--gs-color-border)] bg-[var(--gs-color-accent)] px-2 py-1.5 text-xs font-black text-[var(--gs-color-text-on-accent)] shadow-[2px_2px_0_var(--gs-color-accent)] rounded-[var(--gs-radius-chip,_var(--gs-radius-btn))]">
                        -{{ discountPercent(game) }}%
                      </span>
                      <span class="flex flex-col items-end">
                        <del class="text-[11px] font-semibold text-[var(--gs-color-text-muted)]">
                          {{ formatRupiah(basePriceOf(game)) }}
                        </del>
                        <strong class="text-sm font-black text-[var(--gs-color-text)]">
                          {{ formatRupiah(effectivePriceOf(game)) }}
                        </strong>
                      </span>
                    </div>

                    <span
                      v-else
                      class="text-sm font-black text-[var(--gs-color-text)]"
                    >
                      {{ formatRupiah(effectivePriceOf(game)) }}
                    </span>
                  </div>
                </div>
              </div>
              </NuxtLink>
              <div v-if="game.is_owned" class="absolute top-4 right-4 z-[51] bg-[var(--gs-color-accent)] px-2 py-1 text-xs font-black text-[var(--gs-color-text-on-accent)] border-2 border-[var(--gs-color-text)] shadow-[2px_2px_0_var(--gs-color-text)] rounded-[var(--gs-radius-chip,_var(--gs-radius-btn))]">
                {{ t('owned') }}
              </div>
              <button type="button" class="absolute top-4 left-4 z-[51] h-9 w-9 border-2 border-[var(--gs-color-text)] bg-[var(--gs-color-surface-raised)] text-xl text-[var(--gs-color-accent)] transition-transform duration-200 hover:-translate-y-0.5"
               :disabled="wishlistStore.isLoading || wishlistStore.pending"
               :aria-label="`${wishlistStore.isInWishlist(game.id) ? t('gameDetail.onWishlist') : t('gameDetail.addToWishlist')} · ${game.name}`"
               :aria-pressed="wishlistStore.isInWishlist(game.id)" @click.stop.prevent="wishlistStore.toggleWishlist(game)">
               {{ wishlistStore.isInWishlist(game.id) ? '♥' : '♡' }}
             </button>
            </div>
          </div>
          <!-- Empty -->
          <div
            v-else
            class="border-2 border-[var(--gs-color-border)] bg-[var(--gs-color-surface)] px-5 py-16 text-center shadow-[4px_4px_0_var(--gs-color-accent)]"
          >
            <svg
              class="mx-auto mb-4 h-12 w-12 text-[var(--gs-color-accent)]"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="1.4"
            >
              <circle cx="11" cy="11" r="7" />
              <path d="m20 20-4-4" />
            </svg>

            <h3 class="text-lg font-black text-[var(--gs-color-text)]">
              {{ t('catalog.noGamesFound') }}
            </h3>

            <p class="mt-2 text-sm font-semibold text-[var(--gs-color-text-muted)]">
              {{ t('catalog.noGamesHint') }}
            </p>

            <ComicButton variant="primary" class="mt-5" @click="resetFilters">
              {{ t('catalog.clearFilters') }}
            </ComicButton>
          </div>
          <nav v-if="!loading && !errorMessage && pagination.totalPages > 1" class="mt-6 flex flex-wrap items-center justify-center gap-3 text-sm">
            <ComicButton variant="cream" size="sm" :disabled="pagination.page <= 1" @click="changePage(pagination.page - 1)">{{ t('adminGames.previous') }}</ComicButton>
            {{ t('adminGames.page').replace('{page}', formatNumber(pagination.page)).replace('{total}', formatNumber(pagination.totalPages)) }}
            <ComicButton variant="primary" size="sm" :disabled="pagination.page >= pagination.totalPages" @click="changePage(pagination.page + 1)">{{ t('adminGames.next') }}</ComicButton>
          </nav>

        </section>
      </div>
    </main>

    <TheFooter />
  </div>
</template>

<style scoped>
.store-game-search-bar input { flex: 1; }
@media (max-width: 640px) {
  .store-game-search-bar { flex-direction: column; align-items: stretch; }
  .store-game-search-bar select { flex: 1; min-width: 0; }
}

/* Tampilan label game gratis, disamakan dengan homepage */
.catalog-free-price {
  border-radius: var(--gs-radius-chip, var(--gs-radius-btn));
  display: inline-flex;
  align-items: center;
  width: fit-content;
  padding: 4px 6px;
  background: var(--gs-color-surface-raised);
  color: var(--gs-color-text);
  font-size: 12px;
  font-weight: 600;
}
/* Keadaan terpilih filter sidebar (visual saja, tanpa mengubah filter/event) */
.sidebar-accordion label:has(> input:checked) {
  color: var(--gs-color-accent);
  font-weight: 800;
}

/* Animasi buka-tutup accordion sidebar */
.sidebar-accordion {
  interpolate-size: allow-keywords;
}

.sidebar-accordion::details-content {
  block-size: 0;
  opacity: 0;
  overflow: clip;
  transition:
    block-size 0.35s ease,
    opacity 0.25s ease,
    content-visibility 0.35s allow-discrete;
}

.sidebar-accordion[open]::details-content {
  block-size: auto;
  opacity: 1;
}

.sidebar-accordion > summary::-webkit-details-marker {
  display: none;
}

.sidebar-accordion > summary::after {
  content: "+";
  float: right;
  transition: transform 0.3s ease;
}

.sidebar-accordion[open] > summary::after {
  content: "−";
}

@media (prefers-reduced-motion: reduce) {
  .sidebar-accordion::details-content,
  .sidebar-accordion > summary::after {
    transition: none;
  }
}
</style>
<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import ComicButton from '~/components/comic/ComicButton.vue'
import { getBasePrice, getDiscountPercent, getEffectivePrice, hasEffectiveDiscount } from '~/utils/explore'

interface Genre {
  id: number
  name: string
  slug: string
}

interface GameRequirement {
  platform: string
}

interface GameMedia {
  id: number
  media_type: string
  url: string
  thumbnail_url?: string
  caption?: string
  sort_order?: number
}

interface GameTag {
  id: number
  name: string
  slug: string
}

interface Game {
  id: number
  name: string
  slug: string
  short_description?: string
  release_date?: string | null
  price: number
  discount_price: number
  base_price?: number
  effective_price?: number
  seasonal_sale_id?: number
  currency: string
  is_free: boolean
  content_type?: string
  cover_image_url?: string
  header_image_url?: string
  rating_average: number
  rating_count: number
  genres?: Genre[]
  tags?: GameTag[]
  media?: GameMedia[]
  platforms?: string[]
  requirements?: GameRequirement[]
  is_owned?: boolean
}
interface GameListResponse {
  data: Game[]
  pagination: {
    limit: number
    page: number
    total: number
    total_pages: number
  }
}

interface GenreResponse {
  data: Genre[]
}

const { apiFetch } = useApi()
const { formatRupiah, calcDiscountPercent, locale, formatRating, formatNumber, platformLabel } = useFormat()
const exploreCopy = useExploreCopy()
const effectivePriceOf = (game: Game) => getEffectivePrice(game as any)
const basePriceOf = (game: Game) => getBasePrice(game as any)
const hasDiscount = (game: Game) => hasEffectiveDiscount(game as any)
const discountPercent = (game: Game) => getDiscountPercent(game as any)
const wishlistStore = useWishlistStore()
const { rememberGameCardMorph } = useSharedGameTransition()
const onGameCardClick = (game: Game, event: MouseEvent) => {
  const link = event.currentTarget as HTMLElement | null
  rememberGameCardMorph(game.slug, link?.querySelector('img') || null, event)
}
const filterPanel = ref<HTMLElement | null>(null)
const { t } = useLanguage()
type TranslationKey = Parameters<typeof t>[0]
const route = useRoute()
const router = useRouter()

const games = ref<Game[]>([])
const genres = ref<Genre[]>([])
const tags = ref<GameTag[]>([])
const platforms = ref<string[]>([])
const loading = ref(false)
const errorMessage = ref('')
const searchInput = ref('')
const isFirstMount = ref(true)

const hoveredGameId = ref<number | null>(null)
const activeScreenshotIndex = ref(0)
let screenshotTimer: ReturnType<typeof setInterval> | null = null
let hoverDelayTimer: ReturnType<typeof setTimeout> | null = null

const getGameScreenshots = (game: Game): GameMedia[] => {
  return (game.media || [])
    .filter(item => item.media_type === 'screenshot' && item.url)
    .sort((a, b) => (a.sort_order || 0) - (b.sort_order || 0))
}

const getActiveScreenshot = (game: Game): GameMedia | undefined => {
  const screenshots = getGameScreenshots(game)

  if (!screenshots.length) return undefined

  return screenshots[activeScreenshotIndex.value % screenshots.length]
}

const startGameHover = (game: Game) => {
  if (hoverDelayTimer) clearTimeout(hoverDelayTimer)
  if (screenshotTimer) clearInterval(screenshotTimer)

  hoveredGameId.value = null
  activeScreenshotIndex.value = 0

  hoverDelayTimer = setTimeout(() => {
    hoveredGameId.value = game.id

    const screenshots = getGameScreenshots(game)

    if (screenshots.length > 1) {
      screenshotTimer = setInterval(() => {
        activeScreenshotIndex.value =
          (activeScreenshotIndex.value + 1) % screenshots.length
      }, 1500)
    }
  }, 600)
}

const stopGameHover = () => {
  if (hoverDelayTimer) {
    clearTimeout(hoverDelayTimer)
    hoverDelayTimer = null
  }

  if (screenshotTimer) {
    clearInterval(screenshotTimer)
    screenshotTimer = null
  }

  hoveredGameId.value = null
  activeScreenshotIndex.value = 0
}


// Label tampilan untuk nilai filter; nilai aslinya tetap dipakai untuk query.
const optionLabel = (value: string) => {
  return t(`catalog.option.${value}` as TranslationKey)
}


onBeforeUnmount(() => {
  if (hoverDelayTimer) clearTimeout(hoverDelayTimer)
  if (screenshotTimer) clearInterval(screenshotTimer)
})

// Status pilihan filter pada sidebar
const sidebarSelections = reactive({
  preferences: [] as string[],
  tags: [] as string[],
  types: ['Games'] as string[],
  players: [] as string[],
  features: [] as string[],
  controller: [] as string[],
  accessibility: [] as string[],
  deck: [] as string[],
  vr: [] as string[],
  os: [] as string[],
  languages: ['English'] as string[],
  tagSearch: '',
  languageSearch: '',
  maxPrice: 1000000
})
const filters = reactive({
  genre: '',
  tag: '',
  priceType: '',
  minPrice: '',
  maxPrice: '',
  pricePreset: '',
  minRating: '',
  onSale: false,
  platform: '',
  releaseStatus: '',
  developer: '',
  publisher: '',
  sort: 'latest'
})

const catalogTitle = computed(() => {
  const genreName = genres.value.find(
    genre => genre.slug === filters.genre
  )?.name

  if (genreName) return `${genreName} ${t('catalog.gamesSuffix')}`
  if (route.query.q) return `${t('catalog.searchPrefix')} ${route.query.q}`
  if (filters.pricePreset === 'free') return t('catalog.freeToPlayGames')
  if (filters.pricePreset === 'paid') return t('paidGames')

  return t('catalog.allGames')
})
const pagination = reactive({
  page: 1,
  limit: 24,
  total: 0,
  totalPages: 0
})

const formatReleaseDate = (value: string) => {
  const date = new Date(value)

  if (Number.isNaN(date.getTime())) return t('catalog.releaseDateTba')

  const parts = new Intl.DateTimeFormat(locale.value, {
    day: '2-digit',
    month: 'short',
    year: 'numeric',
    timeZone: 'UTC'
  }).formatToParts(date)

  const day = parts.find(part => part.type === 'day')?.value
  const month = parts.find(part => part.type === 'month')?.value
  const year = parts.find(part => part.type === 'year')?.value

  if (!day || !month || !year) return t('catalog.releaseDateTba')

  return `${day} ${month}, ${year}`
}

const loadGenres = async () => {
  try {
    const [genresRes, tagsRes] = await Promise.all([
      apiFetch<GenreResponse>('/genres'),
      apiFetch<{ data: GameTag[] }>('/tags')
    ])
    genres.value = genresRes.data || []
    tags.value = tagsRes.data || []

    // Collect unique platforms from all games (we'll fetch a sample)
    const gamesRes = await apiFetch<GameListResponse>('/games', { query: { limit: 100 } })
    const platformSet = new Set<string>()
    gamesRes.data.forEach(game => {
      game.platforms?.forEach(p => platformSet.add(p))
    })
    platforms.value = Array.from(platformSet).sort()
  } catch (error) {
    console.error('Gagal memuat data filter:', error)
  }
}

let requestId = 0
const loadGames = async () => {
  const current = ++requestId
  if (!isFirstMount.value) {
    loading.value = true
  }
  isFirstMount.value = false
  errorMessage.value = ''

  try {
    const query: Record<string, string | number | boolean> = {
      page: pagination.page,
      limit: pagination.limit,
      sort: filters.sort
    }

    if (searchInput.value.trim()) {
      query.q = searchInput.value.trim()
    }

    if (filters.genre) {
      query.genre = filters.genre
    }

    if (filters.tag) {
      query.tag = filters.tag
    }

    if (filters.priceType === 'free') {
      query.is_free = true
    } else if (filters.priceType === 'paid') {
      query.is_free = false
    }

    if (filters.minPrice !== '') {
      query.min_price = Number(filters.minPrice)
    }

    if (filters.maxPrice !== '') {
      query.max_price = Number(filters.maxPrice)
    }

    if (filters.minRating !== '') {
      query.min_rating = Number(filters.minRating)
    }

    if (filters.onSale) {
      query.on_sale = true
    }

    if (filters.platform) {
      query.platform = filters.platform
    }

    if (filters.releaseStatus) {
      query.release_status = filters.releaseStatus
    }

    if (filters.developer) {
      query.developer = filters.developer
    }

    if (filters.publisher) {
      query.publisher = filters.publisher
    }

    const response = await apiFetch<GameListResponse>('/games', {
      query
    })

    if (current !== requestId) return
    games.value = response.data || []
    pagination.page = response.pagination.page
    pagination.total = response.pagination.total
    pagination.totalPages = response.pagination.total_pages
  } catch (error: any) {
    if (current !== requestId) return
    console.error('Gagal memuat game:', error)

    errorMessage.value = t('catalog.connectionError')
  } finally {
    if (current === requestId) loading.value = false
  }
}

const togglePaid = () => {
  filters.priceType = filters.priceType === 'paid' ? '' : 'paid'
  return applyFilters()
}

const applyPricePreset = () => {
  filters.priceType = ''
  filters.minPrice = ''
  filters.maxPrice = ''

  switch (filters.pricePreset) {
    case 'free':
      filters.priceType = 'free'
      break
    case 'paid':
      filters.priceType = 'paid'
      break
    case 'under50':
      filters.maxPrice = '49999'
      break
    case '50to100':
      filters.minPrice = '50000'
      filters.maxPrice = '99999'
      break
    case '100to250':
      filters.minPrice = '100000'
      filters.maxPrice = '250000'
      break
    case 'over250':
      filters.minPrice = '250001'
      break
  }

  applyFilters()
}
const updateRouteFromFilters = async () => {
  const query: Record<string, string> = {}

  if (searchInput.value.trim()) {
    query.q = searchInput.value.trim()
  }

  if (filters.genre) {
    query.genre = filters.genre
  }

  if (filters.tag) {
    query.tag = filters.tag
  }

  if (filters.sort !== 'latest') {
    query.sort = filters.sort
  }

  if (filters.priceType === 'free') {
    query.is_free = 'true'
  } else if (filters.priceType === 'paid') {
    query.is_free = 'false'
  }

  if (filters.minPrice !== '') {
    query.min_price = filters.minPrice
  }

  if (filters.maxPrice !== '') {
    query.max_price = filters.maxPrice
  }

  if (filters.minRating !== '') {
    query.min_rating = filters.minRating
  }

  if (filters.onSale) {
    query.on_sale = 'true'
  }

  if (filters.platform) {
    query.platform = filters.platform
  }

  if (filters.releaseStatus) {
    query.release_status = filters.releaseStatus
  }

  if (filters.developer) {
    query.developer = filters.developer
  }

  if (filters.publisher) {
    query.publisher = filters.publisher
  }

  if (pagination.page > 1) {
    query.page = String(pagination.page)
  }

  const target = {
    path: route.path,
    query
  }

  if (router.resolve(target).fullPath === route.fullPath) {
    await loadGames()
    return
  }

  await router.push(target)
}

const applyFilters = async () => {
  pagination.page = 1
  await updateRouteFromFilters()
}

const changePage = async (page: number) => {
  if (page < 1 || page > pagination.totalPages) return

  pagination.page = page
  await updateRouteFromFilters()

  const prefersReducedMotion = import.meta.client
    && window.matchMedia('(prefers-reduced-motion: reduce)').matches
  window.scrollTo({
    top: 0,
    behavior: prefersReducedMotion ? 'auto' : 'smooth'
  })
}

const resetFilters = async () => {
  searchInput.value = ''
  filters.genre = ''
  filters.tag = ''
  filters.priceType = ''
  filters.minPrice = ''
  filters.maxPrice = ''
  filters.pricePreset = ''
  filters.minRating = ''
  filters.onSale = false
  filters.platform = ''
  filters.releaseStatus = ''
  filters.developer = ''
  filters.publisher = ''
  filters.sort = 'latest'

  await applyFilters()
}

const syncFiltersFromRoute = () => {
  const queryValue = (value: unknown): string => {
    if (Array.isArray(value)) return String(value[0] ?? '')
    return typeof value === 'string' ? value : ''
  }

  searchInput.value = queryValue(route.query.q)
  filters.genre = queryValue(route.query.genre)
  filters.tag = queryValue(route.query.tag)
  filters.sort = queryValue(route.query.sort) || 'latest'

  const free = queryValue(route.query.is_free)
  filters.priceType = free === 'true' ? 'free' : free === 'false' ? 'paid' : ''

  filters.minPrice = queryValue(route.query.min_price)
  filters.maxPrice = queryValue(route.query.max_price)
  sidebarSelections.maxPrice = filters.maxPrice ? Number(filters.maxPrice) : 1000000

  filters.minRating = queryValue(route.query.min_rating)
  filters.onSale = queryValue(route.query.on_sale) === 'true'
  filters.platform = queryValue(route.query.platform)
  filters.releaseStatus = queryValue(route.query.release_status)
  filters.developer = queryValue(route.query.developer)
  filters.publisher = queryValue(route.query.publisher)

  if (filters.priceType === 'free') {
    filters.pricePreset = 'free'
  } else if (filters.priceType === 'paid') {
    filters.pricePreset = 'paid'
  } else if (filters.minPrice === '' && filters.maxPrice === '') {
    filters.pricePreset = ''
  } else if (filters.minPrice === '' && filters.maxPrice === '49999') {
    filters.pricePreset = 'under50'
  } else if (filters.minPrice === '50000' && filters.maxPrice === '99999') {
    filters.pricePreset = '50to100'
  } else if (filters.minPrice === '100000' && filters.maxPrice === '250000') {
    filters.pricePreset = '100to250'
  } else if (filters.minPrice === '250001' && filters.maxPrice === '') {
    filters.pricePreset = 'over250'
  } else {
    filters.pricePreset = ''
  }

  pagination.page = Math.max(1, Number(queryValue(route.query.page)) || 1)
}

onMounted(async () => {
  void wishlistStore.fetchWishlist()
  syncFiltersFromRoute()
  await Promise.all([loadGenres(), loadGames()])
})

watch(() => route.fullPath, async () => {
  syncFiltersFromRoute()
  await loadGames()
})</script>
