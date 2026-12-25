---
title: Privacy policy
description: What kdeps.com and the kdeps software collect about you. The short answer is nothing.
---

# Privacy policy

Last updated: 25 December 2026

This page covers the kdeps.com website and the open source kdeps software. Both are run by Kdeps (KvK 94834768).

## The short version

- kdeps.com sets no cookies and runs no analytics or ads.
- The kdeps software reports nothing to us.
- We do not sell, share or collect personal data.

## The website

kdeps.com is a static site hosted on GitHub Pages. We have no server of our own behind it and no database.

### Cookies

The site sets **no cookies**, so there is nothing to consent to. The notice at the bottom of the page says so, and goes away when you click **Got it**.

The site stores two values in your browser's local storage. They never leave your browser:

| Key | What it remembers |
|---|---|
| `vitepress-theme-appearance` | Whether you chose the light or the dark theme |
| `kdeps-cookie-notice` | That you dismissed the cookie notice |

Clear your browser's site data to remove them.

### Third parties your browser talks to

Loading a page makes your browser contact these services, which can see your IP address and browser details, as any web server can:

| Service | Why | Their policy |
|---|---|---|
| GitHub Pages | Hosts the site | [GitHub privacy statement](https://docs.github.com/en/site-policy/privacy-policies/github-general-privacy-statement) |
| Leanpub (CloudFront) | Serves the book cover image on the home page | [Leanpub privacy policy](https://leanpub.com/privacy) |

The fonts are served from kdeps.com itself. Search on this site runs in your browser. Your searches are not sent anywhere.

## The kdeps software

The kdeps binary does not report usage, crashes or anything else to us.

It connects to the network only when you ask it to, for example:

- to download a model or the llama.cpp runtime you configured,
- to call an LLM provider or API that you put in a workflow,
- to pull or push packages on the [kdeps.io](https://kdeps.io) registry.

Tracing is off by default. It turns on only when you set an OpenTelemetry endpoint (`OTEL_EXPORTER_OTLP_ENDPOINT`), and the traces go to that endpoint, which you choose and run.

kdeps keeps a count of the tokens of each model call in `~/.kdeps/usage` on your own computer, for `kdeps usage`. It holds no prompts and no answers, and kdeps sends it nowhere. See [Usage and cost](/workflow/usage#where-the-numbers-are).

kdeps keeps the text of a conversation only when the workflow asks for it: `loop.session` keeps the conversation, `loop.memory` keeps facts, and `session:` keeps the values that a workflow stores for a visitor. All of them are files below `~/.kdeps` on your own computer. [Personal data](/workflow/personal-data) shows how to see, limit and delete them.

Your workflows, prompts and data stay on the machines you run kdeps on. See [data sovereignty](/start/data-sovereignty).

## Your rights

Under the GDPR you can ask what personal data we hold about you, and ask us to correct or delete it. We hold none from the website or the software. If you have contacted us, for example in a GitHub issue or by email, that conversation is kept where you sent it.

## Contact

Questions about this policy: open an issue on [GitHub](https://github.com/kdeps/kdeps/issues), or email security@kdeps.com for anything private.

If this policy changes, the new version is published on this page with a new date.
