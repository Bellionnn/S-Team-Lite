<template>
  <div class="w-full px-4 sm:px-6 lg:px-10 py-5 space-y-6">
    <!-- 1. Hero Banner Slider -->
    <div class="relative rounded-lg overflow-hidden shadow-sm h-64 sm:h-80 md:h-96 bg-gradient-to-r from-[#1d1d20] via-[#26262b] to-[#e60012] text-white group">
      <div
        v-if="slides.length > 0"
        class="w-full h-full relative"
        role="region"
        aria-roledescription="carousel"
        aria-label="Featured games"
        tabindex="0"
        @mouseenter="isHovered = true"
        @mouseleave="isHovered = false"
        @focusin="isFocusWithin = true"
        @focusout="handleFocusOut"
        @keydown="onCarouselKeydown"
      >
        <Transition name="carousel" mode="out-in">
          <div
            v-if="slides.length"
            :key="currentIndex"
            class="absolute inset-0 w-full h-full flex flex-col md:flex-row items-center justify-between p-6 sm:p-10 md:p-14 cursor-pointer"
            role="group"
            aria-roledescription="slide"
            :aria-label="`Slide ${currentIndex + 1} dari ${slides.length}`"
            @click="navigateSlide(slides[currentIndex].link_url)"
          >
            <!-- Left Text Content -->
            <div class="z-10 max-w-lg space-y-3 sm:space-y-4">
              <span class="inline-block bg-[#e60012] text-[#f2ead9] font-black text-[11px] uppercase tracking-widest px-3 py-1 rounded-sm shadow-sm">
                NEW ARRIVAL
              </span>
              <h2 class="text-2xl sm:text-4xl md:text-5xl font-black tracking-tight leading-tight uppercase drop-shadow-sm">
                {{ slides[currentIndex].title }}
              </h2>
              <p class="text-xs sm:text-sm text-[#f2ead9] font-light max-w-md hidden sm:block">
                Discover the latest collections with unbeatable prices, official warranty and worldwide fast delivery.
              </p>
              <div>
                <button
                  class="bg-[#e60012] hover:bg-[#e60012] text-[#f2ead9] font-extrabold text-xs uppercase tracking-wider px-6 py-3 rounded transition shadow-md flex items-center gap-2 group-hover:translate-x-1 duration-200"
                >
                  <span>SHOP NOW</span>
                  <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2.5" d="M14 5l7 7m0 0l-7 7m7-7H3"></path>
                  </svg>
                </button>
              </div>
            </div>

            <!-- Right Hero Image -->
            <div class="relative w-48 sm:w-72 md:w-96 aspect-square flex items-center justify-center">
              <img
                :src="slides[currentIndex].image_url"
                :alt="slides[currentIndex].title"
                class="w-full h-full object-contain drop-shadow-2xl hover:scale-105 transition-transform duration-500"
                loading="eager"
              />
            </div>
          </div>
        </Transition>

        <!-- Navigation Arrows -->
        <button
          @click.stop="prevSlide"
          class="absolute left-3 top-1/2 -translate-y-1/2 bg-black/40 hover:bg-black/70 text-white p-2.5 rounded-full opacity-0 group-hover:opacity-100 transition duration-200 z-20"
          aria-label="Previous Slide"
        >
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2.5" d="M15 19l-7-7 7-7"></path>
          </svg>
        </button>
        <button
          @click.stop="nextSlide"
          class="absolute right-3 top-1/2 -translate-y-1/2 bg-black/40 hover:bg-black/70 text-white p-2.5 rounded-full opacity-0 group-hover:opacity-100 transition duration-200 z-20"
          aria-label="Next Slide"
        >
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2.5" d="M9 5l7 7-7 7"></path>
          </svg>
        </button>

        <!-- Dots Indicator -->
        <div class="absolute bottom-4 left-1/2 -translate-x-1/2 flex space-x-2 z-20">
          <button
            v-for="(_, index) in slides"
            :key="index"
            type="button"
            @click.stop="goTo(index)"
            :aria-label="`Go to slide ${index + 1}`"
            :aria-current="currentIndex === index ? 'true' : 'false'"
            :class="[
              'h-2.5 rounded-full transition-all duration-300',
              currentIndex === index ? 'w-8 bg-[#e60012]' : 'w-2.5 bg-white/50 hover:bg-white'
            ]"
          />
        </div>
      </div>
    </div>

    <!-- 2. Value Proposition 4-Column Bar ([GS] Game Store signature) -->
    <div class="bg-[#161618] rounded-lg border border-[rgba(242,234,217,0.14)] p-5 shadow-sm grid grid-cols-2 lg:grid-cols-4 gap-6">
      <!-- 1. Free Delivery -->
      <div class="flex items-center gap-3.5">
        <div class="w-12 h-12 rounded-full bg-[#f2ead9] text-[#e60012] flex items-center justify-center flex-shrink-0">
          <svg class="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 16V6a1 1 0 00-1-1H4a1 1 0 00-1 1v10a1 1 0 001 1h1m8-1a1 1 0 01-1 1H9m4-1V8a1 1 0 011-1h2.586a1 1 0 01.707.293l3.414 3.414a1 1 0 01.293.707V16a1 1 0 01-1 1h-1m-6-1a1 1 0 001 1h1M5 17a2 2 0 104 0m-4 0a2 2 0 114 0m6 0a2 2 0 104 0m-4 0a2 2 0 114 0"></path>
          </svg>
        </div>
        <div>
          <h4 class="font-bold text-xs uppercase tracking-wide text-[#f2ead9]">Free Delivery</h4>
          <p class="text-[11px] text-[#a79c86]">For all orders over Rp 200.000</p>
        </div>
      </div>

      <!-- 2. 90 Days Return -->
      <div class="flex items-center gap-3.5">
        <div class="w-12 h-12 rounded-full bg-[#e60012] text-[#f2ead9] flex items-center justify-center flex-shrink-0">
          <svg class="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15"></path>
          </svg>
        </div>
        <div>
          <h4 class="font-bold text-xs uppercase tracking-wide text-[#f2ead9]">90 Days Return</h4>
          <p class="text-[11px] text-[#a79c86]">If goods have problems</p>
        </div>
      </div>

      <!-- 3. Secure Payment -->
      <div class="flex items-center gap-3.5">
        <div class="w-12 h-12 rounded-full bg-[#26262b] text-[#f2ead9] flex items-center justify-center flex-shrink-0">
          <svg class="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m5.618-4.016A11.955 11.955 0 0112 2.944a11.955 11.955 0 01-8.618 3.04A12.02 12.02 0 003 9c0 5.591 3.824 10.29 9 11.622 5.176-1.332 9-6.03 9-11.622 0-1.042-.133-2.052-.382-3.016z"></path>
          </svg>
        </div>
        <div>
          <h4 class="font-bold text-xs uppercase tracking-wide text-[#f2ead9]">Secure Payment</h4>
          <p class="text-[11px] text-[#a79c86]">100% secure payment guarantee</p>
        </div>
      </div>

      <!-- 4. 24/7 Support -->
      <div class="flex items-center gap-3.5">
        <div class="w-12 h-12 rounded-full bg-[#f2ead9] text-[#121212] flex items-center justify-center flex-shrink-0">
          <svg class="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M18.364 5.636l-3.536 3.536m0 5.656l3.536 3.536M9.172 9.172L5.636 5.636m3.536 9.192l-3.536 3.536M21 12a9 9 0 11-18 0 9 9 0 0118 0zm-5 0a4 4 0 11-8 0 4 4 0 018 0z"></path>
          </svg>
        </div>
        <div>
          <h4 class="font-bold text-xs uppercase tracking-wide text-[#f2ead9]">24/7 Support</h4>
          <p class="text-[11px] text-[#a79c86]">Dedicated support line</p>
        </div>
      </div>
    </div>

    <!-- 3. Three Featured Promo Cards (Image 2 style) -->
    <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
      <!-- Promo 1 -->
      <div
        @click="navigateTo('/products?category_id=1')"
        class="bg-[#1a1a1d] rounded-lg p-5 text-white flex items-center justify-between cursor-pointer hover:shadow-lg transition group relative overflow-hidden"
      >
        <div class="z-10">
          <span class="text-[10px] font-bold text-[#e60012] uppercase tracking-wider block mb-1">Exclusive Deal</span>
          <h3 class="text-base font-bold leading-tight group-hover:text-white transition">Smart Watches & Accessories</h3>
          <p class="text-[11px] text-gray-300 mt-1">From Rp 350.000</p>
          <span class="inline-block mt-3 text-xs font-bold underline text-[#f2ead9] hover:text-white focus-visible:text-white active:text-white">Discover Now &rarr;</span>
        </div>
        <div class="w-24 h-24 flex-shrink-0">
          <img
            src="https://images.unsplash.com/photo-1546868871-7041f2a55e12?w=300&auto=format&fit=crop&q=80"
            alt="Smart Watch"
            class="w-full h-full object-contain group-hover:scale-110 transition duration-300"
          />
        </div>
      </div>

      <!-- Promo 2 -->
      <div
        @click="navigateTo('/products?category_id=2')"
        class="bg-[#e60012] rounded-lg p-5 text-white flex items-center justify-between cursor-pointer hover:shadow-lg transition group relative overflow-hidden"
      >
        <div class="z-10">
          <span class="text-[10px] font-bold text-[#e60012] uppercase tracking-wider block mb-1">On Sale</span>
          <h3 class="text-base font-bold leading-tight group-hover:text-white transition">Wireless Noise Headphones</h3>
          <p class="text-[11px] text-[#f2ead9] mt-1">Up to 40% OFF</p>
          <span class="inline-block mt-3 text-xs font-bold underline text-[#f2ead9] hover:text-white focus-visible:text-white active:text-white">Shop Deals &rarr;</span>
        </div>
        <div class="w-24 h-24 flex-shrink-0">
          <img
            src="https://images.unsplash.com/photo-1505740420928-5e560c06d30e?w=300&auto=format&fit=crop&q=80"
            alt="Headphones"
            class="w-full h-full object-contain group-hover:scale-110 transition duration-300"
          />
        </div>
      </div>

      <!-- Promo 3 -->
      <div
        @click="navigateTo('/products?category_id=1')"
        class="bg-[#e60012] rounded-lg p-5 text-white flex items-center justify-between cursor-pointer hover:shadow-lg transition group relative overflow-hidden"
      >
        <div class="z-10">
          <span class="text-[10px] font-bold text-[#e60012] uppercase tracking-wider block mb-1">Hot Sale</span>
          <h3 class="text-base font-bold leading-tight group-hover:text-white transition">Gaming & Productivity Laptops</h3>
          <p class="text-[11px] text-[#f2ead9] mt-1">Starting from Rp 8.000.000</p>
          <span class="inline-block mt-3 text-xs font-bold underline text-[#f2ead9] hover:text-white focus-visible:text-white active:text-white">Explore More &rarr;</span>
        </div>
        <div class="w-24 h-24 flex-shrink-0">
          <img
            src="https://images.unsplash.com/photo-1517336714731-489689fd1ca8?w=300&auto=format&fit=crop&q=80"
            alt="Laptop"
            class="w-full h-full object-contain group-hover:scale-110 transition duration-300"
          />
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'

