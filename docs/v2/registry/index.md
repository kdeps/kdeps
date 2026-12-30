---
title: kdeps registry
description: Find, install, and publish shared kdeps agents and components.
---

# kdeps registry

A registry is a GitHub repository of formula files that shares agents and
components by name. kdeps reads `kdeps/registry` and any registry you list
under `registries:` in `~/.kdeps/config.yaml`, from a local copy, with no
server. It is optional: you can build, run and deploy an agent without it.

```bash
kdeps search invoice                  # find packages
kdeps install <name>                  # install one of them
kdeps install <owner>/<repo>          # or one from any public GitHub repository
kdeps run <name> --dev               # run an installed agent; --dev makes an API token on the first run
kdeps publish <owner>/<repo>@v1.0.0    # print a formula to publish yours
```

`kdeps list` shows what is installed. A formula is a small YAML file that tells `kdeps install` where to download a package and how to verify it.

## Install an example

The [ready-made agents on kdeps.io](https://kdeps.io/examples) install by name:

```bash
kdeps install chatgpt-clone
kdeps run chatgpt-clone --dev        # then open http://localhost:16395
```

If your copy of the registry is older than the formula, kdeps downloads the registry again and then installs. Offline it cannot, so run `kdeps upgrade --check` once you are online, then install again.

Each other folder of [`examples/`](https://github.com/kdeps/kdeps/tree/main/examples) installs by its path:

```bash
kdeps install kdeps/kdeps:examples/sql-advanced
```

## Read next

- [Registry commands](/reference/registry/cli) - each command and flag
- [Formula spec](/reference/registry/formula-spec) - the file format of a published package
