<!--
  Copyright 2026 Kdeps, KvK 94834768
  Licensed under the Apache License, Version 2.0
-->
<script setup>
import { computed, onMounted, onUnmounted, ref } from 'vue'
import TermCast from './TermCast.vue'

const active = ref(0)
const root = ref(null)
let touched = false
let paused = false
let tabTimer
let io

const lines = computed(() => files[active.value].html.split('\n'))

function pick(i) {
  touched = true
  active.value = i
}

onMounted(() => {
  if (!document.documentElement.classList.contains('kd-motion')) return
  io = new IntersectionObserver(([e]) => { paused = !e.isIntersecting }, { threshold: 0.3 })
  io.observe(root.value)
  // Cycle the file tabs like a demo until the visitor picks one.
  tabTimer = setInterval(() => {
    if (!touched && !paused) active.value = (active.value + 1) % files.length
  }, 9000)
})

onUnmounted(() => {
  clearInterval(tabTimer)
  io?.disconnect()
})

const K = (v) => `<span class="k">${v}</span>`
const S = (v) => `<span class="s">${v}</span>`
const N = (v) => `<span class="n">${v}</span>`
const O = (v) => `<span class="o">${v}</span>`

const T = (v) => `<span class="t">${v}</span>`
const D = (v) => `<span class="d">${v}</span>`
const P = (v) => `<span class="pr">${v}</span>`
const R = (v) => `<span class="re">${v}</span>`

const files = [
  {
    name: 'resources/llm.yaml',
    note: 'Step 1 checks the question and asks the model.',
    html: [
      `${K('actionId')}${O(': ')}${S('llm')}   ${D('# the name of this step')}`,
      `${K('validations')}${O(':')}`,
      `  ${K('check')}${O(':')}`,
      `    ${O('- ')}${S("get('q') != ''")}   ${D('# empty q: 400, no model call')}`,
      `  ${K('error')}${O(':')}`,
      `    ${K('code')}${O(': ')}${N('400')}`,
      `    ${K('message')}${O(': ')}${S('"\'q\' is required"')}`,
      `${K('chat')}${O(':')}`,
      `  ${K('model')}${O(':')}`,
      `    ${K('name')}${O(': ')}${S('pybot')}   ${D('# local, no API key')}`,
      `  ${K('context')}${O(':')}`,
      `    ${K('prompt')}${O(': ')}${S('"{{ get(\'q\') }}"')}`,
    ].join('\n'),
  },
  {
    name: 'resources/response.yaml',
    note: 'Step 2 runs after step 1 and makes the JSON reply.',
    html: [
      `${K('actionId')}${O(': ')}${S('response')}`,
      `${K('flow')}${O(':')}`,
      `  ${K('requires')}${O(': ')}${S('[llm]')}   ${D('# run after the step llm')}`,
      `${K('apiResponse')}${O(':')}`,
      `  ${K('success')}${O(': ')}${N('true')}`,
      `  ${K('response')}${O(':')}`,
      `    ${D('# the text that the step llm made')}`,
      `    ${K('answer')}${O(': ')}${S("get('llm').message.content")}`,
      `    ${K('model')}${O(': ')}${S("get('llm').model")}   ${D('# the model that answered')}`,
    ].join('\n'),
  },
  {
    name: 'workflow.yaml',
    note: 'The name, the API route and the tests.',
    html: [
      `${K('apiVersion')}${O(': ')}${S('kdeps.io/v1')}`,
      `${K('kind')}${O(': ')}${S('Workflow')}`,
      `${K('metadata')}${O(':')}`,
      `  ${K('name')}${O(': ')}${S('my-agent')}`,
      `  ${K('version')}${O(': ')}${S('"1.0.0"')}`,
      `  ${K('targetActionId')}${O(': ')}${S('response')}   ${D('# its output is the reply')}`,
      `${K('deploy')}${O(':')}`,
      `  ${K('apiServer')}${O(':')}`,
      `    ${K('portNum')}${O(': ')}${N('16395')}`,
      `    ${K('routes')}${O(':')}`,
      `      ${O('- ')}${K('path')}${O(': ')}${S('/api/v1/chat')}`,
      `        ${K('methods')}${O(': ')}${S('[POST]')}`,
      `${K('evals')}${O(':')}   ${D('# kdeps test runs these')}`,
      `  ${O('- ')}${K('name')}${O(': ')}${S('rejects an empty question')}`,
    ].join('\n'),
  },
]

const providers = [
  'Ollama', 'llamafile', 'OpenAI', 'Anthropic', 'Google', 'OpenRouter', 'Groq',
  'Mistral', 'DeepSeek', 'xAI', 'Cohere', 'Together', 'Perplexity',
  'Hugging Face', 'Cloudflare', 'Bedrock', 'watsonx',
]
</script>

