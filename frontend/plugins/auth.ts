import { useAuthStore } from '~/stores/auth'

export default defineNuxtPlugin(async () => {
  const authStore = useAuthStore()
  // Tanpa cookie sesi saat SSR, pengguna jelas belum login; hindari request /auth/me
  // yang akan menghasilkan 401 dan noise di console browser.
  if (import.meta.server) {
    const cookieHeader = useRequestHeaders(['cookie']).cookie || ''
    if (!/(?:^|;\s*)gs_session=/.test(cookieHeader)) {
      authStore.initialized = true
      return
    }
  }
  if (authStore.initialized) return
  // Hidrasi sesi dari cookie HttpOnly melalui /auth/me (cookie diteruskan saat SSR).
  await authStore.fetchMe()
})
