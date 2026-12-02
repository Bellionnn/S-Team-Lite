
<template>
  <div class="min-h-screen bg-[#1b2838] text-[#c7d5e0]">
    <TheHeader />

    <main class="mx-auto max-w-[1200px] px-4 pb-16 pt-7 sm:px-6">
      <!-- Store breadcrumb -->
      <div class="mb-5 flex items-center gap-2 text-xs text-[#8f98a0]">
        <NuxtLink to="/" class="hover:text-white">Store</NuxtLink>
        <span>/</span>
        <span class="text-[#66c0f4]">Discover Games</span>
      </div>

      <!-- Store banner -->
      <section class="relative mb-7 overflow-hidden bg-gradient-to-r from-[#18466b] via-[#17618b] to-[#123c5b]">
        <div class="absolute inset-0 opacity-20"
          style="background-image: radial-gradient(circle at 80% 20%, #8bd5ff 0, transparent 35%);">
        </div>

        <div class="relative px-6 py-8 sm:px-9 sm:py-10">
          <p class="mb-2 text-[11px] font-bold uppercase tracking-[0.22em] text-[#a4d7f5]">
            DukaMarket Store
          </p>

          <h1 class="text-2xl font-bold text-white sm:text-3xl">
            Browse Games
          </h1>

          <p class="mt-2 max-w-xl text-sm leading-relaxed text-[#c7e4f5]">
            Temukan game berikutnya untuk dimainkan. Jelajahi koleksi berdasarkan
            genre, popularitas, harga, dan tanggal rilis.
          </p>

          <div class="mt-5 inline-flex items-center gap-2 bg-black/20 px-3 py-2 text-xs text-white">
            <span class="font-bold text-[#66c0f4]">{{ pagination.total }}</span>
            game tersedia
          </div>
        </div>
      </section>

      <!-- Search -->
      <form
        class="mb-7 flex flex-col gap-2 sm:flex-row"
        @submit.prevent="applyFilters"
      >
        <div class="relative flex-1">
          <input
            v-model="searchInput"
            type="search"
            placeholder="Search for games..."
            class="w-full border border-[#316282] bg-[#243447] px-4 py-3.5 pr-12 text-[15px] text-white outline-none placeholder:text-[#8f98a0] focus:border-[#66c0f4]"
          />

          <span class="pointer-events-none absolute right-4 top-1/2 -translate-y-1/2 text-[#66c0f4]">
            <svg class="h-5 w-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <circle cx="11" cy="11" r="7" />
              <path d="m20 20-4-4" />
            </svg>
          </span>
        </div>

        <button
          type="submit"
          class="bg-gradient-to-r from-[#47a8d8] to-[#1a6e9f] px-9 py-3.5 text-[15px] font-bold text-white transition hover:brightness-110"
        >
          Search
        </button>
      </form>

      <!-- Main catalog layout -->
      <div class="grid grid-cols-1 gap-6 lg:grid-cols-[240px_minmax(0,1fr)]">

        <!-- Sidebar -->
        <aside class="space-y-5">
          <!-- Browse categories -->
          <section>
            <h2 class="mb-2 border-b border-[#33485c] pb-2 text-xs font-bold uppercase tracking-[0.16em] text-[#66c0f4]">
              Browse Categories
            </h2>

            <nav class="space-y-1 text-[15px]">
              <NuxtLink
                to="/games"
                class="block px-3 py-2 transition hover:bg-[#263e53] hover:text-white"
                :class="!filters.genre && !filters.priceType ? 'bg-[#263e53] text-white' : 'text-[#c7d5e0]'"
              >
                All Games
              </NuxtLink>

              <NuxtLink
                to="/games?sort=latest"
                class="block px-3 py-2 text-[#c7d5e0] transition hover:bg-[#263e53] hover:text-white"
              >
                New Releases
              </NuxtLink>

              <NuxtLink
                to="/games?sort=popular"
                class="block px-3 py-2 text-[#c7d5e0] transition hover:bg-[#263e53] hover:text-white"
              >
                Most Popular
              </NuxtLink>

              <NuxtLink
                to="/games?is_free=true"
                class="block px-3 py-2 text-[#c7d5e0] transition hover:bg-[#263e53] hover:text-white"
              >
                Free to Play
              </NuxtLink>
            </nav>
          </section>

          <!-- Genre -->
          <section>
            <h2 class="mb-2 border-b border-[#33485c] pb-2 text-xs font-bold uppercase tracking-[0.16em] text-[#66c0f4]">
              Browse by Genre
            </h2>

            <div class="max-h-[290px] space-y-1 overflow-y-auto pr-1">
              <button
                v-for="genre in genres"
                :key="genre.id"
                type="button"
                class="block w-full px-3 py-2 text-left text-[15px] transition hover:bg-[#263e53] hover:text-white"
                :class="filters.genre === genre.slug ? 'bg-[#263e53] text-[#66c0f4]' : 'text-[#c7d5e0]'"
                @click="filters.genre = filters.genre === genre.slug ? '' : genre.slug; applyFilters()"
              >
                {{ genre.name }}
              </button>
            </div>
          </section>

          <!-- Price filter -->
          <section class="bg-[#16202d] p-4">
            <div class="mb-3 flex items-center justify-between">
              <h2 class="text-xs font-bold uppercase tracking-[0.16em] text-[#66c0f4]">
                Narrow by Price
              </h2>
              <button
                type="button"
                class="text-[11px] text-[#8f98a0] hover:text-white"
                @click="resetFilters"
              >
                Reset
              </button>
            </div>

            <select
              v-model="filters.pricePreset"
              class="w-full border border-[#33485c] bg-[#1b2838] px-3 py-2 text-xs text-white outline-none focus:border-[#66c0f4]"
              @change="applyPricePreset"
            >
              <option value="">All Prices</option>
              <option value="free">Free to Play</option>
              <option value="paid">Paid Games</option>
              <option value="under50">Under Rp50.000</option>
              <option value="50to100">Rp50.000 – Rp100.000</option>
              <option value="100to250">Rp100.000 – Rp250.000</option>
              <option value="over250">Over Rp250.000</option>
            </select>

            <p class="mt-2 text-[10px] leading-relaxed text-[#8295a5]">
              Choose a price range to filter games.
            </p>
          </section>
        </aside>

        <!-- Game catalog -->
        <section class="min-w-0">
          <!-- Catalog heading -->
          <div class="mb-4 flex flex-col justify-between gap-3 border-b border-[#33485c] pb-3 sm:flex-row sm:items-end">
            <div>
              <h1 class="text-xl font-bold text-white sm:text-2xl">{{ catalogTitle }}</h1>

              <p class="mt-1 text-xs text-[#8f98a0]">
                Showing {{ games.length }} of {{ pagination.total }} games
              </p>
            </div>

            <div class="flex items-center gap-2">
              <label for="game-sort" class="whitespace-nowrap text-xs text-[#8f98a0]">
                Sort by
              </label>

              <select
                id="game-sort"
                v-model="filters.sort"
                class="border border-[#33485c] bg-[#243447] px-3 py-2 text-xs text-white outline-none focus:border-[#66c0f4]"
                @change="applyFilters"
              >
                <option value="latest">Release Date</option>
                <option value="popular">Most Popular</option>
                <option value="price_asc">Price: Low to High</option>
                <option value="price_desc">Price: High to Low</option>
                <option value="name">Name A-Z</option>
              </select>
            </div>
          </div>

          <!-- Active filters -->
          <div
            v-if="filters.genre || filters.priceType || searchInput"
            class="mb-4 flex flex-wrap items-center gap-2 text-xs"
          >
            <span class="text-[#8f98a0]">Active filters:</span>

            <span
              v-if="filters.genre"
              class="bg-[#263e53] px-2 py-1 text-[#66c0f4]"
            >
              {{ genres.find(g => g.slug === filters.genre)?.name || filters.genre }}
            </span>

            <span
              v-if="filters.priceType"
              class="bg-[#263e53] px-2 py-1 text-[#66c0f4]"
            >
              {{ filters.priceType === 'free' ? 'Free Games' : 'Paid Games' }}
            </span>

            <button
              type="button"
              class="text-[#8f98a0] underline hover:text-white"
              @click="resetFilters"
            >
              Clear all
            </button>
          </div>

          <!-- Loading -->
          <div
            v-if="loading"
            class="grid grid-cols-2 gap-3 sm:grid-cols-3 xl:grid-cols-4"
          >
            <div
              v-for="n in 8"
              :key="n"
              class="animate-pulse overflow-hidden bg-[#16202d]"
            >
              <div class="aspect-[3/4] bg-[#263e53]"></div>
              <div class="space-y-2 p-3">
                <div class="h-3 rounded bg-[#263e53]"></div>
                <div class="h-2 w-2/3 rounded bg-[#263e53]"></div>
              </div>
            </div>
          </div>

          <!-- Error -->
          <div
            v-else-if="errorMessage"
            class="border border-red-500/30 bg-[#16202d] p-10 text-center"
          >
            <p class="font-bold text-red-300">
              Failed to load games
            </p>

            <p class="mt-2 text-sm text-[#8f98a0]">
              {{ errorMessage }}
            </p>

            <button
              type="button"
              class="mt-5 bg-[#287ba5] px-5 py-2 text-sm font-bold text-white hover:bg-[#3697c8]"
              @click="loadGames"
            >
              Try Again
            </button>
          </div>

          <!-- Games -->
          <div
            v-else-if="games.length"
            class="grid grid-cols-2 gap-3 sm:grid-cols-3 xl:grid-cols-4"
          >
            <GameCard
              v-for="game in games"
              :key="game.id"
              :game="game"
            />
          </div>

          <!-- Empty -->
          <div
            v-else
            class="border border-[#33485c] bg-[#16202d] px-5 py-16 text-center"
          >
            <svg
              class="mx-auto mb-4 h-12 w-12 text-[#526779]"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="1.4"
            >
              <circle cx="11" cy="11" r="7" />
              <path d="m20 20-4-4" />
            </svg>

            <h3 class="text-lg font-bold text-white">
              No games found
            </h3>

            <p class="mt-2 text-sm text-[#8f98a0]">
              Coba ubah kata pencarian atau filter yang digunakan.
            </p>

            <button
              type="button"
              class="mt-5 text-sm text-[#66c0f4] hover:text-white"
              @click="resetFilters"
            >
              Clear filters
            </button>
          </div>

          <!-- Pagination -->
          <div
            v-if="!loading && !errorMessage && pagination.totalPages > 1"
            class="mt-8 flex flex-wrap items-center justify-center gap-3 border-t border-[#33485c] pt-6"
          >
            <button
              type="button"
              :disabled="pagination.page <= 1"
              class="bg-[#263e53] px-4 py-2 text-xs text-white transition hover:bg-[#315b78] disabled:cursor-not-allowed disabled:opacity-30"
              @click="changePage(pagination.page - 1)"
            >
              Previous
            </button>

            <span class="text-xs text-[#8f98a0]">
              Page {{ pagination.page }} of {{ pagination.totalPages }}
            </span>

            <button
              type="button"
              :disabled="pagination.page >= pagination.totalPages"
              class="bg-[#263e53] px-4 py-2 text-xs text-white transition hover:bg-[#315b78] disabled:cursor-not-allowed disabled:opacity-30"
              @click="changePage(pagination.page + 1)"
            >
              Next
            </button>
          </div>
        </section>
      </div>
    </main>

    <TheFooter />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'

