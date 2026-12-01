export interface Toast {
  id: string
  type: 'success' | 'error' | 'info' | 'warning'
  message: string
  title?: string
  duration?: number
}

export const useToast = () => {
  const toasts = useState<Toast[]>('global_toasts', () => [])

  const remove = (id: string) => {
    toasts.value = toasts.value.filter((t) => t.id !== id)
  }

  const add = (toast: Omit<Toast, 'id'>) => {
    const id = Math.random().toString(36).substring(2, 9)
    const duration = toast.duration ?? 4000
    const newToast: Toast = {
      ...toast,
      id,
      duration
    }
    toasts.value.push(newToast)

    if (duration > 0) {
      setTimeout(() => {
        remove(id)
      }, duration)
    }
    return id
  }

  const showToast = (message: string, type: 'success' | 'error' | 'info' | 'warning' = 'info', title?: string, duration?: number) => {
    return add({ type, message, title, duration })
  }

  const success = (message: string, title?: string, duration?: number) => {
    return add({ type: 'success', message, title, duration })
  }

  const error = (message: string, title?: string, duration?: number) => {
    return add({ type: 'error', message, title, duration })
  }

  const warning = (message: string, title?: string, duration?: number) => {
    return add({ type: 'warning', message, title, duration })
  }

  const info = (message: string, title?: string, duration?: number) => {
    return add({ type: 'info', message, title, duration })
  }

  return {
    toasts,
    add,
    remove,
    showToast,
    success,
    error,
    warning,
    info
  }
}
