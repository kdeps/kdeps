---
title: Make your first agent your own
description: Change the project that kdeps new made. Give the agent a language model, a role, your own facts, your own page, and a step that looks something up.
searchWords: change the prompt change the answer style change the web page html design look customize customise change personalize role persona personality instructions system prompt character tone rename title color page first agent next after quickstart change the colors colour logo picture answers about my shop company business teach it about my company my own information facts same answer every time pybot smarter better answers
---

# Make your first agent your own

`kdeps new` makes an agent that answers each question in a general way. This page shows the changes that make it yours. Start with the model: PyBot has fixed answers, and reads no role and no data. Then do the others in any order.

| You want to change | Do this |
| :--- | :--- |
| How good the answers are | [Select a model](#change-the-model) with `kdeps model` |
| Who the agent is, and how it answers | [Write its role](#give-it-a-role) in `resources/llm.yaml` |
| The name, the text and the color of the page | [Edit the page](#change-the-page), `public/index.html` |
| What it knows about you or your work | [Write a text file](#your-own-facts), `notes.txt` |
| What it remembers | [Keep or delete `loop:`](#remember) in `resources/llm.yaml` |
| What it can look up | [Add a step](#look-something-up) that gets data for the model |

You need the project of the [Quickstart](/workflow/quickstart). Keep `kdeps run --dev` open in its folder, and use a second terminal for the commands: go to the folder there too, with `cd my-agent`. [Step 6 of the Quickstart](/workflow/quickstart#_6-change-it) shows how to open a file.

## Change the model

If you did this in the Quickstart, go to [Give it a role](#give-it-a-role). If not, stop the agent with `Ctrl+C`, then run this in its terminal:

```bash
kdeps model llama3.2
kdeps run --dev
```

`kdeps model` writes the name in each chat step, and says if the disk and the memory are sufficient. The next start downloads the model one time.

| Model | Download | Use it for |
| :--- | :--- | :--- |
| `llama3.2` | 1.1 GB | A first language model, on most computers |
| `ministral3` | 3.2 GB | Better answers, and roles with more rules |

`kdeps model --list` shows the others, and `kdeps model` alone shows the model that you have now. For a cloud model such as Claude, see [LLM backends](/workflow/resources/llm-backends).

## Give it a role

The role is a text that the model reads before each question.

Open `resources/llm.yaml`. Write your own text below `scenario:`:

<div v-pre>

```yaml
# resources/llm.yaml, the last part
  context:
    scenario:
      - role: system
        prompt: |
          You are Nora, a cook who helps people decide what to make for dinner.
          Answer in at most three short sentences.
          Name the cooking time of each dish.
    prompt: "{{ get('q') }}"
```

</div>

- **Change only the text below `prompt: |`.** Leave `role: system` as it is: it tells the model that the text is an instruction.
- **Start each line of the text at the same column**, with spaces and not with tabs.
- **No `scenario:` in your file?** Your project is from an older template. Add the lines above `prompt:`, and delete the line `role: user` if it is there.

Save the file and ask a question on the page. Short, clear rules work best. A small model such as `llama3.2` does not obey each rule each time, for example the rule to talk about food only. If a rule is important, use a [larger model](#change-the-model).

## Give it your own facts {#your-own-facts}

The model does not know your shop, your team or your project. Write what it must know in a file `notes.txt`, in the project folder next to `workflow.yaml`. Make the file from the terminal, so that it gets the correct name:

::: code-group

```bash [macOS]
touch notes.txt
open -e notes.txt
```

```bash [Linux]
nano notes.txt
```

```powershell [Windows (PowerShell)]
notepad notes.txt
```

:::

Notepad asks if it must make a new file: select **Yes**. Plain sentences are good:

```text
We sell tea and mugs.
We are open from Tuesday to Saturday, 10:00 to 18:00.
```

In `resources/llm.yaml`, change the last line, `prompt: "{{ get('q') }}"`, to these lines:

<div v-pre>

```yaml
    prompt: |
      Facts about our shop:
      {{ file('notes.txt') }}

      Question: {{ get('q') }}
```

</div>

Save both files and ask: `When are you open?` When you change `notes.txt`, the next answer uses the new text. `llama3.2` repeats a fact well, but it can make a mistake when it must think: in a test it said that this shop is closed on Thursday. `ministral3` was correct. For many files or long ones, see [Answer from your own documents](/workflow/answer-from-documents).

## Let it remember the conversation {#remember}

A new agent remembers what each browser asked, so "How do I cook the second one?" works. Look at the end of `resources/llm.yaml`. If your project is older and has no `loop:` there, add these lines at the end. `loop:` starts at the same column as `context:`:

<div v-pre>

```yaml
# resources/llm.yaml, the last part
  loop:
    tools: none                          # talk only: the model gets no tools
    session: "{{ info('sessionId') }}"   # one conversation for each browser
    keep: 30d                            # kdeps deletes it 30 days after the last message
```

</div>

The conversations are on your computer, in `~/.kdeps/sessions`. To answer each question by itself, delete the lines.

## Change the web page {#change-the-page}

The page is one file, `public/index.html`. Open it in a text editor: a double-click opens the browser. On a Mac, close TextEdit first (`Cmd+Q`). The first command makes it show the code of a page. Without it, a save in TextEdit removes the field and the button.

::: code-group

```bash [macOS]
defaults write com.apple.TextEdit IgnoreHTML -bool true
open -e public/index.html
```

```bash [Linux]
nano public/index.html
```

```powershell [Windows (PowerShell)]
notepad public\index.html
```

:::

Search for these texts:

| Search for | It is |
| :--- | :--- |
| `<title>` | The name in the tab of the browser |
| `<h1>` | The name at the top of the page |
| `Ask your agent a question.` | The line below the name |
| `value="Hello!"` | The question that is in the field at the start |
| `--accent:` | The color of the button and the links. The first one is for a light screen, the second one for a dark screen |

Save the file and reload the page in the browser. The page needs no build step.

To show one more value on the page, add it to `response:` in `resources/response.yaml`. The script of the page reads it as `body.data.NAME`, next to `body.data.answer`.

## Look something up

A model knows nothing about today. Add a step that gets the data before the model runs, then put the data in the prompt. A component is a ready-made step that you call by name. This example gives the agent the weather in Amsterdam, from an API that needs no key.

```text
question -> weather (gets the data) -> llm (reads it) -> response
```

Add the step:

::: code-group

```bash [macOS or Linux]
kdeps add http_request weather --before llm \
  --with "url=https://api.open-meteo.com/v1/forecast?latitude=52.37&longitude=4.89&current=temperature_2m,rain"
```

```powershell [Windows (PowerShell)]
kdeps add http_request weather --before llm `
  --with "url=https://api.open-meteo.com/v1/forecast?latitude=52.37&longitude=4.89&current=temperature_2m,rain"
```

:::

The command writes `resources/weather.yaml`, with each input of the component as a comment. `--before llm` makes the step run before the step `llm`. In `resources/llm.yaml`, change `prompt:` at the end of the file to these lines:

<div v-pre>

```yaml
    prompt: |
      The weather in Amsterdam now:
      temperature {{ get('weather').data.current.temperature_2m }} degrees Celsius,
      rain {{ get('weather').data.current.rain }} mm.

      Question: {{ get('q') }}
```

</div>

If the prompt has [your own facts](#your-own-facts), keep those lines too, above `Question:`.

Save the file and ask: `What can I cook in this weather?`

- **`get('weather').data`** is the JSON answer of the API. For a page that is not JSON, use `toMarkdown(get('weather').body)`. The output also has `statusCode` and `headers`.
- **In a prompt, an expression needs <span v-pre>`{{ }}`</span>.** In `response.yaml`, it does not.
- **Give the model only what it needs.** A small model gets lost in a long text.
- **`kdeps test` now makes the request too.** To test with no network, add `weather: {data: {current: {temperature_2m: 7, rain: 0}}}` below `mock:` in `workflow.yaml`.
- **To remove the step,** run `kdeps remove weather`, and take its lines out of the prompt.

Other steps work in the same way:

| The agent needs | Command | In the new file, set |
| :--- | :--- | :--- |
| An article about the subject of the question | `kdeps add wikipedia lookup --before llm` | <span v-pre>`query: "{{ get('q') }}"`</span> |
| The results of a web search | `kdeps add web_search lookup --before llm` | <span v-pre>`query: "{{ get('q') }}"`</span> |

Both need [Python 3](/workflow/programs#python) on the computer, and give text. Put it in the prompt with <span v-pre>`{{ get('lookup') }}`</span>. `kdeps info components` lists the other steps. See [Find a component](/workflow/components).

## If it does not work

Run `kdeps validate` first. It names the file, the line and the correction. To take back your last change, run [`kdeps undo`](/workflow/undo).

| You see | Do this |
| :--- | :--- |
| The role has no effect | Look at the note below the answer. If it names PyBot, run `kdeps model llama3.2`. |
| `Additional property system is not allowed` | The role goes in `scenario:`, as in [Give it a role](#give-it-a-role). |
| `mapping values are not allowed in this context` | A text with a colon is on the line of `prompt:`. Write `prompt: \|`, and the text on the next lines. |
| The agent does not use the data of the new step | Make sure that `prompt:` in `resources/llm.yaml` has the `get('NAME')` of the step. |
| `mapping key "prompt" already defined` | The file has the old line `prompt:` and the new one. Delete the old one. |
| `unrecognized character: U+2018`, or `unknown actionId "notes"` | The line has a curly quote where `'` must be. Type a straight one, or use a different editor. |
| `file not found: notes.txt` | Put the file next to `workflow.yaml`. An editor can name it `notes.txt.txt` or `notes.txt.rtf`: look with `ls`, and make it from the terminal as in [Your own facts](#your-own-facts). |
| The page has no field and no button | TextEdit saved it without its code. Run `kdeps undo --file public/index.html`. |
| The page is the same as before | Reload the page. Make sure that you edited the file in the folder where `kdeps run --dev` runs. |

## Read next

- [Show your agent to other people](/workflow/share) - a phone or a colleague opens it, on your computer
- [Tutorials](/tutorials/) - sort messages, get the news by email, make a chat bot
- [A chat page that shows the whole conversation](/examples/chat-web-app) - the page of the starter shows the last answer only
- [Test a workflow](/workflow/testing) - keep the answers correct after a change
- [Give it another name](/workflow/rename-agent) - and keep its data
- [Make a second agent from this one](/workflow/copy-agent) - with its own name, port and data
- [Put your agent online](/deploy/online) - from your own computer, or on a server that you rent
- [Publish your agent](https://kdeps.io/publish) - put it on kdeps.io
