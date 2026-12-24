# Voice Assistant Example

Send a question. The answer is a WAV file with a spoken answer.

```text
POST /api/v1/ask {q} -> answer (chat) -> speak (speak_text_offline) -> respond (apiResponse.file)
```

- `answer` asks the model for one or two short sentences.
- `speak` makes the sound with [espeak-ng](https://github.com/espeak-ng/espeak-ng). It needs no API key and no network.
- `respond` sends the file (`Content-Type: audio/wav`).

## Test

This needs no model and no espeak-ng:

```bash
kdeps test examples/voice-assistant
```

## Run

```bash
kdeps run examples/voice-assistant/workflow.yaml

curl -X POST http://localhost:16405/api/v1/ask \
  -H "Content-Type: application/json" \
  -d '{"q": "What is the capital of France?"}' \
  -o answer.wav
```

If the server asks for a token, add `-H "Authorization: Bearer $KDEPS_API_AUTH_TOKEN"`.

When `espeak-ng` is not installed, kdeps tries to install it with the package manager of the system. To install it yourself: `apt install espeak-ng`, `brew install espeak-ng` or `winget install eSpeak-NG.eSpeak-NG`.

## A natural voice

In `resources/speak.yaml`, use the component `speak_text` and set `ELEVENLABS_API_KEY`:

```yaml
component:
  name: speak_text
  with:
    text: "{{ output('answer').message.content }}"
```

See [Speech components](../../docs/v2/reference/resources/speak.md) for all backends and voices.

## Files

```text
voice-assistant/
├── workflow.yaml        # POST /api/v1/ask; evals
├── testdata/answer.wav  # the sound that the eval uses
└── resources/
    ├── answer.yaml      # the model writes the answer
    ├── speak.yaml       # the voice says it
    └── respond.yaml     # sends the file
```
