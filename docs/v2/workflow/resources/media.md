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

## See also

- [LLM resource](/workflow/resources/llm) - vision models can read images directly in a prompt
- [Image analysis tutorial](/examples/vision) - `files:` on a chat prompt instead of OCR
- [RAG resources](/workflow/resources/rag) - index the extracted text for search
- [Resources overview](/workflow/resources) - all resource types
