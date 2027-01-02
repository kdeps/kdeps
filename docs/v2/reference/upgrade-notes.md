---
title: Upgrade notes
description: For each release of kdeps, what changed for a project that already runs, which new warnings you meet, and what you must do.
searchWords: upgrade notes what changed changelog release notes breaking changes new warnings after upgrade migrate migration 3.47 3.46 update kdeps what must I do go back to old version downgrade what changed in the new version changelog
---

# Upgrade notes

This page is for a person who already runs an agent and moves to a newer kdeps. For each release it says what you must do, which new warnings `kdeps validate` gives, and what stays as it was. The newest release is first.

The [release notes](https://github.com/kdeps/kdeps/releases) on GitHub list every change of a release. This page has only the changes that an existing project can meet.

## Each upgrade

1. Upgrade kdeps. See [Update or uninstall kdeps](/start/installation#update-or-remove).
2. Upgrade the parts that kdeps downloaded (tools, components, templates): `kdeps upgrade`.
3. In each project: `kdeps validate`, then `kdeps test`.
4. Read the section of each release between your old version and the new one.

A warning of `kdeps validate` does not stop a project: the command still ends with code `0`, and `kdeps run` still starts. To go back, install the version that you had, for example `kdeps upgrade --self --target-version 3.47.0`.

## After 3.51.0 (in the nightly build, not in a release yet)

**You must do:** nothing.

**Changed:**

- New: [GitHub issues and pull requests](/workflow/github). `kdeps new my-issues --template github-bot` makes an agent that labels and answers each new issue. Its parts are for every project: the listener `github_inbox`, and the steps `github_read` and `github_answer`. `kdeps export action` writes the file with which GitHub runs the agent, with no server.

## After 3.50.0 (in the nightly build, not in a release yet)

We ran 143 projects with 3.50.0 and with the code after it: a new project of each template, the tutorials, the projects of `examples/`, and each published version of 13 packages. `kdeps validate` and `kdeps test` gave the same results, with fewer false warnings. We also started the 79 agents that have an API, and sent them the same requests: the answers were the same, also with the data that 3.50.0 had saved. No project file needs a change for the new version to read it. Agents that 3.50.0 started in the background go on, and `kdeps running`, `logs`, `stop` and `restart` of the new version work with them.

**You must do:** nothing in most projects. Look if one of these is yours. "Changed" has the details of each.

| Your project | What to do |
|---|---|
| Makes programs for several kinds of computers: `kdeps build --to binary` with no `--arch` | Add `--arch all`. With no `--arch`, the command now makes one program, for the kind of computer that it runs on. |
| Has a value in `response:` that is a broken call, such as `get('q)` | Correct the value: the new version does not start the agent. `kdeps validate` shows the line. |
| Has an expression with `let` and the name of a function, such as `let first = rows[0]` | Give the value another name: the new version does not start the agent. `kdeps validate` shows the step. |
| Has a script that reads the table of `kdeps search` | Add `--verbose` to the command. |
| Has a script with `verify`, `functions`, `profile`, `trust`, `token`, `secret rm` or `instrument rm` | Write the new name: see [Names that changed](/reference/cli#names-that-changed). An old name fails and prints the new one. |
| Has a script with the flag `--plan` of `kdeps model` | Write `--dry-run`. |
| Has a script with `--format json` of `kdeps running` or `kdeps history` | Write `--json`. |
| Has a script with `kdeps edit NAME` for a formula | Write `kdeps edit --formula NAME`. |
| Has a listener of Slack, Discord, WhatsApp or email, and a script that runs `kdeps validate` with no tokens | Add `--skip-env`: `kdeps validate` now also names the tokens of a listener. |
| Has an image from `kdeps build --to iso` with `--format raw` or `qcow2` | Build it again: the older images do not start. |

The new commands and flags of this part need a kdeps release after 3.50.0.

**Changed:**

- New: [Google Sheets](/workflow/google-sheets). `google_sheet_read` and `google_sheet_write` read, add and change rows, and the listener `google_sheet_rows` starts a run for each new row, such as an answer of a Google Form. `load_document` takes the link of a public Google Doc, Slides file or sheet.
- New: [an agent that answers emails](/workflow/answer-emails). `kdeps new my-mail --template email-bot` writes a draft for each new email. Its parts are for every project: the listener `email_inbox`, the inputs `answer`, `draft`, `reply_all` and `keep_copy` of `email_send`, and `email_update`, which moves an email to a folder or marks it.
- New: [Outlook and Microsoft 365 mailboxes](/workflow/outlook-mail). `kdeps secret sign-in me@outlook.com` signs in with your browser, and the email tools and `email_inbox` use that in place of a password.
- `kdeps validate` gives an error for a `let` whose name is the name of a function, such as `let first = rows[0]; ...`. Before, it said that the project was good, and each request that came to this expression failed. `kdeps run` stops at this error too.
- `kdeps new NAME --force` no longer deletes the old folder. It gives it the name `NAME.bak`, then `NAME.bak2`. Delete the copies that you do not need.
- `kdeps doctor .`, `kdeps add` and the start of `kdeps run` say that [uv](/workflow/resources/python#install-uv) is missing when a step needs it. `kdeps doctor .` then ends with code `1`.
- The health check of a Docker image asks the port in `KDEPS_BIND_PORT`. Before, it asked the port of `workflow.yaml`, so a container with another port was never `healthy`. Build the image again.
- A component takes up to 32 MB of text in one call. Before, `embedding` stopped with `body too large` when a folder of documents had more than 1 MB of text.
- An email that `email_send` sends with `in_reply_to` now has the header `Auto-Submitted: auto-replied`, so that no vacation message and no other agent answers it.
- `kdeps run --tick` of a poll with `email_read` and `mark_read: true` reads one email. Before, it marked all unread emails that it found as read, and ran one of them.
- New keys for a listener: `when` chooses the events that start a run, `with` changes a ready-made listener, and `poll.tries` runs an item again after a failed run. `poll.start` is now a template, so a value with two braces in it is no longer plain text.
- New: [`kdeps rename shop store`](/workflow/rename-agent) gives an agent another name, and takes its conversations, saved values and usage along. `kdeps rename --from shop` gets them back after you changed the name by hand, and `kdeps run` says when that is so. After you moved the folder of an agent, `kdeps run` brings its feedback, versions and listener positions by itself.
- The error of a step whose program is missing (Python 3, tesseract, pandoc and others) ends with the address of the page with the install commands.
- On Windows, `bash_exec` uses the bash of Git when `PATH` has no other bash than the one of Windows, which starts Linux (WSL). To keep a Linux bash, run `wsl` in the command.
- New: [`kdeps copy shop shop-nl`](/workflow/copy-agent) makes a second agent from one that you have, with its own name, port and data. `kdeps copy STEP NEW` copies a step, and `--from ../shop` takes one from another project with what it needs.
- `kdeps run` warns when another agent with the same `metadata.name` runs from a different folder, because the two share conversations, saved values and usage. `kdeps run --dev` also looks in the folders next to the project.
- New: [`kdeps measure "Hello!"`](/workflow/how-many-people) finds out how many people can ask your agent at the same time, and how long they wait.
- The agent of `kdeps new` remembers the conversation of each browser for 30 days, in `~/.kdeps/sessions`. A project that you have does not change: see [Let it remember the conversation](/workflow/customize#remember). `kdeps model llama3.2` no longer warns about tools when the loop has `tools: none`.
- New: [`kdeps chats`](/workflow/conversations) shows what people asked your agent, and what it answered. It reads the conversations that kdeps already keeps for a chat with `loop.session`.
- `kdeps test` no longer adds the conversations of its tests to those of real people, and a test no longer goes on with one of them.
- New: [`kdeps ask "Hello!"`](/workflow/ask-your-agent) asks an agent that runs, with no `curl`, no token and no JSON.
- New: [`kdeps new my-chat --template chatgpt-clone`](/registry/ready-made#change-an-example) makes a project of a ready-made agent.
- New: [`kdeps add widget`](/workflow/chat-button) makes a chat button for a website that you already have.
- `kdeps restart` checks the project first. With a mistake in it, the agent that runs goes on as it was. `--all` starts each agent in the background again.
- `kdeps run --background` makes the API token on a computer that has none.
- [`kdeps model-server router --watch`](/reference/llm-server/#router-without-kubernetes) takes a stopped model server out of the list of the router. The router also reads the load of llama.cpp servers.
- [`kdeps env`](/reference/cli-dev#kdeps-env) in a terminal asks for each variable that a project needs, says what it is and where to get it, gives the values to pick from, and saves the answers in `.env`. `kdeps run` asks the same when a component or a listener lacks its token. In a script, `kdeps env` prints the `export` lines as before, now with what each one is as a comment.
- `kdeps env --example` writes what each variable is above its name, and `kdeps env` shows the comments of your `.env.example`.
- `kdeps validate`, `kdeps doctor`, `kdeps env` and the files of `kdeps export` know the tokens that a listener needs. Before, they named only those of the steps.
- `kdeps search` prints two groups, the agents and the steps for a project, and only counts the parts of kdeps itself. A script that reads the table with the type and the version needs `--verbose`.
- `kdeps edit` opens `workflow.yaml`, and `kdeps edit STEP` opens a step. It no longer opens a formula by its name alone: use `kdeps edit --formula NAME` (after 3.50.0).
- Six commands that did the work of another one, or had an unclear name, are now a part of it or have a new name: `kdeps publish --check`, `kdeps explain functions`, `kdeps install --profile`, `kdeps store trust`, `kdeps allow` and `remove` in place of `rm`. `kdeps explain formatMoney` shows a function too. See [Names that changed](/reference/cli#names-that-changed).
- `kdeps build --to binary` makes one program, for your kind of computer, and downloads nothing for it. `--arch all` makes one of each, as before.
- A program of `kdeps build --to binary` no longer names kdeps commands, which the person who runs it does not have. `./my-agent --token` prints the API token that `--dev` made.
- `kdeps build` prints one line for each step of the Docker build, and the last lines when it fails. `--verbose` shows each line, as before. It says at once when Docker does not run.
- `kdeps publish` also looks for the mistakes that `kdeps validate` finds, and stops with them.
- New: `kdeps info my-agent-1.0.0.kdeps` says what a package file is and which values it needs, before you run it.
- `kdeps add NAME` takes a component that you got with `kdeps install NAME`, and copies it into the project.
- `kdeps allow` refuses a mistyped name.
- One flag for one thing: each command that can print JSON has `--json`. `kdeps validate`, `map`, `usage`, `chats` and `feedback` keep `--format json` too. `kdeps running` and `kdeps history` have only `--json`. `kdeps model NAME --dry-run` shows the change and writes nothing, as in the other commands that change something: it was `--plan`. An old flag fails and names the new one.
- The help writes each argument in one way: `[PROJECT]` is a folder, its `workflow.yaml`, a package or the name of an installed agent. `kdeps commands` has the commands to check a project, and those to see how an agent answers, in groups of their own.
- The description of a component says what you can do with it, in `kdeps search`, `kdeps info` and the Tab key. In a chat with tools, the model reads the new text too. `kdeps upgrade` gets the new text.
- `kdeps explain NAME`, `kdeps info NAME` and `kdeps add NAME` show the inputs that most steps use for a component with more than 7 inputs, such as 6 of the 16 of `http_request`, and only name the others. `--verbose` shows all. The inputs did not change, and `kdeps explain NAME --json` still has all of them. The descriptions of the inputs of 13 components are in plain words.
- New: [`kdeps validate --fix`](/reference/cli-dev#let-kdeps-correct-a-mistake) also corrects a name with a typing mistake, and adds a step that another step reads to its `requires:`. Before, it only changed the format of an older kdeps. A script that runs it can now change more lines: look at them with `git diff`, or use `--dry-run`.
- The list of the steps in `kdeps run --plan` and `kdeps validate` says `reads` only for a step whose result is read. Before, it said so for each step in `requires:`. Such a step is now in `runs after`, and a step that nobody reads has `no step reads its result`, as in `kdeps map`.
- `kdeps explain` and `kdeps info` with the name of a step of the project show that step, also when a key or a component has the same name or word.
- `kdeps add` also says how the prompt of the model reads the new step.
- `kdeps add` with a wrong name answers sooner: it downloads the list of components one time, and not again in the next 10 minutes.
- An everyday word finds the steps for the task: `kdeps search weather`, `kdeps add spreadsheet`. `kdeps install`, `info`, `new --template` and `model` with a wrong name show what fits. A typing error in `kdeps search` finds the nearest word.
- `kdeps validate` now gives an error for a response value that is a broken call, such as `get('q)` or a call with curly quotes. Before, it said that the project was good, and each request that came to this value failed. `kdeps run` stops at this error too, as it does at each error of `kdeps validate`, so the other routes of the agent do not start until you correct the value.
- `kdeps undo` goes back also when a step read a text, such as `notes.txt`, before the change. Before, it could say `Nothing is different from version 5`. `kdeps undo --dry-run` no longer keeps a version.
- When an agent stops, its output says why in new words. A script that looks for `Received signal` in the log needs a change.
- To use `kdeps ask` with an agent that 3.50.0 started, restart the agent first: `kdeps restart NAME`.
- A `#` that stands alone ends a kdeps command, so you can paste a command with a comment after it on a Mac too.
- `kdeps test`, `validate`, `doctor` and `env` take the name of an installed agent, as `kdeps run` does. A file or a folder of that name comes first.
- `kdeps validate` has no false warning any more for `validations.routes` with the path of a listener, such as `/listen/tick`.
- `kdeps build --to iso --format raw` and `--format qcow2` make images that start, in a virtual machine, on the disk of a computer and (raw) from a USB drive. Before, the raw image stopped at `Loading /k`, and the qcow2 file was not a qcow2 file. Both start with EFI firmware and with BIOS. The names `raw-bios` and `raw-efi` still work, and give the same image as `raw`.
- `kdeps build --to iso` takes an agency. Before, it stopped with `failed to add workflow.yaml`.
- `kdeps build --to iso --arch` for another processor than the one of your computer stops at once and says what to do. Before, it stopped after the Docker build with `could not pull image`.
- A binary or an image that you build from a folder on a new computer has every part of kdeps that it needs, so it starts with no network. Before, it stopped and said that the kdeps assets are not installed.
- `kdeps model-server export iso --format raw` makes a raw disk image.

## 3.50.0

We ran 128 projects with 3.49.0 and with the code of 3.50.0: a new project of each template, the tutorials, the projects of `examples/`, and each published version of 13 packages. `kdeps validate` and `kdeps test` gave the same results. We also started the 49 agents that have an API, and sent them the same requests: the answers were the same, also with the data that 3.49.0 had saved. No project file needs a change for the new version to read it.

**You must do:** nothing in most projects. Look if one of these is yours. "Changed" has the details of each.

| Your project | What to do |
|---|---|
| Has a Docker image on Ubuntu, and a volume on `/app/.kdeps` | Mount the volume on `/home/kdeps/.kdeps`. |
| Has a chat step with `backend: ollama`, a Docker image, and an Ollama that runs outside the image | Set `installOllama: false` in `deploy.runtime`, and give the container `OLLAMA_HOST` with the address. |
| Runs in Docker, and has two databases in folders with the same last name, such as `data/` and `/data/` | Copy the second database to its new volume. |

**If you stay on 3.49.0,** `kdeps upgrade` brings some of these changes too. It downloads the newest Docker templates. Run it, then build the image again:

- An image with Ollama builds and starts Ollama.
- An Ubuntu image with `osPackages` builds.
- The home folder of an Ubuntu image is `/home/kdeps`, and an agent can write in a volume on `/home/kdeps/.kdeps`.

The other changes need 3.50.0.

**Changed:**

- New: kdeps can [send you a message when an agent fails](/deploy/alerts), in Slack, Teams, Telegram, Discord or by email. Set `KDEPS_ALERT_TO` in `.env`.
- kdeps keeps the last 100 versions of the files of a project in `~/.kdeps/projects`, so that [`kdeps undo`](/workflow/undo) can take a change back. It makes one when `kdeps run --dev` loads a change, and when `kdeps new`, `add`, `rename`, `remove`, `model`, `validate --fix` or `test` runs. The versions have no `.env` and no data files. Set `KDEPS_KEEP_VERSIONS=false` to keep none.
- `kdeps doctor` no longer warns when one of your own agents has port 16395: it names the agent. Another program on that port still gives the warning.
- `kdeps build` can put Ollama in a CPU image again, and the image starts Ollama and downloads the models of its chat steps before it takes requests. Before, the build stopped with `mv: can't rename`, an image that did build gave `MODEL_NOT_FOUND` for the first question, and with `backend: ollama` only in `~/.kdeps/config.yaml` the container used a llamafile. See [Ollama Docker images](/reference/deploy/docker#ollama-docker-images-opt-in).
- `kdeps run` starts Ollama before it downloads an Ollama model. Before, the first question failed when Ollama did not run yet.
- For a CPU image with Ollama, `kdeps build` now takes the newest version that `alpine/ollama` has. Before, the build failed in the days after an Ollama release, when that image did not have it yet.
- `kdeps build` no longer prints `-p 127.0.0.1:11434:11434`: Ollama listens only inside the container, so that port gave no answer.
- A chat step with `backend: ollama` now puts Ollama in the image, so the image is larger. `KDEPS_DEFAULT_BACKEND: ollama` in `deploy.runtime.env` does that too. Before, you had to set `installOllama: true`. If your Ollama runs somewhere else, set `installOllama: false`, and give the container its address in `OLLAMA_HOST`. See [Docker](/reference/deploy/docker).
- `kdeps validate` now reads `KDEPS_DEFAULT_BACKEND` from `deploy.runtime.env` when your shell does not set it. Before, it refused a model name of Ollama in such a project, though `kdeps run` started it.
- `required:` accepts a field that has an uploaded file. Before, it refused such a request with "field is required". With `type: file` in a rule, kdeps also checks the kind and the number of the files. See [Uploaded files](/reference/workflow/validation#uploaded-files).
- For a route that takes a file, the command that `kdeps run` prints and the file of `kdeps export openapi` send a form (`multipart/form-data`). Before, they sent JSON, which cannot hold a file.
- The file of `kdeps export openapi` has the `description:` of each route. Before, it left that text out. Read your descriptions before you give the file to other people.
- With no `exposeHeaders` in `cors:`, a browser can also read the header `Kdeps-Feedback`. kdeps sends it only when `deploy.apiServer.feedback` is `true`.
- A Docker image now has the Python version of `deploy.runtime`, and its steps use the packages that the build installed. Before, the container downloaded Python and the packages again at the first call, so it did not work with no network. Build the image again.
- In `pythonPackages` and `osPackages`, a limit such as `pandas>=2.0` now has an effect in the image. Before, the build installed the newest version.
- An image on Ubuntu with `osPackages` that add a system user, such as `ffmpeg` or `chromium`, now builds. Before, it stopped with `GID '999' already exists`.
- In an Ubuntu image, the home folder is now `/home/kdeps`, as on Alpine. Before, it was `/app`. If you mount a volume on `/app/.kdeps` of an Ubuntu image, mount it on `/home/kdeps/.kdeps`.
- The `docker-compose.yml` of `kdeps build --to package` has a volume for what the agent saves. An agent can also write in a volume on the folder of `session.path` and of `cacheDir`. Before, it stopped with `permission denied`. To get the new file, delete a `docker-compose.yml` that you edited, then run the command again. See [Keep the data](/deploy/docker#keep-the-data).
- When two databases are in folders with the same last name, such as `data/` and `/data/`, each folder now has a volume of its own. Before, one volume held both. The folder in the project keeps the volume `NAME-data`. The other one gets `NAME-data-2`, which is empty at first: copy its database from the old volume.
- An image with Ollama now also has the model files of the chat steps that do not use Ollama. Before, the container downloaded them at the first question.
- The `docker run` line and the `docker-compose.yml` open port 80 for `letsEncrypt`, and the port of a web server that has its own.
- `requirementsFile` is now relative to `workflow.yaml`, also when you start kdeps in another folder. kdeps installs the packages again one time, and again after each change of the file.

**Good to know:**

- `kdeps add page` makes a web page with a form for each route of your agent. See [Make a web page for your agent](/workflow/web-page).
- With `feedback: true`, people can say that an answer is wrong, and `kdeps feedback` shows it. Without it, nothing changes in an answer. See [Hear when an answer is wrong](/workflow/feedback).
- The editor adds a missing step or input with a [quick fix](/reference/editors#quick-fix). To get it, run `kdeps lsp --vscode` again.
- [`kdeps model-server router`](/llm-server/#more-than-one-model-server) puts one address in front of more than one model server.
- `kdeps run --background` starts an agent and gives your terminal back. `kdeps running` lists the agents that run on your computer, `kdeps logs` shows the output of one, and `kdeps stop` and `kdeps restart` take its name. See [Run agents in the background](/workflow/background).
- `kdeps publish` with a price puts your package on sale at once: you open no pull request. See [Selling a package](/reference/registry/cli#selling-a-package).
- `kdeps run --share` prints a link and a QR code that open your agent on a phone, or for a colleague. Each person gets a token that ends when kdeps stops. See [Show your agent to other people](/workflow/share).
- `kdeps --version` and `kdeps --help` no longer ask about usage reports. `kdeps new` and `kdeps run` ask it, one time.

## 3.49.0

We ran 126 projects with 3.48.0 and with the code of 3.49.0: a new project of each template, the tutorials, the projects of `examples/`, and each published version of 13 packages. `kdeps validate` and `kdeps test` gave the same results. No project file needs a change for the new version to read it.

**You must do:** nothing in most projects. Look if one of these is yours. "Changed" has the details of each.

| Your project | What to do |
|---|---|
| Has `mcp:` or `a2a:`, and a program that calls `/mcp` or `/a2a` with no token | Give the program a [token](/deploy/online#_6-give-each-person-a-token). |
| Has a `webhook:`, and `KDEPS_BIND_HOST` is `127.0.0.1` | Write `addr: "0.0.0.0:16396"` if a service must reach the webhook directly. |
| Runs in a container, and `hostIp` is `127.0.0.1` | Set `hostIp: "0.0.0.0"` if other computers must reach the container directly. |
| Was deployed with `docker stack deploy` from the `docker-compose.yml` of `kdeps build --to package` | Run both commands again, so that the agent gets your API token. |
| Has `cors:` with names of origins, and a page with another address sends changes | Add the address of the page to `allowOrigins`. |
| Has a path that starts with `~/` | Move the files from the folder with the name `~` in the working directory to your home folder. |
| Uses `vector_store` with an `embedModel` that is not the default model of its backend | Fill a new collection. |
| Reads `success` of a SQL Server change with `OUTPUT` | Read `rowsAffected`. |
| Has a test that expects an empty value from `before:` of a step that it mocks | Write the real value in the test. |

**Changed:**

- **Security:** `/mcp` and `/a2a` always need the API token. In 3.48.0 and older, they asked for no token when the agent also had a web page on `/` with the same port, and everyone who could reach the port could run each `POST` route. If such an agent is online, update it. Until then, give `webServer` a `portNum` of its own, or remove `mcp:` and `a2a:`. See [Public routes](/reference/security#public-routes).
- **Security:** a webhook whose `addr` names no host, such as the default `:16396`, listens on the address of `KDEPS_BIND_HOST` when that is set. Before, `KDEPS_BIND_HOST=127.0.0.1` closed the port of the server, but the port of the webhook stayed open to other computers. If a service calls the webhook directly and not through a proxy, write `addr: "0.0.0.0:16396"`.
- **Security:** on a redirect to another host, `http_request` and the connectors no longer send your own headers, such as `X-Api-Key`, or the key of an `api_key` connection. Before, only `Authorization` and `Cookie` stayed behind.
- **Security:** the log, a recorded session and the error of an `http_request` show `[redacted]` in place of a value that `secret()` gave. Before, a secret in the `url:` of a failed `http_request` was in the log and in the error of the step.
- `kdeps build` and `kdeps build --to k8s` warn when a value in `runtime.env` is an address with a password, such as `DATABASE_URL`. It is plain text in the image and in the manifests. Nothing else changes.
- A path of a step or a tool that starts with `~/` is now in your home folder: `path: ~/Sorted/a.pdf`. Before, kdeps made a folder with the name `~` in the working directory and put the file there. If a project has such a folder, move its files. Write `rm -r './~'` with the quotes and the `./`, because `~` alone is your home folder.
- `kdeps validate` warns about a `harness.output.schema` that has the fields of the answer at its top, without `type: object` and `properties:`. Such a schema checks nothing. Put the fields below `properties:`.
- `kdeps validate` warns about a key that is written in the `headers:` or the `query:` of an `http_request` step. Put the key in `.env` and read it with `env('NAME')`. The step works as before.
- `kdeps validate` warns when a step requires another step and reads a name that is almost the same: `get('ordr') names no step; did you mean get('order')?` The read gave an empty value. Correct the name. If it is a field of the request, name it in `validations:` (`required:` or `rules:`).
- The `vector_store` component works with more databases. It makes a Qdrant collection, a Chroma collection, or an OpenSearch or Elasticsearch index that is not there, works with a Chroma server from 1.0, with pgvector, MariaDB and Dolt, and takes a local Ollama model with no key. It also sends the `embedModel` of the step. Before, each backend got its default model (for `openai`, `text-embedding-ada-002`), so a collection that an older kdeps filled holds the vectors of that model. If your `embedModel` has a different name, fill a new collection. See [What was run](/reference/resources/vector-store#what-was-run).
- PyBot, the built-in model of a new project, needs no Python on the computer. When no Python 3 on `PATH` starts, kdeps downloads one for PyBot only (about 25 MB). With a Python 3 on `PATH`, nothing changes. Steps that run Python still use the Python of the computer.
- The first start of the built-in PyBot model may take up to 4 minutes. Before, kdeps gave up after 1 minute and said "pybot did not start", which occurred on an Intel Mac.
- A nightly build downloads the parts (schemas, components, tools) of the release in its name and the newer ones, so the features of the next release work in it. Before, `3.48.0-nightly...` counted as older than 3.48.0 and got older parts, so a project with a newer key stopped with an error such as `Additional property choices is not allowed`. After the upgrade, run `kdeps upgrade` once.
- An image with `versions.kdeps: latest` gets the newest stable release. Before, it got a nightly build on most days. The install scripts, Homebrew and Scoop changed in the same way: see [Nightly builds](/reference/start/installation#nightly-builds).
- On Windows, `kdeps upgrade --self` works more than once while an agent or its model server runs. Before, the second update failed with `rename kdeps.exe .kdeps.exe.old: Access is denied` and kept the version that you had. The running agent keeps its version until you start it again.
- kdeps reads a `.env` file that Windows PowerShell wrote: UTF-16 text from `echo "KEY=value" > .env`, and UTF-8 text with a byte order mark. Before, the first gave the warning `could not read .env`, and the second lost its first variable with no message.
- On Windows, an agent that Task Scheduler starts with `kdeps.exe` as the program, with no window, now serves requests. Before, it ran but never answered. See [Keep an agent running](/deploy/keep-running#windows-task-scheduler).
- If a project has a `cors:` block that names origins, kdeps refuses a `POST`, `PUT`, `PATCH` or `DELETE` of a web page from another origin with `403`. Before, the browser hid the answer, but the steps ran. A page that kdeps serves itself, and a program that is no browser, work as before. If a page of yours gets the `403`, add its address to `allowOrigins`. See [A route with no token](/workflow/cors#public-routes).
- When `KDEPS_BIND_PORT` names a port that is in use, or that only an administrator may open, the error of `kdeps run` says so and gives the fix. Before, it was the text of the system, such as `bind: address already in use`.
- With [scale to zero](/reference/workflow/configuration#scale) on one machine, `kdeps run` sends requests to a worker only after the worker says that it holds its port. Before, another program that took the port first could get a request in its place, and the caller got the answer of that program, such as `404 page not found`.
- When the address of a model gives a web page and not a model file, kdeps says so, gives the fix and saves nothing. Before, it saved the page as the model, and the error was `server process exited (code 127)`.
- New: `kdeps model --stop` stops the local model servers that no running agent uses. Run it before you uninstall kdeps on Windows. See [Uninstall kdeps](/reference/start/installation#remove-kdeps).
- `kdeps build` puts no model file into the image when the chat step has another `backend`, or when `runtime.env` has the address of [a model server](/reference/llm-server/#kubernetes). Before, the image of such an agent was about 1 GB larger, with a model that it never used.
- The files of `kdeps build --to k8s` and `--to package` also take the API key of a model server of your own, when you give one. Before, kdeps left it out, and a server with a key answered 401.
- `kdeps test` runs the expressions in `before:` of a step that a case mocks or fails. Before, a value that they set was empty in `assert.steps.ID.with` and in the later steps. A case that expected the empty value must change.
- `kdeps test` also runs the expressions in `after:` of a step that a case mocks. Before, a value that they set from the output was empty in the later steps. Such an expression now reads the mock, so the mock must have the fields that it reads.
- `kdeps test` prints the result of each case as soon as the case ends. Before, it printed all results after the last case. The lines are the same.
- `kdeps run --dev` keeps the last 20 requests of the project, for 7 days, so that [`kdeps replay`](/workflow/debug#run-the-request-again) can run one again. Set `KDEPS_KEEP_REQUESTS=false` to keep none. `kdeps run` without `--dev` keeps none, as before.
- A chat with `loop:` whose model gives no answer fails the step, so its `onError` applies. Before, the answer was the text "The model ended the turn without answering or calling a tool".
- An `apiResponse` with `file:` and `response:` gives the response when the expression in `file:` gives nothing. Before, the caller got a 404.
- On SQL Server, a change with `OUTPUT INSERTED.id` or `OUTPUT DELETED.id` gives the rows in `data`, as `RETURNING` does on PostgreSQL. Before, it gave `{rowsAffected, lastInsertID, success}` without the rows. A step that reads `success` of such a statement must read `rowsAffected`.
- If `hostIp` is `127.0.0.1`, the `docker run` line of `kdeps build` and the `docker-compose.yml` of `kdeps build --to package` open the port for that computer only (`-p 127.0.0.1:16395:16395`). Before, they opened it to every computer that can reach the server, also for routes with `public: true`, which need no token. If other computers must reach the container directly, set `hostIp: "0.0.0.0"`. The port of Ollama (11434), which has no token, is also for that computer only.
- `kdeps validate` warns about a `role:` of a chat message that no model knows, such as `role: You are a cook`. The model never got that text as its instructions. The warning shows the `scenario:` to write.
- The `meta` of an answer names the model and the backend that gave it, when the chat has `model: router`. Before, it said `"model":"router"`. A program that looks for that word must change.
- If you deployed the `docker-compose.yml` of `kdeps build --to package` with `docker stack deploy`, run both again. Before, the API token of such an agent was the text `hex 32 makes one)` and not your token. `docker compose up` always used your token. See [Docker Swarm](/reference/deploy/docker-reference#docker-swarm).
- `kdeps build` and `kdeps build --to k8s` print the routes that need no token.
- `kdeps run` warns when the API token is an example from this documentation, such as `dev-token`. The agent still starts.

**Good to know:**

- `kdeps explain` finds each component of kdeps, also one that is not on your computer yet. Before, after the first `kdeps add` in a project it knew only the components that you had used, and `kdeps explain telegram_post` said `no key matches`.
- kdeps says when there is a newer release: at the end of `kdeps upgrade` and `kdeps upgrade --check`, after `kdeps install` in a terminal, and as the check `Version` of `kdeps doctor`. `kdeps upgrade` also lists the installed agents that have a newer version. Before, only `kdeps upgrade --self` said it.
- `kdeps upgrade --self` also works when GitHub refuses more requests from your network (`API rate limit exceeded`), which occurs in an office or a cloud.
- The error for an unknown key ends with `if it is in the documentation of kdeps, run: kdeps upgrade`. After an update of kdeps, the schemas on the computer can still be the older ones.
- An app behind `webServer` (`serverType: app`) can use a WebSocket. In 3.48.0 such an app, Streamlit for example, did not load, and the log said `failed to upgrade client connection to WebSocket`.
- `kdeps build --to binary --kdeps-version X` also uses version X for the platform of your own computer. Before, that binary got the kdeps that made it, with no message.
- kdeps installs the newest version of a component, tool or template that it can load together with what that version requires. Before, it took the newest version by its own kdeps number, and the install failed with `needs schemas/v1 >=..., which is not published for this kdeps` when that version required schemas of a newer kdeps.
- A component that kdeps downloads on first use is checked against the schemas that came with it. Before, the first run after an upgrade of kdeps could stop with `component validation failed`. If a component of kdeps still fails this check, the error now ends with `To get the parts of this kdeps, run: kdeps upgrade`.
- A value that a component needs, such as the key of `exa_search`, is one line in the block `Missing runtime configuration` of `kdeps validate` and `kdeps run --plan`. Before, it was one long sentence for the component. A script that reads this text must look for the name of the variable.
- More errors name the cause and the fix on a line below them: a full disk, too little memory, a folder that your account may not use, a mistake in the YAML. The first part of the error is mostly the same. A script that compares the whole text must look for a part of it.
- The plan of `kdeps run --plan` names the steps that a model can call in a line `A model can call as a tool:`. Before, they were in the line `Not in this order`, as steps that do not run, and so were the steps of the components of the project. A step with `agent:` shows the name of the agent, such as `calls the agent helper`, where it was `calls another agent`.
- The words `steps` and `status` after `kdeps` name the new command `kdeps map`, which shows the steps and who reads each one.
- `kdeps publish` also works with no address, in the folder of the project. `kdeps publish OWNER/REPO@TAG` works as before. At its end, `kdeps publish --check` lists only the steps that the project still needs before you can publish it.
- `harness.output.collect` handles the messages of one conversation one after the other, so two "yes" messages at the same moment are complete one time. Only "no" after `confirm` gives the question of `change`, with no model. Before, two bookings were possible, and "no" could give the same question again.
- A second `kdeps run` of a project with listeners says that another kdeps runs this project. Before, the error was `idempotency: open ...: timeout`.
- An approval token lives 15 minutes, and its time starts again when you approve it. Before, it ended 5 minutes after the agent asked, so a slow local model could be too late for its own call.
- A chat with `memory: true` that only saves a fact answers `Saved to memory: KEY: VALUE`. Before, the answer could be empty.
- A short answer of a chat with `loop:` does not end with the line `OK: everything is done`. A turn with 8 tool rounds or more keeps it.
- `kdeps test` prints the whole full access warning one time in a day for a project, and one short line after that.
- When kdeps cannot read `~/.kdeps/config.yaml` (wrong permissions, for example), adding a connection now stops with the reason. Before, it replaced the file with only the new connection.
- An `ftps://` address with port 990 works with servers such as vsftpd. Before, each file stopped with `Data connections must be encrypted`.
- A MySQL statement that takes longer than `timeout` ends with an error that says so. Before, the error was `invalid connection`.
- A `sql` step with `params` works on SQL Server. Before, the server refused the statement, because kdeps sent a `?` where SQL Server needs `@p1`.
- A WebDAV folder works when its address has no `/` at the end, also on a server such as Apache that answers with a redirect.
- `cite: from:` evaluates the expressions in a list of `{text, source}` records. Before, the text went to the check as it was written, with its braces.
- `kdeps add`, `kdeps rename` and `kdeps remove` also keep a `flow:` on one line correct, such as `flow: {requires: [first]}`.
- A step of `http` with `saveTo` that cannot put the file in its place leaves no `.part` file behind.
- When the connection to an FTP or SFTP server is lost during an upload, the file that was there stays as it was. Before, kdeps could write half a file over it.
- `kdeps restore` puts back all files of a backup or none. Before, one file that had no place could stop a restore half way.
- A calendar event with a time zone that has no name keeps its hour. Before, other calendar programs could show a different hour.
- Outlook messages in an old character set show the letters that were written, such as `ü`.
- A search for words with signs, such as `start(`, gives the correct place in a file that has letters such as `İ`.
- On a Mac with an Apple chip and no Command Line Tools, a llamafile model now starts, and macOS does not ask you to install the tools. The model runs on the processor only until you install them with `xcode-select --install`. Before, the chat failed with an error that named that command.
- `filePaths('docs')` also finds the files of the project when you start kdeps in another folder, as with `kdeps run ../my-agent`. Before, it stopped with `filePaths: there is no folder docs in .`. The folder where kdeps runs still comes first.
- Two kdeps that start at the same time and need the same new component both get it. Before, one of them could stop with `component "exec" not found`, and the next run worked.
- A model name of `backend: gguf` keeps working when its model is no longer one of the most downloaded. The list of models lost `glm4.7:23b` in this way on 2027-01-01, also for kdeps 3.48.0, and `glm4.7` became a model of 218B. If you see `gguf model "glm4.7:23b" not found`, run `kdeps upgrade models`.
- A model download that breaks continues from where it stopped, also in the next run and with no aria2. The part is in the models folder, with the end `.part`. See [Downloads that stop](/reference/cli-machine#kdeps-llamafile).
- `harness.output.cite` cuts a text into sentences at better places: after a short word such as "The rent goes up.", and before a rule with a number such as 4.2. A test that compares the sentences of a real answer can need the new text.
- The tool `edit_file` of an agent loop shows the line before and after the change. When the line number is wrong by 3 lines or less, and only one line there has the words, it changes that line. Before, the call failed.
- When a [subagent](/reference/agent-loop/subagent) that may change files changed none, the agent loop asks the model one more time. If the task is still open, a line that starts with `[kdeps: a subagent changed no file` is under the answer. Before, the answer could say that the work was done. Also, a reply of a model that is only a tool call written as text, such as `read_file(file_path="calc.py")`, now runs that tool. Before, that text was the answer.
- With `subagents.tools: all`, a subagent has `read_file` when the chat has it, also when its call names only other tools. Before, a subagent with only `edit_file` could not read the file that it had to change.
- Two users of one Linux computer can both run kdeps. Each has an own folder for uploads, media and Python environments: the second user gets for example `/tmp/kdeps-uploads-1001`. Before, the uploads of the second user failed.
- The tools of the agent that convert JSON, YAML, TOML, CSV, XML and SQL lose no data: nested XML, TOML tables, large numbers, comments and key order of YAML, and the order of CSV columns stay. Input that is not correct is an error. Before, some conversions dropped it with no message.
- `formatMoney`, `formatPercent` and the other number functions stop with an error when the number comes from a division by zero. Before, the text was `€NaN`.
- The agent takes the correct context size for a version of a known model that is not in its list, such as a new `gpt-4-turbo`. Before, it could take the smaller size of `gpt-4`, and then it shortened the conversation too early.

## 3.48.0

We built projects with kdeps 3.47.0, and ran them again with 3.48.0: a new project of each template, the 5 tutorials, the projects of `examples/`, 4 installed packages, and the first versions of 6 packages, which read steps with `get()`. These are 78 projects and agents. Each one validated as before, and each `kdeps test` gave the same result. No project file needs a change. The old package versions have fewer warnings, and a request that set the result of a skipped step on 3.47.0 does not set it on 3.48.0.

**You must do:**

- **Run `kdeps upgrade` after you upgrade kdeps.** It is step 2 of [Each upgrade](#each-upgrade). kdeps 3.48.0 with the parts that 3.47.0 downloaded stops one time when a project uses a component for the first time: `component validation failed: interface: Additional property outputFields is not allowed`, with the name of the component before it. `kdeps upgrade` gets the new parts, and the error goes. A second run of the same command also passes, because the first run downloaded the new schemas. kdeps 3.49.0 and newer do not show this error.
- **Run `kdeps validate` in each project.** A read of a field that a step does not have is now an error, so a check in CI can fail. The read was always empty: correct the name of the field. See "New errors and warnings".
- Nothing more, unless your project reads a request field that has the name of one of its steps. See the first line of "Changed".

**If you stay on 3.47.0:** from 2027-01-01 01:00 UTC to 05:50 UTC, kdeps 3.47.0 could not download a component that changed for 3.48.0, such as `email_send` or `later_add`, when the computer did not have it yet. The error was `component "email_send" not found` or `component "later_add" could not be downloaded: needs schemas/v1 >=2.59.0, which is not published for this kdeps`. This is corrected in the published list, with no change on your computer: kdeps 3.47.0 and older now get the last version of each component that works for them. If you saw the error, run the command again.

**Changed:**

- `get('NAME')` no longer reads the request when `NAME` is the `actionId` of a step of the project. Before, when the step had no output (it was skipped, or it was of another route), `get('NAME')` gave a query value, a body field or a header named `NAME`, so a caller could set the result of a step. Now it gives `nil`. A project that sends a request field with the name of a step and reads it with `get('NAME')` gets `nil` for it. To read the field, write `input('NAME')` or `get('NAME', 'body')`, or declare it under `validations` (`required`, `rules`, `params` or `headers`): `get()` reads the request for a declared name. Names that are not steps did not change.
- For that reason `kdeps validate` no longer gives the warnings `get('order') reads the output of step order, which ...` and `get() reads the result of this step` of 3.47.0. `output('order')` stays correct, and you do not have to change it back. The warning about a value that `set()` stores stays.
- A chat step with no `loop:` on a llamafile or a GGUF model that reaches its time limit (`model.timeout`, 60 seconds by default) now fails after one call, with the error `MODEL_TIMEOUT`. Before, kdeps tried 3 more times, and each try waited behind the call before it, so the error came after about 4 minutes and the model server stayed busy after that. A step that sets `model.retries` keeps that count. Hosted models, Ollama and agent loops did not change. If a step relied on the later tries, give it more time with `model.timeout`, or set `model.retries: 3`.
- The text of the `MODEL_TIMEOUT` error for a local model changed: it names `chat.model.timeout`, less text and a smaller model. The code and the status `504` did not change.

**New errors and warnings:**

| Command | Message | What to do |
|---|---|---|
| `kdeps validate` | Error: `get('fetch').boddy: the output of the step fetch (http_request) has no field boddy` | The read was always empty. Use a field that the message names. kdeps checks the first field after `get('ID')` for `http_request`, `exec` and each component with `interface.outputFields`. |
| `kdeps validate` | Error: `get('rows').rowz: the output of the step rows (sheet_read) has no field rowz` | The same check as for `http_request`, now also for `sheet_read`, `table_query`, `feed_read` and `calendar_read`. The read was always empty. Use a field that the message names. |
| `kdeps validate` | Error: `get('saved').path: the output of the step saved (sheet_write) has no field path. Its fields: file_path, sheet, added, changed, note` | The same check, now also for `calendar_free`, `calendar_write`, `search_local`, `qr_read` and the write tools (`sheet_write`, `word_write`, `pdf_write`, `html_write`, `chart_write`, `qr_write`, `image_write`, `archive_write`, `data_write`). The read was always empty. Use a field that the message names. |
| `kdeps validate` | Error: `get('page').content: the output of the step page (read_file) is text, which has no field content. Read get('page'), or fromJSON(get('page')) for a field of a text with JSON` | The result of this component is a text, so a read of a field failed at each run with `cannot fetch content from string`. Read the step with no field. kdeps checks each component whose result is the answer of its tool as it came, such as `read_file`, `list_files`, `sql_query`, `web_scraper` and `load_document`. |
| `kdeps validate` | `"llm.message": llm alone is a value of kdeps, not the step llm, so this read is empty` | Write `get('llm').message.content`. `llm`, `python`, `exec` and `http` alone are values of kdeps with functions such as `llm.response('ID')`, so <span v-pre>`{{ llm.message.content }}`</span> never read the step. |
| `kdeps validate` | `get('summarize'): the project has no step summarize (steps: ...)` | Correct the name, or remove the read. If the name is a value of the request that has fields, name it under `validations` (`required:` or `rules:`). |
| `kdeps run`, `kdeps test` | `A request got an error status and the run went on` (a note below a failed case of `kdeps test`) | An `http_request` step with no `failOnError` got an answer of 400 or higher. Set `failOnError: true` to stop the run at that step, or `failOnError: false` if you read `statusCode` yourself. The step does the same as before. |
| `kdeps validate` | `file('faq.txt') reads a file that is not in the project` | Add the file or correct the path. See [Troubleshooting](/reference/troubleshooting#file-reads-a-file-that-is-not-in-the-project). |
| `kdeps validate` | Error: `get('mail').subject: the output of the step mail (email_read) is a list, which has no field subject. Read it from an item: get('mail')[0].subject` | The result of `email_read` is a list of emails, so a read of a field on the list failed at each run with `cannot fetch subject from []interface {}`. Read an item first. A wrong field of an item, `get('mail')[0].subjct`, is an error too. kdeps checks each component with `interface.outputItemFields`. |
| `kdeps validate` | Error: `get('jobs').job: the output of the step jobs (later_list) has no field job; did you mean get('jobs').jobs?` | The same check as for `http_request`, now also for `email_send`, `compare_files`, `office_texts`, `jev_decide`, `later_add`, `later_list`, `later_cancel` and the five `file_server_` tools. The read was always empty. Use a field that the message names. |
| `kdeps validate` | Error: `get('news').items[0].titel: an item of items of the output of the step news (feed_read) has no field titel; did you mean get('news').items[0].title?` | kdeps now checks a field of an item of a list that is a field of the result: `items` of `feed_read`, `events` of `calendar_read`, `slots` of `calendar_free`, `jobs` of `later_list`, `files` of `file_server_list`, `codes` of `qr_read`, `pages` of `site_pages` and `broken` of `site_check`. Such a read was always empty. A field of an item read on the list itself, such as `get('news').items.title`, is an error too: write `get('news').items[0].title`. |
| `kdeps validate` | `model "llama3.2-vision" is no model name of kdeps and no file in ~/.kdeps/models` | The project names a model that kdeps cannot start. Set a model that kdeps knows with `kdeps model NAME`; `kdeps model --list` shows the names. |
| `kdeps publish --check` | `the only model of this package is pybot` | Name a language model before you share the package, or say in the README that it answers with PyBot. |

**Good to know:**

- The text of an error of an expression is shorter. `Step response failed: failed to evaluate API response: failed to evaluate response field 'answer': failed to evaluate expression: expression execution failed: cannot fetch ...` is now `Step response failed: response field "answer" has an error: cannot fetch ...`. In the terminal and in `kdeps test`, `resource execution failed for ID:` is now `step ID failed:`. The code (`INTERNAL_ERROR`), the status `500`, `details.step` and `details.failureClass` did not change. A script that looks for the old words in a log must look for the new ones.
- `kdeps rename OLD NEW` also changes a <span v-pre>`{{ OLD.field }}`</span> block that reads the step as a name alone. It also changes a value of `apiResponse.response` with no <span v-pre>`{{ }}`</span>, such as `answer: OLD.message.content`. Before, it listed such a line and you changed it.
- `kdeps explain NAME` and `kdeps info NAME` show the fields of the result of a component on a line `Fields:`, or say that the result is text, and their example of a read is `get('ID').rows` with a real field, where it was `output('ID').NAME`. `kdeps add` prints the same read, such as `get('fetch').body`, where it printed `get('fetch')`. `kdeps explain NAME --json` has the new list `fields`. The first name of `interface.outputFields` is now the field that a step reads most, so the lists of 9 components have another order: the names did not change.
- `kdeps validate` also checks the first field of a read on the result of `data_read`, `pdf_pages`, `pdf_form_read`, `pdf_form_fill`, `archive_read`, `image_read`, `site_read`, `site_pages` and `site_check`. A wrong field is an error, as for `http_request`: the read was always empty.
- `kdeps run --plan` has a new block `Steps, in the order they run:` after the line `Runs:`, with each step, what it does and the steps that it reads. A script that reads the plan by the number of a line must look for the name of the block.
- `kdeps explain NAME` with the name of a step of the project, and no key or component of that name, starts with a sentence about the step. Where it gave `no key matches "NAME"`, it now shows the component or the key that the step uses.
- `kdeps rename` and `kdeps remove` with no name say `The steps of this project: ...`, where they said `On this computer: ...`.
- `kdeps explain email_read` and `kdeps info email_read` have a line `Fields of each item:`, and `kdeps add email_read mail` prints the read `get('mail')[0].text`. `kdeps explain NAME --json` has the new list `itemFields`. A `component.yaml` can name the fields of an item of a list with the new key `interface.outputItemFields`.
- `kdeps run --plan` shows the steps of a project that has a mistake, above the error: `Steps of NAME, in the order they run:`, or `Steps of NAME:` by name when a mistake in `requires:` leaves no order. A file that does not parse has the line `resources/NAME.yaml has a mistake, so kdeps cannot read it`. Before, it gave the error alone. The command still ends with the error and a status that is not 0.
- `kdeps info components` is a short list: the names alone, one line for each family of names such as `file_server_get, file_server_put`. It no longer shows the version, `not installed` and the text of each. `kdeps info components --verbose` gives the list as it was, so a script that reads a line for each component must add `--verbose`.
- `kdeps commands` is a short list: the names of the commands by task, two lines for each task. It no longer shows the summary of each. `kdeps commands --verbose` gives the list as it was, so a script that reads a line for each command must add `--verbose`. `kdeps commands WORD` lists the commands with the word in their name, summary or task.
- `kdeps info tools`, `kdeps info events` and each other set are short lists like `kdeps info components`: the names alone, one line for each family of names. `--verbose` gives the list as it was, with the versions and where kdeps uses the set.
- `kdeps model --list` has one row for each model, at the size that its bare name gives (58 rows, where it had 539). `kdeps model --list NAME` still has each size of the models with NAME in their name, and `kdeps model --list --verbose` has every name. A script that looks for a name with a size, such as `gemma2:9b-q5`, must add the name or `--verbose`.
- `kdeps validate` shows the steps of a project that has a mistake, above the error: the same block as `kdeps run --plan`. The error and the status of the command did not change, and `--format json` and `--format github` have no such block.
- `kdeps list --assets` is a short list: one line for each shelf, with how many assets it holds, their estimated LLM context tokens, and how many are pinned or removed (19 lines, where it had 473). `kdeps list SHELF` still has each asset of a shelf with its version and state, and `kdeps list --assets --verbose` gives the list as it was. A script that reads a line for each asset must add `--verbose`.
- `kdeps explain` with no word is a short list: the names of the first keys of a step and of `workflow.yaml`, with the keys that say what a step does first. `kdeps explain --verbose` gives each key with what it holds and what it does, as before.
- `kdeps info` no longer ends a line inside a name or a flag: `memory-key-chars` and `--verbose` stay whole and go to the next line.
- `kdeps help` with a word that is no command says what kdeps says for the word alone: for `steps` it names `kdeps run --plan`, `kdeps add` and `kdeps explain`, and for `init` it names `kdeps new`. The words `step`, `components`, `keys` and `schema` get such a line too.
- `kdeps explain NAME` and `kdeps info NAME` have a line `Fields of each item of items:` for a field that is a list, and their read is of a field of the first item, such as `get('ID').items[0].title`. `kdeps add feed_read news` prints the same read. `kdeps explain NAME --json` has the new map `listFields`. A `component.yaml` can name the fields of an item of such a list with the new key `interface.outputListFields`.
- `kdeps add http_request` writes `failOnError: true` in the new step, so an answer such as 404 stops the run at that step. The default of the input did not change: a step without `failOnError` gives the answer to the next step, as before.
- The error of an `http_request` step with `failOnError: true` shows the title of an HTML error page, not the whole page. The body of an API (text or JSON) stays in the error as it is.
- `kdeps validate` checks the first field of a read on the result of an `sql` step with one statement and the format `table`, which is the default: `output('orders').rows` is an error that names the fields `data`, `columns`, `rowsAffected`, `lastInsertID` and `truncated`. At a run such a read is empty with no error. A step with `format: row`, `json` or `csv`, with `queries:` or with `transaction:` is not checked. A project with such a read passed `kdeps validate` before, so a check in CI can fail after the upgrade: correct the field.
- `kdeps validate` also checks a field of an item of `files` and `notRead` of `archive_read`, of `pages`, `documents` and `notRead` of `site_read`, and of `conflicts` of `calendar_write`: `get('zip').files[0].nam` is an error that names `name`. `kdeps explain NAME` shows the fields of an item of each.
- A step that names an sql connection that is not set: the block of `kdeps validate` and `kdeps run`, the error of the step, and the text of the `connectionName` input in `kdeps add sql` and `kdeps explain sql` also name `databases:` in `workflow.yaml`, the SQLite file that kdeps makes in the project. Before, they named only the environment variable and `~/.kdeps/config.yaml`.
- `kdeps explain WORD` ends with a line that names the functions of an expression for the word, when there are any, and `kdeps explain functions WORD`. For a word of a function alone, the error names that command where it said only `no key matches`. `kdeps explain functions upload` finds `get` and `info`: `get('file', 'filepath')` is the path of an uploaded file.
- `kdeps upgrade NAME` finds a new version of a package that you installed as `OWNER/REPO/NAME`, also when that registry is not under `registries:` in `~/.kdeps/config.yaml`.
- A chat `prompt` that is only a list or a record, such as <span v-pre>`"{{ get('rows') }}"`</span>, goes to the model as JSON. Before, it was text such as `map[id:1 name:Ann]`.
- The `write_file` tool and component make the folders of the path that are missing. Before, the step failed.
- `load_document` with a folder: `sections: true` now gives a document for each heading, also without `type: directory`. A folder that does not exist now fails the step. Before, the output was an empty list.
- kdeps tests that Python starts before it uses it. On Windows, the `python3` that only opens the Microsoft Store no longer hides an installed Python, and kdeps also finds the `py` launcher. When there is no Python, `kdeps run` and `kdeps doctor` give the command that installs it.
- On a Mac with an Apple chip and no Command Line Tools, a local model gives an error with the command that installs them, and `kdeps doctor` warns.
- `kdeps validate`, `kdeps test` and `kdeps env` no longer report a variable as missing when a component reads it and its value is in the `.env` of the component or under the scoped name (`WEB_SCRAPER_TOKEN`). `kdeps run` found it there before. A variable that is set nowhere is reported as before.
- `flow.onError.maxRetries` did not change, but its description did: it is the total of attempts, the first one included.

## 3.47.0

We built projects with kdeps 3.46.0, upgraded, and ran them again with 3.47.0: a new project of each of the 7 templates, the 5 tutorials, the 44 projects of `examples/` and 4 installed packages. Each project validated as before, and each `kdeps test` gave the same result. No project file needs a change.

**You must do:**

- **On kdeps 3.46.0 or older, upgrade with `kdeps --upgrade`.** The command `kdeps upgrade --self` is new in 3.47.0. An older kdeps answers `unknown flag: --self`.
- **Change the old command names in your scripts, CI files and service files.** 3.47.0 has new names for some commands, and the old names do not run. An old name fails with one line that gives the new one, such as `kdeps bundle build is now kdeps build`. The most used:

  | Old | New |
  |---|---|
  | `kdeps bundle build` | `kdeps build` |
  | `kdeps bundle package` | `kdeps build --to package` |
  | `kdeps export k8s` | `kdeps build --to k8s` |
  | `kdeps update` | `kdeps upgrade --check` |
  | `kdeps --upgrade` | `kdeps upgrade --self` |

  The whole list is in [Names that changed](/reference/cli#names-that-changed).

**New warnings of `kdeps validate`:** three, all about a `get()` that a caller of your API can answer in place of your step. They show a real weakness in the project, so correct each one. `kdeps run --dev` now prints the same warnings when it starts.

| Warning starts with | What to do |
|---|---|
| `get('order') reads the output of step order, which has skip:` or `which runs only for some routes or methods` | Write `output('order')` |
| `get('code') reads a value that set() stores, but each step that stores it can be skipped` | Write `get('code', 'memory')` |
| `get() reads the result of this step. When the action gives no result` | Write `output('ID')` with the id of the step |

A project that you made from a tutorial or an example of 3.46.0 or older gets these warnings, because those pages used `get()` then. kdeps 3.48.0 and newer give only the second of them: see [get() reads a value that a skipped step stores](/reference/troubleshooting#get-reads-a-value-that-a-skipped-step-stores).

**Good to know:**

- An expression can use `||` and `or` for a fallback value, as in `get('name') || 'guest'`. In 3.46.0 this was an error.
- New commands to look things up without a project: `kdeps eval "EXPRESSION"`, `kdeps explain KEY`, `kdeps explain functions WORD`.
- `set()` stops the run when it cannot store the value. Before, the run went on without the value.
- The first run of a command prints less. `kdeps` alone downloads nothing.

## Older releases

For a project of kdeps v2 or an early v3, with keys such as `settings:` or `run:`, see [Update an old project](/workflow/update-project).
