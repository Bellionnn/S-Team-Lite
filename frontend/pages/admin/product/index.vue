<template>
  <div class="admin-games min-h-screen flex">
    <AdminSidebar />

    <div class="flex-1 min-w-0 flex flex-col">
      <header class="admin-topbar">
        <div>
          <div class="text-[10px] text-[var(--gs-color-secondary)] font-extrabold tracking-[1.7px]">{{ t('admin.controlPanel') }}</div>
          <h1 class="text-header-title">{{ t('dashboard.games') }}</h1>
          <p class="text-header-subtitle">{{ t('adminGames.description') }}</p>
        </div>

        <ComicButton variant="primary" @click="openCreateModal">
          + {{ t('adminGames.add') }}
        </ComicButton>
      </header>

      <main class="w-full max-w-[1600px] mx-auto px-9 py-[30px] space-y-6">
        <section class="grid grid-cols-1 sm:grid-cols-3 gap-4">
          <div class="admin-stat rounded-sm p-5">
          <p class="text-[10px] uppercase tracking-[0.9px] font-extrabold text-[var(--gs-color-text-muted)]">{{ t('adminGames.total') }}</p>
            <p class="text-[25px] font-normal font-[Impact] text-[var(--gs-color-text)] mt-2">{{ pagination.total }}</p>
          <p class="text-[11px] text-[var(--gs-color-text-muted)] mt-1">{{ t('adminGames.inCatalog') }}</p>
          </div>
          <div class="admin-stat rounded-sm p-5">
          <p class="text-[10px] uppercase tracking-[0.9px] font-extrabold text-[var(--gs-color-text-muted)]">{{ t('adminGames.published') }}</p>
            <p class="text-[25px] font-normal font-[Impact] text-[var(--gs-color-text)] mt-2">{{ statusCounts.published }}</p>
          <p class="text-[11px] text-[var(--gs-color-text-muted)] mt-1">{{ t('adminGames.visible') }}</p>
          </div>
          <div class="admin-stat rounded-sm p-5">
          <p class="text-[10px] uppercase tracking-[0.9px] font-extrabold text-[var(--gs-color-text-muted)]">{{ t('adminGames.draft') }}</p>
            <p class="text-[25px] font-normal font-[Impact] text-[var(--gs-color-text)] mt-2">{{ statusCounts.draft }}</p>
          <p class="text-[11px] text-[var(--gs-color-text-muted)] mt-1">{{ t('adminGames.unpublished') }}</p>
          </div>
        </section>

        <section class="admin-panel rounded-sm overflow-hidden">
          <div class="px-[22px] py-5 border-b border-[var(--gs-color-border)] bg-[var(--gs-color-surface)] flex flex-col lg:flex-row lg:items-center justify-between gap-4">
            <div>
            <h2 class="text-[17px] font-normal text-[var(--gs-color-text)]">{{ t('admin.catalog') }}</h2>
            <p class="text-xs text-[var(--gs-color-text-muted)] mt-1">{{ t('adminGames.description') }}</p>
            </div>

            <div class="flex flex-col sm:flex-row gap-2">
              <input
                v-model="searchQuery"
                @keyup.enter="currentPage = 1; fetchGames()"
                type="search"
              :placeholder="t('adminGames.search')"
                class="admin-input w-full sm:w-64 rounded-lg px-3 py-2.5 text-sm"
              />

              <select
                v-model="statusFilter"
                @change="currentPage = 1; fetchGames()"
                class="admin-input rounded-lg px-3 py-2.5 text-sm"
              >
              <option value="">{{ t('adminOrders.allStatuses') }}</option>
              <option value="published">{{ t('adminGames.published') }}</option>
              <option value="draft">{{ t('adminGames.draft') }}</option>
              <option value="archived">{{ t('adminGames.archived') }}</option>
              </select>

              <select
                v-model="contentTypeFilter"
                @change="currentPage = 1; fetchGames()"
                class="admin-input rounded-lg px-3 py-2.5 text-sm"
              >
                <option value="">{{ t('adminGames.allContentTypes') }}</option>
                <option value="full">{{ t('adminGames.contentTypeFull') }}</option>
                <option value="demo">{{ t('adminGames.contentTypeDemo') }}</option>
              </select>

              <ComicButton variant="primary" size="sm" @click="currentPage = 1; fetchGames()">
              {{ t('catalog.search') }}
              </ComicButton>
            </div>
          </div>

          <div class="overflow-x-auto">
            <table class="w-full text-left min-w-[850px]">
              <thead class="bg-[var(--gs-color-surface-muted)] text-[11px] uppercase tracking-wider text-[var(--gs-color-text)]">
                <tr>
                <th class="px-5 py-4">{{ t('wishlist.gameFallback') }}</th>
                <th class="px-5 py-4">{{ t('gameDetail.developer') }}</th>
                <th class="px-5 py-4">{{ t('genres.genre') }}</th>
                <th class="px-5 py-4">{{ t('adminGames.price') }}</th>
                <th class="px-5 py-4">{{ t('gameCheckout.status') }}</th>
                <th class="px-5 py-4 text-right">{{ t('common.action') }}</th>
                </tr>
              </thead>

              <tbody class="divide-y divide-slate-700/70">
                <tr v-for="game in games" :key="game.id" class="hover:bg-slate-700/30 transition">
                  <td class="px-5 py-4">
                    <div class="flex items-center gap-3 min-w-[240px]">
                      <img
                        v-if="game.cover_image_url"
                        :src="game.cover_image_url"
                        :alt="game.name"
                        class="w-12 h-16 object-cover rounded"
                      />
                      <div v-else class="w-12 h-16 rounded bg-slate-700 flex items-center justify-center text-slate-500 text-xs">
                        {{ t('adminGames.noCover') }}
                      </div>
                      <div class="min-w-0">
                        <p class="font-bold text-sm text-white truncate">{{ game.name }}</p>
                        <p class="text-[11px] text-[var(--gs-color-text-muted)] mt-1">ID #{{ game.id }}</p>
                        <div class="flex flex-wrap items-center gap-1 mt-1">
                          <span v-if="game.is_featured" class="text-[10px] text-amber-300">★ {{ t('slides.featured') }}</span>
                          <span
                            v-if="game.content_type === 'demo'"
                            class="inline-block px-1.5 py-0.5 text-[9px] font-black uppercase bg-[var(--gs-color-accent)] text-[var(--gs-color-text-on-accent)]"
                          >
                            {{ t('adminGames.contentTypeDemo') }}
                          </span>
                        </div>
                        <p v-if="game.content_type === 'demo'" class="text-[10px] text-[var(--gs-color-text-muted)] mt-1 truncate">
                          {{ t('adminGames.baseGameLabel').replace('{name}', game.base_game?.name || '-') }}
                        </p>
                        <p v-else-if="game.demo_name" class="text-[10px] text-[var(--gs-color-text-muted)] mt-1 truncate">
                          {{ t('adminGames.relatedDemo') }}: {{ game.demo_name }}
                        </p>
                      </div>
                    </div>
                  </td>

                  <td class="px-5 py-4 text-sm text-slate-300">{{ game.developer || '-' }}</td>

                  <td class="px-5 py-4">
                    <div class="flex flex-wrap gap-1 max-w-[180px]">
                      <span
                        v-for="genre in (game.genres || []).slice(0, 3)"
                        :key="genre.id"
                        class="px-2 py-1 rounded bg-slate-700 text-[10px] text-sky-300"
                      >
                        {{ genre.name }}
                      </span>
                      <span v-if="!game.genres?.length" class="text-xs text-slate-500">-</span>
                    </div>
                  </td>

                  <td class="px-5 py-4 whitespace-nowrap">
                  <span v-if="game.is_free" class="text-emerald-400 text-sm font-bold">{{ t('free') }}</span>
                    <div v-else>
                      <div v-if="game.discount_price > 0 && game.price > game.discount_price" class="flex items-center gap-2">
                        <span class="inline-flex items-center justify-center bg-[var(--gs-color-accent)] text-[var(--gs-color-text-on-accent)] text-xs font-extrabold px-2 py-1 rounded-sm">
                          -{{ Math.round(((game.price - game.discount_price) / game.price) * 100) }}%
                        </span>
                        <p class="text-sm font-bold text-emerald-400">
                          {{ formatRupiah(game.discount_price) }}
                        </p>
                      </div>
                      <p v-else-if="!(game.discount_price > 0 && game.price > game.discount_price)" class="text-sm text-white font-semibold">
                        {{ formatRupiah(game.price) }}
                      </p>
                      <p v-if="game.discount_price > 0 && game.price > game.discount_price" class="text-xs text-slate-500 line-through">
                        {{ formatRupiah(game.price) }}
                      </p>
                    </div>
                  </td>

                  <td class="px-5 py-4">
                    <span :class="statusClass(game.status)" class="px-2.5 py-1 rounded-full text-[10px] font-bold uppercase">
                    {{ publicationLabel(game.status) }}
                    </span>
                  </td>

                  <td class="px-5 py-4 text-right whitespace-nowrap">
                    <ComicButton variant="cream" size="sm" @click="openEditModal(game)">
                      {{ t('genres.edit') }}
                    </ComicButton>
                    <ComicButton variant="ghost" size="sm" class="ml-2" @click="openMediaManager(game)">
                      {{ t('adminGames.media') }}
                    </ComicButton>
                    <ComicButton
                      v-if="game.status !== 'published'"
                      variant="primary"
                      size="sm"
                      class="ml-2"
                      @click="deleteGame(game)"
                    >
                      {{ t('genres.delete') }}
                    </ComicButton>
                  </td>
                </tr>

                <tr v-if="!loading && games.length === 0">
                  <td colspan="6" class="px-5 py-16 text-center text-slate-500 text-sm">
                  {{ t('library.noGamesFound') }}
                  </td>
                </tr>

                <tr v-if="loading">
                  <td colspan="6" class="px-5 py-16 text-center text-sky-300 text-sm">
                  {{ t('adminGames.loading') }}
                  </td>
                </tr>
              </tbody>
            </table>
          </div>

          <div class="p-4 border-t border-[var(--gs-color-border)] flex items-center justify-between gap-3">
            <p class="text-xs text-slate-400">
              {{ t('adminGames.page').replace('{page}', String(pagination.page)).replace('{total}', String(Math.max(pagination.total_pages, 1))) }}
              <span class="text-slate-600">·</span>
              {{ pagination.total }} {{ (pagination.total === 1 ? t('wishlist.gameFallback') : t('admin.games')).toLowerCase() }}
            </p>
            <div class="flex gap-2">
              <ComicButton
                variant="cream"
                size="sm"
                @click="changePage(-1)"
                :disabled="currentPage <= 1 || loading"
              >
                {{ t('adminGames.previous') }}
              </ComicButton>
              <ComicButton
                variant="primary"
                size="sm"
                @click="changePage(1)"
                :disabled="currentPage >= pagination.total_pages || loading"
              >
                {{ t('adminGames.next') }}
              </ComicButton>
            </div>
          </div>
        </section>
      </main>
    </div>

    <div
      v-if="modalOpen"
      class="fixed inset-0 z-50 bg-[rgba(42,43,46,0.75)] backdrop-blur-sm flex items-center justify-center p-3 md:p-6"
      @click.self="closeGameModal"
    >
      <section ref="gameModalDialog" class="admin-modal w-full max-w-4xl max-h-[94vh] overflow-y-auto rounded-sm shadow-2xl" role="dialog" aria-modal="true" :aria-label="isEdit ? t('adminGames.edit') : t('adminGames.new')">
        <div class="sticky top-0 z-10 bg-[var(--gs-color-surface-muted)] border-b-[3px] border-[var(--gs-color-accent)] px-6 py-5 flex items-center justify-between">
          <div>
            <p class="text-[10px] uppercase tracking-[0.2em] text-[var(--gs-color-accent)] font-extrabold">{{ t('genres.catalog') }}</p>
            <h2 class="text-[20px] font-normal text-[var(--gs-color-text)] mt-1">{{ isEdit ? t('adminGames.edit') : t('adminGames.new') }}</h2>
          </div>
          <button @click="closeGameModal" :aria-label="t('profile.cancel')" class="text-[var(--gs-color-accent)] opacity-70 hover:opacity-100 text-2xl">×</button>
        </div>

        <form @submit.prevent="saveGame" class="p-6 space-y-6">
          <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div>
              <label class="admin-label">{{ t('adminGames.name') }} *</label>
              <input v-model="formData.name" required maxlength="200" class="admin-input w-full rounded-lg px-3 py-2.5 text-sm" :placeholder="t('adminGames.name')" />
            </div>
            <div>
              <label class="admin-label">{{ t('genres.slug') }}</label>
              <input v-model="formData.slug" class="admin-input w-full rounded-lg px-3 py-2.5 text-sm" :placeholder="t('adminGames.slugHint')" />
            </div>
            <div>
              <label class="admin-label">{{ t('gameDetail.developer') }}</label>
              <input v-model="formData.developer" class="admin-input w-full rounded-lg px-3 py-2.5 text-sm" :placeholder="t('adminGames.developerName')" />
            </div>
            <div>
              <label class="admin-label">{{ t('gameDetail.publisher') }}</label>
              <input v-model="formData.publisher" class="admin-input w-full rounded-lg px-3 py-2.5 text-sm" :placeholder="t('adminGames.publisherName')" />
            </div>
            <div>
              <label class="admin-label">{{ t('releaseDate') }}</label>
              <input v-model="formData.release_date" type="date" class="admin-input w-full rounded-lg px-3 py-2.5 text-sm" />
            </div>
            <div>
              <label class="admin-label">{{ t('adminGames.status') }}</label>
              <select v-model="formData.status" class="admin-input w-full rounded-lg px-3 py-2.5 text-sm">
                <option value="draft">{{ t('adminGames.draft') }}</option>
                <option value="published">{{ t('adminGames.published') }}</option>
                <option value="archived">{{ t('adminGames.archived') }}</option>
              </select>
            </div>
          </div>

          <div>
            <label class="admin-label">{{ t('adminGames.short') }}</label>
            <textarea v-model="formData.short_description" rows="2" maxlength="500" class="admin-input w-full rounded-lg px-3 py-2.5 text-sm" :placeholder="t('adminGames.shortHint')"></textarea>
          </div>

          <div>
            <label class="admin-label">{{ t('adminGames.full') }}</label>
            <textarea v-model="formData.description" rows="5" class="admin-input w-full rounded-lg px-3 py-2.5 text-sm" :placeholder="t('adminGames.fullHint')"></textarea>
          </div>

          <div class="border-t border-[var(--gs-color-border)] pt-5">
            <h3 class="text-sm font-bold text-white mb-4">{{ t('adminGames.contentType') }}</h3>
            <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
              <div>
                <label class="admin-label" for="game-content-type">{{ t('adminGames.contentType') }}</label>
                <select
                  id="game-content-type"
                  v-model="formData.content_type"
                  :disabled="isEdit"
                  class="admin-input w-full rounded-lg px-3 py-2.5 text-sm disabled:opacity-40"
                >
                  <option value="full">{{ t('adminGames.contentTypeFull') }}</option>
                  <option value="demo">{{ t('adminGames.contentTypeDemo') }}</option>
                </select>
                <p v-if="isEdit" class="text-[11px] text-[var(--gs-color-text-muted)] mt-1">
                  {{ t('adminGames.contentTypeHint') }}
                </p>
              </div>

              <div v-if="formData.content_type === 'demo'">
                <label class="admin-label" for="game-base-game">{{ t('adminGames.mainGame') }} *</label>
                <template v-if="isEdit">
                  <input
                    id="game-base-game"
                    :value="editBaseGameName || (formData.base_game_id ? `#${formData.base_game_id}` : '-')"
                    disabled
                    class="admin-input w-full rounded-lg px-3 py-2.5 text-sm disabled:opacity-40"
                  />
                  <p class="text-[11px] text-[var(--gs-color-text-muted)] mt-1">
                    {{ t('adminGames.mainGameLocked') }}
                  </p>
                </template>
                <template v-else>
                  <select
                    id="game-base-game"
                    v-model="formData.base_game_id"
                    class="admin-input w-full rounded-lg px-3 py-2.5 text-sm"
                  >
                    <option :value="null">{{ t('adminGames.mainGamePlaceholder') }}</option>
                    <option v-for="option in demoBaseGameOptions" :key="option.id" :value="option.id">
                      {{ option.name }}
                    </option>
                  </select>
                  <p v-if="loadingDemoBaseGames" class="text-[11px] text-[var(--gs-color-text-muted)] mt-1">
                    {{ t('adminGames.loadingMainGames') }}
                  </p>
                  <p v-else-if="demoBaseGameOptions.length === 0" class="text-[11px] text-[var(--gs-color-text-muted)] mt-1">
                    {{ t('adminGames.mainGameEmpty') }}
                  </p>
                </template>
              </div>
            </div>
            <p v-if="formData.content_type === 'demo'" class="text-[11px] text-[var(--gs-color-text-muted)] mt-3">
              {{ t('adminGames.demoFreeHint') }}
            </p>
          </div>

          <div class="border-t border-[var(--gs-color-border)] pt-5">
            <h3 class="text-sm font-bold text-white mb-4">{{ t('adminGames.pricing') }}</h3>
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <div>
                <label class="admin-label">{{ t('adminGames.regular') }}</label>
                <input v-model.number="formData.price" type="number" min="0" :disabled="formData.is_free || formData.content_type === 'demo'" class="admin-input w-full rounded-lg px-3 py-2.5 text-sm disabled:opacity-40" />
              </div>
              <div>
                <label class="admin-label">{{ t('adminGames.discount') }}</label>
                <input v-model.number="formData.discount_price" type="number" min="0" :disabled="formData.is_free || formData.content_type === 'demo'" class="admin-input w-full rounded-lg px-3 py-2.5 text-sm disabled:opacity-40" />
              </div>
            </div>
            <div class="flex flex-wrap gap-6 mt-4">
              <label class="flex items-center gap-2 text-sm text-slate-300">
                <input v-model="formData.is_free" type="checkbox" @change="setFreePrice" :disabled="formData.content_type === 'demo'" class="accent-[var(--gs-color-accent)]" />
                {{ t('freeToPlay') }}
              </label>
              <label class="flex items-center gap-2 text-sm text-slate-300">
                <input v-model="formData.is_featured" type="checkbox" class="accent-[var(--gs-color-accent)]" />
                {{ t('featuredGame') }}
              </label>
            </div>
          </div>

          <div class="border-t border-[var(--gs-color-border)] pt-5">
            <h3 class="text-sm font-bold text-white mb-4">{{ t('adminGames.artwork') }}</h3>
            <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
              <div>
                <label class="admin-label">{{ t('adminGames.cover') }}</label>
                <input v-model="formData.cover_image_url" type="url" class="admin-input w-full rounded-lg px-3 py-2.5 text-sm" placeholder="https://..." />
                <img v-if="formData.cover_image_url" :src="formData.cover_image_url" class="mt-3 w-24 h-32 object-cover rounded border border-slate-600" />
              </div>
              <div>
                <label class="admin-label">{{ t('adminGames.header') }}</label>
                <input v-model="formData.header_image_url" type="url" class="admin-input w-full rounded-lg px-3 py-2.5 text-sm" placeholder="https://..." />
                <img v-if="formData.header_image_url" :src="formData.header_image_url" class="mt-3 w-full max-w-xs h-32 object-cover rounded border border-slate-600" />
              </div>
            </div>
          </div>

          <div class="border-t border-[var(--gs-color-border)] pt-5">
            <h3 class="text-sm font-bold text-white mb-4">{{ t('gameDetail.platform') }}</h3>
            <div class="flex flex-wrap gap-x-6 gap-y-3">
              <label v-for="platform in platformOptions" :key="platform.value" class="flex items-center gap-2 text-sm text-slate-300">
                <input v-model="formData.platforms" type="checkbox" :value="platform.value" class="accent-[var(--gs-color-accent)]" />
                {{ platform.label }}
              </label>
            </div>
          </div>

          <div class="border-t border-[var(--gs-color-border)] pt-5">
            <h3 class="text-sm font-bold text-white mb-4">{{ t('genres.genre') }}</h3>
            <div v-if="genres.length" class="grid grid-cols-2 sm:grid-cols-3 gap-3">
              <label v-for="genre in genres" :key="genre.id" class="flex items-center gap-2 text-sm text-slate-300">
                <input v-model="formData.genre_ids" type="checkbox" :value="genre.id" class="accent-[var(--gs-color-accent)]" />
                {{ genre.name }}
              </label>
            </div>
            <p v-else class="text-xs text-slate-500">{{ t('genres.empty') }}</p>
          </div>

          <div class="border-t border-[var(--gs-color-border)] pt-5">
            <h3 class="text-sm font-bold text-white mb-4">{{ t('productDetail.tags').replace(/:$/, '') }}</h3>
            <div v-if="tags.length" class="grid grid-cols-2 sm:grid-cols-3 gap-3">
              <label v-for="tag in tags" :key="tag.id" class="flex items-center gap-2 text-sm text-slate-300">
                <input v-model="formData.tag_ids" type="checkbox" :value="tag.id" class="accent-[var(--gs-color-accent)]" />
                {{ tag.name }}
              </label>
            </div>
            <p v-else class="text-xs text-slate-500">{{ t('noTags') }}</p>
          </div>

          <div class="pt-5 border-t border-[var(--gs-color-border)] flex flex-wrap justify-end gap-3">
            <ComicButton variant="cream" @click="closeGameModal">
              {{ t('profile.cancel') }}
            </ComicButton>
            <ComicButton type="submit" variant="primary" :disabled="saving">
              {{ saving ? t('common.saving') : (isEdit ? t('genres.save') : t('adminGames.create')) }}
            </ComicButton>
          </div>
        </form>
      </section>
    </div>

    <div
      v-if="mediaManagerOpen"
      class="fixed inset-0 z-50 bg-[rgba(42,43,46,0.75)] backdrop-blur-sm flex items-center justify-center p-3 md:p-6"
      @click.self="closeMediaManager"
    >
      <section ref="mediaManagerDialog" class="admin-modal w-full max-w-4xl max-h-[94vh] overflow-y-auto rounded-sm shadow-2xl" role="dialog" aria-modal="true" :aria-label="t('adminGames.mediaManager')">
        <div class="sticky top-0 z-10 bg-[var(--gs-color-surface-muted)] border-b-[3px] border-[var(--gs-color-accent)] px-6 py-5 flex items-center justify-between">
          <div>
            <p class="text-[10px] uppercase tracking-[0.2em] text-[var(--gs-color-accent)] font-extrabold">{{ t('adminGames.mediaManager') }}</p>
            <h2 class="text-[20px] font-normal text-[var(--gs-color-text)] mt-1">{{ mediaGame?.name || '' }}</h2>
          </div>
          <ComicButton variant="cream" size="sm" @click="closeMediaManager">{{ t('profile.cancel') }}</ComicButton>
        </div>

        <div class="px-6 py-5 space-y-8">
          <p v-if="mediaManagerLoading" class="text-sm text-[var(--gs-color-text-muted)]">{{ t('adminGames.loading') }}</p>
          <p v-else-if="mediaManagerError" class="gs-error" role="alert">{{ mediaManagerError }}</p>

          <template v-else>
            <section aria-labelledby="media-manager-title">
              <h3 id="media-manager-title" class="text-sm font-bold text-[var(--gs-color-text)] mb-3">{{ t('adminGames.media') }}</h3>
              <p v-if="!mediaItems.length" class="text-xs text-[var(--gs-color-text-muted)] mb-3">{{ t('adminGames.noMedia') }}</p>
              <ul v-else class="space-y-2 mb-4">
                <li v-for="item in mediaItems" :key="item.id" class="flex items-center gap-3 border border-[var(--gs-color-border)] bg-[var(--gs-color-surface)] px-3 py-2">
                  <img v-if="item.media_type === 'screenshot' || item.media_type === 'cover' || item.media_type === 'header'" :src="item.url" :alt="item.caption || item.media_type" class="h-10 w-16 object-cover border border-[var(--gs-color-border)]" loading="lazy" />
                  <span v-else class="h-10 w-16 grid place-items-center border border-[var(--gs-color-border)] bg-[var(--gs-color-surface-muted)] text-[10px] font-bold uppercase text-[var(--gs-color-text-muted)]">{{ item.media_type }}</span>
                  <span class="min-w-0 flex-1">
                    <strong class="block truncate text-xs text-[var(--gs-color-text)]">{{ item.caption || item.media_type }}</strong>
                    <span class="block truncate text-[11px] text-[var(--gs-color-text-muted)]">{{ item.url }}</span>
                  </span>
                  <ComicButton variant="primary" size="sm" @click="deleteMedia(item)">{{ t('genres.delete') }}</ComicButton>
                </li>
              </ul>

              <form class="grid gap-3 sm:grid-cols-2" @submit.prevent="addMedia">
                <div>
                  <label class="admin-label" for="media-type">Type</label>
                  <select id="media-type" v-model="mediaForm.media_type" class="admin-input w-full px-3 py-2.5 text-sm">
                    <option value="screenshot">Screenshot</option>
                    <option value="trailer">Trailer</option>
                    <option value="cover">Cover</option>
                    <option value="header">Header</option>
                    <option value="other">Other</option>
                  </select>
                </div>
                <div>
                  <label class="admin-label" for="media-caption">{{ t('adminGames.caption') }}</label>
                  <input id="media-caption" v-model="mediaForm.caption" class="admin-input w-full px-3 py-2.5 text-sm" />
                </div>
                <div class="sm:col-span-2">
                  <label class="admin-label" for="media-url">{{ t('adminGames.mediaUrl') }}</label>
                  <input id="media-url" v-model="mediaForm.url" type="url" required class="admin-input w-full px-3 py-2.5 text-sm" placeholder="https://…" />
                </div>
                <div class="sm:col-span-2 flex justify-end">
                  <ComicButton type="submit" variant="primary" size="sm" :disabled="mediaSaving">{{ t('adminGames.addMedia') }}</ComicButton>
                </div>
              </form>
            </section>

            <section aria-labelledby="requirements-manager-title">
              <h3 id="requirements-manager-title" class="text-sm font-bold text-[var(--gs-color-text)] mb-3">{{ t('gameDetail.systemRequirements') }}</h3>
              <p v-if="!requirementItems.length" class="text-xs text-[var(--gs-color-text-muted)] mb-3">{{ t('adminGames.noRequirements') }}</p>
              <ul v-else class="space-y-2 mb-4">
                <li v-for="item in requirementItems" :key="item.id" class="flex items-center gap-3 border border-[var(--gs-color-border)] bg-[var(--gs-color-surface)] px-3 py-2">
                  <span class="min-w-0 flex-1 text-xs text-[var(--gs-color-text)]">
                    <strong>{{ item.platform }} · {{ item.requirement_type === 'minimum' ? t('gameDetail.minimum') : t('gameDetail.recommended') }}</strong>
                    <span class="block truncate text-[var(--gs-color-text-muted)]">{{ item.operating_system }} {{ item.processor ? `· ${item.processor}` : '' }} {{ item.memory ? `· ${item.memory}` : '' }}</span>
                  </span>
                  <ComicButton variant="cream" size="sm" @click="editRequirement(item)">{{ t('genres.edit') }}</ComicButton>
                  <ComicButton variant="primary" size="sm" @click="deleteRequirement(item)">{{ t('genres.delete') }}</ComicButton>
                </li>
              </ul>

              <form class="grid gap-3 sm:grid-cols-2" @submit.prevent="saveRequirement">
                <div>
                  <label class="admin-label" for="req-platform">{{ t('gameDetail.platform') }}</label>
                  <select id="req-platform" v-model="requirementForm.platform" class="admin-input w-full px-3 py-2.5 text-sm">
                    <option value="windows">Windows</option>
                    <option value="mac">macOS</option>
                    <option value="linux">Linux</option>
                  </select>
                </div>
                <div>
                  <label class="admin-label" for="req-type">{{ t('gameDetail.systemRequirements') }}</label>
                  <select id="req-type" v-model="requirementForm.requirement_type" class="admin-input w-full px-3 py-2.5 text-sm">
                    <option value="minimum">{{ t('gameDetail.minimum') }}</option>
                    <option value="recommended">{{ t('gameDetail.recommended') }}</option>
                  </select>
                </div>
                <div><label class="admin-label" for="req-os">{{ t('adminGames.operatingSystem') }}</label><input id="req-os" v-model="requirementForm.operating_system" class="admin-input w-full px-3 py-2.5 text-sm" /></div>
                <div><label class="admin-label" for="req-processor">{{ t('gameDetail.processor') }}</label><input id="req-processor" v-model="requirementForm.processor" class="admin-input w-full px-3 py-2.5 text-sm" /></div>
                <div><label class="admin-label" for="req-memory">{{ t('gameDetail.memory') }}</label><input id="req-memory" v-model="requirementForm.memory" class="admin-input w-full px-3 py-2.5 text-sm" /></div>
                <div><label class="admin-label" for="req-graphics">{{ t('gameDetail.graphics') }}</label><input id="req-graphics" v-model="requirementForm.graphics" class="admin-input w-full px-3 py-2.5 text-sm" /></div>
                <div><label class="admin-label" for="req-directx">{{ t('gameDetail.directX') }}</label><input id="req-directx" v-model="requirementForm.direct_x" class="admin-input w-full px-3 py-2.5 text-sm" /></div>
                <div><label class="admin-label" for="req-storage">{{ t('gameDetail.storage') }}</label><input id="req-storage" v-model="requirementForm.storage" class="admin-input w-full px-3 py-2.5 text-sm" /></div>
                <div class="sm:col-span-2 flex justify-end gap-2">
                  <ComicButton v-if="requirementEditId" variant="cream" size="sm" @click="resetRequirementForm">{{ t('profile.cancel') }}</ComicButton>
                  <ComicButton type="submit" variant="primary" size="sm" :disabled="requirementSaving">{{ t('adminGames.addRequirement') }}</ComicButton>
                </div>
              </form>
            </section>
          </template>
        </div>
      </section>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useAuthStore } from '~/stores/auth'
