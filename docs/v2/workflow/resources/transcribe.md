---
searchWords: speech to text voice to text audio to text dictation local offline
---

# Speech to text (transcribe components)

Two kdeps components turn audio into text. `transcribe_audio` calls a Whisper API (OpenAI, Groq, or a self-hosted OpenAI-compatible server). `transcribe_audio_offline` runs a local `whisper-cli` binary, with no API key or network.

**Needs:** for `transcribe_audio_offline`, [whisper-cli](/workflow/programs#whisper-cli) and a model file on the computer that runs kdeps. Both need [ffmpeg](/workflow/programs#ffmpeg) for some recordings.

```yaml
# resources/transcribe.yaml
actionId: transcribe
name: Transcribe Audio
component:
  name: transcribe_audio        # needs OPENAI_API_KEY
  with:
    file: meeting.m4a           # any sound or video file
    backend: openai             # openai (default) | groq | local
```

With no account, on your own computer, use the other component:

```yaml
# resources/transcribe.yaml
actionId: transcribe
component:
  name: transcribe_audio_offline   # needs the program whisper-cli
  with:
    file: meeting.m4a
```

## Which one

| Component | Needs | Use it when |
| :--- | :--- | :--- |
| `transcribe_audio` | `OPENAI_API_KEY`, or `GROQ_API_KEY` with `backend: groq`. OpenAI stops `whisper-1` on 2027-02-26; after that, use Groq or the offline component for subtitles | You want no setup, and the audio can go to a provider. Or you run [a server of your own](/reference/resources/transcribe#whisper-api) (`backend: local`). |
| `transcribe_audio_offline` | The `whisper-cli` program and a model file on your computer | The audio must stay on your computer. |

Both take any sound or video file. For a format that the program or the service does not read, such as `.m4a` or a video for `whisper-cli`, and for a recording over 25 MB, kdeps uses [ffmpeg](/workflow/programs#ffmpeg), which you install one time.

kdeps does not install `whisper-cli`. [Install it](/workflow/programs#whisper-cli), and download a model one time:

::: code-group

```bash [macOS or Linux]
mkdir -p ~/.kdeps/models
curl -L -o ~/.kdeps/models/ggml-base.en.bin \
  https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-base.en.bin
```

```powershell [Windows (PowerShell)]
mkdir -Force $HOME\.kdeps\models
curl.exe -L -o $HOME\.kdeps\models\ggml-base.en.bin `
  https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-base.en.bin
```

:::

This model knows only English. For a different language, download `ggml-base.bin` in the same way and set `language`, such as `language: nl`.

## Read the result

The output is the transcript as text:

```yaml
# resources/response.yaml
flow:
  requires: [transcribe]
apiResponse:
  response:
    text: get('transcribe')
```

For the time of each sentence, set `responseFormat: segments`. For subtitles, set `srt` or `vtt`. See [Recordings, transcripts and subtitles](/workflow/recordings).

## Read next

- [Recordings, transcripts and subtitles](/workflow/recordings) - minutes of a meeting, subtitles for a video, transcripts of Zoom and Teams
- [Transcribe components reference](/reference/resources/transcribe) - every key, option and detail
- [Component resource](/agencies/component-resource) - how `component:` calls pass `with:` inputs
- [Speech components](/workflow/resources/speak) - the other direction: text to sound
- [OCR component](/workflow/resources/ocr) - the same pattern for images
