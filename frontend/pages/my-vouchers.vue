<template>
  <div class="my-vouchers-page">
    <TheHeader />

    <main class="my-vouchers-main">
      <section class="mv-hero">
        <span class="mv-eyebrow">{{ t('myVouchers.eyebrow') }}</span>
        <h1>{{ t('myVouchers.title') }}</h1>
        <p>{{ t('myVouchers.subtitle') }}</p>
        <div class="hero-actions">
          <ComicButton variant="primary" size="sm" to="/redeem-code">{{ t('myVouchers.redeemCode') }}</ComicButton>
          <ComicButton variant="cream" size="sm" to="/rewards">{{ t('myVouchers.goRewards') }}</ComicButton>
          <ComicButton variant="cream" size="sm" to="/game-checkout">{{ t('myVouchers.goCheckout') }}</ComicButton>
          <ComicButton variant="ghost" size="sm" to="/">{{ t('myVouchers.back') }}</ComicButton>
        </div>
      </section>

      <section v-if="!authStore.isAuthenticated" class="mv-state-card">
        <ComicBadge variant="primary">{{ t('myVouchers.eyebrow') }}</ComicBadge>
        <h2>{{ t('myVouchers.signInTitle') }}</h2>
        <p>{{ t('myVouchers.signInHint') }}</p>
        <ComicButton variant="primary" to="/login">{{ t('myVouchers.signInButton') }}</ComicButton>
      </section>

      <template v-else>
        <div v-if="loading" class="mv-state-card" role="status">
          <p>{{ t('myVouchers.loading') }}</p>
        </div>

        <div v-else-if="failed" class="mv-state-card mv-state-card--error" role="alert">
          <p>{{ errorMessage || t('myVouchers.loadFailed') }}</p>
          <div class="hero-actions center">
            <ComicButton variant="primary" @click="fetchVouchers">{{ t('myVouchers.retry') }}</ComicButton>
          </div>
        </div>

        <div v-else-if="!vouchers.length" class="mv-state-card">
          <ComicBadge variant="black">{{ t('myVouchers.title') }}</ComicBadge>
          <h2>{{ t('myVouchers.emptyTitle') }}</h2>
          <p>{{ t('myVouchers.emptyHint') }}</p>
          <div class="hero-actions center">
            <ComicButton variant="primary" to="/redeem-code">{{ t('myVouchers.redeemCode') }}</ComicButton>
            <ComicButton variant="cream" to="/rewards">{{ t('myVouchers.goRewards') }}</ComicButton>
          </div>
        </div>

        <template v-else>
          <div class="mv-toolbar">
            <p class="mv-note">{{ t('myVouchers.termsNote') }}</p>
            <ComicButton variant="cream" size="sm" :disabled="loading" @click="fetchVouchers">
              ↻ {{ t('myVouchers.refresh') }}
            </ComicButton>
          </div>

          <div class="mv-grid">
            <HalftoneCard
              v-for="voucher in vouchers"
              :key="voucher.id"
              class="mv-card"
              :class="[`mv-card--${voucher.status}`, { 'mv-card--disabled': !isUsable(voucher) }]"
            >
              <div class="mv-card-body">
                <div class="mv-card-top">
                  <div class="mv-code-block">
                    <span class="mv-code-label">{{ t('myVouchers.status') }} · {{ statusLabel(voucher.status) }}</span>
                    <h2 class="mv-code">{{ voucher.code }}</h2>
                  </div>
                  <div class="mv-badges">
                    <ComicBadge :variant="statusBadgeVariant(voucher.status)">{{ statusLabel(voucher.status) }}</ComicBadge>
                    <ComicBadge variant="cream">{{ sourceLabel(voucher.source) }}</ComicBadge>
                  </div>
                </div>

                <div class="mv-discount">
                  <span>{{ t('myVouchers.discount') }}</span>
                  <strong>{{ discountLabel(voucher) }}</strong>
                </div>

                <dl class="mv-details">
                  <div>
                    <dt>{{ t('myVouchers.minSpend') }}</dt>
                    <dd>{{ voucher.minimum_spend > 0 ? formatRupiah(voucher.minimum_spend) : t('myVouchers.noMinimum') }}</dd>
                  </div>
                  <div>
                    <dt>{{ t('myVouchers.maxDiscount') }}</dt>
                    <dd>{{ maxDiscountLabel(voucher) }}</dd>
                  </div>
                  <div>
                    <dt>{{ t('myVouchers.validFrom') }}</dt>
                    <dd>{{ voucher.starts_at ? formatDate(voucher.starts_at) : t('myVouchers.noStartLimit') }}</dd>
                  </div>
                  <div>
                    <dt>{{ t('myVouchers.validUntil') }}</dt>
                    <dd>{{ voucher.ends_at ? formatDate(voucher.ends_at) : t('myVouchers.noExpiry') }}</dd>
                  </div>
                  <div>
                    <dt>{{ t('myVouchers.scope') }}</dt>
                    <dd>{{ scopeLabel(voucher) }}</dd>
                  </div>
                  <div>
                    <dt>{{ t('myVouchers.source') }}</dt>
                    <dd>{{ sourceLabel(voucher.source) }}</dd>
                  </div>
                </dl>

                <div class="mv-requirements">
                  <h3>{{ t('myVouchers.requirements') }}</h3>
                  <ul>
                    <li>{{ scopeRequirement(voucher) }}</li>
                    <li>{{ minSpendRequirement(voucher) }}</li>
                    <li>
                      {{ t('myVouchers.quota') }}: {{ voucher.used_count ?? 0 }}/{{ (voucher.usage_quota ?? 0) > 0 ? voucher.usage_quota : t('myVouchers.quotaUnlimited') }}
                    </li>
                  </ul>
                </div>

                <p v-if="!isUsable(voucher) && voucher.unavailable_reason" class="mv-unavailable" role="status">
                  {{ voucher.unavailable_reason }}
                </p>
              </div>
              <template #footer>
                <span class="mv-status-text">{{ statusLabel(voucher.status) }}</span>
                <ComicButton
                  v-if="isUsable(voucher)"
                  variant="primary"
                  size="sm"
                  to="/game-checkout"
                >{{ t('myVouchers.goCheckout') }}</ComicButton>
                <ComicButton v-else variant="cream" size="sm" to="/redeem-code">
                  {{ t('myVouchers.redeemCode') }}
                </ComicButton>
              </template>
            </HalftoneCard>
          </div>
        </template>
      </template>
    </main>

    <TheFooter />
  </div>
