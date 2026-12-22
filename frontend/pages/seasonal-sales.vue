<template>
  <div class="gs-light min-h-screen font-sans text-[var(--gs-color-text)]">
    <TheHeader />

    <main>
    <SectionHeading
      :level="1"
      :title="t('seasonalSales.title')"
      :subtitle="t('seasonalSales.subtitle')"
      class="mb-8"
    />

    <div v-if="loading" class="flex justify-center py-12">
      {{ t('seasonalSales.loading') }}
    </div>

    <div v-else-if="errorMessage" class="flex justify-center py-12 text-[var(--gs-color-text-muted)]">
      {{ errorMessage }}
    </div>

    <div v-else-if="sales.length === 0" class="flex flex-col items-center justify-center py-16 text-center px-4">
      <div class="mb-4 opacity-50">{{ t('seasonalSales.noSales') }}</div>
      <p class="text-[var(--gs-color-text-muted)] text-sm max-w-xs">{{ t('seasonalSales.noSalesDesc') }}</p>
    </div>

    <div v-else class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-8 px-4 sm:px-6 lg:px-10 py-12">
      <HalftoneCard
        v-for="sale in sales"
        :key="sale.id"
        class="sale-card flex flex-col h-full"
      >
        <template #media>
          <div class="relative aspect-[16/9] overflow-hidden bg-[#161618]">
            <img
              v-if="sale.banner_image_url"
              :src="sale.banner_image_url"
              :alt="sale.name"
              class="h-full w-full object-cover"
              loading="lazy"
            />
            <div v-else class="h-full w-full flex items-center justify-center bg-[#161618] text-[var(--gs-color-text-muted)] text-sm">
              {{ t('seasonalSales.noBanner') }}
            </div>
            <div class="absolute left-3 top-3 flex flex-col gap-1">
              <ComicBadge v-if="saleDiscountLabel(sale)" variant="primary" class="shadow">
                {{ saleDiscountLabel(sale) }}
              </ComicBadge>
              <ComicBadge v-if="saleStatus(sale) === 'active'" variant="cream" class="shadow text-[10px]">
                {{ t('seasonalSales.active') }}
              </ComicBadge>
            </div>
          </div>
        </template>

        <div class="p-4 flex-1 flex flex-col">
          <h3 class="line-clamp-1 text-base font-black text-[var(--gs-color-text)] mb-1">
            {{ sale.name }}
          </h3>
          <p class="line-clamp-2 text-[var(--gs-color-text-muted)] text-sm mb-3 flex-1">
            {{ sale.description }}
          </p>
          <div class="mt-auto pt-3 border-t border-[var(--gs-color-border)]/40 flex items-center justify-between gap-3">
            <span class="text-xs font-semibold text-[var(--gs-color-text-muted)] uppercase tracking-wider">
              {{ t('seasonalSales.period') }}
            </span>
            <span class="text-sm font-semibold text-[var(--gs-color-text)]">
              {{ formatDate(sale.starts_at) }} &ndash; {{ formatDate(sale.ends_at) }}
            </span>
          </div>
        </div>

        <template #footer>
          <div class="p-3 border-t border-[var(--gs-color-border)]/40 bg-[var(--gs-color-surface-muted)]/30">
            <div class="mb-2 flex items-center justify-between gap-2">
              <span class="text-[10px] font-black text-[var(--gs-color-text-muted)] uppercase tracking-wider">
                {{ t('seasonalSales.games') }} ({{ (sale.games || []).length }})
              </span>
            </div>
            <div class="flex gap-2 overflow-x-auto pb-1 scrollbar-hide">
              <NuxtLink
                v-for="game in (sale.games || []).slice(0, 4)"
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
                    {{ t('seasonalSales.noArtwork') }}
                  </div>
                </div>
                <div class="line-clamp-1 text-xs font-bold text-[var(--gs-color-text)]">
                  {{ game.name }}
                </div>
                <div class="flex items-end gap-1 mt-1">
                  <span v-if="game.is_free" class="text-xs font-black text-[var(--gs-color-success)]">
                    {{ t('seasonalSales.free') }}
                  </span>
                  <template v-else>
                    <span
                      v-if="gameOnSale(game)"
                      class="text-[10px] line-through text-[var(--gs-color-text-muted)]"
                    >
                      {{ formatRupiah(gameBasePrice(game)) }}
                    </span>
                    <span class="text-xs font-black text-[var(--gs-color-accent)]">
                      {{ formatRupiah(gamePrice(game)) }}
                    </span>
                  </template>
                </div>
              </NuxtLink>
            </div>
            <ComicButton
              variant="primary"
              size="sm"
              class="mt-3 w-full"
              :to="`/seasonal-sales/${sale.slug}`"
            >
              {{ t('seasonalSales.viewSale') }}
            </ComicButton>
          </div>
        </template>
      </HalftoneCard>
    </div>
    </main>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import HalftoneCard from '~/components/comic/HalftoneCard.vue'
import ComicBadge from '~/components/comic/ComicBadge.vue'
import ComicButton from '~/components/comic/ComicButton.vue'
import SectionHeading from '~/components/comic/SectionHeading.vue'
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
  description: string
  banner_image_url?: string
  starts_at: string
  ends_at: string
  status: string
  discount_type: string
  discount_value: number
  max_discount_amount?: number
  games?: SaleGame[]
}

const sales = ref<SeasonalSale[]>([])
const loading = ref(true)
const errorMessage = ref('')

const loadSales = async () => {
  loading.value = true
  errorMessage.value = ''
  try {
    const res: any = await apiFetch('/seasonal-sales')
    sales.value = Array.isArray(res?.data) ? res.data : []
  } catch (e) {
    sales.value = []
    errorMessage.value = t('seasonalSales.loadError')
  } finally {
    loading.value = false
  }
}

const saleStatus = (sale: SeasonalSale): 'active' | 'ended' => {
  const now = new Date()
  const start = new Date(sale.starts_at)
  const end = new Date(sale.ends_at)
  if (sale.status !== 'published') return 'ended'
  if (now < start || now > end) return 'ended'
  return 'active'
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

const gamePrice = (game: SaleGame): number => {
  if (game.is_free) return 0
  return Number(game.effective_price ?? game.price ?? 0)
}

const gameBasePrice = (game: SaleGame): number => {
  return Number(game.base_price ?? game.price ?? 0)
}

const gameOnSale = (game: SaleGame): boolean => {
  if (game.is_free) return false
  return gamePrice(game) < gameBasePrice(game)
}

onMounted(() => {
  loadSales()
})
</script>

<style scoped>
.sale-card {
  border: 1px solid var(--gs-color-border);
  background: var(--gs-color-surface-raised);
}
.scrollbar-hide::-webkit-scrollbar { display: none; }
.scrollbar-hide { -ms-overflow-style: none; scrollbar-width: none; }
</style>
