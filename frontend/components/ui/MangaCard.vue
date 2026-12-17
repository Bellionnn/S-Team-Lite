<template>
  <section class="manga-card">
    <slot />
  </section>
</template>

<style scoped>
.manga-card {
  position: relative;
  padding: 18px;
  color: var(--gs-color-text);
  background: var(--gs-color-surface-raised);
  border: 1.5px solid var(--gs-color-text);
  outline: 1px solid var(--gs-color-text);
  outline-offset: 3px;
  overflow: hidden;
}

.manga-card::before {
  content: "";
  position: absolute;
  top: 0;
  right: 0;
  width: 55px;
  height: 55px;
  pointer-events: none;
  opacity: 0.35;
  background-image: radial-gradient(var(--gs-color-text-muted) 0.8px, transparent 0.8px);
  background-size: 5px 5px;
}

.manga-card > :deep(*) {
  position: relative;
}
</style>