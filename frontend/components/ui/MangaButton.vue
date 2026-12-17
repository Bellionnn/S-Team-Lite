<script setup lang="ts">
// Mengatur tampilan dan kondisi tombol
withDefaults(defineProps<{
  variant?: 'primary' | 'secondary' | 'dark'
  disabled?: boolean
  type?: 'button' | 'submit' | 'reset'
}>(), {
  variant: 'primary',
  disabled: false,
  type: 'button'
})
</script>

<template>
  <button
    :type="type"
    :disabled="disabled"
    class="manga-button"
    :class="`manga-button--${variant}`"
  >
    <slot />
  </button>
</template>

<style scoped>
.manga-button {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  min-height: 40px;
  padding: 9px 20px;
  border: 1.5px solid var(--gs-color-border);
  clip-path: polygon(5% 0, 100% 0, 95% 100%, 0 100%);
  font-family: Impact, "Arial Black", sans-serif;
  letter-spacing: 0.04em;
  transition: background 0.18s ease, color 0.18s ease;
  cursor: pointer;
}

.manga-button--primary {
  color: var(--gs-color-text-on-accent);
  background: var(--gs-color-accent);
}

.manga-button--primary:hover:not(:disabled) {
  background: var(--gs-color-accent-hover);
}

.manga-button--secondary {
  color: var(--gs-color-text);
  background: var(--gs-color-surface-raised);
}

.manga-button--secondary:hover:not(:disabled) {
  background: var(--gs-color-surface-muted);
}

.manga-button--dark {
  color: var(--gs-color-text-on-accent);
  background: var(--gs-color-primary);
}

.manga-button--dark:hover:not(:disabled) {
  background: var(--gs-color-primary-hover);
}

.manga-button:disabled {
  opacity: 0.45;
  cursor: not-allowed;
}
</style>