export const useApi = () => {
  const config = useRuntimeConfig()
  const baseURL = config.public.apiBase || 'http://localhost:8080/api'

  const getHeaders = (customHeaders: Record<string, string> = {}) => {
    const dukaToken = useCookie<string | null>('duka_token').value
    const shopeeToken = useCookie<string | null>('shopee_token').value
    const token = dukaToken || shopeeToken
    const headers: Record<string, string> = {
      'Content-Type': 'application/json',
      ...customHeaders
    }
    if (token) {
      headers['Authorization'] = `Bearer ${token}`
    }
    return headers
  }

  const apiFetch = async <T>(endpoint: string, options: any = {}): Promise<T> => {
    const url = `${baseURL}${endpoint.startsWith('/') ? endpoint : `/${endpoint}`}`
    return await $fetch<T>(url, {
      ...options,
      headers: getHeaders(options.headers || {})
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
