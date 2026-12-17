<template>
  <div class="min-h-screen bg-[var(--gs-color-background)] flex flex-col justify-between">
    <!-- Header -->
    <TheHeader />

    <main class="w-full px-4 sm:px-6 lg:px-10 py-6 flex-1 w-full">
      <!-- Breadcrumb Navigation -->
      <nav class="flex items-center space-x-2 text-xs text-[var(--gs-color-text-muted)] mb-6">
        <NuxtLink to="/" class="hover:text-[var(--gs-color-accent)]">{{ t('footer.home') }}</NuxtLink>
        <span>/</span>
        <NuxtLink to="/products" class="hover:text-[var(--gs-color-accent)]">{{ t('productDetail.shop') }}</NuxtLink>
        <span>/</span>
        <NuxtLink :to="`/products?category_id=${product?.category_id}`" class="hover:text-[var(--gs-color-accent)]">
          {{ product?.category?.name || t('productDetail.department') }}
        </NuxtLink>
        <span>/</span>
        <span class="text-[var(--gs-color-text)] font-medium truncate max-w-xs">{{ product?.name }}</span>
      </nav>

      <!-- Main Product Card (Image 1 Style) -->
      <div v-if="product" class="bg-[var(--gs-color-surface-raised)] rounded-lg shadow-sm border border-[var(--gs-color-border)] p-6 md:p-8">
        <div class="grid grid-cols-1 lg:grid-cols-12 gap-8">
          <!-- Left Column: Vertical Thumbnails Strip + Large Main Preview -->
          <div class="lg:col-span-6 flex flex-col-reverse sm:flex-row gap-4">
            <!-- Vertical Thumbnails -->
            <div class="flex sm:flex-col gap-3 flex-shrink-0 overflow-x-auto">
              <button
                v-for="(img, idx) in galleryImages"
                :key="idx"
                @click="selectedImage = img"
                :class="[
                  'w-20 h-20 rounded border-2 p-1 bg-[var(--gs-color-surface-muted)] overflow-hidden transition flex items-center justify-center',
                  selectedImage === img ? 'border-[var(--gs-color-accent)] shadow-sm' : 'border-[var(--gs-color-border)] hover:border-[var(--gs-color-border)] opacity-70'
                ]"
              >
                <img
                  :src="img"
                  :alt="product.name"
                  class="w-full h-full object-contain"
                  @error="(e: any) => e.target.src = 'https://images.unsplash.com/photo-1507473885765-e6ed057f782c?w=600&auto=format&fit=crop&q=80'"
                />
              </button>
            </div>

            <!-- Big Main Image Preview -->
            <div class="flex-1 border border-[var(--gs-color-border)] rounded-lg p-6 bg-[var(--gs-color-surface-raised)] flex items-center justify-center relative group min-h-[360px] sm:min-h-[460px]">
              <span
                v-if="discountPercent > 0"
                class="absolute top-4 left-4 bg-[var(--gs-color-accent)] text-[var(--gs-color-text-on-accent)] text-xs font-bold px-2 py-0.5 rounded-sm"
              >
                -{{ discountPercent }}%
              </span>
              <img
                :src="selectedImage || product.image_url"
                :alt="product.name"
                class="max-h-[400px] w-auto max-w-full object-contain group-hover:scale-105 transition-transform duration-300"
                @error="(e: any) => e.target.src = 'https://images.unsplash.com/photo-1507473885765-e6ed057f782c?w=600&auto=format&fit=crop&q=80'"
              />
            </div>
          </div>

          <!-- Right Column: Product Info & Actions -->
          <div class="lg:col-span-6 flex flex-col justify-between">
            <div class="space-y-4">
              <!-- Title -->
              <h1 class="text-2xl sm:text-3xl font-extrabold text-[var(--gs-color-text)] leading-tight">
                {{ product.name }}
              </h1>

              <!-- Star Ratings & Review Count -->
              <div class="flex flex-wrap items-center gap-3 text-xs text-[var(--gs-color-text-muted)]">
                <div class="flex text-[var(--gs-color-accent)]">
                  <svg v-for="i in 5" :key="i" class="w-4 h-4 fill-current" viewBox="0 0 20 20">
                    <path d="M9.049 2.927c.3-.921 1.603-.921 1.902 0l1.07 3.292a1 1 0 00.95.69h3.462c.969 0 1.371 1.24.588 1.81l-2.8 2.034a1 1 0 00-.364 1.118l1.07 3.292c.3.921-.755 1.688-1.54 1.118l-2.8-2.034a1 1 0 00-1.175 0l-2.8 2.034c-.784.57-1.838-.197-1.539-1.118l1.07-3.292a1 1 0 00-.364-1.118L2.98 8.72c-.783-.57-.38-1.81.588-1.81h3.461a1 1 0 00.951-.69l1.07-3.292z"></path>
                  </svg>
                </div>
                <span>|</span>
                <span class="font-medium text-[var(--gs-color-text)]">({{ (product.sold_count || 1) * 2 }} {{ t('reviews') }})</span>
                <span>|</span>
                <a href="#reviews" class="text-[var(--gs-color-accent)] hover:underline font-semibold">{{ t('productDetail.addReview') }}</a>
              </div>

              <!-- Price -->
              <div class="flex flex-wrap items-baseline gap-3 pt-2">
                <span class="text-3xl font-black text-[var(--gs-color-text)]">
                  {{ formatRupiah(product.discount_price > 0 ? product.discount_price : product.price) }}
                </span>
                <span
                  v-if="product.discount_price > 0 && product.price > product.discount_price"
                  class="text-base text-[var(--gs-color-text-muted)] line-through"
                >
                  {{ formatRupiah(product.price) }}
                </span>
              </div>

              <!-- Bullet Points Specifications (Image 1 feature) -->
              <div class="py-3 border-y border-[var(--gs-color-border)] text-xs text-[var(--gs-color-text-muted)] space-y-2">
                <p class="flex items-center gap-2">
                  <span class="w-1.5 h-1.5 rounded-full bg-[var(--gs-color-text-muted)]"></span>
                  <span>{{ t('productDetail.spec1') }}</span>
                </p>
                <p class="flex items-center gap-2">
                  <span class="w-1.5 h-1.5 rounded-full bg-[var(--gs-color-text-muted)]"></span>
                  <span>{{ t('productDetail.spec2') }}</span>
                </p>
                <p class="flex items-center gap-2">
                  <span class="w-1.5 h-1.5 rounded-full bg-[var(--gs-color-text-muted)]"></span>
                  <span>{{ t('productDetail.spec3') }}</span>
                </p>
                <p class="flex items-center gap-2">
                  <span class="w-1.5 h-1.5 rounded-full bg-[var(--gs-color-text-muted)]"></span>
                  <span>{{ t('productDetail.spec4') }}</span>
                </p>
              </div>

              <!-- Availability -->
              <div class="text-xs">
                <span class="text-[var(--gs-color-text-muted)] font-medium">{{ t('productDetail.availability') }} </span>
                <span v-if="product.stock > 0" class="text-[var(--gs-color-accent)] font-bold">{{ t('productDetail.inStock').replace('{count}', String(product.stock)) }}</span>
                <span v-else class="text-[var(--gs-color-accent)] font-bold">{{ t('productDetail.outOfStock') }}</span>
              </div>

              <!-- Quantity Selector & ADD TO CART Button -->
              <div class="flex flex-wrap items-center gap-4 pt-3">
                <!-- Quantity Counter -->
                <div class="flex items-center border border-[var(--gs-color-border)] rounded overflow-hidden">
                  <button
                    @click="quantity > 1 ? quantity-- : null"
                    class="px-3.5 py-2.5 bg-[var(--gs-color-surface-muted)] hover:bg-[var(--gs-color-surface-muted)] hover:-translate-y-0.5 text-[var(--gs-color-text)] font-bold transition"
                  >
                    -
                  </button>
                  <input
                    v-model.number="quantity"
                    type="number"
                    min="1"
                    :max="product.stock"
                    class="w-14 text-center py-2.5 text-xs font-bold text-[var(--gs-color-text)] focus:outline-none"
                  />
                  <button
                    @click="quantity < product.stock ? quantity++ : null"
                    class="px-3.5 py-2.5 bg-[var(--gs-color-surface-muted)] hover:bg-[var(--gs-color-surface-muted)] hover:-translate-y-0.5 text-[var(--gs-color-text)] font-bold transition"
                  >
                    +
                  </button>
                </div>

                <!-- Big Yellow ADD TO CART Button -->
                <ComicButton variant="primary" :disabled="product.stock <= 0 || cartStore.loading" @click="handleAddToCart">
                  <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2.5" d="M16 11V7a4 4 0 00-8 0v4M5 9h14l1 12H4L5 9z"></path>
                  </svg>
                  <span>{{ t('productDetail.addToCart') }}</span>
                </ComicButton>
              </div>

              <!-- Actions: Wishlist, Compare, Share -->
              <div class="flex flex-wrap items-center gap-3 pt-3 text-xs text-[var(--gs-color-text-muted)] font-medium">
                <button
                  :title="t('wishlist.gamesOnly')"
                  @click="showToast(t('wishlist.gamesOnly'), 'info')"
                  class="flex items-center gap-1.5 transition"
                >
                  <svg
                    class="w-4 h-4 transition-transform duration-200 active:scale-125"
                    fill="none" stroke="currentColor"
                    viewBox="0 0 24 24"
                    stroke-width="2"
                  >
                    <path stroke-linecap="round" stroke-linejoin="round" d="M4.318 6.318a4.5 4.5 0 000 6.364L12 20.364l7.682-7.682a4.5 4.5 0 00-6.364-6.364L12 7.636l-1.318-1.318a4.5 4.5 0 00-6.364 0z"></path>
                  </svg>
                  <span>{{ t('wishlist.title') }}</span>
                </button>
                <span>|</span>
                <button disabled :title="t('common.unavailable')" class="flex items-center gap-1.5">
                  <svg class="w-4 h-4 text-[var(--gs-color-text-muted)]" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8 7h12m0 0l-4-4m4 4l-4 4m0 6H4m0 0l4 4m-4-4l4-4"></path>
                  </svg>
                  <span>{{ t('productDetail.compare') }}</span>
                </button>
                <span>|</span>
                <button @click="shareProduct" class="flex items-center gap-1.5 hover:text-[var(--gs-color-accent)] transition">
                  <svg class="w-4 h-4 text-[var(--gs-color-text-muted)]" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8.684 13.342C8.886 12.938 9 12.482 9 12c0-.482-.114-.938-.316-1.342m0 2.684a3 3 0 110-2.684m0 2.684l6.632 3.316m-6.632-6l6.632-3.316m0 0a3 3 0 105.367-2.684 3 3 0 00-5.367 2.684zm0 9.316a3 3 0 105.368 2.684 3 3 0 00-5.368-2.684z"></path>
                  </svg>
                  <span>{{ t('wishlist.share') }}</span>
                </button>
              </div>

              <!-- Metadata SKU, Category, Tags -->
              <div class="pt-4 border-t border-[var(--gs-color-border)] text-xs text-[var(--gs-color-text-muted)] space-y-1">
                <div>
                  <span class="font-bold text-[var(--gs-color-text)]">{{ t('productDetail.sku') }} </span>
                  <span>DK-{{ product.id * 1000 + 42 }}</span>
                </div>
                <div>
                  <span class="font-bold text-[var(--gs-color-text)]">{{ t('productDetail.categories') }} </span>
                  <span class="text-[var(--gs-color-accent)] font-medium">{{ product.category?.name || t('productDetail.department') }}</span>
                </div>
                <div>
                  <span class="font-bold text-[var(--gs-color-text)]">{{ t('productDetail.tags') }} </span>
                  <span>{{ t('productDetail.tagPopular') }}, {{ t('productDetail.tagTrending') }}, {{ t('productDetail.tagOfficial') }}, {{ product.slug }}</span>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- Bottom Tabs: Description, Additional Info, Reviews (Image 1 Style) -->
        <div class="mt-12 pt-8 border-t border-[var(--gs-color-border)]">
          <div class="flex flex-wrap items-center gap-4 border-b border-[var(--gs-color-border)] text-sm font-bold uppercase tracking-wider mb-6">
            <button
              @click="activeTab = 'desc'"
              :class="[
                'pb-3 border-b-2 transition',
                activeTab === 'desc' ? 'border-[var(--gs-color-accent)] text-[var(--gs-color-accent)]' : 'border-transparent text-[var(--gs-color-text-muted)] hover:text-[var(--gs-color-text)] hover:-translate-y-0.5'
              ]"
            >
              {{ t('productDetail.description') }}
            </button>
            <button
              @click="activeTab = 'info'"
              :class="[
                'pb-3 border-b-2 transition',
                activeTab === 'info' ? 'border-[var(--gs-color-accent)] text-[var(--gs-color-accent)]' : 'border-transparent text-[var(--gs-color-text-muted)] hover:text-[var(--gs-color-text)] hover:-translate-y-0.5'
              ]"
            >
              {{ t('productDetail.additionalInformation') }}
            </button>
            <button
              @click="activeTab = 'reviews'"
              :class="[
                'pb-3 border-b-2 transition',
                activeTab === 'reviews' ? 'border-[var(--gs-color-accent)] text-[var(--gs-color-accent)]' : 'border-transparent text-[var(--gs-color-text-muted)] hover:text-[var(--gs-color-text)] hover:-translate-y-0.5'
              ]"
            >
              {{ t('reviewsSuffix') }} ({{ (product.sold_count || 1) * 2 }})
            </button>
          </div>

          <!-- Tab Content -->
          <div class="text-xs text-[var(--gs-color-text-muted)] leading-relaxed w-full max-w-5xl">
            <div v-if="activeTab === 'desc'" class="space-y-4">
              <p class="text-sm text-[var(--gs-color-text)] font-medium">
                {{ product.description || t('productDetail.descriptionFallback') }}
              </p>
              <p>
                {{ t('productDetail.descriptionParagraph2') }}
              </p>
            </div>

            <div v-else-if="activeTab === 'info'" class="space-y-3">
              <table class="w-full max-w-lg border-collapse text-xs">
                <tbody>
                  <tr class="border-b border-[var(--gs-color-border)]">
                    <td class="py-2 font-bold text-[var(--gs-color-text)] w-40">{{ t('productDetail.weight') }}</td>
                    <td class="py-2 text-[var(--gs-color-text-muted)]">{{ t('productDetail.weightValue') }}</td>
                  </tr>
                  <tr class="border-b border-[var(--gs-color-border)]">
                    <td class="py-2 font-bold text-[var(--gs-color-text)]">{{ t('productDetail.dimensions') }}</td>
                    <td class="py-2 text-[var(--gs-color-text-muted)]">{{ t('productDetail.dimensionsValue') }}</td>
                  </tr>
                  <tr class="border-b border-[var(--gs-color-border)]">
                    <td class="py-2 font-bold text-[var(--gs-color-text)]">{{ t('productDetail.department') }}</td>
                    <td class="py-2 text-[var(--gs-color-text-muted)]">{{ product.category?.name }}</td>
                  </tr>
                  <tr class="border-b border-[var(--gs-color-border)]">
                    <td class="py-2 font-bold text-[var(--gs-color-text)]">{{ t('productDetail.warranty') }}</td>
                    <td class="py-2 text-[var(--gs-color-text-muted)]">{{ t('productDetail.warrantyValue') }}</td>
                  </tr>
                </tbody>
              </table>
            </div>

            <div v-else-if="activeTab === 'reviews'" class="space-y-4">
              <div class="bg-[var(--gs-color-surface-muted)] p-4 rounded-lg border border-[var(--gs-color-border)] space-y-2">
                <div class="flex items-center justify-between">
                  <div class="flex items-center gap-2">
                    <div class="w-8 h-8 rounded-full bg-[var(--gs-color-accent)] text-[var(--gs-color-text-on-accent)] flex items-center justify-center font-bold text-xs">
                      B
                    </div>
                    <div>
                      <strong class="text-[var(--gs-color-text)] block">Budi Santoso</strong>
                      <span class="text-[10px] text-[var(--gs-color-text-muted)]">{{ t('productDetail.verifiedBuyer') }}</span>
                    </div>
                  </div>
                  <div class="flex text-[var(--gs-color-accent)]">
                    <svg v-for="i in 5" :key="i" class="w-3.5 h-3.5 fill-current" viewBox="0 0 20 20"><path d="M9.049 2.927c.3-.921 1.603-.921 1.902 0l1.07 3.292a1 1 0 00.95.69h3.462c.969 0 1.371 1.24.588 1.81l-2.8 2.034a1 1 0 00-.364 1.118l1.07 3.292c.3.921-.755 1.688-1.54 1.118l-2.8-2.034a1 1 0 00-1.175 0l-2.8 2.034c-.784.57-1.838-.197-1.539-1.118l1.07-3.292a1 1 0 00-.364-1.118L2.98 8.72c-.783-.57-.38-1.81.588-1.81h3.461a1 1 0 00.951-.69l1.07-3.292z"></path></svg>
                  </div>
                </div>
                <p class="text-xs text-[var(--gs-color-text-muted)]">
                  {{ t('productDetail.reviewText') }}
                </p>
              </div>
            </div>
          </div>
        </div>
      </div>
    </main>

    <!-- Footer -->
    <TheFooter />
  </div>
