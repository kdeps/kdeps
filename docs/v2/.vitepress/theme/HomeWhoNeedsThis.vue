<!--
  Copyright 2026 Kdeps, KvK 94834768
  Licensed under the Apache License, Version 2.0
-->
<template>
  <section class="who-needs">
    <div class="container">
      <h2 class="section-title">When you cannot send data to an external AI service</h2>
      <p class="section-sub">The model can run on the same computer, so nothing has to leave your network.</p>

      <div class="kd-play cards">
        <a href="/workflow/answer-from-documents" class="kd-stagger card" style="--i: 0">
          <span class="icon"><svg viewBox="0 0 24 24" aria-hidden="true"><path d="M12 3l7 3v5c0 4.5-3 8.3-7 10-4-1.700-7-5.500-7-10V6l7-3z"/><path d="M9 12l2 2 4-4"/></svg></span>
          <h3>Answers from your documents</h3>
          <p>Ask a handbook, a manual or a contract. The answer shows the sentence that it comes from.</p>
          <span class="more" aria-hidden="true">Read more -></span>
        </a>

        <a href="/deploy/binaries" class="kd-stagger card" style="--i: 1">
          <span class="icon"><svg viewBox="0 0 24 24" aria-hidden="true"><rect x="7" y="7" width="10" height="10" rx="1"/><path d="M10 3v4M14 3v4M10 17v4M14 17v4M3 10h4M3 14h4M17 10h4M17 14h4"/></svg></span>
          <h3>AI with no network</h3>
          <p>One program with the model inside, or a USB stick that starts your agent.</p>
          <span class="more" aria-hidden="true">Read more -></span>
        </a>

        <a href="/workflow/quickstart" class="kd-stagger card" style="--i: 2">
          <span class="icon"><svg viewBox="0 0 24 24" aria-hidden="true"><path d="M8 7l-5 5 5 5M16 7l5 5-5 5M13.500 5l-3 14"/></svg></span>
          <h3>An API with no server code</h3>
          <p>YAML files become an HTTP API and a container. Your Python scripts can be steps.</p>
          <span class="more" aria-hidden="true">Read more -></span>
        </a>
      </div>

    </div>
  </section>
</template>

<style scoped>
.who-needs {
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

.cards {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 20px;
}

.card {
  position: relative;
  overflow: hidden;
  background: var(--vp-c-bg-soft);
  border: 1px solid rgba(var(--kd-ink), 0.08);
  border-radius: 6px;
  padding: 24px;
  display: flex;
  flex-direction: column;
  gap: 10px;
  text-decoration: none;
  transition: transform 0.2s ease, border-color 0.2s ease, box-shadow 0.2s ease;
}

/* A line of light across the top edge on hover. */
.card::before {
  content: '';
  position: absolute;
  inset: 0 0 auto 0;
  height: 2px;
  background: linear-gradient(90deg, transparent, var(--vp-c-brand-1), transparent);
  transform: scaleX(0);
  transition: transform 0.35s ease;
}

.card:hover {
  transform: translateY(-3px);
  border-color: var(--vp-c-brand-1);
  box-shadow: 0 16px 40px -20px rgba(0, 150, 179, 0.45);
}
.card:hover::before { transform: scaleX(1); }
.card:focus-visible { outline: 2px solid var(--vp-c-brand-1); outline-offset: 2px; }

.icon {
  width: 40px;
  height: 40px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 6px;
  color: var(--vp-c-brand-1);
  background: var(--vp-c-brand-soft);
  margin-bottom: 6px;
}
.icon :deep(svg), .icon svg {
  width: 22px;
  height: 22px;
  fill: none;
  stroke: currentColor;
  stroke-width: 1.6;
  stroke-linecap: round;
  stroke-linejoin: round;
}

.card h3 {
  font-size: 17px;
  font-weight: 600;
  color: var(--vp-c-text-1);
  margin: 0;
}

.card p {
  font-size: 14px;
  line-height: 1.6;
  color: var(--vp-c-text-2);
  margin: 0;
  flex: 1;
}

.more {
  font-size: 13px;
  font-weight: 500;
  color: var(--vp-c-brand-1);
  margin-top: 4px;
}

@media (max-width: 768px) {
  .who-needs { padding: 48px 16px; }
  .cards { grid-template-columns: 1fr; }
}

</style>
