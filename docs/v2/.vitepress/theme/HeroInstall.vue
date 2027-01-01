<!--
  Copyright 2026 Kdeps, KvK 94834768
  Licensed under the Apache License, Version 2.0
-->
<script setup lang="ts">
// The install command under the hero buttons, with a copy button.
import { ref } from 'vue'

const cmd = 'brew install kdeps/tap/kdeps'
const copied = ref(false)

async function copy() {
  try {
    await navigator.clipboard.writeText(cmd)
    copied.value = true
    setTimeout(() => { copied.value = false }, 1600)
  } catch { /* no clipboard access: the command stays selectable */ }
}
</script>

<template>
  <div class="hero-install">
    <div class="chip">
      <code><span class="prompt" aria-hidden="true">$</span> {{ cmd }}</code>
      <button type="button" @click="copy" :aria-label="copied ? 'Copied' : 'Copy the install command'">
        {{ copied ? 'Copied' : 'Copy' }}
      </button>
    </div>
    <p>No account and no API key. <a href="/start/installation">Without Homebrew, and Windows -></a></p>
  </div>
</template>

<style scoped>
.hero-install {
  margin-top: 28px;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 10px;
}

.chip {
  display: inline-flex;
  align-items: center;
  gap: 14px;
  max-width: 100%;
  padding: 7px 7px 7px 16px;
  background: rgba(var(--kd-paper), 0.7);
  border: 1px solid rgba(var(--kd-ink), 0.12);
  border-radius: 999px;
  backdrop-filter: blur(6px);
}

code {
  font-family: var(--vp-font-family-mono);
  font-size: 13.5px;
  color: var(--vp-c-text-1);
  white-space: nowrap;
  overflow-x: auto;
  background: none;
  padding: 0;
}

.prompt { color: var(--vp-c-brand-1); margin-right: 6px; user-select: none; }

button {
  flex: none;
  font-family: var(--vp-font-family-mono);
  font-size: 11px;
  font-weight: 600;
  min-width: 9ch; /* "Copy" and "Copied" keep one width */
  padding: 5px 12px;
  color: var(--vp-c-text-1);
  background: rgba(var(--kd-ink), 0.05);
  border: 1px solid rgba(var(--kd-ink), 0.1);
  border-radius: 999px;
  cursor: pointer;
  position: relative;
  transition: color 0.15s ease, border-color 0.15s ease, transform 0.15s ease;
}
button::before { content: ''; position: absolute; inset: -8px; } /* 40px hit area */
button:hover { color: var(--vp-c-brand-1); border-color: var(--vp-c-brand-1); }
button:focus-visible { outline: 2px solid var(--vp-c-brand-1); outline-offset: 2px; }
html.kd-motion button:active { transform: scale(0.96); }

@media (max-width: 480px) {
  .chip { gap: 8px; padding-left: 14px; }
  code { font-size: 12px; }
}

p { margin: 0; font-size: 13px; color: var(--vp-c-text-3); }
p a { color: var(--vp-c-brand-1); text-decoration: none; white-space: nowrap; }
p a:hover { text-decoration: underline; }
</style>
