import { defineStore } from 'pinia'
import { watch } from 'vue'
import { useAuthStore } from './auth'

export interface CartProduct {
  id: number
  name: string
  price: number
  discount_price: number
  stock: number
  image_url: string
  category?: {
    id: number
    name: string
  }
}

export interface CartItem {
  id: number
  user_id: number
  product_id: number
  quantity: number
  product: CartProduct
}

export const useCartStore = defineStore('cart', () => {
  const { apiFetch } = useApi()
  const authStore = useAuthStore()
  const toast = useToast()

  const items = ref<CartItem[]>([])
  const loading = ref<boolean>(false)
  const subtotal = ref<number>(0)

  const totalCount = computed(() => {
    return items.value.reduce((acc, item) => acc + item.quantity, 0)
  })

  const totalAmount = computed(() => {
    return items.value.reduce((acc, item) => {
      const price = item.product.discount_price > 0 ? item.product.discount_price : item.product.price
      return acc + price * item.quantity
    }, 0)
  })

  const fetchCart = async () => {
    if (!authStore.isAuthenticated) {
      items.value = []
      subtotal.value = 0
      return
    }

    loading.value = true
    try {
      const res: any = await apiFetch('/cart')
      items.value = res.data || []
      subtotal.value = res.subtotal || 0
    } catch (err) {
      console.error('Error fetching cart:', err)
    } finally {
      loading.value = false
    }
  }

  const addToCart = async (productId: number, quantity: number = 1) => {
    if (!authStore.isAuthenticated) {
      navigateTo('/login')
      return { success: false, message: 'Silakan login terlebih dahulu untuk belanja' }
    }

    loading.value = true
    try {
      const res: any = await apiFetch('/cart', {
        method: 'POST',
        body: { product_id: productId, quantity }
      })
      await fetchCart()
      return { success: true, message: res.message || 'Berhasil ditambahkan ke keranjang!' }
    } catch (err: any) {
      const msg = err.data?.error || 'Gagal menambahkan produk ke keranjang'
      return { success: false, message: msg }
    } finally {
      loading.value = false
    }
  }

  const updateQuantity = async (itemId: number, newQty: number) => {
    if (newQty < 1) return
    try {
      await apiFetch(`/cart/${itemId}`, {
        method: 'PUT',
        body: { quantity: newQty }
      })
      await fetchCart()
    } catch (err: any) {
      console.error('Error updating quantity:', err)
      toast.error(err.data?.error || 'Gagal mengubah kuantitas', 'Keranjang')
    }
  }

  const removeItem = async (itemId: number) => {
    try {
      await apiFetch(`/cart/${itemId}`, {
        method: 'DELETE'
      })
      await fetchCart()
    } catch (err: any) {
      console.error('Error deleting cart item:', err)
    }
  }

  const clearCart = () => {
    items.value = []
    subtotal.value = 0
  }

  // Bersihkan state keranjang saat sesi berakhir agar data pengguna sebelumnya
  // tidak tertinggal di memori klien.
  watch(
    () => authStore.sessionKey,
    session => {
      if (!session) clearCart()
    }
  )

  return {
    items,
    loading,
    subtotal,
    totalCount,
    totalAmount,
    totalPrice: totalAmount,
    fetchCart,
    addToCart,
    updateQuantity,
    removeItem,
    clearCart
  }
})
