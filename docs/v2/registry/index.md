---
title: kdeps registry
description: Find, install, and publish shared kdeps agents and components.
searchWords: remove an agent delete an agent uninstall an agent ready-made share publish release update my own agent package colleague install by name
---

# kdeps registry

A registry is a GitHub repository of formula files that shares agents and
components by name. A formula is a small YAML file that tells kdeps where to
download one package and how to verify it. kdeps reads `kdeps/registry` and any registry you list
under `registries:` in `~/.kdeps/config.yaml`, from a local copy, with no
server. It is optional: you can build, run and deploy an agent without it.

```bash
kdeps search invoice                  # find an agent, or a step for a project
kdeps install <name>                  # install one of them
kdeps install <owner>/<repo>          # or one from any public GitHub repository
kdeps run <name> --dev               # run an installed agent; --dev makes an API token on the first run
kdeps publish                         # in a project folder: the steps to publish yours
```

`kdeps list` shows what is installed. `kdeps uninstall <name>` removes an agent, and stops when the agent has data.

## Install an example

The [ready-made agents on kdeps.io](https://kdeps.io/examples) install by name:

```bash
kdeps install chatgpt-clone
kdeps run chatgpt-clone --dev        # then open http://localhost:16395
```

### Change an example {#change-an-example}

An installed agent is for use, not for changes: `kdeps upgrade` replaces its files. To change one, make a project of it, with a name of your own (in a release after 3.50.0):

```bash
kdeps new my-chat --template chatgpt-clone
cd my-chat
kdeps run --dev
```

The project has all the files of the agent, and its version starts at 1.0.0. If you installed the agent before, kdeps copies that one, with the changes that you made to its files. Its databases and its `.env` stay where they are. It works for each free agent and agency of `kdeps search`.

### If kdeps does not find it {#not-found}

If your copy of the registry is older than the formula, kdeps downloads the registry again and then installs. Offline it cannot, so run `kdeps upgrade --check` once you are online, then install again.

Each other folder of [`examples/`](https://github.com/kdeps/kdeps/tree/main/examples) installs by its path:

```bash
kdeps install kdeps/kdeps:examples/sql-advanced
```

## Share your own agent

A finished project is a folder with `workflow.yaml`. Choose how other people get it:

| You want | Do this |
| :--- | :--- |
| Let a person try it now, on your computer | [`kdeps run --share`](/workflow/share): a link and a QR code (after 3.49.0) |
| Give it to a colleague who has kdeps | [One file](#one-file-for-a-colleague) |
| Let everybody install it, for free | [By name](#by-name-for-everybody) |
| Ask a price for it | [Sell your agent](/registry/sell) |

### One file, for a colleague

`kdeps build --to package . --output dist/` makes `dist/<name>-<version>.kdeps`. The colleague runs it with `kdeps run <name>-<version>.kdeps --dev`, which makes its own API token. See [Standalone binaries](/deploy/binaries) for a file that needs no kdeps.

### By name, for everybody

The project goes into a public GitHub repository, so you need a free GitHub account and [git](https://git-scm.com/downloads), and no account on kdeps.io. Write in `workflow.yaml` what the agent does (`metadata.description`), then run this in the project folder:

```bash
kdeps publish
```

kdeps checks the project, and prints the commands that are still necessary. For a new project:

```text
Error: my-agent 1.0.0 is not on GitHub yet. Do these steps:
  kdeps validate
  git init -b main
  git add .
  git commit -m "Release 1.0.0"
  # make an empty public repository: https://github.com/new?name=my-agent&visibility=public
  git remote add origin https://github.com/YOUR-GITHUB-NAME/my-agent.git
  git tag v1.0.0
  git push -u origin HEAD v1.0.0
  kdeps publish        # prints the formula, and a link that sends it to kdeps.io
```

1. Run the commands of the list. After the push, everybody can install the agent with `kdeps install <owner>/<repo>`.
2. Run `kdeps publish` again. It prints the formula, a small file with the address and the checksum of the release, and a link to GitHub with the formula filled in.
3. Open the link, sign in, and propose the file as a pull request.

With kdeps 3.48.0 or older, run the commands of the list yourself, then `kdeps publish <owner>/<repo>@v1.0.0`.

The formula can go into one of two registries, as `formulas/<name>.yaml`:

| Registry | Who can install | The command they use |
|---|---|---|
| A `formulas/` folder in a GitHub repository of yours | Everybody who knows the repository, at once | `kdeps install <owner>/<repo>/<name>` |
| [`kdeps/registry`](https://github.com/kdeps/registry), with a pull request | Everybody, after a person merged the pull request | `kdeps install <name>` |

- The package holds the files of the tag, so commit before you tag. Files that git ignores, such as `.env`, are not in it.
- A project from an older kdeps does not ignore `dist/`. Add `dist/` to its `.gitignore`, or the `docker-compose.yml` of `kdeps build --to package` goes into the release. That file has names of variables and no values, so it holds no secret.
- The people who install it get the files in `~/.kdeps/agents/<name>` and start it with `kdeps run <name> --dev`.

### Release an update

1. Change `metadata.version` in `workflow.yaml`, for example to `1.1.0`, and commit.
2. Tag it: `git tag v1.1.0`, then `git push origin HEAD v1.1.0`.
3. Run `kdeps publish`. It prints the new formula and a link to the one in the registry. Put the new formula in place of the whole text.

The people who have the package then see the update and get it:

```bash
kdeps upgrade --check       # greet-bot 1.0.0 -> 1.1.0: kdeps upgrade greet-bot
kdeps upgrade greet-bot     # keeps their .env; a file that they changed stays as <file>.bak
```

Do not change a release after you printed its formula. kdeps compares the download with the checksum of the formula and refuses the install when they differ. A change needs a new version.

More detail: [Publishing a free package](/reference/registry/cli#publishing-a-package), [Upgrading a package](/reference/registry/cli#upgrading-a-package), [Sell your agent](/registry/sell).

## Read next

- [Registry commands](/reference/registry/cli) - each command and flag
- [Formula spec](/reference/registry/formula-spec) - the file format of a published package
