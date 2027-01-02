# Spoken answers

Ask a question in your browser and hear the answer.

![The page: a question, and a player with the spoken answer](./screenshot.png)

## You need

- [espeak-ng](https://github.com/espeak-ng/espeak-ng), the program that makes the voice. Install it before the first question: `sudo apt install espeak-ng`, `brew install espeak-ng` or `winget install eSpeak-NG.eSpeak-NG`. Without it, kdeps tries to install it at the first question, which works only as root or with a terminal where it can ask for your password. Else the answer is the error `espeak-ng not found in PATH`.
- 1.1 GB of disk space for the model, and a computer with 4 GB of memory. The model downloads at the first start.
- Speakers or headphones. It needs no microphone, no account and no key: you type the question.

Without a graphics card, an answer takes 1 to 5 seconds.

## Run

```bash
kdeps install voice-assistant
kdeps run voice-assistant --dev
```

When kdeps prints `Server ready!`, open http://localhost:16405.

## Change it

Make a copy, and change the files there:

```bash
cp -r ~/.kdeps/agents/voice-assistant my-voice
cd my-voice
kdeps run --dev
```

- **The tone and the length:** change the text after `prompt:` below `role: system` in `resources/answer.yaml`.
- **Another model:** run `kdeps model ministral3` in the folder. It is slower, and better in other languages than English.

To go back after a change, or for another port, see https://kdeps.com/registry/ready-made#change-an-example.

## Use it from a program

```bash
curl -s http://localhost:16405/api/v1/ask \
  -H "Content-Type: application/json" \
  -d '{"q": "Why is the sky blue?"}' \
  -o answer.wav
```

The answer is a WAV file (`Content-Type: audio/wav`) with a robot voice. The page cannot hold a token, so `/api/v1/ask` has `public: true` in `workflow.yaml`: anyone who can reach the port can use it. `hostIp: "127.0.0.1"` keeps it on your computer. In a container, set `KDEPS_BIND_HOST=0.0.0.0`.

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
