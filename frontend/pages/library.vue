<template>
  <div class="library-page">
    <TheHeader />

    <div class="library-layout">
      <aside class="library-sidebar">
        <NuxtLink to="/games" class="library-home">
          <span>⌂</span>
          {{ t('footer.home') }}
        </NuxtLink>

        <div class="sidebar-heading">
          <span>{{ t('library.gamesHeading') }}</span>
          <span class="sidebar-count">{{ games.length }}</span>
        </div>

        <div class="sidebar-search">
          <span>⌕</span>
          <input
            v-model="sidebarSearch"
            type="text"
            :placeholder="t('library.searchPlaceholder')"
          />
        </div>

        <div class="sidebar-list">
          <button
            v-for="item in filteredSidebarGames"
            :key="item.id"
            type="button"
            class="sidebar-game"
            :class="{ active: selectedGameId === item.id }"
            @click="selectedGameId = item.id"
          >
            <img
              v-if="item.game?.cover_image_url || item.game?.header_image_url"
              :src="item.game?.cover_image_url || item.game?.header_image_url"
              :alt="item.game?.name || t('library.gameCover')"
            />
            <span v-else class="sidebar-placeholder">🎮</span>
            <span class="sidebar-game-name">
              {{ item.game?.name || t('library.unknownGame') }}
            </span>
            <span v-if="isDemoItem(item)" class="sidebar-demo-tag">
              {{ t('library.demoBadge') }}
            </span>
          </button>

          <p v-if="filteredSidebarGames.length === 0" class="sidebar-empty">
            {{ t('library.noGamesFound') }}
          </p>
        </div>
      </aside>

      <main class="library-main">
        <div class="library-toolbar">
          <div class="library-toolbar-title">
            <h1>{{ t('library.gamesHeading') }}</h1>
            <span>({{ filteredGames.length }})</span>
            <span class="toolbar-chevron">⌄</span>
          </div>

          <div class="library-sort">
            <label for="library-sort">{{ t('library.sortBy') }}</label>
            <select id="library-sort" v-model="sortOrder">
              <option value="name">{{ t('library.sortName') }}</option>
              <option value="newest">{{ t('library.sortNewest') }}</option>
              <option value="oldest">{{ t('library.sortOldest') }}</option>
            </select>
          </div>
        </div>

        <div v-if="loading" class="library-message">
          {{ t('library.loading') }}
        </div>

        <div v-else-if="failed" class="gs-error" role="alert">
          {{ t('common.loadFailed') }} <button @click="fetchLibrary">{{ t('catalog.tryAgain') }}</button>
        </div>
        <div v-else-if="games.length === 0" class="library-empty">
          <div class="empty-icon">🎮</div>
          <h2>{{ t('library.emptyTitle') }}</h2>
          <p>{{ t('library.emptyDescription') }}</p>
          <ComicButton to="/games" variant="primary">
            {{ t('browseGames') }}
          </ComicButton>
        </div>

        <div v-else-if="filteredGames.length === 0" class="library-message">
          {{ t('library.noMatch') }}
        </div>

        <div v-else class="library-sections">
          <section v-if="filteredFullGames.length" class="library-section">
            <h2 class="library-section-title">
              {{ t('library.fullGamesTitle') }}
              <span>({{ filteredFullGames.length }})</span>
            </h2>

            <div class="library-grid">
              <NuxtLink
                v-for="item in filteredFullGames"
                :key="item.id"
                :to="item.game?.slug ? `/games/${item.game.slug}` : '/games'"
                class="library-game-card"
                :class="{ selected: selectedGameId === item.id }"
                @click="selectedGameId = item.id"
              >
                <div class="library-cover">
                  <img
                    v-if="item.game?.cover_image_url || item.game?.header_image_url"
                    :src="item.game?.cover_image_url || item.game?.header_image_url"
                    :alt="item.game?.name || t('library.gameCover')"
                    loading="lazy"
                  />
                  <div v-else class="cover-placeholder">🎮</div>

                  <div class="cover-overlay">
                    <span>{{ t('library.viewDetails') }}</span>
                  </div>
                </div>

                <div class="library-game-info">
                  <h2>{{ item.game?.name || t('library.unknownGame') }}</h2>
                  <span>{{ item.game?.developer || t('library.unknownDeveloper') }}</span>
                </div>
              </NuxtLink>
            </div>
          </section>

          <section v-if="filteredDemoGames.length" class="library-section">
            <h2 class="library-section-title">
              {{ t('library.demosTitle') }}
              <span>({{ filteredDemoGames.length }})</span>
            </h2>

            <div class="library-grid">
              <article
                v-for="item in filteredDemoGames"
                :key="item.id"
                class="library-game-card library-demo-card"
                :class="{ selected: selectedGameId === item.id }"
              >
                <NuxtLink
                  :to="item.game?.slug ? `/games/${item.game.slug}` : '/games'"
                  class="library-game-link"
                  @click="selectedGameId = item.id"
                >
                  <div class="library-cover">
                    <img
                      v-if="item.game?.cover_image_url || item.game?.header_image_url"
                      :src="item.game?.cover_image_url || item.game?.header_image_url"
                      :alt="item.game?.name || t('library.gameCover')"
                      loading="lazy"
                    />
                    <div v-else class="cover-placeholder">🎮</div>

                    <span class="demo-cover-label">
                      {{ t('library.demoBadge') }}
                    </span>

                    <div class="cover-overlay">
                      <span>{{ t('library.viewDetails') }}</span>
                    </div>
                  </div>

                  <div class="library-game-info">
                    <h2>{{ item.game?.name || t('library.unknownGame') }}</h2>
                    <span>{{ item.game?.developer || t('library.unknownDeveloper') }}</span>
                    <span class="demo-main-game">
                      {{ t('library.mainGameLabel').replace('{name}', item.game?.base_game?.name || t('library.unknownGame')) }}
                    </span>
                  </div>
                </NuxtLink>

                <button
                  type="button"
                  class="remove-demo-button"
                  :disabled="removingDemoId === item.game?.id"
                  @click="removeDemo(item)"
                >
                  {{ removingDemoId === item.game?.id ? t('library.removingDemo') : t('library.removeDemo') }}
                </button>
              </article>
            </div>
          </section>
        </div>
      </main>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useAuthStore } from '~/stores/auth'
