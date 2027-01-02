# Work on an agent in a team

An agent is a folder of text files, so a team shares it with git. This page shows how to make a project that a colleague can run after `git clone`, and that checks itself on each pull request.

## Say which variables the project needs

Keys and addresses are in `.env`, which stays out of git. Commit the names:

```bash
kdeps env --example > .env.example
```

```text
# The variables that this project reads, written by: kdeps env --example
# Copy this file to .env, set the values, and keep .env out of git.

# The token that callers send. kdeps run --dev makes one.
# KDEPS_API_AUTH_TOKEN=

# The stock server of the shop.
STOCK_URL=
```

The comment above `STOCK_URL` is yours. Write one for each variable of your own: [`kdeps env` shows it](/reference/cli-dev#explain-a-variable-of-your-own) to the next person.

A colleague then does:

```bash
git clone https://github.com/acme/shop
cd shop
kdeps env                 # asks for each value and saves it in .env (after 3.50.0)
kdeps run --dev
```

## Say which kdeps it needs

```yaml
# workflow.yaml
apiVersion: kdeps.io/v1
kind: Workflow
kdeps: ">=3.43.0"
```

An older kdeps stops and says to run `kdeps upgrade --self`. See [the kdeps version a project needs](/reference/workflow/configuration#the-kdeps-version-a-project-needs).

## Check each pull request

```bash
kdeps export ci                  # GitHub: .github/workflows/kdeps.yml
kdeps export ci --for gitlab     # GitLab: .gitlab-ci.yml
```

The file installs the version of kdeps that wrote it, and runs two commands. You can run the same ones before you push:

```bash
kdeps validate --skip-env        # the files are correct
kdeps test                       # the evals pass
```

`--skip-env` is there because the CI server has no keys. On GitHub, each mistake shows on its line of the pull request.

The evals need no key either, when they do not call the outside world:

- `mock:` gives a chat step or any other step a [fixed answer](/reference/workflow/testing#mock-a-step). A case that reaches a chat with no mock downloads and runs the model.
- `env:` sets a [variable for one case](/reference/workflow/testing#set-environment-variables-for-a-case).

A case that reaches a `python` step needs [uv](/workflow/resources/python#install-uv). `kdeps export ci` adds it to the file when the project has such a step. In a file from kdeps 3.50.0 or older, add its install command before the line with `kdeps test`:

```yaml
# .github/workflows/kdeps.yml (add before "Run the evals")
      - name: Install uv
        run: curl -LsSf https://astral.sh/uv/install.sh | sh
```

On GitLab, the line is `- curl -LsSf https://astral.sh/uv/install.sh | sh`.

## Keep staging apart

Put the values of staging in `.env.staging`, and name the file:

```bash
kdeps run --env-file .env.staging
```

kdeps reads it in place of `.env`. Git ignores `.env.staging` in a project that `kdeps new` made. `kdeps publish --check` finds such a file when git would publish it. (`publish --check` is new after 3.50.0. In 3.50.0 and older, the command is `verify`.)

## Keep several agents in one repository

```text
acme-agents/
├── agents/
│   ├── shop/workflow.yaml
│   └── support/workflow.yaml
└── .github/workflows/kdeps.yml
```

`kdeps validate`, `kdeps test` and `kdeps export ci` take the folder above the projects:

```bash
kdeps validate agents/
kdeps test agents/
kdeps export ci agents/
```

Each project keeps its own `.env`. Agents that call each other belong in an [agency](/agencies/) instead.

## After a merge

Two people who add a step with the same `actionId`, or a merge that leaves conflict markers in a file, break the project. `kdeps validate` names the files and the line.

## See also

- [Evals](/workflow/testing) - test a workflow
- [Secrets](/workflow/secrets) - keep keys in an encrypted vault
- [Editors](/reference/editors) - completion and checks while you type
- [Deploy](/deploy/) - from a tag to a running container
