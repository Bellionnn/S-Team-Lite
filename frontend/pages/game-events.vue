<template>
  <div class="gs-light min-h-screen font-sans text-[var(--gs-color-text)]">
    <TheHeader />

    <main>
    <SectionHeading
      :level="1"
      :title="t('gameEvents.title')"
      :subtitle="t('gameEvents.subtitle')"
      class="mb-8"
    />

    <div v-if="loading" class="flex justify-center py-12">
      {{ t('gameEvents.loading') }}
    </div>

    <div v-else-if="errorMessage" class="flex justify-center py-12 text-[var(--gs-color-text-muted)]">
      {{ errorMessage }}
    </div>

    <div v-else-if="events.length === 0" class="flex flex-col items-center justify-center py-16 text-center px-4">
      <div class="mb-4 opacity-50">{{ t('gameEvents.noEvents') }}</div>
      <p class="text-[var(--gs-color-text-muted)] text-sm max-w-xs">{{ t('gameEvents.noEventsDesc') }}</p>
    </div>

    <div v-else class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-8 px-4 sm:px-6 lg:px-10 py-12">
      <HalftoneCard
        v-for="event in events"
        :key="event.id"
        class="event-card flex flex-col h-full"
      >
        <template #media>
          <div class="relative aspect-[16/9] overflow-hidden bg-[#161618]">
            <img
              v-if="event.banner_image_url"
              :src="event.banner_image_url"
              :alt="event.title"
              class="h-full w-full object-cover"
              loading="lazy"
            />
            <div v-else class="h-full w-full flex items-center justify-center bg-[#161618] text-[var(--gs-color-text-muted)] text-sm">
              {{ t('gameEvents.noBanner') }}
            </div>
            <ComicBadge
              v-if="eventStatus(event) === 'active'"
              variant="primary"
              class="absolute left-3 top-3 shadow"
            >
              {{ t('gameEvents.active') }}
            </ComicBadge>
            <ComicBadge
              v-else-if="eventStatus(event) === 'upcoming'"
              variant="cream"
              class="absolute left-3 top-3 shadow"
            >
              {{ t('gameEvents.upcoming') }}
            </ComicBadge>
            <ComicBadge v-else variant="black" class="absolute left-3 top-3 shadow">
              {{ t('gameEvents.ended') }}
            </ComicBadge>
          </div>
        </template>

        <div class="p-4 flex-1 flex flex-col">
          <h3 class="line-clamp-1 text-base font-black text-[var(--gs-color-text)] mb-1">
            {{ event.title }}
          </h3>
          <p class="line-clamp-2 text-[var(--gs-color-text-muted)] text-sm mb-3 flex-1">
            {{ event.description }}
          </p>
          <div class="mt-auto pt-3 border-t border-[var(--gs-color-border)]/40 flex items-center justify-between gap-3">
            <span class="text-xs font-semibold text-[var(--gs-color-text-muted)] uppercase tracking-wider">
              {{ t('gameEvents.period') }}
            </span>
            <span class="text-sm font-semibold text-[var(--gs-color-text)]">
              {{ formatDate(event.start_date) }} &ndash; {{ formatDate(event.end_date) }}
            </span>
          </div>
        </div>

        <template #footer>
          <div class="p-3 border-t border-[var(--gs-color-border)]/40 bg-[var(--gs-color-surface-muted)]/30">
            <div class="mb-2 flex items-center gap-2">
              <span class="text-[10px] font-black text-[var(--gs-color-text-muted)] uppercase tracking-wider">
                {{ t('gameEvents.relatedGames') }}
              </span>
            </div>
            <div class="flex gap-2 overflow-x-auto pb-1 scrollbar-hide">
              <NuxtLink
                v-for="game in (event.games || []).slice(0, 4)"
                :key="game.id"
                :to="`/games/${game.slug}`"
                class="flex-shrink-0 block min-w-[120px]"
              >
                <div class="relative aspect-[16/9] overflow-hidden rounded bg-[#0b0b0d] mb-2 group">
                  <img
                    v-if="game.cover_image_url || game.header_image_url"
                    :src="game.cover_image_url || game.header_image_url"
                    :alt="game.name"
                    class="h-full w-full object-cover group-hover:scale-105 transition-transform"
                    loading="lazy"
                  />
                  <div v-else class="h-full w-full flex items-center justify-center bg-[#0b0b0d] text-[var(--gs-color-text-muted)] text-[10px]">
                    {{ t('gameEvents.noArtwork') }}
                  </div>
                </div>
                <div class="line-clamp-1 text-xs font-bold text-[var(--gs-color-text)]">
                  {{ game.name }}
                </div>
                <div class="text-[10px] text-[var(--gs-color-text-muted)]">
                  {{ gamePrice(game) }}
                </div>
              </NuxtLink>
            </div>
            <ComicButton
              variant="primary"
              size="sm"
              class="mt-3 w-full"
              :to="`/games/${(event.games || [])[0]?.slug}`"
            >
              {{ t('gameEvents.viewGame') }}
            </ComicButton>
          </div>
        </template>
      </HalftoneCard>
    </div>
    </main>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import HalftoneCard from '~/components/comic/HalftoneCard.vue'
import ComicBadge from '~/components/comic/ComicBadge.vue'
import ComicButton from '~/components/comic/ComicButton.vue'
import SectionHeading from '~/components/comic/SectionHeading.vue'
import TheHeader from '~/components/TheHeader.vue'

const { apiFetch } = useApi()
const { t } = useLanguage()
const { formatRupiah } = useFormat()

interface EventGame {
  id: number
  name: string
  slug: string
  cover_image_url?: string
  header_image_url?: string
  price: number
  discount_price: number
  is_free: boolean
  effective_price?: number
}

interface GameEvent {
  id: number
  title: string
  slug: string
  description: string
  banner_image_url?: string
  start_date: string
  end_date: string
  status: string
  games?: EventGame[]
}

const events = ref<GameEvent[]>([])
const loading = ref(true)
const errorMessage = ref('')

const loadEvents = async () => {
  loading.value = true
  try {
    const res: any = await apiFetch('/game-events')
    events.value = res.data || []
  } catch (e) {
    errorMessage.value = t('gameEvents.loadError')
  } finally {
    loading.value = false
  }
}

const eventStatus = (event: GameEvent): 'active' | 'upcoming' | 'ended' => {
  const now = new Date()
  const start = new Date(event.start_date)
  const end = new Date(event.end_date)
  if (event.status !== 'published') return 'ended'
  if (now < start) return 'upcoming'
  if (now > end) return 'ended'
  return 'active'
}

const formatDate = (value: string) => {
  if (!value) return ''
  const d = new Date(value)
  if (Number.isNaN(d.getTime())) return ''
  return new Intl.DateTimeFormat('id-ID', {
    day: 'numeric',
    month: 'short',
    year: 'numeric'
  }).format(d)
}

const gamePrice = (game: EventGame) => {
  if (game.is_free) return t('gameEvents.free')
  const price = game.effective_price ?? game.price
  return formatRupiah(price)
}

onMounted(() => {
  loadEvents()
})
</script>

<style scoped>
.event-card {
  border: 1px solid var(--gs-color-border);
  background: var(--gs-color-surface-raised);
}
.scrollbar-hide::-webkit-scrollbar { display: none; }
.scrollbar-hide { -ms-overflow-style: none; scrollbar-width: none; }
</style>