import { useFormat } from '~/composables/useFormat'
import { useDialogFocus } from '~/composables/useDialogFocus'
import ComicButton from '~/components/comic/ComicButton.vue'

const authStore = useAuthStore()
const { apiFetch } = useApi()
const { formatRupiah } = useFormat()
const toast = useToast()
const { t } = useLanguage()

const publicationLabel = (status: string) => {
  switch (status) {
    case 'published': return t('adminGames.published')
    case 'draft': return t('adminGames.draft')
    case 'archived': return t('adminGames.archived')
    default: return status
  }
}

const games = ref<any[]>([])
const genres = ref<any[]>([])
const tags = ref<any[]>([])
const searchQuery = ref('')
const statusFilter = ref('')
const contentTypeFilter = ref('')
const currentPage = ref(1)
const pageSize = 20
const loading = ref(false)
const saving = ref(false)
const demoBaseGameOptions = ref<any[]>([])
const loadingDemoBaseGames = ref(false)
const editBaseGameName = ref('')

const pagination = ref({
  page: 1,
  limit: pageSize,
  total: 0,
  total_pages: 0
})

const statusCounts = computed(() => ({
  published: games.value.filter(game => game.status === 'published').length,
  draft: games.value.filter(game => game.status === 'draft').length
}))

const modalOpen = ref(false)
const gameModalDialog = ref<HTMLElement | null>(null)
const closeGameModal = () => {
  modalOpen.value = false
}
useDialogFocus(modalOpen, gameModalDialog, closeGameModal)
const isEdit = ref(false)
const editId = ref<number | null>(null)

