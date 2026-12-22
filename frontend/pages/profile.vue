<template>
  <div class="profile-page">
    <header class="profile-header">
      <NuxtLink to="/" class="brand">
        <span class="brand-mark">[GS]</span>
        <span>GAME STORE</span>
      </NuxtLink>
      <NuxtLink to="/" class="back-link">&larr; {{ t('profile.backToStore') }}</NuxtLink>
    </header>

    <main class="profile-container">
      <div class="page-heading">
        <span class="eyebrow">{{ t('profile.eyebrow') }}</span>
        <h1>{{ t('profile.title') }}<span>.</span></h1>
        <p>{{ t('profile.description') }}</p>
      </div>

      <div v-if="notice" class="notice" :class="noticeType">
        {{ notice }}
      </div>

      <section class="profile-card">
        <div class="card-heading">
          <h2>{{ t('profile.accountInformation') }}</h2>
          <span class="card-number">{{ t('profile.cardNumber') }}</span>
        </div>

        <div class="identity">
          <div class="avatar-frame">
            <img
              v-if="avatarPreview"
              :src="avatarPreview"
              :alt="t('profile.avatarAlt')"
              @error="avatarError = true"
            />
            <span v-else class="avatar-fallback">{{ initials }}</span>
          </div>

          <div class="identity-details">
            <h3>{{ authStore.user?.display_name || authStore.user?.name }}</h3>
            <p>{{ authStore.user?.email }}</p>
            <span class="role-label">{{ authStore.user?.role }}</span>
          </div>
        </div>

        <form class="profile-form" @submit.prevent="saveProfile">
          <div class="field">
            <label for="account-name">{{ t('profile.accountName') }}</label>
            <input
              id="account-name"
              :value="authStore.user?.name || ''"
              disabled
            />
            <small>{{ t('profile.accountNameHint') }}</small>
          </div>

          <div class="field">
            <label for="display-name">{{ t('profile.displayName') }}</label>
            <input
              id="display-name"
              v-model="form.display_name"
              type="text"
              minlength="2"
              maxlength="30"
              required
              :placeholder="t('profile.displayNamePlaceholder')"
            />
          </div>

          <div class="field">
            <label for="avatar">{{ t('profile.avatarUrl') }}</label>
            <input
              id="avatar"
              v-model="form.avatar"
              type="url"
              maxlength="500"
              placeholder="https://example.com/avatar.jpg"
              @input="avatarError = false"
            />
            <small>{{ t('profile.avatarHint') }}</small>
          </div>

          <div class="field">
            <label for="email">{{ t('profile.email') }}</label>
            <input
              id="email"
              :value="authStore.user?.email || ''"
              type="email"
              disabled
            />
          </div>

          <div class="field">
            <label for="phone">{{ t('profile.phone') }}</label>
            <input
              id="phone"
              v-model="form.phone"
              type="tel"
              inputmode="numeric"
              maxlength="13"
              aria-describedby="profile-phone-hint"
              :placeholder="t('profile.phonePlaceholder')"
              @input="form.phone = form.phone.replace(/[^0-9]/g, '').slice(0, 13)"
            />
            <small id="profile-phone-hint">{{ t('profile.phoneHint') }}</small>
          </div>

          <div class="field">
            <label for="address">{{ t('profile.address') }}</label>
            <textarea
              id="address"
              v-model="form.address"
              maxlength="1000"
              rows="4"
              :placeholder="t('profile.addressPlaceholder')"
            ></textarea>
          </div>

          <div class="form-actions">
            <ComicButton to="/" variant="cream">{{ t('profile.cancel') }}</ComicButton>
            <ComicButton type="submit" variant="primary" :disabled="authStore.loading">
              {{ authStore.loading ? t('profile.saving') : t('profile.save') }}
            </ComicButton>
          </div>
        </form>
      </section>

      <section class="profile-card badge-collection">
        <div class="card-heading">
          <h2>{{ t('profile.badgeCollection') }}</h2>
          <span class="card-number">{{ badges.length }} {{ t('profile.badgeCount') }}</span>
        </div>

        <p class="badge-description">{{ t('profile.badgeDescription') }}</p>

        <p v-if="badgesLoading" class="badge-state">{{ t('profile.badgeLoading') }}</p>
        <p v-else-if="badgesError" class="badge-state badge-error">{{ t('profile.badgeError') }}</p>
        <p v-else-if="badges.length === 0" class="badge-state">{{ t('profile.noBadges') }}</p>

        <div v-else class="badge-grid">
          <article v-for="badge in badges" :key="badge.id" class="owned-badge">
            <div class="owned-badge-image">
              <img
                v-if="badgeMetadata(badge).image_url || badge.image_url"
                :src="badgeMetadata(badge).image_url || badge.image_url"
                :alt="badgeMetadata(badge).name || badge.name"
                loading="lazy"
              />
              <span v-else class="badge-placeholder">★</span>
            </div>
            <h3>{{ badgeMetadata(badge).name || badge.name }}</h3>
            <p v-if="badge.description">{{ badge.description }}</p>
            <small>{{ t('profile.badgeEarned') }} {{ formatBadgeDate(badge.earned_at) }}</small>
          </article>
        </div>
      </section>
      <footer class="profile-footer">
        {{ t('profile.footer') }}
      </footer>
    </main>
  </div>
