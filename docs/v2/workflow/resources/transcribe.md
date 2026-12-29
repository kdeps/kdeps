# Transcribe components

Two kdeps components turn audio into text. `transcribe_audio` calls a Whisper API (OpenAI, Groq, or a self-hosted OpenAI-compatible server). `transcribe_audio_offline` runs a local `whisper-cli` binary, with no API key or network.

```yaml
# resources/transcribe.yaml
actionId: transcribe
name: Transcribe Audio
component:
  name: transcribe_audio        # needs OPENAI_API_KEY
  with:
    file: /data/meeting.mp3     # required, a full path
    backend: openai             # openai (default) | groq | local
```

## Which one

| Component | Needs | Use it when |
| :--- | :--- | :--- |
| `transcribe_audio` | `OPENAI_API_KEY`, or `GROQ_API_KEY` with `backend: groq` | You want no setup, and the audio can go to a provider. |
| `transcribe_audio_offline` | The `whisper-cli` program and a model file on your computer | The audio must stay on your computer. |

kdeps does not install `whisper-cli`. Install it (`brew install whisper-cpp`, or build whisper.cpp) and download a model one time:

```bash
mkdir -p ~/.kdeps/models
curl -L -o ~/.kdeps/models/ggml-base.en.bin \
  https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-base.en.bin
```

This model knows only English. For a different language, see the reference.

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

## Read next

- [Transcribe components reference](/reference/resources/transcribe) - every key, option and detail
- [Component resource](/agencies/component-resource) - how `component:` calls pass `with:` inputs
- [Speech components](/workflow/resources/speak) - the other direction: text to sound
- [OCR component](/workflow/resources/ocr) - the same pattern for images