// Stage H — kelola media & requirements lewat endpoint admin yang sudah ada.
interface GameMediaItem { id: number; media_type: string; url: string; caption?: string; sort_order?: number }
interface GameRequirementItem {
  id: number; platform: string; requirement_type: string; operating_system: string
  processor: string; memory: string; graphics: string; direct_x: string; storage: string; additional_notes: string
}
const mediaManagerOpen = ref(false)
const mediaManagerDialog = ref<HTMLElement | null>(null)
const closeMediaManager = () => {
  mediaManagerOpen.value = false
}
useDialogFocus(mediaManagerOpen, mediaManagerDialog, closeMediaManager)
const mediaGame = ref<any | null>(null)
const mediaItems = ref<GameMediaItem[]>([])
const requirementItems = ref<GameRequirementItem[]>([])
const mediaManagerLoading = ref(false)
const mediaManagerError = ref('')
const mediaSaving = ref(false)
const requirementSaving = ref(false)
const mediaForm = ref({ media_type: 'screenshot', url: '', caption: '' })
const emptyRequirementForm = () => ({
  platform: 'windows', requirement_type: 'minimum', operating_system: '', processor: '',
  memory: '', graphics: '', direct_x: '', storage: '', additional_notes: ''
})
const requirementForm = ref(emptyRequirementForm())
const requirementEditId = ref<number | null>(null)

