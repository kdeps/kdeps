# GitHub Actions Workflows

This directory contains the CI/CD workflows for the KDeps project.

## Workflows

### build-test.yml
**Trigger**: Push to main, Pull Requests, Merge queue

Runs lint, the security scans, and the unit, integration and E2E suites on Linux and Windows. The suites are split over runners so that no job takes much more than 5 minutes: unit, integration, two race shards and three E2E shards on Linux; three unit shards, integration and four E2E shards on Windows. Inside a job, tests that wait run next to each other: three E2E scenarios at a time (`E2E_LANES`), and on Windows four test binaries at a time (`tools/testlanes`, which runs the tests of `cmd` in parts on both systems). What runs depends on the event:

- **Pull request, with a merge queue on main**: lint, the security scans, the benchmarks, the Go unit and integration tests and the race tests on Linux. E2E and the Windows suites do not run here: the merge queue runs them before the change reaches main. The label `full-ci` on the pull request runs every suite on it too (add the label, then push or run the workflow again). The label asks for one green full run: the job `full-run-done` removes it after that run, and later pushes get the light run again. A docs-only change runs nothing. The first failure cancels the rest.
- **Pull request, with no merge queue on main**: everything, plus benchmarks. The `changes` job reads the rules of main on each run, so turning the queue off brings the full run back.
- **Merge queue**: everything except the benchmarks, on the pull request merged with main and with the pull requests ahead of it. When the pull request already passed every suite (label `full-ci`) on the same commit of main, the suites do not run again: its run tested the same source tree (`scripts/ci-already-tested.sh --queue`). A failure takes the pull request out of the queue; the failed run is in the checks of the pull request. Each queue run first cancels the queue runs whose branch the queue deleted (`scripts/ci-cancel-stale-queue-runs.sh`).
- **Push to main**: nothing again when the same source tree already passed with every suite on its PR or in the merge queue (`scripts/ci-already-tested.sh`). A PR that merged behind main has a new tree, so the suites run. A push that only updates the model catalogs skips the Windows suites.
- **Push to a branch without a PR**: nothing.

The `coverage` job adds up the coverage of the unit and the integration tests and fails below the percentage in `.coverage-floor` (`scripts/coverage-merge.sh`). The code in `tests/` does not count.

Four jobs on a push to main only save caches that the pull request and queue runs read, and do nothing when the cache is there: `lint-cache` (once a day: the Go caches and the golangci-lint results that `lint` and the E2E shards read), `race-cache` (once a week: the race build that `test-race` reads), `windows-go-cache` (once a week) and `e2e-debs-cache` (once for each runner image).

### queue-removal.yml
**Trigger**: The merge queue removes a pull request (`pull_request`, type `dequeued`)

When the cause is a failed check, `scripts/ci-queue-removal.sh` adds the label `full-ci` to the pull request, starts its newest Build and Test run again and writes a comment. The `changes` job stops that attempt at once, because the workflow started it and not a person: the commit already failed in the queue, and the author nearly always pushes a correction before a full run ends. The required checks are then red. The next push, or a run that a person starts again, has every suite, so the pull request can go back into the queue only after a full green run of its own. After a removal for any cause it also stops the queue run that the pull request left behind. The workflow does nothing for a merge and for a pull request from a fork.

### merge-conflicts.yml
**Trigger**: Push to main, manual

A merge to main can give an open pull request a conflict. GitHub then starts no checks on it and does not tell the author, so auto-merge waits without end. `scripts/ci-merge-conflicts.sh` writes one comment for each head commit of such a pull request. Drafts are left alone.

### codeql.yml
**Trigger**: Pull Requests, daily at 5:30 AM UTC, manual

Scans each PR, and main once a day.

### release.yml
**Trigger**: Version tags (v*)

Creates official releases when version tags are pushed. This workflow:
- Keeps the last complete release as the latest until the new one has its files
- Runs the release gate (release-gate.yml) first; a red cell stops the release
- Builds binaries for all supported platforms (macOS, Linux, Windows)
- Uses GoReleaser for cross-platform compilation with Zig
- Publishes releases to GitHub
- Updates Homebrew tap
- Triggers deployment to kdeps-io website

**Usage**:
```bash
git tag v2.1.0
git push origin v2.1.0
```

### release-gate.yml
**Trigger**: Called by release.yml, manual via workflow_dispatch (a ref), pull requests that change a template, `kdeps new`/`kdeps run` output or the gate

The release gate matrix: the six `kdeps new` templates x Linux, macOS and Windows PowerShell x plain and `--dev` x overlapping requests (`tests/e2e/release_matrix.sh`, with the mock LLM), plus the printed-command test. On Windows the printed Try it command runs in PowerShell as pasted. Each OS job writes its cells as a table to the job summary. A red cell fails the gate, and release.yml does not publish.

### nightly-release.yml
**Trigger**: Daily at 2 AM UTC, Manual via workflow_dispatch

Automatically updates Go modules and creates nightly releases. This workflow:
- Checks for code changes since the last release tag
- Updates all Go modules to their latest versions using `go get -u ./...`
- Tracks which modules were updated and generates a detailed summary
- Runs `go mod tidy` to clean up dependencies
- Validates changes with linting, building, and unit tests
- Commits updated `go.mod` and `go.sum` to main branch (if module updates exist)
- Sends a refreshed llamafile/GGUF registry to main through a pull request and the merge queue (`scripts/ci-bot-pr.sh`); the nightly is built with the new registry
- Cleans up any existing release/tag with the same name (prevents 422 errors from failed uploads)
- Creates a nightly tag with format `vX.X.X-nightlyYYYYMMDDHHMM`
- Builds and publishes binaries with updated dependencies
- Enhances release notes with module update information and build status
- **Release type**: Always a pre-release, never the latest. The install scripts, Homebrew, Scoop and `/releases/latest` give the newest stable release; `install.sh nightly` and `kdeps upgrade --self --nightly` give a nightly
- **Release trigger**: Creates a release if either code changes exist since last release OR module updates are available
- Skips release only if no code changes AND no module updates exist

