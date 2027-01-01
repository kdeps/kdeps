# Vision Model Example

This example demonstrates vision model integration in kdeps, allowing you to analyze images using multimodal LLMs.

## Features

- ✅ Image file upload via multipart form-data
- ✅ Vision model integration (`qwen3.5:4b`)
- ✅ Image analysis with natural language queries
- ✅ JSON structured responses
- ✅ File metadata access

## Prerequisites

None. kdeps downloads the model (3.9 GB) at the first start. The computer needs
8 GB of memory.

## Run Locally

```bash
# From examples/vision directory
kdeps run workflow.yaml --dev

# Or from root
kdeps run examples/vision/workflow.yaml --dev
```

## Test

### Upload Image and Query

```bash
curl -X POST 'http://localhost:16395/api/v1/vision?q=What%20is%20in%20this%20image?' \
  -H "Authorization: Bearer $(kdeps config --token)" \
  -F "file=@image.jpg"
```

### Multiple Images

```bash
curl -X POST 'http://localhost:16395/api/v1/vision?q=Compare%20these%20images' \
  -H "Authorization: Bearer $(kdeps config --token)" \
  -F "file[]=@image1.jpg" \
  -F "file[]=@image2.jpg"
```

### Response

```json
{
  "success": true,
  "data": {
    "query": "What is in this image?",
    "analysis": {
      "description": "A red panda sitting on a branch...",
      "objects": ["panda", "branch", "tree"],
      "scene": "forest"
    },
    "file_info": {
      "filename": "image.jpg",
      "filetype": "image/jpeg"
    }
  }
}
```

## Structure

```
vision/
├── workflow.yaml              # Main workflow configuration
└── resources/
    ├── vision-llm.yaml       # Vision LLM resource
    └── vision-response.yaml  # Response handler
```

## Key Concepts

### Vision Model Configuration

**Files field in ChatConfig**:
```yaml
chat:
  model:
    name: qwen3.5:4b
    timeout: 5m
  context:
    prompt: "{{ get('q') }}"
    files:
      - "{{ info('files') }}"  # the paths of all uploaded images
```

### Other models

Set its name in `model.name`:

- **ministral3** - also sees pictures, and kdeps downloads it
- **gemma3:4b** - a model of Ollama: run `ollama pull gemma3:4b` and add `backend: ollama`

### File Handling

Images can come from:
1. **All uploads**: `"{{ info('files') }}"`
2. **One upload**: `"{{ get('file', 'filepath') }}"`
3. **A file of the project**: its path, such as `images/logo.png`

### Multimodal Content

The LLM executor automatically:
- Loads image files
- Encodes them as base64
- Formats them for the model
- Combines with text prompt

## Example Use Cases

1. **Image Description**: "Describe what you see in this image"
2. **Object Detection**: "List all objects in this image"
3. **Scene Analysis**: "What type of scene is this?"
4. **Image Comparison**: "Compare these two images"
5. **OCR Alternative**: "Extract text from this image"

## Notes

- Vision models work best with clear, specific queries
- Image size affects processing time (larger = slower)
- Supported formats: JPEG, PNG, WebP
- The model gets all images in one question. Some models accept only one