const mediaErrorMessage = (err: any) =>
  err?.data?.message || err?.data?.error || t('common.loadFailed')

async function loadMediaManager() {
  if (!mediaGame.value) return
  mediaManagerLoading.value = true
  mediaManagerError.value = ''
  try {
    const [mediaRes, reqRes] = await Promise.all([
      apiFetch<any>(`/admin/games/${mediaGame.value.id}/media`),
      apiFetch<any>(`/admin/games/${mediaGame.value.id}/requirements`)
    ])
    mediaItems.value = mediaRes.data || []
    requirementItems.value = reqRes.data || []
  } catch (err: any) {
    mediaManagerError.value = mediaErrorMessage(err)
  } finally {
    mediaManagerLoading.value = false
  }
}

function openMediaManager(game: any) {
  mediaGame.value = game
  mediaForm.value = { media_type: 'screenshot', url: '', caption: '' }
  requirementForm.value = emptyRequirementForm()
  requirementEditId.value = null
  mediaManagerOpen.value = true
  void loadMediaManager()
}

async function addMedia() {
  if (!mediaGame.value || mediaSaving.value) return
  mediaSaving.value = true
  try {
    await apiFetch(`/admin/games/${mediaGame.value.id}/media`, {
      method: 'POST',
      body: { ...mediaForm.value, sort_order: mediaItems.value.length }
    })
    mediaForm.value = { media_type: 'screenshot', url: '', caption: '' }
    await loadMediaManager()
  } catch (err: any) {
    toast.error(mediaErrorMessage(err), t('adminGames.mediaManager'))
  } finally {
    mediaSaving.value = false
  }
}

