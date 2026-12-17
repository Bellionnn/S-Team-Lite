<template>
  <section v-if="products.length > 0" class="w-full px-4 sm:px-6 lg:px-10 my-8">
    <div class="bg-[#161618] rounded-lg shadow-sm border border-[rgba(242,234,217,0.14)] overflow-hidden p-6">
      <!-- Section Header with Countdown Timer -->
      <div class="flex flex-col sm:flex-row sm:items-center justify-between pb-5 mb-5 border-b border-[rgba(242,234,217,0.14)] gap-4">
        <!-- Title -->
        <div class="flex items-center gap-3">
          <div class="w-2.5 h-6 bg-[#e60012] rounded-full"></div>
          <h2 class="text-lg sm:text-xl font-extrabold text-[#f2ead9] tracking-tight uppercase">
            Top Deals Of The Day
          </h2>
        </div>

        <!-- [GS] Game Store Red Countdown Timer -->
        <div class="flex items-center gap-2">
          <span class="text-xs text-[#a79c86] font-medium mr-1 hidden sm:inline">Hurry up! Offer ends in:</span>
          <div class="flex items-center gap-1.5 text-xs font-bold text-white">
            <div class="bg-[#e60012] px-2 py-1 rounded text-center min-w-[32px]">
              <span class="block leading-none text-xs">{{ days }}</span>
              <span class="block text-[8px] uppercase tracking-tighter opacity-80">Days</span>
            </div>
            <span class="text-[#a79c86] font-bold">:</span>
            <div class="bg-[#e60012] px-2 py-1 rounded text-center min-w-[32px]">
              <span class="block leading-none text-xs">{{ hours }}</span>
              <span class="block text-[8px] uppercase tracking-tighter opacity-80">Hours</span>
            </div>
            <span class="text-[#a79c86] font-bold">:</span>
            <div class="bg-[#e60012] px-2 py-1 rounded text-center min-w-[32px]">
              <span class="block leading-none text-xs">{{ minutes }}</span>
              <span class="block text-[8px] uppercase tracking-tighter opacity-80">Mins</span>
            </div>
            <span class="text-[#a79c86] font-bold">:</span>
            <div class="bg-[#e60012] px-2 py-1 rounded text-center min-w-[32px]">
              <span class="block leading-none text-xs">{{ seconds }}</span>
              <span class="block text-[8px] uppercase tracking-tighter opacity-80">Secs</span>
            </div>
          </div>
        </div>
      </div>

      <!-- Deals Grid -->
      <div class="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6 gap-4">
        <div
          v-for="item in products.slice(0, 6)"
          :key="item.id"
          class="bg-[#161618] rounded border border-[rgba(242,234,217,0.14)] hover:border-[#e60012]/30 hover:shadow-md transition p-3 flex flex-col justify-between cursor-pointer group"
          @click="navigateTo(`/products/${item.id}`)"
        >
          <!-- Top Discount Badge -->
          <div class="flex justify-between items-center mb-2">
            <span
              v-if="calcDiscountPercent(item.price, item.discount_price) > 0"
              class="bg-[#e60012] text-white text-[10px] font-bold px-1.5 py-0.5 rounded-sm"
            >
              -{{ calcDiscountPercent(item.price, item.discount_price) }}%
            </span>
            <span v-else class="text-[10px] text-transparent">.</span>
          </div>

          <!-- Product Image -->
          <div class="relative w-full aspect-square bg-[#1f1f22] rounded overflow-hidden flex items-center justify-center mb-3">
            <img
              :src="item.image_url"
              :alt="item.name"
              class="w-full h-full object-contain p-2 group-hover:scale-105 transition-transform duration-300"
              loading="lazy"
              @error="(e: any) => e.target.src = 'https://images.unsplash.com/photo-1507473885765-e6ed057f782c?w=600&auto=format&fit=crop&q=80'"
            />
          </div>

          <!-- Content -->
          <div>
            <div class="text-[10px] uppercase font-bold text-[#a79c86] mb-1 tracking-wider">
              {{ item.category?.name || 'Deals' }}
            </div>
            <h3 class="text-xs sm:text-[13px] font-semibold text-[#f2ead9] line-clamp-2 leading-snug group-hover:text-[#e60012] transition">
              {{ item.name }}
            </h3>

            <!-- Rating Stars -->
            <div class="flex items-center gap-1 my-2">
              <div class="flex text-[#e60012]">
                <svg v-for="i in 5" :key="i" class="w-3 h-3 fill-current" viewBox="0 0 20 20">
                  <path d="M9.049 2.927c.3-.921 1.603-.921 1.902 0l1.07 3.292a1 1 0 00.95.69h3.462c.969 0 1.371 1.24.588 1.81l-2.8 2.034a1 1 0 00-.364 1.118l1.07 3.292c.3.921-.755 1.688-1.54 1.118l-2.8-2.034a1 1 0 00-1.175 0l-2.8 2.034c-.784.57-1.838-.197-1.539-1.118l1.07-3.292a1 1 0 00-.364-1.118L2.98 8.72c-.783-.57-.38-1.81.588-1.81h3.461a1 1 0 00.951-.69l1.07-3.292z"></path>
                </svg>
              </div>
              <span class="text-[10px] font-bold text-[#a79c86]">({{ item.rating || '4.9' }})</span>
            </div>

            <!-- Price -->
            <div class="flex items-baseline gap-2 mb-3">
              <span class="text-sm font-bold text-[#f2ead9] group-hover:text-[#e60012] transition">
                {{ formatRupiah(item.discount_price > 0 ? item.discount_price : item.price) }}
              </span>
              <span
                v-if="item.discount_price > 0 && item.price > item.discount_price"
                class="text-[11px] text-[#a79c86] line-through"
              >
                {{ formatRupiah(item.price) }}
              </span>
            </div>

            <!-- Progress Bar Sold -->
            <div>
              <div class="flex justify-between text-[10px] text-[#a79c86] mb-1 font-medium">
                <span>Sold: {{ item.sold_count }}</span>
                <span>Available: {{ item.stock }}</span>
              </div>
              <div class="w-full bg-[#26262b] rounded-full h-1.5 overflow-hidden">
                <div
                  class="bg-[#e60012] h-full rounded-full transition-all"
                  :style="{ width: `${Math.min(100, Math.max(20, (item.sold_count % 100)))}%` }"
                ></div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import type { ProductItem } from './ProductCard.vue'
import { useFormat } from '~/composables/useFormat'

defineProps<{
  products: ProductItem[]
}>()

const { formatRupiah, calcDiscountPercent } = useFormat()

const days = ref('02')
const hours = ref('14')
const minutes = ref('35')
const seconds = ref('48')

let timer: any = null

onMounted(() => {
  let totalSeconds = 2 * 86400 + 14 * 3600 + 35 * 60 + 48
  timer = setInterval(() => {
    if (totalSeconds > 0) {
      totalSeconds--
      const d = Math.floor(totalSeconds / 86400)
      const h = Math.floor((totalSeconds % 86400) / 3600)
      const m = Math.floor((totalSeconds % 3600) / 60)
      const s = totalSeconds % 60
      days.value = String(d).padStart(2, '0')
      hours.value = String(h).padStart(2, '0')
      minutes.value = String(m).padStart(2, '0')
      seconds.value = String(s).padStart(2, '0')
    }
  }, 1000)
})

onUnmounted(() => {
  if (timer) clearInterval(timer)
})
</script>
