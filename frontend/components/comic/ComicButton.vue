<script setup lang='ts'>
import { computed, onBeforeUnmount, ref } from 'vue'

type ButtonVariant = 'primary' | 'cream' | 'black' | 'ghost' | 'yellow' | 'cyan' | 'pink' | 'dark'

const props = withDefaults(defineProps<{
  variant?: ButtonVariant
  size?: 'sm' | 'md' | 'lg'
  to?: string
  type?: 'button' | 'submit' | 'reset'
  disabled?: boolean
}>(), {
  variant: 'primary',
  size: 'md',
  to: undefined,
  type: 'button',
  disabled: false,
})

const visualVariant = computed<'primary' | 'cream' | 'black' | 'ghost'>(() => {
  switch (props.variant) {
    case 'yellow': return 'cream'
    case 'cyan': return 'primary'
    case 'pink':
    case 'dark': return 'black'
    default: return props.variant as 'primary' | 'cream' | 'black' | 'ghost'
  }
})

const showClickPop = ref(false)
const clickPopKey = ref(0)
let clickPopTimer: ReturnType<typeof setTimeout> | undefined

function onClickVisual() {
  if (props.disabled) return
  clickPopKey.value += 1
  showClickPop.value = true
  if (clickPopTimer) clearTimeout(clickPopTimer)
  clickPopTimer = setTimeout(() => { showClickPop.value = false }, 680)
}

onBeforeUnmount(() => { if (clickPopTimer) clearTimeout(clickPopTimer) })

function onPointerMove(event: PointerEvent) {
  if (props.disabled) return
  const el = event.currentTarget as HTMLElement
  const rect = el.getBoundingClientRect()
  if (!rect.width || !rect.height) return
  const relX = (event.clientX - rect.left) / rect.width - 0.5
  const relY = (event.clientY - rect.top) / rect.height - 0.5
  el.style.setProperty('--cb-tx', (relX * 4).toFixed(2) + 'px')
  el.style.setProperty('--cb-ty', (relY * 3).toFixed(2) + 'px')
  el.style.setProperty('--cb-bgx', (relX * 6).toFixed(2) + 'px')
  el.style.setProperty('--cb-bgy', (relY * 6).toFixed(2) + 'px')
}

function onPointerLeave(event: PointerEvent) {
  const el = event.currentTarget as HTMLElement
  el.style.setProperty('--cb-tx', '0px')
  el.style.setProperty('--cb-ty', '0px')
  el.style.setProperty('--cb-bgx', '0px')
  el.style.setProperty('--cb-bgy', '0px')
}
</script>

<template>
  <NuxtLink v-if='to && !disabled' :to='to' class='comic-btn' :class="['comic-btn--' + visualVariant, 'comic-btn--' + props.size]" @click='onClickVisual' @pointermove='onPointerMove' @pointerleave='onPointerLeave'>
    <slot />
    <span v-if='showClickPop' :key='clickPopKey' class='comic-btn__pop' aria-hidden='true'>Click!</span>
  </NuxtLink>
  <button v-else :type='type' :disabled='disabled' class='comic-btn' :class="['comic-btn--' + visualVariant, 'comic-btn--' + props.size]" @click='onClickVisual' @pointermove='onPointerMove' @pointerleave='onPointerLeave'>
    <slot />
    <span v-if='showClickPop' :key='clickPopKey' class='comic-btn__pop' aria-hidden='true'>Click!</span>
  </button>
</template>

