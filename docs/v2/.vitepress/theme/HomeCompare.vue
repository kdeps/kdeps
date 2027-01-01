<!--
  Copyright 2026 Kdeps, KvK 94834768
  Licensed under the Apache License, Version 2.0
-->
<script setup lang="ts">
// The same table as the README and start/why-kdeps.md: change all three.
const cols = ['kdeps', 'Visual workflow builder', 'Agent framework (code)', 'Hosted agent platform']
const rows: string[][] = [
  ['You write', 'YAML files', 'A flow in a web editor', 'Python or TypeScript', 'Settings in a web console'],
  ['The logic lives in', 'Git', 'The database of the tool', 'Git', 'The servers of the vendor'],
  ['Runs offline with a local model', 'Yes', 'If you set it up', 'If you build it', 'No'],
  ['Bill for each model call', 'No, with local models', 'Depends on the model', 'Depends on the model', 'Depends on the plan'],
  ['You install', 'One binary', 'An app or a server, with its database', 'Libraries in your own app', 'Nothing'],
  ['API server with a queue and tokens', 'Built in', 'Built in', 'You write it or add a server product', 'Built in'],
  ['A run goes on after a crash', 'No', 'Depends on the tool', 'With some, such as LangGraph', 'Depends on the vendor'],
  ['Ships with its model as a binary or an ISO', 'Yes', 'No', 'If you build it', 'No'],
]
</script>

<template>
  <section class="compare">
    <div class="container">
      <h2 class="section-title">The whole agent is a folder of files</h2>
      <p class="section-sub">A visual builder keeps the logic in its database. A code framework leaves the server for you to write. A hosted platform runs on the servers of the vendor. kdeps keeps the logic in git and ships it with its model. It has no visual editor and fewer integrations than the large builders. <a href="/start/why-kdeps">Compare it with n8n, Dify, LangChain and others</a>.</p>

      <div class="table-wrap" tabindex="0" role="region" aria-label="Comparison of kdeps with other tools">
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
              <td v-for="(c, i) in r.slice(1)" :key="i" :class="{ us: i === 0 }">{{ c }}</td>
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

.section-sub a {
  color: var(--vp-c-brand-1);
  text-decoration: underline;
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
  min-width: 760px;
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
  table { min-width: 720px; font-size: 13px; }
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
