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
  background: #FFFFFF;
  border: 1.5px solid #121212;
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
  color: #FFFFFF;
  background: #121212;
  border-right: 1px solid #555555;
  font-family: Impact, "Arial Black", sans-serif;
  font-size: 13px;
  font-weight: normal;
  letter-spacing: 0.04em;
  white-space: nowrap;
}

.manga-table :deep(td) {
  padding: 12px 15px;
  color: #222222;
  border-bottom: 1px solid #D0D0D0;
  vertical-align: middle;
}

.manga-table :deep(tbody tr) {
  transition: background 0.15s ease;
}

.manga-table :deep(tbody tr:hover) {
  background-color: #F0F0EA;
  background-image: radial-gradient(#C8C8C8 0.65px, transparent 0.65px);
  background-size: 5px 5px;
}

.manga-table :deep(tbody tr:last-child td) {
  border-bottom: 0;
}
</style>