
<template>
  <NuxtLink
    :to="`/games/${game.slug}`"
    class="game-card group block overflow-hidden bg-[#141416] transition duration-200 hover:bg-[#26262b] hover:shadow-[6px_6px_0_#b9000e]"
  >
    <!-- Game Cover -->
    <div class="relative aspect-[16/9] overflow-hidden bg-[#0b0b0d]">
      <img
        v-if="!imageFailed && game.cover_image_url"
        :src="game.cover_image_url"
        :alt="game.name"
        loading="lazy"
        class="h-full w-full object-cover transition duration-500 group-hover:scale-[1.04]"
        @error="imageFailed = true"
      />

      <!-- Fallback -->
      <div
        v-else
        class="flex h-full w-full flex-col items-center justify-center bg-gradient-to-br from-[#26262b] to-[#0e0e10] p-4 text-center"
      >
        <svg
          class="mb-2 h-10 w-10 text-[#f2ead9]"
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="1.4"
        >
          <rect x="3" y="4" width="18" height="16" rx="2" />
          <path d="m3 15 5-5 4 4 3-3 6 6" />
          <circle cx="16" cy="8" r="1.5" />
        </svg>

        <span class="line-clamp-2 text-sm font-bold text-white">
          {{ game.name }}
        </span>
      </div>

      <!-- Wishlist -->
      <button
        type="button"
        class="absolute right-2 top-2 z-20 flex h-9 w-9 items-center justify-center rounded-full bg-[#0b0b0d]/90 text-[#f2ead9] shadow-lg transition hover:bg-[#e60012] hover:text-white"
        :class="{ 'text-[#e60012]': wishlistStore.isInWishlist(game.id) }"
        :disabled="wishlistStore.isLoading || wishlistStore.pending"
        :aria-pressed="wishlistStore.isInWishlist(game.id)"
        :aria-label="t('wishlist.title')"
        :title="wishlistStore.isInWishlist(game.id) ? t('gameDetail.onWishlist') : t('gameDetail.addToWishlist')"
        @click.stop.prevent="wishlistStore.toggleWishlist(game)"
      >
        <svg
          class="h-5 w-5"
          viewBox="0 0 24 24"
          :fill="wishlistStore.isInWishlist(game.id) ? 'currentColor' : 'none'"
          stroke="currentColor"
          stroke-width="2"
        >
          <path d="M20.8 4.6a5.5 5.5 0 0 0-7.8 0L12 5.7l-1.1-1.1a5.5 5.5 0 0 0-7.8 7.8l1.1 1.1L12 21l7.8-7.5 1.1-1.1a5.5 5.5 0 0 0-.1-7.8Z" />
        </svg>
      </button>

      <!-- Owned badge -->
      <ComicBadge
        v-if="game.is_owned"
        variant="black"
        class="absolute left-2 top-2 z-20 shadow"
      >
        {{ t('owned') }}
      </ComicBadge>

      <!-- Discount / Seasonal Sale -->
      <ComicBadge
        v-if="onSeasonalSale"
        variant="primary"
        class="absolute left-2 top-2 shadow"
      >
        -{{ seasonalDiscountPercent }}%
      </ComicBadge>

      <ComicBadge
        v-else-if="discountPercent > 0"
        variant="primary"
        class="absolute left-2 top-2 shadow"
      >
        -{{ discountPercent }}%
      </ComicBadge>

      <ComicBadge
        v-else-if="game.is_free"
        variant="primary"
        class="absolute left-2 top-2 shadow"
      >
        {{ t('freeToPlay') }}
      </ComicBadge>

      <!-- Hover label -->
      <div
        class="absolute inset-0 flex items-center justify-center bg-black/0 opacity-0 transition duration-200 group-hover:bg-black/25 group-hover:opacity-100"
      >
        <span class="bg-[#e60012] px-4 py-2 text-xs font-bold text-white shadow-lg">
          VIEW DETAILS
        </span>
      </div>
    </div>

    <!-- Game information -->
    <div class="space-y-3 p-4">
      <h3
        class="line-clamp-1 text-base font-semibold text-[#f2ead9] transition group-hover:text-white"
      >
        {{ game.name }}
      </h3>

      <p class="line-clamp-1 min-h-[18px] text-xs text-[#767066]">
        {{ genreNames || 'Digital Game' }}
      </p>

      <p class="line-clamp-2 min-h-[38px] text-xs leading-relaxed text-[#767066]">
        {{ game.short_description || 'Discover this game and start your next adventure.' }}
      </p>

      <!-- Rating and price -->
      <div class="flex min-h-[44px] items-end justify-between gap-2 border-t border-white/5 pt-2">
        <div
          v-if="game.rating_count > 0"
          class="flex items-center gap-1 text-xs text-[#767066]"
          :title="`${formatNumber(game.rating_count)} ${t('reviews')}`"
        >
          <svg
            class="h-3.5 w-3.5 shrink-0 text-[#f2ead9]"
            viewBox="0 0 24 24"
            fill="currentColor"
          >
            <path d="m12 2.5 2.9 5.9 6.5.9-4.7 4.6 1.1 6.5-5.8-3.1-5.8 3.1 1.1-6.5-4.7-4.6 6.5-.9L12 2.5Z" />
          </svg>

          <span>{{ formatRating(game.rating_average, game.rating_count) }}</span>
        </div>

        <div v-else class="text-xs text-[#767066]">
          {{ t('noUserReviews') }}
        </div>

        <div class="flex min-w-0 flex-col items-end">
          <template v-if="game.is_free">
            <span class="bg-[#26262b] px-2.5 py-1.5 text-sm font-semibold text-[#f2ead9]">
          {{ t('free') }}
            </span>
          </template>

          <template v-else-if="onSeasonalSale">
            <span class="text-[11px] text-[#767066] line-through">
              {{ formatRupiah(game.base_price) }}
            </span>
            <span class="bg-[#e60012] px-2.5 py-1.5 text-sm font-bold text-[#f2ead9]">
              {{ formatRupiah(salePrice) }}
            </span>
          </template>

          <template v-else-if="hasDiscount">
            <span class="text-[11px] text-[#767066] line-through">
              {{ formatRupiah(game.price) }}
            </span>

            <span class="bg-[#e60012] px-2.5 py-1.5 text-sm font-bold text-[#f2ead9]">
              {{ formatRupiah(game.discount_price) }}
            </span>
          </template>

          <template v-else>
            <span class="bg-[#26262b] px-2.5 py-1.5 text-sm font-semibold text-[#f2ead9]">
              {{ formatRupiah(game.price) }}
            </span>
          </template>
        </div>
      </div>
    </div>
  </NuxtLink>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import ComicBadge from '~/components/comic/ComicBadge.vue'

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
  price: number
  discount_price: number
  currency: string
  is_free: boolean
  cover_image_url?: string
  rating_average: number
  rating_count: number
  genres?: GameGenre[]
  is_owned?: boolean
  effective_price?: number
  base_price?: number
  seasonal_sale_name?: string
  seasonal_sale_slug?: string
  sale_discount_amount?: number
}

