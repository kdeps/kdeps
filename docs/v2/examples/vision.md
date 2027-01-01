# Analyze an uploaded image

Build an API that accepts an image upload and a question. The API sends both to
a multimodal LLM and returns a structured description of the image.

A `chat:` resource can attach files to the prompt. A vision model
analyzes an attached image with the text. The default llamafile models read text
only, so this workflow enables Ollama and pulls a multimodal model. A cloud model
with vision also works: set its `backend:` and `name:` below `model:`.

**Needs:** [Ollama](https://ollama.com) installed and running, a multimodal model (`ollama pull llama3.2-vision` or `llava`), and an image file for the test.

## Step 1: create the project

```bash
mkdir image-analyzer
cd image-analyzer
mkdir resources
```

## Step 2: define the route

Create `workflow.yaml`:

```yaml
# workflow.yaml
apiVersion: kdeps.io/v1
kind: Workflow

metadata:
  name: image-analyzer
  version: "1.0.0"
  targetActionId: visionResponse

deploy:
  apiServer:
    portNum: 16395
    routes:
      - path: /api/v1/vision
        methods: [POST]
  runtime:
    installOllama: true                 # only for kdeps build: puts Ollama in the Docker image
```

## Step 3: send the image to the model

Create `resources/vision-llm.yaml`:

<div v-pre>

```yaml
# resources/vision-llm.yaml
actionId: visionLLM
name: Vision LLM
chat:
  model:
    name: llama3.2-vision
    backend: ollama                       # the default local models read text only
  context:
    role: user
    prompt: "{{ get('q') }}"
    files:
      - "{{ get('file', 'filepath') }}"   # the uploaded file, by form field name
  harness:
    output:
      json: true
      keys:
        - description
        - objects
        - scene
```

</div>

`get('file', 'filepath')` returns the path of the file uploaded under the form
field `file`.

## Step 4: return the analysis

Create `resources/vision-response.yaml`:

<div v-pre>

```yaml
# resources/vision-response.yaml
actionId: visionResponse
name: Vision response
flow:
  requires: [visionLLM]
validations:
  methods: [POST]
  routes: [/api/v1/vision]
apiResponse:
  success: true
  response:
    query: "{{ get('q') }}"
    analysis: "{{ get('visionLLM') }}"
    file_info:
      filename: "{{ info('files') }}"
      filetype: "{{ info('filetypes') }}"
```

</div>

## Step 5: validate and run

In PowerShell on Windows, the commands below have a different form: see [On Windows](/examples/#on-windows).

```bash
kdeps validate .
export KDEPS_API_AUTH_TOKEN=dev-token
kdeps run .
```

Send an image and a question as a multipart form:

```bash
curl -X POST http://localhost:16395/api/v1/vision \
  -H "Authorization: Bearer $KDEPS_API_AUTH_TOKEN" \
  -F "q=What is in this picture?" \
  -F "file=@./photo.jpg"
```

Response:

```json
{
  "success": true,
  "data": {
    "query": "What is in this picture?",
    "analysis": {
      "description": "A wooden desk with a laptop, a mug, and a potted plant.",
      "objects": ["laptop", "mug", "plant", "desk"],
      "scene": "indoor workspace"
    },
    "file_info": { "filename": "photo.jpg", "filetype": "image/jpeg" }
  }
}
```

## Next steps

- [LLM resource](/workflow/resources/llm) - vision, files, streaming, tools
- [Data access](/reference/workflow/data-access#the-request-object) - `request.file()`, `filesByType()`
- [LLM backends](/workflow/resources/llm-backends) - Ollama configuration
- [File processor tutorial](/examples/file-processor) - text files instead of images
- [Pictures and photos](/workflow/pictures#give-a-picture-to-a-model) - what kdeps does with a large photo, a photo on its side, BMP and TIFF
