---
title: kdeps registry
description: Find, install, and publish shared kdeps agents and components.
---

# kdeps registry

A registry is a GitHub repository of formula files that shares agents and
components by name. kdeps reads `kdeps/registry` and any registry you list
under `registries:` in `~/.kdeps/config.yaml`, from a local copy, with no
server.

```bash
kdeps search invoice                  # find packages
kdeps install <name>                  # install one of them
kdeps install <owner>/<repo>          # or one from any public GitHub repository
kdeps exec <name>                     # run an installed agent
kdeps create <owner>/<repo>@v1.0.0    # print a formula to publish yours
```

## Read next

- [kdeps registry reference](/reference/registry/) - every key, option and detail
