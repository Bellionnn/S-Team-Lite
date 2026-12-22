<script setup lang="ts">
import { computed } from 'vue'
import { useExploreCopy } from '~/composables/useExploreCopy'

const props = withDefaults(defineProps<{
  title: string
  description: string
  eyebrow?: string
  backTo?: string
  backLabel?: string
}>(), {
  eyebrow: '',
  backTo: '/explore',
  backLabel: ''
})

const copy = useExploreCopy()
const resolvedBackLabel = computed(() => props.backLabel || copy.value.shared.backToExplore)

useHead(() => ({
  title: `${props.title} - [GS] Game Store`
}))
</script>

<template>
  <div class="explore-page">
    <TheHeader />

    <main class="explore-main">
      <nav class="explore-breadcrumb" aria-label="Breadcrumb">
        <NuxtLink to="/">{{ copy.shared.home }}</NuxtLink>
        <span aria-hidden="true">/</span>
        <NuxtLink to="/explore">{{ copy.shared.explore }}</NuxtLink>
        <span aria-hidden="true">/</span>
        <span aria-current="page">{{ title }}</span>
      </nav>

      <header class="explore-hero">
        <div class="explore-hero__copy">
          <div class="explore-hero__top">
            <NuxtLink :to="backTo" class="explore-back-link" data-testid="back-link">
              <span aria-hidden="true">←</span> {{ resolvedBackLabel }}
            </NuxtLink>
            <span v-if="eyebrow" class="explore-eyebrow">{{ eyebrow }}</span>
          </div>
          <h1>{{ title }}</h1>
          <p>{{ description }}</p>
          <div v-if="$slots.actions" class="explore-hero__actions">
            <slot name="actions" />
          </div>
        </div>
        <div v-if="$slots.aside" class="explore-hero__aside">
          <slot name="aside" />
        </div>
      </header>

      <slot />
    </main>

    <TheFooter />
  </div>
</template>