</template>

<script setup lang="ts">
import { useAuthStore } from '~/stores/auth'
import { useApi } from '~/composables/useApi'
import { useFormat } from '~/composables/useFormat'
import ComicButton from '~/components/comic/ComicButton.vue'
import ComicBadge from '~/components/comic/ComicBadge.vue'
import HalftoneCard from '~/components/comic/HalftoneCard.vue'

interface MyVoucherGame {
  id: number
  name: string
}

interface MyVoucherCategory {
  id: number
  name: string
}

interface MyVoucher {
  id: number
  code: string
  discount_type: string
  discount_value: number
  max_discount_amount: number
  minimum_spend: number
  starts_at?: string | null
  ends_at?: string | null
  is_active: boolean
  scope: string
  usage_quota: number
  used_count: number
  per_user_limit: number
  games?: MyVoucherGame[]
  categories?: MyVoucherCategory[]
  source: string
  status: string
  is_usable: boolean
  unavailable_reason?: string
  claimed_at?: string | null
}

const authStore = useAuthStore()
const { apiFetch } = useApi()
const { formatRupiah, formatDate } = useFormat()
const { t } = useLanguage()

const vouchers = ref<MyVoucher[]>([])
const loading = ref(false)
const failed = ref(false)
const errorMessage = ref('')

function isUsable(voucher: MyVoucher) {
  return voucher.is_usable === true && voucher.status === 'available'
}

function statusLabel(status: string) {
  const key = `myVouchers.status.${status}`
  const translated = t(key as any)
  return translated && translated !== key ? translated : status
}

