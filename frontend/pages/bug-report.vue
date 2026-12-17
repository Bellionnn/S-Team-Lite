<template>
  <div class="bug-report-page">
    <TheHeader />

    <main class="bug-report-main">
      <section class="bug-hero">
        <span class="bug-eyebrow">{{ t('bugReport.eyebrow') }}</span>
        <h1>{{ t('bugReport.title') }}</h1>
        <p>{{ t('bugReport.subtitle') }}</p>
        <div class="hero-actions">
          <ComicButton variant="cream" size="sm" to="/support">{{ t('bugReport.viewSupport') }}</ComicButton>
          <ComicButton variant="ghost" size="sm" to="/">{{ t('bugReport.backHome') }}</ComicButton>
        </div>
      </section>

      <section v-if="!authStore.isAuthenticated" class="bug-state-card">
        <ComicBadge variant="primary">{{ t('bugReport.eyebrow') }}</ComicBadge>
        <h2>{{ t('bugReport.signInTitle') }}</h2>
        <p>{{ t('bugReport.signInHint') }}</p>
        <ComicButton variant="primary" to="/login">{{ t('bugReport.signInButton') }}</ComicButton>
      </section>

      <HalftoneCard v-else-if="submittedReport" class="bug-success-card">
        <div class="success-body">
          <ComicBadge variant="primary">{{ t('bugReport.successTitle') }}</ComicBadge>
          <h2>{{ t('bugReport.successTitle') }}</h2>
          <p>{{ t('bugReport.successMessage') }}</p>
          <p class="success-id">
            <span>{{ t('bugReport.reportId') }}:</span>
            <strong>#{{ submittedReport.id }}</strong>
          </p>
          <div class="form-actions">
            <ComicButton variant="primary" @click="sendAnother">{{ t('bugReport.sendAnother') }}</ComicButton>
            <ComicButton variant="cream" to="/support">{{ t('bugReport.viewSupport') }}</ComicButton>
          </div>
        </div>
      </HalftoneCard>

      <HalftoneCard v-else class="bug-form-card">
        <form class="bug-form" novalidate @submit.prevent="submitReport">
          <div class="form-heading">
            <ComicBadge variant="black">{{ t('bugReport.eyebrow') }}</ComicBadge>
            <h2>{{ t('bugReport.formTitle') }}</h2>
            <p>{{ t('bugReport.formHint') }}</p>
          </div>

          <div v-if="formError" class="bug-error" role="alert">
            <strong>{{ t('bugReport.errorTitle') }}</strong>
            <span>{{ formError }}</span>
          </div>

          <div class="field">
            <div class="field-label-row">
              <label for="bug-title">{{ t('bugReport.titleLabel') }}</label>
              <span class="char-count" :class="{ 'char-count--over': titleLength > 200 }">
                {{ titleLength }}/200 {{ t('bugReport.characters') }}
              </span>
            </div>
            <input
              id="bug-title"
              v-model="title"
              type="text"
              maxlength="200"
              autocomplete="off"
              :placeholder="t('bugReport.titlePlaceholder')"
              :disabled="submitting"
              :aria-invalid="Boolean(fieldErrors.title)"
            />
            <p v-if="fieldErrors.title" class="field-error" role="alert">{{ fieldErrors.title }}</p>
          </div>

          <div class="field">
            <label for="bug-category">{{ t('bugReport.categoryLabel') }}</label>
            <select
              id="bug-category"
              v-model="category"
              :disabled="submitting"
              :aria-invalid="Boolean(fieldErrors.category)"
            >
              <option value="" disabled>{{ t('bugReport.categoryPlaceholder') }}</option>
              <option v-for="option in categoryOptions" :key="option" :value="option">
                {{ categoryLabel(option) }}
              </option>
            </select>
            <p v-if="fieldErrors.category" class="field-error" role="alert">{{ fieldErrors.category }}</p>
          </div>

          <div class="field">
            <div class="field-label-row">
              <label for="bug-description">{{ t('bugReport.descriptionLabel') }}</label>
              <span class="char-count" :class="{ 'char-count--over': descriptionLength > 5000 }">
                {{ descriptionLength }}/5000 {{ t('bugReport.characters') }}
              </span>
            </div>
            <textarea
              id="bug-description"
              v-model="description"
              rows="10"
              maxlength="5000"
              :placeholder="t('bugReport.descriptionPlaceholder')"
              :disabled="submitting"
              :aria-invalid="Boolean(fieldErrors.description)"
            ></textarea>
            <p class="field-hint">{{ t('bugReport.descriptionNote') }}</p>
            <p v-if="fieldErrors.description" class="field-error" role="alert">{{ fieldErrors.description }}</p>
          </div>

          <div class="form-actions">
            <ComicButton
              variant="primary"
              type="submit"
              size="lg"
              :disabled="submitting || !canSubmit"
            >
              {{ submitting ? t('bugReport.submitting') : t('bugReport.submit') }}
            </ComicButton>
            <ComicButton variant="ghost" to="/support">{{ t('bugReport.viewSupport') }}</ComicButton>
          </div>
        </form>
      </HalftoneCard>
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

