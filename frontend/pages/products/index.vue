<template>
  <div class="min-h-screen bg-[#f4f5f8] flex flex-col justify-between">
    <TheHeader />

    <main class="w-full px-4 sm:px-6 lg:px-10 py-6 flex-1">
      <!-- Breadcrumb -->
      <nav class="flex items-center space-x-2 text-xs text-gray-500 mb-6">
        <NuxtLink to="/" class="hover:text-[#233a95]">{{ t('footer.home') }}</NuxtLink>
        <span>/</span>
        <span class="text-gray-900 font-medium">{{ t('products.breadcrumb') }}</span>
      </nav>

      <div class="flex flex-col md:flex-row gap-6">
        <!-- Sidebar Filter (Left Column) -->
        <aside class="w-full md:w-64 flex-shrink-0 bg-white p-5 rounded-lg shadow-sm border border-gray-200 h-fit">
          <div class="flex items-center gap-2 pb-3 mb-4 border-b border-gray-200">
            <svg class="w-4 h-4 text-[#233a95]" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2.5" d="M3 4a1 1 0 011-1h16a1 1 0 011 1v2.586a1 1 0 01-.293.707l-6.414 6.414a1 1 0 00-.293.707V17l-4 4v-6.586a1 1 0 00-.293-.707L3.293 7.293A1 1 0 013 6.586V4z"></path>
            </svg>
            <h3 class="font-extrabold text-xs text-gray-900 uppercase tracking-wider">{{ t('products.filterCatalog') }}</h3>
          </div>

          <!-- Filter Categories -->
          <div class="mb-6">
            <h4 class="font-bold text-xs text-gray-700 uppercase mb-2.5">{{ t('products.allDepartments') }}</h4>
            <div class="space-y-1 text-xs max-h-60 overflow-y-auto pr-1">
              <button
                @click="selectCategory('')"
                :class="[
                  'w-full text-left py-1.5 px-2.5 rounded transition flex items-center justify-between',
                  selectedCategory === '' ? 'bg-blue-50 text-[#233a95] font-bold' : 'text-gray-600 hover:text-gray-900'
                ]"
              >
                <span>{{ t('allProduct') }}</span>
                <span v-if="selectedCategory === ''">✓</span>
              </button>
              <button
                v-for="cat in categories"
                :key="cat.id"
                @click="selectCategory(String(cat.id))"
                :class="[
                  'w-full text-left py-1.5 px-2.5 rounded transition flex items-center justify-between',
                  selectedCategory === String(cat.id) ? 'bg-blue-50 text-[#233a95] font-bold' : 'text-gray-600 hover:text-gray-900'
                ]"
              >
                <span class="truncate">{{ cat.name }}</span>
                <span v-if="selectedCategory === String(cat.id)">✓</span>
              </button>
            </div>
          </div>

          <!-- Filter Price Range -->
          <div class="mb-6 pt-4 border-t border-gray-100">
            <h4 class="font-bold text-xs text-gray-700 uppercase mb-2.5">{{ t('products.priceRange') }}</h4>
            <div class="space-y-2">
              <input
                v-model="minPrice"
                type="number"
                :placeholder="t('products.minPlaceholder')"
                class="w-full px-3 py-1.5 text-xs border border-gray-300 rounded focus:outline-none focus:border-[#233a95]"
              />
              <input
                v-model="maxPrice"
                type="number"
                :placeholder="t('products.maxPlaceholder')"
                class="w-full px-3 py-1.5 text-xs border border-gray-300 rounded focus:outline-none focus:border-[#233a95]"
              />
              <button
                @click="applyFilters"
                class="w-full bg-[#233a95] hover:bg-[#1a2b6b] text-white py-2 rounded text-xs font-bold shadow-sm transition uppercase tracking-wider"
              >
                {{ t('products.applyFilter') }}
              </button>
            </div>
          </div>

          <!-- Reset Filter -->
          <button
            @click="resetFilters"
            class="w-full border border-gray-300 text-gray-600 hover:text-red-600 hover:border-red-400 py-1.5 rounded text-xs font-medium transition"
          >
            {{ t('products.clearAllFilters') }}
          </button>
        </aside>

        <!-- Product Area (Right Column) -->
        <div class="flex-1">
          <!-- Top Sort & Count Bar -->
          <div class="bg-white p-3.5 rounded-lg shadow-sm border border-gray-200 mb-5 flex flex-wrap items-center justify-between gap-3 text-xs">
            <div class="flex items-center gap-2 flex-wrap">
              <span class="text-gray-500 font-medium">{{ t('products.sortBy') }}</span>
              <button
                @click="changeSort('latest')"
                :class="[
                  'px-3 py-1.5 rounded transition font-semibold',
                  sortOption === 'latest' ? 'bg-[#233a95] text-white' : 'bg-gray-100 text-gray-700 hover:bg-gray-200'
                ]"
              >
                {{ t('products.latest') }}
              </button>
              <button
                @click="changeSort('popular')"
                :class="[
                  'px-3 py-1.5 rounded transition font-semibold',
                  sortOption === 'popular' ? 'bg-[#233a95] text-white' : 'bg-gray-100 text-gray-700 hover:bg-gray-200'
                ]"
              >
                {{ t('products.popular') }}
              </button>
              <button
                @click="changeSort('price_asc')"
                :class="[
                  'px-3 py-1.5 rounded transition font-semibold',
                  sortOption === 'price_asc' ? 'bg-[#233a95] text-white' : 'bg-gray-100 text-gray-700 hover:bg-gray-200'
                ]"
              >
                {{ t('catalog.priceLowHigh') }}
              </button>
              <button
                @click="changeSort('price_desc')"
                :class="[
                  'px-3 py-1.5 rounded transition font-semibold',
                  sortOption === 'price_desc' ? 'bg-[#233a95] text-white' : 'bg-gray-100 text-gray-700 hover:bg-gray-200'
                ]"
              >
                {{ t('catalog.priceHighLow') }}
              </button>
            </div>

            <div class="text-gray-500 font-medium">
              {{ t('products.showing').replace('{count}', String(products.length)) }}
            </div>
          </div>

          <!-- Search Query Info -->
          <div v-if="searchQuery" class="text-xs text-gray-600 mb-4 bg-white p-3 rounded border border-gray-200">
            {{ t('products.searchResults') }} <strong class="text-[#233a95]">"{{ searchQuery }}"</strong>
          </div>

          <!-- Products Grid -->
          <div v-if="loading" class="bg-white p-16 text-center text-gray-400 rounded-lg shadow-sm border border-gray-200 text-xs">
            {{ t('products.loading') }}
          </div>

          <div v-else-if="failed" class="gs-error" role="alert">
            {{ t('common.loadFailed') }} <button @click="fetchProducts">{{ t('catalog.tryAgain') }}</button>
          </div>
          <div v-else-if="products.length > 0" class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-4 xl:grid-cols-5 2xl:grid-cols-6 gap-4">
            <ProductCard
              v-for="product in products"
              :key="product.id"
              :product="product"
            />
          </div>

          <!-- Empty State -->
          <div v-else class="bg-white p-16 text-center rounded-lg shadow-sm border border-gray-200">
            <svg class="w-16 h-16 text-gray-300 mx-auto mb-3" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M9.172 16.172a4 4 0 015.656 0M9 10h.01M15 10h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"></path>
            </svg>
            <h4 class="font-bold text-gray-800 mb-1 text-sm">{{ t('products.noProducts') }}</h4>
            <p class="text-xs text-gray-500 mb-4">{{ t('products.noProductsHint') }}</p>
            <button
              @click="resetFilters"
              class="bg-[#233a95] text-white px-6 py-2 rounded text-xs font-bold shadow-sm hover:bg-[#1a2b6b] transition"
            >
              {{ t('catalog.clearFilters') }}
            </button>
          </div>
        </div>
      </div>
    </main>

    <TheFooter />
  </div>
