# Image component reference

This page lists every field and option. The [overview](/workflow/resources/image) shows what it does and a first example.

`generate_image` sends a text to an image model and saves the picture. It comes from the `components` asset set. Call it with a `component:` resource. You do not install it. In a chat loop, the same job is the tool `generate_image`, a [declared HTTP tool](/reference/agent-loop/tools#declared-http-tools). Each call costs money at the provider.

## Inputs

| Input | Default | Description |
|---|---|---|
| `prompt` | (required) | What the picture shows |
| `backend` | `openai` | `openai` (with `OPENAI_API_KEY`) or `local` |
| `model` | `gpt-image-2.6-flare` | The image model. `gpt-image-2.6-sunburst` gives the best quality. For `local`, the server chooses when you set no model |
| `size` | `auto` | `1024x1024`, `1536x1024` (wide), `1024x1536` (tall) |
| `quality` | `auto` | `low`, `medium`, `high`. A higher quality takes longer and costs more |
| `background` | `auto` | `transparent` or `opaque`. For `transparent`, use the format `png` or `webp` |
| `format` | `png` | `png`, `jpeg` or `webp`. With `local`, this sets only the name of a new file |
| `outputFile` | a new file | The file to write |
| `baseURL` | per backend | Replaces the base URL of the API (`.../v1`) |

If `OPENAI_API_KEY` is missing, the step fails before kdeps sends the text.

## Output

The path of the picture:

```json
"/tmp/kdeps-media/generate_image-1234.png"
```

Without `outputFile`, kdeps writes a new file in the folder `kdeps-media` of the temporary folder. Each time kdeps saves a file there, it removes the files that are older than one day. `kdeps clean` removes them too. To keep a picture, set `outputFile`. If a workspace root is set, `outputFile` must be in it.

## A server of your own

`backend: local` calls `POST {baseURL}/images/generations`, the images path of the OpenAI API, and asks for the picture as base64. The default address is `http://localhost:8080/v1`. If the server checks a key, set `IMAGE_API_KEY`.

```yaml
component:
  name: generate_image
  with:
    backend: local
    baseURL: http://localhost:8080/v1
    model: stablediffusion
    size: 256x256
    prompt: "A red fox in the snow"
```

This example runs with LocalAI, which downloads its models at the first start:

```bash
docker run -d -p 8080:8080 localai/localai:latest-aio-cpu
```

With 4 processor cores and no graphics card, a picture of 256x256 took a bit more than 2 minutes. The step stops after 5 minutes, so a larger picture can need a graphics card.

## Test without a provider

In an eval, give the step a picture of your project. Nothing is sent, and it costs nothing:

```yaml
evals:
  - name: answers with the picture
    request: {method: POST, path: /api/v1/picture, body: {q: a fox}}
    mock:
      picture: testdata/fox.png
    assert:
      status: 200
```

## See also

- [API response reference](/reference/resources/api-response) - `file:`, download names and content types
- [Speech components](/workflow/resources/speak) - text to sound
- [Component resource](/agencies/component-resource) - how `component:` calls pass `with:` inputs
