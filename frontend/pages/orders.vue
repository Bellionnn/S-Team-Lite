<template>
  <div class="min-h-screen bg-gs-background flex flex-col justify-between">
    <TheHeader />

    <main class="w-full px-4 sm:px-6 lg:px-10 py-8 flex-1">
      <div class="flex items-center justify-between mb-6">
        <h1 class="text-xl font-extrabold text-gs-text flex items-center gap-2">
          <svg class="w-6 h-6 text-gs-primary" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M16 11V7a4 4 0 00-8 0v4M5 9h14l1 12H4L5 9z"></path>
          </svg>
          {{ t('orders.title') }}
        </h1>
        <NuxtLink to="/games" class="text-xs text-gs-accent font-bold hover:underline">
          {{ t('browseGames') }} &rarr;
        </NuxtLink>
      </div>

      <!-- Filter Tabs -->
      <div class="bg-gs-surface-raised rounded-none shadow-[3px_3px_0_var(--gs-color-text)] border border-gs-text flex overflow-x-auto text-xs font-bold text-gs-text-muted">
        <button
          v-for="tab in tabs"
          :key="tab.value"
          @click="changeTab(tab.value)"
          :class="[
            'py-3.5 px-6 whitespace-nowrap border-b-2 transition hover:-translate-y-1 flex items-center gap-1.5',
            activeTab === tab.value
              ? 'border-gs-primary text-gs-primary'
              : 'border-transparent hover:text-gs-primary'
          ]"
        >
          <span>{{ tab.label }}</span>
        </button>
      </div>

      <!-- Orders List -->
      <div v-if="loading" class="bg-gs-surface-raised p-12 text-center text-gs-text-muted rounded-none shadow-[3px_3px_0_var(--gs-color-text)] border border-gs-text border-t-0 text-xs">
        {{ t('orders.loading') }}
      </div>

      <div v-else-if="failed" class="gs-error" role="alert">
        {{ t('common.loadFailed') }} <button @click="fetchOrders">{{ t('catalog.tryAgain') }}</button>
      </div>
      <div v-else-if="orders.length === 0" class="bg-gs-surface-raised p-16 text-center rounded-none shadow-[3px_3px_0_var(--gs-color-text)] border border-gs-text border-t-0">
        <div class="w-20 h-20 rounded-none bg-gs-surface-muted text-gs-accent flex items-center justify-center mx-auto mb-3">
          <svg class="w-10 h-10" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M9 5H7a2 2 0 00-2 2v12a2 2 0 002 2h10a2 2 0 002-2V7a2 2 0 00-2-2h-2M9 5a2 2 0 002 2h2a2 2 0 002-2M9 5a2 2 0 012-2h2a2 2 0 012 2m-3 7h3m-3 4h3m-6-4h.01M9 16h.01"></path>
          </svg>
        </div>
        <h3 class="text-sm font-bold text-gs-text mb-1">{{ t('orders.emptyTitle') }}</h3>
        <p class="text-xs text-gs-text-muted mb-4">{{ t('orders.emptyDescription') }}</p>
        <ComicButton to="/games" variant="primary">
          {{ t('browseGames') }}
        </ComicButton>
      </div>

      <div v-else class="space-y-4 mt-4">
        <div
          v-for="order in orders"
          :key="order.id"
          class="bg-gs-surface-raised rounded-none shadow-[3px_3px_0_var(--gs-color-text)] border border-gs-text p-6 space-y-4"
        >
          <!-- Order Header -->
          <div class="flex flex-wrap items-center justify-between pb-3 border-b border-gs-surface-muted gap-2 text-xs">
            <div class="flex items-center gap-3">
              <span class="font-bold text-gs-text">[GS] Game Store</span>
              <span class="text-gs-text-muted">|</span>
              <span class="font-mono text-gs-text-muted font-semibold">{{ order.invoice_number }}</span>
              <span class="text-gs-text-muted">•</span>
              <span class="text-gs-text-muted">{{ formatDate(order.created_at) }}</span>
            </div>

            <div class="flex items-center gap-2">
              <span class="text-[11px] uppercase font-bold px-2.5 py-0.5 rounded-full" :class="getStatusBadgeClass(order.status)">
                {{ getStatusLabel(order.status) }}
              </span>
            </div>
          </div>

          <!-- Items in this Order -->
          <div class="divide-y divide-gs-surface-muted text-xs">
            <div
              v-for="item in order.items"
              :key="item.id"
              class="py-2.5 flex items-center justify-between gap-4"
            >
              <div class="flex items-center gap-3">
                <img
                  :src="item.product?.image_url || 'https://images.unsplash.com/photo-1523275335684-37898b6baf30?w=200'"
                  :alt="item.product_name"
                  class="w-14 h-14 object-cover rounded-none border border-gs-border"
                />
                <div>
                  <h4 class="font-medium text-gs-text line-clamp-1">{{ item.product_name }}</h4>
                  <p class="text-gs-text-muted text-[10px] mt-0.5">x{{ item.quantity }}</p>
                </div>
              </div>
              <div class="text-right font-semibold text-gs-text">
                {{ formatRupiah(item.subtotal) }}
              </div>
            </div>
          </div>

          <!-- Order Footer (Total & Actions) -->
          <div class="pt-3 border-t border-gs-surface-muted flex flex-wrap items-center justify-between gap-3 text-xs">
            <div class="text-gs-text-muted text-[11px]">
              {{ t('orders.courier') }}: <strong>{{ order.shipping_method }}</strong> | {{ t('orders.payment') }}: <strong>{{ order.payment_method }}</strong>
            </div>

            <div class="flex items-center gap-4">
              <div class="flex items-baseline gap-1">
                <span class="text-gs-text-muted">{{ t('orders.orderTotal') }}</span>
                <span class="text-base font-bold text-gs-primary">{{ formatRupiah(order.grand_total) }}</span>
              </div>

              <ComicButton variant="cream" size="sm" @click="openDetail(order)">
                {{ t('orders.details') }}
              </ComicButton>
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
      <div class="bg-gs-surface-raised rounded-none max-w-xl w-full max-h-[90vh] overflow-y-auto p-6 shadow-[4px_4px_0_var(--gs-color-text)] space-y-4 text-xs">
        <div class="flex items-center justify-between pb-3 border-b border-gs-border">
          <div>
            <h3 class="font-bold text-base text-gs-text">{{ t('orders.details') }}</h3>
            <p class="font-mono text-gs-text-muted font-semibold">{{ selectedOrder.invoice_number }}</p>
          </div>
          <button @click="selectedOrder = null" :aria-label="t('orders.close')" class="text-gs-text-muted hover:text-gs-text text-lg font-bold">✕</button>
        </div>

        <div class="space-y-3">
          <div class="bg-gs-warning/10 p-3 rounded-none border border-gs-warning/20">
            <div class="flex justify-between items-center">
              <span class="font-bold text-gs-text">{{ t('orders.statusLabel') }}</span>
              <span class="uppercase font-bold px-2 py-0.5 rounded-none text-[10px]" :class="getStatusBadgeClass(selectedOrder.status)">
                {{ getStatusLabel(selectedOrder.status) }}
              </span>
            </div>
          </div>

          <div>
            <h4 class="font-bold text-gs-text uppercase mb-1">{{ t('orders.recipientAddress') }}</h4>
            <div class="p-3 bg-gs-background rounded-none border border-gs-text text-gs-text leading-relaxed">
              <p class="font-bold">{{ selectedOrder.customer_name }} ({{ selectedOrder.customer_phone }})</p>
              <p>{{ selectedOrder.shipping_address }}</p>
              <p v-if="selectedOrder.notes" class="mt-1 text-gs-text-muted italic">{{ t('orders.note') }}: "{{ selectedOrder.notes }}"</p>
            </div>
          </div>

          <div>
            <h4 class="font-bold text-gs-text uppercase mb-2">{{ t('orders.purchasedItems') }}</h4>
            <div class="divide-y divide-gs-surface-muted border rounded">
              <div v-for="item in selectedOrder.items" :key="item.id" class="p-2.5 flex justify-between items-center">
                <div>
                  <p class="font-medium text-gs-text">{{ item.product_name }}</p>
                  <p class="text-[10px] text-gs-text-muted">{{ item.quantity }} x {{ formatRupiah(item.product_price) }}</p>
                </div>
                <span class="font-bold text-gs-text">{{ formatRupiah(item.subtotal) }}</span>
              </div>
            </div>
          </div>

          <div class="pt-2 border-t border-gs-surface-muted space-y-1.5 text-gs-text-muted">
            <div class="flex justify-between">
              <span>{{ t('orders.productSubtotal') }}</span>
              <span>{{ formatRupiah(selectedOrder.total_product_price) }}</span>
            </div>
            <div class="flex justify-between">
              <span>{{ t('orders.shippingCost').replace('{method}', selectedOrder.shipping_method) }}</span>
              <span>{{ formatRupiah(selectedOrder.shipping_cost) }}</span>
            </div>
            <div class="flex justify-between font-bold text-sm text-gs-text pt-2 border-t">
              <span>{{ t('orders.totalPayment') }}</span>
              <span class="text-gs-primary font-black">{{ formatRupiah(selectedOrder.grand_total) }}</span>
            </div>
          </div>
        </div>

        <div class="pt-3 border-t flex justify-end">
          <ComicButton variant="primary" size="sm" @click="selectedOrder = null">
            {{ t('orders.close') }}
          </ComicButton>
        </div>
      </div>
    </div>

    <TheFooter />
  </div>
</template>

<script setup lang="ts">
import { useAuthStore } from '~/stores/auth'
import ComicButton from '~/components/comic/ComicButton.vue'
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
    case 'pending': return 'bg-gs-surface-muted text-gs-text'
    case 'processing': return 'bg-gs-secondary/35 text-gs-text'
    case 'shipped': return 'bg-gs-secondary/35 text-gs-text'
    case 'completed': return 'bg-gs-primary text-gs-text-on-accent'
    case 'cancelled': return 'bg-gs-surface-muted text-gs-danger'
    default: return 'bg-gs-surface-muted text-gs-text'
  }
}

onMounted(() => {
  fetchOrders()
})
</script>

