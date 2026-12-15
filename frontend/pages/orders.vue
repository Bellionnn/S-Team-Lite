<template>
  <div class="min-h-screen bg-[#F5F4EE] flex flex-col justify-between">
    <TheHeader />

    <main class="w-full px-4 sm:px-6 lg:px-10 py-8 flex-1">
      <div class="flex items-center justify-between mb-6">
        <h1 class="text-xl font-extrabold text-[#121212] flex items-center gap-2">
          <svg class="w-6 h-6 text-[#233a95]" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M16 11V7a4 4 0 00-8 0v4M5 9h14l1 12H4L5 9z"></path>
          </svg>
          {{ t('orders.title') }}
        </h1>
        <NuxtLink to="/games" class="text-xs text-[#E60012] font-bold hover:underline">
          {{ t('browseGames') }} &rarr;
        </NuxtLink>
      </div>

      <!-- Filter Tabs -->
      <div class="bg-white rounded-none shadow-[3px_3px_0_#121212] border border-[#121212] flex overflow-x-auto text-xs font-bold text-gray-600">
        <button
          v-for="tab in tabs"
          :key="tab.value"
          @click="changeTab(tab.value)"
          :class="[
            'py-3.5 px-6 whitespace-nowrap border-b-2 transition flex items-center gap-1.5',
            activeTab === tab.value
              ? 'border-[#233a95] text-[#233a95]'
              : 'border-transparent hover:text-[#233a95]'
          ]"
        >
          <span>{{ tab.label }}</span>
        </button>
      </div>

      <!-- Orders List -->
      <div v-if="loading" class="bg-white p-12 text-center text-[#777777] rounded-none shadow-[3px_3px_0_#121212] border border-[#121212] border-t-0 text-xs">
        {{ t('orders.loading') }}
      </div>

      <div v-else-if="failed" class="gs-error" role="alert">
        {{ t('common.loadFailed') }} <button @click="fetchOrders">{{ t('catalog.tryAgain') }}</button>
      </div>
      <div v-else-if="orders.length === 0" class="bg-white p-16 text-center rounded-none shadow-[3px_3px_0_#121212] border border-[#121212] border-t-0">
        <div class="w-20 h-20 rounded-none bg-[#D8D8D8] text-[#E60012] flex items-center justify-center mx-auto mb-3">
          <svg class="w-10 h-10" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M9 5H7a2 2 0 00-2 2v12a2 2 0 002 2h10a2 2 0 002-2V7a2 2 0 00-2-2h-2M9 5a2 2 0 002 2h2a2 2 0 002-2M9 5a2 2 0 012-2h2a2 2 0 012 2m-3 7h3m-3 4h3m-6-4h.01M9 16h.01"></path>
          </svg>
        </div>
        <h3 class="text-sm font-bold text-[#121212] mb-1">{{ t('orders.emptyTitle') }}</h3>
        <p class="text-xs text-[#777777] mb-4">{{ t('orders.emptyDescription') }}</p>
        <NuxtLink to="/games" class="bg-[#fcbe00] hover:bg-[#121212] text-[#FFFFFF] px-6 py-2 rounded-none text-xs font-bold uppercase tracking-wider transition shadow-sm">
          {{ t('browseGames') }}
        </NuxtLink>
      </div>

      <div v-else class="space-y-4 mt-4">
        <div
          v-for="order in orders"
          :key="order.id"
          class="bg-white rounded-none shadow-[3px_3px_0_#121212] border border-[#121212] p-6 space-y-4"
        >
          <!-- Order Header -->
          <div class="flex flex-wrap items-center justify-between pb-3 border-b border-[#D8D8D8] gap-2 text-xs">
            <div class="flex items-center gap-3">
              <span class="font-bold text-gray-800">[GS] Game Store</span>
              <span class="text-gray-300">|</span>
              <span class="font-mono text-[#666666] font-semibold">{{ order.invoice_number }}</span>
              <span class="text-gray-300">•</span>
              <span class="text-gray-400">{{ formatDate(order.created_at) }}</span>
            </div>

            <div class="flex items-center gap-2">
              <span class="text-[11px] uppercase font-bold px-2.5 py-0.5 rounded-full" :class="getStatusBadgeClass(order.status)">
                {{ getStatusLabel(order.status) }}
              </span>
            </div>
          </div>

          <!-- Items in this Order -->
          <div class="divide-y divide-[#D8D8D8] text-xs">
            <div
              v-for="item in order.items"
              :key="item.id"
              class="py-2.5 flex items-center justify-between gap-4"
            >
              <div class="flex items-center gap-3">
                <img
                  :src="item.product?.image_url || 'https://images.unsplash.com/photo-1523275335684-37898b6baf30?w=200'"
                  :alt="item.product_name"
                  class="w-14 h-14 object-cover rounded-none border border-gray-200"
                />
                <div>
                  <h4 class="font-medium text-[#121212] line-clamp-1">{{ item.product_name }}</h4>
                  <p class="text-gray-400 text-[10px] mt-0.5">x{{ item.quantity }}</p>
                </div>
              </div>
              <div class="text-right font-semibold text-gray-800">
                {{ formatRupiah(item.subtotal) }}
              </div>
            </div>
          </div>

          <!-- Order Footer (Total & Actions) -->
          <div class="pt-3 border-t border-[#D8D8D8] flex flex-wrap items-center justify-between gap-3 text-xs">
            <div class="text-gray-500 text-[11px]">
              {{ t('orders.courier') }}: <strong>{{ order.shipping_method }}</strong> | {{ t('orders.payment') }}: <strong>{{ order.payment_method }}</strong>
            </div>

            <div class="flex items-center gap-4">
              <div class="flex items-baseline gap-1">
                <span class="text-gray-600">{{ t('orders.orderTotal') }}</span>
                <span class="text-base font-bold text-[#233a95]">{{ formatRupiah(order.grand_total) }}</span>
              </div>

              <button
                @click="openDetail(order)"
                class="border border-[#121212] hover:border-[#E60012] hover:text-[#E60012] text-[#333333] px-4 py-1.5 rounded-none transition font-bold text-xs"
              >
                {{ t('orders.details') }}
              </button>
            </div>
          </div>
        </div>
      </div>
    </main>

    <!-- Modal Rincian Pesanan -->
    <div
      v-if="selectedOrder"
      class="fixed inset-0 bg-black/60 z-50 flex items-center justify-center p-4 backdrop-blur-xs"
      @click.self="selectedOrder = null"
    >
      <div class="bg-white rounded-none max-w-xl w-full max-h-[90vh] overflow-y-auto p-6 shadow-[4px_4px_0_#121212] space-y-4 text-xs">
        <div class="flex items-center justify-between pb-3 border-b border-gray-200">
          <div>
            <h3 class="font-bold text-base text-gray-900">{{ t('orders.details') }}</h3>
            <p class="font-mono text-[#666666] font-semibold">{{ selectedOrder.invoice_number }}</p>
          </div>
          <button @click="selectedOrder = null" class="text-gray-400 hover:text-gray-600 text-lg font-bold">✕</button>
        </div>

        <div class="space-y-3">
          <div class="bg-orange-50 p-3 rounded-none border border-orange-100">
            <div class="flex justify-between items-center">
              <span class="font-bold text-gray-700">{{ t('orders.statusLabel') }}</span>
              <span class="uppercase font-bold px-2 py-0.5 rounded-none text-[10px]" :class="getStatusBadgeClass(selectedOrder.status)">
                {{ getStatusLabel(selectedOrder.status) }}
              </span>
            </div>
          </div>

          <div>
            <h4 class="font-bold text-[#333333] uppercase mb-1">{{ t('orders.recipientAddress') }}</h4>
            <div class="p-3 bg-[#F5F4EE] rounded-none border border-[#121212] text-[#333333] leading-relaxed">
              <p class="font-bold">{{ selectedOrder.customer_name }} ({{ selectedOrder.customer_phone }})</p>
              <p>{{ selectedOrder.shipping_address }}</p>
              <p v-if="selectedOrder.notes" class="mt-1 text-[#666666] italic">{{ t('orders.note') }}: "{{ selectedOrder.notes }}"</p>
            </div>
          </div>

          <div>
            <h4 class="font-bold text-[#333333] uppercase mb-2">{{ t('orders.purchasedItems') }}</h4>
            <div class="divide-y divide-[#D8D8D8] border rounded">
              <div v-for="item in selectedOrder.items" :key="item.id" class="p-2.5 flex justify-between items-center">
                <div>
                  <p class="font-medium text-gray-800">{{ item.product_name }}</p>
                  <p class="text-[10px] text-gray-400">{{ item.quantity }} x {{ formatRupiah(item.product_price) }}</p>
                </div>
                <span class="font-bold text-gray-800">{{ formatRupiah(item.subtotal) }}</span>
              </div>
            </div>
          </div>

          <div class="pt-2 border-t border-[#D8D8D8] space-y-1.5 text-gray-600">
            <div class="flex justify-between">
              <span>{{ t('orders.productSubtotal') }}</span>
              <span>{{ formatRupiah(selectedOrder.total_product_price) }}</span>
            </div>
            <div class="flex justify-between">
              <span>{{ t('orders.shippingCost').replace('{method}', selectedOrder.shipping_method) }}</span>
              <span>{{ formatRupiah(selectedOrder.shipping_cost) }}</span>
            </div>
            <div class="flex justify-between font-bold text-sm text-[#121212] pt-2 border-t">
              <span>{{ t('orders.totalPayment') }}</span>
              <span class="text-[#233a95] font-black">{{ formatRupiah(selectedOrder.grand_total) }}</span>
            </div>
          </div>
        </div>

        <div class="pt-3 border-t flex justify-end">
          <button
            @click="selectedOrder = null"
            class="bg-gray-800 hover:bg-[#E60012] text-white px-5 py-2 rounded-none font-semibold text-xs transition"
          >
            {{ t('orders.close') }}
          </button>
        </div>
      </div>
    </div>

    <TheFooter />
  </div>
