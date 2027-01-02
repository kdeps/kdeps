# AGENTS.md

This file is for coding agents (Claude Code, Cursor, Codex and others). Use it
to install kdeps for a user, or to change the code in this repository. People
start with [README.md](README.md) and [CONTRIBUTING.md](CONTRIBUTING.md).

kdeps turns one `workflow.yaml` into a self-hosted AI agent. The CLI is Go
(Cobra). Local models run through llamafile or Ollama.

## Which file you need

| Task | Read |
| :--- | :--- |
| Install kdeps on a user's computer | [Install kdeps for a user](#install-kdeps-for-a-user) below |
| Write a workflow, component or agency for a user | The kdeps skill: [docs/v2/reference/ai-assisted-authoring.md](docs/v2/reference/ai-assisted-authoring.md). Every project from `kdeps new` has its own `AGENTS.md`. |
| Change kdeps itself | [Change the code](#change-the-code) below |

This file is not the `AGENTS.md` that `kdeps new` writes into a project. That
text is in `cmd/new_guide.go`.

## Install kdeps for a user

1. Check the OS, the CPU architecture, the free disk space and the RAM. A local
   model download is 1 GB or more.
2. Install the CLI. It needs no administrator rights.

   ```bash
   brew install kdeps/tap/kdeps                                                    # macOS or Linux
   curl -LsSf https://raw.githubusercontent.com/kdeps/kdeps/main/install.sh | sh   # or the install script
   ```

   ```powershell
   irm https://raw.githubusercontent.com/kdeps/kdeps/main/install.ps1 | iex        # Windows PowerShell
   ```

3. Check the setup: `kdeps doctor` and `kdeps config`.
4. Make and run a project:

   ```bash
   kdeps new my-agent && cd my-agent
   kdeps validate workflow.yaml
   kdeps test .
   kdeps run --dev
   ```

   The new project uses PyBot (rule-based, no download). `kdeps model llama3.2`
   switches it to a local language model. Tell the user the download size first.

- Keep the server on the local machine unless the user asks for more.
- Do not install drivers, Docker or system packages as a side effect. Ask first.
- The full guide: [docs/v2/start/installation.md](docs/v2/start/installation.md).

## Change the code

### Layout

| Path | Contents |
| :--- | :--- |
| `main.go`, `cmd/` | CLI commands (Cobra), one file per command or subcommand |
| `pkg/domain/` | Core data models and interfaces |
| `pkg/parser/` | YAML and expression parsing |
| `pkg/executor/` | Execution engine and resource executors (`pkg/executor/llm/` for models) |
| `pkg/agent/` | The agent loop (`chat` with `loop:`) |
| `pkg/validator/` | `kdeps validate`, including deprecation warnings |
| `pkg/infra/` | External integrations (Docker, storage) |
| `assets/` | Embedded assets: model registries, events, templates |
| `examples/` | Example workflows. Each one must validate. |
| `tests/integration/`, `tests/e2e/` | Integration tests (Go) and end-to-end tests (`tests/e2e/e2e.sh`) |
| `docs/v2/` | The documentation site (VitePress) |

### Build and test

The Go version is in `go.mod`. Use the binary from `make build` (`./kdeps`),
not a kdeps on `PATH`.

```bash
make build                   # ./kdeps
make fmt && make lint        # gofmt and golangci-lint v2
make test-unit               # unit tests; fails below 90% coverage
make test                    # fmt, lint, build, unit, integration, e2e (stops at the first failure)
make test FAILFAST=0         # every suite, even after a lint or build failure
cd docs/v2 && npm run build  # the docs site, after a docs change
```

Tagged integration suites: `make test-integration-mcp`, `-browser`, `-llm`
(the last one needs a model). Some tests need Docker; `-short` skips them.

Before you say a change is ready, run `make test`, not only the package you
changed. A change to a default, a flag or a resource field can break tests in
`cmd/`, `pkg/`, `tests/` and `examples/` at the same time.

### Rules

- Add tests with every code change. A new CLI flag, resource or scanner needs a
  unit test, an integration test and an end-to-end test.
- Fix every lint issue in the files you touch, including old ones.
- Next steps, hints and turn notices that kdeps prints are in
  `pkg/notices/notices.yaml`. Read them with `notices.Text`; a test fails on
  a copy of a notice in Go.
- What an environment variable is, where to get it and which values it takes is
  in `pkg/envhelp/variables.yaml`. `kdeps env` shows it; a test fails when a
  tool, a listener or a provider reads a variable that is not there.
- Update `README.md` and every affected page under `docs/v2/` in the same pull
  request. Docs follow [the style guide](docs/v2/reference/style-guide.md)
  (ASD-STE100 Simplified Technical English).
- Do not break the public interface. To rename or remove a field, command,
  flag, `KDEPS_` variable or config key, follow
  [the stability policy](docs/v2/reference/stability.md): keep the old name
  working and add a warning in `pkg/validator/analysis_deprecated.go`.
- Fill in [the pull request template](.github/pull_request_template.md). Keep
  passed, failed and not run apart in "How it was tested".
- Report only results you produced. Do not write test output, logs,
  benchmarks or reproduction steps that you did not run. If a finding comes
  from reading code only, say so.
- If a test fails, report it with its output. Do not skip, disable or weaken a
  test to make a check pass.
- If the merge queue removes your pull request for a failed check, do not put
  it back unchanged. Read the failed job of the queue run. Merge `main` into
  the branch, correct the cause, and wait for the full run on the pull request
  (the label `full-ci`, which the Queue Removal workflow adds) to be green.
  Then turn auto-merge on again. Put it back with no change only when the log
  shows that the failure is not from your change: run Build and Test again on
  the same commit, wait for green, and say so in a comment on the pull request.
- A pull request with a conflict gets no checks, and auto-merge waits without
  end. After you turn auto-merge on, stay with the pull request until it is
  merged. When the Merge Conflicts workflow writes a comment on it, merge
  `main` into the branch and push.
- Discuss a large change, a refactor or a change to a default in an issue
  first.
