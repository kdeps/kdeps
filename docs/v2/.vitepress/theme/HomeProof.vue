<!--
  Copyright 2026 Kdeps, KvK 94834768
  Licensed under the Apache License, Version 2.0
-->
<script setup lang="ts">
// Facts under the hero. Each one is checkable: no counts, logos or quotes.
const facts = [
  { value: 'Apache 2.0', label: 'open source', href: 'https://github.com/kdeps/kdeps/blob/main/LICENSE' },
  { value: 'Offline', label: 'runs with no network', href: '/start/local-models' },
  { value: 'HTTP · MCP · A2A', label: 'serve it as', href: '/workflow/input-sources' },
  { value: 'Binary · ISO · Docker · K8s', label: 'ship it as', href: '/deploy/' },
  { value: 'NVIDIA Inception', label: 'program member', href: '' },
]
</script>

<template>
  <section class="proof" aria-label="kdeps at a glance">
    <ul class="container">
      <li v-for="f in facts" :key="f.value">
        <component :is="f.href ? 'a' : 'span'" :href="f.href || undefined" class="fact">
          <span class="value">{{ f.value }}</span>
          <span class="label">{{ f.label }}</span>
        </component>
      </li>
    </ul>
  </section>
</template>

<style scoped>
.proof {
  border-top: 1px solid rgba(var(--kd-ink), 0.06);
  padding: 28px 24px;
}

.container {
  max-width: 1120px;
  margin: 0 auto;
  padding: 0;
  list-style: none;
  display: grid;
  grid-template-columns: 1fr 1fr 1.2fr 1.7fr 1.2fr;
  gap: 0;
}

li + li { border-left: 1px solid rgba(var(--kd-ink), 0.06); }

.fact {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;
  padding: 4px 12px;
  text-align: center;
  text-decoration: none;
}

.value {
  font-size: 15px;
  font-weight: 600;
  color: var(--vp-c-text-1);
  letter-spacing: -0.01em;
  white-space: nowrap;
}

a.fact:hover .value { color: var(--vp-c-brand-1); }

.label {
  font-family: var(--vp-font-family-mono);
  font-size: 10px;
  letter-spacing: 0.1em;
  text-transform: uppercase;
  color: var(--vp-c-text-3);
}

@media (max-width: 768px) {
  .container { grid-template-columns: repeat(2, 1fr); row-gap: 20px; }
  li + li { border-left: 0; }
  /* The long fact gets a full row, so no value wraps. */
  li:nth-child(4) { grid-column: 1 / -1; order: 1; }
}

@media (max-width: 960px) and (min-width: 769px) {
  .container { grid-template-columns: repeat(6, 1fr); row-gap: 20px; }
  li { grid-column: span 2; }
  li:nth-child(4), li:nth-child(5) { grid-column: span 3; }
  li:nth-child(4) { border-left: 0; }
}
</style>
