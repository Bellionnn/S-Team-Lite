<template>
  <div class="min-h-screen bg-gs-background flex flex-col justify-between">
    <TheHeader />

    <main class="w-full px-4 sm:px-6 lg:px-10 py-8 flex-1 space-y-6">
      <!-- Breadcrumb -->
      <nav class="flex items-center space-x-2 text-xs text-gs-text-muted">
        <NuxtLink to="/" class="hover:text-gs-accent">{{ t('footer.home') }}</NuxtLink>
        <span>/</span>
        <NuxtLink to="/cart" class="hover:text-gs-accent">{{ t('checkout.breadcrumbCart') }}</NuxtLink>
        <span>/</span>
        <span class="text-gs-text font-medium">{{ t('checkout.breadcrumbCheckout') }}</span>
      </nav>

      <!-- 1. Address & Contact Information -->
      <div class="bg-gs-surface-raised rounded-none shadow-gs-card border border-gs-border overflow-hidden">
        <div class="h-1 bg-gs-accent"></div>
        <div class="p-6">
          <div class="flex items-center gap-2 text-gs-accent font-extrabold text-sm mb-4">
            <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2.5" d="M17.657 16.657L13.414 20.9a1.998 1.998 0 01-2.827 0l-4.244-4.243a8 8 0 1111.314 0z"></path>
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2.5" d="M15 11a3 3 0 11-6 0 3 3 0 016 0z"></path>
            </svg>
            <span class="uppercase tracking-wider">{{ t('checkout.shippingTitle') }}</span>
          </div>

          <div class="grid grid-cols-1 md:grid-cols-2 gap-4 text-xs">
            <div>
              <label class="block text-gs-text font-bold mb-1">{{ t('checkout.recipientName') }}</label>
              <input
                v-model="customerName"
                type="text"
                maxlength="100"
                :placeholder="t('checkout.recipientNamePlaceholder')"
                class="w-full px-3.5 py-2 border border-gs-border rounded bg-gs-surface-raised focus:outline-none focus:border-gs-accent"
              />
            </div>
            <div>
              <label class="block text-gs-text font-bold mb-1">{{ t('checkout.phone') }}</label>
              <input
                v-model="customerPhone"
                type="tel"
                inputmode="numeric"
                maxlength="13"
                :placeholder="t('checkout.phonePlaceholder')"
                class="w-full px-3.5 py-2 border border-gs-border rounded bg-gs-surface-raised focus:outline-none focus:border-gs-accent"
                @input="customerPhone = customerPhone.replace(/[^0-9]/g, '').slice(0, 13)"
              />
            </div>
            <div class="md:col-span-2">
              <label class="block text-gs-text font-bold mb-1">{{ t('checkout.address') }}</label>
              <textarea
                v-model="shippingAddress"
                rows="2"
                maxlength="1000"
                :placeholder="t('checkout.addressPlaceholder')"
                class="w-full px-3.5 py-2 border border-gs-border rounded bg-gs-surface-raised focus:outline-none focus:border-gs-accent"
              ></textarea>
            </div>
            <div class="md:col-span-2">
              <label class="block text-gs-text font-bold mb-1">{{ t('checkout.notes') }}</label>
              <input
                v-model="notes"
                type="text"
                :placeholder="t('checkout.notesPlaceholder')"
                class="w-full px-3.5 py-2 border border-gs-border rounded bg-gs-surface-raised focus:outline-none focus:border-gs-accent"
              />
            </div>
          </div>
        </div>
      </div>

      <!-- 2. Products Ordered Summary -->
      <div class="bg-gs-surface-raised rounded-none shadow-gs-card border border-gs-border p-6">
        <h2 class="font-extrabold text-gs-text text-sm mb-4 uppercase tracking-wider">{{ t('checkout.reviewItems') }}</h2>

        <div class="divide-y divide-gs-border text-xs">
          <div
            v-for="item in cartStore.items"
            :key="item.id"
            class="py-3 flex items-center justify-between gap-4"
          >
            <div class="flex items-center gap-3">
              <div class="w-14 h-14 rounded border border-gs-border bg-gs-surface-raised p-1 flex-shrink-0 flex items-center justify-center">
                <img
                  :src="item.product.image_url"
                  :alt="item.product.name"
                  class="w-full h-full object-contain"
                  @error="(e: any) => e.target.src = 'https://images.unsplash.com/photo-1507473885765-e6ed057f782c?w=600&auto=format&fit=crop&q=80'"
                />
              </div>
              <div>
                <p class="font-bold text-gs-text text-sm">{{ item.product.name }}</p>
                <p class="text-gs-text-muted text-[11px]">{{ t('checkout.qty') }} {{ item.quantity }} x {{ formatRupiah(item.product.discount_price > 0 ? item.product.discount_price : item.product.price) }}</p>
              </div>
            </div>

            <div class="font-extrabold text-gs-text text-sm">
              {{ formatRupiah((item.product.discount_price > 0 ? item.product.discount_price : item.product.price) * item.quantity) }}
            </div>
          </div>
        </div>
      </div>

      <!-- 3. Shipping Courier & Payment Methods -->
      <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
        <!-- Courier -->
        <div class="bg-gs-surface-raised rounded-none shadow-gs-card border border-gs-border p-6">
          <h3 class="font-extrabold text-gs-text text-xs uppercase tracking-wider mb-4">{{ t('checkout.chooseCourier') }}</h3>
          <div class="space-y-3 text-xs">
            <label
              v-for="c in courierOptions"
              :key="c.id"
              class="flex items-center justify-between p-3 border rounded-none cursor-pointer hover:bg-gs-background/40 transition"
              :class="selectedCourier === c.name ? 'border-gs-accent bg-gs-surface/30' : 'border-gs-border'"
            >
              <div class="flex items-center gap-3">
                <input
                  type="radio"
                  v-model="selectedCourier"
                  :value="c.name"
                  class="text-gs-accent focus:ring-gs-accent"
                />
                <div>
                  <span class="font-bold text-gs-text block">{{ c.label }}</span>
                  <span class="text-gs-text-muted text-[11px]">{{ t('checkout.estDelivery') }} {{ c.eta }}</span>
                </div>
              </div>
              <span class="font-bold text-gs-accent">{{ formatRupiah(c.cost) }}</span>
            </label>
          </div>
        </div>

        <!-- Payment Method -->
        <div class="bg-gs-surface-raised rounded-none shadow-gs-card border border-gs-border p-6">
          <h3 class="font-extrabold text-gs-text text-xs uppercase tracking-wider mb-4">{{ t('checkout.choosePayment') }}</h3>
          <div class="space-y-3 text-xs">
            <label
              v-for="p in paymentMethods"
              :key="p.id"
              class="flex items-start gap-3 p-3 border rounded-none cursor-pointer hover:bg-gs-background/40 transition"
              :class="selectedPayment === p.name ? 'border-gs-accent bg-gs-surface/30' : 'border-gs-border'"
            >
              <input
                type="radio"
                v-model="selectedPayment"
                :value="p.name"
                class="mt-1 text-gs-accent focus:ring-gs-accent"
              />
              <div>
                <span class="font-bold text-gs-text block">{{ p.label }}</span>
                <span class="text-gs-text-muted text-[11px]">{{ p.desc }}</span>
              </div>
            </label>
          </div>
        </div>
      </div>

      <!-- 4. Summary & Submit Order -->
      <div class="bg-gs-surface-raised rounded-none shadow-gs-card border border-gs-border p-6">
        <div class="flex flex-col items-end space-y-2 text-xs text-gs-text-muted border-b border-gs-border pb-4">
          <div class="flex justify-between w-80">
            <span>{{ t('checkout.itemsSubtotal') }}</span>
            <span class="font-bold text-gs-text">{{ formatRupiah(cartStore.totalAmount) }}</span>
          </div>
          <div class="flex justify-between w-80">
            <span>{{ t('checkout.shippingCost') }}</span>
            <span class="font-bold text-gs-text">{{ formatRupiah(shippingCost) }}</span>
          </div>
          <div class="flex justify-between w-80">
            <span>{{ t('checkout.serviceFee') }}</span>
            <span class="font-bold text-gs-text">{{ formatRupiah(1000) }}</span>
          </div>
          <div class="flex justify-between w-80 pt-2 text-base text-gs-text font-bold border-t border-gs-border">
            <span>{{ t('orders.totalPayment') }}</span>
            <span class="text-2xl font-black text-gs-accent">{{ formatRupiah(grandTotal) }}</span>
          </div>
        </div>

        <div class="flex flex-col sm:flex-row items-center justify-between pt-5 gap-4">
          <p class="text-[11px] text-gs-text-muted">
            {{ t('checkout.agreement') }}
          </p>

          <ComicButton variant="primary" @click="submitOrder" :disabled="processingOrder">
            <span v-if="processingOrder">{{ t('checkout.processing') }}</span>
            <span v-else>{{ t('checkout.placeOrder') }}</span>
            <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2.5" d="M14 5l7 7m0 0l-7 7m7-7H3"></path>
            </svg>
          </ComicButton>
        </div>
      </div>
    </main>

    <TheFooter />
  </div>
