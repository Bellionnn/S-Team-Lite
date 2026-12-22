import { nextTick, onBeforeUnmount, watch, type Ref } from 'vue'

export function useDialogFocus(
  isOpen: Ref<boolean>,
  panel: Ref<HTMLElement | null>,
  onClose: () => void
) {
  let previouslyFocused: HTMLElement | null = null
  let previousOverflow = ''
  let wasOpen = false
  let keyHandler: ((event: KeyboardEvent) => void) | null = null

  const getFocusable = () => {
    if (!panel.value) return []
    return Array.from(
      panel.value.querySelectorAll<HTMLElement>(
        'a[href], button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])'
      )
    )
  }

  const onKeydown = (event: KeyboardEvent) => {
    if (event.key === 'Escape') {
      event.preventDefault()
      event.stopPropagation()
      onClose()
      return
    }

    if (event.key !== 'Tab') return

    const focusable = getFocusable()
    if (focusable.length === 0) {
      event.preventDefault()
      panel.value?.focus()
      return
    }

    const first = focusable[0]
    const last = focusable[focusable.length - 1]
    const active = document.activeElement

    if (event.shiftKey) {
      if (active === panel.value || active === first || !panel.value?.contains(active)) {
        event.preventDefault()
        last.focus()
      }
    } else if (active === last || !panel.value?.contains(active)) {
      event.preventDefault()
      first.focus()
    }
  }

  watch(isOpen, async (open) => {
    if (!import.meta.client) return

    if (open) {
      wasOpen = true
      previouslyFocused = document.activeElement instanceof HTMLElement ? document.activeElement : null
      previousOverflow = document.body.style.overflow
      document.body.style.overflow = 'hidden'
      keyHandler = onKeydown
      document.addEventListener('keydown', keyHandler)
      await nextTick()
      const target = getFocusable()[0] ?? panel.value
      target?.focus()
    } else if (wasOpen) {
      if (keyHandler) {
        document.removeEventListener('keydown', keyHandler)
        keyHandler = null
      }
      document.body.style.overflow = previousOverflow
      previouslyFocused?.focus()
      previouslyFocused = null
      wasOpen = false
    }
  }, { immediate: true })

  onBeforeUnmount(() => {
    if (!import.meta.client) return
    if (keyHandler) {
      document.removeEventListener('keydown', keyHandler)
      keyHandler = null
    }
    if (wasOpen) document.body.style.overflow = previousOverflow
  })
}