async function deleteMedia(item: GameMediaItem) {
  try {
    await apiFetch(`/admin/media/${item.id}`, { method: 'DELETE' })
    await loadMediaManager()
  } catch (err: any) {
    toast.error(mediaErrorMessage(err), t('adminGames.mediaManager'))
  }
}

function editRequirement(item: GameRequirementItem) {
  requirementEditId.value = item.id
  requirementForm.value = {
    platform: item.platform, requirement_type: item.requirement_type,
    operating_system: item.operating_system || '', processor: item.processor || '',
    memory: item.memory || '', graphics: item.graphics || '', direct_x: item.direct_x || '',
    storage: item.storage || '', additional_notes: item.additional_notes || ''
  }
}

function resetRequirementForm() {
  requirementForm.value = emptyRequirementForm()
  requirementEditId.value = null
}

async function saveRequirement() {
  if (!mediaGame.value || requirementSaving.value) return
  requirementSaving.value = true
  try {
    if (requirementEditId.value) {
      await apiFetch(`/admin/requirements/${requirementEditId.value}`, { method: 'PUT', body: requirementForm.value })
    } else {
      await apiFetch(`/admin/games/${mediaGame.value.id}/requirements`, { method: 'POST', body: requirementForm.value })
    }
    resetRequirementForm()
    await loadMediaManager()
  } catch (err: any) {
    toast.error(mediaErrorMessage(err), t('gameDetail.systemRequirements'))
  } finally {
    requirementSaving.value = false
  }
}

