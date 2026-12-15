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
          </button>

          <p v-if="filteredSidebarGames.length === 0" class="sidebar-empty">
            {{ t('library.noGamesFound') }}
          </p>
        </div>
      </aside>

      <main class="library-main">
        <div class="library-toolbar">
          <div class="library-toolbar-title">
            <h1>{{ t('catalog.allGames') }}</h1>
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
          <NuxtLink to="/games" class="browse-button">
            {{ t('browseGames') }}
          </NuxtLink>
        </div>

        <div v-else-if="filteredGames.length === 0" class="library-message">
          {{ t('library.noMatch') }}
        </div>

        <div v-else class="library-grid">
          <NuxtLink
            v-for="item in filteredGames"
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
      </main>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useAuthStore } from '~/stores/auth'

const authStore = useAuthStore()
const { apiFetch } = useApi()
const { t } = useLanguage()

// Menyimpan daftar game yang dimiliki pengguna.
const games = ref<any[]>([])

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
  background: var(--manga-paper, #F5F4EE);
  color: var(--manga-ink, #121212);
}

.library-layout {
  display: grid;
  grid-template-columns: 225px minmax(0, 1fr);
  min-height: calc(100vh - 60px);
  background: var(--manga-paper, #F5F4EE);
}

.library-sidebar {
  position: sticky;
  top: 0;
  display: flex;
  height: calc(100vh - 60px);
  flex-direction: column;
  overflow: hidden;
  background: #fff;
  border-right: 1px solid #121212;
}

.library-home {
  display: flex;
  align-items: center;
  gap: 9px;
  margin: 8px 7px 12px;
  padding: 10px;
  background: #121212;
  color: #fff;
  font-size: 12px;
  font-weight: 700;
  text-decoration: none;
  border-left: 4px solid #E60012;
  transition: background .2s ease;
}

.library-home:hover {
  background: #E60012;
}

.library-home span {
  font-size: 19px;
}

.sidebar-heading {
  display: flex;
  justify-content: space-between;
  padding: 9px 12px;
  color: #121212;
  font-size: 11px;
  font-weight: 900;
  letter-spacing: 1px;
  border-bottom: 1px solid #D8D8D8;
}

.sidebar-count {
  color: #E60012;
}

.sidebar-search {
  display: flex;
  align-items: center;
  gap: 8px;
  margin: 9px 8px;
  padding: 8px 9px;
  background: #F5F4EE;
  border: 1px solid #121212;
  color: #121212;
}

.sidebar-search span {
  font-size: 19px;
}

.sidebar-search input {
  width: 100%;
  min-width: 0;
  outline: none;
  background: transparent;
  color: #121212;
  font-size: 12px;
}

.sidebar-search input::placeholder {
  color: #777;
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
  background: #121212;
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
  color: #333;
  text-align: left;
  cursor: pointer;
  transition: background .2s ease, color .2s ease;
}

.sidebar-game:hover,
.sidebar-game.active {
  border-left-color: #E60012;
  background: #D8D8D8;
  color: #121212;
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
  background: #F5F4EE;
  border: 1px solid #121212;
  font-size: 12px;
}

.sidebar-game-name {
  overflow: hidden;
  font-size: 11px;
  font-weight: 600;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.sidebar-empty {
  padding: 12px;
  color: #777;
  font-size: 11px;
}

.library-main {
  min-width: 0;
  padding: 20px 24px 40px;
  background: var(--manga-paper, #F5F4EE);
}

.library-toolbar {
  display: flex;
  min-height: 38px;
  align-items: center;
  flex-wrap: wrap;
  gap: 22px;
  margin-bottom: 20px;
  padding-bottom: 12px;
  border-bottom: 2px solid #121212;
}

.library-toolbar-title {
  display: flex;
  align-items: center;
  gap: 7px;
  color: #121212;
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
  color: #E60012;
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
  color: #555;
  font-size: 10px;
  font-weight: 800;
  letter-spacing: .6px;
}

.library-sort select {
  padding: 6px 9px;
  border: 1px solid #121212;
  border-radius: 0;
  outline: none;
  background: #fff;
  color: #121212;
  font-size: 11px;
  cursor: pointer;
}

.library-sort select:focus {
  outline: 2px solid #E60012;
  outline-offset: 2px;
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

.library-cover {
  position: relative;
  overflow: hidden;
  width: 100%;
  aspect-ratio: 2 / 3;
  background: #D8D8D8;
  border: 1px solid #121212;
  box-shadow: 3px 3px 0 #121212;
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
  background-color: #D8D8D8;
  background-image: radial-gradient(#aaa 1px, transparent 1px);
  background-size: 6px 6px;
  font-size: 35px;
}

.cover-overlay {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  background: #121212a8;
  opacity: 0;
  transition: opacity .2s ease;
}

.cover-overlay span {
  padding: 9px 12px;
  background: #E60012;
  color: #fff;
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
  outline: 2px solid #E60012;
  outline-offset: 3px;
}

.library-game-info {
  padding: 9px 2px 0;
}

.library-game-info h2 {
  overflow: hidden;
  color: #121212;
  font-size: 12px;
  font-weight: 800;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.library-game-info span {
  display: block;
  overflow: hidden;
  margin-top: 4px;
  color: #666;
  font-size: 10px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.library-game-card:hover .library-game-info h2 {
  color: #E60012;
}

.library-message {
  padding: 70px 20px;
  color: #555;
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
  background: #fff;
  border: 1px solid #121212;
  box-shadow: 4px 4px 0 #121212;
  text-align: center;
}

.empty-icon {
  margin-bottom: 15px;
  font-size: 42px;
  filter: grayscale(1);
}

.library-empty h2 {
  color: #121212;
  font-family: Impact, "Arial Black", sans-serif;
  font-size: 24px;
  font-weight: 400;
  text-transform: uppercase;
}

.library-empty p {
  max-width: 420px;
  margin-top: 9px;
  color: #666;
  font-size: 13px;
}

.browse-button {
  margin-top: 22px;
  padding: 11px 23px;
  background: #E60012;
  color: #fff;
  font-family: Impact, "Arial Black", sans-serif;
  font-size: 13px;
  letter-spacing: .4px;
  text-decoration: none;
  transform: skew(-5deg);
  transition: background .2s ease;
}

.browse-button:hover {
  background: #121212;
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
    border-bottom: 1px solid #121212;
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