</template>

<script setup lang="ts">
import { useAuthStore } from '~/stores/auth'
import ComicButton from '~/components/comic/ComicButton.vue'

definePageMeta({
  layout: false
})

const authStore = useAuthStore()
const { t } = useLanguage()
const { apiFetch } = useApi()

const badges = ref<any[]>([])
const badgesLoading = ref(false)
const badgesError = ref(false)

const badgeMetadata = (badge: any): Record<string, any> => {
  if (!badge?.metadata) return {}
  if (typeof badge.metadata === 'object') return badge.metadata
  try {
    const parsed = JSON.parse(badge.metadata)
    return parsed && typeof parsed === 'object' ? parsed : {}
  } catch {
    return {}
  }
}

const formatBadgeDate = (date: string) => {
  if (!date) return '-'
  const parsed = new Date(date)
  return Number.isNaN(parsed.getTime())
    ? '-'
    : parsed.toLocaleDateString(undefined, {
        day: 'numeric',
        month: 'short',
        year: 'numeric'
      })
}

const loadMyBadges = async () => {
  badgesLoading.value = true
  badgesError.value = false

  try {
    const response = await apiFetch('/rewards/badges')
    badges.value = Array.isArray(response?.data) ? response.data : []
  } catch {
    badgesError.value = true
  } finally {
    badgesLoading.value = false
  }
}

// Menyimpan nilai profil yang sedang diedit.
const form = reactive({
  display_name: '',
  avatar: '',
  phone: '',
  address: ''
})

const notice = ref('')
const noticeType = ref('')
const avatarError = ref(false)

// Menghasilkan inisial nama akun sebagai avatar cadangan.
const initials = computed(() => {
  const name = authStore.user?.display_name || authStore.user?.name || 'GS'
  return name.slice(0, 2).toUpperCase()
})

// Menentukan URL avatar yang aman untuk preview.
const avatarPreview = computed(() => {
  if (avatarError.value || !form.avatar.trim()) return ''
  try {
    const url = new URL(form.avatar)
    return ['http:', 'https:'].includes(url.protocol) ? url.href : ''
  } catch {
    return ''
  }
})

// Mengisi formulir dari data akun yang tersimpan.
const fillProfile = () => {
  const user = authStore.user
  if (!user) return

  form.display_name = user.display_name || user.name || ''
  form.avatar = user.avatar || ''
  form.phone = user.phone || ''
  form.address = user.address || ''
}

// Memastikan halaman hanya dapat diakses akun pengguna.
onMounted(async () => {
  if (!authStore.initialized) {
    await authStore.fetchMe()
  }

  if (!authStore.isAuthenticated || authStore.user?.role !== 'user') {
    await navigateTo('/login')
    return
  }

  fillProfile()
  await loadMyBadges()
})

// Mengirim perubahan profil ke backend.
const saveProfile = async () => {
  notice.value = ''
  noticeType.value = ''

  const displayName = form.display_name.trim()
  const avatar = form.avatar.trim()
  const phone = form.phone.trim()
  const address = form.address.trim()

  if (phone && !/^\d{12,13}$/.test(phone)) {
    notice.value = t('validation.phone')
    noticeType.value = 'error'
    return
  }
  if (address.length > 1000) {
    notice.value = t('validation.addressTooLong')
    noticeType.value = 'error'
    return
  }

  const result = await authStore.updateProfile({
    display_name: displayName,
    avatar,
    phone,
    address
  })

  notice.value = result.message
  noticeType.value = result.success ? 'success' : 'error'

  if (result.success) {
    fillProfile()
  await loadMyBadges()
  }
}
</script>

<style scoped>
.profile-page {
  min-height: 100vh;
  color: var(--gs-color-text);
  background:
    radial-gradient(circle at 85% 15%, rgba(107, 31, 51, 0.08), transparent 28%),
    var(--gs-color-background);
  font-family: Arial, sans-serif;
}

