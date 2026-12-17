<template>
  <div class="gs-light ds-page">
    <HalftoneBackground density="bold">
      <header class="ds-topbar">
        <NuxtLink to="/" class="ds-brand" aria-label="[GS] Game Store">
          <span class="ds-brand-mark">[GS]</span>
          <span class="ds-brand-name">Game Store</span>
        </NuxtLink>
        <div class="ds-topbar-actions">
          <ComicBadge variant="primary">{{ t("ds.burstSub") }}</ComicBadge>
          <ComicButton variant="ghost" size="sm" to="/">{{ t("ds.backHome") }}</ComicButton>
        </div>
      </header>

      <main class="ds-main">
        <section class="ds-hero">
          <div class="ds-hero-lines" aria-hidden="true" />
          <div class="ds-hero-copy">
            <p class="ds-eyebrow">{{ t("ds.eyebrow") }}</p>
            <h1 class="ds-title">
              {{ t("ds.heroTitle") }}
              <span class="ds-title-accent">{{ t("ds.heroTitleAccent") }}</span>
            </h1>
            <p class="ds-hero-desc">{{ t("ds.heroDesc") }}</p>
            <div class="ds-hero-ctas">
              <ComicButton variant="primary" size="lg" to="/games">{{ t("ds.primaryCta") }} ?</ComicButton>
              <ComicButton variant="ghost" size="lg" to="#ds-cards">{{ t("ds.secondaryCta") }}</ComicButton>
            </div>
            <div class="ds-badge-row">
              <ComicBadge variant="cream">{{ t("ds.genreAction") }}</ComicBadge>
              <ComicBadge variant="primary" :tilt="0.5">{{ t("ds.genreRpg") }}</ComicBadge>
              <ComicBadge variant="ghost" :tilt="-0.5">{{ t("ds.genreIndie") }}</ComicBadge>
              <ComicBadge variant="black">-75%</ComicBadge>
            </div>
          </div>

          <div class="ds-hero-side">
            <BurstShape class="ds-burst" color="var(--gs-color-accent)" text-color="var(--gs-color-text-on-accent)">
              <strong class="ds-burst-label">{{ t("ds.burstLabel") }}</strong>
              <span class="ds-burst-sub">{{ t("ds.burstSub") }}</span>
            </BurstShape>
            <SpeechBubble tone="dark" tail="bottom-left" class="ds-speech">
              {{ t("ds.speech") }}
            </SpeechBubble>
          </div>
        </section>

        <WavyDivider class="ds-wave" />

        <section id="ds-cards" class="ds-section">
          <SectionHeading
            :eyebrow="t('ds.cardsEyebrow')"
            :title="t('ds.cardsTitle')"
            :description="t('ds.cardsDesc')"
          />
          <div class="ds-cards-grid">
            <HalftoneCard v-for="game in sampleGames" :key="game.title">
              <template #media>
                <div class="ds-sample-art" :style="{ background: game.gradient }">
                  <span class="ds-sample-art-title">{{ game.title }}</span>
                  <ComicBadge class="ds-sample-badge" :variant="game.badgeVariant">
                    {{ game.badgeLabel() }}
                  </ComicBadge>
                </div>
              </template>
              <h3 class="ds-sample-name">{{ game.title }}</h3>
              <p class="ds-sample-genre">{{ game.genre() }}</p>
              <p class="ds-sample-desc">{{ t("ds.sampleDesc") }}</p>
              <template #footer>
                <span class="ds-sample-price">{{ formatRupiah(game.price) }}</span>
                <ComicButton variant="primary" size="sm" to="/games">{{ t("gameDetail.addToCart") }}</ComicButton>
              </template>
            </HalftoneCard>
          </div>

          <div class="ds-button-demo gs-ht-shadow gs-ht-shadow--sm">
            <p class="ds-button-demo-label">{{ t("ds.clickHint") }}</p>
            <div class="ds-button-demo-row">
              <ComicButton variant="primary">Primary</ComicButton>
              <ComicButton variant="cream">Cream</ComicButton>
              <ComicButton variant="black">Black</ComicButton>
              <ComicButton variant="ghost">Ghost</ComicButton>
              <ComicButton variant="primary" disabled>{{ t("ds.disabledDemo") }}</ComicButton>
            </div>
          </div>
        </section>

        <WavyDivider class="ds-wave ds-wave--red" flip />

        <section class="ds-section">
          <SectionHeading
            :eyebrow="t('ds.panelEyebrow')"
            :title="t('ds.panelTitle')"
            :description="t('ds.panelDesc')"
          />
          <ComicPanel tone="elevated" halftone class="ds-admin-panel">
            <div class="ds-stats">
              <div v-for="stat in stats" :key="stat.label" class="ds-stat">
                <span class="ds-stat-label">{{ stat.label }}</span>
                <strong class="ds-stat-value">{{ stat.value }}</strong>
              </div>
            </div>
            <p class="ds-chart-label">{{ t("ds.chartLabel") }}</p>
            <svg class="ds-line-chart" viewBox="0 0 640 214" role="img" :aria-label="t('ds.chartLabel')">
              <defs>
                <linearGradient id="dsAreaFade" x1="0" y1="0" x2="0" y2="1">
                  <stop offset="0%" stop-color="var(--gs-color-accent)" stop-opacity="0.36" />
                  <stop offset="100%" stop-color="var(--gs-color-accent)" stop-opacity="0.03" />
                </linearGradient>
                <pattern id="dsHalftoneDots" width="10" height="10" patternUnits="userSpaceOnUse">
                  <circle cx="2" cy="2" r="1.6" fill="var(--gs-color-accent)" opacity="0.4" />
                </pattern>
                <linearGradient id="dsDotsFade" x1="0" y1="0" x2="0" y2="1">
                  <stop offset="0%" stop-color="#ffffff" />
                  <stop offset="100%" stop-color="#000000" />
                </linearGradient>
                <mask id="dsDotsMask">
                  <rect x="36" y="20" width="568" height="156" fill="url(#dsDotsFade)" />
                </mask>
                <clipPath id="dsAreaClip">
                  <path :d="chartAreaPath" />
                </clipPath>
              </defs>
              <line x1="36" y1="71" x2="604" y2="71" class="ds-chart-grid" />
              <line x1="36" y1="106" x2="604" y2="106" class="ds-chart-grid" />
              <line x1="36" y1="141" x2="604" y2="141" class="ds-chart-grid" />
              <line x1="36" y1="176" x2="604" y2="176" class="ds-chart-axis" />
              <path :d="chartAreaPath" fill="url(#dsAreaFade)" />
              <g clip-path="url(#dsAreaClip)" mask="url(#dsDotsMask)" aria-hidden="true">
                <rect x="36" y="20" width="568" height="156" fill="url(#dsHalftoneDots)" />
              </g>
              <path :d="chartLinePath" fill="none" stroke="var(--gs-color-accent)" stroke-width="3.5" stroke-linecap="round" stroke-linejoin="round" />
              <g v-for="point in chartPoints" :key="point.label">
                <circle :cx="point.x" :cy="point.y" r="5.5" fill="var(--gs-color-accent)" stroke="var(--gs-color-text)" stroke-width="2">
                  <title>{{ point.label }}: {{ point.value }}</title>
                </circle>
                <text :x="point.x" y="200" text-anchor="middle" class="ds-chart-text">{{ point.label }}</text>
              </g>
            </svg>
          </ComicPanel>
        </section>

        <section class="ds-section">
          <SectionHeading
            :eyebrow="t('ds.tokensEyebrow')"
            :title="t('ds.tokensTitle')"
            :description="t('ds.tokensDesc')"
          />
          <div class="ds-swatches">
            <div v-for="swatch in swatches" :key="swatch.name" class="ds-swatch gs-ht-shadow gs-ht-shadow--sm" :style="{ background: swatch.color, color: swatch.textColor }">
              <span>{{ swatch.name }}</span>
              <code>{{ swatch.color }}</code>
            </div>
          </div>
          <div class="ds-presets">
            <div class="ds-preset gs-halftone gs-halftone--fine"><span>{{ t("ds.presetFine") }}</span></div>
            <div class="ds-preset gs-halftone gs-halftone--bold"><span>{{ t("ds.presetBold") }}</span></div>
            <div class="ds-preset gs-hatch"><span>{{ t("ds.presetHatch") }}</span></div>
            <div class="ds-preset gs-waves-tex"><span>{{ t("ds.presetWaves") }}</span></div>
          </div>
        </section>
      </main>

      <footer class="ds-footer">
        <span>{{ t("ds.footerNote") }}</span>
        <ComicButton variant="primary" size="sm" to="/games">{{ t("ds.primaryCta") }} ?</ComicButton>
      </footer>
    </HalftoneBackground>
  </div>
