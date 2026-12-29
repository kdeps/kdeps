<!--
  Copyright 2026 Kdeps, KvK 94834768
  Licensed under the Apache License, Version 2.0
-->
<script setup lang="ts">
// The same comparison as the README: categories, not named products.
const cols = ['kdeps', 'Hosted agent platform', 'Agent code you write yourself']
const rows: [string, string, string, string][] = [
  ['Runs on your own hardware, offline', 'Yes', 'No', 'If you build it'],
  ['Bill per model call', 'No, with local models', 'Yes', 'Depends on the model'],
  ['Your data leaves your network', 'Only if a step sends it', 'Yes', 'Depends on the model'],
  ['Logic you review in a pull request', 'YAML', 'Usually a web editor', 'Code'],
  ['Queue, retries, auth, rate limits', 'Built in', 'Built in', 'You write them'],
  ['Ships as a binary or bootable ISO', 'Yes', 'No', 'If you build it'],
]
</script>

<template>
  <section class="compare">
    <div class="container">
      <h2 class="section-title">Own the whole stack, without writing it</h2>
      <p class="section-sub">A hosted platform runs your agents for you, on its servers. Hand-written code runs anywhere, once you build the plumbing. kdeps is the plumbing, on your hardware.</p>

      <div class="table-wrap">
        <table>
          <thead>
            <tr>
              <th scope="col"><span class="sr-only">Capability</span></th>
              <th v-for="(c, i) in cols" :key="c" scope="col" :class="{ us: i === 0 }">{{ c }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="r in rows" :key="r[0]">
              <th scope="row">{{ r[0] }}</th>
              <td class="us">{{ r[1] }}</td>
              <td>{{ r[2] }}</td>
              <td>{{ r[3] }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </section>
</template>

<style scoped>
.compare {
  padding: 72px 24px;
  border-top: 1px solid rgba(var(--kd-ink), 0.06);
}

.container { max-width: 1120px; margin: 0 auto; }


.section-title {
  font-size: 36px;
  font-weight: 700;
  letter-spacing: -0.02em;
  color: var(--vp-c-text-1);
  margin: 0 0 8px;
}

.section-sub {
  max-width: 680px;
  font-size: 16px;
  color: var(--vp-c-text-2);
  margin: 0 0 40px;
}

.table-wrap { overflow-x: auto; -webkit-overflow-scrolling: touch; }

table {
  width: 100%;
  min-width: 640px;
  border-collapse: collapse;
  font-size: 14px;
}

th, td {
  text-align: left;
  padding: 14px 16px;
  border-bottom: 1px solid rgba(var(--kd-ink), 0.06);
  color: var(--vp-c-text-2);
  vertical-align: top;
}

thead th {
  font-family: var(--vp-font-family-mono);
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.08em;
  text-transform: uppercase;
  color: var(--vp-c-text-3);
}

tbody th { font-weight: 500; color: var(--vp-c-text-1); }

.us {
  background: rgba(0, 229, 255, 0.05);
  color: var(--vp-c-text-1);
  font-weight: 600;
}

thead .us { color: var(--vp-c-brand-1); border-top: 2px solid var(--kd-cyan); }

.sr-only {
  position: absolute; width: 1px; height: 1px; padding: 0; margin: -1px;
  overflow: hidden; clip: rect(0, 0, 0, 0); border: 0;
}

@media (max-width: 768px) {
  .compare { padding: 48px 16px; }
  .section-title { font-size: 28px; }
  /* Phones: the row names stay in view while the three columns scroll. */
  table { min-width: 560px; font-size: 13px; }
  th, td { padding: 12px 10px; }
  thead th:first-child, tbody th {
    position: sticky;
    left: 0;
    z-index: 1;
    width: 128px;
    min-width: 128px;
    background: var(--vp-c-bg);
    box-shadow: 1px 0 0 rgba(var(--kd-ink), 0.08);
  }
}
</style>