<template>
  <div class="hero-code-section">
    <div ref="root" class="hero-code-container">
      <div class="demo">
        <div class="pane">
          <p class="pane-label"><span class="num">1</span>You write short YAML files</p>
          <div class="hero-window">
            <div class="titlebar">
              <div class="tabs">
                <button
                  v-for="(f, i) in files"
                  :key="i"
                  :class="['tab', { active: active === i }]"
                  @click="pick(i)"
                >{{ f.name }}</button>
              </div>
            </div>

            <pre class="code-body"><code :key="active"><span
              v-for="(l, i) in lines"
              :key="i"
              class="ln"
              :style="{ animationDelay: `${i * 25}ms` }"
              v-html="l || ' '"
            ></span></code></pre>
            <p class="file-note">{{ files[active].note }}</p>
          </div>
        </div>

        <div class="link" aria-hidden="true"><span></span></div>

        <div class="pane">
          <p class="pane-label"><span class="num">2</span>kdeps runs them as an API and a web page</p>
          <TermCast
            name="quickstart"
            title="kdeps new my-agent, kdeps run --dev, curl"
            label="Terminal recording: kdeps new my-agent makes a project, kdeps run --dev starts the server, and a curl command gets a JSON answer."
            :width="1082"
            :height="830"
          >A real session. This answer is from PyBot, a small test chatbot with fixed answers. <code>kdeps model llama3.2</code> selects a real local model. <a href="/workflow/quickstart">Do the same in five minutes -></a></TermCast>
        </div>
      </div>

      <div class="providers">
        <p class="providers-note">A local model, or a cloud model with your own key.</p>
        <div class="marquee">
          <p class="track">
            <span v-for="p in providers" :key="p">{{ p }}</span>
          </p>
          <p class="track clone" aria-hidden="true">
            <span v-for="p in providers" :key="p">{{ p }}</span>
          </p>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.hero-code-section {
  padding: 0 24px 64px;
}

.hero-code-container {
  max-width: 1180px;
  margin: 0 auto;
}

/* Two panes: the files on the left, the recording on the right. */
.demo {
  display: grid;
  grid-template-columns: minmax(0, 5fr) 28px minmax(0, 6fr);
  align-items: stretch;
}

.pane { min-width: 0; display: flex; flex-direction: column; }
.pane .hero-window { flex: 1; display: flex; flex-direction: column; }
.pane .code-body { flex: 1; }

.pane-label {
  display: flex;
  align-items: center;
  gap: 10px;
  margin: 0 0 12px;
  font-size: 15px;
  font-weight: 600;
  color: var(--vp-c-text-1);
}

.num {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 22px;
  height: 22px;
  border-radius: 50%;
  font-family: var(--vp-font-family-mono);
  font-size: 11px;
  color: var(--vp-c-brand-1);
  background: var(--vp-c-brand-soft);
  border: 1px solid var(--vp-c-brand-1);
}

/* The line between the panes, with a dot that travels along it. */
.link { position: relative; align-self: stretch; }
.link span {
  position: absolute;
  top: 190px;
  left: 0;
  right: 0;
  height: 1px;
  background: linear-gradient(90deg, transparent, var(--vp-c-brand-1));
  opacity: 0.7;
}
.link span::after {
  content: '';
  position: absolute;
  top: -3px;
  left: 0;
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: var(--vp-c-brand-1);
  box-shadow: 0 0 10px var(--vp-c-brand-1);
  opacity: 0;
}
html.kd-motion .link span::after { animation: kd-link 2.4s ease-in-out infinite; }
@keyframes kd-link {
  0% { transform: translateX(0); opacity: 0; }
  20%, 80% { opacity: 1; }
  100% { transform: translateX(22px); opacity: 0; }
}

.file-note {
  margin: 0;
  padding: 9px 16px 10px;
  font-family: var(--vp-font-family-base);
  font-size: 12px;
  line-height: 1.5;
  color: var(--hw-dim);
  background: var(--hw-term);
}

