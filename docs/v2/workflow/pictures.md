---
searchWords: image images picture photo vision see look which model can see images ask about a picture
description: Read the size, the date and the place of a photo, and make a smaller, cut, turned or converted copy of a picture, without Python.
---

# Pictures and photos

People send pictures: a photo of a receipt, a scan, a screenshot, a product photo. Before an agent can use one, it often has to know or change something about the file. Is it too large to send? When and where was the photo taken? Does it lie on its side? An agent can read what a picture file says about itself, and make a changed copy of it. You need no other program for this.

| You want | Use |
|---|---|
| The format, the width and height, and the size of the file | [`image_read`](#read-the-size-the-date-and-the-place) |
| When, where and with which camera a photo was taken | [`image_read`](#read-the-size-the-date-and-the-place) |
| A smaller copy, a thumbnail, or a file under a limit of bytes | [`image_write`](#make-a-smaller-copy) |
| A part of a picture, a turned picture or one without colour | [`image_write`](#cut-turn-and-mirror) |
| A JPEG or PNG of a WebP, BMP or TIFF picture | [`image_write`](#change-the-format) |
| A photo without its date and place, before it goes to other people | [`image_write`](#what-the-copy-does-not-keep) |
| The text in a picture | [`ocr_image`](/workflow/resources/ocr) |
| The QR code or the barcode in a picture | [`qr_read`](/workflow/qr-codes#read-the-code-in-a-picture) |
| A new QR code or barcode | [`qr_write`](/workflow/qr-codes) |
| A model that looks at the picture | [`files:` of a chat](#give-a-picture-to-a-model) |
| A new picture from a description | [`generate_image`](/workflow/resources/image) |

kdeps reads JPEG, PNG, GIF, WebP, BMP and TIFF, and writes all of them but WebP.

## Read the size, the date and the place

```yaml
# resources/photo.yaml
actionId: photo
component:
  name: image_read
  with:
    file_path: uploads/IMG_0412.jpg
```

```json
{
  "file_path": "uploads/IMG_0412.jpg",
  "format": "jpeg",
  "width": 3024,
  "height": 4032,
  "megapixels": 12.19,
  "bytes": 3518220,
  "taken": "2026-12-24T18:30:00+01:00",
  "camera": "Apple iPhone 15",
  "place": {"latitude": 52.375, "longitude": 4.895, "altitude": 3.5}
}
```

A later step reads a value with `get('photo').width` or `get('photo').place.latitude`.

- `width` and `height` are the size as a viewer shows the picture. A phone that is held upright writes the picture on its side and adds a note that says so. kdeps reads the note, so a photo that you see as upright is higher than wide here too.
- `taken` is the time on the clock of the camera. It has the offset from UTC (`+01:00`) only when the file has it.
- `taken`, `camera` and `place` are there only when the file has them. A screenshot has none. Many chat apps take them away when they send a photo.
- `frames` is the number of pictures of a GIF that moves.

This step answers only for photos of this year:

<div v-pre>

```yaml
# resources/answer.yaml (part)
validations:
  skip:
    - "!((get('photo').taken ?? '') startsWith formatDate(now(), 'YYYY'))"
```

</div>

## Make a smaller copy

`width` and `height` are a box that the picture must fit in. The picture keeps its shape. Give one of them or both.

```yaml
# resources/small.yaml
actionId: small
component:
  name: image_write
  with:
    file_path: out/small.jpg          # the new file
    source: uploads/IMG_0412.jpg      # the picture to start from
    width: 1600
    height: 1600
```

```json
{
  "file_path": "out/small.jpg",
  "format": "jpeg",
  "width": 1200,
  "height": 1600,
  "bytes": 412034,
  "from": {"format": "jpeg", "width": 3024, "height": 4032, "bytes": 3518220},
  "notes": ["The new file does not have the notes of the camera: the date, the camera and the place."]
}
```

| Input | What it does |
|---|---|
| `width`, `height` | The most pixels from left to right, and from top to bottom. A picture is never made larger |
| `cover: true` | With `width` and `height`: the new picture has that size exactly. kdeps cuts what sticks out on two sides. For a thumbnail |
| `max_bytes` | The most bytes of the new file. kdeps lowers the quality of a JPEG, and then makes the picture smaller, until the file fits |
| `quality` | For JPEG, 1 to 100. The default is 85 |

A square thumbnail of 300 pixels:

```yaml
with:
  file_path: out/thumb.jpg
  source: uploads/IMG_0412.jpg
  width: 300
  height: 300
  cover: true
```

A file of at most 5 MB, for a service with that limit:

```yaml
with:
  file_path: out/upload.jpg
  source: uploads/IMG_0412.jpg
  max_bytes: 5000000
```

`file_path` can be the source itself. Then the new picture replaces the old one. kdeps makes the folder of the new file when it is not there.

## Cut, turn and mirror

```yaml
with:
  file_path: out/total.png
  source: scans/receipt.png
  crop: {left: 0, top: 1800, width: 1240, height: 400}   # the part to keep, in pixels
  rotate: 90                                             # clockwise: 90, 180 or 270
  grayscale: true
```

| Input | What it does |
|---|---|
| `crop` | The part to keep. `left` and `top` count from the top left corner of the upright picture |
| `rotate` | Turns the picture clockwise: `90`, `180` or `270` |
| `flip` | `horizontal`: left and right change places. `vertical`: top and bottom |
| `grayscale: true` | Takes the colour away |

The steps happen in this order: `crop`, `rotate`, `flip`, then the size.

A photo that a phone wrote on its side comes out upright, in every program. You do not need `rotate` for that.

## Change the format

The end of `file_path` chooses the format: `.jpg`, `.png`, `.gif`, `.bmp` or `.tiff`. For a name without such an end, give `format`.

```yaml
with:
  file_path: out/scan.png
  source: scans/page-1.tiff
```

- JPEG has no transparent pixels. They become white.
- A GIF has 256 colours. A photo looks better as JPEG or PNG.
- Of a GIF that moves, the new file has the first picture.
- kdeps reads WebP and does not write it.
- kdeps does not read HEIC, the format of the photos of an iPhone, or AVIF. An iPhone sends JPEG when "Most Compatible" is set in Settings, Camera, Formats.

## What the copy does not keep

The new file does not have the notes of the camera: the date, the camera and the place. That is what you want before a photo goes to other people, because the place of a photo is often a home address. To take the notes away and change nothing else, give only `file_path` and `source`:

```yaml
with:
  file_path: public/photo.jpg
  source: uploads/IMG_0412.jpg
```

Read the notes with `image_read` first when a later step needs them.

## Give a picture to a model

A model with vision looks at a picture that is in `files:` of a chat. The [Image analysis](/examples/vision) example shows a whole agent.

<div v-pre>

```yaml
# resources/look.yaml
actionId: look
chat:
  model: {name: qwen3.5:4b, timeout: 5m}
  context:
    prompt: What is the total on this receipt?
    files:
      - "{{ get('file', 'filepath') }}"
```

</div>

`qwen3.5:4b` sees pictures, and kdeps downloads it at the first start (3.9 GB). `llama3.2` reads text only. [Image analysis](/examples/vision#other-models) compares models. A hosted model with vision works too.

The services of models take JPEG, PNG, GIF and WebP, and each has a limit for the size of a picture. kdeps sends a picture that they take as it is. It changes the others, so that you do not have to:

| The picture | What the model gets |
|---|---|
| JPEG, PNG, GIF or WebP, upright, at most 3.7 MB and 8000 pixels a side | The file as it is |
| A photo that a phone wrote on its side | An upright JPEG. The services do not read the note of the phone, so the model would see the picture on its side |
| BMP or TIFF | A PNG, or a JPEG when the PNG would be too large |
| Larger than 3.7 MB or 8000 pixels a side | A smaller file: a JPEG of lower quality, and then a picture of fewer pixels |
| HEIC or AVIF | An error that names the format. For an upload, the caller gets `400` |

A file that kdeps changes goes to the model without the notes of the camera. A file that goes as it is has them, with the place of the photo. To never send them, make a copy with [`image_write`](#what-the-copy-does-not-keep) first and give that to the chat.

A model counts tokens for the pixels of a picture. To pay less and wait less, make the picture smaller first:

<div v-pre>

```yaml
# resources/small.yaml
actionId: small
component:
  name: image_write
  with:
    file_path: work/small.jpg
    source: "{{ get('file', 'filepath') }}"
    width: 1024
    height: 1024
```

</div>

Then the chat has `files: [work/small.jpg]` and `flow: {requires: [small]}`.

## Tools for a model

A model in an [agent loop](/workflow/agent-loop/) has the same two as tools: `image_read` and `image_write`. They are always on. With them, a model can answer "which of these photos are from December?" or "make the scans small enough to email". The tools do not show the picture to the model. `read_file` and `load_document` name them when a model tries to read a picture as text.

## Limits

| Limit | Value |
|---|---|
| The largest file | 256 MiB |
| The largest picture | 100 million pixels |
| Formats that are read | JPEG, PNG, GIF, WebP, BMP, TIFF |
| Formats that are written | JPEG, PNG, GIF, BMP, TIFF |
