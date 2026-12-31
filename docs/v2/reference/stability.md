# Stability and deprecation policy

This page tells you which parts of kdeps stay stable across releases, how a part becomes deprecated, and how long a deprecated part keeps working. The policy applies from kdeps 3.21.

## Versions

kdeps uses [semantic versions](https://semver.org/): `MAJOR.MINOR.PATCH`.

| Release | Can contain |
|---|---|
| Patch (`3.20.1`) | Bug fixes and security fixes. No new fields, no removed fields. |
| Minor (`3.21.0`) | New features, new fields, new commands, and new deprecations. No removals, except the removals that this page allows. |
| Major (`4.0.0`) | Removals and changes that are not compatible. |

## What is stable

These parts are the public interface. A minor or patch release does not remove them or change what they do.

| Part | Examples |
|---|---|
| The `workflow.yaml`, resource, component, and agency schema for `apiVersion: kdeps.io/v1` | Field names, field types, the default values, the `requires:` order |
| Expression functions and operators | `get()`, `set()`, `info()`, `{{ }}` blocks |
| CLI commands and their flags | `kdeps run`, `kdeps validate`, `kdeps build`, `--dev` |
| Environment variables that start with `KDEPS_` | `KDEPS_REGISTRY_MIRROR`, `KDEPS_REQUIRE_SIGNED` |
| Keys in `~/.kdeps/config.yaml` | `registry_keys`, `require_signed` |
| The HTTP API that a workflow serves | Routes, the request and response envelope, status codes |
| Names of registry packages that kdeps publishes | `base-<type>-<name>` |
| Exit codes | `0` for success, not `0` for an error |

## What is not stable

These parts can change in any release. Do not build automation that reads them.

- Log text and the text of error messages. Use `KDEPS_LOG_FORMAT=json` and the exit code instead.
- The layout of `~/.kdeps/` (caches, the asset store, `lock.json`). Use the CLI to read and change it.
- Go packages in the kdeps repository. kdeps is a program, not a Go library.
- Default models, default model versions, and the contents of the free-model list.
- Fields, commands, and flags that the documentation marks as experimental.
- Output that `--help` shows, other than the names of commands and flags.

## How a part becomes deprecated

If a stable part must change, kdeps deprecates it first. A deprecation has these steps:

1. A minor release adds the replacement. The old part continues to work and does the same thing as before.
2. The same release lists the deprecation in the [table below](#current-deprecations) and in the release notes. Each entry gives the replacement and the first version that can remove the old part.
3. If you use the old part, `kdeps validate` shows a warning. The warning names the replacement.
4. The old part keeps working for a minimum of two minor releases and a minimum of 90 days, whichever is longer.
5. A major release can remove it. A minor release can remove it only after step 4, and only if the release notes say so.

If you rename a field, a command, or a package, the old name stays as an alias for the same period. One time kdeps did not do this: see the command names of 3.47 under [Exceptions](#exceptions).

## Exceptions

kdeps can change a stable part without a deprecation period for one of these reasons:

- **Security.** If an old behavior is not safe, a patch release can turn it off. The release notes tell you what changed and how to get the old behavior back, if that is possible.
- **Bugs.** If a part does not do what the documentation says, kdeps fixes the part to agree with the documentation. If many workflows depend on the old behavior, kdeps deprecates it instead.
- **Third-party removals.** If a model provider, a package index, or another external service removes something, kdeps cannot keep it.
- **The command names of 3.47.** kdeps 3.47 gave some commands a new name and removed the old names in the same release, with no deprecation period. An old name fails and prints the new one. See [Names that changed](/reference/cli#names-that-changed).

## Current deprecations

| Deprecated | Replacement | Since | Removal not before |
|---|---|---|---|
| Top-level `pythonPackages:` on a `Component` | `setup.pythonPackages:` | 3.x (earlier than this policy) | 4.0.0 |
| Unknown top-level resource keys, and moved ones such as `restrictToRoutes` (ignored, with a warning) | The key the warning names; see [Unknown or moved resource key](/reference/troubleshooting#unknown-or-moved-resource-key) | 3.21 | 3.23.0, and 90 days after 3.21.0; then they are errors |
| Unknown keys inside a step, such as `httpClient.body` or `exec.cwd` (ignored, with a warning) | The key the warning names | 3.42 | 3.44.0, and 90 days after 3.42.0; then they are errors |
| `args`, `lockFile`, `packages`, `pyprojectFile` and `repositories` under `deploy.runtime` (they never had an effect; now with a warning) | `env`, `requirementsFile`, `osPackages`, `pythonPackages` | 3.42 | 3.44.0, and 90 days after 3.42.0 |

Deprecations from before this policy stay until a major release.

## Before you upgrade

1. Read the [Upgrade notes](/reference/upgrade-notes) for each version between your version and the new version. They say what you must do and which new warnings you meet.
2. Run `kdeps validate` on each workflow with the new binary. Fix each deprecation warning. For a key that moved, `kdeps validate --fix` does it. See [Update an old project](/workflow/update-project).
3. Run your tests with the new binary. To test without a model, set `KDEPS_LLM_OVERRIDE_URL` to a stub server.

A built image from `kdeps build` contains its own runtime. It does not change when you upgrade the `kdeps` binary on your computer.

## Related

- [Why kdeps?](/reference/start/why-kdeps#what-you-should-expect-to-maintain)
- [CLI reference](/reference/cli)
- [Advanced config](/reference/advanced-config)
