---
searchWords: where are my files where is my data folder location kdeps folder storage
---

# Your data on disk

This page says where kdeps keeps files on your computer, and how to free space, delete personal data, make a backup and move to another computer.

- **In your project:** nothing, but the files that you ask for. These are the SQLite file of a `databases:` entry in `data/`, and the vault `secrets.age`.
- **Outside your project:** what kdeps downloads, builds and remembers. It is in `~/.kdeps`, in the temporary folder of your computer, and in the cache folder of your user.

`kdeps clean` shows it:

```text
$ kdeps clean
What kdeps keeps on this computer, in /home/ann/.kdeps and the temporary folder:

Comes back when kdeps needs it:
  models        4.3 GB  2 items    downloaded models
  engines      61.0 MB  1 item     programs that run the models
  python      212.4 MB  3 items    Python packages of the steps
...
```

The list has only the kinds that hold something. The command removes nothing until you name something.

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

To keep the search indexes on another disk, set `KDEPS_DATA_DIR=/fast-disk/kdeps-projects`. For the models, run `kdeps config --set llm.models_dir=FOLDER`.

## Delete conversations and other personal data

These kinds do not come back, so `kdeps clean` lists them and asks. `kdeps clean --all` does not take them: it removes only the kinds of the table above. In a script, add `--yes`.

| Name | What it is |
|---|---|
| `chats` | The conversations of chats with [`loop.session`](/reference/resources/llm), for [`kdeps chats`](/workflow/conversations) (after 3.50.0). One item for each agent |
| `sessions` | The values that workflows keep for a visitor ([`session:`](/workflow/sessions)) |
| `values` | The values that workflows keep for [every next run](/reference/workflow/data-access#keep-a-value-for-the-next-run) (`'saved'`) |
| `alerts` | What failed in your agents in the last 7 days ([`kdeps alerts`](/deploy/alerts)) |
| `items` | The results of lists that [go on after a stop](/workflow/items#long-lists-that-stop) (`flow.resume`). Without them, a list starts again |
| `listeners` | What [listeners](/workflow/input-sources) have seen: their position in a file or list, their failed lines and webhook runs, and the keys of repeated requests. Without it, a listener starts as if it is new |
| `requests` | The last requests of `kdeps run --dev` and what each step returned, for [`kdeps replay`](/workflow/debug#where-the-requests-are). Each one goes after 7 days |
| `feedback` | What people said about answers, for [`kdeps feedback`](/workflow/feedback). Each one goes after 90 days |
| `versions` | Earlier versions of the files of your projects, for [`kdeps undo`](/workflow/undo#where-the-versions-are). The last 100 of each project stay |
| `background` | The output of agents that ran [in the background](/workflow/background#read-the-output), for `kdeps logs`. At most two files of about 10 MB for each project |
| `prompts` | What you typed in the prompt of `kdeps run` |
| `browser` | Logins, downloads and recordings of [browser](/workflow/resources/browser) steps |
| `logs` | Runs recorded with `--instrument`. They hold prompts and answers |
| `usage` | The number of tokens and the cost of each day ([Usage and cost](/workflow/usage)) |

To keep conversations for 30 days only, set [`loop.keep: 30d`](/workflow/personal-data#delete-old-conversations) in the chat. To delete what is kept about one person, use [`kdeps forget`](/workflow/personal-data#delete-what-is-kept-about-one-person). Both work while the agent runs.

`kdeps clean` removes nothing while kdeps runs on this computer, because the run can use the files. It names the folder of the run. To stop them all, run [`kdeps stop --all`](/workflow/background#stop-an-agent).

## What it never removes

Your settings, keys and secrets, installed agents and components, and the notes and memory of your agents. To remove an agent, use `kdeps uninstall NAME`. A note is a Markdown file: delete it in [the notes folder](/workflow/agent-loop/knowledge).

## Back up

`kdeps backup` writes what kdeps cannot get again to one file:

```text
$ kdeps backup --encrypt
Vault password:
Repeat the vault password:
Wrote kdeps-backup-2026-12-25-101500.tar.gz.age (412 KB, 38 files)
Put it back with: kdeps restore kdeps-backup-2026-12-25-101500.tar.gz.age
```

| In the file | Not in the file |
|---|---|
| `config.yaml`, the secrets vault, your policy and other settings | Models, Python packages and other downloads |
| Installed agents with their databases, and components | Visitor sessions and browser logins |
| Notes and memory, conversations, usage, saved values | Your project folders, and a notes folder outside `~/.kdeps` |

- The agents can run during a backup. kdeps copies each database as it is at one moment.
- An agent that you run from its project folder is not in the file. Copy the project folder too: it holds the SQLite file of a `databases:` entry (in `data/`) and `secrets.age`. Stop the agent first, or the copy of the database can be incomplete.
- Without `--encrypt`, the file holds your API keys as plain text. Only your user can read it.
- For a scheduled backup, set `KDEPS_VAULT_PASSWORD_FILE`, so that `--encrypt` asks nothing.

## Move to another computer

1. On the old computer, run `kdeps backup --encrypt`. Copy the file and your project folders to the new computer.
2. [Install kdeps](/start/installation) on the new computer.
3. Run `kdeps restore FILE`, and then `kdeps doctor`.
4. If a project folder is in another place now, [tell kdeps](#move-or-rename-a-project-folder).

What `kdeps restore` does:

- It keeps files that are not in the backup.
- When a file is different, it moves the one that was there to `~/.kdeps/before-restore-DATE/`.
- `--dry-run` lists the files that would change.
- If your home folder has another name, the memory of your agents follows it, and kdeps tells you when `config.yaml` still names the old one.

## Move or rename a project folder

`kdeps rename shop store` gives an agent another name and folder, and [takes its data along](/workflow/rename-agent). It needs a kdeps release after 3.50.0. That release also gets the data of a folder that you moved by hand at the next `kdeps run`.

In 3.50.0 and older, do this: the memory of an agent belongs to its project folder. After you move or rename the folder, run `kdeps knowledge move NAME` in it. `kdeps knowledge move` with no name lists the projects whose folder is gone. See [Move or rename the project folder](/reference/agent-loop/memory#move-or-rename-the-project-folder).

## See also

- [Personal data](/workflow/personal-data) - where it goes, how to hide it, how to delete it
- [Databases](/workflow/databases) - the data that your workflows store
- [Uninstall kdeps](/reference/start/installation#remove-kdeps)
- [Privacy](/privacy)
