<script setup lang='ts'>
import { computed } from 'vue'
type BadgeVariant = 'primary' | 'cream' | 'black' | 'ghost' | 'yellow' | 'cyan' | 'pink' | 'lime' | 'violet' | 'dark'
const props = withDefaults(defineProps<{ variant?: BadgeVariant; tilt?: number }>(), { variant: 'cream', tilt: 0 })
const visualVariant = computed<'primary' | 'cream' | 'black' | 'ghost'>(() => {
  switch (props.variant) { case 'yellow': case 'lime': return 'cream'; case 'cyan': case 'pink': case 'violet': case 'primary': return 'primary'; case 'dark': return 'black'; default: return props.variant as 'cream' | 'black' | 'ghost' }
})
</script>
<template><span class='comic-badge' :class="['comic-badge--' + visualVariant]" :style="{ transform: 'rotate(' + props.tilt + 'deg)' }"><slot /></span></template>

<style scoped>
.comic-badge { display: inline-flex; align-items: center; gap: 0.35rem; padding: 0.2rem 0.55rem; font-family: var(--gs-font-heading, 'Arial Narrow', Impact, sans-serif); font-weight: 800; font-size: 0.62rem; letter-spacing: 0.09em; text-transform: uppercase; border: 1px solid var(--gs-charcoal); border-radius: 999px 999px 999px 999px / 999px 999px 999px 999px; white-space: nowrap; }
.comic-badge--cream { background: var(--gs-color-surface-raised); color: var(--gs-color-text); }
.comic-badge--primary { background: var(--gs-color-accent); color: var(--gs-color-text-on-accent); }
.comic-badge--black { background: var(--gs-color-primary); color: var(--gs-color-text-on-accent); border-color: var(--gs-color-border); }
.comic-badge--ghost { background: transparent; color: var(--gs-color-text); border-color: var(--gs-charcoal); }
</style>
