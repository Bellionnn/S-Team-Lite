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

    try {
      const response = await api.apiFetch<WishlistResponse>('/wishlist')
      items.value = Array.isArray(response.data) ? response.data : []
      isLoaded.value = true
      return true
    } catch (error: any) {
      items.value = []
      isLoaded.value = false
      showToast(
        error?.data?.message || 'Gagal memuat Wishlist.',
        'error',
        'Wishlist'
      )
      return false
    } finally {
      isLoading.value = false
    }
  }

  async function toggleWishlist(game: WishlistGame) {
    if (!authStore.isAuthenticated) {
      showToast('Silakan login untuk menggunakan Wishlist.', 'warning', 'Authentication')
      await navigateTo('/login')
      return false
    }

    if (!isLoaded.value) {
      const loaded = await fetchWishlist()
      if (!loaded) return false
    }

    if (isInWishlist(game.id)) {
      return await removeFromWishlist(game.id)
    }

    try {
      await api.apiFetch(`/wishlist/${game.id}`, {
        method: 'POST'
      })

      items.value.push(game)
      showToast(`Added ${game.name} to Wishlist.`, 'success', 'Wishlist Updated')
      return true
    } catch (error: any) {
      showToast(
        error?.data?.message || 'Gagal menambahkan game ke Wishlist.',
        'error',
        'Wishlist'
      )
      return false
    }
  }

  async function addToWishlist(game: WishlistGame) {
    if (isInWishlist(game.id)) return true
    return await toggleWishlist(game)
  }

  async function removeFromWishlist(gameId: number) {
    if (!authStore.isAuthenticated) {
      await navigateTo('/login')
      return false
    }

    try {
      await api.apiFetch(`/wishlist/${gameId}`, {
        method: 'DELETE'
      })

      const removed = items.value.find(game => game.id === gameId)
      items.value = items.value.filter(game => game.id !== gameId)

      if (removed) {
        showToast(`Removed ${removed.name} from Wishlist.`, 'info', 'Wishlist Updated')
      }

      return true
    } catch (error: any) {
      showToast(
        error?.data?.message || 'Gagal menghapus game dari Wishlist.',
        'error',
        'Wishlist'
      )
      return false
    }
  }

  async function clearWishlist() {
    if (!authStore.isAuthenticated) return false

    const gameIds = items.value.map(game => game.id)

    try {
      await Promise.all(
        gameIds.map(gameId =>
          api.apiFetch(`/wishlist/${gameId}`, { method: 'DELETE' })
        )
      )

      items.value = []
      showToast('Wishlist berhasil dikosongkan.', 'info', 'Wishlist Cleared')
      return true
    } catch (error: any) {
      await fetchWishlist(true)
      showToast(
        error?.data?.message || 'Gagal mengosongkan Wishlist.',
        'error',
        'Wishlist'
      )
      return false
    }
  }

  watch(
    () => authStore.token,
    token => {
      items.value = []
      isLoaded.value = false

      if (token) {
        void fetchWishlist()
      }
    }
  )

  return {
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