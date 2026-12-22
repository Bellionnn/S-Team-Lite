export interface User {
  id: number
  name: string
  display_name: string
  avatar: string
  email: string
  phone: string
  address: string
  role: 'admin' | 'user'
}

interface ProfileUpdate {
  display_name?: string
  avatar?: string
  phone?: string
  address?: string
}

export const useAuthStore = defineStore('auth', () => {
  const { apiFetch, ensureCsrfToken } = useApi()

  const user = ref<User | null>(null)
  const initialized = ref(false)
  const loading = ref(false)

  const normalizeUser = (data: any): User => ({
    ...data,
    display_name: data.display_name || data.name,
    avatar: data.avatar || '',
    phone: data.phone || '',
    address: data.address || ''
  })

  const isAuthenticated = computed(() => !!user.value)
  const isAdmin = computed(() => user.value?.role === 'admin')
  // Identitas sesi untuk store lain (token sesi kini HttpOnly, tidak dapat dibaca JS).
  const sessionKey = computed(() => user.value?.id ?? null)

  // Cookie auth lama (JS-readable) tidak dipakai lagi; bersihkan bila masih ada.
  const clearLegacyCookies = () => {
    if (!import.meta.client) return
    const expired = 'expires=Thu, 01 Jan 1970 00:00:00 GMT; path=/; SameSite=Lax'
    for (const name of ['duka_token', 'duka_user', 'shopee_token', 'shopee_user']) {
      document.cookie = `${name}=; ${expired}`
    }
  }

  const setUser = (newUser: any) => {
    user.value = newUser ? normalizeUser(newUser) : null
  }

  const login = async (credentials: {
    email: string
    password: string
  }) => {
    loading.value = true

    try {
      const res: any = await apiFetch('/auth/login', {
        method: 'POST',
        body: credentials
      })

      setUser(res.user)
      initialized.value = true
      await ensureCsrfToken(true)

      return {
        success: true,
        message: res.message,
        user: user.value
      }
    } catch (err: any) {
      const msg =
        err.data?.error ||
        'Gagal login. Silakan periksa kembali email dan kata sandi Anda.'

      return { success: false, message: msg }
    } finally {
      loading.value = false
    }
  }

  const register = async (data: {
    name: string
    email: string
    password: string
    phone?: string
    address?: string
  }) => {
    loading.value = true

    try {
      const res: any = await apiFetch('/auth/register', {
        method: 'POST',
        body: data
      })

      setUser(res.user)
      initialized.value = true
      await ensureCsrfToken(true)

      return {
        success: true,
        message: res.message,
        user: user.value
      }
    } catch (err: any) {
      const msg =
        err.data?.error || 'Gagal mendaftar. Silakan coba kembali.'

      return { success: false, message: msg }
    } finally {
      loading.value = false
    }
  }

  const updateProfile = async (data: ProfileUpdate) => {
    loading.value = true

    try {
      const res: any = await apiFetch('/auth/profile', {
        method: 'PATCH',
        body: data
      })

      if (res?.user) {
        setUser(res.user)
      }

      return {
        success: true,
        message: res.message || 'Profil berhasil diperbarui',
        user: user.value
      }
    } catch (err: any) {
      const msg =
        err.data?.error || 'Gagal memperbarui profil. Silakan coba kembali.'

      return { success: false, message: msg }
    } finally {
      loading.value = false
    }
  }

  const logout = async (redirectTo = '/') => {
    try {
      await apiFetch('/auth/logout', { method: 'POST' })
    } catch {
      // Abaikan gagal API logout; state klien tetap dibersihkan.
    }

    user.value = null
    initialized.value = true
    clearLegacyCookies()

    return navigateTo(redirectTo)
  }

  const fetchMe = async () => {
    try {
      if (import.meta.client) clearLegacyCookies()
      const res: any = await apiFetch('/auth/me')
      setUser(res?.user || null)
    } catch {
      setUser(null)
    } finally {
      initialized.value = true
    }
  }

  return {
    user,
    initialized,
    loading,
    isAuthenticated,
    isAdmin,
    sessionKey,
    login,
    register,
    updateProfile,
    logout,
    fetchMe
  }
})
