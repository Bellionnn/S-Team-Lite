<template>
  <div aria-live="polite" class="fixed top-5 right-0 sm:right-5 z-[99999] flex flex-col gap-2.5 max-w-sm w-full px-4 sm:px-0 pointer-events-none">
    <TransitionGroup
      enter-active-class="transform ease-out duration-300 transition"
      enter-from-class="translate-y-2 opacity-0 sm:translate-y-0 sm:translate-x-4"
      enter-to-class="translate-y-0 opacity-100 sm:translate-x-0"
      leave-active-class="transition ease-in duration-200"
      leave-from-class="opacity-100"
      leave-to-class="opacity-0 scale-95"
    >
      <div
        v-for="toast in toasts"
        :key="toast.id"
        class="pointer-events-auto bg-white rounded-lg shadow-xl border overflow-hidden flex items-start gap-3 p-3.5 relative transition-all"
        :class="getToastBorder(toast.type)"
      >
        <!-- Icon -->
        <div class="flex-shrink-0 mt-0.5">
          <!-- Success -->
          <div
            v-if="toast.type === 'success'"
            class="w-7 h-7 rounded-full bg-emerald-50 text-emerald-600 flex items-center justify-center"
          >
            <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2.5" d="M5 13l4 4L19 7"></path>
            </svg>
          </div>

          <!-- Error -->
          <div
            v-else-if="toast.type === 'error'"
            class="w-7 h-7 rounded-full bg-red-50 text-red-600 flex items-center justify-center"
          >
            <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2.5" d="M6 18L18 6M6 6l12 12"></path>
            </svg>
          </div>

          <!-- Warning -->
          <div
            v-else-if="toast.type === 'warning'"
            class="w-7 h-7 rounded-full bg-amber-50 text-amber-600 flex items-center justify-center"
          >
            <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2.5" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z"></path>
            </svg>
          </div>

          <!-- Info / [GS] Game Store -->
          <div
            v-else
            class="w-7 h-7 rounded-full bg-blue-50 text-[#233a95] flex items-center justify-center"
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
            class="text-xs font-bold text-gray-900 mb-0.5"
          >
            {{ toast.title }}
          </h4>
          <p class="text-xs text-gray-700 whitespace-pre-line leading-relaxed">
            {{ toast.message }}
          </p>
        </div>

        <!-- Dismiss Button -->
        <button
          @click="remove(toast.id)"
          class="flex-shrink-0 text-gray-400 hover:text-gray-600 transition p-1 rounded hover:bg-gray-100"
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

const { toasts, remove } = useToast()
const { t } = useLanguage()

const getToastBorder = (type: string) => {
  switch (type) {
    case 'success':
      return 'border-emerald-200 border-l-4 border-l-emerald-500'
    case 'error':
      return 'border-red-200 border-l-4 border-l-red-500'
    case 'warning':
      return 'border-amber-200 border-l-4 border-l-amber-500'
    default:
      return 'border-blue-200 border-l-4 border-l-[#233a95]'
  }
}
</script>
