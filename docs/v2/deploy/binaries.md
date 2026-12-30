# Prepackage - standalone executables

`kdeps bundle prepackage` puts a `.kdeps` workflow archive into the kdeps binary. The result is one self-contained executable per architecture: copy it to the target machine and run it.

```text
kdeps new -> kdeps run -> kdeps bundle package -> kdeps bundle prepackage -> one binary per target
```

```bash
kdeps bundle package my-agent/ --output dist/
kdeps bundle prepackage dist/my-agent-1.0.0.kdeps --output dist/
./dist/my-agent-1.0.0-linux-amd64
```

With no `--arch`, the command makes five binaries: Linux and macOS for `amd64` and `arm64`, and Windows for `amd64`. Each one is about 150 MB. To make only one, name it: `--arch linux-amd64`.

An agent with an API needs a token, as it does with `kdeps run`. Set it on the target machine before you start the binary:

```bash
export KDEPS_API_AUTH_TOKEN="a-long-random-text"
./my-agent-1.0.0-linux-amd64
```

The binary needs no kdeps installation and no Docker on the target machine. Add `--include-models` to put the chat models inside, for a machine with no network. That adds 1 to 4 GB for each model.

## Read next

- [Prepackage - standalone executables reference](/reference/deploy/binaries) - every key, option and detail
- [`kdeps bundle package`](/reference/deploy/cli#kdeps-bundle-package) - make the `.kdeps` archive
- [Docker deployment](/deploy/docker) - Containerized deployment
