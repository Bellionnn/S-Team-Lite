<script setup lang="ts">
import { computed } from 'vue'
import type { ExploreGame } from '~/types/explore'
import { getGameBadgeKind } from '~/utils/explore'

const props = defineProps<{
  game?: Partial<ExploreGame> | null
}>()

const kind = computed(() => getGameBadgeKind(props.game as ExploreGame | null))
const label = computed(() => (kind.value === 'demo' ? 'DEMO' : kind.value === 'early-access' ? 'EARLY ACCESS' : ''))
</script>

<template>
  <span
    v-if="kind"
    class="game-ribbon"
    :class="`game-ribbon--${kind}`"
    :data-gs-ribbon="kind"
    :aria-label="label"
    role="img"
  >
    <span class="game-ribbon__text">{{ label }}</span>
  </span>
</template>

<style scoped>
.game-ribbon {
  position: absolute;
  top: 12px;
  left: -38px;
  z-index: 25;
  width: 148px;
  padding: 4px 0;
  transform: rotate(-45deg);
  transform-origin: center;
  text-align: center;
  pointer-events: none;
  user-select: none;
  color: #fff9ec;
  font-family: var(--gs-font-heading, 'Arial Narrow', Impact, sans-serif);
  font-weight: 900;
  font-size: 0.6rem;
  letter-spacing: 0.08em;
  line-height: 1.15;
  text-transform: uppercase;
  border-top: 2px solid #123b27;
  border-bottom: 2px solid #123b27;
  box-shadow: 0 2px 0 rgba(18, 59, 39, 0.35);
}
.game-ribbon--demo {
  background: #2f8f5b;
}
.game-ribbon--early-access {
  background: #1d6a46;
}
.game-ribbon__text {
  display: inline-block;
  white-space: nowrap;
}
</style>
