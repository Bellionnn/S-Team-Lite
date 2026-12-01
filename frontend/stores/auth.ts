import { defineStore } from 'pinia'

export interface User {
  id: number
  name: string
  email: string
  phone: string
  address: string
  role: 'admin' | 'user'
}

export const useAuthStore = defineStore('auth', () => {
  const { apiFetch } = useApi()
  const tokenCookie = useCookie<string | null>('duka_token', {
    maxAge: 60 * 60 * 24 * 7, // 7 hari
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

  const token = ref<string | null>(tokenCookie.value || legacyTokenCookie.value || null)
  const user = ref<User | null>(userCookie.value || legacyUserCookie.value || null)
  const loading = ref<boolean>(false)

  const isAuthenticated = computed(() => !!token.value)
  const isAdmin = computed(() => user.value?.role === 'admin')

  const setAuth = (newToken: string, newUser: User) => {
    token.value = newToken
    user.value = newUser
    tokenCookie.value = newToken
    userCookie.value = newUser
    legacyTokenCookie.value = newToken
    legacyUserCookie.value = newUser
  }

  const login = async (credentials: { email: string; password: string }) => {
    loading.value = true
    try {
      const res: any = await apiFetch('/auth/login', {
        method: 'POST',
        body: credentials
      })
      setAuth(res.token, res.user)
      return { success: true, message: res.message, user: res.user }
    } catch (err: any) {
      const msg = err.data?.error || 'Gagal login. Silakan periksa kembali email dan kata sandi Anda.'
      return { success: false, message: msg }
    } finally {
      loading.value = false
    }
  }

  const register = async (data: { name: string; email: string; password: string; phone?: string; address?: string }) => {
    loading.value = true
    try {
      const res: any = await apiFetch('/auth/register', {
        method: 'POST',
        body: data
      })
      setAuth(res.token, res.user)
      return { success: true, message: res.message, user: res.user }
    } catch (err: any) {
      const msg = err.data?.error || 'Gagal mendaftar. Silakan coba kembali.'
      return { success: false, message: msg }
    } finally {
      loading.value = false
    }
  }

  const logout = () => {
    token.value = null
    user.value = null
    tokenCookie.value = null
    userCookie.value = null
    legacyTokenCookie.value = null
    legacyUserCookie.value = null
    navigateTo('/login')
  }

  const fetchMe = async () => {
    if (!token.value) return
    try {
      const res: any = await apiFetch('/auth/me')
      if (res?.user) {
        user.value = res.user
        userCookie.value = res.user
      }
    } catch (err) {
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
    logout,
    fetchMe
  }
})