</template>
<script setup lang="ts">
import { computed } from "vue"
import ComicBadge from "~/components/comic/ComicBadge.vue"
import ComicButton from "~/components/comic/ComicButton.vue"
import ComicPanel from "~/components/comic/ComicPanel.vue"
import HalftoneBackground from "~/components/comic/HalftoneBackground.vue"
import HalftoneCard from "~/components/comic/HalftoneCard.vue"
import SectionHeading from "~/components/comic/SectionHeading.vue"
import SpeechBubble from "~/components/comic/SpeechBubble.vue"
import BurstShape from "~/components/comic/BurstShape.vue"
import WavyDivider from "~/components/comic/WavyDivider.vue"

const { t } = useLanguage()
const { formatRupiah, locale } = useFormat()

const sampleGames = [
  { title: "Neon Strike", gradient: "radial-gradient(120% 130% at 88% 12%, var(--gs-color-accent) 0%, var(--gs-color-accent-hover) 45%, var(--gs-color-primary) 100%)", badgeVariant: "cream" as const, badgeLabel: () => "-75%", genre: () => t("ds.genreAction"), price: 45900 },
  { title: "Paper Kingdom", gradient: "radial-gradient(120% 130% at 88% 12%, var(--gs-color-surface-raised) 0%, var(--gs-color-surface-muted) 48%, var(--gs-color-primary) 100%)", badgeVariant: "primary" as const, badgeLabel: () => t("ds.genreRpg"), genre: () => t("ds.genreRpg"), price: 129000 },
  { title: "Dot Odyssey", gradient: "radial-gradient(120% 130% at 88% 12%, var(--gs-color-secondary) 0%, var(--gs-color-surface-muted) 52%, var(--gs-color-primary) 100%)", badgeVariant: "cream" as const, badgeLabel: () => t("ds.genreIndie"), genre: () => t("ds.genreIndie"), price: 0 },
]

