# Speech components reference

This page lists every field and option. The [overview](/workflow/resources/speak) shows what the components do and a first example.

`speak_text` calls a speech API. `speak_text_offline` runs a local `espeak-ng` binary. Both come from the `components` asset set. Call them with a `component:` resource. You do not install them. In a chat loop, the same jobs are the tools `speak_text` and `speak_text_offline`.

## Speech API

```yaml
actionId: speak
component:
  name: speak_text
  with:
    text: "Your order is on its way."
    backend: elevenlabs           # elevenlabs (default) | groq | local
    format: mp3
```

| Backend | Key | Default model | Default voice | Formats |
|---|---|---|---|---|
| `elevenlabs` | `ELEVENLABS_API_KEY` | `eleven_multilingual_v2` | `JBFqnCBsd6RMkjVDRZzb` | `mp3`, `wav`, `opus` |
| `groq` | `GROQ_API_KEY` | `canopylabs/orpheus-v1-english` | `hannah` | `wav` |
| `local` | `SPEECH_API_KEY` (optional) | `tts-1` | `alloy` | set by your server |

`local` calls `POST {baseURL}/audio/speech`, the path that OpenAI-compatible speech servers use. The default address is `http://localhost:8880/v1`.

We ran two such servers. Kokoro has natural voices and needs no graphics card. LocalAI also has Whisper and an image model:

```bash
docker run -d -p 8880:8880 ghcr.io/remsky/kokoro-fastapi-cpu:latest   # backend: local is sufficient
docker run -d -p 8080:8080 localai/localai:latest-aio-cpu             # also set baseURL
```

With Kokoro, `voice: af_bella` is one of its voices, and `http://localhost:8880/v1/audio/voices` lists them all. For LocalAI, set `baseURL: http://localhost:8080/v1`. It downloads its models at the first start.

There is no `openai` backend, because OpenAI stops its `/audio/speech` models on 2027-01-06.

| Input | Default | Description |
|---|---|---|
| `text` | (required) | Text to say. Groq takes a maximum of 200 characters in one call |
| `backend` | `elevenlabs` | `elevenlabs`, `groq`, or `local` |
| `voice` | per backend | A voice ID (ElevenLabs) or a voice name |
| `model` | per backend | The speech model |
| `format` | `mp3` (Groq: `wav`) | `mp3`, `wav`, or `opus` |
| `outputFile` | a new file | The file to write |
| `baseURL` | per backend | Replaces the base URL of the API (`.../v1`) |

If a key is missing, the step fails before kdeps sends the text. The error names the key.

## Offline with espeak-ng

```yaml
actionId: speak
component:
  name: speak_text_offline
  with:
    text: "Goedemorgen"
    voice: nl
```

The voice sounds like a robot. For a natural voice, use `speak_text`.

| Input | Default | Description |
|---|---|---|
| `text` | (required) | Text to say |
| `voice` | `en` | A language, such as `en`, `en-us`, `de` or `nl`. Add a variant with `+`: `en+f3`. `espeak-ng --voices` lists them |
| `speed` | `160` | Words in a minute |
| `outputFile` | a new file | The WAV file to write |

[espeak-ng](/workflow/programs#espeak-ng) must be on the computer that runs kdeps. When it is missing, a step tries to install it: with Homebrew on a Mac, and with `apt-get` or `apk` on Linux if kdeps runs as root. In all other cases, and in a chat loop, install it yourself.

## Output

Both components return the path of the sound file:

```json
"/tmp/kdeps-media/speak_text-1234.mp3"
```

Without `outputFile`, kdeps writes a new file in the folder `kdeps-media` of the temporary folder. Each time kdeps saves a file there, it removes the files that are older than one day. `kdeps clean` removes them too. To keep a file, set `outputFile`. If a workspace root is set, `outputFile` must be in it.

## Answer with the sound

```yaml
actionId: respond
flow:
  requires: [speak]
apiResponse:
  file: "{{ get('speak') }}"
```

The example `examples/voice-assistant` does this: it takes a question and answers with a spoken answer.

## See also

- [API response reference](/reference/resources/api-response) - `file:`, download names and content types
- [Transcribe components](/workflow/resources/transcribe) - audio to text
- [Component resource](/agencies/component-resource) - how `component:` calls pass `with:` inputs
