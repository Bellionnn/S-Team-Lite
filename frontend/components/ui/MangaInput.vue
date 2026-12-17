<script setup lang="ts">
// Mengatur nilai input dan atributnya
const props = withDefaults(defineProps<{
  modelValue?: string | number
  placeholder?: string
  type?: string
  disabled?: boolean
  name?: string
}>(), {
  modelValue: '',
  placeholder: '',
  type: 'text',
  disabled: false
})

const emit = defineEmits<{
  'update:modelValue': [value: string | number]
}>()
</script>

<template>
  <input
    :value="props.modelValue"
    :type="type"
    :name="name"
    :placeholder="placeholder"
    :disabled="disabled"
    class="manga-input"
    @input="emit('update:modelValue', ($event.target as HTMLInputElement).value)"
  />
</template>

<style scoped>
.manga-input {
  display: block;
  width: 100%;
  min-height: 42px;
  padding: 10px 13px;
  color: var(--gs-color-text);
  background: var(--gs-color-surface-raised);
  border: 1.5px solid var(--gs-color-border);
  border-radius: 0;
  font-family: Arial, sans-serif;
  font-size: 14px;
  transition: outline 0.15s ease, border-color 0.15s ease;
}

.manga-input::placeholder {
  color: var(--gs-color-text-muted);
}

.manga-input:focus {
  border-color: var(--gs-color-focus);
  outline: 2px double var(--gs-color-focus);
  outline-offset: 2px;
}

.manga-input:disabled {
  background: var(--gs-color-surface-raised);
  cursor: not-allowed;
  opacity: 0.7;
}
</style>