const props = defineProps<{
  game: Game
}>()

const { formatRupiah, calcDiscountPercent, formatRating, formatNumber } = useFormat()
const { t } = useLanguage()

const imageFailed = ref(false)
const wishlistStore = useWishlistStore()
const authStore = useAuthStore()

onMounted(() => {
  if (authStore.isAuthenticated) {
    void wishlistStore.fetchWishlist()
  }
})

const genreNames = computed(() =>
  props.game.genres?.map(genre => genre.name).join(', ') || ''
)

const hasDiscount = computed(() =>
  !props.game.is_free &&
  props.game.discount_price > 0 &&
  props.game.discount_price < props.game.price
)

const discountPercent = computed(() =>
  hasDiscount.value
    ? calcDiscountPercent(props.game.price, props.game.discount_price)
    : 0
)

const onSeasonalSale = computed(() =>
  !props.game.is_free &&
  Boolean(props.game.seasonal_sale_name) &&
  Number(props.game.effective_price) < Number(props.game.base_price ?? props.game.price)
)

const seasonalDiscountPercent = computed(() =>
  onSeasonalSale.value
    ? calcDiscountPercent(Number(props.game.base_price ?? props.game.price), Number(props.game.effective_price ?? props.game.price))
    : 0
)

const salePrice = computed(() =>
  onSeasonalSale.value ? Number(props.game.effective_price ?? props.game.price) : props.game.discount_price
)
</script>

<style scoped>
.game-card {
  min-width: 0;
}

.game-card:focus-visible {
  outline: 2px solid #f2ead9;
  outline-offset: 2px;
}
</style>
