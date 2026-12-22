export interface Toast {
  id: string
  type: 'success' | 'error' | 'info' | 'warning'
  message: string
  title?: string
  duration?: number
}

interface ToastTimerEntry {
  timerId: ReturnType<typeof setTimeout> | null
  remaining: number
  startedAt: number
  paused: boolean
  pauseCount: number
}

const toastTimers = new Map<string, ToastTimerEntry>()

export const useToast = () => {
  const toasts = useState<Toast[]>('global_toasts', () => [])

  const clearScheduledTimer = (entry: ToastTimerEntry) => {
    if (entry.timerId) {
      clearTimeout(entry.timerId)
      entry.timerId = null
    }
  }

  const remove = (id: string) => {
    const entry = toastTimers.get(id)
    if (entry) {
      clearScheduledTimer(entry)
      toastTimers.delete(id)
    }
    toasts.value = toasts.value.filter((t) => t.id !== id)
  }

  const schedule = (id: string) => {
    const entry = toastTimers.get(id)
    if (!entry || entry.paused) return
    if (entry.remaining <= 0) {
      remove(id)
      return
    }
    clearScheduledTimer(entry)
    entry.startedAt = Date.now()
    entry.timerId = setTimeout(() => {
      toastTimers.delete(id)
      remove(id)
    }, entry.remaining)
  }

  const pause = (id: string) => {
    const entry = toastTimers.get(id)
    if (!entry) return
    entry.pauseCount += 1
    if (entry.timerId) {
      entry.remaining = Math.max(0, entry.remaining - (Date.now() - entry.startedAt))
      clearScheduledTimer(entry)
    }
    entry.paused = true
  }

  const resume = (id: string) => {
    const entry = toastTimers.get(id)
    if (!entry || !entry.paused) return
    entry.pauseCount = Math.max(0, entry.pauseCount - 1)
    if (entry.pauseCount > 0) return
    entry.paused = false
    schedule(id)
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
      const entry: ToastTimerEntry = {
        timerId: null,
        remaining: duration,
        startedAt: 0,
        paused: false,
        pauseCount: 0
      }
      toastTimers.set(id, entry)
      schedule(id)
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
    pause,
    resume,
    showToast,
    success,
    error,
    warning,
    info
  }
}