export interface SlideItem {
  id: number
  title: string
  image_url: string
  link_url: string
  order_num: number
}

const props = defineProps<{
  slides: SlideItem[]
}>()

const currentIndex = ref(0)
const prefersReducedMotion = ref(false)
const isDocumentHidden = ref(false)
const isHovered = ref(false)
const isFocusWithin = ref(false)
let autoplayTimer: ReturnType<typeof setInterval> | null = null
let motionCleanup: (() => void) | null = null

const canAutoplay = computed(() =>
  props.slides.length > 1 &&
  !prefersReducedMotion.value &&
  !isDocumentHidden.value &&
  !isHovered.value &&
  !isFocusWithin.value
)

const stopAutoplay = () => {
  if (autoplayTimer) {
    clearInterval(autoplayTimer)
    autoplayTimer = null
  }
}

const startAutoplay = () => {
  if (!import.meta.client) return
  stopAutoplay()
  if (!canAutoplay.value) return
  autoplayTimer = setInterval(nextSlide, 5000)
}

const restartAutoplay = () => {
  if (canAutoplay.value) startAutoplay()
  else stopAutoplay()
}

watch(canAutoplay, () => restartAutoplay())

const goTo = (index: number) => {
  if (props.slides.length === 0) return
  const total = props.slides.length
  const next = ((index % total) + total) % total
  if (next === currentIndex.value) return
  currentIndex.value = next
  restartAutoplay()
}

