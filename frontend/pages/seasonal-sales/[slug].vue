<template>
  <div class="seasonal-sale-detail">
    <TheHeader />

    <main class="detail-container">
      <div v-if="loading" class="loading-state">
        <div class="skeleton skeleton-title"></div>
        <div class="skeleton skeleton-content"></div>
      </div>

      <div v-else-if="notFound" class="error-state">
        <h2>{{ t('seasonalSales.notFound') }}</h2>
        <p>{{ t('seasonalSales.notFoundDesc') }}</p>
        <NuxtLink to="/seasonal-sales" class="back-button">{{ t('seasonalSales.backToList') }}</NuxtLink>
      </div>

      <div v-else-if="error" class="error-state">
        <h2>{{ t('common.error') }}</h2>
        <p>{{ error }}</p>
        <NuxtLink to="/seasonal-sales" class="back-button">{{ t('seasonalSales.backToList') }}</NuxtLink>
      </div>

      <template v-else-if="sale">
        <div class="breadcrumb">
          <NuxtLink to="/">{{ t('gameDetail.store') }}</NuxtLink>
          <span>/</span>
          <NuxtLink to="/seasonal-sales">{{ t('seasonalSales.title') }}</NuxtLink>
          <span>/</span>
          <span>{{ sale.name }}</span>
        </div>

        <div class="sale-hero">
          <div class="sale-banner" :style="bannerStyle">
            <div v-if="!sale.banner_image_url" class="no-banner">
              {{ t('seasonalSales.noBanner') }}
            </div>
            <span v-if="saleDiscountLabel(sale)" class="sale-discount-badge">
              {{ saleDiscountLabel(sale) }}
            </span>
            <span class="sale-status-badge" :class="statusBadgeClass">
              {{ statusLabel(sale.status) }}
            </span>
          </div>

          <div class="sale-info">
            <h1 class="sale-title">{{ sale.name }}</h1>
            <p class="sale-description">{{ sale.description }}</p>
            <div class="sale-period">
              <span class="period-label">{{ t('seasonalSales.period') }}</span>
              <span class="period-value">{{ formatDate(sale.starts_at) }} &ndash; {{ formatDate(sale.ends_at) }}</span>
            </div>
            <div class="sale-meta">
              <span class="meta-item">{{ t('seasonalSales.discountType') }}: {{ discountTypeLabel(sale.discount_type) }}</span>
              <span class="meta-item">{{ t('seasonalSales.discountValue') }}: {{ discountDisplay(sale) }}</span>
              <span class="meta-item">{{ t('seasonalSales.status') }}: {{ statusLabel(sale.status) }}</span>
            </div>
          </div>
        </div>

        <section class="sale-games-section">
          <h2>{{ t('seasonalSales.games') }}</h2>
          <div v-if="sale.games && sale.games.length" class="sale-games-grid">
            <NuxtLink
              v-for="game in sale.games"
              :key="game.id"
              :to="`/games/${game.slug}`"
              class="sale-game-card"
            >
              <div class="sale-game-media">
                <img
                  v-if="game.cover_image_url || game.header_image_url"
                  :src="game.cover_image_url || game.header_image_url"
                  :alt="game.name"
                  loading="lazy"
                />
                <div v-else class="no-artwork">{{ t('seasonalSales.noArtwork') }}</div>
              </div>
              <div class="sale-game-info">
                <h3 class="sale-game-title">{{ game.name }}</h3>
                <div class="sale-game-price">
                  <span v-if="game.is_free" class="free-price">{{ t('seasonalSales.free') }}</span>
                  <span v-else-if="gameOnSale(game)" class="sale-game-price-inline">
                    <span class="base-price">{{ formatRupiah(gameBasePrice(game)) }}</span>
                    <span class="sale-price">{{ formatRupiah(gamePrice(game)) }}</span>
                    <span v-if="gameDiscountAmount(game) > 0" class="discount-amount">
                      -{{ formatRupiah(gameDiscountAmount(game)) }}
                    </span>
                  </span>
                  <span v-else>{{ formatRupiah(gamePrice(game)) }}</span>
                </div>
              </div>
            </NuxtLink>
          </div>
          <div v-else class="empty-games">{{ t('seasonalSales.noGames') }}</div>
        </section>

        <div class="sale-actions">
          <NuxtLink to="/seasonal-sales" class="back-button">{{ t('seasonalSales.backToList') }}</NuxtLink>
          <ComicButton variant="primary" size="sm" :to="`/games/${sale.games?.[0]?.slug}`" v-if="sale.games?.length">
            {{ t('seasonalSales.viewGame') }}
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

