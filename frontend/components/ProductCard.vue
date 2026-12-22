<template>
  <div
    class="bg-[var(--gs-color-surface-raised)] product-card transition-all duration-200 flex flex-col justify-between overflow-hidden cursor-pointer group p-3 relative"
    @click="navigateTo(`/products/${product.id}`)"
  >
    <!-- Top Row Badges -->
    <div class="flex items-center justify-between mb-2">
      <!-- Discount Badge (Green like [GS] Game Store) -->
      <ComicBadge
        v-if="discountPercent > 0"
        variant="primary"
      >
        -{{ discountPercent }}%
      </ComicBadge>
      <span v-else class="text-[10px] text-transparent">.</span>

      <!-- Wishlist / Quick view icon -->
      <button
          @click.stop.prevent="showToast(t('wishlist.gamesOnly'), 'info')"
        class="transition p-1 rounded-full hover:bg-[var(--gs-color-surface-muted)]"
          :title="t('wishlist.gamesOnly')"
          :aria-label="t('wishlist.gamesOnly')"
      >
        <svg
          class="w-4 h-4 transition-transform duration-200 active:scale-125"
            fill="none" stroke="currentColor"
          viewBox="0 0 24 24"
          stroke-width="2"
        >
          <path stroke-linecap="round" stroke-linejoin="round" d="M12 21.35l-1.45-1.32C5.4 15.36 2 12.28 2 8.5 2 5.42 4.42 3 7.5 3c1.74 0 3.41.81 4.5 2.09C13.09 3.81 14.76 3 16.5 3 19.58 3 22 5.42 22 8.5c0 3.78-3.4 6.86-8.55 11.54L12 21.35z"/>
        </svg>
      </button>
    </div>

    <!-- Product Image -->
    <div class="relative w-full aspect-square bg-[var(--gs-color-surface-raised)] rounded overflow-hidden flex items-center justify-center mb-3">
      <img
        :src="product.image_url"
        :alt="product.name"
        class="w-full h-full object-contain p-2 group-hover:scale-105 transition-transform duration-300"
        loading="lazy"
        @error="(e: any) => e.target.src = 'https://images.unsplash.com/photo-1507473885765-e6ed057f782c?w=600&auto=format&fit=crop&q=80'"
      />
    </div>

    <!-- Product Details -->
    <div class="flex-1 flex flex-col justify-between">
      <!-- Category & Title -->
      <div>
        <div class="text-[10px] uppercase font-bold text-[var(--gs-color-text-muted)] mb-1 tracking-wider">
          {{ product.category?.name || 'Department' }}
        </div>
        <h3 class="text-xs sm:text-[13px] font-semibold text-[var(--gs-color-text)] line-clamp-2 leading-snug group-hover:text-[var(--gs-color-accent-hover)] transition">
          {{ product.name }}
        </h3>
      </div>

      <!-- Rating Stars & Price -->
      <div class="mt-2.5 pt-2 border-t border-[var(--gs-color-border)]">
        <!-- Rating Stars -->
        <div class="flex items-center gap-1 mb-1.5">
          <div class="flex text-[var(--gs-color-accent)]">
            <svg v-for="i in 5" :key="i" class="w-3 h-3 fill-current" viewBox="0 0 20 20">
              <path d="M9.049 2.927c.3-.921 1.603-.921 1.902 0l1.07 3.292a1 1 0 00.95.69h3.462c.969 0 1.371 1.24.588 1.81l-2.8 2.034a1 1 0 00-.364 1.118l1.07 3.292c.3.921-.755 1.688-1.54 1.118l-2.8-2.034a1 1 0 00-1.175 0l-2.8 2.034c-.784.57-1.838-.197-1.539-1.118l1.07-3.292a1 1 0 00-.364-1.118L2.98 8.72c-.783-.57-.38-1.81.588-1.81h3.461a1 1 0 00.951-.69l1.07-3.292z"></path>
            </svg>
          </div>
          <span class="text-[10px] font-bold text-[var(--gs-color-text-muted)]">({{ product.rating || '4.9' }})</span>
        </div>

        <!-- Prices -->
        <div class="flex items-baseline gap-2">
          <span class="text-sm font-bold text-[var(--gs-color-text)] group-hover:text-[var(--gs-color-accent-hover)] transition">
            {{ formatRupiah(currentPrice) }}
          </span>
          <span
            v-if="product.discount_price > 0 && product.price > product.discount_price"
            class="text-[11px] text-[var(--gs-color-text-muted)] line-through"
          >
            {{ formatRupiah(product.price) }}
          </span>
        </div>

        <!-- Add to Cart Action Button -->
        <button
          @click.stop.prevent="quickAddToCart"
          :disabled="cartStore.loading || product.stock <= 0"
          class="w-full mt-3 bg-[var(--gs-color-accent)] hover:bg-[var(--gs-color-accent-hover)] text-[var(--gs-color-text-on-accent)] text-xs font-bold py-1.5 px-3 rounded-sm transition flex items-center justify-center gap-1.5 uppercase tracking-wide border border-[var(--gs-color-text)] shadow-[2px_2px_0_0_var(--gs-color-text)] hover:shadow-[3px_3px_0_0_var(--gs-color-text)] hover:-translate-y-px active:translate-y-px active:shadow-[1px_1px_0_0_var(--gs-color-text)] disabled:opacity-60 disabled:cursor-not-allowed disabled:hover:bg-[var(--gs-color-accent)]"
        >
          <svg class="w-3.5 h-3.5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M16 11V7a4 4 0 00-8 0v4M5 9h14l1 12H4L5 9z"></path>
          </svg>
          <span>{{ t('productDetail.addToCart') }}</span>
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useFormat } from '~/composables/useFormat'
import { useCartStore } from '~/stores/cart'
import { useAuthStore } from '~/stores/auth'
import { useToast } from '~/composables/useToast'
import ComicBadge from '~/components/comic/ComicBadge.vue'