function statusBadgeVariant(status: string): 'primary' | 'cream' | 'black' | 'ghost' {
  switch (status) {
    case 'available': return 'primary'
    case 'reserved': return 'cream'
    case 'used':
    case 'expired': return 'black'
    default: return 'ghost'
  }
}

function sourceLabel(source: string) {
  const key = `myVouchers.source.${source}`
  const translated = t(key as any)
  return translated && translated !== key ? translated : source
}

function discountLabel(voucher: MyVoucher) {
  if (voucher.discount_type === 'percentage') return `${voucher.discount_value}%`
  return formatRupiah(voucher.discount_value)
}

function maxDiscountLabel(voucher: MyVoucher) {
  return voucher.max_discount_amount > 0 ? formatRupiah(voucher.max_discount_amount) : t('myVouchers.noMaxDiscount')
}

function scopeLabel(voucher: MyVoucher) {
  switch (voucher.scope) {
    case 'games': {
      const names = (voucher.games || []).map(game => game.name).filter(Boolean)
      return names.length ? `${t('myVouchers.gamesPrefix')} ${names.join(', ')}` : t('myVouchers.scopeGames')
    }
    case 'categories': {
      const names = (voucher.categories || []).map(category => category.name).filter(Boolean)
      return names.length ? `${t('myVouchers.categoriesPrefix')} ${names.join(', ')}` : t('myVouchers.scopeCategories')
    }
    default:
      return t('myVouchers.scopeAll')
  }
}

function scopeRequirement(voucher: MyVoucher) {
  if (voucher.scope === 'games' || voucher.scope === 'categories') return scopeLabel(voucher)
  return t('myVouchers.scopeAll')
}

function minSpendRequirement(voucher: MyVoucher) {
  if (voucher.minimum_spend > 0) {
    return `${t('myVouchers.minSpend')}: ${formatRupiah(voucher.minimum_spend)}`
  }
  return `${t('myVouchers.minSpend')}: ${t('myVouchers.noMinimum')}`
}

async function fetchVouchers() {
  if (!authStore.isAuthenticated) return
  loading.value = true
  failed.value = false
  errorMessage.value = ''
  try {
    const response = await apiFetch<{ data?: MyVoucher[] }>('/vouchers/my')
    vouchers.value = Array.isArray(response?.data) ? response.data : []
  } catch (error: any) {
    const status = error?.statusCode || error?.response?.status
    if (status === 401) {
      navigateTo('/login')
      return
    }
    failed.value = true
    errorMessage.value = error?.data?.message || error?.data?.error || t('myVouchers.loadFailed')
  } finally {
    loading.value = false
  }
}

onMounted(async () => {
  if (authStore.isAuthenticated) await fetchVouchers()
})
</script>

<style scoped>
.my-vouchers-page {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
  background: var(--gs-color-background);
  color: var(--gs-color-text);
}

.my-vouchers-main {
  flex: 1;
  width: min(1120px, calc(100% - 40px));
  margin: 0 auto;
  padding: 36px 0 70px;
}

.mv-hero {
  padding: 30px 32px;
  margin-bottom: 26px;
  background: var(--gs-color-surface-raised);
  border: 1.5px solid var(--gs-color-border);
  border-bottom: 4px solid var(--gs-color-secondary);
  box-shadow: 0 5px 0 var(--gs-color-accent);
  border-radius: var(--gs-radius-card);
}

.mv-eyebrow {
  color: var(--gs-color-accent);
  font-size: 10px;
  font-weight: 800;
  letter-spacing: 1.7px;
  text-transform: uppercase;
}

.mv-hero h1 {
  margin: 6px 0 10px;
  font-family: var(--gs-font-display);
  font-size: 34px;
  font-weight: normal;
}

.mv-hero p {
  margin: 0 0 18px;
  max-width: 640px;
  color: var(--gs-color-text-muted);
  font-size: 13px;
  line-height: 1.6;
}

.hero-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  align-items: center;
}

.hero-actions.center {
  justify-content: center;
}

