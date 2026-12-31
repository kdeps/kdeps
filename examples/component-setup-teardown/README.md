# component-setup-teardown

Demonstrates **component setup and teardown lifecycle hooks** — automatic dependency installation and per-run cleanup.

## Structure

```
component-setup-teardown/
├── workflow.yaml
├── components/
│   └── word-counter/
│       └── component.yaml    # setup + teardown hooks
└── resources/
    ├── 01-count-intro.yaml
    ├── 02-count-poem.yaml
    └── 03-response.yaml
```

## Usage

```bash
kdeps run examples/component-setup-teardown
```

## What Happens on First Run

Before the first call of the component, kdeps does what the `setup` block says:

1. It installs the `pythonPackages` (`nltk`) into a Python environment of its own. The terminal shows the folder: `Python venv: ...`.
2. It installs the `osPackages` that the computer does not have yet.
3. It runs the `commands`.

Setup runs once while `kdeps run` runs, before the first call of the component. When a command fails, the call fails and the next call runs setup again.

## Setup Block

```yaml
setup:
  pythonPackages:
    - nltk                        # installed via uv pip into isolated venv
  osPackages:
    - coreutils                   # installed via apt-get / apk / brew
  commands:
    - "mkdir -p /tmp/word-counter"
```

- **`pythonPackages`** — pip packages installed into the kdeps-managed Python venv
- **`osPackages`** — system packages; installer is auto-detected (apt-get / apk / brew); already-installed packages are skipped
- **`commands`** — shell commands run once after packages are ready. `python3` in a command is the Python that has the `pythonPackages`, so `python3 -c "import nltk"` works there

## Teardown Block

```yaml
teardown:
  commands:
    - "rm -f /tmp/word-counter-*.tmp"
```

Teardown runs **after every invocation**, not just the first. Use it for:
- Deleting temporary files
- Releasing locks
- Resetting per-run state

## Setup vs Teardown Timing

| Hook | When it runs |
|------|-------------|
| `setup` | Once for each `kdeps run`, before the first call |
| `teardown` | After every component invocation |

## Sample Output

The run ends with the two results. Each is the full result of the `exec` step of the component; the counts are in `stdout`:

```json
{
  "intro_stats": {
    "stdout": "{\"label\": \"intro\", \"word_count\": 17, \"sentence_count\": 2, \"unique_words\": 16, \"avg_word_len\": 4.06}\n",
    "stderr": "",
    "exitCode": 0,
    "success": true,
    "timedOut": false
  },
  "poem_stats": {
    "stdout": "{\"label\": \"poem\", \"word_count\": 21, \"sentence_count\": 3, \"unique_words\": 19, \"avg_word_len\": 4.1}\n",
    "stderr": "",
    "exitCode": 0,
    "success": true,
    "timedOut": false
  }
}
```

Each result also has `command` and `result` (the same text as `stdout`).

## Validate

```bash
kdeps validate examples/component-setup-teardown
```
