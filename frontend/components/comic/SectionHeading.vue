<script setup lang="ts">
withDefaults(defineProps<{ eyebrow?: string; title?: string; description?: string; align?: "left" | "center"; level?: 1 | 2 | 3 }>(), { eyebrow: undefined, title: undefined, description: undefined, align: "left", level: 2 })
</script>
<template>
  <div class="section-heading" :class="'section-heading--' + align">
    <span v-if="eyebrow || $slots.eyebrow" class="section-heading__eyebrow"><span class="section-heading__dash" aria-hidden="true" /><slot name="eyebrow">{{ eyebrow }}</slot></span>
    <component :is="'h' + level" class="section-heading__title"><slot name="title">{{ title }}</slot></component>
    <p v-if="description || $slots.description" class="section-heading__desc"><slot name="description">{{ description }}</slot></p>
  </div>
</template>
<style scoped>
.section-heading { display: flex; flex-direction: column; gap: 0.55rem; }
.section-heading--center { align-items: center; text-align: center; }
.section-heading__eyebrow { display: inline-flex; align-items: center; gap: 0.55rem; font-family: var(--gs-font-heading, "Arial Narrow", Impact, sans-serif); font-weight: 800; font-size: 0.68rem; letter-spacing: 0.22em; text-transform: uppercase; color: var(--gs-color-text-muted); }
.section-heading__dash { width: 26px; height: 4px; background: var(--gs-color-accent); clip-path: polygon(0 30%, 12% 0, 55% 12%, 100% 0, 98% 70%, 60% 100%, 8% 88%); }
.section-heading__title { font-family: var(--gs-font-display, Impact, "Arial Narrow", sans-serif); font-size: clamp(1.55rem, 3.2vw, 2.15rem); line-height: 1.08; letter-spacing: 0.05em; text-transform: uppercase; color: var(--gs-color-text); }
.section-heading__desc { max-width: 560px; color: var(--gs-color-text-muted); line-height: 1.7; }
.section-heading--center .section-heading__desc { margin-inline: auto; }
</style>