import { onScopeDispose } from 'vue'

let listeners = 0
let handler: ((event: KeyboardEvent) => void) | null = null

const onKeydown = (event: KeyboardEvent) => {
  const target = event.target as HTMLElement | null
  if (!target) return

  const group = target.closest('.explore-tabs, .catalog-tabs')
  if (!group) return

  const keys = ['ArrowRight', 'ArrowDown', 'ArrowLeft', 'ArrowUp', 'Home', 'End']
  if (!keys.includes(event.key)) return

  const tabs = Array.from(group.querySelectorAll<HTMLElement>('button'))
  if (tabs.length === 0) return

  const current = tabs.indexOf(document.activeElement as HTMLElement)
  if (current === -1) return

  let next = current
  if (event.key === 'ArrowRight' || event.key === 'ArrowDown') next = (current + 1) % tabs.length
  else if (event.key === 'ArrowLeft' || event.key === 'ArrowUp') next = (current - 1 + tabs.length) % tabs.length
  else if (event.key === 'Home') next = 0
  else if (event.key === 'End') next = tabs.length - 1

  event.preventDefault()
  tabs[next]?.focus()
  tabs[next]?.click()
}

export const useTabKeyboard = () => {
  if (!import.meta.client) return

  listeners += 1
  if (listeners === 1) {
    handler = onKeydown
    document.addEventListener('keydown', handler)
  }

  onScopeDispose(() => {
    listeners -= 1
    if (listeners === 0 && handler) {
      document.removeEventListener('keydown', handler)
      handler = null
    }
  })
}