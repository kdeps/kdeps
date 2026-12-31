# Recordings, transcripts and subtitles

You have the recording of a meeting, a voice message or a video, and you want what was said: as text, as the minutes of the meeting, or as subtitles. Or you already have the transcript that Zoom or Teams saved. This page shows the steps for each.

| You want | Use |
|---|---|
| The text of a recording | [`transcribe_audio`](#from-a-recording-to-text), or `transcribe_audio_offline` on your own computer |
| What was said when | [`responseFormat: segments`](#with-the-times) |
| Subtitles for a video | [`responseFormat: srt`](#subtitles-for-a-video) or `vtt` |
| The minutes of a meeting | [`transcriptText(segments)`](#the-minutes-of-a-meeting) in the prompt of a chat |
| The text of an `.srt` or `.vtt` file | [`load_document`](#read-the-transcript-of-zoom-or-teams) |
| Subtitles that are too late, or in another language | [`subtitles(segments, 'srt', {shift: -2.5})`](#change-subtitles) |

## From a recording to text

```yaml
# resources/transcribe.yaml
actionId: transcribe
component:
  name: transcribe_audio_offline
  with:
    file: meeting.m4a
```

`output('transcribe')` is the text. This component runs the program `whisper-cli` on your computer, and the recording stays there. `transcribe_audio` sends the recording to OpenAI, Groq or a server of your own. [Transcribe components](/workflow/resources/transcribe) tells which one to take and what to install.

The recording can be any sound or video file: a voice memo of a phone (`.m4a`), a voice message of a chat app, a video. When the program or the service does not read the file, kdeps changes it with [ffmpeg](https://ffmpeg.org) first. Install it one time: `brew install ffmpeg`, `apt install ffmpeg` or `winget install ffmpeg`. In an image that kdeps builds, write `osPackages: [ffmpeg]` under [`deploy.runtime`](/reference/workflow/configuration). Without ffmpeg, a file that needs it stops the step with an error that says so.

A long recording is no problem. OpenAI and Groq take 25 MB in one call. For a larger file, kdeps makes it smaller, cuts it in a silence when that is not enough, sends the parts, and joins the answers.

## With the times

```yaml
# resources/transcribe.yaml
actionId: transcribe
component:
  name: transcribe_audio_offline
  with:
    file: meeting.m4a
    responseFormat: segments
```

`output('transcribe')` is now a list with a record for each sentence. The times are seconds from the start of the recording:

```json
[
  {"start": 0.22, "end": 3.07, "text": "Good morning everyone, welcome to the weekly meeting."},
  {"start": 3.07, "end": 11.4, "text": "First, we talk about the budget."}
]
```

It is a [list of records](/workflow/lists) as any other: `filter(output('transcribe'), .text contains 'budget')` finds each time that somebody said "budget".

A record has a `speaker` when the service gives one. The Whisper models do not tell the speakers apart. The transcript of [Zoom or Teams](#read-the-transcript-of-zoom-or-teams) has the names.

## Subtitles for a video

```yaml
# resources/transcribe.yaml
actionId: transcribe
component:
  name: transcribe_audio_offline
  with:
    file: video.mp4
    responseFormat: srt
```

```yaml
# resources/save.yaml
actionId: save
flow:
  requires: [transcribe]
component:
  name: write_file
  with:
    file_path: video.srt
    content: "{{ output('transcribe') }}"
```

Most video programs and YouTube take an `.srt` file. A `<track>` on a web page needs `vtt`. One subtitle has at most two lines of 42 characters and stays at most 7 seconds.

## The minutes of a meeting

`transcriptText()` writes the list as lines that a person or a model can read, with the time of each:

<div v-pre>

```yaml
# resources/minutes.yaml
actionId: minutes
flow:
  requires: [transcribe]
chat:
  context:
    prompt: |
      Write the minutes of this meeting: the decisions, and who does what before when.
      Put the time of each decision after it, such as [12:40].

      {{ transcriptText(output('transcribe')) }}
```

</div>

The model reads:

```text
[0:00] Good morning everyone, welcome to the weekly meeting.
[0:03] First, we talk about the budget.
```

`transcriptText(segments, {times: false})` leaves the times out. An hour of speech is about 9000 words. For a model with a small context, write the notes of each part first, with `chunk(output('transcribe'), 200)` as the [items](/workflow/items) of the step.

## Read the transcript of Zoom or Teams

Zoom, Teams and Google Meet save a transcript as a `.vtt` file, and a video often comes with an `.srt` file. `load_document` reads what was said, with the names of the speakers and without the times:

```yaml
# resources/meeting.yaml
actionId: meeting
component:
  name: load_document
  with:
    source: meeting.vtt
```

```json
{
  "count": 1,
  "documents": [{
    "content": "Ann Lee: Good morning.\nBo Smith: Hi. The site is ready.",
    "metadata": {"source": "meeting.vtt", "speakers": ["Ann Lee", "Bo Smith"], "start": 1, "end": 82, "time": "0:01"}
  }]
}
```

With `sections: true`, each minute is a document with its own `time`. Put these in a [search index](/workflow/resources/rag), and an answer can say at which time to listen.

For the times of each sentence, read the file in an expression. `transcript()` gives the same list as `responseFormat: segments`:

<div v-pre>

```yaml
# resources/talk.yaml
actionId: talk
before:
  - set('talk', transcript(file('meeting.vtt')))
apiResponse:
  response:
    text: "{{ transcriptText(talk) }}"
    sentences: "{{ totals(talk, 'speaker') }}"   # how many parts each person said
```

</div>

## Change subtitles

`subtitles(segments, format, settings)` writes a list as a subtitle file. The format is `'srt'` or `'vtt'`.

| You want | Write |
|---|---|
| WebVTT from an SRT file | `subtitles(transcript(file('video.srt')), 'vtt')` |
| Subtitles 2.5 seconds earlier | `subtitles(transcript(file('video.srt')), 'srt', {shift: -2.5})` |
| Shorter lines, for a phone | `subtitles(segments, 'srt', {width: 30})` |
| One line at a time | `subtitles(segments, 'srt', {lines: 1})` |

To translate subtitles, let a chat translate each part. Each result has the `start` and the `end` of its part, and the answer in `message.content`:

<div v-pre>

```yaml
# resources/translate.yaml
actionId: translate
flow:
  items: ["{{ transcript(file('video.srt')) }}"]
chat:
  context:
    prompt: "Translate this subtitle to Dutch. Give only the translation: {{ item.text }}"
```

```yaml
# resources/dutch.yaml
actionId: dutch
flow:
  requires: [translate]
before:
  - "set('dutch', map(output('translate'), {start: .start, end: .end, text: .message.content}))"
apiResponse:
  response:
    srt: "{{ subtitles(get('dutch'), 'srt') }}"
```

</div>

## In a chat

An agent with [tools](/workflow/agent-loop/tools) uses `transcribe_audio`, `transcribe_audio_offline` and `load_document` by itself: "What did we decide in ~/Downloads/meeting.vtt?"

## When it does not work

| What you see | Why, and what to do |
|---|---|
| `has to change to wav first ... install ffmpeg` | The file needs ffmpeg, and it is not on this computer |
| `the model ggml-base.bin is not on this computer` | The error has the command that downloads it |
| `the model ... knows only English` | Take the model without `.en` in its name, and set `language` |
| `the answer has no times` | The model gives only text. For segments and subtitles, take a Whisper model |
| Wrong names | Put them in `prompt: Anna Kowalska, Utrecht, kdeps` |
| Many wrong words | Take a larger model, such as `model: small` or `large-v3-turbo` |
| Text that nobody said, at the end | Whisper does this in a long silence. Cut the silence off |

## Read next

- [Transcribe components](/workflow/resources/transcribe) - which one to take, and what to install
- [Transcribe reference](/reference/resources/transcribe) - every input
- [Speech components](/workflow/resources/speak) - from text to sound
- [Chat bots](/workflow/chat-bots) - voice messages of Telegram and other apps
