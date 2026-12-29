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
kdeps exec <name> --dev               # run an installed agent; --dev makes an API token on the first run
kdeps create <owner>/<repo>@v1.0.0    # print a formula to publish yours
```

`kdeps list` shows what is installed. A formula is a small YAML file that tells `kdeps install` where to download a package and how to verify it.

## Install an example

Each folder of [`examples/`](https://github.com/kdeps/kdeps/tree/main/examples) installs by its path:

```bash
kdeps install kdeps/kdeps:examples/chatgpt-clone
kdeps exec chatgpt-clone --dev        # then open http://localhost:16395
```

## Read next

- [kdeps registry reference](/reference/registry/) - every key, option and detail