interface BugReportResponse {
  message?: string
  data?: {
    id: number
    title: string
    category: string
    status: string
  }
}

const authStore = useAuthStore()
const { post } = useApi()
const { t } = useLanguage()
const toast = useToast()

const categoryOptions = [
  'ui',
  'account',
  'library',
  'transaction',
  'rewards_voucher',
  'game_demo',
  'other'
] as const

const title = ref('')
const category = ref('')
const description = ref('')
const submitting = ref(false)
const formError = ref('')
const fieldErrors = ref<{ title?: string; category?: string; description?: string }>({})
const submittedReport = ref<{ id: number; title: string; category: string; status: string } | null>(null)

const titleLength = computed(() => Array.from(title.value.trim()).length)
const descriptionLength = computed(() => Array.from(description.value.trim()).length)
const canSubmit = computed(() =>
  title.value.trim().length > 0 && category.value !== '' && description.value.trim().length > 0
)

function categoryLabel(value: string) {
  const key = `bugReport.category.${value}`
  const translated = t(key as any)
  return translated && translated !== key ? translated : value
}

function validate() {
  const errors: { title?: string; category?: string; description?: string } = {}
  const trimmedTitle = title.value.trim()
  const trimmedDescription = description.value.trim()

  if (!trimmedTitle) errors.title = t('bugReport.titleRequired')
  else if (Array.from(trimmedTitle).length > 200) errors.title = t('bugReport.titleTooLong')

  if (!category.value) errors.category = t('bugReport.categoryRequired')
  else if (!categoryOptions.includes(category.value as any)) errors.category = t('bugReport.categoryRequired')

  if (!trimmedDescription) errors.description = t('bugReport.descriptionRequired')
  else if (Array.from(trimmedDescription).length > 5000) errors.description = t('bugReport.descriptionTooLong')

  fieldErrors.value = errors
  return Object.keys(errors).length === 0
}

async function submitReport() {
  if (submitting.value) return
  formError.value = ''
  if (!validate()) return

  submitting.value = true
  try {
    const response = await post<BugReportResponse>('/bug-reports', {
      title: title.value.trim(),
      category: category.value,
      description: description.value.trim()
    })
    submittedReport.value = response?.data || null
    if (!submittedReport.value) throw new Error(t('bugReport.submitFailed'))
    toast.success(t('bugReport.successMessage'))
    title.value = ''
    category.value = ''
    description.value = ''
    fieldErrors.value = {}
  } catch (error: any) {
    const status = error?.statusCode || error?.response?.status
    if (status === 401) {
      toast.error(t('bugReport.signInHint'))
      navigateTo('/login')
      return
    }
    formError.value = error?.data?.message || error?.data?.error || error?.message || t('bugReport.submitFailed')
    toast.error(formError.value)
  } finally {
    submitting.value = false
  }
}

function sendAnother() {
  submittedReport.value = null
  formError.value = ''
  fieldErrors.value = {}
}

onMounted(() => {
  // Formulir hanya dapat dikirim oleh pengguna terautentikasi; tampilan
  // sign-in di atas dirender tanpa mengalihkan halaman.
  if (!authStore.isAuthenticated) {
    submitting.value = false
  }
})
</script>

<style scoped>
.bug-report-page {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
  background: var(--gs-color-background);
  color: var(--gs-color-text);
}

.bug-report-main {
  flex: 1;
  width: min(920px, calc(100% - 40px));
  margin: 0 auto;
  padding: 36px 0 70px;
}

