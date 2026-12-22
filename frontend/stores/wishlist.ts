import { defineStore } from 'pinia'
import { watch } from 'vue'
import { useToast } from '~/composables/useToast'
import { useApi } from '~/composables/useApi'
import { useAuthStore } from '~/stores/auth'

export interface WishlistGame {
  id: number
  name: string
  slug: string
  short_description?: string
  description?: string
  developer?: string
  publisher?: string
  release_date?: string | null
  wishlist_created_at?: string
  price: number
  discount_price: number
  currency: string
  is_free: boolean
  cover_image_url?: string
  header_image_url?: string
  rating_average?: number
  rating_count?: number
  genres?: { id: number; name: string; slug?: string }[]
  tags?: { id: number; name: string; slug?: string }[]
  media?: any[]
  requirements?: any[]
}

interface WishlistResponse {
  data: WishlistGame[]
}

export const useWishlistStore = defineStore('wishlist', () => {
  const { showToast } = useToast()
  const { t } = useLanguage()
  const pending = ref(false)
  const failed = ref(false)
  const api = useApi()
  const authStore = useAuthStore()

  const items = ref<WishlistGame[]>([])
  const isLoading = ref(false)
  const isLoaded = ref(false)

  const totalCount = computed(() => items.value.length)

  const isInWishlist = (gameId: number) =>
    items.value.some(game => game.id === gameId)

  async function fetchWishlist(force = false) {
    if (!authStore.isAuthenticated) {
      items.value = []
      isLoaded.value = false
      return false
    }

    if (isLoading.value) return false
    if (isLoaded.value && !force) return true

    isLoading.value = true
    failed.value = false
    const session = authStore.sessionKey

    try {
      const response = await api.apiFetch<WishlistResponse>('/wishlist')
      if (session !== authStore.sessionKey) return false
      items.value = Array.isArray(response.data) ? response.data : []
      isLoaded.value = true
      return true
    } catch (error: any) {
      if (session !== authStore.sessionKey) return false
      failed.value = true
      isLoaded.value = false
      showToast(t('common.loadFailed'), 'error', t('wishlist.title'))
      return false
    } finally {
      if (session === authStore.sessionKey) isLoading.value = false
    }
  }

  async function toggleWishlist(game: WishlistGame) {
    if (!authStore.isAuthenticated) {
      showToast(t('wishlist.loginRequired'), 'warning')
      await navigateTo('/login')
      return false
    }

    if (pending.value || isLoading.value) return false
    if (!isLoaded.value) {
      const loaded = await fetchWishlist()
      if (!loaded) return false
    }

    if (isInWishlist(game.id)) {
      return await removeFromWishlist(game.id)
    }

    const session = authStore.sessionKey
    pending.value = true
    try {
      await api.apiFetch(`/wishlist/${game.id}`, {
        method: 'POST'
      })

      if (session !== authStore.sessionKey) return false
      items.value.push(game)
      showToast(t('wishlist.addedGame').replace('{name}', game.name), 'success')
      return true
    } catch (error: any) {
      showToast(t('wishlist.failed'), 'error')
      return false
    } finally {
      pending.value = false
    }
  }

  async function addToWishlist(game: WishlistGame) {
    if (!isLoaded.value && !await fetchWishlist()) return false
    if (isInWishlist(game.id)) return true
    return await toggleWishlist(game)
  }

  async function removeFromWishlist(gameId: number) {
    if (!authStore.isAuthenticated) {
      await navigateTo('/login')
      return false
    }

    if (pending.value || isLoading.value) return false
    const session = authStore.sessionKey
    pending.value = true
    try {
      await api.apiFetch(`/wishlist/${gameId}`, {
        method: 'DELETE'
      })

      if (session !== authStore.sessionKey) return false
      const removed = items.value.find(game => game.id === gameId)
      items.value = items.value.filter(game => game.id !== gameId)

      if (removed) {
        showToast(t('wishlist.removedGame').replace('{name}', removed.name), 'info')
      }

      return true
    } catch (error: any) {
      showToast(t('wishlist.failed'), 'error')
      return false
    } finally {
      pending.value = false
    }
  }

  async function clearWishlist() {
    if (!authStore.isAuthenticated || pending.value || isLoading.value) return false
    const session = authStore.sessionKey
    pending.value = true

    const gameIds = items.value.map(game => game.id)

    try {
      const results = await Promise.allSettled(
        gameIds.map(gameId =>
          api.apiFetch(`/wishlist/${gameId}`, { method: 'DELETE' })
        )
      )

      if (session !== authStore.sessionKey) return false
      if (results.some(result => result.status === 'rejected')) {
        await fetchWishlist(true)
        showToast(t('wishlist.failed'), 'error')
        return false
      }
      items.value = []
      showToast(t('wishlist.cleared'), 'info')
      return true
    } finally {
      pending.value = false
    }
  }

  watch(
    () => authStore.sessionKey,
    token => {
      isLoading.value = false
      failed.value = false
      items.value = []
      isLoaded.value = false

      if (token) {
        void fetchWishlist()
      }
    }
  )

  return {
    pending,
    failed,
    items,
    totalCount,
    isLoading,
    isLoaded,
    isInWishlist,
    fetchWishlist,
    toggleWishlist,
    addToWishlist,
    removeFromWishlist,
    clearWishlist
  }
})
