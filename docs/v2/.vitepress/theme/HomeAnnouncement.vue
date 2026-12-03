<!--
  Copyright 2026 Kdeps, KvK 94834768
  Licensed under the Apache License, Version 2.0
-->
<script setup lang="ts">
import { useData } from 'vitepress'
// The badge above the hero headline, from the page's `announcement:` frontmatter.
const { frontmatter } = useData()
</script>

<template>
  <a
    v-if="frontmatter.announcement?.text && frontmatter.announcement?.link"
    :href="frontmatter.announcement.link"
    class="announcement announcement-link"
  >{{ frontmatter.announcement.text }}</a>
  <span v-else-if="frontmatter.announcement?.text" class="announcement">{{ frontmatter.announcement.text }}</span>
</template>

<style scoped>
.announcement {
  display: inline-block;
  font-family: var(--vp-font-family-mono);
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.08em;
  text-transform: uppercase;
  color: var(--vp-c-brand-1);
  border: 1px solid rgba(0, 229, 255, 0.3);
  border-radius: 2px;
  padding: 4px 10px;
  margin-bottom: 16px;
}

.announcement-link {
  text-decoration: none;
  transition: border-color 0.15s ease, background-color 0.15s ease, transform 0.15s ease;
}

.announcement-link:hover {
  border-color: rgba(0, 229, 255, 0.6);
  background-color: rgba(0, 229, 255, 0.08);
  transform: translateY(-2px);
}

.announcement-link:focus-visible {
  outline: 2px solid var(--vp-c-brand-1);
  outline-offset: 2px;
}

html.kd-motion .announcement {
  animation: kd-fade-up 0.6s ease 0.2s both;
}

@keyframes kd-fade-up {
  from { opacity: 0; transform: translateY(8px); }
  to { opacity: 1; transform: none; }
}
</style>
