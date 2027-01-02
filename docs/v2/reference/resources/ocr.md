# OCR components reference

This page lists every field and option. The [overview](/workflow/resources/ocr) shows what it does and a first example.


The components extract text with [tesseract](https://github.com/tesseract-ocr/tesseract), on your computer and with no API key:

- `ocr_image` reads a picture.
- `ocr_pdf` reads a scanned PDF, page by page.

They come from the `components` asset set. Call them with a `component:` resource. You do not install them. Each is a thin client of the kdeps API tool with the same name.

## Where it runs

The workflow runs these components as steps. In a chat loop, the same tools are `ocr_image` (a [declared exec tool](/reference/agent-loop/tools#declared-exec-tools)) and `ocr_pdf` (a [declared python tool](/reference/agent-loop/tools#declared-python-tools)).

## Requirements

The `tesseract` binary on `PATH` (`apt install tesseract-ocr`, `brew install tesseract`). When it is missing, the component installs it with the package manager of the system (apt-get, apk or brew), and `kdeps build` puts it in the image. On Windows, and in a chat loop, install it yourself: the error names the package.

The package has the data for English. For a different language, install its data: `apt install tesseract-ocr-deu`, `apk add tesseract-ocr-data-deu`, or `brew install tesseract-lang` (all languages). For an image, add the package to [`osPackages`](/reference/advanced-config).

`ocr_pdf` also needs [uv](/workflow/resources/python#install-uv). Its first call installs the Python packages `pypdfium2` and `pillow`, which needs the network.

## Basic usage

```text
component: ocr_image -> POST http://kdeps.api/apis/tools.kdeps.io/v1/tools/ocr_image/call
                    -> tools/ocr_image.yaml exec: tesseract <file> stdout -l <language> --psm <psm> --oem <oem>
                    -> .stdout = the text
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

```yaml
# resources/respond.yaml
actionId: respond
flow:
  requires: [ocr]
apiResponse:
  success: true
  response:
    text: "{{ get('ocr') }}"   # the component output is the extracted text
```

## Inputs of ocr_image

| Input | Default | Description |
|---|---|---|
| `file` | (required) | Path to the image: png, jpg/jpeg, tiff, bmp, gif, webp. For a PDF, use [`ocr_pdf`](#scanned-pdf) |
| `language` | `eng` | tesseract `-l` value, e.g. `deu`, `eng+fra`. Needs the matching `tesseract-ocr-<lang>` data pack |
| `psm` | `1` | Page segmentation mode (`--psm`, `0`-`13`). `1` is fully automatic and also reads a sideways or upside-down picture. `3` is automatic and does not turn the picture. `6` is for one block of text |
| `oem` | `3` | Engine mode (`--oem`, `0`-`3`); `3` uses the engine that is available |

```yaml
component:
  name: ocr_image
  with:
    file: /data/receipt.jpg
    psm: 6   # a single uniform block of text
```

## Scanned PDF

```yaml
# resources/ocr.yaml
actionId: ocr
component:
  name: ocr_pdf
  with:
    file: /data/contract.pdf    # required
    pages: 1-3,7                # default: all
```

| Input | Default | Description |
|---|---|---|
| `file` | (required) | Path to the PDF |
| `language` | `eng` | As for `ocr_image` |
| `pages` | all | Page numbers and ranges, such as `1-3,7` |
| `password` | | Password of an encrypted PDF |
| `dpi` | `300` | Sharpness of the pictures that tesseract reads, `72`-`600`. A higher value can help with small letters, and is slower |

The output is the text of the pages, with an empty line between two pages.

A PDF that a program made (not a scanner) has its text in the file. Read it with [`load_document`](/workflow/resources/loader): this is faster and has no reading errors. If no page has text, `load_document` fails and names `ocr_pdf`.

## Output

The extracted text, as a string:

```json
"kdeps OCR Sample\n"
```

A missing `tesseract` binary fails the call: the API returns `400`, and the component's `failOnError: true` stops the workflow.

## The component itself

`kdeps upgrade components/ocr_image` refreshes it. To change how it runs, copy it into your project's `components/ocr_image/component.yaml` - a local component with the same name wins:

```yaml
# components/ocr_image/component.yaml (as shipped, abridged)
apiVersion: kdeps.io/v1
kind: Component
metadata:
  name: ocr_image
interface:
  inputs:
    - {name: file, type: string, required: true}
    - {name: language, type: string, default: eng}
    - {name: psm, type: integer, default: 1}
    - {name: oem, type: integer, default: 3}
  output: "{{ get('call').body }}"   # the tool returns the text
resources:
  - actionId: call
    httpClient:
      method: POST
      url: http://kdeps.api/apis/tools.kdeps.io/v1/tools/ocr_image/call
      headers: {Content-Type: application/json}
      failOnError: true
      timeout: 60s
      data:
        file: "{{ get('ocr_image.file') }}"
        language: "{{ get('ocr_image.language') }}"
        psm: "{{ get('ocr_image.psm') }}"
        oem: "{{ get('ocr_image.oem') }}"
```

The tesseract command line lives in `tools/ocr_image.yaml`, the same tool the agent loop uses:

```yaml
# assets/tools/ocr_image.yaml (as shipped, abridged)
parameters:
  file: {type: string, required: true}
  language: {type: string, default: eng}
  psm: {type: integer, default: 1}
  oem: {type: integer, default: 3}
exec:
  command: tesseract
  install: tesseract-ocr
  paths: [file]
  args:
    - "{{.args.file}}"
    - stdout
    - "-l"
    - "{{.args.language}}"
    - "--psm"
    - "{{.args.psm}}"
    - "--oem"
    - "{{.args.oem}}"
```

## See also

- [Component resource](/agencies/component-resource) - how `component:` calls pass `with:` inputs
- [Transcribe components](/workflow/resources/transcribe) - the equivalent pattern for audio
- [Resources overview](/workflow/resources) - all resource types