const nextSlide = () => goTo(currentIndex.value + 1)
const prevSlide = () => goTo(currentIndex.value - 1)

const navigateSlide = (url: string) => {
  if (url) {
    navigateTo(url)
  }
}

const onCarouselKeydown = (event: KeyboardEvent) => {
  if (event.key === 'ArrowRight') {
    event.preventDefault()
    nextSlide()
  } else if (event.key === 'ArrowLeft') {
    event.preventDefault()
    prevSlide()
  } else if (event.key === 'Home') {
    event.preventDefault()
    goTo(0)
  } else if (event.key === 'End') {
    event.preventDefault()
    goTo(props.slides.length - 1)
  }
}

const handleFocusOut = (event: FocusEvent) => {
  const next = event.relatedTarget as Node | null
  if (!next || !event.currentTarget instanceof HTMLElement || !event.currentTarget.contains(next)) {
    isFocusWithin.value = false
    restartAutoplay()
  }
}

const onVisibilityChange = () => {
  isDocumentHidden.value = document.hidden
  restartAutoplay()
}

const onMotionChange = (event: MediaQueryListEvent) => {
  prefersReducedMotion.value = event.matches
  restartAutoplay()
}

watch(
  () => props.slides.length,
  (length) => {
    if (length === 0) {
      currentIndex.value = 0
      stopAutoplay()
      return
    }
    if (currentIndex.value >= length) currentIndex.value = length - 1
    restartAutoplay()
  }
)

