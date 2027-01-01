# Registry formula specification

Overview: [kdeps registry](/registry/).


A formula is the submission format to publish a package to the kdeps registry. It is a YAML document that tells `kdeps install` where to download the package and how to verify it.

**Formulas are the submission layer.** To put your package in the list, open a PR with a formula file. The website [kdeps.io](https://kdeps.io) reads the merged formulas into a database, to show and search them in a browser. The `kdeps` command does not use that database: it reads the formula files from its local copy of the registry.

Formulas live in `github.com/kdeps/registry` under `formulas/<name>.yaml`. To publish a package, open a PR adding your formula.

## Formula fields

```yaml
# formulas/my-agent.yaml
name: my-agent                         # required - unique package name in the registry
version: 1.2.0                         # required - semantic version
type: workflow                         # required - component | workflow | agency
github: owner/repo                     # required - GitHub owner/repo containing the release
tarball: https://github.com/owner/repo/archive/refs/tags/v1.2.0.tar.gz  # required
sha256: abc123...                      # required - SHA256 of the tarball; computed by kdeps publish
description: A one-line summary.       # required
tags: [llm, chat]                      # optional - search keywords
license: Apache-2.0                    # optional - SPDX identifier
homepage: https://example.com          # optional - a page about the package
readme: docs/README.md                 # optional - the README that kdeps.io shows
```

A paid package has three more fields:

```yaml
seller: acme                           # the GitHub account that sells the package
pricing:
  monthly: 15                          # a price for each month, or one-time: 49
  currency: USD
groups:                                # optional - parts that a buyer can buy one at a time
  - name: ledger
    items: [tools/ledger_post, recipes/month_close]
    monthly: 5
```

### Field reference

| Field | Required | Description |
|---|---|---|
| `name` | yes | Unique package name. Lowercase, alphanumeric + hyphens. |
| `version` | yes | Semantic version (`1.2.0`). A new version replaces the one in the file. |
| `type` | yes | `component`, `workflow`, `agency`, or an [asset pack](#asset-pack) (`asset-group`, `profile`). For the first three, it must match the manifest `kind` in the tarball. The asset types (`harness`, `event`, `action`, `preset`, `tool`, `recipe`, `model`, `template`) are reserved for kdeps's own assets. |
| `github` | yes | `owner/repo` string. The repo containing the tagged release. |
| `tarball` | yes | Full URL to the release tarball. Use GitHub's `/archive/refs/tags/v{version}.tar.gz` pattern. |
| `sha256` | yes | Hex-encoded SHA256 of the tarball. Computed by `kdeps publish`. Reviewers of `kdeps/registry` refuse a formula with none. In a registry of your own, a formula with no `sha256` installs with no check, and `kdeps mirror` skips it. |
| `description` | yes | One sentence describing what the package does. |
| `tags` | no | List of search keywords. Use lowercase, no spaces. |
| `license` | no | SPDX license identifier (`MIT`, `Apache-2.0`, etc.). |
| `homepage` | no | The `https` address of a page about the package. `kdeps info` and kdeps.io show it. |
| `pricing` | no | Makes the package a paid package. Give `monthly` or `one-time`, not the two together: a number in US dollars, 5 or more. `currency` is `USD`. The `tarball` of a paid package is `https://kdeps.io/api/v1/download/<name>/<version>`, and kdeps.io gives it only to a license key that paid. See [Paid packages](/reference/registry/cli#paid-packages) |
| `seller` | with `pricing` | The GitHub account that sells the package and gets the payouts. |
| `groups` | no | Parts of an [asset pack](#asset-pack) that install one at a time, and that a buyer can buy one at a time. Each group has a `name`, a list of `items` (`set/name`), a price of the same kind as `pricing` (`monthly` or `one-time`), and the `sha256` of its own archive. |
| `readme` | no | The README that kdeps.io shows: a path in the tagged repo (default `README.md`), or an address on `https://raw.githubusercontent.com/`. For a paid package with no `github`, a path in the uploaded archive: see [The page of a paid package](/reference/registry/cli#the-page-of-a-paid-package). |

## Package types

### Component

A reusable resource bundle. Call it with `component:` in a workflow. Manifest: `kind: Component`, archive: `.komponent`.

```yaml
type: component
```

Example: `search`, `tts`

### Workflow

A complete DAG pipeline that runs standalone with `kdeps run`. Manifest: `kind: Workflow`, archive: `.kdeps`.

```yaml
type: workflow
```

Example: `summarizer`, `classifier`, `invoice-extractor`

### Agency

A multi-agent orchestration bundle. Manifest: `kind: Agency`, archive: `.kagency`.

```yaml
type: agency
```

Example: `cv-matcher`, `research-pipeline`

### Asset pack

Assets that someone other than kdeps publishes: tool definitions, recipes, presets, harness sections and the other [asset sets](/reference/cli-machine#assets-kdeps-install-update-upgrade-uninstall-list-profile). The archive is a `.tar.gz` of `<set>/<name>.yaml` files, each with a `version:` line, as in the assets of kdeps.

```yaml
# name, version, tarball and sha256 as in each formula
type: asset-group     # or profile: a pack that a person installs as a whole
groups:
  - name: ledger
    items: [tools/ledger_post, recipes/month_close]
```

- `kdeps install <name>` puts the items into the asset store, next to the assets of kdeps. `kdeps install <name> --group ledger` installs one group. The archive of a group holds only the items of that group.
- A pack cannot replace an asset of kdeps or an item of another pack: kdeps refuses an item name that it has from another source.
- A change of profile and `kdeps upgrade` with no name do not change the items of a pack. `kdeps upgrade <name>` installs the newest version of the pack.
- A pack can have a price. See [Paid packages](/reference/registry/cli#paid-packages).

Example: `finance-pack`

### kdeps assets

kdeps publishes its own versioned assets through the same registry. The assets are harness sections, events, actions, presets, tool definitions, LLM server recipes, model registries, project templates, schemas, components, and providers. CI writes one formula for each item, with the name `base-<type>-<name>`, where `<type>` is the item's package type (for example `base-tool-web_search` or `base-resource-http-client`). The `tarball` is the YAML file of the item in `kdeps/packages`, not an archive. `kdeps upgrade` installs and updates them, and the items under `requires:` of each item. The formula has those items as `dependencies`. The asset index records each item's [shelf](/reference/glossary#shelf) as `category`.

```yaml
# formulas/base-component-web_search.yaml  (written by kdeps CI, not by hand)
name: base-component-web_search
version: 1.1.0
type: kdeps-component    # kdeps- and the type of the item: kdeps-tool, kdeps-event, kdeps-template, ...
github: kdeps/packages
tarball: https://raw.githubusercontent.com/kdeps/packages/main/assets/components/web_search/1.1.0.yaml
sha256: 59d4c807...      # SHA256 of that YAML file
description: Search the web through the kdeps API
tags: [kdeps, kdeps-component]
license: Apache-2.0
dependencies:            # the item's requires:, as package names; omitted when it has none
  base-schema-v1: any
  base-tool-web_search: ">=2.1.0"
```

### kdeps resource types

The registry also lists the built-in resource types (`httpClient:`, `chat:`, `exec:`, ...) as `type: resource`. As a result, you can browse them next to packages. They are part of the `kdeps` binary, and you do not install them. CI writes one formula for each type, with the name `base-resource-<key>`. The `tarball` is the docs page of the type, with the same version as kdeps.

```yaml
# formulas/base-resource-http-client.yaml  (written by kdeps CI, not by hand)
name: base-resource-http-client
version: 2.58.2          # the kdeps release the page documents
type: resource
github: kdeps/packages
tarball: https://raw.githubusercontent.com/kdeps/packages/main/resources/httpClient/2.58.2.md
sha256: 25d97114...      # SHA256 of that page
description: The `httpClient:` resource makes an outbound HTTP request ...
tags: [kdeps, resource, httpClient]   # the last tag is the resource's YAML key
license: Apache-2.0
```

### kdeps examples

The [ready-made agents](https://kdeps.io/examples) are packages like yours, with `type: workflow`. CI writes one formula for each, with the name of its folder in `examples/`. The `tarball` is an archive in `kdeps/packages`.

```yaml
# formulas/chatgpt-clone.yaml  (written by kdeps CI, not by hand)
name: chatgpt-clone
version: 1.0.0           # the version in its workflow.yaml
type: workflow
github: kdeps/packages
tarball: https://raw.githubusercontent.com/kdeps/packages/main/examples/chatgpt-clone/1.0.0.tar.gz
sha256: 0f3c9a1e...      # SHA256 of that archive
description: A private chat page in your browser, like ChatGPT, with models on your computer
homepage: https://github.com/kdeps/kdeps/tree/main/examples/chatgpt-clone
readme: https://raw.githubusercontent.com/kdeps/packages/main/examples/chatgpt-clone/1.0.0.md
```

## Publishing workflow

### 1. Create a release

Tag your repo with a semantic version:

```bash
git tag v1.2.0
git push origin HEAD v1.2.0
```

The tag is `v` and the `version` of the formula (`v1.2.0` for `1.2.0`). `kdeps publish` warns when they differ.

### 2. Generate the formula

Run `kdeps publish` in the project folder (this needs a kdeps release after 3.48.0), or name the release:

```bash
kdeps publish
kdeps publish <owner>/<repo>@v1.2.0
```

This downloads the archive, computes the SHA256, and prints the formula YAML. The name, version, description and type come from the project file (`workflow.yaml`, `agency.yaml` or `component.yaml`). An optional [`kdeps.pkg.yaml`](/reference/registry/cli#license-and-tags-kdeps-pkg-yaml) adds the license and tags. The command warns when the tag and the version differ. `--no-fetch` skips the download and does not read the project: fill in `sha256`, `type`, `description`, the license and the tags yourself. The URL of any archive works too. That form prints no `github:` line, and does not compare the tag with the version.

### 3. Submit a PR

Open a pull request to `github.com/kdeps/registry` adding the formula as `formulas/<name>.yaml`. `kdeps publish` prints a link to a page that has it filled in. One formula file per package. Reviewers check the PR for:

- Unique name (no collisions)
- Valid SHA256 (tarball matches)
- Manifest kind matches formula type
- Description is present and meaningful

### 4. Install

After the merge, all users can install it:

```bash
kdeps install my-agent
```

## Repository layout

The registry repo structure:

```
registry/
  formulas/
    invoice-bot.yaml
    search-web-native.yaml
    summarizer.yaml
    cv-matcher.yaml
    base-harness-safety.yaml   # kdeps assets, written by kdeps CI
    ...
  README.md
```

No nested directories. Flat `formulas/` folder. One file per package name. Version bumps update the existing file.

## See also

- [Registry commands](/reference/registry/cli) - install, search, publish, verify
- [Components reference](/reference/agencies/component-reference) - component.yaml reference
- [Packaging commands](/reference/deploy/cli) - archive formats
