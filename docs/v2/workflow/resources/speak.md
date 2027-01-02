# Text to speech (speak components)

Two kdeps components turn text into a sound file. `speak_text` calls a speech API (ElevenLabs, Groq, or a server of your own). `speak_text_offline` runs `espeak-ng` on your computer, with no API key and no network. The output is the path of the file.

**Needs:** [espeak-ng](/workflow/programs#espeak-ng) on the computer that runs kdeps, for `speak_text_offline`. On a Mac with Homebrew, the first call installs it. The image of `kdeps build` has it.

```yaml
# resources/speak.yaml
actionId: speak
name: Say it
component:
  name: speak_text_offline      # or speak_text, with ELEVENLABS_API_KEY
  with:
    text: "Hello from kdeps"    # required
```

```yaml
# resources/respond.yaml
actionId: respond
flow:
  requires: [speak]
apiResponse:
  file: "{{ get('speak') }}"   # the caller gets the sound
```

`speak_text_offline` makes a WAV file. `speak_text` makes an MP3 file by default and needs a key: `ELEVENLABS_API_KEY`, or `GROQ_API_KEY` with `backend: groq`. With no key, run [a server of your own](/reference/resources/speak#speech-api).

kdeps writes the file to its temporary folder and keeps it for a day. Set `outputFile` to keep it in a place of your own.

## Read next

- [Speech components reference](/reference/resources/speak) - every backend, voice and option
- [API response](/workflow/resources/api-response) - how to answer with a file
- [Transcribe components](/workflow/resources/transcribe) - the other direction: audio to text