onMounted(() => {
  if (!import.meta.client) return

  prefersReducedMotion.value = window.matchMedia('(prefers-reduced-motion: reduce)').matches
  isDocumentHidden.value = document.hidden

  const motionQuery = window.matchMedia('(prefers-reduced-motion: reduce)')
  motionQuery.addEventListener('change', onMotionChange)
  document.addEventListener('visibilitychange', onVisibilityChange)
  motionCleanup = () => {
    motionQuery.removeEventListener('change', onMotionChange)
    document.removeEventListener('visibilitychange', onVisibilityChange)
  }

  restartAutoplay()
})

onBeforeUnmount(() => {
  stopAutoplay()
  motionCleanup?.()
  motionCleanup = null
})
</script>

<style scoped>
.carousel-enter-active,
.carousel-leave-active {
  transition: opacity 260ms ease, transform 260ms var(--gs-ease, cubic-bezier(0.22, 1, 0.36, 1));
}
.carousel-enter-from,
.carousel-leave-to {
  opacity: 0;
  transform: translateY(8px);
}
@media (prefers-reduced-motion: reduce) {
  .carousel-enter-active,
  .carousel-leave-active {
    transition: none;
  }
  .carousel-enter-from,
  .carousel-leave-to {
    transform: none;
  }
}
</style>
