
<template>
  <NuxtLink
    :to="`/games/${game.slug}`"
    class="game-card group block overflow-hidden bg-[#16202d] transition duration-200 hover:bg-[#263e53] hover:shadow-[0_0_16px_rgba(102,192,244,0.18)]"
  >
    <!-- Game Cover -->
    <div class="relative aspect-[16/9] overflow-hidden bg-[#0e1722]">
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
        class="flex h-full w-full flex-col items-center justify-center bg-gradient-to-br from-[#1b4260] to-[#101923] p-4 text-center"
      >
        <svg
          class="mb-2 h-10 w-10 text-[#66c0f4]"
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
        class="absolute right-2 top-2 z-20 flex h-9 w-9 items-center justify-center rounded-full bg-[#0e1722]/90 text-[#c7d5e0] shadow-lg transition hover:bg-[#1a9fff] hover:text-white"
        :class="{ 'text-[#ff6b6b]': wishlistStore.isInWishlist(game.id) }"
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
      <div
        v-if="game.is_owned"
        class="absolute left-2 top-2 z-20 bg-[#263e53] px-2 py-1 text-xs font-bold text-[#c7d5e0] shadow"
      >
        {{ t('owned') }}
      </div>

      <!-- Discount -->
      <div
        v-if="discountPercent > 0"
        class="absolute left-2 top-2 bg-[#4c6b22] px-2 py-1 text-xs font-extrabold text-[#beee11] shadow"
      >
        -{{ discountPercent }}%
      </div>

      <div
        v-else-if="game.is_free"
        class="absolute left-2 top-2 bg-[#1a9fff] px-2 py-1 text-xs font-bold text-white shadow"
      >
        {{ t('freeToPlay') }}
      </div>

      <!-- Hover label -->
      <div
        class="absolute inset-0 flex items-center justify-center bg-black/0 opacity-0 transition duration-200 group-hover:bg-black/25 group-hover:opacity-100"
      >
        <span class="bg-[#1a9fff] px-4 py-2 text-xs font-bold text-white shadow-lg">
          VIEW DETAILS
        </span>
      </div>
    </div>

    <!-- Game information -->
    <div class="space-y-3 p-4">
      <h3
        class="line-clamp-1 text-base font-semibold text-[#c7d5e0] transition group-hover:text-white"
      >
        {{ game.name }}
      </h3>

      <p class="line-clamp-1 min-h-[18px] text-xs text-[#8f98a0]">
        {{ genreNames || 'Digital Game' }}
      </p>

      <p class="line-clamp-2 min-h-[38px] text-xs leading-relaxed text-[#8f98a0]">
        {{ game.short_description || 'Discover this game and start your next adventure.' }}
      </p>

      <!-- Rating and price -->
      <div class="flex min-h-[44px] items-end justify-between gap-2 border-t border-white/5 pt-2">
        <div
          v-if="game.rating_count > 0"
          class="flex items-center gap-1 text-xs text-[#8f98a0]"
          :title="`${formatNumber(game.rating_count)} ${t('reviews')}`"
        >
          <svg
            class="h-3.5 w-3.5 shrink-0 text-[#66c0f4]"
            viewBox="0 0 24 24"
            fill="currentColor"
          >
            <path d="m12 2.5 2.9 5.9 6.5.9-4.7 4.6 1.1 6.5-5.8-3.1-5.8 3.1 1.1-6.5-4.7-4.6 6.5-.9L12 2.5Z" />
          </svg>

          <span>{{ formatRating(game.rating_average, game.rating_count) }}</span>
        </div>

        <div v-else class="text-xs text-[#687786]">
          {{ t('noUserReviews') }}
        </div>

        <div class="flex min-w-0 flex-col items-end">
          <template v-if="game.is_free">
            <span class="bg-[#263e53] px-2.5 py-1.5 text-sm font-semibold text-[#c7d5e0]">
          {{ t('free') }}
            </span>
          </template>

          <template v-else-if="hasDiscount">
            <span class="text-[11px] text-[#8f98a0] line-through">
              {{ formatRupiah(game.price) }}
            </span>

            <span class="bg-[#4c6b22] px-2.5 py-1.5 text-sm font-bold text-[#beee11]">
              {{ formatRupiah(game.discount_price) }}
            </span>
          </template>

          <template v-else>
            <span class="bg-[#263e53] px-2.5 py-1.5 text-sm font-semibold text-[#c7d5e0]">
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
</script>

<style scoped>
.game-card {
  min-width: 0;
}

.game-card:focus-visible {
  outline: 2px solid #66c0f4;
  outline-offset: 2px;
}
</style>