interface SaleGame {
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
  sale_discount_amount?: number
  sale_discount_type?: string
}

interface SeasonalSale {
  id: number
  name: string
  slug: string
  description?: string
  banner_image_url?: string
  starts_at: string
  ends_at: string
  status: string
  discount_type: string
  discount_value: number
  max_discount_amount: number
  sort_order: number
  games?: SaleGame[]
}

const route = useRoute()

const sale = ref<SeasonalSale | null>(null)
const loading = ref(true)
const error = ref('')
const notFound = ref(false)

const loadSale = async () => {
  loading.value = true
  error.value = ''
  notFound.value = false
  sale.value = null

  try {
    const slug = String(route.params.slug || '')
    const response: any = await apiFetch(`/seasonal-sales/${encodeURIComponent(slug)}`)
    sale.value = response.data || null
  } catch (err: any) {
    const msg = err?.data?.message || err?.message || t('seasonalSales.loadError')
    const status = err?.statusCode ?? err?.status ?? err?.response?.status
    if (status === 404) {
      notFound.value = true
    } else {
      error.value = msg
    }
  } finally {
    loading.value = false
  }
}

const bannerStyle = computed(() => {
  if (!sale.value?.banner_image_url) return {}
  return { backgroundImage: `url(${sale.value.banner_image_url})` }
})

const statusBadgeClass = computed(() => {
  return sale.value?.status === 'published' ? 'is-published' :
    sale.value?.status === 'draft' ? 'is-draft' : 'is-archived'
})

const statusLabel = (status: string): string => {
  if (status === 'published') return t('seasonalSales.active')
  if (status === 'draft') return t('seasonalSales.draft')
  return t('seasonalSales.archived')
}

const saleDiscountLabel = (sale: SeasonalSale): string => {
  if (sale.discount_type === 'percentage') {
    const value = Number(sale.discount_value || 0)
    return value > 0 ? `-${value}%` : ''
  }
  if (sale.discount_type === 'fixed') {
    const value = Number(sale.discount_value || 0)
    return value > 0 ? `-${formatRupiah(value)}` : ''
  }
  return ''
}

const discountTypeLabel = (type: string): string => {
  if (type === 'percentage') return t('seasonalSales.discountTypePercentage')
  return t('seasonalSales.discountTypeFixed')
}