<style scoped>
.comic-btn {
  --cb-ht-color: rgba(42, 43, 46, 0.28);
  --gs-ht-x: 4px; --gs-ht-y: 4px;
  position: relative; isolation: isolate;
  display: inline-flex; align-items: center; justify-content: center; gap: 0.5rem;
  font-family: var(--gs-font-heading, 'Arial Narrow', Impact, sans-serif);
  font-weight: 800; line-height: 1.15; text-transform: uppercase; letter-spacing: 0.07em;
  border: 1.5px solid var(--gs-charcoal);
  border-radius: var(--gs-radius-btn, 10px 14px 10px 16px / 14px 10px 16px 12px);
  cursor: pointer; text-decoration: none;
  transition: transform 180ms var(--gs-ease, ease), background 180ms ease, border-color 180ms ease, --gs-ht-x 180ms var(--gs-ease, ease), --gs-ht-y 180ms var(--gs-ease, ease);
}
.comic-btn::before {
  content: ''; position: absolute; inset: 0 calc(var(--gs-ht-x) * -1) calc(var(--gs-ht-y) * -1) 0; z-index: -1; border-radius: inherit;
  background-image: radial-gradient(var(--cb-ht-color) 1.3px, transparent 2px); background-size: 7px 7px;
  background-position: var(--cb-bgx, 0px) var(--cb-bgy, 0px);
  -webkit-mask-image: linear-gradient(#000, #000), linear-gradient(#000, #000);
  -webkit-mask-size: 100% 100%, calc(100% - var(--gs-ht-x)) calc(100% - var(--gs-ht-y));
  -webkit-mask-repeat: no-repeat; -webkit-mask-position: 0 0; -webkit-mask-composite: xor;
  mask-image: linear-gradient(#000, #000), linear-gradient(#000, #000);
  mask-size: 100% 100%, calc(100% - var(--gs-ht-x)) calc(100% - var(--gs-ht-y));
  mask-repeat: no-repeat; mask-position: 0 0; mask-composite: exclude; pointer-events: none;
  transition: background-position 180ms ease, opacity 180ms ease;
}
@media (hover: hover) and (pointer: fine) {
  .comic-btn:hover:not(:disabled) { --gs-ht-x: 7px; --gs-ht-y: 6px; transform: translate(var(--cb-tx, 0px), calc(-2px + var(--cb-ty, 0px))) scale(1.015); }
}
.comic-btn:active:not(:disabled) { --gs-ht-x: 2px; --gs-ht-y: 2px; transform: translateY(2px) scale(0.97); }
.comic-btn:active:not(:disabled)::before { opacity: 0.65; }
.comic-btn:focus-visible { outline: 3px solid var(--gs-color-focus); outline-offset: 3px; box-shadow: 0 0 0 9px var(--gs-color-text-on-accent); }
.comic-btn--primary:focus-visible, .comic-btn--black:focus-visible { outline-color: var(--gs-color-text-on-accent); box-shadow: 0 0 0 9px var(--gs-color-focus); }
.comic-btn:disabled { opacity: 0.5; cursor: not-allowed; }
.comic-btn:disabled::before { opacity: 0.3; }
.comic-btn--sm { padding: 0.42rem 0.85rem; font-size: 0.7rem; }
.comic-btn--md { padding: 0.62rem 1.15rem; font-size: 0.8rem; }
.comic-btn--lg { padding: 0.82rem 1.55rem; font-size: 0.92rem; }
.comic-btn--primary { background: var(--gs-color-accent); color: var(--gs-color-text-on-accent); }
.comic-btn--primary:hover:not(:disabled) { background: var(--gs-color-accent-hover); }
.comic-btn--cream { background: var(--gs-color-surface-raised); color: var(--gs-color-text); }
.comic-btn--cream:hover:not(:disabled) { background: var(--gs-color-surface-muted); }
.comic-btn--black { background: var(--gs-color-primary); color: var(--gs-color-text-on-accent); border-color: var(--gs-color-border); }
.comic-btn--black:hover:not(:disabled) { background: var(--gs-color-primary-hover); }
.comic-btn--ghost { background: transparent; color: var(--gs-color-text); border-color: var(--gs-color-border); }
.comic-btn--ghost::before { display: none; }
.comic-btn--ghost:hover:not(:disabled) { background: var(--gs-color-secondary); color: var(--gs-color-text); border-color: var(--gs-color-secondary); }
.comic-btn__pop { position: absolute; top: -1rem; right: 0.35rem; z-index: 5; padding: 0.12rem 0.5rem; font-family: var(--gs-font-display, Impact, 'Arial Narrow', sans-serif); font-size: 0.78rem; letter-spacing: 0.04em; color: var(--gs-color-text-on-accent); background: var(--gs-color-accent); border: 1.5px solid var(--gs-charcoal); border-radius: 8px 12px 8px 14px / 12px 8px 14px 10px; pointer-events: none; transform-origin: bottom left; animation: comic-btn-pop 680ms var(--gs-ease, cubic-bezier(0.22, 1, 0.36, 1)) forwards; }
@keyframes comic-btn-pop { 0% { opacity: 0; transform: translateY(6px) scale(0.6) rotate(-8deg); } 35% { opacity: 1; transform: translateY(-2px) scale(1.12) rotate(-4deg); } 70% { opacity: 1; transform: translateY(-4px) scale(1) rotate(-3deg); } 100% { opacity: 0; transform: translateY(-10px) scale(0.96) rotate(-2deg); } }
@media (prefers-reduced-motion: reduce) { .comic-btn { transition: none; } .comic-btn::before { transition: none; } .comic-btn:hover:not(:disabled), .comic-btn:active:not(:disabled) { transform: none; } .comic-btn__pop { display: none; animation: none; } }
</style>
