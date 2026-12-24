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
  name: ocr_image                  # from the components asset set; a components/ocr_image/ of your own wins
  with:
    file: /data/scanned-invoice.png  # required
```

For a scanned PDF, use `name: ocr_pdf` and give the PDF as `file`.

## Read next

- [OCR components reference](/reference/resources/ocr) - every key, option and detail
- [Component resource](/agencies/component-resource) - how `component:` calls pass `with:` inputs
- [Transcribe components](/workflow/resources/transcribe) - the equivalent pattern for audio
