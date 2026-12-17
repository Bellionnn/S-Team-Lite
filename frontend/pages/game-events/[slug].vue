<template>
  <div class="game-event-detail">
    <TheHeader />

    <main class="detail-container">
      <div v-if="loading" class="loading-state">
        <div class="skeleton skeleton-title"></div>
        <div class="skeleton skeleton-content"></div>
      </div>

      <div v-else-if="notFound" class="error-state">
        <h2>{{ t('gameEvents.notFound') }}</h2>
        <p>{{ t('gameEvents.notFoundDesc') }}</p>
        <NuxtLink to="/game-events" class="back-button">{{ t('gameEvents.backToList') }}</NuxtLink>
      </div>

      <div v-else-if="error" class="error-state">
        <h2>{{ t('common.error') }}</h2>
        <p>{{ error }}</p>
        <NuxtLink to="/game-events" class="back-button">{{ t('gameEvents.backToList') }}</NuxtLink>
      </div>

      <template v-else-if="event">
        <div class="breadcrumb">
          <NuxtLink to="/">{{ t('gameDetail.store') }}</NuxtLink>
          <span>/</span>
          <NuxtLink to="/game-events">{{ t('gameEvents.title') }}</NuxtLink>
          <span>/</span>
          <span>{{ event.title }}</span>
        </div>

        <div class="event-hero">
          <div class="event-banner" :style="bannerStyle">
            <div v-if="!event.banner_image_url" class="no-banner">
              {{ t('gameEvents.noBanner') }}
            </div>
            <span class="event-status-badge" :class="statusBadgeClass">
              {{ statusLabel(event.status) }}
            </span>
            <span class="event-type-badge">{{ t('gameEvents.active') }}</span>
          </div>

          <div class="event-info">
            <h1 class="event-title">{{ event.title }}</h1>
            <p class="event-description">{{ event.description }}</p>
            <div class="event-period">
              <span class="period-label">{{ t('gameEvents.period') }}</span>
              <span class="period-value">{{ formatDate(event.start_date) }} &ndash; {{ formatDate(event.end_date) }}</span>
            </div>
            <div class="event-meta">
              <span class="meta-item">{{ t('gameEvents.status') }}: {{ statusLabel(event.status) }}</span>
              <span class="meta-item">{{ t('gameEvents.sortOrder') }}: {{ event.sort_order }}</span>
            </div>
          </div>
        </div>

        <section class="event-games-section">
          <h2>{{ t('gameEvents.relatedGames') }}</h2>
          <div v-if="event.games && event.games.length" class="event-games-grid">
            <NuxtLink
              v-for="game in event.games"
              :key="game.id"
              :to="`/games/${game.slug}`"
              class="event-game-card"
            >
              <div class="event-game-media">
                <img
                  v-if="game.cover_image_url || game.header_image_url"
                  :src="game.cover_image_url || game.header_image_url"
                  :alt="game.name"
                  loading="lazy"
                />
                <div v-else class="no-artwork">{{ t('gameEvents.noArtwork') }}</div>
              </div>
              <div class="event-game-info">
                <h3 class="event-game-title">{{ game.name }}</h3>
                <div class="event-game-price">
                  <span v-if="game.is_free" class="free-price">{{ t('gameEvents.free') }}</span>
                  <span v-else-if="gameOnSale(game)">
                    <span class="base-price">{{ formatRupiah(game.base_price ?? game.price) }}</span>
                    <span class="sale-price">{{ formatRupiah(game.effective_price ?? game.price) }}</span>
                  </span>
                  <span v-else>{{ formatRupiah(game.price) }}</span>
                </div>
              </div>
            </NuxtLink>
          </div>
          <div v-else class="empty-games">{{ t('gameEvents.noRelatedGames') }}</div>
        </section>

        <div class="event-actions">
          <NuxtLink to="/game-events" class="back-button">{{ t('gameEvents.backToList') }}</NuxtLink>
          <ComicButton variant="primary" size="sm" :to="`/games/${event.games?.[0]?.slug}`" v-if="event.games?.length">
            {{ t('gameEvents.viewGame') }}
          </ComicButton>
        </div>
      </template>
    </main>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref, watch, computed } from 'vue'
import { useRoute } from 'vue-router'
import ComicButton from '~/components/comic/ComicButton.vue'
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
  base_price?: number
  discount_price: number
  is_free: boolean
  effective_price?: number
}

interface GameEvent {
  id: number
  title: string
  slug: string
  description?: string
  banner_image_url?: string
  start_date: string
  end_date: string
  status: string
  sort_order: number
  games?: EventGame[]
}

const route = useRoute()

const event = ref<GameEvent | null>(null)
const loading = ref(true)
const error = ref('')
const notFound = ref(false)

const loadEvent = async () => {
  loading.value = true
  error.value = ''
  notFound.value = false
  event.value = null

  try {
    const slug = String(route.params.slug || '')
    const response: any = await apiFetch(`/game-events/${encodeURIComponent(slug)}`)
    event.value = response.data || null
  } catch (err: any) {
    const msg = err?.data?.message || err?.message || t('gameEvents.loadError')
    if (err?.response?.status === 404) {
      notFound.value = true
    } else {
      error.value = msg
    }
  } finally {
    loading.value = false
  }
}

const bannerStyle = computed(() => {
  if (!event.value?.banner_image_url) return {}
  return { backgroundImage: `url(${event.value.banner_image_url})` }
})

const statusBadgeClass = computed(() => {
  return event.value?.status === 'published' ? 'is-published' :
    event.value?.status === 'draft' ? 'is-draft' : 'is-archived'
})

const statusLabel = (status: string): string => {
  if (status === 'published') return t('gameEvents.published')
  if (status === 'draft') return t('gameEvents.draft')
  return t('gameEvents.archived')
}

