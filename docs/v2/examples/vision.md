# Analyze an uploaded image

Build an API that accepts an image upload and a question. The API sends both to
a multimodal LLM and returns a structured description of the image.

A `chat:` resource can attach files to the prompt. `qwen3.5:4b` sees pictures, and kdeps downloads it (3.9 GB) at the first start. You need no account and no other program.

**Needs:** kdeps, a computer with 8 GB of memory, and an image file for the test.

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
    name: qwen3.5:4b                      # a model that sees pictures
    timeout: 5m                           # a large picture can take longer than the normal 60 seconds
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

On a computer with 4 processor cores and no graphics card, one picture took 15 to 40 seconds, and two pictures in one question took 60 to 80 seconds.

## Other models

| Model | In our test with photos of a cup of coffee and a cat |
| :--- | :--- |
| `qwen3.5:4b` | Right, also for two pictures in one question. 15 to 40 seconds for a picture |
| `ministral3` | Right, also for two pictures. About 35 seconds. The fields of the answer have more nested parts |
| `qwen3.5:2b` (smaller) | Right for one picture, 24 to 58 seconds. Of two pictures, it described only one |
| `gemma3:4b` on Ollama | Right, also for two pictures. 17 to 55 seconds |
| `llava` on Ollama | The main things are right, and it also names things that are not in the picture |

`llama3.2` reads text only.

For a model of [Ollama](https://ollama.com), run `ollama pull gemma3:4b` and name the backend too. Do not use `llama3.2-vision`: Ollama 0.40 does not start it (`unknown model architecture: 'mllama'`).

```yaml
# resources/vision-llm.yaml (part)
chat:
  model:
    name: gemma3:4b
    backend: ollama
    timeout: 5m
```

A cloud model with vision works too: see [LLM backends](/workflow/resources/llm-backends).

To ask about more than one picture, write `files: ["{{ info('files') }}"]`, and send each picture with `-F "file[]=@./photo.jpg"`.

## Next steps

- [LLM resource](/workflow/resources/llm) - vision, files, streaming, tools
- [Data access](/reference/workflow/data-access#the-request-object) - `request.file()`, `filesByType()`
- [LLM backends](/workflow/resources/llm-backends) - cloud models and Ollama
- [File processor tutorial](/examples/file-processor) - text files instead of images
- [Pictures and photos](/workflow/pictures#give-a-picture-to-a-model) - what kdeps does with a large photo, a photo on its side, BMP and TIFF
