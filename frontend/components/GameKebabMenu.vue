<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { navigateTo } from '#app'
import type { ExploreGame } from '~/types/explore'

const props = defineProps<{
  game: ExploreGame
}>()

const route = useRoute()
const { t } = useLanguage()
const { success: toastSuccess, error: toastError } = useToast()
const wishlistStore = useWishlistStore()

const open = ref(false)
const buttonRef = ref<HTMLElement | null>(null)
const panelRef = ref<HTMLElement | null>(null)
const panelStyle = ref<Record<string, string>>({})
const menuId = computed(() => `game-kebab-${props.game.id}`)
const wishlistLabel = computed(() =>
  wishlistStore.isInWishlist(props.game.id)
    ? t('gameDetail.onWishlist')
    : t('gameDetail.addToWishlist')
)

const positionPanel = () => {
  const button = buttonRef.value
  if (!button) return
  const rect = button.getBoundingClientRect()
  const width = panelRef.value?.offsetWidth || 176
  const height = panelRef.value?.offsetHeight || 0
  const margin = 8
  const left = Math.min(
    Math.max(margin, rect.right - width),
    Math.max(margin, window.innerWidth - width - margin)
  )
  let top = rect.bottom + 6
  if (height && top + height > window.innerHeight - margin) {
    top = Math.max(margin, rect.top - height - 6)
  }
  panelStyle.value = { top: `${Math.round(top)}px`, left: `${Math.round(left)}px` }
}

const onOutsideClick = (event: MouseEvent) => {
  const target = event.target as Node
  if (buttonRef.value?.contains(target) || panelRef.value?.contains(target)) return
  close(false)
}

const addListeners = () => {
  document.addEventListener('pointerdown', onOutsideClick)
  window.addEventListener('resize', positionPanel)
  window.addEventListener('scroll', positionPanel, true)
}

const removeListeners = () => {
  document.removeEventListener('pointerdown', onOutsideClick)
  window.removeEventListener('resize', positionPanel)
  window.removeEventListener('scroll', positionPanel, true)
}

const close = (restoreFocus = true) => {
  const wasOpen = open.value
  open.value = false
  removeListeners()
  if (wasOpen && restoreFocus) buttonRef.value?.focus()
}

const toggle = () => {
  if (open.value) {
    close()
    return
  }
  open.value = true
  addListeners()
  nextTick(() => {
    positionPanel()
    const first = panelRef.value?.querySelector<HTMLElement>('[role="menuitem"]')
    ;(first || panelRef.value || buttonRef.value)?.focus()
  })
}

const onPanelKeydown = (event: KeyboardEvent) => {
  if (event.key === 'Escape') {
    event.preventDefault()
    event.stopPropagation()
    close()
    return
  }

  const items = Array.from(panelRef.value?.querySelectorAll<HTMLElement>('[role="menuitem"]') || [])
  if (!items.length) return

  if (event.key === 'Tab') {
    event.preventDefault()
    const trigger = buttonRef.value
    close(false)
    if (!trigger) return
    const focusables = Array.from(
      document.querySelectorAll<HTMLElement>(
        'a[href], button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])'
      )
    ).filter(element => element.getClientRects().length > 0)
    const index = focusables.indexOf(trigger)
    const next = focusables[index + (event.shiftKey ? -1 : 1)]
    ;(next || trigger).focus()
    return
  }

  if (!['ArrowDown', 'ArrowUp', 'Home', 'End'].includes(event.key)) return
  event.preventDefault()
  const index = items.indexOf(document.activeElement as HTMLElement)
  let next = 0
  if (event.key === 'ArrowDown') next = index < 0 ? 0 : (index + 1) % items.length
  else if (event.key === 'ArrowUp') next = index < 0 ? items.length - 1 : (index - 1 + items.length) % items.length
  else if (event.key === 'End') next = items.length - 1
  items[next]?.focus()
}

const shareGame = async () => {
  const url = `${window.location.origin}/games/${props.game.slug}`
  if (navigator.share) {
    try {
      await navigator.share({ title: props.game.name, url })
      return
    } catch (error) {
      if ((error as DOMException)?.name === 'AbortError') return
    }
  }
  try {
    await navigator.clipboard.writeText(url)
    toastSuccess(t('wishlist.shareSuccess'))
  } catch {
    toastError(t('wishlist.shareError'))
  }
}

const toggleWishlist = () => {
  const payload = { ...props.game, currency: props.game.currency || 'IDR' }
  void wishlistStore.toggleWishlist(payload)
}

const select = (action: 'detail' | 'wishlist' | 'share') => {
  close()
  if (action === 'detail') {
    void navigateTo(`/games/${props.game.slug}`)
  } else if (action === 'wishlist') {
    toggleWishlist()
  } else {
    void shareGame()
  }
}

