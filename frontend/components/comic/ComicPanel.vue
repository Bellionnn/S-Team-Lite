<script setup lang="ts">
withDefaults(defineProps<{ tone?: "surface" | "elevated"; halftone?: boolean; interactive?: boolean }>(), { tone: "surface", halftone: false, interactive: false })
</script>
<template>
  <section class="comic-panel" :class="['comic-panel--' + tone, { 'comic-panel--halftone': halftone, 'comic-panel--interactive': interactive }]"><slot /></section>
</template>
<style scoped>
.comic-panel {
  --gs-ht-x: 6px; --gs-ht-y: 6px;
  position: relative; isolation: isolate;
  padding: clamp(1.1rem, 3vw, 1.8rem);
  border: 1px solid var(--gs-color-border);
  border-radius: var(--gs-radius-panel, 18px 26px 18px 28px / 26px 18px 28px 20px);
  color: var(--gs-color-text);
  transition: transform var(--gs-dur-med, 280ms) var(--gs-ease, ease), border-color var(--gs-dur-med, 280ms), --gs-ht-x var(--gs-dur-med, 280ms) var(--gs-ease, ease), --gs-ht-y var(--gs-dur-med, 280ms) var(--gs-ease, ease);
}
.comic-panel::after {
  content: ""; position: absolute;
  inset: 0 calc(var(--gs-ht-x) * -1) calc(var(--gs-ht-y) * -1) 0; z-index: -1; border-radius: inherit;
  background-image: radial-gradient(rgba(42, 43, 46, 0.16) 1.2px, transparent 1.9px);
  background-size: 8px 8px; background-position: 0 0;
  -webkit-mask-image: linear-gradient(#000, #000), linear-gradient(#000, #000);
  -webkit-mask-size: 100% 100%, calc(100% - var(--gs-ht-x)) calc(100% - var(--gs-ht-y));
  -webkit-mask-repeat: no-repeat; -webkit-mask-position: 0 0; -webkit-mask-composite: xor;
  mask-image: linear-gradient(#000, #000), linear-gradient(#000, #000);
  mask-size: 100% 100%, calc(100% - var(--gs-ht-x)) calc(100% - var(--gs-ht-y));
  mask-repeat: no-repeat; mask-position: 0 0; mask-composite: exclude; opacity: 0; pointer-events: none;
  transition: opacity var(--gs-dur-med, 280ms) ease, background-position var(--gs-dur-med, 280ms) ease;
}
.comic-panel--halftone::after, .comic-panel--elevated::after { opacity: 1; }
.comic-panel--surface { background: var(--gs-color-surface); }
.comic-panel--elevated { --gs-ht-x: 10px; --gs-ht-y: 10px; background: var(--gs-color-surface-raised); }
.comic-panel--elevated::after { background-image: radial-gradient(rgba(42, 43, 46, 0.24) 1.5px, transparent 2.2px); background-size: 9px 9px; }
.comic-panel > :deep(*) { position: relative; }
@media (hover: hover) and (pointer: fine) {
  .comic-panel--interactive:hover { --gs-ht-x: 8px; --gs-ht-y: 8px; transform: translateY(-2px); border-color: var(--gs-color-accent); }
  .comic-panel--interactive:hover::after { background-position: 4px -4px; }
}
@media (prefers-reduced-motion: reduce) { .comic-panel, .comic-panel::after { transition: none !important; } .comic-panel--interactive:hover { transform: none; } }
</style>