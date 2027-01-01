<!--
  Copyright 2026 Kdeps, KvK 94834768
  Licensed under the Apache License, Version 2.0
-->
<script setup lang="ts">
import { ref } from 'vue'

const install = 'brew install kdeps/tap/kdeps && kdeps new my-agent'
const copied = ref(false)

async function copy() {
  try {
    await navigator.clipboard.writeText(install)
    copied.value = true
    setTimeout(() => { copied.value = false }, 1600)
  } catch { /* no clipboard access: the command stays selectable */ }
}
</script>

<template>
  <section class="start">
    <div class="container">
      <h2 class="section-title">Your first workflow, on your machine</h2>
      <p class="section-sub">Install kdeps and make a project. The quickstart does the rest in about five minutes.</p>

      <div class="cmd">
        <code><span class="prompt">$</span> {{ install }}</code>
        <button type="button" @click="copy" :aria-label="copied ? 'Copied' : 'Copy the install command'">
          {{ copied ? 'Copied' : 'Copy' }}
        </button>
      </div>
      <p class="alt">Without Homebrew, and on Windows: see the <a href="/start/installation">installation guide</a>.</p>

      <div class="actions">
        <a class="primary" href="/workflow/quickstart">Build a workflow now</a>
        <a class="secondary" href="https://github.com/kdeps/kdeps" target="_blank" rel="noopener">Star on GitHub</a>
      </div>
    </div>
  </section>
</template>

<style scoped>
.start {
  padding: 96px 24px 80px;
  border-top: 1px solid rgba(var(--kd-ink), 0.06);
  text-align: center;
}

.container { max-width: 720px; margin: 0 auto; }


.section-title {
  font-size: 40px;
  font-weight: 700;
  letter-spacing: -0.02em;
  color: var(--vp-c-text-1);
  margin: 0 0 10px;
}

.section-sub { font-size: 17px; color: var(--vp-c-text-2); margin: 0 0 32px; }

.cmd {
  display: flex;
  align-items: center;
  gap: 12px;
  text-align: left;
  background: var(--vp-c-bg-soft);
  border: 1px solid rgba(var(--kd-ink), 0.1);
  border-radius: 2px;
  padding: 12px 12px 12px 18px;
}

.cmd code {
  flex: 1;
  font-family: var(--vp-font-family-mono);
  font-size: 14px;
  color: var(--vp-c-text-1);
  overflow-x: auto;
  white-space: nowrap;
  background: none;
  padding: 0;
}

.prompt { color: var(--vp-c-brand-1); margin-right: 6px; user-select: none; }

.cmd button {
  flex: none;
  font-family: var(--vp-font-family-mono);
  font-size: 12px;
  font-weight: 600;
  color: var(--vp-c-text-1);
  background: transparent;
  border: 1px solid rgba(var(--kd-ink), 0.15);
  border-radius: 2px;
  padding: 6px 12px;
  min-width: 10ch; /* "Copy" and "Copied" keep one width, so the row does not jump */
  position: relative;
  cursor: pointer;
  transition: color 0.15s ease, border-color 0.15s ease, transform 0.15s ease;
}

.cmd button::before { content: ''; position: absolute; inset: -6px; } /* 40px hit area */
.cmd button:hover { border-color: var(--vp-c-brand-1); color: var(--vp-c-brand-1); }
.cmd button:focus-visible { outline: 2px solid var(--vp-c-brand-1); outline-offset: 2px; }
html.kd-motion .cmd button:active { transform: scale(0.96); }

.alt { font-size: 13px; color: var(--vp-c-text-3); margin: 12px 0 36px; }
.alt a { color: var(--vp-c-brand-1); text-decoration: underline; text-underline-offset: 2px; }

.actions { display: flex; justify-content: center; gap: 12px; flex-wrap: wrap; }

.actions a {
  display: inline-block;
  border-radius: 2px;
  padding: 12px 28px;
  font-size: 15px;
  font-weight: 600;
  text-decoration: none;
  transition: background-color 0.15s ease, border-color 0.15s ease, transform 0.15s ease;
}

html.kd-motion .actions a:active { transform: scale(0.96); }

.primary { background: var(--kd-cyan); color: #080808; border: 1px solid var(--kd-cyan); }
.primary:hover { background: var(--kd-cyan-hover); border-color: var(--kd-cyan-hover); }
.secondary { color: var(--vp-c-text-1); border: 1px solid rgba(var(--kd-ink), 0.15); }
.secondary:hover { border-color: rgba(var(--kd-ink), 0.35); }

@media (max-width: 768px) {
  .start { padding: 64px 16px 56px; }
  .section-title { font-size: 30px; }
  /* The whole command shows on a phone: it wraps and does not scroll. */
  .cmd { padding-left: 14px; }
  .cmd code { white-space: normal; font-size: 13px; line-height: 1.6; }
}
</style>