const formatDate = (value: string): string => {
  if (!value) return ''
  const d = new Date(value)
  if (Number.isNaN(d.getTime())) return ''
  return new Intl.DateTimeFormat('id-ID', {
    day: 'numeric',
    month: 'short',
    year: 'numeric'
  }).format(d)
}

const gameOnSale = (game: EventGame): boolean => {
  return Boolean(game.effective_price && game.base_price && game.effective_price < game.base_price)
}

onMounted(() => {
  loadEvent()
})

watch(
  () => route.params.slug,
  () => loadEvent()
)
</script>

<style scoped>
.game-event-detail { min-height: 100vh; color: var(--gs-color-text); background-color: var(--gs-color-background); }
.detail-container { max-width: 1100px; margin: 0 auto; padding: 2rem 1rem; }
.loading-state, .error-state { display: flex; flex-direction: column; align-items: center; justify-content: center; min-height: 60vh; text-align: center; padding: 2rem; }
.error-state h2 { color: var(--gs-color-error); font-weight: 800; margin-bottom: 0.5rem; }
.error-state p { color: var(--gs-color-text-muted); margin-bottom: 1.5rem; }
.back-button { display: inline-flex; align-items: center; gap: 0.5rem; color: var(--gs-color-primary); text-decoration: none; font-weight: 700; }
.breadcrumb { font-size: 0.85rem; color: var(--gs-color-text-muted); margin-bottom: 1rem; display: flex; align-items: center; gap: 0.4rem; }
.breadcrumb a { color: var(--gs-color-primary); text-decoration: none; font-weight: 700; }
.breadcrumb span:not(:first-child) { color: var(--gs-color-text-muted); font-weight: 800; }

.event-hero { display: flex; gap: 2rem; align-items: flex-start; margin-bottom: 2rem; }
.event-banner { flex: 0 0 42%; aspect-ratio: 16/9; background: #161618; border-radius: 8px; overflow: hidden; position: relative; border: 1px solid var(--gs-color-border); }
.no-banner { position: absolute; inset: 0; display: flex; align-items: center; justify-content: center; color: var(--gs-color-text-muted); font-size: 0.9rem; background: #161618; }
.event-status-badge { position: absolute; top: 1rem; left: 1rem; padding: 0.35rem 0.75rem; border-radius: 4px; font-size: 10px; font-weight: 800; text-transform: uppercase; letter-spacing: 0.5px; z-index: 2; }
.is-published { background: rgba(16, 185, 129, 0.15); color: var(--gs-color-success); }
.is-draft { background: rgba(245, 158, 11, 0.15); color: var(--gs-color-warning); }
.is-archived { background: rgba(107, 114, 128, 0.15); color: var(--gs-color-text-muted); }
.event-type-badge { position: absolute; top: 1rem; right: 1rem; padding: 0.35rem 0.75rem; border-radius: 4px; background: var(--gs-color-accent); color: var(--gs-color-text-on-accent); font-size: 10px; font-weight: 800; text-transform: uppercase; z-index: 2; }

.event-info { flex: 1; display: flex; flex-direction: column; justify-content: center; }
.event-title { font-size: 1.75rem; font-weight: 900; margin: 0 0 0.75rem 0; color: var(--gs-color-text); }
.event-description { font-size: 1rem; color: var(--gs-color-text-muted); line-height: 1.6; margin: 0 0 1rem 0; }
.event-period { display: flex; align-items: baseline; gap: 0.5rem; margin-bottom: 1rem; }
.period-label { font-size: 11px; font-weight: 800; text-transform: uppercase; letter-spacing: 1px; color: var(--gs-color-text-muted); }
.period-value { font-size: 1.1rem; font-weight: 700; color: var(--gs-color-text); }
.event-meta { display: flex; flex-direction: column; gap: 0.25rem; font-size: 0.9rem; color: var(--gs-color-text-muted); }
.meta-item { display: flex; gap: 0.5rem; }

.event-games-section { margin-bottom: 2rem; }
.event-games-section h2 { font-size: 1.25rem; font-weight: 800; margin: 0 0 1rem 0; color: var(--gs-color-text); }
.event-games-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(140px, 1fr)); gap: 1rem; }
.event-game-card { display: flex; flex-direction: column; gap: 0.5rem; text-decoration: none; color: inherit; }
.event-game-media { aspect-ratio: 16/9; background: #0b0b0d; border-radius: 6px; overflow: hidden; border: 1px solid var(--gs-color-border); position: relative; }
.event-game-media img { width: 100%; height: 100%; object-fit: cover; display: block; }
.no-artwork { position: absolute; inset: 0; display: flex; align-items: center; justify-content: center; color: var(--gs-color-text-muted); font-size: 10px; background: #0b0b0d; }
.event-game-title { font-size: 0.9rem; font-weight: 800; color: var(--gs-color-text); line-height: 1.2; margin: 0; }
.event-game-price { display: flex; align-items: baseline; gap: 0.4rem; margin-top: 0.25rem; font-size: 0.85rem; }
.base-price { color: var(--gs-color-text-muted); text-decoration: line-through; font-size: 0.8rem; }
.sale-price { font-weight: 900; color: var(--gs-color-accent); }
.free-price { font-weight: 800; color: var(--gs-color-success); font-size: 0.85rem; }
.empty-games { color: var(--gs-color-text-muted); font-style: italic; padding: 1rem; }

.event-actions { display: flex; gap: 0.75rem; margin-top: 1.5rem; }

@media (max-width: 768px) {
  .event-hero { flex-direction: column; }
  .event-banner { flex: none; width: 100%; height: 240px; }
}
</style>
