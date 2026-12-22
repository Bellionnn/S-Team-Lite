<script setup lang="ts">
import type { ExploreGame } from '~/types/explore'

withDefaults(defineProps<{
  games: ExploreGame[]
  loading?: boolean
  error?: string
  emptyTitle?: string
  emptyHint?: string
  skeletonCount?: number
}>(), {
  loading: false,
  error: '',
  emptyTitle: '',
  emptyHint: '',
  skeletonCount: 8
})

defineEmits<{ retry: [] }>()

const copy = useExploreCopy()
</script>

<template>
  <div data-testid="game-grid" :data-grid-state="loading ? 'loading' : error ? 'error' : games.length ? 'ready' : 'empty'">
    <div v-if="loading" class="explore-game-grid" role="status" :aria-label="copy.shared.loading">
      <div v-for="n in skeletonCount" :key="n" class="explore-skeleton-card">
        <div class="explore-skeleton explore-skeleton--media" />
        <div class="explore-skeleton explore-skeleton--line" />
        <div class="explore-skeleton explore-skeleton--short" />
      </div>
    </div>

    <div v-else-if="error" class="explore-panel explore-state explore-state--error" role="alert">
      <h3>{{ copy.shared.loadError }}</h3>
      <p>{{ error }}</p>
      <ComicButton variant="primary" size="sm" type="button" @click="$emit('retry')">{{ copy.shared.retry }}</ComicButton>
    </div>

    <TransitionGroup v-else-if="games.length" name="explore-grid" tag="div" class="explore-game-grid" appear>
      <ExploreGameCard
        v-for="(game, index) in games"
        :key="game.id"
        :game="game"
        :style="{ '--explore-index': index, '--explore-delay': `${index * 35}ms` }"
      />
    </TransitionGroup>

    <div v-else class="explore-panel explore-state" data-testid="empty-state">
      <h3>{{ emptyTitle || copy.shared.emptyTitle }}</h3>
      <p>{{ emptyHint || copy.shared.emptyHint }}</p>
      <slot name="empty-action" />
    </div>
  </div>
</template>