.profile-header {
  min-height: 76px;
  padding: 0 max(5%, calc((100% - 1100px) / 2));
  display: flex;
  align-items: center;
  justify-content: space-between;
  background: var(--gs-color-surface-raised);
  border-bottom: 4px solid var(--gs-color-text);
  box-shadow: 0 5px 0 var(--gs-color-accent);
}

.brand {
  display: flex;
  gap: 9px;
  align-items: center;
  color: var(--gs-color-text);
  font-size: 21px;
  font-weight: 900;
  text-decoration: none;
}

.brand-mark {
  color: var(--gs-color-accent);
}

.back-link {
  color: var(--gs-color-text);
  font-size: 11px;
  font-weight: 900;
  text-decoration: none;
}

.profile-container {
  width: min(100% - 32px, 760px);
  margin: 0 auto;
  padding: 65px 0 30px;
}

.page-heading {
  margin-bottom: 28px;
}

.eyebrow {
  color: var(--gs-color-accent);
  font-size: 11px;
  font-weight: 900;
  letter-spacing: 2px;
}

.page-heading h1 {
  margin: 12px 0 8px;
  font-size: clamp(34px, 7vw, 52px);
  font-weight: 1000;
  letter-spacing: -2px;
}

.page-heading h1 span {
  color: var(--gs-color-accent);
}

.page-heading p {
  color: var(--gs-color-text-muted);
  font-size: 14px;
}

.profile-card {
  padding: 30px;
  background: var(--gs-color-surface-raised);
  border: 2px solid var(--gs-color-text);
  box-shadow: 7px 7px 0 var(--gs-color-text);
}

.card-heading {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  align-items: center;
  padding-bottom: 18px;
  border-bottom: 2px solid var(--gs-color-text);
}

.card-heading h2 {
  margin: 0;
  font-size: 14px;
  font-weight: 900;
}

.card-number {
  color: var(--gs-color-accent);
  font-size: 10px;
  font-weight: 900;
}

.identity {
  display: flex;
  align-items: center;
  gap: 18px;
  padding: 24px 0;
  border-bottom: 1px solid var(--gs-color-border);
}

.avatar-frame {
  width: 78px;
  height: 78px;
  flex-shrink: 0;
  display: grid;
  place-items: center;
  overflow: hidden;
  background: var(--gs-color-surface);
  border: 2px solid var(--gs-color-text);
  box-shadow: 3px 3px 0 var(--gs-color-accent);
}

.avatar-frame img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.avatar-fallback {
  font-size: 25px;
  font-weight: 900;
}

.identity-details h3 {
  margin: 0 0 5px;
  font-size: 19px;
  font-weight: 900;
}

.identity-details p {
  margin: 0 0 8px;
  color: var(--gs-color-text-muted);
  font-size: 12px;
}

.role-label {
  display: inline-block;
  padding: 4px 9px;
  color: var(--gs-color-text-on-accent);
  background: var(--gs-color-text);
  font-size: 9px;
  font-weight: 900;
  text-transform: uppercase;
}

.profile-form {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 20px;
  padding-top: 25px;
}

