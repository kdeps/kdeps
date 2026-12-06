---
title: Privacy policy
description: What kdeps.com and the kdeps software collect about you. The short answer is nothing.
---

# Privacy policy

Last updated: 6 December 2026

This page covers the kdeps.com website and the open source kdeps software. Both are run by Kdeps (KvK 94834768).

## The short version

- kdeps.com sets no cookies and runs no analytics or ads.
- The kdeps software reports nothing to us.
- We do not sell, share or collect personal data.

## The website

kdeps.com is a static site hosted on GitHub Pages. We have no server of our own behind it and no database.

### Cookies

The site sets **no cookies**. That is why there is no cookie banner: there is nothing to consent to.

The site stores one value in your browser's local storage, `vitepress-theme-appearance`, which remembers whether you chose the light or the dark theme. It never leaves your browser. Clear your browser's site data to remove it.

### Third parties your browser talks to

Loading a page makes your browser contact these services, which can see your IP address and browser details, as any web server can:

| Service | Why | Their policy |
|---|---|---|
| GitHub Pages | Hosts the site | [GitHub privacy statement](https://docs.github.com/en/site-policy/privacy-policies/github-general-privacy-statement) |
| Google Fonts | Serves the Space Grotesk and JetBrains Mono fonts | [Google privacy policy](https://policies.google.com/privacy) |
| Leanpub (CloudFront) | Serves the book cover image on the home page | [Leanpub privacy policy](https://leanpub.com/privacy) |

Search on this site runs in your browser. Your searches are not sent anywhere.

## The kdeps software

The kdeps binary does not report usage, crashes or anything else to us.

It connects to the network only when you ask it to, for example:

- to download a model or the llama.cpp runtime you configured,
- to call an LLM provider or API that you put in a workflow,
- to pull or push packages on the [kdeps.io](https://kdeps.io) registry.

Tracing is off by default. It turns on only when you set an OpenTelemetry endpoint (`OTEL_EXPORTER_OTLP_ENDPOINT`), and the traces go to that endpoint, which you choose and run.

Your workflows, prompts and data stay on the machines you run kdeps on. See [data sovereignty](/start/data-sovereignty).

## Your rights

Under the GDPR you can ask what personal data we hold about you, and ask us to correct or delete it. We hold none from the website or the software. If you have contacted us, for example in a GitHub issue or by email, that conversation is kept where you sent it.

## Contact

Questions about this policy: open an issue on [GitHub](https://github.com/kdeps/kdeps/issues), or email security@kdeps.com for anything private.

If this policy changes, the new version is published on this page with a new date.