watch(() => route.fullPath, () => {
  if (open.value) close(false)
})

onBeforeUnmount(() => {
  close(false)
})
</script>

<template>
  <div class="game-kebab">
    <button
      ref="buttonRef"
      type="button"
      class="game-kebab__trigger"
      :aria-expanded="open"
      aria-haspopup="true"
      :aria-label="t('gameDetail.moreActions')"
      :aria-controls="menuId"
      data-kebab-trigger
      @click.stop.prevent="toggle"
      @keydown.escape="close()"
    >
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" aria-hidden="true">
        <circle cx="12" cy="12" r="1" />
        <circle cx="17" cy="12" r="1" />
        <circle cx="7" cy="12" r="1" />
      </svg>
    </button>

    <Teleport to="body">
      <Transition name="kebab-pop">
        <div
          v-if="open"
          ref="panelRef"
          :id="menuId"
          class="kebab-panel"
          :style="panelStyle"
          role="menu"
          tabindex="-1"
          @click.stop
          @keydown="onPanelKeydown"
        >
          <button type="button" role="menuitem" @click.stop.prevent="select('detail')">
            {{ t('library.viewDetails') }}
          </button>
          <button type="button" role="menuitem" @click.stop.prevent="select('wishlist')">
            {{ wishlistLabel }}
          </button>
          <button type="button" role="menuitem" @click.stop.prevent="select('share')">
            {{ t('wishlist.share') }}
          </button>
        </div>
      </Transition>
    </Teleport>
  </div>
</template>

<style scoped>
.game-kebab {
  position: absolute;
  right: 0.45rem;
  bottom: 0.45rem;
  z-index: 30;
}
.game-kebab__trigger {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 40px;
  height: 40px;
  padding: 0;
  border: 1.5px solid var(--gs-color-border);
  border-radius: 999px;
  background: var(--gs-color-surface-raised);
  color: var(--gs-color-text);
  box-shadow: 2px 2px 0 var(--gs-color-accent);
  cursor: pointer;
  transition:
    transform 160ms var(--gs-ease-spring, cubic-bezier(0.34, 1.56, 0.64, 1)),
    background-color 160ms ease,
    color 160ms ease;
}
.game-kebab__trigger svg {
  width: 18px;
  height: 18px;
}
.game-kebab__trigger:hover {
  background: var(--gs-color-accent);
  color: var(--gs-color-text-on-accent);
  transform: translateY(-1px);
}
.game-kebab__trigger:active {
  transform: translateY(1px) scale(0.96);
}
.game-kebab__trigger:focus-visible {
  outline: 2px solid var(--gs-color-focus);
  outline-offset: 2px;
}
@media (hover: none) and (pointer: coarse) {
  .game-kebab__trigger {
    width: 44px;
    height: 44px;
  }
}

.kebab-panel {
  position: fixed;
  z-index: 900;
  min-width: 176px;
  max-width: calc(100vw - 16px);
  padding: 6px 0;
  border: 1px solid var(--gs-color-border);
  border-radius: var(--gs-radius-btn);
  background: var(--gs-color-surface-raised);
  box-shadow: 0 6px 16px rgba(42, 43, 46, 0.16);
  color: var(--gs-color-text);
  outline: none;
}
.kebab-panel [role='menuitem'] {
  display: flex;
  align-items: center;
  width: 100%;
  min-height: 44px;
  padding: 0 14px;
  border: 0;
  background: transparent;
  color: var(--gs-color-text);
  font-size: 12px;
  font-weight: 700;
  text-align: left;
  cursor: pointer;
}
.kebab-panel [role='menuitem']:hover,
.kebab-panel [role='menuitem']:focus-visible {
  background: var(--gs-color-surface-muted);
  color: var(--gs-color-accent-hover);
  outline: 2px solid var(--gs-color-focus);
  outline-offset: -2px;
}

.kebab-pop-enter-active,
.kebab-pop-leave-active {
  transition:
    opacity 120ms ease,
    transform 160ms var(--gs-ease-spring, cubic-bezier(0.34, 1.56, 0.64, 1));
}
.kebab-pop-enter-from,
.kebab-pop-leave-to {
  opacity: 0;
  transform: translateY(-6px) scale(0.97);
}
.kebab-pop-leave-to {
  pointer-events: none;
}

@media (prefers-reduced-motion: reduce) {
  .game-kebab__trigger,
  .kebab-pop-enter-active,
  .kebab-pop-leave-active {
    transition: none;
  }
  .game-kebab__trigger:hover,
  .game-kebab__trigger:active,
  .kebab-pop-enter-from,
  .kebab-pop-leave-to {
    transform: none;
  }
}
</style>
