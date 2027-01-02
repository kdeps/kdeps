<!--
  Copyright 2026 Kdeps, KvK 94834768
  Licensed under the Apache License, Version 2.0
-->
<script setup lang="ts">
// Six of the applications of /examples/apps, each with the video of the real
// application. The files are in docs/v2/public/apps. A video downloads only
// when the visitor presses play: the page gets the picture (poster) alone.
const apps = [
  { slug: 'map-kiosk', title: 'Offline map kiosk', line: 'A map that talks, with no network' },
  { slug: 'recruitment-agency', title: 'Recruitment agency', line: 'From an open role to the invoice' },
  { slug: 'story-video', title: 'Story video creator', line: 'One sentence becomes a video' },
  { slug: 'property-maintenance', title: 'Property maintenance', line: 'Defect tickets for a hotel or a property' },
  { slug: 'reader-companion', title: 'Reader companion', line: 'A PDF book, read to you' },
  { slug: 'ai-radio', title: 'AI radio', line: 'A radio station that runs itself' },
]
</script>

<template>
  <section class="apps">
    <div class="container">
      <h2 class="section-title">Applications made with kdeps</h2>
      <p class="section-sub">Each one is a kdeps project: YAML resources, a web page, and a model on the same computer.</p>

      <ul class="grid">
        <li v-for="a in apps" :key="a.slug" class="card">
          <video
            controls
            playsinline
            preload="none"
            :poster="`/apps/${a.slug}.webp`"
            width="1280"
            height="720"
            :aria-label="`Video with sound: ${a.title}`"
          >
            <source :src="`/apps/${a.slug}.mp4`" type="video/mp4" />
          </video>
          <h3>{{ a.title }}</h3>
          <p>{{ a.line }}</p>
          <a :href="`https://kdeps.io/packages/${a.slug}`" class="pkg">{{ a.slug }} on kdeps.io -></a>
        </li>
      </ul>

      <a href="/examples/apps" class="all">See all 11 applications -></a>
    </div>
  </section>
</template>

<style scoped>
.apps {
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
  margin: 0 0 8px;
}

.section-sub {
  font-size: 16px;
  color: var(--vp-c-text-2);
  margin: 0 0 48px;
}

.grid {
  list-style: none;
  margin: 0;
  padding: 0;
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 24px;
}

.card {
  background: rgba(var(--kd-ink), 0.02);
  border: 1px solid rgba(var(--kd-ink), 0.07);
  border-radius: 2px;
  padding: 12px 12px 16px;
}

video {
  display: block;
  width: 100%;
  height: auto; /* width/height attributes reserve the space */
  aspect-ratio: 16 / 9;
  background: #000;
  border-radius: 2px;
}

h3 {
  font-size: 17px;
  font-weight: 600;
  color: var(--vp-c-text-1);
  margin: 14px 0 4px;
}

p {
  font-size: 14px;
  line-height: 1.6;
  color: var(--vp-c-text-2);
  margin: 0;
}

.pkg {
  display: inline-block;
  margin-top: 10px;
  font-size: 13px;
  font-weight: 500;
  color: var(--vp-c-brand-1);
  text-decoration: none;
}

.pkg:hover { color: var(--vp-c-brand-2); }

.all {
  display: inline-block;
  margin-top: 32px;
  font-size: 14px;
  font-weight: 500;
  color: var(--vp-c-brand-1);
  text-decoration: none;
}

.all:hover { color: var(--vp-c-brand-2); }

@media (max-width: 960px) {
  .grid { grid-template-columns: repeat(2, 1fr); }
}

@media (max-width: 640px) {
  .apps { padding: 48px 16px; }
  .grid { grid-template-columns: 1fr; }
  .section-title { font-size: 28px; }
}
</style>
