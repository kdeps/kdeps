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

The binary needs no kdeps installation and no Docker on the target machine. Add `--include-models` to put the chat models inside, for a machine with no network. That adds 1 to 4 GB for each model.

## Read next

- [Prepackage - standalone executables reference](/reference/deploy/binaries) - every key, option and detail
- [`kdeps bundle package`](/reference/deploy/cli#kdeps-bundle-package) - make the `.kdeps` archive
- [Docker deployment](/deploy/docker) - Containerized deployment