async function deleteRequirement(item: GameRequirementItem) {
  try {
    await apiFetch(`/admin/requirements/${item.id}`, { method: 'DELETE' })
    if (requirementEditId.value === item.id) resetRequirementForm()
    await loadMediaManager()
  } catch (err: any) {
    toast.error(mediaErrorMessage(err), t('gameDetail.systemRequirements'))
  }
}

const platformOptions = [
  { value: 'windows', label: 'Windows' },
  { value: 'mac', label: 'macOS' },
  { value: 'linux', label: 'Linux' },
  { value: 'vr', label: 'VR' }
]

const emptyForm = () => ({
  name: '',
  slug: '',
  short_description: '',
  description: '',
  developer: '',
  publisher: '',
  release_date: '',
  price: 0,
  discount_price: 0,
  currency: 'IDR',
  is_free: false,
  status: 'draft',
  is_featured: false,
  content_type: 'full',
  base_game_id: null as number | null,
  cover_image_url: '',
  header_image_url: '',
  platforms: ['windows'],
  genre_ids: [] as number[],
  tag_ids: [] as number[]
})

const formData = ref<any>(emptyForm())

watch(
  () => formData.value.content_type,
  (type: string) => {
    if (type === 'demo') {
      formData.value.is_free = true
      formData.value.price = 0
      formData.value.discount_price = 0
    } else if (!isEdit.value) {
      formData.value.is_free = false
      formData.value.base_game_id = null
    }
  }
)

const statusClass = (status: string) => {
  switch (status) {
    case 'published': return 'bg-emerald-500/15 text-emerald-400'
    case 'draft': return 'bg-amber-500/15 text-amber-300'
    case 'archived': return 'bg-slate-600/50 text-slate-300'
    default: return 'bg-slate-700 text-slate-300'
  }
}

const fetchGames = async () => {
  loading.value = true
  try {
    const params = new URLSearchParams()
    params.set('page', String(currentPage.value))
    params.set('limit', String(pageSize))
    if (searchQuery.value.trim()) params.set('q', searchQuery.value.trim())
    if (statusFilter.value) params.set('status', statusFilter.value)
    if (contentTypeFilter.value) params.set('content_type', contentTypeFilter.value)

    const res: any = await apiFetch(`/admin/games?${params.toString()}`)
    games.value = res.data || []
    pagination.value = res.pagination || {
      page: currentPage.value,
      limit: pageSize,
      total: games.value.length,
      total_pages: 1
    }
  } catch (err: any) {
    toast.error(err.data?.error || t('catalog.failedToLoad'), t('common.error'))
  } finally {
    loading.value = false
  }
}

const fetchGenres = async () => {
  try {
    const res: any = await apiFetch('/admin/genres')
    genres.value = res.data || []
  } catch (err) {
    console.error('Error genres:', err)
  }
}

const fetchTags = async () => {
  try {
    const res: any = await apiFetch('/admin/tags')
    tags.value = res.data || []
  } catch (err) {
    console.error('Error tags:', err)
  }
}

const changePage = async (direction: number) => {
  const nextPage = currentPage.value + direction
  if (nextPage < 1 || nextPage > pagination.value.total_pages) return
  currentPage.value = nextPage
  await fetchGames()
}

const setFreePrice = () => {
  if (formData.value.is_free) {
    formData.value.price = 0
    formData.value.discount_price = 0
  }
}