.field {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.field label {
  font-size: 10px;
  font-weight: 900;
  letter-spacing: 1px;
}

.field input,
.field textarea {
  width: 100%;
  padding: 12px;
  color: var(--gs-color-text);
  background: var(--gs-color-surface);
  border: 1.5px solid var(--gs-color-text);
  border-radius: 0;
  outline: none;
  font: inherit;
  font-size: 13px;
}

.field input:focus,
.field textarea:focus {
  border-color: var(--gs-color-accent);
  box-shadow: 2px 2px 0 var(--gs-color-accent);
}

.field input:disabled {
  color: var(--gs-color-text-muted);
  background: var(--gs-color-surface-muted);
  cursor: not-allowed;
}

.field textarea {
  resize: vertical;
}

.field small {
  color: var(--gs-color-text-muted);
  font-size: 10px;
}

.field:nth-child(3),
.field:nth-child(6) {
  grid-column: 1 / -1;
}

.form-actions {
  grid-column: 1 / -1;
  display: flex;
  justify-content: flex-end;
  gap: 12px;
  padding-top: 10px;
}

.form-actions button:not(.comic-btn),
.cancel-button {
  min-height: 43px;
  padding: 0 20px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border: 2px solid var(--gs-color-text);
  font-size: 11px;
  font-weight: 900;
  text-decoration: none;
  cursor: pointer;
}

.form-actions button:not(.comic-btn) {
  position: relative;
  color: var(--gs-color-text-on-accent);
  background: linear-gradient(135deg, var(--gs-color-accent), var(--gs-color-accent-hover));
  box-shadow: 4px 4px 0 var(--gs-color-text), 0 0 14px rgba(107, 31, 51, 0.22);
  transition: transform 0.2s ease, box-shadow 0.2s ease, background 0.2s ease;
}

.form-actions button:not(.comic-btn):hover:not(:disabled) {
  transform: translate(-3px, -3px) scale(1.035);
  background: linear-gradient(135deg, var(--gs-color-accent), var(--gs-color-accent-hover));
  box-shadow: 7px 7px 0 var(--gs-color-text), 0 0 22px rgba(107, 31, 51, 0.4);
}

.form-actions button:not(.comic-btn):active:not(:disabled) {
  transform: translate(2px, 2px) scale(0.98);
  box-shadow: 1px 1px 0 var(--gs-color-text);
}

.form-actions button:disabled {
  opacity: 0.6;
  cursor: wait;
  transform: none;
}

.cancel-button {
  color: var(--gs-color-text);
  background: var(--gs-color-surface-raised);
  box-shadow: 3px 3px 0 var(--gs-color-text);
  transition: transform 0.2s ease, color 0.2s ease, background 0.2s ease, box-shadow 0.2s ease;
}

.cancel-button:hover {
  color: var(--gs-color-text-on-accent);
  background: var(--gs-color-text);
  transform: translate(-2px, -2px);
  box-shadow: 5px 5px 0 var(--gs-color-accent);
}

.cancel-button:active {
  transform: translate(1px, 1px);
  box-shadow: 1px 1px 0 var(--gs-color-accent);
}

.notice {
  margin-bottom: 20px;
  padding: 13px 16px;
  border: 2px solid var(--gs-color-text);
  font-size: 13px;
  font-weight: 700;
}

.notice.success {
  background: var(--gs-color-surface-raised);
  color: var(--gs-color-success);
  border-color: var(--gs-color-success);
}

.notice.error {
  color: var(--gs-color-danger);
  background: var(--gs-color-surface-raised);
  border-color: var(--gs-color-danger);
}


.badge-collection {
  margin-top: 30px;
}

.badge-description {
  margin: 18px 0;
  color: var(--gs-color-text-muted);
  font-size: 12px;
}

.badge-state {
  padding: 22px 0;
  color: var(--gs-color-text-muted);
  font-size: 12px;
}

.badge-error {
  color: var(--gs-color-danger);
}

.badge-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(145px, 1fr));
  gap: 18px;
  margin-top: 22px;
}

.owned-badge {
  min-width: 0;
  padding: 15px;
  text-align: center;
  background: var(--gs-color-surface);
  border: 1.5px solid var(--gs-color-text);
  box-shadow: 3px 3px 0 var(--gs-color-text);
}

.owned-badge-image {
  width: 90px;
  height: 90px;
  margin: 0 auto 12px;
  display: grid;
  place-items: center;
  overflow: hidden;
  background: var(--gs-color-surface-raised);
  border: 2px solid var(--gs-color-text);
}

.owned-badge-image img {
  width: 100%;
  height: 100%;
  object-fit: contain;
}

.badge-placeholder {
  color: var(--gs-color-accent);
  font-size: 38px;
}

.owned-badge h3 {
  margin: 8px 0;
  overflow-wrap: anywhere;
  font-size: 13px;
  font-weight: 900;
}

.owned-badge p {
  margin: 6px 0;
  color: var(--gs-color-text-muted);
  font-size: 11px;
}

.owned-badge small {
  display: block;
  margin-top: 12px;
  color: var(--gs-color-text-muted);
  font-size: 9px;
}
.profile-footer {
  margin-top: 40px;
  color: var(--gs-color-text-muted);
  font-size: 10px;
  font-weight: 900;
  letter-spacing: 1px;
  text-align: center;
}

@media (max-width: 600px) {
  .profile-header {
    padding: 0 18px;
  }

  .brand {
    font-size: 16px;
  }

  .back-link {
    font-size: 9px;
  }

  .profile-container {
    padding-top: 42px;
  }

  .profile-card {
    padding: 20px;
  }

  .profile-form {
    grid-template-columns: 1fr;
  }

  .field:nth-child(3),
  .field:nth-child(6),
  .form-actions {
    grid-column: auto;
  }

  .form-actions {
    flex-direction: column-reverse;
  }

  .form-actions button:not(.comic-btn),
  .cancel-button {
    width: 100%;
  }
}
</style>