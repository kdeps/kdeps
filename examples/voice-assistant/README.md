# Spoken answers

Ask a question in your browser and hear the answer.

![The page: a question, and a player with the spoken answer](./screenshot.png)

## You need

[espeak-ng](https://github.com/espeak-ng/espeak-ng), which kdeps tries to install for you.

To install it yourself: `apt install espeak-ng`, `brew install espeak-ng` or `winget install eSpeak-NG.eSpeak-NG`.

## Run

```bash
kdeps install voice-assistant
kdeps exec voice-assistant --dev
```

Then open http://localhost:16405. The model (about 1.1 GB) downloads on the first question.

## Use it from a program

```bash
curl -s http://localhost:16405/api/v1/ask \
  -H "Content-Type: application/json" \
  -d '{"q": "What is the capital of France?"}' \
  -o answer.wav
```

The answer is a WAV file. The page cannot hold a token, so `/api/v1/ask` has `public: true` in `workflow.yaml`: anyone who can reach the port can use it. `hostIp: "127.0.0.1"` keeps it on your computer. In a container, set `KDEPS_BIND_HOST=0.0.0.0`.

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
├── workflow.yaml        # the page, POST /api/v1/ask; evals
├── public/index.html    # the page
├── testdata/answer.wav  # the sound that the eval uses
└── resources/
    ├── answer.yaml      # the model writes the answer
    ├── speak.yaml       # the voice says it
    └── respond.yaml     # sends the file
```