</template>

<script setup lang="ts">
import { useAuthStore } from '~/stores/auth'
import { useCartStore } from '~/stores/cart'
import { useFormat } from '~/composables/useFormat'
import { useApi } from '~/composables/useApi'
import { useToast } from '~/composables/useToast'
import ComicButton from '~/components/comic/ComicButton.vue'

const authStore = useAuthStore()
const cartStore = useCartStore()
const { apiFetch } = useApi()
const { formatRupiah } = useFormat()
const { showToast } = useToast()
const { t } = useLanguage()

const customerName = ref('')
const customerPhone = ref('')
const shippingAddress = ref('')
const notes = ref('')
const processingOrder = ref(false)

const courierOptions = computed(() => [
  { id: 1, name: 'Express Courier (J&T Express)', label: t('checkout.courierExpressLabel'), cost: 15000, eta: t('checkout.courierExpressEta') },
  { id: 2, name: 'Standard Saver (SiCepat Halo)', label: t('checkout.courierStandardLabel'), cost: 10000, eta: t('checkout.courierStandardEta') },
  { id: 3, name: 'Cargo & Heavy Freight (JNE Trucking)', label: t('checkout.courierCargoLabel'), cost: 25000, eta: t('checkout.courierCargoEta') }
])
const selectedCourier = ref(courierOptions.value[0].name)

