<template>
  <div class="redeem-page">
    <TheHeader />

    <main class="redeem-main">
      <section class="redeem-hero">
        <span class="redeem-eyebrow">{{ t('redeemCode.eyebrow') }}</span>
        <h1>{{ t('redeemCode.title') }}</h1>
        <p>{{ t('redeemCode.subtitle') }}</p>
        <div class="hero-actions">
          <ComicButton variant="cream" size="sm" to="/my-vouchers">{{ t('redeemCode.viewMyVouchers') }}</ComicButton>
          <ComicButton variant="ghost" size="sm" to="/rewards">{{ t('myVouchers.goRewards') }}</ComicButton>
        </div>
      </section>

      <section v-if="!authStore.isAuthenticated" class="redeem-state-card">
        <ComicBadge variant="primary">{{ t('redeemCode.eyebrow') }}</ComicBadge>
        <h2>{{ t('redeemCode.signInTitle') }}</h2>
        <p>{{ t('redeemCode.signInHint') }}</p>
        <ComicButton variant="primary" to="/login">{{ t('redeemCode.signInButton') }}</ComicButton>
      </section>

      <div v-else class="redeem-layout">
        <HalftoneCard class="redeem-card">
          <div class="redeem-card-body">
            <template v-if="redeemedVoucher">
              <ComicBadge variant="primary">{{ t('redeemCode.successTitle') }}</ComicBadge>
              <h2>{{ t('redeemCode.successTitle') }}</h2>
              <p class="redeem-success-text">{{ t('redeemCode.successMessage') }}</p>
              <div class="redeemed-code-box">
                <span>{{ t('redeemCode.claimedCode') }}</span>
                <strong>{{ redeemedVoucher.code }}</strong>
              </div>
              <div class="form-actions">
                <ComicButton variant="primary" to="/my-vouchers">{{ t('redeemCode.viewMyVouchers') }}</ComicButton>
                <ComicButton variant="cream" @click="redeemAnother">{{ t('redeemCode.redeemAnother') }}</ComicButton>
              </div>
            </template>

            <template v-else>
              <div class="card-heading">
                <ComicBadge variant="black">{{ t('redeemCode.eyebrow') }}</ComicBadge>
                <h2>{{ t('redeemCode.cardTitle') }}</h2>
                <p>{{ t('redeemCode.cardHint') }}</p>
              </div>

              <div v-if="errorMessage" class="redeem-error" role="alert">
                {{ errorMessage }}
              </div>

              <form class="redeem-form" novalidate @submit.prevent="redeemCode">
                <div class="field">
                  <label for="redeem-code-input">{{ t('redeemCode.codeLabel') }}</label>
                  <input
                    id="redeem-code-input"
                    v-model="codeInput"
                    type="text"
                    autocomplete="off"
                    spellcheck="false"
                    maxlength="50"
                    :placeholder="t('redeemCode.codePlaceholder')"
                    :disabled="redeeming"
                    :aria-invalid="Boolean(fieldError)"
                  />
                  <p v-if="fieldError" class="field-error" role="alert">{{ fieldError }}</p>
                </div>

                <div class="form-actions">
                  <ComicButton
                    variant="primary"
                    type="submit"
                    size="lg"
                    :disabled="redeeming || !codeInput.trim()"
                  >
                    {{ redeeming ? t('redeemCode.redeeming') : t('redeemCode.redeem') }}
                  </ComicButton>
                  <ComicButton variant="cream" to="/my-vouchers">{{ t('redeemCode.viewMyVouchers') }}</ComicButton>
                </div>
              </form>
            </template>
          </div>
        </HalftoneCard>

        <aside class="redeem-tips">
          <h3>{{ t('redeemCode.tipsTitle') }}</h3>
          <ul>
            <li>{{ t('redeemCode.tip1') }}</li>
            <li>{{ t('redeemCode.tip2') }}</li>
            <li>{{ t('redeemCode.tip3') }}</li>
          </ul>
          <NuxtLink to="/my-vouchers" class="tips-link">{{ t('redeemCode.viewMyVouchers') }} →</NuxtLink>
        </aside>
      </div>
    </main>

    <TheFooter />
  </div>