const discountDisplay = (sale: SeasonalSale): string => {
  if (sale.discount_type === 'percentage') return Number(sale.discount_value) + '%'
  return formatRupiah(Number(sale.discount_value))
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

const gamePrice = (game: SaleGame): number => {
  if (game.is_free) return 0
  return Number(game.effective_price ?? game.price ?? 0)
}

const gameBasePrice = (game: SaleGame): number => {
  return Number(game.base_price ?? game.price ?? 0)
}

const gameDiscountAmount = (game: SaleGame): number => {
  if (game.is_free) return 0
  return Number(game.sale_discount_amount ?? 0)
}

const gameOnSale = (game: SaleGame): boolean => {
  if (game.is_free) return false
  return gamePrice(game) < gameBasePrice(game)
}

onMounted(() => {
  loadSale()
})

watch(
  () => route.params.slug,
  () => loadSale()
)
</script>

<style scoped>
.seasonal-sale-detail { min-height: 100vh; color: var(--gs-color-text); background-color: var(--gs-color-background); }
.detail-container { max-width: 1100px; margin: 0 auto; padding: 2rem 1rem; }
.loading-state, .error-state { display: flex; flex-direction: column; align-items: center; justify-content: center; min-height: 60vh; text-align: center; padding: 2rem; }
.error-state h2 { color: var(--gs-color-error); font-weight: 800; margin-bottom: 0.5rem; }
.error-state p { color: var(--gs-color-text-muted); margin-bottom: 1.5rem; }
.back-button { display: inline-flex; align-items: center; gap: 0.5rem; color: var(--gs-color-primary); text-decoration: none; font-weight: 700; }
.breadcrumb { font-size: 0.85rem; color: var(--gs-color-text-muted); margin-bottom: 1rem; display: flex; align-items: center; gap: 0.4rem; }
.breadcrumb a { color: var(--gs-color-primary); text-decoration: none; font-weight: 700; }
.breadcrumb span:not(:first-child) { color: var(--gs-color-text-muted); font-weight: 800; }

.sale-hero { display: flex; gap: 2rem; align-items: flex-start; margin-bottom: 2rem; }
.sale-banner { flex: 0 0 42%; aspect-ratio: 16/9; background: #161618; border-radius: 8px; overflow: hidden; position: relative; border: 1px solid var(--gs-color-border); }
.no-banner { position: absolute; inset: 0; display: flex; align-items: center; justify-content: center; color: var(--gs-color-text-muted); font-size: 0.9rem; background: #161618; }
.sale-discount-badge { position: absolute; top: 1rem; left: 1rem; padding: 0.5rem 1rem; border-radius: 6px; background: var(--gs-color-accent); color: var(--gs-color-text-on-accent); font-size: 1.25rem; font-weight: 900; z-index: 2; box-shadow: 2px 2px 0 var(--gs-color-accent-hover); }
.sale-status-badge { position: absolute; bottom: 1rem; left: 1rem; padding: 0.35rem 0.75rem; border-radius: 4px; font-size: 10px; font-weight: 800; text-transform: uppercase; letter-spacing: 0.5px; z-index: 2; }
.is-published { background: rgba(16, 185, 129, 0.15); color: var(--gs-color-success); }
.is-draft { background: rgba(245, 158, 11, 0.15); color: var(--gs-color-warning); }
.is-archived { background: rgba(107, 114, 128, 0.15); color: var(--gs-color-text-muted); }

.sale-info { flex: 1; display: flex; flex-direction: column; justify-content: center; }
.sale-title { font-size: 1.75rem; font-weight: 900; margin: 0 0 0.75rem 0; color: var(--gs-color-text); }
.sale-description { font-size: 1rem; color: var(--gs-color-text-muted); line-height: 1.6; margin: 0 0 1rem 0; }
.sale-period { display: flex; align-items: baseline; gap: 0.5rem; margin-bottom: 1rem; }
.period-label { font-size: 11px; font-weight: 800; text-transform: uppercase; letter-spacing: 1px; color: var(--gs-color-text-muted); }
.period-value { font-size: 1.1rem; font-weight: 700; color: var(--gs-color-text); }
.sale-meta { display: flex; flex-direction: column; gap: 0.25rem; font-size: 0.9rem; color: var(--gs-color-text-muted); }
.meta-item { display: flex; gap: 0.5rem; }

.sale-games-section { margin-bottom: 2rem; }
.sale-games-section h2 { font-size: 1.25rem; font-weight: 800; margin: 0 0 1rem 0; color: var(--gs-color-text); }
.sale-games-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(140px, 1fr)); gap: 1rem; }
.sale-game-card { display: flex; flex-direction: column; gap: 0.5rem; text-decoration: none; color: inherit; }
.sale-game-media { aspect-ratio: 16/9; background: #0b0b0d; border-radius: 6px; overflow: hidden; border: 1px solid var(--gs-color-border); position: relative; }
.sale-game-media img { width: 100%; height: 100%; object-fit: cover; display: block; }
.no-artwork { position: absolute; inset: 0; display: flex; align-items: center; justify-content: center; color: var(--gs-color-text-muted); font-size: 10px; background: #0b0b0d; }
.sale-game-title { font-size: 0.9rem; font-weight: 800; color: var(--gs-color-text); line-height: 1.2; margin: 0; }
.sale-game-price { display: flex; align-items: baseline; gap: 0.4rem; margin-top: 0.25rem; font-size: 0.85rem; }
.sale-game-price-inline { display: inline-flex; align-items: baseline; gap: 0.35rem; flex-wrap: wrap; }
.base-price { color: var(--gs-color-text-muted); text-decoration: line-through; font-size: 0.8rem; }
.sale-price { font-weight: 900; color: var(--gs-color-accent); }
.discount-amount { font-size: 0.7rem; font-weight: 800; color: var(--gs-color-success); }
.free-price { font-weight: 800; color: var(--gs-color-success); font-size: 0.85rem; }
.empty-games { color: var(--gs-color-text-muted); font-style: italic; padding: 1rem; }

.sale-actions { display: flex; gap: 0.75rem; margin-top: 1.5rem; }

@media (max-width: 768px) {
  .sale-hero { flex-direction: column; }
  .sale-banner { flex: none; width: 100%; height: 240px; }
}
</style>
