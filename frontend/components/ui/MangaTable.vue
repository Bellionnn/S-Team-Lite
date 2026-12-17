<template>
  <div class="manga-table-wrapper">
    <table class="manga-table">
      <thead>
        <tr>
          <slot name="header" />
        </tr>
      </thead>

      <tbody>
        <slot />
      </tbody>
    </table>
  </div>
</template>

<style scoped>
.manga-table-wrapper {
  width: 100%;
  overflow-x: auto;
  background: var(--gs-color-surface);
  border: 1.5px solid var(--gs-color-border);
}

.manga-table {
  width: 100%;
  border-collapse: collapse;
  text-align: left;
  font-family: Arial, sans-serif;
  font-size: 13px;
}

.manga-table :deep(th) {
  padding: 13px 15px;
  color: var(--gs-color-text-on-accent);
  background: var(--gs-color-primary);
  border-right: 1px solid var(--gs-color-border);
  font-family: Impact, "Arial Black", sans-serif;
  font-size: 13px;
  font-weight: normal;
  letter-spacing: 0.04em;
  white-space: nowrap;
}

.manga-table :deep(td) {
  padding: 12px 15px;
  color: var(--gs-color-text);
  border-bottom: 1px solid var(--gs-color-border);
  vertical-align: middle;
}

.manga-table :deep(tbody tr) {
  transition: background 0.15s ease;
}

.manga-table :deep(tbody tr:hover) {
  background-color: var(--gs-color-surface-raised);
  background-image: radial-gradient(var(--gs-color-text-muted) 0.65px, transparent 0.65px);
  background-size: 5px 5px;
}

.manga-table :deep(tbody tr:last-child td) {
  border-bottom: 0;
}
</style>