</template>

<script setup lang="ts">
import { useAuthStore } from '~/stores/auth'
import { useApi } from '~/composables/useApi'
import ComicButton from '~/components/comic/ComicButton.vue'
import ComicBadge from '~/components/comic/ComicBadge.vue'
import HalftoneCard from '~/components/comic/HalftoneCard.vue'

interface RedeemedVoucher {
  id: number
  code: string
  discount_type?: string
  discount_value?: number
}

interface RedeemResponse {
  message?: string
  data?: RedeemedVoucher
}

const authStore = useAuthStore()
const { post } = useApi()
const { t } = useLanguage()
const toast = useToast()

const codeInput = ref('')
const redeeming = ref(false)
const errorMessage = ref('')
const fieldError = ref('')
const redeemedVoucher = ref<RedeemedVoucher | null>(null)

async function redeemCode() {
  if (redeeming.value) return
  errorMessage.value = ''
  fieldError.value = ''

  const code = codeInput.value.trim().toUpperCase()
  if (!code) {
    fieldError.value = t('redeemCode.codeRequired')
    return
  }

  redeeming.value = true
  try {
    const response = await post<RedeemResponse>('/vouchers/redeem', { code })
    const voucher = response?.data
    if (!voucher?.code) throw new Error(t('redeemCode.failed'))
    redeemedVoucher.value = voucher
    codeInput.value = ''
    toast.success(response?.message || t('redeemCode.successMessage'))
  } catch (error: any) {
    const status = error?.statusCode || error?.response?.status
    if (status === 401) {
      toast.error(t('redeemCode.signInHint'))
      navigateTo('/login')
      return
    }
    errorMessage.value = error?.data?.message || error?.data?.error || error?.message || t('redeemCode.failed')
    toast.error(errorMessage.value)
  } finally {
    redeeming.value = false
  }
}

function redeemAnother() {
  redeemedVoucher.value = null
  errorMessage.value = ''
  fieldError.value = ''
  codeInput.value = ''
}
</script>

<style scoped>
.redeem-page {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
  background: var(--gs-color-background);
  color: var(--gs-color-text);
}

.redeem-main {
  flex: 1;
  width: min(1000px, calc(100% - 40px));
  margin: 0 auto;
  padding: 36px 0 70px;
}

.redeem-hero {
  padding: 30px 32px;
  margin-bottom: 26px;
  background: var(--gs-color-surface-raised);
  border: 1.5px solid var(--gs-color-border);
  border-bottom: 4px solid var(--gs-color-secondary);
  box-shadow: 0 5px 0 var(--gs-color-accent);
  border-radius: var(--gs-radius-card);
}

.redeem-eyebrow {
  color: var(--gs-color-accent);
  font-size: 10px;
  font-weight: 800;
  letter-spacing: 1.7px;
  text-transform: uppercase;
}

.redeem-hero h1 {
  margin: 6px 0 10px;
  font-family: var(--gs-font-display);
  font-size: 34px;
  font-weight: normal;
}

.redeem-hero p {
  margin: 0 0 18px;
  max-width: 620px;
  color: var(--gs-color-text-muted);
  font-size: 13px;
  line-height: 1.6;
}

.hero-actions,
.form-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  align-items: center;
}

.redeem-state-card {
  padding: 42px 28px;
  text-align: center;
  background: var(--gs-color-surface-raised);
  border: 1.5px solid var(--gs-color-border);
  border-radius: var(--gs-radius-card);
  box-shadow: 6px 6px 0 rgba(42, 43, 46, 0.18);
}

.redeem-state-card h2 {
  margin: 14px 0 8px;
  font-family: var(--gs-font-heading);
}

.redeem-state-card p {
  margin: 0 auto 20px;
  max-width: 460px;
  color: var(--gs-color-text-muted);
  font-size: 13px;
}