export interface ProductItem {
  id: number
  category_id: number
  name: string
  slug: string
  description: string
  price: number
  discount_price: number
  stock: number
  image_url: string
  sold_count: number
  rating: number
  is_flash_sale: boolean
  category?: {
    id: number
    name: string
  }
}

const props = defineProps<{
  product: ProductItem
}>()

const { formatRupiah, calcDiscountPercent } = useFormat()
const cartStore = useCartStore()
const authStore = useAuthStore()
const { t } = useLanguage()
const { showToast } = useToast()


const currentPrice = computed(() => {
  if (props.product.discount_price > 0 && props.product.discount_price < props.product.price) {
    return props.product.discount_price
  }
  return props.product.price
})

const discountPercent = computed(() => {
  return calcDiscountPercent(props.product.price, props.product.discount_price)
})

const quickAddToCart = async () => {
  if (!authStore.isAuthenticated) {
    showToast(t('productDetail.signInToAdd'), 'warning')
    navigateTo('/login')
    return
  }

  const { success } = await cartStore.addToCart(props.product.id, 1)
  if (success) {
    showToast(t('productDetail.addedToCart').replace('{count}', '1').replace('{name}', props.product.name), 'success')
  } else {
    showToast(t('productDetail.addError'), 'error')
  }
}

</script>

<style scoped>
.product-card {
  border: 1.5px solid var(--gs-color-text);
  border-radius: var(--gs-radius-card, 14px 20px 14px 22px / 20px 14px 22px 16px);
  box-shadow: 4px 4px 0 0 var(--gs-color-text);
}

.product-card:hover {
  border-color: var(--gs-color-accent);
  box-shadow: 7px 7px 0 0 var(--gs-color-text);
}

@media (hover: hover) and (pointer: fine) {
  .product-card:hover {
    transform: translateY(-3px);
  }
}

.product-card:focus-within {
  outline: 3px solid var(--gs-color-focus);
  outline-offset: 3px;
}

@media (prefers-reduced-motion: reduce) {
  .product-card {
    transition: none;
  }

  .product-card:hover {
    transform: none;
  }
}
</style>
