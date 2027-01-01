---
title: Privacy policy
description: What kdeps.com and the kdeps software collect about you. The short answer is nothing, unless you turn the usage reports on.
---

# Privacy policy

Last updated: 31 December 2026

This page covers the kdeps.com website and the open source kdeps software. Both are run by Kdeps (KvK 94834768).

## The short version

- kdeps.com sets no cookies and runs no analytics or ads.
- The kdeps software reports nothing to us, unless you turn the anonymous usage reports on. They are off until you say yes.
- We do not sell or share data, and we collect no names, addresses or content.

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

The kdeps binary does not report usage, crashes or anything else to us, unless you turn the [usage reports](#usage-reports) on.

It connects to the network only when you ask it to, for example:

- to download a model or the llama.cpp runtime you configured,
- to call an LLM provider or API that you put in a workflow,
- to pull or push packages on the [kdeps.io](https://kdeps.io) registry,
- to ask GitHub for the number of the newest kdeps release, in `kdeps upgrade`, `kdeps install` and `kdeps doctor`. The request has no data about you or your projects.

Tracing is off by default. It turns on only when you set an OpenTelemetry endpoint (`OTEL_EXPORTER_OTLP_ENDPOINT`), and the traces go to that endpoint, which you choose and run.

kdeps keeps a count of the tokens of each model call in `~/.kdeps/usage` on your own computer, for `kdeps usage`. It holds no prompts and no answers, and kdeps sends it nowhere. See [Usage and cost](/workflow/usage#where-the-numbers-are).

kdeps keeps the text of a conversation only when the workflow asks for it: `loop.session` keeps the conversation, `loop.memory` keeps facts, and `session:` keeps the values that a workflow stores for a visitor. All of them are files below `~/.kdeps` on your own computer. [Personal data](/workflow/personal-data) shows how to see, limit and delete them.

Your workflows, prompts and data stay on the machines you run kdeps on. See [data sovereignty](/start/data-sovereignty).

### Usage reports

The usage reports and the `kdeps telemetry` command are new in kdeps 3.48.0. Release 3.47.0 and older releases send no usage report.

kdeps can send an anonymous report to kdeps.io when a command ends. The reports show us which versions, systems, commands and step types people use, and where commands fail.

The reports are **off** until you turn them on. The first time that you run `kdeps new` or `kdeps run` in a terminal, kdeps asks one time. Only the answer `y` turns them on. kdeps does not ask, and sends nothing, in a script, in a container, on a CI server, or in a program that `kdeps build` made.

A report holds these fields and no others:

| Field | Example | What it is |
|---|---|---|
| `schema` | `1` | The version of this list |
| `install` | `0123456789abcdef0123456789abcdef` | A random number that kdeps makes when you say yes. It is not made from your computer, your name or your network |
| `version` | `3.2.0` | The kdeps version |
| `os`, `arch` | `linux`, `amd64` | The operating system and the CPU type |
| `command` | `run` | The name of the command, without what you typed after it |
| `duration_ms` | `5210` | How long the command took |
| `outcome` | `ok` | `ok`, `error` or `cancelled` |
| `failure` | `provider` | For an error, its class from a fixed list. Never the text of the error |
| `runs`, `failed_runs` | `1`, `0` | How many workflow runs the command made, and how many failed |
| `steps` | `{"chat": 1}` | How many steps of each type the workflow has |

A report holds no workflow name, step name, prompt, answer, model name, file, path, host name or environment variable. `kdeps telemetry` prints an example of a report and the address it goes to.

On kdeps.io, we store the fields of the report and the day it arrived. We do not store the IP address that sent it. We delete a report after 400 days. Only Kdeps can read the reports.

To stop the reports, run `kdeps telemetry off`. It also deletes the install number from your computer. `DO_NOT_TRACK=1` or `KDEPS_TELEMETRY=off` stops them for one process. To have us delete the reports of your install, send us the install number that `kdeps telemetry` prints, before you turn the reports off.

## Your rights

Under the GDPR you can ask what personal data we hold about you, and ask us to correct or delete it. We hold none from the website. From the software we hold only the usage reports of the installs that turned them on, and a report does not say who you are. If you have contacted us, for example in a GitHub issue or by email, that conversation is kept where you sent it.

## Contact

Questions about this policy: open an issue on [GitHub](https://github.com/kdeps/kdeps/issues), or email security@kdeps.com for anything private.

If this policy changes, the new version is published on this page with a new date.
