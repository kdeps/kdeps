# Media resources

These components turn a media file into text, or text into sound or a picture. OCR, offline
transcription and offline speech need no API key and no network.

| Resource | Input | Reference |
| :--- | :--- | :--- |
| `component: transcribe_audio` | Audio (speech to text via a Whisper API) | [Transcribe](/workflow/resources/transcribe) |
| `component: transcribe_audio_offline` | Audio (speech to text offline via whisper.cpp) | [Transcribe](/workflow/resources/transcribe) |
| `component: ocr_image` | Images (printed or handwritten text via tesseract) | [OCR](/workflow/resources/ocr) |
| `component: ocr_pdf` | Scanned PDFs (with tesseract) | [OCR](/workflow/resources/ocr) |
| `component: speak_text` | Text (to a sound file, with a speech API) | [Speech](/workflow/resources/speak) |
| `component: speak_text_offline` | Text (to a WAV file, with espeak-ng) | [Speech](/workflow/resources/speak) |
| `component: generate_image` | Text (to a picture, with an image model) | [Image](/workflow/resources/image) |

## What each one needs

| Component | Needs |
| :--- | :--- |
| `ocr_image` | [tesseract](/workflow/programs#tesseract) |
| `ocr_pdf` | [tesseract](/workflow/programs#tesseract) and [uv](/workflow/resources/python#install-uv) |
| `speak_text_offline` | [espeak-ng](/workflow/programs#espeak-ng) |
| `transcribe_audio_offline` | [whisper-cli](/workflow/programs#whisper-cli) and a model file |
| `transcribe_audio` | `OPENAI_API_KEY` or `GROQ_API_KEY` |
| Both, for a format that they do not read and for a long recording | [ffmpeg](/workflow/programs#ffmpeg) |
| `speak_text` | `ELEVENLABS_API_KEY` or `GROQ_API_KEY` |
| `generate_image` | `OPENAI_API_KEY`, or an image server of your own |

## See also

- [Recordings, transcripts and subtitles](/workflow/recordings) - minutes of a meeting, and subtitles for a video
- [Pictures and photos](/workflow/pictures) - the size, the date and the place of a photo, and a smaller or converted copy
- [LLM resource](/workflow/resources/llm) - vision models can read images directly in a prompt
- [Image analysis tutorial](/examples/vision) - `files:` on a chat prompt instead of OCR
- [RAG resources](/workflow/resources/rag) - index the extracted text for search
- [Resources overview](/workflow/resources) - all resource types