import ComicButton from '~/components/comic/ComicButton.vue'

const authStore = useAuthStore()
const { apiFetch } = useApi()
const { t } = useLanguage()
const toast = useToast()

// Menyimpan daftar game yang dimiliki pengguna.
const games = ref<any[]>([])

// Menandai Demo yang sedang dihapus dari Library.
const removingDemoId = ref<number | null>(null)

// Menandai proses pengambilan data Library.
const loading = ref(false)

// Menyimpan kata pencarian pada sidebar.
const sidebarSearch = ref('')
const failed = ref(false)

// Menyimpan game yang sedang dipilih pada sidebar.
const selectedGameId = ref<number | string | null>(null)

// Mengatur urutan tampilan game pada Library.
const sortOrder = ref('name')

// Menyaring daftar game pada sidebar berdasarkan nama.
const filteredSidebarGames = computed(() => {
  const keyword = sidebarSearch.value.toLowerCase().trim()

  return games.value.filter((item) =>
    (item.game?.name || 'Unknown Game').toLowerCase().includes(keyword)
  )
})

// Mengurutkan game berdasarkan pilihan pengguna.
const filteredGames = computed(() => {
  const result = [...filteredSidebarGames.value]

  if (sortOrder.value === 'name') {
    return result.sort((a, b) =>
      (a.game?.name || '').localeCompare(b.game?.name || '')
    )
  }

  if (sortOrder.value === 'newest') {
    return result.sort((a, b) =>
      new Date(b.created_at || 0).getTime() -
      new Date(a.created_at || 0).getTime()
    )
  }

  return result.sort((a, b) =>
    new Date(a.created_at || 0).getTime() -
    new Date(b.created_at || 0).getTime()
  )
})

// Menentukan apakah item Library merupakan Demo.
const isDemoItem = (item: any) => item?.game?.content_type === 'demo'

// Memisahkan tampilan game penuh dan Demo.
const filteredFullGames = computed(() =>
  filteredGames.value.filter(item => !isDemoItem(item))
)

const filteredDemoGames = computed(() =>
  filteredGames.value.filter(item => isDemoItem(item))
)