interface Genre {
  id: number
  name: string
  slug: string
}

interface Game {
  id: number
  name: string
  slug: string
  short_description?: string
  price: number
  discount_price: number
  currency: string
  is_free: boolean
  cover_image_url?: string
  rating_average: number
  rating_count: number
  genres?: Genre[]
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
const route = useRoute()
const router = useRouter()

const games = ref<Game[]>([])
const genres = ref<Genre[]>([])
const loading = ref(false)
const errorMessage = ref('')
const searchInput = ref('')

const filters = reactive({
  genre: '',
  priceType: '',
  minPrice: '',
  maxPrice: '',
  pricePreset: '',
  sort: 'latest'
})

const catalogTitle = computed(() => {
  const genreName = genres.value.find(
    genre => genre.slug === filters.genre
  )?.name

  if (genreName) return `${genreName} Games`
  if (searchInput.value.trim()) return `Search: ${searchInput.value.trim()}`
  if (filters.pricePreset === 'free') return 'Free to Play Games'
  if (filters.pricePreset === 'paid') return 'Paid Games'

  return 'All Games'
})
const pagination = reactive({
  page: 1,
  limit: 12,
  total: 0,
  totalPages: 0
})

const loadGenres = async () => {
  try {
    const response = await apiFetch<GenreResponse>('/genres')
    genres.value = response.data || []
  } catch (error) {
    console.error('Gagal memuat genre:', error)
  }
}

const loadGames = async () => {
  loading.value = true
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

    const response = await apiFetch<GameListResponse>('/games', {
      query
    })

    games.value = response.data || []
    pagination.page = response.pagination.page
    pagination.total = response.pagination.total
    pagination.totalPages = response.pagination.total_pages
  } catch (error: any) {
    console.error('Gagal memuat game:', error)

    errorMessage.value =
      error?.data?.message ||
      error?.message ||
      'Tidak dapat terhubung ke server.'
  } finally {
    loading.value = false
  }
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

  window.scrollTo({
    top: 0,
    behavior: 'smooth'
  })
}

const resetFilters = async () => {
  searchInput.value = ''
  filters.genre = ''
  filters.priceType = ''
  filters.minPrice = ''
  filters.maxPrice = ''
  filters.pricePreset = ''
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
  filters.sort = queryValue(route.query.sort) || 'latest'

  const free = queryValue(route.query.is_free)
  filters.priceType = free === 'true' ? 'free' : free === 'false' ? 'paid' : ''

  filters.minPrice = queryValue(route.query.min_price)
  filters.maxPrice = queryValue(route.query.max_price)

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
  syncFiltersFromRoute()
  await Promise.all([loadGenres(), loadGames()])
})

watch(() => route.fullPath, async () => {
  syncFiltersFromRoute()
  await loadGames()
})</script>
