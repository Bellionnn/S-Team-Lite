<script setup lang="ts">
withDefaults(defineProps<{ color?: string; textColor?: string }>(), { color: "var(--gs-color-accent)", textColor: "var(--gs-color-text-on-accent)" })
</script>
<template>
  <div class="burst-shape" aria-hidden="false">
    <svg viewBox="0 0 200 200" aria-hidden="true" focusable="false">
      <polygon points="100,2 116,34 148,14 156,48 190,38 186,74 198,96 172,116 184,148 150,154 148,190 116,168 96,196 78,166 44,182 46,146 10,140 30,112 6,88 36,72 20,40 54,48 62,12 84,36" :fill="color" stroke="var(--gs-charcoal)" stroke-width="2" stroke-linejoin="round" />
    </svg>
    <div class="burst-shape__label" :style="{ color: textColor }"><slot /></div>
  </div>
</template>
<style scoped>
.burst-shape { position: relative; display: inline-grid; place-items: center; width: 100%; aspect-ratio: 1; }
.burst-shape svg { width: 100%; height: 100%; filter: drop-shadow(1.5px 1.5px 0 rgba(42, 43, 46, 0.55)); }
.burst-shape__label { position: absolute; inset: 0; display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 0.1rem; padding: 18%; text-align: center; transform: rotate(-3deg); font-family: var(--gs-font-display, Impact, "Arial Black", sans-serif); text-transform: uppercase; line-height: 1.05; }
</style>