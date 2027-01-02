---
searchWords: api key api keys token password credentials environment variable env var .env dotenv OPENAI_API_KEY anthropic openai key where stored use my own openai key own key
---

# Secrets and API keys

A secret is an API key, a token or a password. Keep it in the vault, not in a YAML file. The vault is the file `secrets.age`, encrypted with a password. A workflow reads a secret with `secret('NAME')`.

```text
kdeps secret set NAME -> secrets.age (encrypted) -> secret('NAME') in a step
```

## Store a secret and use it

1. In the project folder, store the value. kdeps asks for the value and for the vault password.

   ```bash
   kdeps secret set github_token
   ```

2. Read it in a resource.

   <div v-pre>

   ```yaml
   # resources/issues.yaml
   actionId: issues
   component:
     name: http_request
     with:
       url: "https://api.github.com/repos/kdeps/kdeps/issues"
       headers:
         Authorization: "Bearer {{ secret('github_token') }}"
   ```

   </div>

3. Make a later step require the new step, so that it runs. For example, put `requires: [issues]` under `flow:` of the step that makes the reply, and read the result there with `get('issues').data`. Without this, `kdeps validate` warns that the resource is unreachable.

4. Run the project. In a terminal, kdeps asks for the vault password one time.

If nothing holds the secret, kdeps does not start. The error names each place that it looked in and the command that adds the secret.

`kdeps secret list` shows the names, never the values. `kdeps secret remove NAME` removes one. (`remove` is new after 3.50.0. In 3.50.0 and older, it is `rm`.)

## The key of a hosted model

The key of a model provider, such as OpenAI or Anthropic, is a setting of your computer, not of one project. Keep it in the vault of the computer and point the setting at it:

```bash
kdeps secret set --global anthropic_api_key
kdeps config --set llm.backend=anthropic
kdeps config --set 'llm.anthropic_api_key=${secret:anthropic_api_key}'
kdeps model claude-sonnet-5-5        # in the project folder
```

`~/.kdeps/config.yaml` then holds the name of the secret and not the key. For OpenAI, write `openai` in the place of `anthropic` in each line. [LLM backends](/workflow/resources/llm-backends) lists the providers and their models. On a server, set the variable of the provider, such as `ANTHROPIC_API_KEY`.

## What to commit

| File | Commit it? |
| :--- | :--- |
| `secrets.age` in the project | Yes. It is encrypted, and it ships with the project. |
| `.env` | No. `kdeps new` puts it in `.gitignore`. |
| A key in a YAML file | Never write one there. |

## On a server

A server has no terminal for the password. Give it one of these:

| Set | What it does |
| :--- | :--- |
| `KDEPS_VAULT_PASSWORD` | Opens the vault that ships with the project. |
| `KDEPS_SECRET_GITHUB_TOKEN` | Gives one secret with no vault: `KDEPS_SECRET_` and the name in upper case. |

## Environment variables

A value that is not a secret, such as an address, can be an environment variable. Put it in the file `.env` of the project, or set it in the shell. [`kdeps env`](/reference/cli-dev#kdeps-env) asks for each variable that the project needs and writes `.env` for you (in a release after 3.50.0). A variable in the shell wins over `.env`.

```bash
# .env
SHOP_URL=https://shop.example
```

Read it with `env('NAME')`. A second value is the default when the variable is not set:

```yaml
url: env('SHOP_URL', 'http://localhost:8080')
```

Do not keep an API key in `.env` on a computer that other people use. The vault is the safe place for it.

## Read next

- [Secrets reference](/reference/workflow/secrets) - vault files, commands, password sources, `config.yaml`
- [Connectors](/workflow/resources/connectors) - `github_get`, `slack_post` and others read their token from the vault
- [Docker](/deploy/docker) - give a container its vault password or its secrets
