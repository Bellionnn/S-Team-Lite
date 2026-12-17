<script setup lang="ts">
withDefaults(defineProps<{ flip?: boolean }>(), { flip: false })
</script>
<template>
  <svg class="wavy-divider" :class="{ 'wavy-divider--flip': flip }" viewBox="0 0 1200 40" preserveAspectRatio="none" aria-hidden="true" focusable="false">
    <path d="M0,20 C150,40 300,0 450,20 S750,40 900,20 S1150,2 1200,20" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" />
    <path d="M6,21 C150,41 300,1 450,21 S750,41 900,21 S1150,3 1194,21" fill="none" stroke="currentColor" stroke-width="3.2" stroke-linecap="round" stroke-dasharray="2 11" opacity="0.35" />
    <path d="M0,20 C60,29 120,24 190,15" fill="none" stroke="currentColor" stroke-width="1.3" stroke-linecap="round" stroke-dasharray="16 22" opacity="0.55" />
  </svg>
</template>
<style scoped>
.wavy-divider { display: block; width: 100%; height: 18px; opacity: 0.85; }
.wavy-divider--flip { transform: scaleY(-1); }
</style>