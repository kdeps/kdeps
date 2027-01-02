# Standalone binaries reference

This page lists every field and option. The [overview](/deploy/binaries) shows what it does and a first example.


`kdeps build --to binary` embeds a `.kdeps` workflow archive directly into the kdeps binary, producing one self-contained executable for the kind of computer that runs the command, or for the one that `--arch` names. Copy it to the target machine and run it - no kdeps installation required.

## Overview

```bash
# For the kind of computer that you build on
kdeps build --to binary myagent-1.0.0.kdeps

# For another kind
kdeps build --to binary myagent-1.0.0.kdeps --arch linux-amd64

# One of each (in kdeps 3.50.0 and older, leave --arch out)
kdeps build --to binary myagent-1.0.0.kdeps --arch all

# Write to a custom directory
kdeps build --to binary myagent-1.0.0.kdeps --output dist/

# Pin a specific kdeps runtime version
kdeps build --to binary myagent-1.0.0.kdeps --kdeps-version 3.51.0
```

## How it works

kdeps adds the archive to the end of the kdeps binary. A 24-byte magic trailer marks the start of the archive, so the binary can find it at startup. When you run the prepackaged binary, it finds the embedded `.kdeps` archive and runs it automatically, exactly like `kdeps run`. The archive also has the kdeps assets of the packaging machine (harness, tool definitions, model registries, ...) under `.kdeps-assets/`. As a result, the binary runs offline with these assets. With kdeps 3.50.0 and older, build from a `.kdeps` file for that, not from a folder: see [Packaging commands](/reference/deploy/cli#kdeps-bundle-prepackage).

```d2
direction: down

A: "kdeps runtime (ELF)\nidentical to a normal kdeps binary"
B: ".kdeps archive data\nyour workflow, resources, data\n+ .kdeps-assets/ (kdeps assets)"
C: "24-byte trailer\n8-byte size field + 16-byte magic 'KDEPS_PACK'"

A -> B -> C
```

## Typical workflow

```bash
# 1. Create your agent
kdeps new my-agent

# 2. Develop and test locally
kdeps run my-agent/

# 3. Package the workflow
kdeps build --to package my-agent/ --output dist/

# 4. Prepackage as standalone binaries
kdeps build --to binary dist/my-agent-1.0.0.kdeps --output dist/

# 5. Distribute and run
./dist/my-agent-1.0.0-linux-amd64
```

## Supported targets

| Target          | Output filename                    |
|-----------------|------------------------------------|
| `linux-amd64`   | `<name>-<version>-linux-amd64`     |
| `linux-arm64`   | `<name>-<version>-linux-arm64`     |
| `darwin-amd64`  | `<name>-<version>-darwin-amd64`    |
| `darwin-arm64`  | `<name>-<version>-darwin-arm64`    |
| `windows-amd64` | `<name>-<version>-windows-amd64.exe` |

## Flags

| Flag | Default | Description |
|------|---------|-------------|
| `--output`, `-o` | `.` | Directory where binaries are written |
| `--arch` | *(this computer)* | The target: `linux-amd64`, `darwin-arm64`, ..., or `all` for each one. In 3.50.0 and older, the default is each one |
| `--kdeps-version` | *(running version)* | Specific kdeps release to download as base binary. In 3.48.0 and older, it has no effect on the binary for the platform of your own computer |
| `--include-models` | off | Put the chat models inside, for a machine with no network. See [Packaging commands](/reference/deploy/cli#kdeps-bundle-prepackage) |

## Cross-architecture builds

For the host architecture, kdeps reuses its own running binary as
the base, unless `--kdeps-version` names another version.  For all other architectures, it downloads the corresponding release
binary from [GitHub Releases](https://github.com/kdeps/kdeps/releases).

This means cross-arch builds require:
- A published kdeps release (you cannot download dev builds)
- Internet access while the command runs

```bash
# Works immediately for the host arch - no download required
kdeps build --to binary myagent.kdeps --arch linux-amd64  # on a Linux/amd64 host

# Requires download from GitHub Releases
kdeps build --to binary myagent.kdeps --arch linux-arm64
```

::: tip Dev builds
With a development build (the version ends in `-dev`), kdeps makes only the
binary for the host architecture. To make cross-arch binaries from a dev build,
give `--kdeps-version <release>`.
:::

## A new version of your workflow {#re-prepackaging}

Raise `metadata.version`, package the project, and make the binary again. The name of the file has the version, so the old binary stays:

```bash
kdeps build --to binary myagent-1.1.0.kdeps --arch all --output dist/   # dist/myagent-1.1.0-linux-amd64 and the others
```

## Using with CI/CD

This GitHub file makes the binaries for each tag that you push. They are at the end of the page of the run, under **Artifacts**:

```yaml
# .github/workflows/binaries.yml
name: Binaries
on:
  push:
    tags: ['v*']

jobs:
  binaries:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4

      - name: Install kdeps
        run: |
          curl -LsSf https://raw.githubusercontent.com/kdeps/kdeps/main/install.sh | sh
          echo "$HOME/.local/bin" >> "$GITHUB_PATH"

      - name: Make the binaries
        run: |
          kdeps build --to package . --output dist/
          # In kdeps 3.50.0 and older, leave "--arch all" out
          kdeps build --to binary dist/*.kdeps --arch all --output binaries/

      - uses: actions/upload-artifact@v4
        with:
          name: binaries
          path: binaries/
```

## Running a prepackaged binary

A prepackaged binary behaves exactly like `kdeps run myagent.kdeps` - it starts an API server, processes requests, and handles all workflow steps.

```bash
# Linux/macOS
chmod +x my-agent-1.0.0-linux-amd64
./my-agent-1.0.0-linux-amd64

# Windows
.\my-agent-1.0.0-windows-amd64.exe
```

When macOS or Windows blocks the file, see [When macOS or Windows stops the binary](/deploy/binaries#when-macos-or-windows-stops-the-binary).

The binary listens on `portNum` under `deploy:` `apiServer:` in `workflow.yaml` (default 16395). Workflow routes require `KDEPS_API_AUTH_TOKEN` (or `api_auth_token` in `~/.kdeps/config.yaml`):

```bash
export KDEPS_API_AUTH_TOKEN="$(openssl rand -hex 32)"
./my-agent-1.0.0-linux-amd64

curl -X POST http://localhost:16395/api/v1/chat \
  -H "Authorization: Bearer $KDEPS_API_AUTH_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"q":"Hello"}'
```

It takes the flags of `kdeps run`, such as `--port 8080` or `--plan`. `--help` lists them and the environment it reads, and `--version` prints the kdeps version built in. A command or a path (`./my-agent secret list`) is an error, since the binary runs only its own package. Give each `secret('NAME')` as `KDEPS_SECRET_<NAME>` in the environment (see [Secrets](/reference/workflow/secrets#where-secret-name-looks)).

## See also

- [Package command](/reference/deploy/cli#kdeps-bundle-package) - Creating `.kdeps` archives
- [Docker deployment](/deploy/docker) - Containerized deployment
