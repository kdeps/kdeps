# Spoken answers

Ask a question and get the answer back as a sound file.

![A question goes in, and the answer comes back as a WAV sound file](./screenshot.png)

## You need

[espeak-ng](https://github.com/espeak-ng/espeak-ng), which kdeps tries to install for you.

To install it yourself: `apt install espeak-ng`, `brew install espeak-ng` or `winget install eSpeak-NG.eSpeak-NG`.

## Run

```bash
kdeps install voice-assistant
kdeps exec voice-assistant --dev
```

## Try it

In another terminal:

```bash
curl -s http://localhost:16405/api/v1/ask \
  -H "Authorization: Bearer $(kdeps config --token)" \
  -H "Content-Type: application/json" \
  -d '{"q": "What is the capital of France?"}' \
  -o answer.wav

file answer.wav
```

Then play `answer.wav`. The model (about 1.1 GB) downloads on the first request.

## Test

This needs no model and no espeak-ng. In a clone of this repository:

```bash
kdeps test examples/voice-assistant
```

## How it works

```text
POST /api/v1/ask {q} -> answer (chat) -> speak (speak_text_offline) -> respond (apiResponse.file)
```

- `answer` asks the model for one or two short sentences.
- `speak` makes the sound with espeak-ng. It needs no API key and no network.
- `respond` sends the file (`Content-Type: audio/wav`).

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
