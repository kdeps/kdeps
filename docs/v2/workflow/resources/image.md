# Image component

The `generate_image` component makes a picture from a text, with OpenAI or a server of your own. The output is the path of the picture file.

```yaml
# resources/picture.yaml
actionId: picture
name: Make the picture
component:
  name: generate_image            # needs OPENAI_API_KEY
  with:
    prompt: "A red fox in the snow, watercolor"
```

```yaml
# resources/respond.yaml
actionId: respond
flow:
  requires: [picture]
apiResponse:
  file: "{{ get('picture') }}"   # the caller gets the picture
```

The picture is a PNG file in the temporary folder of kdeps, kept for a day. Set `outputFile` to keep it, and `size: 1536x1024` for a wide picture. With no `OPENAI_API_KEY`, the step fails before kdeps sends the text. With no key, run [a server of your own](/reference/resources/image#a-server-of-your-own).

To read a picture, use the [LLM resource](/workflow/resources/llm) with `files:`, or the [OCR components](/workflow/resources/ocr).

## Read next

- [Image component reference](/reference/resources/image) - sizes, quality, formats and your own server
- [API response](/workflow/resources/api-response) - how to answer with a file
