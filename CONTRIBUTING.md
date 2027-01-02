# Contributing to kdeps

Thank you for considering a contribution to kdeps.

kdeps is an open-source runtime for AI workflows and agents: you write the
steps as YAML files, and one binary runs them on your own machine. Contributions
that make AI workflow orchestration simpler, faster, or more reliable are
welcome.

By contributing, you agree that your contributions are licensed under the
project's [Apache 2.0 License](LICENSE), and you agree to follow the
[code of conduct](CODE_OF_CONDUCT.md).

## Ways to contribute

- **Report a bug**: open an issue with a clear description, reproduction steps,
  and expected versus actual behavior.
- **Suggest a feature**: start a thread in
  [Discussions](https://github.com/kdeps/kdeps/discussions).
- **Improve the docs**: edit the pages under `docs/v2/`. Follow the
  [documentation style guide](docs/v2/reference/style-guide.md) (prose follows
  ASD-STE100 Simplified Technical English) and the
  [docs contributing guide](docs/v2/reference/contributing-docs.md).
- **Write code**: submit a pull request for a bug fix or a feature.

## Before you start

Install:

- **Go**: the version in `go.mod`. A newer Go formats and generates some
  files differently, and then `make fmt` and `make lint` change files that you
  did not touch. With a newer Go, set the version for the commands:
  `export GOTOOLCHAIN=go1.26.12` (the number from `go.mod`).
- **Node.js 20 or later** and **[d2](https://d2lang.com)** for the docs site.
  You need them only for a change under `docs/v2/`.
- **golangci-lint**: `make lint` installs the version in
  `.golangci-lint-version` into `./bin`. Do not use another version.
- **uv** (recommended) for Python-backed resources.
- **Docker** (optional) for container image builds.
- **A C compiler** on Windows: `go-sqlite3` needs cgo. Without `gcc` on `PATH`,
  `CGO_ENABLED` auto-disables and sqlite-backed tests fail at runtime.

Then:

```bash
git clone https://github.com/kdeps/kdeps.git
cd kdeps
make deps
```

## Development workflow

### Build

```bash
make build      # produces ./kdeps in the repo root
```

Use `./kdeps` for local verification. Do not rely on a globally installed
binary - it is not updated by `make build`.

### Test

```bash
make test              # fmt, lint, build, unit, integration, e2e, govulncheck (stops at the first failure)
make test FAILFAST=0   # every suite, even after a failure, then a summary of each
make test-unit         # unit tests only; fails below 90% coverage
make test-integration  # tests in tests/integration/
make coverage-merge    # adds up the coverage of the two; fails below .coverage-floor
make test-e2e          # tests in tests/e2e/
make test-e2e-coverage # the same, and shows which statements they run
```

`make test` also runs CodeQL when `codeql` is installed, and the kdeps-io tests
when a `kdeps-io` clone is in the repository folder. The summary shows each
one that it skips. Some tests need a running Docker daemon and are skipped with
`-short`.

A statement counts as tested when a unit or an integration test runs it. When
your tests raise the total, raise the percentage in `.coverage-floor` too.

The tests in `tests/integration/databases` need a real server and are skipped
without one. Name an empty database that they may fill in
`KDEPS_TEST_POSTGRES_URL` (`postgres://user:pass@127.0.0.1:5432/kdeps_test`) and
`KDEPS_TEST_MYSQL_URL` (`mysql://root:pass@127.0.0.1:3306/kdeps_test`). CI sets
both.

Run the tests as a normal user, with a network connection. As `root` (the
default in many containers), the tests that expect a "permission denied" error
fail, and with no network the tests that download a file fail.

### Lint

```bash
make fmt
make lint
```

Fix every lint issue before opening a pull request, including pre-existing ones
in files you touched.

## Pull request guidelines

1. **Discuss large changes first** in an issue or discussion.
2. **Branch** from `main` (for example `feat/add-x` or `fix/y`).
3. **Add tests** for every code change: unit, and at least one integration and
   one end-to-end test for a new CLI flag, resource, or scanner.
4. **Update the docs** in the same pull request: `README.md`, every affected
   page under `docs/v2/`. Stale docs are a bug.
   When a person who already runs an agent can meet the change (a new
   warning, a command with a new name, a step that behaves differently), add
   one line to the first section of
   [Upgrade notes](docs/v2/reference/upgrade-notes.md). When a release is
   out, that section gets the number of the release as its heading.
5. **Validate the docs**: `cd docs/v2 && npm ci && npm run build`, then the
   checks in the
   [docs contributing guide](docs/v2/reference/contributing-docs.md#3-validate).
6. **Do not break the public interface.** To rename or remove a field, command,
   flag, `KDEPS_` variable or config key, follow the
   [stability policy](docs/v2/reference/stability.md): keep the old name
   working, add a warning to `pkg/validator/analysis_deprecated.go`, and add a
   row to its "Current deprecations" table.
7. **Keep commits focused** with clear messages.
8. **Explain the why** in the pull request description, not just the what.

## Change a component or an example

The components of the catalog are in `assets/components/NAME/`. The examples
are in `examples/NAME/`. The `./kdeps` from `make build` reads `assets/` of the
checkout when you run it in the repository, so a changed component is in use at
once:

```bash
./kdeps info components/NAME                  # the description and the inputs
./kdeps validate examples/NAME/workflow.yaml
./kdeps test examples/NAME                    # when the example has evals
```

Each change needs a higher version, also when you change only a README:

| You changed | Raise `version` in |
| :--- | :--- |
| A file in `assets/SET/NAME/` (a component, a template) | `assets/SET/NAME/template.yaml` |
| A YAML file directly in a folder of `assets/` | That file |
| A file in `examples/NAME/` of a published example (the list is in `pkg/registry/publish/examples.go`) | `examples/NAME/workflow.yaml` and `examples/NAME/kdeps.pkg.yaml`: the same number in the two files |

Without the higher version, the release of the catalog stops after the merge,
and no new component gets to the users. Check it before you push:

```bash
scripts/check-asset-versions.sh origin/main HEAD      # after the commit
go test ./pkg/registry/publish/ ./tests/integration/assets/ -count=1
```

Use `-count=1`: the test cache of Go does not see a change to an asset file.
A new component must also be in the component catalog page of the docs.
`go test ./cmd/ -run TestDocsComponentCatalog` tells you when it is not.

## Rules that the checks enforce

These rules stop most first pull requests. The checks on a pull request find
each of them, and `make lint` and `make test` find all but the last one.

| Rule | What to do |
| :--- | :--- |
| No new `//nolint` comment | Fix the code. `scripts/check-nolint-budget.sh` counts them. |
| A line has 120 columns at most, also in tests. A tab counts as 4. | Break the line. |
| The cognitive complexity of a function is 20 at most, also in tests | Move a part into a helper function. |
| No new global variable, also not as a seam for a test | Give the value as a parameter. |
| `context.Background()` only in `cmd/process_ctx.go` | Use `processRoot()` in `cmd/`. Run `go test .` in the repository root. |
| The generated files agree with the code | Run `make generate` after a change to what a command calls in `pkg/assets` or `pkg/agent`, and after a change in `assets/events` or `assets/shelves.yaml`. Commit the result. |
| A text that kdeps prints is in `pkg/notices/notices.yaml` | Read it with `notices.Text`. |
| A new command or flag is in `docs/v2/reference/cli.md` | Add the line in the same pull request. |
| A YAML example on a docs page is a complete resource | `kdeps validate` must pass for it. A step that reads another step needs `flow.requires`. |
| A benchmark does not get more than 5% worse in allocations | Do not do the same work twice, for example a second parse of a manifest. |

## Project layout

| Path | Contents |
| :--- | :--- |
| `cmd/` | CLI commands (Cobra) |
| `pkg/domain/` | Core data models and interfaces |
| `pkg/parser/` | YAML and expression parsing |
| `pkg/executor/` | Execution engine and resource executors |
| `pkg/agent/` | Agent loop mode |
| `pkg/infra/` | External integrations (Docker, storage) |
| `docs/v2/` | VitePress documentation source |

## Checks on a pull request

`main` has a merge queue. A pull request runs lint, the security scans, the
benchmarks, the Go tests and the race tests on Linux. When they pass, the pull
request goes into the queue, and the queue runs every suite (with E2E and the
Windows suites) on the change merged with `main`. A failure there takes the
pull request out of the queue. The Queue Removal workflow then makes the checks
of that commit red and adds the label `full-ci`, and a comment on the pull
request says so. Read the failed job of the queue run, merge `main` into your
branch, correct the cause and push: that run has every suite. If the failure is
not from your change, run Build and Test again on the same commit. Turn
auto-merge on again only when the full run on the pull request is green: each
failure in the queue also starts the runs of the pull requests behind yours
again. To run every suite on a pull request at any time, add the label
`full-ci`, then push or run the workflow again. The label goes away after one
green full run. Run `make test` before you push: it runs E2E too.

A pull request that changes only files under `docs/` or `*.md` files runs the
docs build and the docs checks, not the Go suites. A README under `examples/`
or `assets/` counts as code, because it needs the higher version.

## Releases

- **Versioned releases** are triggered by pushing a `v*` tag. The release
  workflow builds and publishes binaries for all supported platforms, then
  installs the release with `install.sh` to check it. Tag with
  `scripts/release.sh vX.Y.Z`: it never tags a commit whose message carries a
  skip-CI marker such as `[skip ci]`, because GitHub
  starts no workflow for such a tag push.
- **The release gate** runs first. Each `kdeps new` template (api-service,
  agency, assistant, component, sql-agent, whatsapp-bot) runs on Linux, macOS
  and Windows PowerShell, plain and with `--dev`, with overlapping requests,
  and the printed-command test runs. A red cell stops the release before
  anything is published. The gate is `.github/workflows/release-gate.yml`.
  Run one OS locally with `KDEPS_BIN=./kdeps bash tests/e2e/release_matrix.sh`
  (`RM_TEMPLATES` and `RM_MODES` pick cells). Fix a red cell, then tag again
  or run Actions > Release by hand with the tag.
- **A release without binaries**: the Release check workflow fails when a
  published release has no binaries after 80 minutes. Release the tag by
  hand: Actions > Release > Run workflow, branch `main`, the tag as input.
- **Nightly releases** run daily at 02:00 UTC: update Go modules, validate,
  commit `go.mod` and `go.sum`, and publish a `vX.Y.Z-nightlyYYYYMMDDHHMM`
  pre-release. A nightly build does not pass the release gate, so it is never
  the latest release: the install commands in the docs, Homebrew and Scoop
  give the newest stable one.
- **Agents with local `gh`**: `scripts/agent-pr.sh pr TITLE [BODY]` opens a
  pull request from the current branch (or `--branch NAME`) and enables
  auto-merge (squash). It merges when required checks pass.
  `scripts/agent-pr.sh patch` cuts the next patch release (v3.43.2 to v3.43.3,
  for fixes only) and `scripts/agent-pr.sh minor` the next minor release
  (v3.43.2 to v3.44.0, for new features), with `scripts/release.sh` and no
  confirmation. Both tag `origin/main`, or the commit you add:
  `scripts/agent-pr.sh minor 092e233`. Add `--dry-run` to see the tag and the
  commit without a push. A major release stays with a maintainer.
- **When the tag push is refused**, for example in a cloud agent session that
  may push only its own branch, `scripts/release.sh` leaves no local tag and
  prints the command to run in a checkout that may push tags:
  `git fetch origin main && sh scripts/release.sh vX.Y.Z COMMIT`.

## See also

- [Code of conduct](CODE_OF_CONDUCT.md)
- [Security policy](SECURITY.md)
- [Support](SUPPORT.md)
- [Governance](GOVERNANCE.md)