.cast :deep(figcaption a) { color: #00e5ff; white-space: nowrap; text-decoration: underline; }

.hero-window {
  /* Light window in light mode, dark window in dark mode. */
  --hw-bg: #fafafa;
  --hw-bar: rgba(0, 131, 156, 0.05);
  --hw-line: rgba(0, 0, 0, 0.08);
  --hw-text: #24292f;
  --hw-dim: rgba(36, 41, 47, 0.7);
  --hw-tab: rgba(0, 0, 0, 0.62);
  --hw-tab-hover: rgba(0, 0, 0, 0.75);
  --hw-tab-on: rgba(0, 0, 0, 0.85);
  --hw-term: rgba(0, 0, 0, 0.03);
  --hw-k: #d6246e;
  --hw-s: #9a6700;
  --hw-n: #c2410c;
  --hw-accent: #007489;
  color: var(--hw-text);
  font-family: var(--vp-font-family-mono);
  font-size: 12.5px;
  line-height: 1.7;
  background: var(--hw-bg);
  border: 1px solid var(--hw-line);
  border-radius: 6px;
  overflow: hidden;
  width: 100%;
  box-shadow: var(--vp-shadow-3);
}

.dark .hero-window {
  --hw-bg: #070707;
  --hw-bar: rgba(0, 229, 255, 0.04);
  --hw-line: rgba(255, 255, 255, 0.07);
  --hw-text: #c8cce8;
  --hw-dim: rgba(200, 204, 232, 0.62);
  --hw-tab: rgba(255, 255, 255, 0.55);
  --hw-tab-hover: rgba(255, 255, 255, 0.7);
  --hw-tab-on: rgba(255, 255, 255, 0.85);
  --hw-term: rgba(0, 0, 0, 0.25);
  --hw-k: #FF2D78;
  --hw-s: #FFD60A;
  --hw-n: #FF9500;
  --hw-accent: #00E5FF;
}

.titlebar {
  display: flex;
  align-items: stretch;
  gap: 10px;
  padding: 6px 14px 0;
  background: var(--hw-bar);
  border-bottom: 1px solid var(--hw-line);
}

.tabs { display: flex; overflow-x: auto; scrollbar-width: none; }

.tab {
  font-family: var(--vp-font-family-mono);
  font-size: 11px;
  padding: 6px 10px 8px;
  color: var(--hw-tab);
  background: transparent;
  border: none;
  border-bottom: 2px solid transparent;
  cursor: pointer;
  white-space: nowrap;
  position: relative;
  transition: color 0.15s ease;
}

.tab::before { content: ''; position: absolute; inset: -6px 0; } /* 40px hit area; no overlap with the next tab */

.tab:hover { color: var(--hw-tab-hover); }
.tab:focus-visible { outline: 1px solid var(--hw-accent); outline-offset: -2px; }
.tab.active { color: var(--hw-tab-on); border-bottom-color: var(--hw-accent); }

.code-body {
  margin: 0;
  padding: 12px 16px;
  color: var(--hw-text);
  overflow-x: auto;
  white-space: pre;
  height: 330px;
  border-bottom: 1px solid var(--hw-line);
}

.code-body code {
  font-family: inherit;
  font-size: inherit;
  color: inherit;
  background: transparent;
  padding: 0;
  border: none;
}

:deep(.k) { color: var(--hw-k); }
:deep(.s) { color: var(--hw-s); }
:deep(.n) { color: var(--hw-n); }
:deep(.o) { color: var(--hw-accent); }
:deep(.t) { color: var(--hw-accent); }
:deep(.d) { color: var(--hw-dim); }
:deep(.pr) { color: var(--hw-accent); user-select: none; }
:deep(.re) { color: var(--hw-text); opacity: 0.8; }

/* Code lines slide in on each tab change. */
.ln { display: block; }
html.kd-motion .ln { animation: kd-line 0.3s ease both; }
@keyframes kd-line {
  from { opacity: 0; transform: translateX(-6px); }
  to { opacity: 1; transform: none; }
}

/* Provider strip: a wrapped list when static, a looping marquee with motion. */
.providers { margin-top: 28px; }
.providers-note {
  font-family: var(--vp-font-family-mono);
  font-size: 13px;
  font-weight: 500;
  color: var(--vp-c-text-2);
  text-align: center;
  margin: 0 0 8px;
}
.marquee { overflow: hidden; }
.track.clone { display: none; }

/* With motion the list is one line that loops; the copy makes the loop seamless. */
html.kd-motion .marquee {
  display: flex;
  -webkit-mask-image: linear-gradient(90deg, transparent, #000 12%, #000 88%, transparent);
  mask-image: linear-gradient(90deg, transparent, #000 12%, #000 88%, transparent);
}
html.kd-motion .track {
  display: flex;
  flex: none;
  flex-wrap: nowrap;
  justify-content: flex-start;
  padding-right: 36px;
  animation: kd-marquee 40s linear infinite;
}
html.kd-motion .marquee:hover .track { animation-play-state: paused; }
@keyframes kd-marquee { to { transform: translateX(-100%); } }

.track {
  margin: 0;
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 8px 36px;
  font-family: var(--vp-font-family-mono);
  font-size: 13px;
  color: var(--vp-c-text-2);
  white-space: nowrap;
}

@media (max-width: 960px) {
  .hero-code-section { padding: 0 16px 48px; }
  .demo { grid-template-columns: minmax(0, 1fr); row-gap: 28px; }
  .link { display: none; }
  .pane .code-body { flex: none; height: 330px; }
}
@media (max-width: 640px) {
  .hero-code-section { padding: 0 12px 40px; }
  .hero-window { font-size: 11px; }
  .tab { font-size: 10px; padding: 6px 7px 8px; }
}
</style>
