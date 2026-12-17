<script setup lang="ts">
withDefaults(defineProps<{ tone?: "light" | "dark" | "yellow"; tail?: "bottom-left" | "bottom-right" | "top-left" }>(), { tone: "light", tail: "bottom-left" })
</script>
<template><div class="speech-bubble" :class="['speech-bubble--' + tone, 'speech-bubble--' + tail]"><slot /></div></template>
<style scoped>
.speech-bubble { --gs-ht-x: 4px; --gs-ht-y: 4px; position: relative; isolation: isolate; padding: 0.65rem 0.9rem; font-weight: 600; line-height: 1.5; border: 1.5px solid var(--gs-charcoal); border-radius: 14px 20px 14px 22px / 20px 14px 22px 16px; }
.speech-bubble::before { content: ""; position: absolute; inset: 0 calc(var(--gs-ht-x) * -1) calc(var(--gs-ht-y) * -1) 0; z-index: -1; border-radius: inherit; background-image: radial-gradient(rgba(42, 43, 46, 0.2) 1.1px, transparent 1.8px); background-size: 7px 7px; -webkit-mask-image: linear-gradient(#000, #000), linear-gradient(#000, #000); -webkit-mask-size: 100% 100%, calc(100% - var(--gs-ht-x)) calc(100% - var(--gs-ht-y)); -webkit-mask-repeat: no-repeat; -webkit-mask-position: 0 0; -webkit-mask-composite: xor; mask-image: linear-gradient(#000, #000), linear-gradient(#000, #000); mask-size: 100% 100%, calc(100% - var(--gs-ht-x)) calc(100% - var(--gs-ht-y)); mask-repeat: no-repeat; mask-position: 0 0; mask-composite: exclude; pointer-events: none; }
.speech-bubble::after { content: ""; position: absolute; width: 15px; height: 15px; background: inherit; transform: rotate(45deg) skew(12deg, 12deg); }
.speech-bubble--light { background: var(--gs-color-surface-raised); color: var(--gs-color-text); }
.speech-bubble--yellow { background: var(--gs-color-surface-raised); color: var(--gs-color-text); }
.speech-bubble--dark { background: var(--gs-color-primary); color: var(--gs-color-text-on-accent); border-color: var(--gs-color-border); }
.speech-bubble--bottom-left::after { left: 30px; bottom: -8px; border-right: 1.5px solid var(--gs-charcoal); border-bottom: 1.5px solid var(--gs-charcoal); }
.speech-bubble--dark.speech-bubble--bottom-left::after { border-color: var(--gs-color-border); }
.speech-bubble--bottom-right::after { right: 30px; bottom: -8px; border-right: 1.5px solid var(--gs-charcoal); border-bottom: 1.5px solid var(--gs-charcoal); }
.speech-bubble--dark.speech-bubble--bottom-right::after { border-color: var(--gs-color-border); }
.speech-bubble--top-left::after { left: 30px; top: -8px; border-left: 1.5px solid var(--gs-charcoal); border-top: 1.5px solid var(--gs-charcoal); }
.speech-bubble--dark.speech-bubble--top-left::after { border-color: var(--gs-color-border); }
</style>