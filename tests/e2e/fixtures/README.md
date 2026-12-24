# E2E test fixtures

Small, committed sample files used by e2e tests that need real binary
input rather than a workflow-generated one.

- `ocr-sample.png` — a 400x100 PNG reading "KDeps OCR Sample", used by
  `test_features_ocr.sh`'s end-to-end test. Regenerate with:
  ```bash
  magick -size 400x100 xc:white -gravity center -pointsize 28 -fill black \
    -annotate 0 "KDeps OCR Sample" ocr-sample.png
  ```
- `ocr-scan.pdf` - a PDF of two pictures with text ("Invoice 1042", "Page two")
  and no text layer; `ocr-sideways.jpg` - the first one, turned by a quarter.
  Used by `test_ocr_component.sh`.
- `transcribe-sample.mp3` — a ~2s speech clip saying "This is a kdeps
  transcription test.", used by `test_features_transcribe.sh`'s
  API-key-gated end-to-end test. Regenerate with:
  ```bash
  say -o transcribe-sample.aiff "This is a kdeps transcription test."
  ffmpeg -y -i transcribe-sample.aiff -codec:a libmp3lame -qscale:a 4 transcribe-sample.mp3
  rm transcribe-sample.aiff
  ```
- `fake.llamafile` - a shell script that kdeps starts like a llamafile. It
  answers the chat API with "fake model: <text>" (needs python3). Used by
  `test_golden_path.sh` to test a model download and its first answer.
- `fakellamafile/` - the same fake as a Go program. Windows runs a llamafile
  as an `.exe`, not through `sh`, so `test_golden_path.sh` builds and serves it
  on Windows.
- `model_server.py` - serves those files over HTTP. Its mode file selects a
  full download ("ok") or a download that stops halfway ("cut").
