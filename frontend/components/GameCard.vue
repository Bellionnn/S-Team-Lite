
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
        FREE TO PLAY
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
    <div class="space-y-2 p-3">
      <h3
        class="line-clamp-1 text-sm font-semibold text-[#c7d5e0] transition group-hover:text-white"
      >
        {{ game.name }}
      </h3>

      <p class="line-clamp-1 min-h-[16px] text-[11px] text-[#8f98a0]">
        {{ genreNames || 'Digital Game' }}
      </p>

      <p class="line-clamp-2 min-h-[32px] text-[11px] leading-relaxed text-[#8f98a0]">
        {{ game.short_description || 'Discover this game and start your next adventure.' }}
      </p>

      <!-- Rating and price -->
      <div class="flex min-h-[38px] items-end justify-between gap-2 border-t border-white/5 pt-2">
        <div
          v-if="game.rating_count > 0"
          class="flex items-center gap-1 text-[11px] text-[#8f98a0]"
          :title="`${game.rating_count} ratings`"
        >
          <svg
            class="h-3.5 w-3.5 shrink-0 text-[#66c0f4]"
            viewBox="0 0 24 24"
            fill="currentColor"
          >
            <path d="m12 2.5 2.9 5.9 6.5.9-4.7 4.6 1.1 6.5-5.8-3.1-5.8 3.1 1.1-6.5-4.7-4.6 6.5-.9L12 2.5Z" />
          </svg>

          <span>{{ Number(game.rating_average).toFixed(1) }}</span>
        </div>

        <div v-else class="text-[10px] text-[#687786]">
          No ratings
        </div>

        <div class="flex min-w-0 flex-col items-end">
          <template v-if="game.is_free">
            <span class="bg-[#263e53] px-2 py-1 text-xs font-semibold text-[#c7d5e0]">
              Free
            </span>
          </template>

          <template v-else-if="hasDiscount">
            <span class="text-[10px] text-[#8f98a0] line-through">
              {{ formatRupiah(game.price) }}
            </span>

            <span class="bg-[#4c6b22] px-2 py-1 text-xs font-bold text-[#beee11]">
              {{ formatRupiah(game.discount_price) }}
            </span>
          </template>

          <template v-else>
            <span class="bg-[#263e53] px-2 py-1 text-xs font-semibold text-[#c7d5e0]">
              {{ formatRupiah(game.price) }}
            </span>
          </template>
        </div>
      </div>
    </div>
  </NuxtLink>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'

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
}

const props = defineProps<{
  game: Game
}>()

const { formatRupiah, calcDiscountPercent } = useFormat()

const imageFailed = ref(false)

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