const stats = computed(() => [
  { label: t("ds.statRevenue"), value: formatRupiah(18450000) },
  { label: t("ds.statOrders"), value: "312" },
  { label: t("ds.statGames"), value: "128" },
])

const chartBars = computed(() => {
  const values = [42, 68, 35, 82, 58, 96]
  const now = new Date()
  return values.map((value, index) => {
    const date = new Date(now.getFullYear(), now.getMonth() - (values.length - 1 - index), 1)
    return { value, label: new Intl.DateTimeFormat(locale.value, { month: "short" }).format(date) }
  })
})

const chartPoints = computed(() => {
  const left = 36; const right = 604; const baseline = 176; const bars = chartBars.value
  return bars.map((bar, index) => ({ ...bar, x: left + index * ((right - left) / Math.max(bars.length - 1, 1)), y: baseline - (bar.value / 100) * 140 }))
})

const chartLinePath = computed(() => {
  const pts = chartPoints.value; if (pts.length < 2) return ""
  const fmt = (n: number) => n.toFixed(1); let d = `M ${fmt(pts[0].x)} ${fmt(pts[0].y)}`
  for (let i = 0; i < pts.length - 1; i++) {
    const p0 = pts[Math.max(i - 1, 0)]; const p1 = pts[i]; const p2 = pts[i + 1]; const p3 = pts[Math.min(i + 2, pts.length - 1)]
    const c1x = p1.x + (p2.x - p0.x) / 6; const c1y = p1.y + (p2.y - p0.y) / 6
    const c2x = p2.x - (p3.x - p1.x) / 6; const c2y = p2.y - (p3.y - p1.y) / 6
    d += ` C ${fmt(c1x)} ${fmt(c1y)}, ${fmt(c2x)} ${fmt(c2y)}, ${fmt(p2.x)} ${fmt(p2.y)}`
  }
  return d
})

