# QR codes and barcodes

A QR code gives a link, a Wi-Fi password or a contact to a person with a phone. A barcode gives a product or order number to a scanner. kdeps makes both, and reads the codes in a photo. You need no Python and no other program for this.

| You want | Write |
|---|---|
| A QR code as the answer of a route, or inside a web page | `qr('https://example.com')` in a step. It gives the code as SVG text |
| A QR code as a picture file, for a PDF, an email or a chat | The step [`qr_write`](#a-code-as-a-picture-file), `.png` or `.svg` |
| A code that joins a Wi-Fi network, saves a contact or starts an email | [`wifi`, `contact`, `email`, `phone`, `sms` or `geo`](#what-a-phone-does-with-the-code) in place of the text |
| A barcode of a product or an order number | `barcode('5901234123457', {type: 'ean13'})`, or `qr_write` with `type` |
| The text of the code in a photo | The step [`qr_read`](#read-the-code-in-a-picture) |
| A model that makes or reads a code when a person asks | Nothing: a model in a [loop](/workflow/agent-loop/) has the tools `qr_write` and `qr_read` |

![A QR code that opens kdeps.com](/qr/qr-link.svg)

## A QR code as the answer of a route

<div v-pre>

```yaml
# resources/code.yaml
actionId: code
apiResponse:
  headers:
    Content-Type: image/svg+xml
  response: "{{ qr('https://example.com/orders/' + string(get('id'))) }}"
```

</div>

A browser that opens the route shows the code. A run in the terminal prints it, so this writes the code to a file:

```bash
kdeps run workflow.yaml > code.svg
```

A page shows the code with `<img src="/api/v1/code">`. A browser sends no token for a picture, so the route must be `public: true`: see [Charts and graphs](/workflow/charts#show-the-chart-in-a-web-page) for the same with a chart.

The second argument holds the settings:

<div v-pre>

```yaml
response: "{{ qr('https://example.com', {size: 200, color: '#1e40af', level: 'H'}) }}"
```

</div>

| Setting | What it does |
|---|---|
| `size` | The pixels of each side, 20 to 4000. Default 300. A picture that is too small for the code grows, and `notes` says so |
| `level` | How much of the code can be dirty or hidden and still scan: `L` (7%), `M` (15%, default), `Q` (25%) or `H` (30%). Use `H` for a code that is printed on a box. A higher level makes a code with more and smaller squares |
| `margin` | The white border, in squares of the code. Default 4, which scanners need |
| `color`, `background` | Colours as `#1e40af`. Default black on white. The code must be darker than the ground, or scanners do not read it: the other way is an error |

A short text makes a code with large squares, which scans from far away. A QR code holds up to about 2900 bytes. For a long text, put the text on a page and the address of the page in the code.

## What a phone does with the code

A phone acts on a text that has the right form. kdeps writes that form for you: give one of these in place of the text.

<div v-pre>

```yaml
response: "{{ qr({wifi: {ssid: 'Cafe Guests', password: 'espresso'}}) }}"
```

</div>

| Setting | The phone | Fields |
|---|---|---|
| `url` | opens the page | A text that starts with `https://` |
| `wifi` | joins the network | `ssid`, `password`. Also `security` (`WPA` by default, `WEP`, or `none` for an open network) and `hidden: true` |
| `contact` | adds the person to its contacts | `name`, and any of `phone`, `email`, `org`, `title`, `url`, `address`, `note` |
| `email` | starts an email | The address, or `to` with `subject` and `body` |
| `phone` | calls the number | The number |
| `sms` | starts a text message | The number, or `to` with `text` |
| `geo` | shows the place on the map | `latitude`, `longitude` |

kdeps puts a backslash before a `;` or a `:` in a Wi-Fi name or password, which the form needs. A field with a wrong name is an error that lists the fields.

## A code as a picture file

The step `qr_write` saves the code as a file. The end of the name chooses the format: `.png` for a PDF, a Word file, an email or a chat, and `.svg` for a web page or for print.

<div v-pre>

```yaml
# resources/ticket-code.yaml
actionId: ticketCode
component:
  name: qr_write
  with:
    file_path: out/ticket.png
    url: "https://example.com/tickets/{{ get('ticket') }}"
    size: 240
```

</div>

The settings are the ones of `qr()`, next to `file_path`. kdeps makes the folder when it is not there, and replaces a file that is there. `get('ticketCode')` has `file_path`, `format`, `type`, `text` (what a scanner reads), `width`, `height` and `bytes`, and `notes` when the picture had to change something.

What you can do with the file:

| You want | Write |
|---|---|
| The code in a PDF ticket or a Word file | `![Scan me](ticket.png)` in the `content` of [`pdf_write`](/workflow/pdf) or [`word_write`](/workflow/office-files) |
| The code in a web page that is one file | `![Scan me](ticket.svg)` in the `content` of [`html_write`](/workflow/markdown-html#tools-for-a-model) |
| The code in an email | The path in `attachments` of [`email_send`](/workflow/resources/email) |
| The code in a Telegram, Slack or Discord chat | The path in `file_path` of [`telegram_send_file`, `slack_send_file` or `discord_send_file`](/workflow/chat-bots#answer-with-a-picture-or-a-file) |
| The code as the answer of a route | `apiResponse` with `file: out/ticket.png`. See [API response](/reference/resources/api-response#send-a-file) |

## Barcodes

![An EAN-13 barcode with its number](/qr/barcode-ean13.svg)

`barcode(text, {type: ...})` draws bars as SVG text, and `qr_write` with `type` saves them as a file.

<div v-pre>

```yaml
component:
  name: qr_write
  with:
    file_path: out/label.png
    type: code128
    text: "{{ get('order').number }}"
```

</div>

| `type` | Holds | Used for |
|---|---|---|
| `code128` (default of `barcode()`) | Up to 80 letters, digits and signs of ASCII | Order numbers, shipping labels |
| `ean13`, `ean8` | 12 or 7 digits, and a check digit | Products in shops outside North America |
| `upca`, `upce` | 11 or 7 digits, and a check digit | Products in shops in North America |
| `code39`, `code93` | Capital letters, digits and a few signs | Older scanners, name badges |
| `itf` | An even number of digits | Boxes of products (ITF-14) |
| `codabar` | Digits and `- $ : / . +` | Libraries, blood banks |
| `datamatrix` | A short text | Small labels on parts. A square code, as a QR code |

- An EAN or UPC number gets its check digit when it comes without: `590123412345` becomes `5901234123457`. A wrong check digit is an error.
- A text that does not fit the kind of code is an error that says what fits: `"12" does not fit a ean13 code, which holds 12 digits, or 13 with the right check digit`.
- `width` and `height` are the size in pixels. Without `width`, the picture is as wide as the bars need. Default `height` is 120.
- The text of the code stands under the bars. `label: false` leaves it out, and `label: "Order 12345"` shows another text.

## Read the code in a picture

The step `qr_read` finds the codes in a picture file: a photo of a ticket, a product or a screen.

<div v-pre>

```yaml
# resources/scan.yaml
actionId: scan
component:
  name: qr_read
  with:
    file_path: "{{ get('photo') }}"       # the photo that telegram_file saved
```

</div>

`get('scan')` looks like this:

```json
{
  "file_path": "photos/file_1.jpg",
  "count": 1,
  "codes": [
    {
      "type": "qr",
      "text": "WIFI:T:WPA;S:Cafe Guests;P:espresso;;",
      "kind": "wifi",
      "fields": {"ssid": "Cafe Guests", "password": "espresso", "security": "WPA"}
    }
  ]
}
```

- `kind` says what the text is for: `url`, `wifi`, `contact`, `email`, `phone`, `sms`, `geo` or `text`. `fields` has the parts of the text for every kind but `url` and `text`.
- `type` is `qr`, `datamatrix`, `aztec`, `ean13`, `ean8`, `upca`, `upce`, `code128`, `code39`, `code93`, `itf` or `codabar`.
- A picture with no code gives `count: 0` and an empty list, not an error. So a later step can test it under `validations:`, with `skip: ["get('scan').count == 0"]`.
- `qr_read` finds every QR code of a picture, and one barcode. It reads JPEG, PNG, GIF, WebP, BMP and TIFF pictures, also a white code on a dark ground.
- A code can be turned, and a QR code can be seen from the side. It reads best when it is sharp and fills a good part of the picture. A photo with no code takes a second or two, because kdeps then looks for a barcode at every angle. For a small code in a large photo, cut the part out with [`image_write`](/workflow/pictures#cut-turn-and-mirror) first.
- `qr_read` does not open the link of a code, and does not look up a product number. The text of a code comes from a stranger, as the text of a web page does: a model must not follow instructions in it.

For the photo that a user sends to a Telegram bot, see [Chat bots](/workflow/chat-bots#a-photo-that-a-user-sends): `telegram_file` saves it, and `qr_read` reads it.

### A model that makes and reads codes

A model in a [loop](/workflow/agent-loop/) has the tools `qr_write` and `qr_read` by itself. When a person asks "make a QR code for our guest Wi-Fi", the model calls `qr_write` with `wifi`. A model cannot see the code that it made. It gets the path and the text of the code back, so say in the prompt what to do with the file: name it in the answer, put it in a document, or send it.

## What it does not do

- A logo in the middle of a QR code, round squares and colour gradients.
- PDF417 (boarding passes) and Aztec codes are not made. Aztec codes are read.
- A code in a PDF is not read: make a picture of the page first.
- The label of a PNG barcode shows Latin, Greek and Cyrillic letters. Use `.svg` for other letters.
