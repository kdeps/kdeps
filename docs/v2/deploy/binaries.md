---
searchWords: share send colleague one file standalone executable binary
---

# Standalone binaries

`kdeps build --to binary` puts a `.kdeps` workflow archive into the kdeps binary. The result is one self-contained executable per architecture: copy it to the target machine and run it.

```text
kdeps new -> kdeps run -> kdeps build --to package -> kdeps build --to binary -> one binary per target
```

```bash
kdeps build --to package my-agent/ --output dist/
kdeps build --to binary dist/my-agent-1.0.0.kdeps --output dist/
./dist/my-agent-1.0.0-linux-amd64
```

## Give your agent to a person who has kdeps

The `.kdeps` file of `kdeps build --to package` is the whole project in one file (about the size of your files). Send it. The other person runs it with kdeps:

```bash
kdeps run my-agent-1.0.0.kdeps
```

The file leaves out hidden files such as `.env`. The other person sets `KDEPS_API_AUTH_TOKEN` and the keys of the models on their computer. To try it on their own computer with no token, they add `--dev`.

## One binary for each target

With no `--arch`, the command makes five binaries: Linux and macOS for `amd64` and `arm64`, and Windows for `amd64`. Each one is about 150 MB. To make only one, name it: `--arch linux-amd64`.

An agent with an API needs a token, as it does with `kdeps run`. Set it on the target machine before you start the binary:

```bash
export KDEPS_API_AUTH_TOKEN="$(openssl rand -hex 32)"
echo $KDEPS_API_AUTH_TOKEN      # the token that callers send
./my-agent-1.0.0-linux-amd64
```

The binary needs no kdeps installation and no Docker on the target machine. A project with a `python` step needs [uv](/workflow/resources/python#install-uv) there. Add `--include-models` to put the chat models inside, for a machine with no network. That adds the size of each model: 1.1 GB for `llama3.2`, more for a larger one. Build from the `.kdeps` file, as above, not from the folder: see [For a machine with no network](/reference/deploy/cli#kdeps-bundle-prepackage).

Each start of a binary with a model takes about half a minute, and more on Windows: it writes the model to the temporary folder. That needs free space for four times the size of the model, 4.4 GB for `llama3.2`. When the temporary folder is small, name another one: `TMPDIR=/big-disk/tmp ./my-agent-1.0.0-linux-amd64`. The files go away when the agent stops.

## When macOS or Windows stops the binary

The binary has no signature of a known developer. macOS and Windows can block it when a person got it from a browser or a mail program:

- **macOS:** run `xattr -d com.apple.quarantine my-agent-1.0.0-darwin-arm64`, then start it.
- **Windows:** select **More info**, then **Run anyway**. In PowerShell, `Unblock-File .\my-agent-1.0.0-windows-amd64.exe` does the same.

On macOS and Linux, a downloaded file must also be made a program: `chmod +x my-agent-1.0.0-linux-amd64`.

## Read next

- [Standalone binaries reference](/reference/deploy/binaries) - every key, option and detail
- [`kdeps build --to package`](/reference/deploy/cli#kdeps-bundle-package) - make the `.kdeps` archive
- [Docker deployment](/deploy/docker) - Containerized deployment