const fetchDemoBaseGameOptions = async () => {
  loadingDemoBaseGames.value = true
  try {
    const options: any[] = []
    let page = 1
    let totalPages = 1

    while (page <= totalPages) {
      const res: any = await apiFetch('/admin/games', {
        query: {
          status: 'published',
          content_type: 'full',
          page,
          limit: 100
        }
      })
      const pageGames = res.data || []
      if (pageGames.length === 0) break
      for (const item of pageGames) {
        if (!item.demo_id) options.push(item)
      }
      const reportedTotalPages = Number(res.pagination?.total_pages)
      totalPages = Number.isFinite(reportedTotalPages) && reportedTotalPages > 0
        ? reportedTotalPages
        : 1
      page += 1
    }

    demoBaseGameOptions.value = options
  } catch (err: any) {
    demoBaseGameOptions.value = []
    toast.error(err.data?.error || t('adminGames.mainGameLoadError'), t('common.error'))
  } finally {
    loadingDemoBaseGames.value = false
  }
}

const openCreateModal = () => {
  isEdit.value = false
  editId.value = null
  editBaseGameName.value = ''
  formData.value = emptyForm()
  modalOpen.value = true
  void fetchDemoBaseGameOptions()
}

const openEditModal = async (game: any) => {
  try {
    const res: any = await apiFetch(`/admin/games/${game.id}`)
    const data = res.data || game

    isEdit.value = true
    editId.value = data.id
    editBaseGameName.value = data.base_game?.name || ''
    formData.value = {
      name: data.name || '',
      slug: data.slug || '',
      short_description: data.short_description || '',
      description: data.description || '',
      developer: data.developer || '',
      publisher: data.publisher || '',
      release_date: data.release_date ? String(data.release_date).slice(0, 10) : '',
      price: Number(data.price || 0),
      discount_price: Number(data.discount_price || 0),
      currency: data.currency || 'IDR',
      is_free: Boolean(data.is_free),
      status: data.status || 'draft',
      is_featured: Boolean(data.is_featured),
      content_type: data.content_type || 'full',
      base_game_id: data.base_game_id ?? null,
      cover_image_url: data.cover_image_url || '',
      header_image_url: data.header_image_url || '',
      platforms: data.platforms || [],
      genre_ids: (data.genres || []).map((genre: any) => genre.id),
      tag_ids: (data.tags || []).map((tag: any) => tag.id)
    }
    modalOpen.value = true
  } catch (err: any) {
    toast.error(err.data?.error || t('adminGames.detailError'), t('common.error'))
  }
}

const saveGame = async () => {
  if (!formData.value.name.trim()) {
    toast.error(t('adminGames.nameRequired'), t('adminGames.validation'))
    return
  }

  const isDemo = formData.value.content_type === 'demo'
  const isFree = isDemo || formData.value.is_free

  if (isDemo && !formData.value.base_game_id) {
    toast.error(t('adminGames.mainGameRequired'), t('adminGames.validation'))
    return
  }

  if (!isFree && Number(formData.value.discount_price) > Number(formData.value.price)) {
    toast.error(t('adminGames.discountError'), t('adminGames.validation'))
    return
  }

  if (formData.value.status === 'published' && !formData.value.cover_image_url.trim()) {
    toast.error(t('adminGames.coverRequired'), t('adminGames.validation'))
    return
  }

  saving.value = true
  try {
    const payload = {
      ...formData.value,
      content_type: isDemo ? 'demo' : 'full',
      base_game_id: isDemo && formData.value.base_game_id
        ? Number(formData.value.base_game_id)
        : null,
      is_free: isFree,
      release_date: formData.value.release_date || null,
      price: isFree ? 0 : Number(formData.value.price),
      discount_price: isFree ? 0 : Number(formData.value.discount_price),
      platforms: formData.value.platforms || [],
      genre_ids: formData.value.genre_ids || [],
      tag_ids: formData.value.tag_ids || []
    }

    if (isEdit.value && editId.value) {
      await apiFetch(`/admin/games/${editId.value}`, {
        method: 'PUT',
        body: payload
      })
      toast.success(t('adminGames.updated'), t('dashboard.games'))
    } else {
      await apiFetch('/admin/games', {
        method: 'POST',
        body: payload
      })
      toast.success(t('adminGames.created'), t('dashboard.games'))
    }

    closeGameModal()
    await fetchGames()
  } catch (err: any) {
    toast.error(err.data?.error || t('adminGames.saveError'), t('common.error'))
  } finally {
    saving.value = false
  }
}

const deleteGame = async (game: any) => {
  if (game.status === 'published') {
    toast.error(t('adminGames.archiveFirst'), t('adminGames.cannotDelete'))
    return
  }

  if (!confirm(t('adminGames.confirmDelete').replace('{name}', () => game.name))) return

  try {
    await apiFetch(`/admin/games/${game.id}`, { method: 'DELETE' })
    toast.success(t('adminGames.deleted'), t('dashboard.games'))
    await fetchGames()
  } catch (err: any) {
    toast.error(err.data?.error || t('adminGames.deleteError'), t('common.error'))
  }
}

onMounted(() => {
  if (!authStore.isAuthenticated || !authStore.isAdmin) {
    navigateTo('/admin/login')
    return
  }

  fetchGames()
  fetchGenres()
  fetchTags()
})
</script>

<style scoped>
.admin-games {
  --gs-admin-accent-text: var(--gs-color-accent);
  background-color: var(--gs-color-background);
  background-image: radial-gradient(rgba(42, 43, 46, 0.06) 1.1px, transparent 1.5px);
  background-size: 11px 11px;
  color: var(--gs-color-text);
  min-height: 100vh;
}

.admin-topbar {
  min-height: 100px;
  padding: 22px 36px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 24px;
  background: var(--gs-color-surface-raised);
  border-bottom: 4px solid var(--gs-color-secondary);
  box-shadow: 0 5px 0 var(--gs-color-accent);
}

.admin-topbar > div > div:first-child {
  color: var(--gs-color-accent) !important;
}

.admin-topbar h1 {
  margin-top: 5px;
  color: var(--gs-color-text);
  font-family: Impact, "Arial Black", sans-serif;
  font-size: 23px;
  font-weight: normal;
}

.admin-topbar p {
  margin-top: 3px;
  color: var(--gs-color-text-muted);
  font-size: 12px;
}

.admin-panel,
.admin-stat,
.admin-modal {
  background: var(--gs-color-surface-raised);
  border: 1px solid var(--gs-color-border);
  border-radius: 2px;
  box-shadow: 6px 6px 0 rgba(42, 43, 46, 0.18);
}

.admin-stat {
  background-color: var(--gs-color-surface-raised);
  background-image: radial-gradient(var(--gs-color-border) 0.7px, transparent 0.7px);
  background-size: 7px 7px;
  border-top: 3px solid var(--gs-color-secondary);
}