const paymentMethods = computed(() => [
  { id: 1, name: 'Bank Transfer / Virtual Account (BCA)', label: t('checkout.paymentBankLabel'), desc: t('checkout.paymentBankDesc') },
  { id: 2, name: 'Credit / Debit Card (VISA / MasterCard)', label: t('checkout.paymentCardLabel'), desc: t('checkout.paymentCardDesc') },
  { id: 3, name: 'E-Wallet / QRIS Instant Pay', label: t('checkout.paymentEwalletLabel'), desc: t('checkout.paymentEwalletDesc') },
  { id: 4, name: 'Cash on Delivery (COD)', label: t('checkout.paymentCodLabel'), desc: t('checkout.paymentCodDesc') }
])
const selectedPayment = ref(paymentMethods.value[0].name)

const shippingCost = computed(() => {
  const selected = courierOptions.value.find(c => c.name === selectedCourier.value)
  return selected ? selected.cost : 15000
})

const grandTotal = computed(() => {
  return cartStore.totalAmount + shippingCost.value + 1000
})

watch(() => authStore.user, (u) => {
  if (u) {
    if (!customerName.value) customerName.value = u.name || ''
    if (!customerPhone.value) customerPhone.value = u.phone || ''
    if (!shippingAddress.value) shippingAddress.value = u.address || ''
  }
}, { immediate: true })

onMounted(async () => {
  if (!authStore.isAuthenticated) {
    showToast(t('checkout.signInRequired'), 'warning', t('checkout.authRequiredTitle'))
    navigateTo('/login')
    return
  }

  await cartStore.fetchCart()

  if (cartStore.items.length === 0) {
    showToast(t('checkout.cartEmpty'), 'warning', t('checkout.cartEmptyTitle'))
    navigateTo('/cart')
    return
  }

  if (authStore.user) {
    customerName.value = authStore.user.name || ''
    customerPhone.value = authStore.user.phone || ''
    shippingAddress.value = authStore.user.address || ''
  }
})

const submitOrder = async () => {
  const name = customerName.value.trim()
  const phone = customerPhone.value.trim()
  const address = shippingAddress.value.trim()

  if (!name) {
    showToast(t('checkout.nameRequired'), 'warning', t('checkout.requiredTitle'))
    return
  }
  if (name.length > 100) {
    showToast(t('validation.nameTooLong'), 'warning', t('checkout.requiredTitle'))
    return
  }
  if (!phone) {
    showToast(t('checkout.phoneRequired'), 'warning', t('checkout.requiredTitle'))
    return
  }
  if (!/^\d{12,13}$/.test(phone)) {
    showToast(t('validation.phone'), 'warning', t('checkout.requiredTitle'))
    return
  }
  if (!address) {
    showToast(t('checkout.addressRequired'), 'warning', t('checkout.requiredTitle'))
    return
  }
  if (address.length > 1000) {
    showToast(t('validation.addressTooLong'), 'warning', t('checkout.requiredTitle'))
    return
  }

  processingOrder.value = true
  try {
    const payload = {
      customer_name: name,
      customer_phone: phone,
      shipping_address: address,
      shipping_method: selectedCourier.value,
      payment_method: selectedPayment.value,
      notes: notes.value.trim()
    }

    const res: any = await apiFetch('/checkout', {
      method: 'POST',
      body: payload
    })

    if (res && res.data) {
      const invoiceNum = res.data.invoice_number || res.data.invoice_code || `INV-${res.data.id}`
      showToast(t('checkout.orderSuccess').replace('{invoice}', invoiceNum), 'success', t('checkout.orderSuccessTitle'), 6000)
      await cartStore.fetchCart()
      navigateTo('/orders')
    } else {
      showToast(res?.message || t('checkout.orderFailed'), 'error', t('checkout.errorTitle'))
    }
  } catch (err: any) {
    console.error('Error creating order', err)
    const errorMsg = err.data?.error || err.data?.message || t('checkout.serverError')
    showToast(errorMsg, 'error', t('checkout.failedTitle'))
  } finally {
    processingOrder.value = false
  }
}
</script>

