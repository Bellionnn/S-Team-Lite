<script setup lang="ts">
withDefaults(defineProps<{ halftone?: boolean }>(), { halftone: true })
</script>
<template>
  <article class="halftone-card" :class="{ 'halftone-card--texture': halftone }">
    <div v-if="$slots.media" class="halftone-card__media"><slot name="media" /></div>
    <div class="halftone-card__body"><slot /></div>
    <div v-if="$slots.footer" class="halftone-card__footer"><slot name="footer" /></div>
  </article>
</template>
<style scoped>
.halftone-card {
  --gs-ht-x: 8px; --gs-ht-y: 8px;
  position: relative; isolation: isolate;
  background: var(--gs-color-surface);
  border: 1px solid var(--gs-color-border);
  border-radius: var(--gs-radius-card, 14px 20px 14px 22px / 20px 14px 22px 16px);
  color: var(--gs-color-text);
  transition: transform var(--gs-dur-med, 280ms) var(--gs-ease, cubic-bezier(0.22, 1, 0.36, 1)), border-color var(--gs-dur-med, 280ms), --gs-ht-x var(--gs-dur-med, 280ms) var(--gs-ease, ease), --gs-ht-y var(--gs-dur-med, 280ms) var(--gs-ease, ease);
}
.halftone-card--texture::before {
  content: ""; position: absolute;
  inset: 0 calc(var(--gs-ht-x) * -1) calc(var(--gs-ht-y) * -1) 0; z-index: -1; border-radius: inherit;
  background-image: radial-gradient(rgba(42, 43, 46, 0.22) 1.4px, transparent 2.1px);
  background-size: 8px 8px; background-position: 0 0;
  -webkit-mask-image: linear-gradient(#000, #000), linear-gradient(#000, #000);
  -webkit-mask-size: 100% 100%, calc(100% - var(--gs-ht-x)) calc(100% - var(--gs-ht-y));
  -webkit-mask-repeat: no-repeat; -webkit-mask-position: 0 0; -webkit-mask-composite: xor;
  mask-image: linear-gradient(#000, #000), linear-gradient(#000, #000);
  mask-size: 100% 100%, calc(100% - var(--gs-ht-x)) calc(100% - var(--gs-ht-y));
  mask-repeat: no-repeat; mask-position: 0 0; mask-composite: exclude; pointer-events: none;
  transition: background-position var(--gs-dur-med, 280ms) ease;
}
.halftone-card:focus-within { outline: 3px solid var(--gs-color-focus); outline-offset: 3px; }
@media (hover: hover) and (pointer: fine) {
  .halftone-card:hover { --gs-ht-x: 11px; --gs-ht-y: 10px; transform: translateY(-3px); border-color: var(--gs-color-accent); }
  .halftone-card:hover::before { background-position: 5px -5px; }
}
@media (prefers-reduced-motion: reduce) { .halftone-card, .halftone-card::before { transition: none !important; } .halftone-card:hover { transform: none; } }
.halftone-card__media { position: relative; aspect-ratio: 16 / 9; overflow: hidden; border-radius: 14px 20px 0 0; background: var(--gs-color-surface-muted); }
.halftone-card__media :deep(img) { width: 100%; height: 100%; object-fit: cover; display: block; transition: transform 450ms var(--gs-ease, ease); }
@media (hover: hover) and (pointer: fine) {
  .halftone-card:hover .halftone-card__media :deep(img) { transform: scale(1.03); }
}
@media (prefers-reduced-motion: reduce) { .halftone-card__media :deep(img) { transition: none !important; } .halftone-card:hover .halftone-card__media :deep(img) { transform: none !important; } }
.halftone-card__body { padding: 1.05rem 1.15rem 0.4rem; }
.halftone-card__footer { display: flex; align-items: center; justify-content: space-between; gap: 0.75rem; padding: 0.7rem 1.15rem 1.1rem; }
</style>