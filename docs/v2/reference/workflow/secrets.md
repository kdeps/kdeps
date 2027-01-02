# Secrets reference

The vault is a YAML map of `NAME: value`, encrypted with [age](https://age-encryption.org) and a password (scrypt). kdeps decrypts it in memory when a value is needed and never writes the decrypted values to disk.

```d2
direction: right
set: "kdeps secret set NAME" {shape: oval}
project: "secrets.age\nnext to workflow.yaml"
global: "~/.kdeps/secrets.age"
plain: "secrets: map\nin ~/.kdeps/config.yaml"
wf: "secret('NAME')\nin a workflow"
cfg: "secret:NAME reference\nin ~/.kdeps/config.yaml"
set -> project: "folder holds workflow.yaml"
set -> global: "other folders, or --global"
project -> wf: "1st"
plain -> wf: "2nd"
global -> wf: "3rd"
global -> cfg
```

## Vault files

| File | Used by | Commit it? |
|---|---|---|
| `secrets.age` next to `workflow.yaml` or `agency.yaml` | `secret('NAME')` in that workflow | Yes. It is encrypted, and `kdeps build` puts it in the appliance. |
| `~/.kdeps/secrets.age` | `secret('NAME')` when neither the project vault nor `config.yaml` has `NAME`, and `${secret:NAME}` in `~/.kdeps/config.yaml` | No. It holds the secrets of this machine. |

Both files are written with mode `0600`. Use the same password for both: kdeps asks for it one time per run.

## Where `secret('NAME')` looks

The first place that holds `NAME` wins:

1. the environment variable `KDEPS_SECRET_<NAME>`: `KDEPS_SECRET_` and the name in upper case, with each character that is not a letter or a digit as `_` (`secret('shop_key')` reads `KDEPS_SECRET_SHOP_KEY`). An empty value counts as unset.
2. `secrets.age` next to `workflow.yaml` (the project vault)
3. the `secrets:` map in `~/.kdeps/config.yaml` (or the file `KDEPS_CONFIG_PATH` names), plain text, no password
4. `~/.kdeps/secrets.age` (the machine vault)

The same order serves a tool key such as `secret:typesafe_api_key`, and the check `kdeps run` and `kdeps validate` do before anything starts. Other environment variables are not secrets: use `env('NAME')` for those, or point a `config.yaml` secret at one with `${NAME}`.

The environment comes first so that a shipped project gets its secrets the usual way, with no file: a Docker container, a Kubernetes pod, or a binary made by `kdeps build --to binary` on another machine. `kdeps build --to package` writes a `docker-compose.yml` that passes each `KDEPS_SECRET_<NAME>` the workflow reads from the shell or `.env`, and `kdeps build --to k8s` reads each one from the `<name>-env` Secret and prints the `kubectl create secret` line that makes it.

`config.yaml` comes before the machine vault so that a name kept there never asks for the vault password. A vault that is locked is passed over when a later place holds the name.

```yaml
# ~/.kdeps/config.yaml
secrets:
  typesafe_api_key: tsk_live_...
  telegram_token: ${TELEGRAM_TOKEN}     # from the environment
  db_pass: ${secret:db_pass}            # from ~/.kdeps/secrets.age
```

A value that names an environment variable that is not set (or is empty), or that is empty itself, is left out with a warning (`${TELEGRAM_TOKEN} is not set in the environment`). The name then counts as missing, so `kdeps run` stops before it starts and does not pass an empty secret.

Use it on a machine of your own where a password prompt is in the way. `config.yaml` is plain text: kdeps writes it with mode `0600`, `kdeps build` leaves it out, and it should not go in a repository. For a project you share, keep the secret in the project vault.

## Commands

```bash
kdeps secret set github_token          # asks for the value (hidden) and the password
printf '%s' "$TOKEN" | kdeps secret set github_token   # value from stdin, for scripts
kdeps secret list                      # names only, never values
kdeps secret remove github_token
kdeps secret edit                      # decrypt into $EDITOR, encrypt again on exit
kdeps secret sign-in me@outlook.com    # the sign-in of a mailbox (after 3.50.0)
kdeps secret set --global db.pass      # always ~/.kdeps/secrets.age
```

(`remove` is new after 3.50.0. In 3.50.0 and older, it is `rm`.)

A command works on `./secrets.age` when the current folder holds `workflow.yaml` or `agency.yaml`, and on `~/.kdeps/secrets.age` otherwise. A name uses letters, digits, `_`, `.` and `-`. The first `set` or `edit` on a new vault asks for the password two times.

`kdeps secret list` shows the names in the vault, then the names under `secrets:` in `config.yaml`, then the `KDEPS_SECRET_<NAME>` variables that are set, then the order `secret('NAME')` reads the places in. It never shows a value. In a project folder, `kdeps secret list --global` lists `~/.kdeps/secrets.age`.

`kdeps secret sign-in` keeps the sign-in of an [Outlook or Microsoft 365 mailbox](/workflow/outlook-mail) in `email_sign_in`, and the address in `email_address`. kdeps renews `email_sign_in` each week that an agent uses it. That changes the file, also when it is in git.

`kdeps secret edit` writes the decrypted map to a temporary file (mode `0600`), opens it in `$KDEPS_EDITOR`, `$VISUAL`, `$EDITOR`, then `vi`, and removes the file after the edit.

## Password

kdeps reads the vault password from the first source that is set:

| Source | Use it for |
|---|---|
| `KDEPS_VAULT_PASSWORD` | CI, Docker, Kubernetes secrets |
| `KDEPS_VAULT_PASSWORD_FILE` | a mounted file; kdeps reads its first line |
| a prompt | a terminal session |

With no source, a `secret()` call fails with `the vault is locked`. A wrong password fails with `wrong password or not a kdeps vault`.

kdeps checks the names before anything runs. `kdeps run` reads each `secret('NAME')` in `workflow.yaml`, `resources/` and `components/`, looks in `config.yaml` first, opens the vaults only for names still missing (a terminal asks for the password once), and stops when one is locked or nothing holds a name, with the closest name and the `kdeps secret set NAME` that adds it. `kdeps validate` does the same check when the password is set in the environment, and otherwise warns that it did not check the names.

## In a workflow

`secret('NAME')` returns the value. It works in every expression, like `env('NAME')`.

<div v-pre>

```yaml
# resources/issues.yaml
actionId: issues
name: My issues
component:
  name: http_request
  with:
    url: https://api.github.com/user/issues
    headers:
      Authorization: "Bearer {{ secret('github_token') }}"   # project vault, config.yaml secrets:, then ~/.kdeps/secrets.age
```

</div>

An unknown name fails the resource with `secret not found: NAME` and the files it read. kdeps also replaces each value that `secret()` gave with `[redacted]` in its log, in a [recorded session](/deploy/operate#see-the-data-of-each-step) and in the error of an `http_request`. A value of less than 8 characters stays as it is. In 3.48.0 and older, a secret in the `url:` of an `http_request` that fails is in the log: put it in a header.

A secret in a chat prompt goes to the model. Pass secrets to tools and HTTP headers, not to prompts.

## In `~/.kdeps/config.yaml`

A value in `config.yaml` can hold `${NAME}` (an environment variable, empty when unset) and `${secret:NAME}` (a secret in `~/.kdeps/secrets.age`). Other `${...}` text stays as written, and `$NAME` without braces is not expanded.

```yaml
# ~/.kdeps/config.yaml
http_connections:
  github:
    auth:
      type: bearer
      token: "${secret:github_token}"     # from ~/.kdeps/secrets.age
  internal:
    auth:
      type: basic
      username: "${API_USER}"             # from the environment
      password: "${secret:internal_pass}"
```

kdeps expands the values in memory when it reads the file. The file on disk keeps the references. When the vault is locked or the name is missing, the value is empty and kdeps prints a warning with the line number; commands that do not use the value still run.

## In an appliance

`kdeps build` includes `secrets.age`. Give the password at run time:

```bash
docker run -e KDEPS_VAULT_PASSWORD="$VAULT_PASSWORD" myregistry/myagent:latest
```

In Kubernetes, put the password in a `Secret` and map it to `KDEPS_VAULT_PASSWORD`, or mount it as a file and set `KDEPS_VAULT_PASSWORD_FILE`.

## Read the vault without kdeps

The file is a standard age file. The `age` command line tool decrypts it with the same password:

```bash
age -d secrets.age       # prints the YAML map
```
