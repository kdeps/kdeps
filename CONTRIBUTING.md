# Contributing to kdeps

Thank you for considering a contribution to kdeps.

kdeps is an AI appliance builder: you define what an agent does in YAML and run
it locally or deploy it anywhere. Contributions that make AI workflow
orchestration simpler, faster, or more reliable are welcome.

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

- **Go**: the version in `go.mod`.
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
make test-e2e          # tests in tests/e2e/
```

`make test` also runs CodeQL when `codeql` is installed, and the kdeps-io tests
when a `kdeps-io` clone is in the repository folder. The summary shows each
one that it skips. Some tests need a running Docker daemon and are skipped with
`-short`.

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
   page under `docs/v2/`, and the matching chapters under `book/`. Stale docs
   are a bug.
5. **Validate the docs**: `cd docs/v2 && npm run build`.
6. **Do not break the public interface.** To rename or remove a field, command,
   flag, `KDEPS_` variable or config key, follow the
   [stability policy](docs/v2/reference/stability.md): keep the old name
   working, add a warning to `pkg/validator/analysis_deprecated.go`, and add a
   row to its "Current deprecations" table.
7. **Keep commits focused** with clear messages.
8. **Explain the why** in the pull request description, not just the what.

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
pull request out of the queue: read the failed run in its checks, fix it and
push. To run every suite on the pull request itself, add the label `full-ci`,
then push. Run `make test` before you push: it runs E2E too.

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
  commit `go.mod` and `go.sum`, and publish a `nightly-YYYYMMDD-HHMM` release.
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