</template>

<script setup lang="ts">
import { useApi } from '~/composables/useApi'
import { useFormat } from '~/composables/useFormat'
import { useCartStore } from '~/stores/cart'
import { useAuthStore } from '~/stores/auth'
import { useToast } from '~/composables/useToast'
import ComicButton from '~/components/comic/ComicButton.vue'
import type { ProductItem } from '~/components/ProductCard.vue'

const route = useRoute()
const api = useApi()
const { formatRupiah, calcDiscountPercent } = useFormat()
const cartStore = useCartStore()
const authStore = useAuthStore()
const { showToast } = useToast()
const { t } = useLanguage()


const product = ref<ProductItem | null>(null)
const quantity = ref(1)
const activeTab = ref('desc')
const selectedImage = ref('')

// Vertical gallery mock thumbnails
const galleryImages = computed(() => {
  if (!product.value) return []
  return [
    product.value.image_url,
    'https://images.unsplash.com/photo-1546868871-7041f2a55e12?w=500&auto=format&fit=crop&q=80',
    'https://images.unsplash.com/photo-1505740420928-5e560c06d30e?w=500&auto=format&fit=crop&q=80'
  ]
})

onMounted(async () => {
  try {
    const res: any = await api.get(`/products/${route.params.id}`)
    if (res && res.data) {
      product.value = res.data
      selectedImage.value = res.data.image_url
    }
  } catch (err) {
    console.error('Error fetching product details', err)
    showToast(t('productDetail.loadError'), 'error')
  }
})

const discountPercent = computed(() => {
  if (!product.value) return 0
  return calcDiscountPercent(product.value.price, product.value.discount_price)
})

const handleAddToCart = async () => {
  if (!product.value) return
  if (!authStore.isAuthenticated) {
    showToast(t('productDetail.signInToAdd'), 'warning')
    navigateTo('/login')
    return
  }

  const { success } = await cartStore.addToCart(product.value.id, quantity.value)
  if (success) {
    showToast(t('productDetail.addedToCart').replace('{count}', String(quantity.value)).replace('{name}', product.value.name), 'success')
  } else {
    showToast(t('productDetail.addError'), 'error')
  }
}

const shareProduct = async () => {
  try {
    await navigator.clipboard.writeText(window.location.href)
    showToast(t('productDetail.linkCopied'), 'success')
  } catch {
    showToast(t('wishlist.shareError'), 'error')
  }
}
</script>
