---
layout: home
markdownStyles: false   # the sections below bring their own styles
announcement:           # the badge above the headline (home-hero-info-before slot)
  text: Your AI on a USB stick
  link: /reference/deploy/cli#kdeps-bundle-prepackage

hero:
  name: '<span class="kd-k">k</span>deps'
  text: Peace of mind, on your own hardware
  tagline: "AI agent workflows that run on a schedule or on every event, on your own machines. Declarative YAML, deterministic steps, local models by default. No subscription, no API bill, and your data stays inside your network."
  actions:
    - theme: brand
      text: Build a workflow now
      link: /workflow/quickstart
    - theme: alt
      text: What is kdeps?
      link: /start/
    - theme: alt
      text: Ship it offline
      link: /deploy/

features:
  - title: A function per event
    details: A request starts one bounded run, and an idle agent scales to zero. The logic is YAML only.
    link: /workflow/input-sources
    linkText: See the events
  - title: Behavior you can review
    details: A change is a pull request. kdeps test runs the evals.
    link: /workflow/testing
    linkText: Run the evals
  - title: Checks, then a bounded agent
    details: Checks run before the model. The agent step has a round limit.
    link: /workflow/resources/llm
    linkText: See the step
---

<HomeWhoNeedsThis />

<HomeGitNative />

<HomeHowItWorks />

<HomeEvents />

<HomeBook />