.bug-hero {
  padding: 30px 32px;
  margin-bottom: 26px;
  background: var(--gs-color-surface-raised);
  border: 1.5px solid var(--gs-color-border);
  border-bottom: 4px solid var(--gs-color-secondary);
  box-shadow: 0 5px 0 var(--gs-color-accent);
  border-radius: var(--gs-radius-card);
}

.bug-eyebrow {
  color: var(--gs-color-accent);
  font-size: 10px;
  font-weight: 800;
  letter-spacing: 1.7px;
  text-transform: uppercase;
}

.bug-hero h1 {
  margin: 6px 0 10px;
  font-family: var(--gs-font-display);
  font-size: 34px;
  font-weight: normal;
}

.bug-hero p {
  margin: 0 0 18px;
  max-width: 640px;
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

.bug-state-card {
  padding: 42px 28px;
  text-align: center;
  background: var(--gs-color-surface-raised);
  border: 1.5px solid var(--gs-color-border);
  border-radius: var(--gs-radius-card);
  box-shadow: 6px 6px 0 rgba(42, 43, 46, 0.18);
}

.bug-state-card h2 {
  margin: 14px 0 8px;
  font-family: var(--gs-font-heading);
}

.bug-state-card p {
  margin: 0 auto 20px;
  max-width: 460px;
  color: var(--gs-color-text-muted);
  font-size: 13px;
}

.bug-form-card,
.bug-success-card {
  background: var(--gs-color-surface-raised);
}

.bug-form {
  padding: 26px 28px 28px;
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.form-heading h2,
.success-body h2 {
  margin: 10px 0 6px;
  font-family: var(--gs-font-heading);
  font-size: 22px;
}

.form-heading p,
.success-body p {
  margin: 0;
  color: var(--gs-color-text-muted);
  font-size: 12px;
  line-height: 1.6;
}

.bug-error {
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding: 12px 14px;
  background: color-mix(in srgb, var(--gs-color-danger) 12%, var(--gs-color-surface-raised));
  border: 1.5px solid var(--gs-color-danger);
  border-radius: var(--gs-radius-btn);
  color: var(--gs-color-danger);
  font-size: 12px;
}

.field {
  display: flex;
  flex-direction: column;
  gap: 7px;
}

.field-label-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

.field label {
  color: var(--gs-color-text);
  font-family: var(--gs-font-heading);
  font-size: 12px;
  font-weight: 800;
  letter-spacing: 0.06em;
  text-transform: uppercase;
}

.field input,
.field select,
.field textarea {
  width: 100%;
  padding: 11px 12px;
  background: var(--gs-color-surface);
  color: var(--gs-color-text);
  border: 1.5px solid var(--gs-color-border);
  border-radius: var(--gs-radius-btn);
  font-size: 13px;
  outline: none;
}

.field textarea {
  resize: vertical;
  min-height: 190px;
  line-height: 1.6;
}

.field input:focus-visible,
.field select:focus-visible,
.field textarea:focus-visible {
  outline: 3px solid var(--gs-color-focus);
  outline-offset: 2px;
}

.field input[aria-invalid='true'],
.field select[aria-invalid='true'],
.field textarea[aria-invalid='true'] {
  border-color: var(--gs-color-danger);
}

.char-count {
  color: var(--gs-color-text-muted);
  font-size: 10px;
  font-weight: 700;
  white-space: nowrap;
}

.char-count--over {
  color: var(--gs-color-danger);
}

.field-hint {
  margin: 0;
  color: var(--gs-color-text-muted);
  font-size: 11px;
  line-height: 1.5;
}

.field-error {
  margin: 0;
  color: var(--gs-color-danger);
  font-size: 11px;
  font-weight: 700;
}

.success-body {
  padding: 30px 28px;
}

.success-id {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  margin-top: 14px !important;
  padding: 8px 12px;
  background: var(--gs-color-surface-muted);
  border: 1.5px dashed var(--gs-color-accent);
  border-radius: var(--gs-radius-btn);
  color: var(--gs-color-text) !important;
  font-size: 12px !important;
}

.success-body .form-actions {
  margin-top: 20px;
}

@media (max-width: 640px) {
  .bug-report-main {
    width: calc(100% - 28px);
    padding: 22px 0 48px;
  }

  .bug-hero {
    padding: 22px 20px;
  }

  .bug-hero h1 {
    font-size: 28px;
  }

  .bug-form {
    padding: 20px 18px 22px;
  }

  .success-body {
    padding: 22px 18px;
  }
}
</style>
