<script setup lang="ts">
import { computed } from 'vue'

const props = defineProps<{
  page: number
  totalPages: number
}>()

const emit = defineEmits<{ change: [page: number] }>()
const copy = useExploreCopy()
const label = computed(() => copy.value.shared.pageOf.replace('{page}', String(props.page)).replace('{total}', String(props.totalPages)))
</script>

<template>
  <nav v-if="totalPages > 1" class="explore-pagination" aria-label="Pagination" data-testid="pagination">
    <ComicButton variant="cream" size="sm" type="button" :disabled="page <= 1" @click="emit('change', page - 1)">
      {{ copy.shared.previous }}
    </ComicButton>
    <span class="explore-pagination__info">{{ label }}</span>
    <ComicButton variant="primary" size="sm" type="button" :disabled="page >= totalPages" @click="emit('change', page + 1)">
      {{ copy.shared.next }}
    </ComicButton>
  </nav>
</template>