// Menghapus hanya Demo dari Library tanpa menghapus kepemilikan game utama.
const removeDemo = async (item: any) => {
  const demoID = item?.game?.id
  if (!demoID || removingDemoId.value) return
  if (!confirm(t('library.removeDemoConfirm'))) return

  removingDemoId.value = demoID
  try {
    await apiFetch(`/game-library/demos/${demoID}`, { method: 'DELETE' })
    games.value = games.value.filter(entry => entry.id !== item.id)
    if (selectedGameId.value === item.id) {
      selectedGameId.value = null
    }
    toast.success(t('library.demoRemoved'))
  } catch (err: any) {
    toast.error(err?.data?.message || t('library.demoRemoveError'))
  } finally {
    removingDemoId.value = null
  }
}

// Mengambil koleksi game milik pengguna yang sedang login.
const fetchLibrary = async () => {
  if (!authStore.isAuthenticated) {
    await navigateTo('/login')
    return
  }

  loading.value = true
  failed.value = false

  try {
    const res: any = await apiFetch('/game-library')
    games.value = res.data || []
  } catch (error) {
    failed.value = true
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  fetchLibrary()
})
</script>

<style scoped>
.library-page {
  min-height: 100vh;
  background: var(--gs-color-background);
  color: var(--gs-color-text);
}

.library-layout {
  display: grid;
  grid-template-columns: 225px minmax(0, 1fr);
  min-height: calc(100vh - 60px);
  background: var(--gs-color-background);
}

.library-sidebar {
  position: sticky;
  top: 0;
  display: flex;
  height: calc(100vh - 60px);
  flex-direction: column;
  overflow: hidden;
  background: var(--gs-color-surface-raised);
  border-right: 1px solid var(--gs-color-text);
}

.library-home {
  display: flex;
  align-items: center;
  gap: 9px;
  margin: 8px 7px 12px;
  padding: 10px;
  background: var(--gs-color-text);
  color: var(--gs-color-text-on-accent);
  font-size: 12px;
  font-weight: 700;
  text-decoration: none;
  border-left: 4px solid var(--gs-color-accent);
  transition: background .2s ease;
}

.library-home:hover {
  background: var(--gs-color-accent);
}

.library-home span {
  font-size: 19px;
}

.sidebar-heading {
  display: flex;
  justify-content: space-between;
  padding: 9px 12px;
  color: var(--gs-color-text);
  font-size: 11px;
  font-weight: 900;
  letter-spacing: 1px;
  border-bottom: 1px solid var(--gs-color-border);
}

.sidebar-count {
  color: var(--gs-color-accent);
}

.sidebar-search {
  display: flex;
  align-items: center;
  gap: 8px;
  margin: 9px 8px;
  padding: 8px 9px;
  background: var(--gs-color-surface);
  border: 1px solid var(--gs-color-text);
  color: var(--gs-color-text);
}

.sidebar-search span {
  font-size: 19px;
}

.sidebar-search input {
  width: 100%;
  min-width: 0;
  outline: none;
  background: transparent;
  color: var(--gs-color-text);
  font-size: 12px;
}

.sidebar-search input::placeholder {
  color: var(--gs-color-text-muted);
}

.sidebar-list {
  flex: 1;
  overflow-y: auto;
  padding: 0 5px 15px;
}

.sidebar-list::-webkit-scrollbar {
  width: 5px;
}

.sidebar-list::-webkit-scrollbar-thumb {
  background: var(--gs-color-text);
}

.sidebar-game {
  display: flex;
  width: 100%;
  align-items: center;
  gap: 7px;
  padding: 5px 7px;
  border: 0;
  border-left: 3px solid transparent;
  background: transparent;
  color: var(--gs-color-text);
  text-align: left;
  cursor: pointer;
  transition: background .2s ease, color .2s ease;
}

.sidebar-game:hover,
.sidebar-game.active {
  border-left-color: var(--gs-color-accent);
  background: var(--gs-color-surface-muted);
  color: var(--gs-color-text);
}

.sidebar-game img,
.sidebar-placeholder {
  width: 20px;
  height: 24px;
  flex-shrink: 0;
  object-fit: cover;
}

