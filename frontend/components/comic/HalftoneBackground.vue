<script setup lang="ts">
withDefaults(defineProps<{ density?: "fine" | "normal" | "bold" }>(), { density: "normal" })
</script>
<template>
  <div class="halftone-bg" :class="'halftone-bg--' + density">
    <div class="halftone-bg__layer halftone-bg__dots gs-halftone" aria-hidden="true" />
    <div class="halftone-bg__layer halftone-bg__hatch gs-hatch" aria-hidden="true" />
    <div class="halftone-bg__layer halftone-bg__fade gs-halftone gs-halftone--fade-up" aria-hidden="true" />
    <div class="halftone-bg__content"><slot /></div>
  </div>
</template>
<style scoped>
.halftone-bg { position: relative; isolation: isolate; }
.halftone-bg__layer { position: absolute; pointer-events: none; z-index: 0; }
.halftone-bg__dots { inset: 0; -webkit-mask-image: radial-gradient(ellipse 75% 60% at 100% 0%, #000 20%, transparent 72%); mask-image: radial-gradient(ellipse 75% 60% at 100% 0%, #000 20%, transparent 72%); }
.halftone-bg__hatch { left: 0; bottom: 0; width: 45%; height: 40%; opacity: 0.55; -webkit-mask-image: linear-gradient(to top right, #000 15%, transparent 80%); mask-image: linear-gradient(to top right, #000 15%, transparent 80%); }
.halftone-bg__fade { right: 0; bottom: 0; width: 55%; height: 45%; opacity: 0.5; }
.halftone-bg--fine .halftone-bg__dots { --gs-dot-size: 0.9px; --gs-dot-gap: 6px; }
.halftone-bg--bold .halftone-bg__dots { --gs-dot-size: 2.4px; --gs-dot-gap: 11px; }
.halftone-bg__content { position: relative; z-index: 1; }
</style>