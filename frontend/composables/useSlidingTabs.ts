import { nextTick, onBeforeUnmount, onMounted, ref, watch, type ComputedRef, type Ref } from 'vue'

type TabActive = Ref<string> | ComputedRef<string>
type TabIndicatorMode = 'pill' | 'underline'

export const useSlidingTabs = (
  groupRef: Ref<HTMLElement | null>,
  active: TabActive,
  mode: TabIndicatorMode = 'pill'
) => {
  const indicatorStyle = ref<Record<string, string>>({})
  let frame = 0
  let resizeObserver: ResizeObserver | null = null
  let observedButton: HTMLElement | null = null

  const getActiveButton = () =>
    groupRef.value?.querySelector<HTMLElement>('button.is-active, button[aria-pressed="true"]') ?? null

  const update = async () => {
    if (!import.meta.client) return

    await nextTick()
    const group = groupRef.value
    if (!group) return

    const activeButton = getActiveButton()

    if (!activeButton) {
      indicatorStyle.value = {
        '--tab-indicator-opacity': '0'
      }
      return
    }

    const groupRect = group.getBoundingClientRect()
    const tabRect = activeButton.getBoundingClientRect()
    const isUnderline = mode === 'underline'

    indicatorStyle.value = {
      '--tab-indicator-opacity': '1',
      '--tab-indicator-left': `${tabRect.left - groupRect.left}px`,
      '--tab-indicator-top': `${isUnderline ? tabRect.bottom - groupRect.top - 2 : tabRect.top - groupRect.top}px`,
      '--tab-indicator-width': `${tabRect.width}px`,
      '--tab-indicator-height': isUnderline ? '2px' : `${tabRect.height}px`
    }
  }

  const schedule = () => {
    if (!import.meta.client) return

    if (frame) cancelAnimationFrame(frame)
    frame = requestAnimationFrame(() => {
      frame = 0
      void update()
    })
  }

  const observeActiveButton = () => {
    if (!import.meta.client || !resizeObserver) return
    const activeButton = getActiveButton()
    if (activeButton === observedButton) return
    if (observedButton) {
      try {
        resizeObserver.unobserve(observedButton)
      } catch {}
    }
    observedButton = activeButton
    if (observedButton) {
      try {
        resizeObserver.observe(observedButton)
      } catch {}
    }
  }

  const observeGroup = () => {
    if (!import.meta.client || typeof ResizeObserver === 'undefined') return
    resizeObserver?.disconnect()
    observedButton = null
    if (!resizeObserver) resizeObserver = new ResizeObserver(schedule)
    if (groupRef.value) resizeObserver.observe(groupRef.value)
    observeActiveButton()
  }

  watch(active, () => {
    void nextTick(observeActiveButton)
    schedule()
  }, { immediate: true })

  watch(groupRef, () => {
    observeGroup()
    schedule()
  })

  onMounted(() => {
    observeGroup()
    schedule()
    window.addEventListener('resize', schedule)
    window.addEventListener('orientationchange', schedule)
    document.fonts?.ready.then(schedule).catch(() => {})
  })

  onBeforeUnmount(() => {
    if (frame) cancelAnimationFrame(frame)
    resizeObserver?.disconnect()
    resizeObserver = null
    observedButton = null
    window.removeEventListener('resize', schedule)
    window.removeEventListener('orientationchange', schedule)
  })

  return { indicatorStyle }
}
