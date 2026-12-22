<script setup lang="ts">
import { nextTick, onBeforeUnmount, ref, useId, watch } from 'vue'

// Mengatur visibilitas modal dan event penutupan
const props = defineProps<{
  modelValue: boolean
  title?: string
}>()

const emit = defineEmits<{
  'update:modelValue': [value: boolean]
  close: []
}>()

const panel = ref<HTMLElement | null>(null)
const titleId = useId()
const previouslyFocused = ref<HTMLElement | null>(null)
let previousOverflow = ''
let isOpen = false

const closeModal = () => {
  emit('update:modelValue', false)
  emit('close')
}

const getFocusable = (): HTMLElement[] => {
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
    closeModal()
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

const openModal = () => {
  if (isOpen) return
  isOpen = true
  previouslyFocused.value = document.activeElement instanceof HTMLElement ? document.activeElement : null
  document.addEventListener('keydown', onKeydown)
  previousOverflow = document.body.style.overflow
  document.body.style.overflow = 'hidden'

  nextTick(() => {
    const target = getFocusable()[0] ?? panel.value
    target?.focus()
  })
}

const closeModalState = () => {
  if (!isOpen) return
  isOpen = false
  document.removeEventListener('keydown', onKeydown)
  document.body.style.overflow = previousOverflow
  const restoreTarget = previouslyFocused.value
  previouslyFocused.value = null
  if (restoreTarget?.isConnected) restoreTarget.focus()
}

watch(
  () => props.modelValue,
  (open) => {
    if (!import.meta.client) return
    if (open) openModal()
    else closeModalState()
  },
  { immediate: true }
)

onBeforeUnmount(() => {
  if (!import.meta.client) return
  document.removeEventListener('keydown', onKeydown)
  if (isOpen) {
    isOpen = false
    document.body.style.overflow = previousOverflow
  }
})
</script>

<template>
  <Teleport to="body">
    <Transition name="manga-modal">
      <div
        v-if="modelValue"
        class="manga-modal-backdrop"
        @click.self="closeModal"
      >
        <section
          class="manga-modal-panel"
          ref="panel"
          role="dialog"
          aria-modal="true"
          :aria-labelledby="title ? titleId : undefined"
          :aria-label="title ? undefined : 'Dialog'"
          tabindex="-1"
        >
          <header class="manga-modal-header">
            <h2 v-if="title" :id="titleId">{{ title }}</h2>

            <button
              type="button"
              class="manga-modal-close"
              aria-label="Tutup"
              @click="closeModal"
            >
              &#215;
            </button>
          </header>

          <div class="manga-modal-content">
            <slot />
          </div>

          <footer v-if="$slots.footer" class="manga-modal-footer">
            <slot name="footer" />
          </footer>
        </section>
      </div>
    </Transition>
  </Teleport>
</template>

<style scoped>
.manga-modal-backdrop {
  position: fixed;
  inset: 0;
  z-index: 1000;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 20px;
  overflow-y: auto;
  background-color: rgba(18, 18, 18, 0.78);
  background-image: radial-gradient(
    rgba(255, 255, 255, 0.22) 0.8px,
    transparent 0.8px
  );
  background-size: 7px 7px;
}

.manga-modal-panel {
  width: 100%;
  max-width: 560px;
  max-height: calc(100vh - 40px);
  overflow-y: auto;
  color: var(--gs-color-text);
  background: var(--gs-color-surface-raised);
  border: 2px solid var(--gs-color-border);
  outline: 1px solid var(--gs-color-text);
  outline-offset: 3px;
  clip-path: polygon(2% 0, 100% 0, 100% 97%, 97% 100%, 0 100%, 0 3%);
}

.manga-modal-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 15px 20px;
  color: var(--gs-color-text-on-accent);
  background: var(--gs-color-primary);
}

.manga-modal-header h2 {
  margin: 0;
  font-family: Impact, "Arial Black", sans-serif;
  font-size: 20px;
  letter-spacing: 0.04em;
}

.manga-modal-close {
  width: 32px;
  height: 32px;
  color: var(--gs-color-text-on-accent);
  background: var(--gs-color-accent);
  border: 1px solid var(--gs-color-text-on-accent);
  font-size: 23px;
  line-height: 1;
  cursor: pointer;
}

.manga-modal-close:hover {
  background: var(--gs-color-accent-hover);
}

.manga-modal-content {
  padding: 22px;
}

.manga-modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
  padding: 14px 22px;
  border-top: 1px solid var(--gs-color-border);
  background: var(--gs-color-surface-raised);
}

.manga-modal-enter-active,
.manga-modal-leave-active {
  transition: opacity 0.18s ease;
}

.manga-modal-enter-active .manga-modal-panel,
.manga-modal-leave-active .manga-modal-panel {
  transition: transform 0.22s var(--gs-ease-spring, cubic-bezier(0.34, 1.56, 0.64, 1));
}

.manga-modal-enter-from,
.manga-modal-leave-to {
  opacity: 0;
}

.manga-modal-enter-from .manga-modal-panel,
.manga-modal-leave-to .manga-modal-panel {
  transform: translateY(12px);
}

@media (prefers-reduced-motion: reduce) {
  .manga-modal-enter-active,
  .manga-modal-leave-active {
    transition: none;
  }
  .manga-modal-enter-active .manga-modal-panel,
  .manga-modal-leave-active .manga-modal-panel {
    transition: none;
  }
  .manga-modal-enter-from,
  .manga-modal-leave-to,
  .manga-modal-enter-from .manga-modal-panel,
  .manga-modal-leave-to .manga-modal-panel {
    transform: none;
  }
}
</style>