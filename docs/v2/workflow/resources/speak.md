# Speech components

Two kdeps components turn text into a sound file. `speak_text` calls a speech API (ElevenLabs, Groq, or a server of your own). `speak_text_offline` runs `espeak-ng` on your computer, with no API key and no network. The output is the path of the file.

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
  file: "{{ output('speak') }}"   # the caller gets the sound
```

## Read next

- [Speech components reference](/reference/resources/speak) - every backend, voice and option
- [API response](/workflow/resources/api-response) - how to answer with a file
- [Transcribe components](/workflow/resources/transcribe) - the other direction: audio to text
