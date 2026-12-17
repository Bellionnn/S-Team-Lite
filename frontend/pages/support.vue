<template>
  <div class="support-page">
    <TheHeader />

    <main class="support-main">
      <section class="support-hero">
        <span class="support-eyebrow">{{ t('support.eyebrow') }}</span>
        <h1>{{ t('support.title') }}</h1>
        <p>{{ t('support.description') }}</p>
        <NuxtLink to="/" class="support-link">{{ t('support.backHome') }} →</NuxtLink>
      </section>

      <section class="support-grid">
        <article class="support-card">
          <h2>{{ t('support.ordersTitle') }}</h2>
          <p>{{ t('support.ordersDesc') }}</p>
          <NuxtLink to="/game-orders" class="support-link">{{ t('support.ordersCta') }} →</NuxtLink>
        </article>

        <article class="support-card">
          <h2>{{ t('support.accountTitle') }}</h2>
          <p>{{ t('support.accountDesc') }}</p>
          <NuxtLink to="/profile" class="support-link">{{ t('support.accountCta') }} →</NuxtLink>
        </article>

        <article class="support-card">
          <h2>{{ t('support.rewardsTitle') }}</h2>
          <p>{{ t('support.rewardsDesc') }}</p>
          <NuxtLink to="/rewards" class="support-link">{{ t('support.rewardsCta') }} →</NuxtLink>
        </article>

        <article class="support-card">
          <h2>{{ t('support.communityTitle') }}</h2>
          <p>{{ t('support.communityDesc') }}</p>
          <NuxtLink to="/community" class="support-link">{{ t('support.communityCta') }} →</NuxtLink>
        </article>

        <article class="support-card">
          <h2>{{ t('support.bugReportTitle') }}</h2>
          <p>{{ t('support.bugReportDesc') }}</p>
          <NuxtLink to="/bug-report" class="support-link">{{ t('support.bugReportCta') }} →</NuxtLink>
        </article>
      </section>
    </main>

    <TheFooter />
  </div>
</template>

<script setup lang="ts">
const { t } = useLanguage()
</script>

<style scoped>
.support-page {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
  background: var(--gs-color-background);
  color: var(--gs-color-text);
}

.support-main {
  flex: 1;
  width: 100%;
  max-width: 1120px;
  margin: 0 auto;
  padding: 48px 24px 64px;
}

.support-hero {
  padding: 36px;
  margin-bottom: 28px;
  background: var(--gs-color-surface-raised);
  border-bottom: 4px solid var(--gs-color-secondary);
  box-shadow: 0 5px 0 var(--gs-color-accent);
}

.support-eyebrow {
  color: var(--gs-color-accent);
  font-size: 10px;
  font-weight: 800;
  letter-spacing: 1.7px;
}

.support-hero h1 {
  margin: 8px 0 10px;
  font-family: var(--gs-font-display);
  font-size: 32px;
  font-weight: normal;
}

.support-hero p {
  margin: 0 0 18px;
  max-width: 640px;
  color: var(--gs-color-text-muted);
  font-size: 13px;
}

.support-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 20px;
}

.support-card {
  padding: 24px;
  background: var(--gs-color-surface-raised);
  border: 1.5px solid var(--gs-color-border);
  border-left: 5px solid var(--gs-color-secondary);
}

.support-card h2 {
  margin: 0 0 8px;
  font-size: 17px;
}

.support-card p {
  margin: 0 0 16px;
  color: var(--gs-color-text-muted);
  font-size: 13px;
}

.support-link {
  display: inline-block;
  color: var(--gs-color-accent);
  font-size: 12px;
  font-weight: 800;
  text-decoration: underline;
  text-underline-offset: 3px;
}

@media (max-width: 720px) {
  .support-grid {
    grid-template-columns: 1fr;
  }

  .support-hero {
    padding: 24px;
  }
}
</style>
