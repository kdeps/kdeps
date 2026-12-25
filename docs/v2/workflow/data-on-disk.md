# Your data on disk

kdeps writes nothing into your project. What it downloads, builds and remembers is in `~/.kdeps`, in the temporary folder of your computer, and in the cache folder of your user. `kdeps clean` shows it:

```text
$ kdeps clean
What kdeps keeps on this computer, in /home/ann/.kdeps and the temporary folder:

Comes back when kdeps needs it:
  models        4.3 GB  2 items    downloaded models
  engines      61.0 MB  1 item     programs that run the models
  python      212.4 MB  3 items    Python packages of the steps
...
```

The command removes nothing until you name something.

## Free some space

```bash
kdeps clean models --dry-run      # each model and its size
kdeps clean models/llama3.2.gguf  # one of them
kdeps clean python temp           # two kinds
kdeps clean --all                 # everything that kdeps can get again
```

These kinds come back. The next run that needs one downloads or builds it again, so it is slower:

| Name | What it is |
|---|---|
| `models` | Downloaded models. A model file that kdeps did not download itself stays, unless you name it and confirm |
| `engines` | The programs that run the models |
| `python` | The Python packages of your steps |
| `downloads` | Files from GitHub, and the copies of the registries |
| `indexes` | The search indexes of your folders |
| `temp` | Temporary files, older than a day, of a run that was killed |

## Delete conversations and other personal data

These kinds do not come back, so `kdeps clean` lists them and asks. In a script, add `--yes`.

| Name | What it is |
|---|---|
| `chats` | The conversations of chats with [`loop.session`](/reference/resources/llm). One item for each agent |
| `sessions` | The values that workflows keep for a visitor ([`session:`](/workflow/sessions)) |
| `browser` | Logins, downloads and recordings of [browser](/workflow/resources/browser) steps |
| `logs` | Runs recorded with `--instrument`. They hold prompts and answers |
| `usage` | The number of tokens and the cost of each day ([Usage and cost](/workflow/usage)) |

To keep conversations for 30 days, run this each day, while the agent is stopped:

```bash
kdeps clean chats --older-than 30d --yes
```

`kdeps clean` removes nothing while kdeps runs on this computer, because the run can use the files. It names the folder of the run.

## What it never removes

Your settings, keys and secrets, installed agents and components, and the notes and memory of your agents. To remove an agent, use `kdeps uninstall NAME`. A note is a Markdown file: delete it in [the notes folder](/workflow/agent-loop/knowledge).

## See also

- [Databases](/workflow/databases) - the data that your workflows store
- [Remove kdeps](/reference/start/installation#remove-kdeps)
- [Privacy](/privacy)
