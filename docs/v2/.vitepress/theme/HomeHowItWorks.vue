<!--
  Copyright 2026 Kdeps, KvK 94834768
  Licensed under the Apache License, Version 2.0
-->
<script setup lang="ts">
import TermCast from './TermCast.vue'

const steps = [
  { n: '01', title: 'Write YAML', cmd: 'kdeps new my-agent', text: 'One command makes the project. Each file in resources/ is one step.', href: '/workflow/quickstart' },
  { n: '02', title: 'Run it', cmd: 'kdeps run --dev', text: 'kdeps serves it as an API and a web page, and loads it again when you save.', href: '/workflow/input-sources' },
  { n: '03', title: 'Test it', cmd: 'kdeps test', text: 'The tests are in the same YAML. A fixed reply takes the place of the model.', href: '/workflow/testing' },
  { n: '04', title: 'Ship it', cmd: 'kdeps build --to package .', text: 'This makes one file. kdeps also makes a container image, a program or a bootable disk.', href: '/deploy/' },
]
</script>

<template>
  <section class="how-it-works">
    <div class="container">
      <h2 class="section-title">How it works</h2>
      <p class="section-sub">Four commands take you from an empty folder to a package that you can ship.</p>

      <div class="grid">
        <ol class="kd-play steps">
          <li v-for="(s, i) in steps" :key="s.n" class="kd-stagger step" :style="{ '--i': i }">
            <span class="step-num">{{ s.n }}</span>
            <div class="step-body">
              <h3><a :href="s.href">{{ s.title }}</a></h3>
              <code class="cmd"><span aria-hidden="true">$ </span>{{ s.cmd }}</code>
              <p>{{ s.text }}</p>
            </div>
          </li>
        </ol>

        <TermCast
          name="test-package"
          title="kdeps test, kdeps build --to package ."
          label="Terminal recording: kdeps test passes three tests, then kdeps build --to package makes the file my-agent-1.0.0.kdeps."
          :width="1082"
          :height="860"
        >Steps 03 and 04, recorded on the project from the first recording.</TermCast>
      </div>
    </div>
  </section>
</template>

<style scoped>
.how-it-works {
  padding: 72px 24px;
  border-top: 1px solid rgba(var(--kd-ink), 0.06);
}

.container {
  max-width: 1120px;
  margin: 0 auto;
}

.section-title {
  font-size: 36px;
  font-weight: 700;
  letter-spacing: -0.02em;
  color: var(--vp-c-text-1);
  margin: 0 0 10px;
}

.section-sub {
  font-size: 16px;
  color: var(--vp-c-text-2);
  margin: 0 0 44px;
}

.grid {
  display: grid;
  grid-template-columns: minmax(0, 5fr) minmax(0, 6fr);
  gap: 56px;
  align-items: center;
}

.steps {
  list-style: none;
  margin: 0;
  padding: 0;
  position: relative;
}

/* The line that joins the step numbers. */
.steps::before {
  content: '';
  position: absolute;
  left: 15px;
  top: 16px;
  bottom: 48px;
  width: 1px;
  background: linear-gradient(var(--vp-c-brand-1), rgba(var(--kd-ink), 0.08));
  transform-origin: top;
}
html.kd-motion .steps:not(.kd-on)::before { transform: scaleY(0); }
html.kd-motion .steps.kd-on::before { animation: kd-grow 1.2s cubic-bezier(0.2, 0.8, 0.2, 1) backwards; }
@keyframes kd-grow { from { transform: scaleY(0); } }

.step {
  display: flex;
  gap: 18px;
  padding-bottom: 28px;
  position: relative;
}
.step:last-child { padding-bottom: 0; }

.step-num {
  width: 32px;
  height: 32px;
  border-radius: 50%;
  background: var(--vp-c-bg);
  border: 1px solid var(--vp-c-brand-1);
  display: flex;
  align-items: center;
  justify-content: center;
  font-family: var(--vp-font-family-mono);
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.05em;
  color: var(--vp-c-brand-1);
  flex-shrink: 0;
}

.step-body { min-width: 0; }

.step-body h3 {
  font-size: 17px;
  font-weight: 600;
  line-height: 32px;
  margin: 0 0 6px;
}
.step-body h3 a { color: var(--vp-c-text-1); text-decoration: none; transition: color 0.15s ease; }
.step-body h3 a:hover { color: var(--vp-c-brand-1); }

.cmd {
  display: inline-block;
  max-width: 100%;
  overflow-x: auto;
  white-space: nowrap;
  font-family: var(--vp-font-family-mono);
  font-size: 13px;
  color: var(--vp-c-text-1);
  background: rgba(var(--kd-ink), 0.04);
  border: 1px solid rgba(var(--kd-ink), 0.08);
  border-radius: 4px;
  padding: 4px 10px;
  margin-bottom: 8px;
}
.cmd span { color: var(--vp-c-brand-1); user-select: none; }

.step-body p {
  font-size: 14px;
  line-height: 1.65;
  color: var(--vp-c-text-2);
  margin: 0;
}

@media (max-width: 960px) {
  .grid { grid-template-columns: minmax(0, 1fr); gap: 36px; }
}
</style>