const chartAreaPath = computed(() => {
  const pts = chartPoints.value; if (pts.length < 2) return ""
  return `${chartLinePath.value} L ${pts[pts.length - 1].x} 176 L ${pts[0].x} 176 Z`
})

const swatches = [
  { name: "Background", color: "var(--gs-color-background)", textColor: "var(--gs-color-text)" },
  { name: "Surface", color: "var(--gs-color-surface)", textColor: "var(--gs-color-text)" },
  { name: "Surface Raised", color: "var(--gs-color-surface-raised)", textColor: "var(--gs-color-text)" },
  { name: "Surface Muted", color: "var(--gs-color-surface-muted)", textColor: "var(--gs-color-text)" },
  { name: "Primary (Forest)", color: "var(--gs-color-primary)", textColor: "var(--gs-color-text-on-accent)" },
  { name: "Primary Hover", color: "var(--gs-color-primary-hover)", textColor: "var(--gs-color-text-on-accent)" },
  { name: "Secondary (Sage)", color: "var(--gs-color-secondary)", textColor: "var(--gs-color-text)" },
  { name: "Accent (Burgundy)", color: "var(--gs-color-accent)", textColor: "var(--gs-color-text-on-accent)" },
  { name: "Accent Hover", color: "var(--gs-color-accent-hover)", textColor: "var(--gs-color-text-on-accent)" },
  { name: "Text", color: "var(--gs-color-text)", textColor: "var(--gs-color-background)" },
  { name: "Text Muted", color: "var(--gs-color-text-muted)", textColor: "var(--gs-color-background)" },
  { name: "Border", color: "var(--gs-color-border)", textColor: "var(--gs-color-text)" },
  { name: "Success", color: "var(--gs-color-success)", textColor: "var(--gs-color-text-on-accent)" },
  { name: "Warning", color: "var(--gs-color-warning)", textColor: "var(--gs-color-text-on-accent)" },
  { name: "Danger", color: "var(--gs-color-danger)", textColor: "var(--gs-color-text-on-accent)" },
]
</script>
<style scoped>
.ds-page { min-height: 100vh; }
.ds-topbar { display: flex; align-items: center; justify-content: space-between; gap: 1rem; flex-wrap: wrap; max-width: 1180px; margin-inline: auto; padding: 1.1rem clamp(1rem, 4vw, 2rem) 0; }
.ds-brand { display: inline-flex; align-items: baseline; gap: 0.5rem; text-decoration: none; color: var(--gs-color-text); }
.ds-brand-mark { font-family: var(--gs-font-display); font-size: 1.5rem; color: var(--gs-color-primary); }
.ds-brand-name { font-family: var(--gs-font-heading); text-transform: uppercase; font-size: 0.85rem; letter-spacing: 0.08em; }
.ds-topbar-actions { display: inline-flex; align-items: center; gap: 0.7rem; flex-wrap: wrap; }
.ds-main { max-width: 1180px; margin-inline: auto; padding: 0 clamp(1rem, 4vw, 2rem); }
.ds-hero { position: relative; display: grid; grid-template-columns: 1.35fr 0.85fr; gap: clamp(1.5rem, 5vw, 4rem); align-items: center; padding-top: clamp(2rem, 6vw, 4.5rem); }
.ds-hero-lines { position: absolute; top: 0; right: 0; width: 58%; height: 100%; pointer-events: none; background: repeating-linear-gradient(115deg, transparent 0 16px, var(--gs-color-border) 16px 17px, transparent 17px 34px); -webkit-mask-image: linear-gradient(to left, #000 25%, transparent 92%); mask-image: linear-gradient(to left, #000 25%, transparent 92%); }
.ds-hero-copy, .ds-hero-side { position: relative; z-index: 1; }
.ds-eyebrow { font-family: var(--gs-font-heading); font-size: 0.75rem; letter-spacing: 0.18em; text-transform: uppercase; color: var(--gs-color-secondary); opacity: 0.85; margin-bottom: 0.9rem; }
.ds-title { font-family: var(--gs-font-display); font-size: clamp(2.7rem, 7.5vw, 5.4rem); line-height: 0.98; letter-spacing: 0.02em; text-transform: uppercase; color: var(--gs-color-text); }
.ds-title-accent { display: block; color: var(--gs-color-primary); -webkit-text-stroke: 1.2px var(--gs-charcoal); paint-order: stroke fill; text-shadow: 4px 4px 0 rgba(242, 232, 213, 0.85); }
.ds-hero-desc { margin-top: 1.15rem; max-width: 540px; color: var(--gs-color-text-muted); font-size: 1.02rem; line-height: 1.72; }
.ds-hero-ctas { display: flex; gap: 0.85rem; flex-wrap: wrap; margin-top: 1.6rem; }
.ds-badge-row { display: flex; gap: 0.55rem; flex-wrap: wrap; margin-top: 1.3rem; }
.ds-hero-side { position: relative; display: flex; flex-direction: column; align-items: flex-end; gap: 1.1rem; }
.ds-burst { width: min(124px, 38vw); animation: ds-burst-float 5s var(--gs-ease) infinite alternate; }
.ds-burst-label { font-size: clamp(1rem, 2.4vw, 1.35rem); }
.ds-burst-sub { font-family: var(--gs-font-heading); font-size: 0.72rem; letter-spacing: 0.14em; }
@keyframes ds-burst-float { from { transform: rotate(-2deg) translateY(0); } to { transform: rotate(1deg) translateY(-4px); } }
.ds-speech { max-width: 300px; font-size: 0.86rem; font-weight: 500; }
.ds-wave { color: var(--gs-color-secondary); opacity: 0.55; margin-top: clamp(2.5rem, 6vw, 4rem); }
.ds-wave--red { color: var(--gs-color-accent); opacity: 0.8; margin-top: 0; }
.ds-section { padding-top: clamp(2.8rem, 6vw, 4.5rem); }
.ds-cards-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(250px, 1fr)); gap: 1.4rem; margin-top: 1.6rem; }
.ds-button-demo { margin-top: 2.2rem; padding: 1.15rem 1.3rem; border: 1px solid var(--gs-color-border); border-radius: var(--gs-radius-panel); background: var(--gs-color-surface); }
.ds-button-demo-label { font-family: var(--gs-font-heading); font-size: 0.75rem; letter-spacing: 0.12em; text-transform: uppercase; color: var(--gs-color-text-muted); }
.ds-button-demo-row { display: flex; flex-wrap: wrap; align-items: center; gap: 0.8rem; margin-top: 1rem; }
.ds-sample-art { position: relative; height: 100%; display: flex; align-items: flex-end; padding: 1rem; }
.ds-sample-art-title { font-family: var(--gs-font-display); font-size: clamp(1.5rem, 3vw, 2rem); text-transform: uppercase; color: var(--gs-color-text-on-accent); -webkit-text-stroke: 1.2px var(--gs-charcoal); paint-order: stroke fill; text-shadow: 3px 3px 0 var(--gs-charcoal); }
.ds-sample-badge { position: absolute; top: 0.85rem; right: 0.85rem; }
.ds-sample-name { font-family: var(--gs-font-heading); font-size: 1.05rem; color: var(--gs-color-text); }
.ds-sample-genre { margin-top: 0.2rem; font-size: 0.78rem; letter-spacing: 0.08em; text-transform: uppercase; color: var(--gs-color-text-muted); }
.ds-sample-desc { margin-top: 0.55rem; font-size: 0.88rem; line-height: 1.55; color: var(--gs-color-text-muted); }
.ds-sample-price { font-family: var(--gs-font-heading); font-size: 0.95rem; color: var(--gs-color-accent); }
.ds-admin-panel { margin-top: 1.6rem; }
.ds-stats { display: grid; grid-template-columns: repeat(auto-fit, minmax(160px, 1fr)); gap: 1rem; }
.ds-stat { padding-top: 0.9rem; border-top: 1px solid var(--gs-color-border); }
.ds-stat-label { display: block; font-size: 0.72rem; letter-spacing: 0.14em; text-transform: uppercase; color: var(--gs-color-text-muted); }
.ds-stat-value { display: block; margin-top: 0.35rem; font-family: var(--gs-font-display); font-size: 1.35rem; color: var(--gs-color-text); }
.ds-chart-label { margin-top: 1.6rem; font-family: var(--gs-font-heading); font-size: 0.78rem; letter-spacing: 0.1em; text-transform: uppercase; color: var(--gs-color-text-muted); }
.ds-line-chart { display: block; width: 100%; height: auto; margin-top: 0.9rem; }
.ds-chart-grid { stroke: var(--gs-color-border); stroke-width: 1; stroke-dasharray: 4 6; }
.ds-chart-axis { stroke: var(--gs-color-text); stroke-width: 1.5; }
.ds-chart-text { fill: var(--gs-color-text-muted); font-size: 13px; }
.ds-swatches { display: grid; grid-template-columns: repeat(auto-fit, minmax(130px, 1fr)); gap: 0.85rem; margin-top: 1.6rem; }
.ds-swatch { display: flex; flex-direction: column; gap: 0.3rem; padding: 0.9rem 1rem; min-height: 86px; justify-content: flex-end; border: 1px solid var(--gs-color-border); border-radius: var(--gs-radius-card); font-family: var(--gs-font-heading); font-size: 0.78rem; text-transform: uppercase; letter-spacing: 0.06em; }
.ds-swatch code { font-family: ui-monospace, monospace; font-size: 0.72rem; text-transform: lowercase; opacity: 0.85; }
.ds-presets { display: grid; grid-template-columns: repeat(auto-fit, minmax(200px, 1fr)); gap: 0.85rem; margin-top: 0.85rem; }
.ds-preset { min-height: 92px; display: flex; align-items: flex-end; padding: 0.85rem 1rem; border: 1px solid var(--gs-color-border); border-radius: var(--gs-radius-card); background-color: var(--gs-color-surface); }
.ds-preset span { font-family: var(--gs-font-heading); font-size: 0.75rem; text-transform: uppercase; letter-spacing: 0.08em; color: var(--gs-color-text); background: var(--gs-color-background); padding: 0.25rem 0.6rem; border-radius: 999px; }
.ds-footer { display: flex; align-items: center; justify-content: space-between; gap: 1rem; flex-wrap: wrap; max-width: 1180px; margin: clamp(2.5rem, 6vw, 4rem) auto 0; padding: 1.4rem clamp(1rem, 4vw, 2rem) 2rem; border-top: 1px solid var(--gs-color-border); color: var(--gs-color-text-muted); font-size: 0.85rem; }
@media (max-width: 900px) { .ds-hero { grid-template-columns: 1fr; } .ds-hero-side { flex-direction: row; flex-wrap: wrap; justify-content: center; align-items: center; } .ds-speech { max-width: 420px; } }
@media (max-width: 560px) { .ds-hero-ctas :deep(.comic-btn) { width: 100%; } }
</style>