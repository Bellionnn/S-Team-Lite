<template>
  <div aria-live="polite" class="fixed top-5 right-0 sm:right-5 z-[99999] flex flex-col gap-2.5 max-w-sm w-full px-4 sm:px-0 pointer-events-none">
    <TransitionGroup
      enter-active-class="toast-enter-active"
      enter-from-class="toast-enter-from"
      enter-to-class="toast-enter-to"
      move-class="toast-move"
      leave-active-class="toast-leave-active"
      leave-from-class="toast-leave-from"
      leave-to-class="toast-leave-to"
    >
      <div
        v-for="toast in toasts"
        :key="toast.id"
        class="pointer-events-auto bg-[var(--gs-color-surface-raised)] border border-[var(--gs-color-border)] rounded-lg shadow-xl overflow-hidden flex items-start gap-3 p-3.5 relative transition-colors duration-150 text-[var(--gs-color-text)]"
        :class="getToastBorder(toast.type)"
        @pointerenter="pause(toast.id)"
        @pointerleave="resume(toast.id)"
        @focusin="onToastFocusIn(toast.id, $event)"
        @focusout="onToastFocusOut(toast.id, $event)"
      >
        <!-- Icon -->
        <div class="flex-shrink-0 mt-0.5">
          <!-- Success -->
          <div
            v-if="toast.type === 'success'"
            class="w-7 h-7 rounded-full bg-[var(--gs-color-surface-raised)] text-[var(--gs-color-primary)] flex items-center justify-center"
          >
            <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2.5" d="M5 13l4 4L19 7"></path>
            </svg>
          </div>

          <!-- Error -->
          <div
            v-else-if="toast.type === 'error'"
            class="w-7 h-7 rounded-full bg-[var(--gs-color-accent)] text-[var(--gs-color-text-on-accent)] flex items-center justify-center"
          >
            <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2.5" d="M6 18L18 6M6 6l12 12"></path>
            </svg>
          </div>

          <!-- Warning -->
          <div
            v-else-if="toast.type === 'warning'"
            class="w-7 h-7 rounded-full bg-[var(--gs-color-warning)] text-[var(--gs-color-text-on-accent)] flex items-center justify-center"
          >
            <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2.5" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z"></path>
            </svg>
          </div>

          <!-- Info / [GS] Game Store -->
          <div
            v-else
            class="w-7 h-7 rounded-full bg-[var(--gs-color-primary)] text-[var(--gs-color-text-on-accent)] flex items-center justify-center"
          >
            <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2.5" d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"></path>
            </svg>
          </div>
        </div>

        <!-- Content -->
        <div class="flex-1 pr-2">
          <h4
            v-if="toast.title"
            class="text-xs font-bold text-[var(--gs-color-text)] mb-0.5"
          >
            {{ toast.title }}
          </h4>
          <p class="text-xs text-[var(--gs-color-text-muted)] whitespace-pre-line leading-relaxed">
            {{ toast.message }}
          </p>
        </div>

        <!-- Dismiss Button -->
        <button
          @click="remove(toast.id)"
          class="flex-shrink-0 text-[var(--gs-color-text-muted)] hover:text-[var(--gs-color-text)] transition p-1 rounded hover:bg-[var(--gs-color-surface-muted)]"
          :title="t('orders.close')"
          :aria-label="t('orders.close')"
        >
          <svg class="w-3.5 h-3.5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12"></path>
          </svg>
        </button>
      </div>
    </TransitionGroup>
  </div>
</template>

<script setup lang="ts">
import { useToast } from '~/composables/useToast'

const { toasts, remove, pause, resume } = useToast()
const { t } = useLanguage()

const onToastFocusIn = (id: string, event: FocusEvent) => {
  const root = event.currentTarget as HTMLElement | null
  const previous = event.relatedTarget as Node | null
  if (root && previous && root.contains(previous)) return
  pause(id)
}

const onToastFocusOut = (id: string, event: FocusEvent) => {
  const root = event.currentTarget as HTMLElement | null
  const next = event.relatedTarget as Node | null
  if (root && next && root.contains(next)) return
  resume(id)
}

onBeforeUnmount(() => {
  for (const toast of [...toasts.value]) remove(toast.id)
})

const getToastBorder = (type: string) => {
  switch (type) {
    case 'success':
      return 'border-[var(--gs-color-border)] border-l-4 border-l-[var(--gs-color-primary)]'
    case 'error':
      return 'border-[var(--gs-color-border)] border-l-4 border-l-[var(--gs-color-accent)]'
    case 'warning':
      return 'border-[var(--gs-color-border)] border-l-4 border-l-[var(--gs-color-warning)]'
    default:
      return 'border-[var(--gs-color-border)] border-l-4 border-l-[var(--gs-color-primary)]'
  }
}
</script>

<style>
.toast-enter-active {
  transition: opacity 180ms ease, transform 240ms var(--gs-ease, cubic-bezier(0.22, 1, 0.36, 1));
}
.toast-enter-from {
  opacity: 0;
  transform: translateY(8px) scale(0.98);
}
.toast-enter-to {
  opacity: 1;
  transform: translateY(0) scale(1);
}
.toast-leave-active {
  transition: opacity 160ms ease, transform 160ms ease;
}
.toast-leave-from {
  opacity: 1;
  transform: translateY(0) scale(1);
}
.toast-leave-to {
  opacity: 0;
  transform: translateY(-6px) scale(0.96);
}
.toast-move {
  transition: transform 220ms var(--gs-ease, cubic-bezier(0.22, 1, 0.36, 1));
}
@media (prefers-reduced-motion: reduce) {
  .toast-enter-active,
  .toast-leave-active,
  .toast-move {
    transition: none;
  }
  .toast-enter-from,
  .toast-leave-to {
    transform: none;
  }
}
</style>
