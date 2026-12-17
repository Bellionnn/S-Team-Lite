<template>
  <section class="w-full px-4 sm:px-6 lg:px-10 my-8">
    <div class="bg-[#161618] rounded-lg shadow-sm border border-[rgba(242,234,217,0.14)] p-6">
      <div class="flex items-center justify-between pb-4 mb-5 border-b border-[rgba(242,234,217,0.14)]">
        <div class="flex items-center gap-3">
          <div class="w-2.5 h-6 bg-[#e60012] rounded-full"></div>
          <h2 class="text-lg font-extrabold text-[#f2ead9] tracking-tight uppercase">
            Popular Categories
          </h2>
        </div>
        <NuxtLink to="/products" class="text-xs text-[#e60012] hover:text-white hover:underline font-bold flex items-center gap-1">
          <span>View All Departments</span>
          <svg class="w-3.5 h-3.5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2.5" d="M9 5l7 7-7 7"></path>
          </svg>
        </NuxtLink>
      </div>

      <!-- Categories Grid -->
      <div class="grid grid-cols-2 sm:grid-cols-4 md:grid-cols-6 lg:grid-cols-8 xl:grid-cols-10 gap-4">
        <NuxtLink
          v-for="cat in categories"
          :key="cat.id"
          :to="`/products?category_id=${cat.id}`"
          class="flex flex-col items-center text-center p-3 rounded-lg border border-[rgba(242,234,217,0.14)] hover:border-[#e60012] hover:shadow-md transition group cursor-pointer bg-[#161618]"
        >
          <div class="w-16 h-16 rounded-full overflow-hidden mb-2.5 bg-[#1f1f22] border border-[rgba(242,234,217,0.14)] flex items-center justify-center p-1.5 group-hover:scale-105 transition-transform duration-300">
            <img
              :src="cat.icon_url || 'https://images.unsplash.com/photo-1498049794561-7780e7231661?w=200'"
              :alt="cat.name"
              class="w-full h-full object-cover rounded-full"
              loading="lazy"
            />
          </div>
          <span class="text-xs text-[#f2ead9] font-semibold group-hover:text-[#e60012] transition line-clamp-2 leading-tight">
            {{ cat.name }}
          </span>
        </NuxtLink>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
export interface CategoryItem {
  id: number
  name: string
  slug: string
  icon_url: string
  description?: string
}

defineProps<{
  categories: CategoryItem[]
}>()
</script>
