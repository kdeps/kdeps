---
title: Programs that some steps need
description: Which kdeps steps need another program on the computer, such as Python, uv, git, tesseract or ffmpeg, and the command that installs it on Linux, macOS and Windows.
searchWords: requirements prerequisites dependencies install python python3 uv git tesseract espeak whisper ffmpeg pandoc bash winget brew apt not found in PATH no python interpreter found executable file not found
---

# Programs that some steps need

Most steps need only kdeps. Some run another program, and kdeps does not bring it. Install it one time, before you add the step. `kdeps validate` does not tell you that a program is missing: the step fails when it runs.

## Find your step

| Step or tool | Needs |
| :--- | :--- |
| `python`, `browser`, `browser_session`, `computer_use` | [uv](#uv) |
| `read_file`, `write_file`, `edit_file`, `list_files`, `tail_file`, `md5_file`, `file` | [Python 3](#python) |
| `email_send`, `email_read`, `email_update` | [Python 3](#python) |
| `web_search`, `web_scraper`, `wikipedia`, `feed_read`, `hf_search`, `hf_repo_files` | [Python 3](#python) |
| `sql_list_tables`, `sql_describe_table`, `sql_query` | [Python 3](#python) |
| `calculator`, `mcp`, `a2a` | [Python 3](#python) |
| `clipboard_copy` | [Python 3](#python), and [xclip](#clipboard) on Linux |
| `git` | [git](#git) and [Python 3](#python) |
| `bash_exec` | [bash](#bash) on Windows |
| `ocr_image` | [tesseract](#tesseract) |
| `ocr_pdf` | [tesseract](#tesseract) and [uv](#uv) |
| `speak_text_offline` | [espeak-ng](#espeak-ng) |
| `transcribe_audio_offline` | [whisper-cli](#whisper-cli) and a model file |
| `transcribe_audio` | [ffmpeg](#ffmpeg), for some recordings |
| `load_document` | [pandoc](#pandoc), for `.epub` and `.rtf` only |

Each other step needs no program. Some need an account or a server: `kdeps info NAME` says so.

The same is true when a model calls the tool in a chat.

After each install, open a new terminal and start kdeps again. A terminal that was open before does not find the new program. The `brew` commands need [Homebrew](https://brew.sh).

## Python 3 {#python}

::: code-group

```bash [macOS]
xcode-select --install
```

```bash [Ubuntu or Debian]
sudo apt install python3
```

```powershell [Windows (PowerShell)]
winget install Python.Python.3.12
```

:::

Most Linux computers have it already. `kdeps doctor` tells you if it is missing.

The Python that kdeps downloads for PyBot, and the one of uv, are not for these steps.

## uv

[Install uv one time](/workflow/resources/python#install-uv). uv brings its own Python, so these steps do not need Python 3.

## git

::: code-group

```bash [macOS]
xcode-select --install
```

```bash [Ubuntu or Debian]
sudo apt install git
```

```powershell [Windows (PowerShell)]
winget install Git.Git
```

:::

## bash on Windows {#bash}

macOS and Linux have bash. On Windows, install [git](#git): it brings bash, but does not put it where kdeps looks. A kdeps release after 3.50.0 finds it there. For 3.50.0 and older, run this line in the PowerShell window in which you start kdeps:

```powershell
$env:PATH = "C:\Program Files\Git\bin;$env:PATH"
```

For a step of a workflow, [`exec`](/workflow/resources/exec) needs no bash: it runs the command in the shell of Windows.

## tesseract

::: code-group

```bash [macOS]
brew install tesseract
```

```bash [Ubuntu or Debian]
sudo apt install tesseract-ocr
```

```powershell [Windows (PowerShell)]
winget install tesseract-ocr.tesseract
[Environment]::SetEnvironmentVariable('Path', [Environment]::GetEnvironmentVariable('Path','User') + ';C:\Program Files\Tesseract-OCR', 'User')
```

:::

On Windows, the second line lets kdeps find the program: the installer does not do that.

The package has the data for English. For a different language, see [OCR](/reference/resources/ocr#requirements).

## espeak-ng

::: code-group

```bash [macOS]
brew install espeak-ng
```

```bash [Ubuntu or Debian]
sudo apt install espeak-ng
```

```powershell [Windows (PowerShell)]
winget install eSpeak-NG.eSpeak-NG
```

:::

## whisper-cli

::: code-group

```bash [macOS]
brew install whisper-cpp
```

```bash [Ubuntu 26.04]
sudo apt install whisper.cpp
```

```powershell [Windows (PowerShell)]
scoop install whisper-cpp
```

:::

The Windows command needs [Scoop](https://scoop.sh). Ubuntu 24.04 has no package: [build whisper.cpp](https://github.com/ggml-org/whisper.cpp), and put `whisper-cli` in a folder of your `PATH`.

Then download a model file: see [Speech to text](/workflow/resources/transcribe#which-one).

## ffmpeg

::: code-group

```bash [macOS]
brew install ffmpeg
```

```bash [Ubuntu or Debian]
sudo apt install ffmpeg
```

```powershell [Windows (PowerShell)]
winget install Gyan.FFmpeg
```

:::

`transcribe_audio` needs it for a file over 25 MB, and for a format that the service does not read. `transcribe_audio_offline` needs it for each file that is not flac, mp3, ogg or wav, such as `.m4a` or a video.

## pandoc

::: code-group

```bash [macOS]
brew install pandoc
```

```bash [Ubuntu or Debian]
sudo apt install pandoc
```

```powershell [Windows (PowerShell)]
winget install JohnMacFarlane.Pandoc
```

:::

On a Mac, an `.rtf` file needs no pandoc. kdeps reads PDF, Word, Excel and PowerPoint files without it.

## The clipboard on Linux {#clipboard}

```bash
sudo apt install xclip
```

`clipboard_copy` also needs a screen: it does not work on a server.

## Where the agent runs later

| Place | What to do |
| :--- | :--- |
| Docker image of `kdeps build` | It has Python 3 and bash. `kdeps build` adds uv, tesseract and espeak-ng when a step needs them. For another program, such as git, ffmpeg or pandoc, write `osPackages: [git]` under [`deploy.runtime`](/reference/workflow/configuration) |
| Server | Run the command for Ubuntu there. For uv, see [uv on a server](/workflow/resources/python#uv-on-a-server) |
| Another person's computer | Install the program there too, also for a [binary](/deploy/binaries) |

## Read next

- [Find a component](/workflow/components) - each ready-made step, sorted by the task that you have
- [A step needs a program that is not there](/reference/troubleshooting#a-step-needs-a-program) - the messages that you see
