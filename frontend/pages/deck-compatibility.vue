<template>
  <main
    class="min-h-screen bg-[var(--gs-color-background)] px-4 py-12 text-[var(--gs-color-text)]"
    style="background-image: radial-gradient(circle, rgba(42,43,46,0.24) 1.6px, transparent 1.9px); background-size: 12px 12px; background-attachment: fixed;"
  >
    <div class="mx-auto max-w-4xl">
      <div class="border-2 border-[var(--gs-color-border)] bg-[var(--gs-color-surface-raised)] p-6 shadow-[7px_7px_0_var(--gs-color-text)] sm:p-8">
        <p class="mb-2 text-xs font-black uppercase tracking-[.2em] text-[var(--gs-color-accent)]">
          [GS] Game Store
        </p>

        <h1 class="mb-3 text-3xl font-black uppercase text-[var(--gs-color-primary)]">
          {{ t('deck.title') }}
        </h1>

        <p class="mb-8 text-sm leading-6 text-[var(--gs-color-text-muted)]">
          {{ t('deck.description') }}
        </p>

        <div class="space-y-4">
          <section class="border-2 border-[var(--gs-color-border)] p-5">
            <h2 class="mb-2 text-xl font-black text-[var(--gs-color-primary)]">{{ t('deck.verified') }}</h2>
            <p class="text-sm leading-6">
              {{ t('deck.verifiedDescription') }}
            </p>
          </section>

          <section class="border-2 border-[var(--gs-color-border)] p-5">
            <h2 class="mb-2 text-xl font-black text-[var(--gs-color-accent)]">{{ t('deck.playable') }}</h2>
            <p class="text-sm leading-6">
              {{ t('deck.playableDescription') }}
            </p>
          </section>

          <section class="border-2 border-[var(--gs-color-border)] p-5">
            <h2 class="mb-2 text-xl font-black text-[var(--gs-color-text-muted)]">{{ t('deck.unverified') }}</h2>
            <p class="text-sm leading-6">
              {{ t('deck.unverifiedDescription') }}
            </p>
          </section>
        </div>

        <ComicButton to="/games" variant="primary" class="mt-8">
          {{ t('deck.backToStore') }}
        </ComicButton>
      </div>
    </div>
  </main>
</template>

<script setup>
import ComicButton from '~/components/comic/ComicButton.vue'
const { t } = useLanguage()
</script>
