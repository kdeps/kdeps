---
title: Build a notes helper
description: Build a kdeps agent from an empty folder that answers questions from a folder of notes. The model decides which files to read, and you decide what its tools can do.
---

# Build a notes helper

Build an API that answers questions from a folder of notes. You do not tell the model which file to read. The model lists the folder, reads the files that it needs, and then answers. This is the [agent loop](/workflow/agent-loop/).

```text
POST /ask {"question": "..."} -> helper (list_files, read_file, ...) -> answer
```

**Needs:** kdeps, [Python 3](/workflow/programs#python) for the file tools, and 3.9 GB of free disk for the model `qwen3.5:4b`. A smaller model such as `llama3.2` does not call tools. Step 5 needs no model.

**Time:** a model that calls tools is slow on a computer with no graphics card. With 4 processor cores, the first answer needs 4 to 6 minutes, and a later one needs 1 to 4 minutes. [Make the answers faster](#make-the-answers-faster) cuts the first wait to about 2.5 minutes.

## 1. Make the project and the notes

If an agent still runs, stop it with `Ctrl+C`, and leave its folder with `cd ..`. [How to do the steps](/tutorials/#how-to) shows how to make the files on your computer.

```bash
mkdir notes-helper
cd notes-helper
mkdir resources
mkdir notes
```

Write two notes. They are the data of this tutorial:

```md
<!-- notes/office.md -->
# Office

- The wifi network is `acme-guest`. The password is `blue-kettle-42`.
- The door code changes on the first day of each month.
```

```md
<!-- notes/travel.md -->
# Travel

- Book a train for a trip of less than 500 km.
- A hotel night can cost up to 140 EUR.
```

The workflow file has one route:

```yaml
# workflow.yaml
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: notes-helper
  version: "1.0.0"
  targetActionId: answer
deploy:
  apiServer:
    portNum: 16395
    routes:
      - path: /ask
        methods: [POST]
```

The tools of a model can change files. Start with the safe mode: put this line in a file with the name `.env`, next to `workflow.yaml`.

```bash
# .env
KDEPS_PERMISSION_MODE=read-only
```

## 2. Let the model read the notes

The step `helper` is a `chat` with `loop:`. The `tools:` list names the tools that the model gets for files and commands. With this list, the model can list and read files. It gets no tool that writes a file or runs a command:

<div v-pre>

```yaml
# resources/helper.yaml
actionId: helper
validations:
  required: [question]
chat:
  model:
    name: qwen3.5:4b
  context:
    scenario:
      - role: system
        prompt: |
          You answer questions from the notes in the folder notes/.
          Never answer from what you know. The answer is in the notes, or you say that the notes do not have it.
          First call list_files with the path notes. Then call read_file for each file that can have the answer, with a path such as notes/office.md.
          To add a note, call write_file with a path such as notes/parking.md.
    prompt: "{{ get('question') }}"
  loop:
    tools: [list_files, read_file]   # the only file tools of the model
    maxRounds: 8                     # the limit of model calls for a request
```

</div>

The answer of the model is in `message.content`:

<div v-pre>

```yaml
# resources/answer.yaml
actionId: answer
flow:
  requires: [helper]
apiResponse:
  response:
    answer: "{{ get('helper').message.content }}"
```

</div>

Check the files and start the project. The first run downloads the model:

```bash
kdeps validate
kdeps run --dev
```

`kdeps validate` shows the mode of the tools:

```text
- Tool permissions: read-only (calls that need more are refused)
```

In a second terminal, ask a question:

::: code-group

```bash [macOS or Linux]
curl -X POST http://localhost:16395/ask \
  -H "Authorization: Bearer $(kdeps config --token)" \
  -H "Content-Type: application/json" \
  -d '{"question":"What is the wifi password of the office?"}'
```

```powershell [Windows (PowerShell)]
'{"question":"What is the wifi password of the office?"}' | curl.exe -X POST http://localhost:16395/ask `
  -H "Authorization: Bearer $(kdeps config --token)" `
  -H "Content-Type: application/json" --data-binary '@-'
```

:::

Wait for the answer: the first one needs some minutes. While you wait, the first terminal shows each tool call of the model. The words of the answer come from the model:

```json
{
  "success": true,
  "data": {
    "answer": "The office wifi password is **blue-kettle-42** (network: acme-guest)."
  }
}
```

The first terminal shows what the model did. It listed the folder, and then it read one file:

```text
[ INFO] Tool call completed
  tool: "list_files"  duration_ms: 20
[ INFO] Tool call completed
  tool: "read_file"  duration_ms: 20
```

Each tool call is one round, and the answer is one more round. If the model reaches `maxRounds`, the loop stops.

## 3. Let the model write a note

Stop the server with `Ctrl+C`. Add `write_file` to the list of tools:

```yaml
# resources/helper.yaml (change this line)
    tools: [list_files, read_file, write_file]
```

Start the project again with `kdeps run --dev`. The mode is still `read-only`, and kdeps tells you:

```text
  Tool permissions: read-only (calls that need more are refused)
  Warning: the chat helper cannot use the tools write_file in KDEPS_PERMISSION_MODE=read-only
```

Ask the helper to write:

::: code-group

```bash [macOS or Linux]
curl -X POST http://localhost:16395/ask \
  -H "Authorization: Bearer $(kdeps config --token)" \
  -H "Content-Type: application/json" \
  -d '{"question":"Add a note that visitors park in row C."}'
```

```powershell [Windows (PowerShell)]
'{"question":"Add a note that visitors park in row C."}' | curl.exe -X POST http://localhost:16395/ask `
  -H "Authorization: Bearer $(kdeps config --token)" `
  -H "Content-Type: application/json" --data-binary '@-'
```

:::

kdeps refuses the call. The model gets the error, and its answer says that it has no permission to write. This answer can need 10 minutes, because the model tries more than one time. The folder `notes/` has no new file. The first terminal has a `Tool call failed` line for `write_file` with the cause:

```text
permission denied: tool "write_file" requires permission "workspace-write" but current mode is "read-only" (set KDEPS_PERMISSION_MODE)
```

Stop the server. Change the mode in `.env`:

```bash
# .env
KDEPS_PERMISSION_MODE=workspace-write
```

Start the project and send the same request again. Now the model writes the file:

```json
{
  "success": true,
  "data": {
    "answer": "Created a new note `notes/parking.md` with the information that visitors park in row C."
  }
}
```

```bash
cat notes/parking.md
```

The model selects the name of the file and its text. File tools stay in the folder that you run kdeps from. A model with `bash_exec` can do much more, so add a tool to the list only when the task needs it.

## 4. Keep the conversation

Each request is a new conversation. A second question such as "And the network?" has no sense to the model. Add `session:` to the loop. Requests with the same id are one conversation:

<div v-pre>

```yaml
# resources/helper.yaml (add to the end)
    session: "{{ get('user', 'guest') }}"
```

</div>

The line has the same indent as `maxRounds:`. Start the project again and ask two questions as the same user:

::: code-group

```bash [macOS or Linux]
curl -X POST http://localhost:16395/ask \
  -H "Authorization: Bearer $(kdeps config --token)" \
  -H "Content-Type: application/json" \
  -d '{"user":"ann","question":"What is the wifi password of the office?"}'

curl -X POST http://localhost:16395/ask \
  -H "Authorization: Bearer $(kdeps config --token)" \
  -H "Content-Type: application/json" \
  -d '{"user":"ann","question":"And the network?"}'
```

```powershell [Windows (PowerShell)]
'{"user":"ann","question":"What is the wifi password of the office?"}' | curl.exe -X POST http://localhost:16395/ask `
  -H "Authorization: Bearer $(kdeps config --token)" `
  -H "Content-Type: application/json" --data-binary '@-'

'{"user":"ann","question":"And the network?"}' | curl.exe -X POST http://localhost:16395/ask `
  -H "Authorization: Bearer $(kdeps config --token)" `
  -H "Content-Type: application/json" --data-binary '@-'
```

:::

The model gets the first question and its answer again, so it knows what "the network" is:

```json
{
  "success": true,
  "data": {
    "answer": "The network name (SSID) is **acme-guest**."
  }
}
```

The same question with `"user":"ben"` starts a new conversation. The model does not know the first question, so it searches the notes for "the network" and can answer that the notes do not have it. kdeps keeps the conversations on disk, so they are still there after a restart. `kdeps clean chats` removes them.

## 5. Test it with no model

In a test, `mock:` takes the place of the model. `toolCalls:` lists the calls that the model would make. kdeps runs each call for real, so the test shows that the tools and the modes work.

An eval is a test of the workflow. Add three evals to the end of `workflow.yaml`:

```yaml
# workflow.yaml (add to the end)
evals:
  - name: rejects a request with no question
    request: {method: POST, path: /ask, body: {}}
    assert: {status: 400}

  - name: reads the notes
    request:
      method: POST
      path: /ask
      body: {question: "What is the wifi password?"}
    mock:
      helper:
        toolCalls:
          - name: list_files
            arguments: {path: notes}
          - name: read_file
            arguments: {path: notes/office.md}
    assert:
      status: 200
      body:
        contains: blue-kettle-42

  - name: cannot write in read-only mode
    request:
      method: POST
      path: /ask
      body: {question: "Add a note."}
    env:
      KDEPS_PERMISSION_MODE: read-only
    mock:
      helper:
        toolCalls:
          - name: write_file
            arguments: {path: notes/test.md, content: "test"}
    assert:
      status: 500
      body:
        contains: permission denied
```

With no `reply:` in the mock, the answer is the result of the last call. In a test, a tool call that fails makes the step fail, thus the status of the third case is `500`. Its `env:` sets the mode for that case only.

```bash
kdeps test
```

```text
  PASS  rejects a request with no question (400, 2ms)
  PASS  reads the notes (200, 46ms)
  PASS  cannot write in read-only mode (500, 7ms)

3 passed, 0 failed
```

## Make the answers faster

In each round, the model also reads the instructions of kdeps for work on code and files. A helper for notes does not need most of them. Turn those off with small files in the folder `harness/` of the project:

::: code-group

```bash [macOS or Linux]
mkdir harness
for name in accuracy autonomy code edit-workflow errors honesty internals narration output safety scope use-kdeps-tools; do
  printf 'name: %s\nkind: preamble-section\ndisabled: true\n' "$name" > "harness/$name.yaml"
done
```

```powershell [Windows (PowerShell)]
mkdir harness
foreach ($name in 'accuracy','autonomy','code','edit-workflow','errors','honesty','internals','narration','output','safety','scope','use-kdeps-tools') {
  Set-Content "harness/$name.yaml" "name: $name`nkind: preamble-section`ndisabled: true"
}
```

:::

Stop `kdeps run --dev` and start it again. The answers are the same as before, and the waits are shorter:

| Request | Before | After |
| :--- | :--- | :--- |
| The first question | 4 to 6 minutes | 2.5 minutes |
| A later question | 1 to 4 minutes | 1 to 2.5 minutes |
| A new note | 3.5 to 8 minutes | 2 to 2.5 minutes |

The files change only the instructions. The permission mode of `.env` still decides what the tools can do. Your own instructions now carry more weight, so say in the prompt of `helper.yaml` how it must answer. For a section that you want back, delete its file. [The sections of the system prompt](/workflow/agent-loop/events-presets#the-sections-of-the-system-prompt) says what each one does.

## What you made

| File | What it does |
| :--- | :--- |
| `workflow.yaml` | Names the route and the evals |
| `.env` | Sets what the tools can do |
| `notes/` | The files that the model reads and writes |
| `resources/helper.yaml` | Gives the model its instructions, its tools and its conversation |
| `resources/answer.yaml` | Makes the JSON reply |
| `harness/` | Turns off the built-in instructions that the helper does not need |

## Next steps

- Give the model more tools, such as `web_search` or `calculator`. See [Built-in tools](/workflow/agent-loop/tools).
- Let a person approve each change. See [Approval tokens](/workflow/agent-loop/approvals).
- Keep facts for later conversations. See [Persistent memory](/workflow/agent-loop/memory).
- Do the next tutorial: [Build a Telegram bot](/tutorials/telegram-bot).