**Module Update Tracking**:
The workflow now includes detailed information about which modules were updated in the release notes, showing:
- Module name
- Old version → New version
- Total count of updated modules

**Error Recovery**:
If a previous nightly release failed mid-upload, the workflow will automatically clean up the partial release and tag before creating a new one, preventing "422 Validation Failed: already_exists" errors.

**Manual Trigger**:
1. Go to Actions tab in GitHub
2. Select "Nightly Release" workflow
3. Click "Run workflow"

### harvest-openrouter.yml
**Trigger**: Daily at 6:15 AM UTC, Manual via workflow_dispatch

Refreshes the OpenRouter free-model catalog (`assets/models/openrouter.yaml`) from the public models API. No API key. When the list changes, the harvester bumps the registry version, the workflow opens a pull request with that file (`scripts/ci-bot-pr.sh`), auto-merge sends it through the merge queue, and Publish Assets ships it after the merge. `kdeps upgrade models/openrouter` then installs it. An unchanged list does not commit.

**Manual Trigger**:
1. Go to Actions tab in GitHub
2. Select "Harvest OpenRouter" workflow
3. Click "Run workflow"

### real-llm.yml
**Trigger**: Daily at 3:00 AM UTC, Manual via workflow_dispatch

Tests what the mock LLM cannot. Not a required check.

- `real-llm`: downloads and serves real local models (llamafile, ollama) and runs the real-model E2E scripts.
- `offline-appliance`: `scripts/offline-smoke.sh` prepackages the `api-service` template with `--include-models`, then runs the binary under `unshare --net` with an empty HOME. The chat must answer from the bundled model.

### docs.yml
**Trigger**: Push to main (docs changes), Manual

Builds and deploys the documentation site.

### real-model-pages.yml
**Trigger**: Manual via workflow_dispatch

Follows pages of the docs with the released kdeps and real models: the tutorials, the Agent loop pages, the LLM server pages, or the catalog components that need a runner. Choose one in the field "What to follow", and name single parts if you do not want all of them.

### Checks of the deploy pages and packages
**Trigger**: Pull requests that change the files named in each workflow, manual

None of these is a required check. Each runs only for its own files, because it takes minutes to an hour.

- `deploy-examples.yml`: the READMEs of the Docker and Kubernetes examples.
- `deploy-pages.yml`: the Docker and Kubernetes pages, and images with each setting.
- `deploy-pipelines.yml`: the GitHub, GitLab and Docker Swarm files of the deploy reference.
- `online-page.yml`: the page "Put your agent online".
- `packaging.yml`: single binaries and bootable images, started in QEMU.

### Other workflows

- `publish-assets.yml` (push to main): publishes the versioned assets and example agents to the registry.
- `example-screenshots.yml` (manual, pull requests that change its tool): takes the missing screenshots of the examples.
- `dependabot-auto-merge.yml` (pull requests that change dependencies): turns on auto-merge for the small updates of Dependabot.
- `release-check.yml` (a published release): fails when a release has no binaries.
- `bump-version.yaml` (manual): pushes the next version tag.
- `cleanup.yml` (weekly): deletes old artifacts.

## Temporary workflows

A workflow file on a branch gets its own entry in the Actions tab, and the entry stays after the file is gone, until its runs are deleted. To try something on a runner, add a job to a workflow that is already here, on your branch. If you need a file of its own, delete its runs when you are done.

## Secrets Required

The workflows require the following secrets to be configured in the repository:

- `RELEASE_TOKEN`: Personal Access Token with repo and packages write permissions
  - Used by: release.yml, nightly-release.yml, harvest-openrouter.yml
  - Purpose: Push commits, create releases, trigger other workflows

## Best Practices

1. **Testing**: Always run `make test` locally before pushing
2. **Linting**: Run `make lint` to catch issues before CI
3. **Version Tags**: Follow semantic versioning (v2.x.x)
4. **Nightly Builds**: Monitor nightly workflow results to catch dependency issues early
5. **Dependencies**: Review nightly update commits before merging critical changes

## Troubleshooting

### Nightly Release Issues

If the nightly release workflow fails:

1. **Linting Failures**: Module updates may introduce linting issues
   - Check the workflow logs for specific errors
   - Fix issues in a separate PR
   - The next nightly run will apply updates again

2. **Test Failures**: Updated dependencies may break tests
   - Review the test failure logs
   - Update tests or pin problematic dependencies
   - Consider adding go.mod constraints if needed

3. **No Updates**: Workflow skips if no code changes AND no module updates exist
   - This is expected behavior
   - Check logs to confirm "No changes since last release" message
   - A release is triggered if either code changes or module updates exist

4. **Authentication Issues**: RELEASE_TOKEN problems
   - Verify token has correct permissions
   - Token must have repo and packages:write scopes
   - Token must not be expired

### General CI Issues

- **macOS Runner Failures**: Release workflows use macOS runners which can have limited availability
- **Timeout Issues**: E2E tests have 15-minute timeout; extend if needed
- **Dependency Downloads**: First run after cache clear will be slower

## Monitoring

- View workflow runs: [Actions Tab](https://github.com/kdeps/kdeps/actions)
- Check workflow status badges in README.md
- Review nightly commits with `[nightly]` tag in commit message
