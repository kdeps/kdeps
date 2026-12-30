<!--
  Copyright 2026 Kdeps, KvK 94834768
  Licensed under the Apache License, Version 2.0
-->
<script setup lang="ts">
// A terminal recording in a window frame. The files are real sessions,
// recorded with asciinema and stored in docs/v2/public/demo. The video plays
// only while it is on the screen. Without motion (reduced motion or no JS) it
// shows the last frame and the browser controls.
import { onMounted, onUnmounted, ref } from 'vue'

const props = defineProps<{
  name: string      // file name in /demo, with no extension
  title: string     // text in the title bar
  label: string     // what the recording shows, for screen readers
  width: number
  height: number
  lazy?: boolean    // below the first screen: get the poster only when the page is near it
}>()

const video = ref<HTMLVideoElement | null>(null)
const screen = ref<HTMLElement | null>(null)
const motion = ref(false)
const near = ref(!props.lazy)
const playing = ref(false)
const progress = ref(0)
let io: IntersectionObserver | undefined
let nearIo: IntersectionObserver | undefined
let visible = false
let stopped = false   // the visitor paused it; do not start it again on scroll

function sync() {
  const v = video.value
  if (!v) return
  playing.value = !v.paused
  progress.value = v.duration ? v.currentTime / v.duration : 0
}

function toggle() {
  const v = video.value
  if (!v) return
  if (v.paused) { stopped = false; v.play().catch(() => {}) }
  else { stopped = true; v.pause() }
}

function replay() {
  const v = video.value
  if (!v) return
  stopped = false
  v.currentTime = 0
  v.play().catch(() => {})
}

onMounted(() => {
  motion.value = document.documentElement.classList.contains('kd-motion')
  if (!near.value && screen.value) {
    nearIo = new IntersectionObserver(([e]) => {
      if (!e.isIntersecting) return
      near.value = true
      nearIo?.disconnect()
    }, { rootMargin: '800px 0px' })
    nearIo.observe(screen.value)
  }
  if (!motion.value || !video.value || !screen.value) return
  io = new IntersectionObserver(([e]) => {
    visible = e.isIntersecting
    const v = video.value
    if (!v) return
    if (visible && !stopped) v.play().catch(() => {})
    else v.pause()
  }, { threshold: 0.35 })
  io.observe(screen.value)
})

onUnmounted(() => { io?.disconnect(); nearIo?.disconnect() })
</script>

<template>
  <figure class="cast">
    <div class="bar">
      <span class="dots" aria-hidden="true"><i></i><i></i><i></i></span>
      <span class="title">{{ props.title }}</span>
      <span v-if="motion" class="ctl">
        <button type="button" @click="toggle" :aria-label="playing ? 'Pause the recording' : 'Play the recording'">
          {{ playing ? 'Pause' : 'Play' }}
        </button>
        <button type="button" @click="replay" aria-label="Play the recording from the start">Replay</button>
      </span>
    </div>
    <!-- On a phone the recording is larger than the screen, so the text
         stays readable. The visitor moves it sideways to see long lines. -->
    <div ref="screen" class="screen" tabindex="0" role="group" :aria-label="props.label">
      <video
        ref="video"
        :poster="near ? `/demo/${props.name}.webp` : undefined"
        :width="props.width"
        :height="props.height"
        :aria-label="props.label"
        :controls="!motion"
        muted
        loop
        playsinline
        preload="none"
        @click="motion && toggle()"
        @play="sync"
        @pause="sync"
        @timeupdate="sync"
      >
        <source :src="`/demo/${props.name}.webm`" type="video/webm" />
        <source :src="`/demo/${props.name}.mp4`" type="video/mp4" />
      </video>
    </div>
    <div v-if="motion" class="progress" aria-hidden="true"><span :style="{ transform: `scaleX(${progress})` }"></span></div>
    <figcaption><span class="swipe">Move the recording sideways to see the long lines. </span><slot /></figcaption>
  </figure>
</template>

<style scoped>
.cast {
  margin: 0;
  background: #0a0c0f;
  border: 1px solid rgba(var(--kd-ink), 0.12);
  border-radius: 6px;
  overflow: hidden;
  box-shadow: 0 24px 60px -24px rgba(0, 60, 80, 0.45), 0 2px 8px rgba(0, 0, 0, 0.12);
}

.dark .cast {
  border-color: rgba(0, 229, 255, 0.16);
  box-shadow: 0 30px 80px -30px rgba(0, 229, 255, 0.28), 0 0 0 1px rgba(0, 0, 0, 0.6);
}

.bar {
  display: flex;
  align-items: center;
  gap: 12px;
  height: 36px;
  padding: 0 12px;
  background: #12151a;
  border-bottom: 1px solid rgba(255, 255, 255, 0.06);
}

.dots { display: flex; gap: 6px; flex: none; }
.dots i { width: 10px; height: 10px; border-radius: 50%; background: rgba(255, 255, 255, 0.14); }
.dots i:first-child { background: #ff5f57; }
.dots i:nth-child(2) { background: #febc2e; }
.dots i:nth-child(3) { background: #28c840; }

.title {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-family: var(--vp-font-family-mono);
  font-size: 11px;
  color: rgba(255, 255, 255, 0.55);
}

.ctl { display: flex; gap: 6px; flex: none; }
.ctl button {
  font-family: var(--vp-font-family-mono);
  font-size: 10px;
  letter-spacing: 0.04em;
  color: rgba(255, 255, 255, 0.6);
  background: rgba(255, 255, 255, 0.05);
  border: 1px solid rgba(255, 255, 255, 0.1);
  border-radius: 3px;
  padding: 3px 8px;
  cursor: pointer;
  position: relative;
  transition: color 0.15s ease, border-color 0.15s ease;
}
.ctl button::before { content: ''; position: absolute; inset: -8px -2px; } /* taller hit area */
.ctl button:hover { color: #00e5ff; border-color: rgba(0, 229, 255, 0.5); }
.ctl button:focus-visible { outline: 2px solid #00e5ff; outline-offset: 1px; }

video {
  display: block;
  width: 100%;
  height: auto;
  background: #0a0c0f;
}
html.kd-motion video { cursor: pointer; }

.screen { overflow-x: auto; overscroll-behavior-x: contain; scrollbar-width: thin; }
.screen:focus-visible { outline: 2px solid #00e5ff; outline-offset: -2px; }
.swipe { display: none; }

/* Phones: 1.8 times the width gives text of about 12px. */
@media (max-width: 640px) {
  video { width: 180%; max-width: none; }
  .swipe { display: inline; }
}

.progress { height: 2px; background: rgba(255, 255, 255, 0.06); }
.progress span {
  display: block;
  height: 100%;
  background: #00e5ff;
  transform-origin: left;
  transition: transform 0.25s linear;
}

figcaption {
  padding: 9px 14px 10px;
  font-size: 12px;
  line-height: 1.5;
  color: rgba(255, 255, 255, 0.55);
  background: #12151a;
  border-top: 1px solid rgba(255, 255, 255, 0.06);
}

</style>