.mv-state-card {
  padding: 42px 28px;
  text-align: center;
  background: var(--gs-color-surface-raised);
  border: 1.5px solid var(--gs-color-border);
  border-radius: var(--gs-radius-card);
  box-shadow: 6px 6px 0 rgba(42, 43, 46, 0.18);
}

.mv-state-card h2 {
  margin: 14px 0 8px;
  font-family: var(--gs-font-heading);
}

.mv-state-card p {
  margin: 0 auto 18px;
  max-width: 500px;
  color: var(--gs-color-text-muted);
  font-size: 13px;
  line-height: 1.6;
}

.mv-state-card--error p {
  color: var(--gs-color-danger);
  font-weight: 700;
}

.mv-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 14px;
  flex-wrap: wrap;
  margin-bottom: 16px;
}

.mv-note {
  margin: 0;
  color: var(--gs-color-text-muted);
  font-size: 11px;
}

.mv-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(310px, 1fr));
  gap: 22px;
}

.mv-card {
  background: var(--gs-color-surface-raised);
}

.mv-card--disabled {
  opacity: 0.78;
}

.mv-card-body {
  padding: 20px 20px 12px;
}

.mv-card-top {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
}

.mv-code-label {
  color: var(--gs-color-text-muted);
  font-size: 9px;
  font-weight: 800;
  letter-spacing: 0.1em;
  text-transform: uppercase;
}

.mv-code {
  margin: 4px 0 0;
  font-family: var(--gs-font-display);
  font-size: 24px;
  letter-spacing: 0.06em;
  overflow-wrap: anywhere;
}

.mv-badges {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.mv-discount {
  display: flex;
  flex-direction: column;
  gap: 2px;
  margin: 14px 0;
  padding: 10px 12px;
  background: var(--gs-color-surface);
  border: 1.5px dashed var(--gs-color-accent);
  border-radius: var(--gs-radius-btn);
}

.mv-discount span {
  color: var(--gs-color-text-muted);
  font-size: 9px;
  font-weight: 800;
  letter-spacing: 0.08em;
  text-transform: uppercase;
}

.mv-discount strong {
  color: var(--gs-color-accent);
  font-size: 20px;
}

.mv-details {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px 14px;
  margin: 0;
}

.mv-details dt {
  color: var(--gs-color-text-muted);
  font-size: 9px;
  font-weight: 800;
  letter-spacing: 0.07em;
  text-transform: uppercase;
}

.mv-details dd {
  margin: 3px 0 0;
  color: var(--gs-color-text);
  font-size: 12px;
  font-weight: 700;
  overflow-wrap: anywhere;
}

.mv-requirements {
  margin-top: 14px;
  padding-top: 12px;
  border-top: 1px solid var(--gs-color-border);
}

.mv-requirements h3 {
  margin: 0 0 6px;
  font-family: var(--gs-font-heading);
  font-size: 11px;
  letter-spacing: 0.06em;
  text-transform: uppercase;
}

.mv-requirements ul {
  margin: 0;
  padding-left: 16px;
  display: flex;
  flex-direction: column;
  gap: 4px;
  color: var(--gs-color-text-muted);
  font-size: 11px;
  line-height: 1.5;
}

.mv-unavailable {
  margin: 12px 0 0;
  padding: 8px 10px;
  background: color-mix(in srgb, var(--gs-color-danger) 10%, var(--gs-color-surface-raised));
  border: 1px solid var(--gs-color-danger);
  border-radius: var(--gs-radius-btn);
  color: var(--gs-color-danger);
  font-size: 11px;
  font-weight: 700;
}

.mv-status-text {
  color: var(--gs-color-text-muted);
  font-size: 10px;
  font-weight: 800;
  letter-spacing: 0.08em;
  text-transform: uppercase;
}

@media (max-width: 640px) {
  .my-vouchers-main {
    width: calc(100% - 28px);
    padding: 22px 0 48px;
  }

  .mv-hero {
    padding: 22px 20px;
  }

  .mv-hero h1 {
    font-size: 28px;
  }

  .mv-grid {
    grid-template-columns: 1fr;
  }
}
</style>
