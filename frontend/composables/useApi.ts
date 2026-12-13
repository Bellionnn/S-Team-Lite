  // Menyediakan fungsi utama untuk mengakses API backend
export const useApi = () => {
  // Mengambil konfigurasi aplikasi seperti alamat backend API
  const config = useRuntimeConfig()
  // Menentukan alamat dasar backend yang digunakan frontend
  const baseURL = config.public.apiBase || 'http://localhost:8080/api'

  // Menyiapkan header request dan token autentikasi
  const getHeaders = (customHeaders: Record<string, string> = {}) => {
    // Mengambil token login [GS] Game Store dari cookie
    const dukaToken = useCookie<string | null>('duka_token').value
    // Mengambil token lama untuk kompatibilitas akun sebelumnya
    const shopeeToken = useCookie<string | null>('shopee_token').value
    // Memilih token autentikasi yang tersedia
    const token = dukaToken || shopeeToken
    // Menyiapkan header request beserta header tambahan
    const headers: Record<string, string> = {
      ...customHeaders
    }
    // Menambahkan token Bearer untuk verifikasi pengguna
    if (token) {
      headers['Authorization'] = `Bearer ${token}`
    }
    return headers
  }

  // Mengirim request API dan menyesuaikan header berdasarkan jenis body
  const apiFetch = async <T>(endpoint: string, options: any = {}): Promise<T> => {
    // Membentuk URL lengkap dari endpoint API
    const url = `${baseURL}${endpoint.startsWith('/') ? endpoint : `/${endpoint}`}`
    return await $fetch<T>(url, {
      ...options,
      headers: getHeaders(options.headers || (options.body instanceof FormData ? {} : { 'Content-Type': 'application/json' }))
    })
  }

  const get = async <T>(endpoint: string, options: any = {}): Promise<T> => {
    return apiFetch<T>(endpoint, { ...options, method: 'GET' })
  }

  const post = async <T>(endpoint: string, body?: any, options: any = {}): Promise<T> => {
    return apiFetch<T>(endpoint, { ...options, method: 'POST', body })
  }

  const put = async <T>(endpoint: string, body?: any, options: any = {}): Promise<T> => {
    return apiFetch<T>(endpoint, { ...options, method: 'PUT', body })
  }

  const del = async <T>(endpoint: string, options: any = {}): Promise<T> => {
    return apiFetch<T>(endpoint, { ...options, method: 'DELETE' })
  }

  return {
    baseURL,
    apiFetch,
    getHeaders,
    get,
    post,
    put,
    delete: del
  }
}
