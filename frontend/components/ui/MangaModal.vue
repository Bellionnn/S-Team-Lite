<script setup lang="ts">
// Mengatur visibilitas modal dan event penutupan
defineProps<{
  modelValue: boolean
  title?: string
}>()

const emit = defineEmits<{
  'update:modelValue': [value: boolean]
  close: []
}>()

// Menutup modal melalui event ke halaman pemanggil
const closeModal = () => {
  emit('update:modelValue', false)
  emit('close')
}
</script>

<template>
  <Teleport to="body">
    <Transition name="manga-modal">
      <div
        v-if="modelValue"
        class="manga-modal-backdrop"
        @click.self="closeModal"
        @keydown.esc="closeModal"
      >
        <section
          class="manga-modal-panel"
          role="dialog"
          aria-modal="true"
          :aria-label="title || 'Dialog'"
        >
          <header class="manga-modal-header">
            <h2>{{ title }}</h2>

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
  transition: transform 0.18s ease;
}

.manga-modal-enter-from,
.manga-modal-leave-to {
  opacity: 0;
}

.manga-modal-enter-from .manga-modal-panel,
.manga-modal-leave-to .manga-modal-panel {
  transform: translateY(12px);
}
</style>