.admin-input {
  background: var(--gs-color-surface-raised);
  color: var(--gs-color-text);
  border: 1px solid var(--gs-color-border);
  border-radius: 2px;
  outline: none;
}

.admin-input:focus {
  border-color: var(--gs-color-focus);
  box-shadow: inset 0 0 0 1px var(--gs-color-focus);
}

.admin-input:disabled {
  background: var(--gs-color-surface-muted);
  color: var(--gs-color-text-muted);
}

.admin-input option {
  background: var(--gs-color-surface-raised);
  color: var(--gs-color-text);
}

.admin-label {
  display: block;
  color: var(--gs-color-text);
  font-size: 12px;
  font-weight: 700;
  margin-bottom: 7px;
}

.admin-games .text-sky-400,
.admin-games .text-sky-300,
.admin-games .text-sky-200 {
  color: var(--gs-color-primary) !important;
}

.admin-games .text-emerald-400,
.admin-games .text-emerald-300 {
  color: var(--gs-color-success) !important;
}

.admin-games .text-amber-400,
.admin-games .text-amber-300 {
  color: var(--gs-color-warning) !important;
}

.admin-games .text-slate-400,
.admin-games .text-slate-500,
.admin-games .text-slate-600 {
  color: var(--gs-color-text-muted) !important;
}

.admin-games .text-slate-200,
.admin-games .text-slate-300 {
  color: var(--gs-color-text) !important;
}

.admin-games .text-white {
  color: var(--gs-color-text) !important;
}

.admin-games .bg-sky-500,
.admin-games .bg-sky-600 {
  background: var(--gs-color-accent) !important;
  color: var(--gs-color-text-on-accent) !important;
  border: 1px solid var(--gs-color-accent-hover);
}

.admin-games .bg-sky-500\/15,
.admin-games .bg-sky-500\/10 {
  background: var(--gs-color-surface-muted) !important;
  color: var(--gs-color-text) !important;
}

.admin-games .bg-rose-500\/10 {
  background: var(--gs-color-accent) !important;
  color: var(--gs-color-text-on-accent) !important;
}

.admin-games .bg-emerald-500\/15 {
  background: color-mix(in srgb, var(--gs-color-success) 14%, var(--gs-color-surface-raised)) !important;
  color: var(--gs-color-success) !important;
}

.admin-games .bg-amber-500\/15 {
  background: color-mix(in srgb, var(--gs-color-warning) 16%, var(--gs-color-surface-raised)) !important;
  color: var(--gs-color-text) !important;
}

.admin-games .bg-slate-900\/70,
.admin-games .bg-slate-900 {
  background: var(--gs-color-surface-muted) !important;
  color: var(--gs-color-text) !important;
}

.admin-games .bg-slate-700,
.admin-games .bg-slate-600,
.admin-games .bg-slate-600\/50 {
  background: var(--gs-color-surface-muted) !important;
  color: var(--gs-color-text) !important;
}

.admin-games .bg-slate-700\/30 {
  background: transparent;
}

.admin-games button:not(.comic-btn) {
  border-radius: 2px;
  transition: transform 0.18s ease, box-shadow 0.18s ease, background-color 0.2s ease, color 0.2s ease;
}

.admin-games button:not(.comic-btn):hover:not(:disabled) {
  filter: brightness(0.98);
  transform: translateY(-3px);
  box-shadow: 3px 4px 0 var(--gs-color-text);
}

.admin-games button:not(.comic-btn):active:not(:disabled) {
  animation: game-button-impact 0.22s ease;
}

.admin-games button:disabled {
  cursor: not-allowed;
}

.admin-games thead {
  background: var(--gs-color-surface-muted) !important;
  color: var(--gs-color-text) !important;
  box-shadow: inset 0 -3px 0 var(--gs-color-accent);
}

.admin-games thead th {
  color: var(--gs-color-text) !important;
  border-color: var(--gs-color-accent);
}

.admin-games tbody {
  color: var(--gs-color-text);
}

.admin-games tbody tr {
  border-color: var(--gs-color-border);
}

.admin-games tbody tr:hover {
  background-color: var(--gs-color-surface-muted) !important;
  background-image: radial-gradient(var(--gs-color-border) 0.65px, transparent 0.65px);
  background-size: 5px 5px;
  box-shadow: 0 3px 0 var(--gs-color-text);
}

.admin-games .admin-modal {
  background: var(--gs-color-surface-raised);
}

.admin-games .admin-modal > div:first-child {
  background: var(--gs-color-surface-muted) !important;
  border-color: var(--gs-color-accent);
}

.admin-games .admin-modal > div:first-child .text-white,
.admin-games .admin-modal > div:first-child .text-sky-400 {
  color: var(--gs-color-text) !important;
}

.admin-games .admin-modal form {
  background: var(--gs-color-surface);
}

.admin-games .admin-modal form > div[class*="border-t"] {
  border-color: var(--gs-color-border);
}

.admin-games input[type="checkbox"] {
  accent-color: var(--gs-color-accent);
}

.admin-games img {
  border: 1px solid var(--gs-color-border);
  border-radius: 2px;
}

.admin-games .border-\[var\(--gs-color-border\)\],
.admin-games .border-slate-600,
.admin-games .divide-slate-700\/70 > :not([hidden]) ~ :not([hidden]) {
  border-color: var(--gs-color-border) !important;
}

.admin-games [class~="hover:bg-sky-400"]:hover,
.admin-games [class~="hover:bg-sky-500"]:hover {
  background-color: var(--gs-color-accent-hover) !important;
  color: var(--gs-color-text-on-accent) !important;
}

.admin-games [class~="hover:bg-sky-500/30"]:hover {
  background-color: var(--gs-color-primary) !important;
  color: var(--gs-color-text-on-accent) !important;
}

.admin-games [class~="hover:bg-rose-500/20"]:hover {
  background-color: var(--gs-color-accent) !important;
  color: var(--gs-color-text-on-accent) !important;
}

.admin-games [class~="hover:bg-slate-500"]:hover,
.admin-games .rounded-full.text-emerald-400 {
  color: var(--gs-color-success) !important;
}

.admin-games .rounded-full.text-amber-300 {
  color: var(--gs-color-text) !important;
}

.admin-games [class~="hover:bg-slate-600"]:hover {
  background-color: var(--gs-color-surface-muted) !important;
  color: var(--gs-color-text) !important;
}
@keyframes game-button-impact {
  0%, 100% { transform: translateY(-3px) translateX(0); }
  25% { transform: translateY(-3px) translateX(-2px); }
  50% { transform: translateY(-3px) translateX(2px); }
  75% { transform: translateY(-3px) translateX(-1px); }
}

@media (max-width: 640px) {
  .admin-topbar {
    padding: 1rem;
  }

  .admin-games main {
    padding: 1rem;
  }
}
</style>