</template>

<script setup lang="ts">
import { useApi } from '~/composables/useApi'
import type { ProductItem } from '~/components/ProductCard.vue'
import type { CategoryItem } from '~/components/CategoryGrid.vue'

const route = useRoute()
const router = useRouter()
const api = useApi()
const { t } = useLanguage()

const products = ref<ProductItem[]>([])
const categories = ref<CategoryItem[]>([])
const loading = ref(true)
const failed = ref(false)

const searchQuery = ref(String(route.query.q || ''))
const selectedCategory = ref(String(route.query.category_id || ''))
const minPrice = ref(String(route.query.min_price || ''))
const maxPrice = ref(String(route.query.max_price || ''))
const sortOption = ref(String(route.query.sort || 'latest'))

const fetchCategories = async () => {
  try {
    const res: any = await api.get('/categories')
    if (res && res.data) {
      categories.value = res.data
    }
  } catch (err) {
    console.error('Error fetching categories', err)
  }
}

const fetchProducts = async () => {
  failed.value = false
  loading.value = true
  try {
    const queryParams: Record<string, string> = {}
    if (searchQuery.value) queryParams.q = searchQuery.value
    if (selectedCategory.value) queryParams.category_id = selectedCategory.value
    if (minPrice.value) queryParams.min_price = minPrice.value
    if (maxPrice.value) queryParams.max_price = maxPrice.value
    if (sortOption.value) queryParams.sort = sortOption.value

    const qs = new URLSearchParams(queryParams).toString()
    const res: any = await api.get(`/products${qs ? '?' + qs : ''}`)
    if (res && res.data) {
      products.value = res.data
    }
  } catch (err) {
    failed.value = true
  } finally {
    loading.value = false
  }
}

watch(() => route.query, () => {
  searchQuery.value = String(route.query.q || '')
  selectedCategory.value = String(route.query.category_id || '')
  fetchProducts()
})

const selectCategory = (catId: string) => {
  selectedCategory.value = catId
  applyFilters()
}

const changeSort = (sort: string) => {
  sortOption.value = sort
  applyFilters()
}

const applyFilters = () => {
  const query: Record<string, string> = {}
  if (searchQuery.value) query.q = searchQuery.value
  if (selectedCategory.value) query.category_id = selectedCategory.value
  if (minPrice.value) query.min_price = minPrice.value
  if (maxPrice.value) query.max_price = maxPrice.value
  if (sortOption.value && sortOption.value !== 'latest') query.sort = sortOption.value

  router.push({ path: '/products', query })
}

const resetFilters = () => {
  searchQuery.value = ''
  selectedCategory.value = ''
  minPrice.value = ''
  maxPrice.value = ''
  sortOption.value = 'latest'
  router.push({ path: '/products' })
}

onMounted(() => {
  fetchCategories()
  fetchProducts()
})
</script>
