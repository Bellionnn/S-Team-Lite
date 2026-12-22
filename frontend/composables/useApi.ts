// Menyediakan fungsi utama untuk mengakses API backend
export const useApi = () => {
  // Mengambil konfigurasi aplikasi seperti alamat backend API
  const config = useRuntimeConfig()
  // Menentukan alamat dasar backend yang digunakan frontend
  const baseURL = config.public.apiBase || '/api'

  // Saat SSR, teruskan cookie request masuk ke API backend melalui Nitro.
  const requestFetch = import.meta.server ? useRequestFetch() : $fetch

  // Metode yang mengubah state dan memerlukan token CSRF
  const STATE_CHANGING_METHODS = new Set(['POST', 'PUT', 'PATCH', 'DELETE'])

  let csrfTokenCache: string | null = null
  let csrfPromise: Promise<string | null> | null = null

  const readCsrfCookie = (): string | null => {
    if (import.meta.client) {
      const match = document.cookie.match(/(?:^|;\s*)XSRF-TOKEN=([^;]+)/)
      return match ? decodeURIComponent(match[1] ?? '') : null
    }
    try {
      return useCookie<string | null>('XSRF-TOKEN').value || null
    } catch {
      return null
    }
  }

  const ensureCsrfToken = async (force = false): Promise<string | null> => {
    if (force) {
      csrfTokenCache = null
    }
    const fromCookie = readCsrfCookie()
    if (fromCookie) {
      csrfTokenCache = fromCookie
      return fromCookie
    }
    if (csrfTokenCache && !force) return csrfTokenCache
    if (csrfPromise) return csrfPromise

    csrfPromise = (async () => {
      try {
        const res: any = await requestFetch(`${baseURL}/auth/csrf-token`, {
          method: 'GET',
          credentials: 'include'
        })
        const token =
          (typeof res?.csrf_token === 'string' && res.csrf_token) ||
          readCsrfCookie() ||
          null
        csrfTokenCache = token
        return token
      } catch {
        return null
      } finally {
        csrfPromise = null
      }
    })()

    return csrfPromise
  }

  // Menyiapkan header request; tidak ada token sesi yang dibaca JavaScript.
  const getHeaders = async (
    customHeaders: Record<string, string> = {},
    method = 'GET'
  ) => {
    const headers: Record<string, string> = { ...customHeaders }
    if (STATE_CHANGING_METHODS.has(method.toUpperCase())) {
      const xsrfToken = await ensureCsrfToken()
      if (xsrfToken) {
        headers['X-CSRF-Token'] = xsrfToken
      }
    }
    return headers
  }

  // Mengirim request API dengan cookie sesi HttpOnly + header CSRF.
  const apiFetch = async <T>(endpoint: string, options: any = {}): Promise<T> => {
    const url = `${baseURL}${endpoint.startsWith('/') ? endpoint : `/${endpoint}`}`
    const method = (options.method || 'GET').toUpperCase()
    const defaultHeaders =
      options.body instanceof FormData ? {} : { 'Content-Type': 'application/json' }

    const send = async (headers: Record<string, string>) => {
      return await requestFetch<T>(url, {
        ...options,
        method,
        credentials: 'include',
        headers
      })
    }

    const headers = await getHeaders({ ...defaultHeaders, ...(options.headers || {}) }, method)
    try {
      return await send(headers)
    } catch (err: any) {
      const status = err?.statusCode || err?.status
      if (status === 403 && STATE_CHANGING_METHODS.has(method)) {
        const message = String(err?.data?.error || err?.data?.message || '')
        if (/csrf/i.test(message)) {
          const refreshed = await ensureCsrfToken(true)
          if (refreshed) {
            return await send({ ...headers, 'X-CSRF-Token': refreshed })
          }
        }
      }
      throw err
    }
  }

  const get = async <T>(endpoint: string, options: any = {}) => {
    return apiFetch<T>(endpoint, { ...options, method: 'GET' })
  }

  const post = async <T>(endpoint: string, body?: any, options: any = {}) => {
    return apiFetch<T>(endpoint, { ...options, method: 'POST', body })
  }

  const put = async <T>(endpoint: string, body?: any, options: any = {}) => {
    return apiFetch<T>(endpoint, { ...options, method: 'PUT', body })
  }

  const del = async <T>(endpoint: string, options: any = {}) => {
    return apiFetch<T>(endpoint, { ...options, method: 'DELETE' })
  }

  return {
    baseURL,
    apiFetch,
    ensureCsrfToken,
    getHeaders,
    get,
    post,
    put,
    delete: del
  }
}