</template>

<script setup lang="ts">
import { useAuthStore } from '~/stores/auth'
import { useFormat } from '~/composables/useFormat'

const authStore = useAuthStore()
const { apiFetch } = useApi()
const { formatRupiah, formatDate } = useFormat()
const { t } = useLanguage()

const orders = ref<any[]>([])
const loading = ref(false)
const activeTab = ref('all')
const failed = ref(false)
const selectedOrder = ref<any>(null)

const tabs = computed(() => [
  { label: t('orders.tabAll'), value: 'all' },
  { label: t('orders.tabPending'), value: 'pending' },
  { label: t('orders.tabProcessing'), value: 'processing' },
  { label: t('orders.tabShipped'), value: 'shipped' },
  { label: t('orders.tabCompleted'), value: 'completed' },
  { label: t('orders.tabCancelled'), value: 'cancelled' }
])

const fetchOrders = async () => {
  if (!authStore.isAuthenticated) {
    navigateTo('/login')
    return
  }
  loading.value = true
  failed.value = false
  try {
    const url = activeTab.value === 'all' ? '/orders' : `/orders?status=${activeTab.value}`
    const res: any = await apiFetch(url)
    orders.value = res.data || []
  } catch (err) {
    failed.value = true
  } finally {
    loading.value = false
  }
}

const changeTab = (tab: string) => {
  activeTab.value = tab
  fetchOrders()
}

const openDetail = (order: any) => {
  selectedOrder.value = order
}

const getStatusLabel = (status: string) => {
  switch (status) {
    case 'pending': return t('orders.tabPending')
    case 'processing': return t('orders.tabProcessing')
    case 'shipped': return t('orders.statusShipped')
    case 'completed': return t('orders.statusCompleted')
    case 'cancelled': return t('orders.tabCancelled')
    default: return status
  }
}

const getStatusBadgeClass = (status: string) => {
  switch (status) {
    case 'pending': return 'bg-[#E5B52B] text-[#121212]'
    case 'processing': return 'bg-[#D8D8D8] text-[#121212]'
    case 'shipped': return 'bg-[#121212] text-[#FFFFFF]'
    case 'completed': return 'bg-[#E60012] text-[#FFFFFF]'
    case 'cancelled': return 'bg-[#F5F4EE] text-[#E60012]'
    default: return 'bg-[#D8D8D8] text-[#121212]'
  }
}

onMounted(() => {
  fetchOrders()
})
</script>
