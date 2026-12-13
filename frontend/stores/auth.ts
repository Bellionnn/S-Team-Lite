import { defineStore } from 'pinia'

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
  const { apiFetch } = useApi()

  const tokenCookie = useCookie<string | null>('duka_token', {
    maxAge: 60 * 60 * 24 * 7,
    sameSite: 'lax'
  })

  const userCookie = useCookie<User | null>('duka_user', {
    maxAge: 60 * 60 * 24 * 7,
    sameSite: 'lax'
  })

  const legacyTokenCookie = useCookie<string | null>('shopee_token', {
    maxAge: 60 * 60 * 24 * 7,
    sameSite: 'lax'
  })

  const legacyUserCookie = useCookie<User | null>('shopee_user', {
    maxAge: 60 * 60 * 24 * 7,
    sameSite: 'lax'
  })

  const normalizeUser = (data: any): User => ({
    ...data,
    display_name: data.display_name || data.name,
    avatar: data.avatar || '',
    phone: data.phone || '',
    address: data.address || ''
  })

  const token = ref<string | null>(
    tokenCookie.value || legacyTokenCookie.value || null
  )

  const initialUser = userCookie.value || legacyUserCookie.value
  const user = ref<User | null>(
    initialUser ? normalizeUser(initialUser) : null
  )

  const loading = ref(false)

  const isAuthenticated = computed(() => !!token.value)
  const isAdmin = computed(() => user.value?.role === 'admin')

  const saveUser = (newUser: any) => {
    const normalized = normalizeUser(newUser)

    user.value = normalized
    userCookie.value = normalized
    legacyUserCookie.value = normalized
  }

  const setAuth = (newToken: string, newUser: User) => {
    token.value = newToken
    tokenCookie.value = newToken
    legacyTokenCookie.value = newToken

    saveUser(newUser)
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

      setAuth(res.token, res.user)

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

      setAuth(res.token, res.user)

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
        saveUser(res.user)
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

  const logout = (redirectTo = '/login') => {
    token.value = null
    user.value = null

    tokenCookie.value = null
    userCookie.value = null
    legacyTokenCookie.value = null
    legacyUserCookie.value = null

    return navigateTo(redirectTo)
  }

  const fetchMe = async () => {
    if (!token.value) return

    try {
      const res: any = await apiFetch('/auth/me')

      if (res?.user) {
        saveUser(res.user)
      }
    } catch {
      logout()
    }
  }

  return {
    token,
    user,
    loading,
    isAuthenticated,
    isAdmin,
    login,
    register,
    updateProfile,
    logout,
    fetchMe
  }
})