<template>
  <section class="manga-card">
    <slot />
  </section>
</template>

<style scoped>
.manga-card {
  position: relative;
  padding: 18px;
  color: #121212;
  background: #FFFFFF;
  border: 1.5px solid #121212;
  outline: 1px solid #121212;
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
  background-image: radial-gradient(#777 0.8px, transparent 0.8px);
  background-size: 5px 5px;
}

.manga-card > :deep(*) {
  position: relative;
}
</style>