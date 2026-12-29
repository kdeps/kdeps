---
title: kdeps registry
description: Find, install, and publish shared kdeps agents and components.
---

# kdeps registry reference

This page lists every field and option. The [overview](/registry/) shows what it does and a first example.


A registry is a GitHub repository of formula files that shares agents and
components by name. kdeps reads `kdeps/registry` and any registry you list
under `registries:` in `~/.kdeps/config.yaml`, from a local copy, with no
server. It is optional: building, running, and deploying an agent never
touch it.

```bash
kdeps search invoice                  # find packages
kdeps install <name>                  # install one of them
kdeps install <owner>/<repo>          # or one from any public GitHub repository
kdeps exec <name> --dev               # run an installed agent; --dev makes an API token on the first run
kdeps create <owner>/<repo>@v1.0.0    # print a formula to publish yours
```

**Not this?** To build the agent you want to publish, start with
[kdeps workflow](/workflow/). To ship a private agent to your own infrastructure
instead of the registry, see [kdeps deploy](/deploy/docker).

---

| Topic | Page |
|-------|------|
| Every registry command and flag | [Registry commands](/reference/registry/cli) |
| The formula file format a published package uses | [Formula spec](/reference/registry/formula-spec) |
