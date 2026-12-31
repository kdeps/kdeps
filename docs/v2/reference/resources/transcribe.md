# Transcribe components reference

This page lists every field and option. The [overview](/workflow/resources/transcribe) shows what it does and a first example.


Two kdeps components turn audio into text. `transcribe_audio` calls a Whisper API (OpenAI, Groq, or a self-hosted OpenAI-compatible server). `transcribe_audio_offline` runs a local `whisper-cli` binary, with no API key or network. Both come from the `components` asset set. Call them with a `component:` resource, no install step. Each is a thin client over the kdeps API tool of the same name.

## Where it runs

The workflow runs these components as steps. In a chat loop, the same jobs are the tools `transcribe_audio` (a [declared HTTP tool](/reference/agent-loop/tools#declared-http-tools)) and `transcribe_audio_offline` (a [declared exec tool](/reference/agent-loop/tools#declared-exec-tools)). The components call the same two routes.

## How it runs

```d2
direction: right
apiCall: "component: transcribe_audio" {shape: oval}
pick: "backend?" {shape: diamond}
api: "POST /tools/transcribe_audio/call\nfile + backend + model"
offlineCall: "component: transcribe_audio_offline" {shape: oval}
cli: "POST /tools/transcribe_audio_offline/call\n-> exec whisper-cli\n-m model -f file -l lang"
apiCall -> pick
pick -> api: "openai | groq | local"
offlineCall -> cli
```

Each component is one resource that posts to its tool route. The API tool picks the endpoint from `backend`. The offline tool runs `whisper-cli`.

## Whisper API

```yaml
# resources/transcribe.yaml
actionId: transcribe
name: Transcribe Audio
component:
  name: transcribe_audio        # from the components asset set; a components/transcribe_audio/ of your own wins
  with:
    file: /data/meeting.mp3     # required
    backend: openai             # openai (default) | groq | local
```

```yaml
# resources/respond.yaml
actionId: respond
flow:
  requires: [transcribe]
apiResponse:
  success: true
  response:
    text: "{{ get('transcribe') }}"   # the transcript
```

The API key comes from `OPENAI_API_KEY` (openai) or `GROQ_API_KEY` (groq). `local` sends `OPENAI_API_KEY` if you set it, because some self-hosted servers check it. The server at `baseURL` then gets your OpenAI key: with a `baseURL` on a machine that is not yours, run the step without that variable. Otherwise, it sends no key. A non-2xx answer fails the resource with the status and body. If a key is missing, the step fails before kdeps sends the audio.

| Input | Default | Description |
|---|---|---|
| `file` | (required) | Audio/video file: mp3, mp4, mpeg, mpga, m4a, wav, webm |
| `backend` | `openai` | `openai`, `groq`, or `local` |
| `model` | see below | The transcription model |
| `baseURL` | per backend | Overrides the API base URL (`.../v1`) |
| `language` | auto-detect | ISO-639-1 code |
| `prompt` | | Spelling hints for names and terms |
| `responseFormat` | `text` | `text`, `json`, `verbose_json`, `srt`, `vtt` |
| `temperature` | | 0-1 |

| Backend | Default model | Default address |
|---|---|---|
| `openai` | `gpt-transcribe`; `whisper-1` for `srt`, `vtt` and `verbose_json` | `https://api.openai.com/v1` |
| `groq` | `whisper-large-v3-turbo` | `https://api.groq.com/openai/v1` |
| `local` | `whisper-1` | `http://localhost:8080/v1` |

OpenAI stops `whisper-1` on 2027-02-26. After that date, the `openai` backend cannot make subtitles (`srt`, `vtt`) or segments (`verbose_json`). Use `local`, or a Groq model for `verbose_json`.

## Offline with whisper.cpp

```yaml
component:
  name: transcribe_audio_offline
  with:
    file: /data/meeting.wav     # whisper-cli takes flac, mp3, ogg, wav
    language: en                # default en
    # modelPath: /models/ggml-small.en.bin   # default: <models dir>/ggml-base.en.bin
```

`whisper-cli` must be on `PATH` (`brew install whisper-cpp`, or build whisper.cpp). kdeps does not install it. When it is missing, the step fails and the error names it. The model must already be at `modelPath`, or at `ggml-base.en.bin` in the models directory (`$KDEPS_MODELS_DIR`, default `~/.kdeps/models`). Download it one time (142 MB):

```bash
mkdir -p ~/.kdeps/models
curl -L -o ~/.kdeps/models/ggml-base.en.bin \
  https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-base.en.bin
```

The model `ggml-base.en.bin` knows only English. For a different language, download `ggml-base.bin` and set `modelPath`.

| Input | Default | Description |
|---|---|---|
| `file` | (required) | Audio file: flac, mp3, ogg, wav |
| `language` | `en` | ISO-639-1 code |
| `modelPath` | `<models dir>/ggml-base.en.bin` | Absolute path to a GGML model file |

## Output

Both components return the transcript as a string:

```json
"the meeting transcript\n"
```

A missing `whisper-cli`, model file, or API key fails the resource with the reason in the error body.

## How it is built

`transcribe_audio` is one resource that posts the inputs to its tool route:

<div v-pre>

```yaml
# assets/components/transcribe_audio/component.yaml (excerpt)
interface:
  inputs:
    - {name: file, type: string, required: true}
    - {name: backend, type: string, default: openai}
    # model, language, baseURL, prompt, responseFormat, temperature
  output: "{{ get('call').body }}"   # the transcript
resources:
  - actionId: call
    httpClient:
      method: POST
      url: http://kdeps.api/apis/tools.kdeps.io/v1/tools/transcribe_audio/call
      headers: {Content-Type: application/json}
      timeout: 300s
      failOnError: true
      data:
        file: "{{ get('transcribe_audio.file') }}"
        backend: "{{ get('transcribe_audio.backend') }}"
```

</div>

`transcribe_audio_offline` has the same shape and posts `{file, language, modelPath}` to `transcribe_audio_offline`. Copy `components/transcribe_audio/` or `components/transcribe_audio_offline/` into your project to change the backend set or the model source.

## See also

- [Component resource](/agencies/component-resource) - how `component:` calls pass `with:` inputs
- [Speech components](/workflow/resources/speak) - the other direction: text to sound
- [OCR component](/workflow/resources/ocr) - the same pattern for images
- [Resources overview](/workflow/resources) - all resource types
