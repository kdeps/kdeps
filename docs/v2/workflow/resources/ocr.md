# OCR components

The `ocr_image` component extracts text from an image, and `ocr_pdf` from a scanned PDF. Both use [tesseract](https://github.com/tesseract-ocr/tesseract) on your computer, with no API key.

```text
image -> tesseract (local) -> text
```

```yaml
# resources/ocr.yaml
actionId: ocr
name: Extract Text
component:
  name: ocr_image
  with:
    file: /data/scanned-invoice.png  # required, a full path
```

For a scanned PDF, use `name: ocr_pdf` and give the PDF as `file`. `pages: 1-3,7` reads only those pages.

You do not have to install tesseract on Linux or macOS. When it is missing, the first call installs it with the package manager of the system (apt-get, apk or brew). On Windows, install it yourself. `ocr_pdf` also needs [uv](/workflow/resources/python#install-uv).

## Read the result

The output is the text of the picture:

```yaml
# resources/response.yaml
flow:
  requires: [ocr]
apiResponse:
  response:
    text: get('ocr')        # "Invoice 1234 total 56"
```

A file that is not a picture fails the step with `is not a picture that tesseract can read`. The package has the data for English. For a different language, set `language` and install the data: see the reference.

## Read next

- [OCR components reference](/reference/resources/ocr) - every key, option and detail
- [Component resource](/agencies/component-resource) - how `component:` calls pass `with:` inputs
- [Transcribe components](/workflow/resources/transcribe) - the equivalent pattern for audio