.redeem-layout {
  display: grid;
  grid-template-columns: minmax(0, 1.4fr) minmax(0, 0.8fr);
  gap: 22px;
  align-items: start;
}

.redeem-card {
  background: var(--gs-color-surface-raised);
}

.redeem-card-body {
  padding: 26px 28px 28px;
}

.card-heading h2,
.redeem-card-body h2 {
  margin: 10px 0 6px;
  font-family: var(--gs-font-heading);
  font-size: 22px;
}

.card-heading p,
.redeem-success-text {
  margin: 0;
  color: var(--gs-color-text-muted);
  font-size: 12px;
  line-height: 1.6;
}

.redeem-form {
  margin-top: 20px;
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.field {
  display: flex;
  flex-direction: column;
  gap: 7px;
}

.field label {
  color: var(--gs-color-text);
  font-family: var(--gs-font-heading);
  font-size: 12px;
  font-weight: 800;
  letter-spacing: 0.06em;
  text-transform: uppercase;
}

.field input {
  width: 100%;
  padding: 13px 14px;
  background: var(--gs-color-surface);
  color: var(--gs-color-text);
  border: 1.5px solid var(--gs-color-border);
  border-radius: var(--gs-radius-btn);
  font-size: 15px;
  font-weight: 800;
  letter-spacing: 0.08em;
  text-transform: uppercase;
  outline: none;
}

.field input:focus-visible {
  outline: 3px solid var(--gs-color-focus);
  outline-offset: 2px;
}

.field input[aria-invalid='true'] {
  border-color: var(--gs-color-danger);
}

.field-error {
  margin: 0;
  color: var(--gs-color-danger);
  font-size: 11px;
  font-weight: 700;
}

.redeem-error {
  margin-top: 16px;
  padding: 12px 14px;
  background: color-mix(in srgb, var(--gs-color-danger) 12%, var(--gs-color-surface-raised));
  border: 1.5px solid var(--gs-color-danger);
  border-radius: var(--gs-radius-btn);
  color: var(--gs-color-danger);
  font-size: 12px;
  font-weight: 700;
}

.redeemed-code-box {
  display: flex;
  flex-direction: column;
  gap: 4px;
  margin: 18px 0;
  padding: 14px 16px;
  background: var(--gs-color-surface);
  border: 1.5px dashed var(--gs-color-accent);
  border-radius: var(--gs-radius-btn);
}

.redeemed-code-box span {
  color: var(--gs-color-text-muted);
  font-size: 10px;
  font-weight: 800;
  letter-spacing: 0.08em;
  text-transform: uppercase;
}

.redeemed-code-box strong {
  color: var(--gs-color-text);
  font-size: 20px;
  letter-spacing: 0.08em;
  overflow-wrap: anywhere;
}

.redeem-tips {
  padding: 22px 22px;
  background: var(--gs-color-surface-raised);
  border: 1.5px solid var(--gs-color-border);
  border-left: 5px solid var(--gs-color-secondary);
  border-radius: var(--gs-radius-card);
}

.redeem-tips h3 {
  margin: 0 0 12px;
  font-family: var(--gs-font-heading);
  font-size: 15px;
}

.redeem-tips ul {
  margin: 0 0 16px;
  padding-left: 18px;
  display: flex;
  flex-direction: column;
  gap: 9px;
  color: var(--gs-color-text-muted);
  font-size: 12px;
  line-height: 1.55;
}

.tips-link {
  color: var(--gs-color-accent);
  font-size: 12px;
  font-weight: 800;
  text-decoration: underline;
  text-underline-offset: 3px;
}

@media (max-width: 780px) {
  .redeem-layout {
    grid-template-columns: 1fr;
  }
}

@media (max-width: 640px) {
  .redeem-main {
    width: calc(100% - 28px);
    padding: 22px 0 48px;
  }

  .redeem-hero {
    padding: 22px 20px;
  }

  .redeem-hero h1 {
    font-size: 28px;
  }

  .redeem-card-body {
    padding: 20px 18px 22px;
  }
}
</style>
