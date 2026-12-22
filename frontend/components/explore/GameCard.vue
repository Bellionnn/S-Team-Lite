<script setup lang="ts">
import { computed } from 'vue'
import HalftoneCard from '~/components/comic/HalftoneCard.vue'
import GameKebabMenu from '~/components/GameKebabMenu.vue'
import type { ExploreGame } from '~/types/explore'
import { getBasePrice, getDiscountPercent, getEffectivePrice, hasEffectiveDiscount, initialOf, formatGameDate } from '~/utils/explore'

const props = defineProps<{
  game: ExploreGame
}>()

const { locale, formatRupiah } = useFormat()
const copy = useExploreCopy()

const image = computed(() => props.game.header_image_url || props.game.cover_image_url || '')
const effective = computed(() => getEffectivePrice(props.game))
const base = computed(() => getBasePrice(props.game))
const discounted = computed(() => hasEffectiveDiscount(props.game))
const percent = computed(() => getDiscountPercent(props.game))
const isFree = computed(() => props.game.is_free || effective.value === 0)
const genres = computed(() => (props.game.genres || []).slice(0, 2))
const isDemo = computed(() => String(props.game.content_type || '').toLowerCase() === 'demo')
const baseGame = computed(() => props.game.base_game || null)
const { rememberGameCardMorph } = useSharedGameTransition()

const onCardClickCapture = (event: MouseEvent) => {
  const target = event.target as Element | null
  const link = target?.closest?.('a[href^="/games/"]') as HTMLAnchorElement | null
  if (!link) return
  const href = link.getAttribute('href') || ''
  const slug = href.replace(/^\/games\//, '').split(/[?#]/)[0]
  if (!slug) return
  const card = link.closest('.explore-game-card') || link
  const image = link.querySelector('img') || card.querySelector('img')
  rememberGameCardMorph(slug, image, event)
}
</script>

<template>
  <HalftoneCard class="explore-game-card" :data-game-slug="game.slug" :data-content-type="game.content_type || 'full'" @click.capture="onCardClickCapture">
    <template #media>
      <NuxtLink :to="`/games/${game.slug}`" class="explore-card-media" :aria-label="game.name">
        <img
          v-if="image"
          :src="image"
          :alt="game.name"
          loading="lazy"
          class="explore-card-img"
        />
        <span v-else class="explore-card-fallback">{{ game.name }}</span>
      </NuxtLink>
      <GameRibbon :game="game" />
      <span v-if="discounted" class="explore-card-discount">-{{ percent }}%</span>
      <GameKebabMenu :game="game" />
    </template>

    <NuxtLink :to="`/games/${game.slug}`" class="explore-card-title">{{ game.name }}</NuxtLink>

    <p class="explore-card-meta">
      <span>{{ game.developer || game.publisher || '—' }}</span>
      <span v-if="game.release_date"> · {{ formatGameDate(game.release_date, locale) }}</span>
    </p>

    <p v-if="isDemo && baseGame" class="explore-card-base">
      {{ copy.card.baseGame }}:
      <NuxtLink :to="`/games/${baseGame.slug}`">{{ baseGame.name }}</NuxtLink>
    </p>

    <div class="explore-card-tags">
      <ComicBadge v-for="genre in genres" :key="genre.id" variant="cream">{{ genre.name }}</ComicBadge>
      <span v-if="!genres.length" class="explore-card-muted">{{ copy.card.noImage }}</span>
    </div>

    <p class="explore-card-rating">
      <template v-if="game.rating_count > 0">
        ★ {{ Number(game.rating_average).toFixed(1) }} / 5
        <span>({{ game.rating_count }})</span>
      </template>
      <template v-else>{{ copy.card.noReviews }}</template>
    </p>

    <template #footer>
      <div class="explore-card-price">
        <template v-if="isFree">
          <strong class="explore-price-free">{{ copy.card.free }}</strong>
        </template>
        <template v-else-if="discounted">
          <span class="explore-price-stack">
            <del>{{ formatRupiah(base) }}</del>
            <strong>{{ formatRupiah(effective) }}</strong>
          </span>
        </template>
        <strong v-else>{{ formatRupiah(effective) }}</strong>
        <span v-if="game.seasonal_sale_id && discounted" class="explore-seasonal-pill">{{ copy.card.seasonal }}</span>
      </div>
      <ComicButton variant="primary" size="sm" :to="`/games/${game.slug}`">{{ copy.card.detail }}</ComicButton>
    </template>
  </HalftoneCard>
</template>
