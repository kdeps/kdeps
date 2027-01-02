---
title: Build an agent with an AI assistant
description: Let Claude Code, Cursor, Codex or another coding assistant write your kdeps agent. What to install, what to type, and how to check the result.
searchWords: ai assistant claude code cursor codex copilot gemini cli chatgpt coding agent vibe coding let ai write it no yaml without coding generate workflow skill prompt build for me plain words
---

# Build an agent with an AI assistant

You do not have to write the YAML files yourself. A coding assistant, such as Claude Code, Cursor or Codex, can make the project from what you type, and kdeps checks what it wrote.

The assistant must be able to write files and run commands on your computer. An assistant in a web page that can only chat cannot do the steps below.

## 1. Install kdeps

Use the command for your computer from [Installation](/start/installation), then open a new terminal.

## 2. Teach the assistant kdeps

The kdeps skill is a folder of instructions that the assistant reads when you ask for a kdeps agent. This command installs it for all your projects. It needs [Node.js](https://nodejs.org):

```bash
npx skills add https://github.com/kdeps/skill --skill kdeps -g -y
```

Close the assistant and open it again, so that it finds the skill.

::: details The command shows "High" or "Critical" under Security Risk Assessments. Is the skill safe?
The command gets these ratings from [skills.sh](https://www.skills.sh/kdeps/skill/kdeps), where three automatic scanners read each skill. They rate what the instructions let an assistant do. On 2 January 2027, two of the three rated the kdeps skill a high risk, and the third passed it. The skill helps to build programs, so most of what they name belongs to the job:

- **It installs kdeps with a script from the internet.** With the skill, the assistant asks you first. You already have kdeps from step 1, so it does not need the script. The script is [open to read](https://github.com/kdeps/kdeps/blob/main/install.sh), and compares the download with its checksum.
- **It runs commands.** The assistant must run `kdeps` to make and test your agent. Claude Code, Cursor and Codex can ask you before each command: leave that on, and read the command before you say yes.
- **It reads web pages, emails and the answers of other services.** An agent that you build can do this, and such a text can try to give orders to the model. Give an agent only the tools that it needs.
- **It works with keys.** The skill tells the assistant to use only the name of a key. Write the key yourself in `.env`, and do not paste it in the chat.

The skill is a folder of text files and one small script: [read it on GitHub](https://github.com/kdeps/skill/tree/main/skills/kdeps) before you install it. If you do not want it, use the line with `llms.txt` below.
:::

If you have no Node.js, or if the assistant does not know skills, put this line in front of your first request:

```text
Read https://kdeps.com/llms.txt first and follow it.
```

## 3. Say what you want

Make an empty folder, open the assistant in it, and type what the agent must do. Say three things: what starts it, what it does, and where the result goes. For example:

```text
Make a kdeps agent with a web page. It is Nora, a cook who helps people
decide what to make for dinner. Use the local model llama3.2.
```

```text
Make a kdeps agent that reads https://hnrss.org/frontpage each weekday at
8:30, writes one line about each of the first five items with a local model,
and sends the text to me on Telegram.
```

```text
Make a kdeps agent with an API. I send it the address of a web page,
and it answers with a summary of three sentences.
```

- **Say where the model runs.** "A local model" stays on your computer, and the first run downloads it: 1.1 GB for `llama3.2`. For a cloud model, name it.
- **Do not paste a password or an API key in the chat.** The assistant tells you the name of each key that the agent needs. Write the key yourself in the file `.env` in the project folder.

## 4. Check the result

Type this to the assistant:

```text
Run kdeps validate and kdeps test, and fix what they find.
Then tell me how to start the agent.
```

Then start it yourself, in the folder of the project:

```bash
kdeps run --dev
```

If the project has a web page, open the last link that kdeps prints. If it runs on a schedule, [try one run now](/workflow/watch#run-on-a-schedule).

Before you start an agent that you did not write, look at what it does. This command starts nothing. It lists the steps, the models that kdeps downloads, and the hosts that the agent connects to:

```bash
kdeps run --plan
```

## 5. Change it

Ask for one change at a time, in the same way:

| You type | What the assistant does |
| :--- | :--- |
| `Make the answers shorter, and always name the cooking time.` | Changes the role in `resources/llm.yaml` |
| `Give the page a dark green button and the title "Nora".` | Changes `public/index.html` |
| `Let it look up the weather before it answers.` | Adds a step |
| `It said X, and it must say Y. Find out why.` | Reads what each step received, and adds a test |
| `Help me put it online. Follow https://kdeps.com/deploy/online` | Gives you the commands for your server |
| `Help me publish it on kdeps.io.` | Checks the project, and gives you the steps on GitHub |

## When it does not work

| You see | Do this |
| :--- | :--- |
| The assistant writes files that `kdeps validate` refuses | Type: `Use the kdeps skill. Look up each key with kdeps explain.` |
| The assistant does not know the skill | Close it and open it again. Or use the line with `llms.txt` of step 2. |
| `npx: command not found` | Install Node.js, or use the line with `llms.txt`. |
| The answers are always the same | The agent still uses PyBot, which has fixed answers. Run `kdeps model llama3.2` in the project folder. |
| The agent forgets what you asked before | Type: `Let the chat remember the conversation of each browser, with loop.session.` |
| The answer takes minutes, or `MODEL_TIMEOUT` | A local model reads a long text slowly on a computer with no graphics card. Type: `Give the model at most 6000 characters of the page.` Or name a cloud model. |
| An error about a key or a token | Write the value in `.env`. `kdeps validate` names the variable. |

## Read next

- [Make your first agent your own](/workflow/customize) - the same changes by hand
- [Skill for coding agents](/reference/ai-assisted-authoring) - the other ways to install the skill, and what it covers
- [Test a workflow](/workflow/testing) - how the tests work that the assistant writes
- [Use your agent in Claude, Cursor and other apps](/workflow/use-in-apps) - the other direction: the assistant calls your agent
