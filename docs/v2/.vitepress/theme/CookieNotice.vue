<!--
  Copyright 2026 Kdeps, KvK 94834768
  Licensed under the Apache License, Version 2.0
-->
<script setup>
import { onMounted, ref } from 'vue'

// The site sets no cookies, so there is nothing to consent to: this notice
// says so once. Dismissing it stores one local storage key, named on /privacy.
const KEY = 'kdeps-cookie-notice'
const show = ref(false)

onMounted(() => {
  try { show.value = localStorage.getItem(KEY) !== 'seen' } catch (e) { show.value = true }
})

function dismiss() {
  show.value = false
  try { localStorage.setItem(KEY, 'seen') } catch (e) { /* private mode: show again next visit */ }
}
</script>

<template>
  <div v-if="show" class="cookie-notice" role="region" aria-label="Cookie notice">
    <p>
      <strong>No cookies, no tracking.</strong>
      <span class="more">This site remembers only your light or dark theme choice and that you saw this notice, in your own browser.</span>
      <a href="/privacy">Privacy policy</a>
    </p>
    <button type="button" @click="dismiss">Got it</button>
  </div>
</template>

<style scoped>
.cookie-notice {
  position: fixed;
  left: 16px;
  right: 16px;
  bottom: 16px;
  z-index: 100;
  max-width: 640px;
  margin: 0 auto;
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 14px 16px;
  background: var(--vp-c-bg-elv);
  border: 1px solid rgba(var(--kd-ink), 0.15);
  border-radius: 2px;
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.12);
}

.cookie-notice p {
  margin: 0;
  flex: 1;
  font-size: 14px;
  line-height: 1.5;
  color: var(--vp-c-text-2);
}

/* The template drops the space between these parts. */
.cookie-notice .more,
.cookie-notice a { margin-left: 0.35em; }

.cookie-notice strong {
  color: var(--vp-c-text-1);
}

.cookie-notice a {
  color: var(--vp-c-brand-1);
  text-decoration: underline;
}

.cookie-notice button {
  flex: none;
  padding: 8px 16px;
  font-size: 14px;
  font-weight: 600;
  color: #080808;
  background: var(--kd-cyan);
  border: 1px solid var(--kd-cyan);
  border-radius: 2px;
  cursor: pointer;
  transition: transform 0.15s ease;
}

.cookie-notice button:focus-visible { outline: 2px solid var(--vp-c-brand-1); outline-offset: 2px; }
html.kd-motion .cookie-notice button:active { transform: scale(0.96); }

.cookie-notice button:hover {
  background: var(--kd-cyan-hover);
}

/* Phones: a short bar. The notice must not hide the first screen of a page. */
@media (max-width: 520px) {
  .cookie-notice { left: 8px; right: 8px; bottom: 8px; gap: 10px; padding: 8px 10px; }
  .cookie-notice p { font-size: 12.5px; line-height: 1.4; }
  .cookie-notice .more { display: none; }
  .cookie-notice button { padding: 6px 12px; font-size: 13px; }
}
</style>