.sidebar-placeholder {
  display: grid;
  place-items: center;
  background: var(--gs-color-surface);
  border: 1px solid var(--gs-color-text);
  font-size: 12px;
}

.sidebar-game-name {
  overflow: hidden;
  font-size: 11px;
  font-weight: 600;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.sidebar-demo-tag {
  flex-shrink: 0;
  padding: 1px 4px;
  border: 1px solid var(--gs-color-accent);
  color: var(--gs-color-accent);
  font-size: 8px;
  font-weight: 900;
  letter-spacing: .4px;
}

.sidebar-empty {
  padding: 12px;
  color: var(--gs-color-text-muted);
  font-size: 11px;
}

.library-main {
  min-width: 0;
  padding: 20px 24px 40px;
  background: var(--gs-color-background);
}

.library-toolbar {
  display: flex;
  min-height: 38px;
  align-items: center;
  flex-wrap: wrap;
  gap: 22px;
  margin-bottom: 20px;
  padding-bottom: 12px;
  border-bottom: 2px solid var(--gs-color-text);
}

.library-toolbar-title {
  display: flex;
  align-items: center;
  gap: 7px;
  color: var(--gs-color-text);
  font-size: 14px;
}

.library-toolbar-title h1 {
  font-family: Impact, "Arial Black", sans-serif;
  font-size: 21px;
  font-weight: 400;
  letter-spacing: .3px;
  text-transform: uppercase;
}

.library-toolbar-title > span {
  color: var(--gs-color-accent);
  font-size: 12px;
  font-weight: 800;
}

.library-toolbar-title .toolbar-chevron {
  margin-left: 1px;
  font-size: 17px;
}

.library-sort {
  display: flex;
  align-items: center;
  gap: 8px;
}

.library-sort label {
  color: var(--gs-color-text-muted);
  font-size: 10px;
  font-weight: 800;
  letter-spacing: .6px;
}

.library-sort select {
  padding: 6px 9px;
  border: 1px solid var(--gs-color-text);
  border-radius: 0;
  outline: none;
  background: var(--gs-color-surface-raised);
  color: var(--gs-color-text);
  font-size: 11px;
  cursor: pointer;
}

.library-sort select:focus {
  outline: 2px solid var(--gs-color-accent);
  outline-offset: 2px;
}

.library-sections {
  display: grid;
  gap: 30px;
}

.library-section-title {
  display: flex;
  align-items: baseline;
  gap: 7px;
  margin-bottom: 14px;
  color: var(--gs-color-text);
  font-family: Impact, "Arial Black", sans-serif;
  font-size: 17px;
  font-weight: 400;
  letter-spacing: .4px;
  text-transform: uppercase;
}

.library-section-title span {
  color: var(--gs-color-accent);
  font-family: inherit;
  font-size: 12px;
}

.library-grid {
  display: grid;
  grid-template-columns: repeat(6, minmax(0, 1fr));
  column-gap: 24px;
  row-gap: 24px;
}

.library-game-card {
  display: block;
  min-width: 0;
  color: inherit;
  text-decoration: none;
}

.library-game-link {
  display: block;
  color: inherit;
  text-decoration: none;
}

.library-cover {
  position: relative;
  overflow: hidden;
  width: 100%;
  aspect-ratio: 2 / 3;
  background: var(--gs-color-surface-muted);
  border: 1px solid var(--gs-color-text);
  box-shadow: 3px 3px 0 var(--gs-color-text);
}

.library-cover img {
  display: block;
  width: 100%;
  height: 100%;
  object-fit: cover;
  filter: grayscale(100%);
  transition: filter .25s ease, transform .25s ease;
}

.cover-placeholder {
  display: grid;
  width: 100%;
  height: 100%;
  place-items: center;
  background-color: var(--gs-color-surface-muted);
  background-image: radial-gradient(rgba(42, 43, 46, 0.3) 1px, transparent 1px);
  background-size: 6px 6px;
  font-size: 35px;
}

.demo-cover-label {
  position: absolute;
  top: 6px;
  left: 6px;
  z-index: 2;
  padding: 3px 6px;
  background: var(--gs-color-text);
  color: var(--gs-color-text-on-accent);
  font-size: 9px;
  font-weight: 900;
  letter-spacing: .5px;
}

.cover-overlay {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  background: color-mix(in srgb, var(--gs-color-text) 66%, transparent);
  opacity: 0;
  transition: opacity .2s ease;
}

.cover-overlay span {
  padding: 9px 12px;
  background: var(--gs-color-accent);
  color: var(--gs-color-text-on-accent);
  font-family: Impact, "Arial Black", sans-serif;
  font-size: 12px;
  letter-spacing: .7px;
  transform: skew(-5deg);
}

.library-game-card:hover .cover-overlay {
  opacity: 1;
}

.library-game-card:hover .library-cover img {
  transform: scale(1.035);
  filter: grayscale(0%);
}

.library-game-card.selected .library-cover {
  outline: 2px solid var(--gs-color-accent);
  outline-offset: 3px;
}

.library-game-info {
  padding: 9px 2px 0;
}

.library-game-info h2 {
  overflow: hidden;
  color: var(--gs-color-text);
  font-size: 12px;
  font-weight: 800;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.library-game-info span {
  display: block;
  overflow: hidden;
  margin-top: 4px;
  color: var(--gs-color-text-muted);
  font-size: 10px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.library-game-info .demo-main-game {
  color: var(--gs-color-accent);
  font-weight: 700;
}

.remove-demo-button {
  width: 100%;
  margin-top: 8px;
  padding: 6px 8px;
  border: 1px solid var(--gs-color-text);
  background: var(--gs-color-surface-raised);
  color: var(--gs-color-text);
  font-size: 10px;
  font-weight: 800;
  cursor: pointer;
  transition: background .2s ease, color .2s ease;
}

.remove-demo-button:hover:not(:disabled) {
  background: var(--gs-color-accent);
  color: var(--gs-color-text-on-accent);
}

.remove-demo-button:disabled {
  cursor: wait;
  opacity: .6;
}

.library-game-card:hover .library-game-info h2 {
  color: var(--gs-color-accent);
}

.library-message {
  padding: 70px 20px;
  color: var(--gs-color-text-muted);
  text-align: center;
  font-size: 13px;
  font-weight: 600;
}

.library-empty {
  display: flex;
  min-height: 55vh;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 25px;
  background: var(--gs-color-surface-raised);
  border: 1px solid var(--gs-color-text);
  box-shadow: 4px 4px 0 var(--gs-color-text);
  text-align: center;
}

.empty-icon {
  margin-bottom: 15px;
  font-size: 42px;
  filter: grayscale(1);
}

.library-empty h2 {
  color: var(--gs-color-text);
  font-family: Impact, "Arial Black", sans-serif;
  font-size: 24px;
  font-weight: 400;
  text-transform: uppercase;
}

.library-empty p {
  max-width: 420px;
  margin-top: 9px;
  color: var(--gs-color-text-muted);
  font-size: 13px;
}

.browse-button {
  margin-top: 22px;
  padding: 11px 23px;
  background: var(--gs-color-accent);
  color: var(--gs-color-text-on-accent);
  font-family: Impact, "Arial Black", sans-serif;
  font-size: 13px;
  letter-spacing: .4px;
  text-decoration: none;
  transform: skew(-5deg);
  transition: background .2s ease;
}

.browse-button:hover {
  background: var(--gs-color-text);
}

@media (max-width: 1250px) {
  .library-grid {
    grid-template-columns: repeat(5, minmax(0, 1fr));
    gap: 20px;
  }
}

@media (max-width: 950px) {
  .library-layout {
    grid-template-columns: 190px minmax(0, 1fr);
  }

  .library-grid {
    grid-template-columns: repeat(4, minmax(0, 1fr));
    gap: 16px;
  }
}

@media (max-width: 650px) {
  .library-layout {
    grid-template-columns: 1fr;
  }

  .library-sidebar {
    position: static;
    height: auto;
    max-height: 230px;
    border-right: 0;
    border-bottom: 1px solid var(--gs-color-text);
  }

  .sidebar-list {
    max-height: 115px;
  }

  .library-main {
    padding: 16px 12px 30px;
  }

  .library-grid {
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: 13px;
  }

  .library-toolbar {
    gap: 12px;
  }

  .library-sort {
    flex-wrap: wrap;
  }
}

@media (max-width: 390px) {
  .library-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
</style>
