# Markdown and web pages

A model answers in Markdown: `**bold**`, lists, tables. A browser and an email program show HTML. A web page that your agent reads is HTML, and a model reads Markdown better. A step can change one into the other, and take the parts of a Markdown text as values. You write no Python for this.

| You have | You want | Write |
|---|---|---|
| Markdown, such as the answer of a model | HTML for a web page or an email | `toHTML(text)` |
| Markdown | A whole web page with a title and a style | `toHTML(text, {page: true})` |
| HTML, such as a web page or an email | Markdown for a model | `toMarkdown(html)`, or `toMarkdown(html, 'main')` for a part of the page. `toMarkdown(html, '', address)` writes [each link as a whole address](/workflow/web-addresses#the-links-of-a-page) |
| Markdown | Its values: front matter, title, tables, links, tasks, text without marks | `fromMarkdown(text)` |

## The answer of a model as a web page

This agent asks a model for a report and answers with a web page.

<div v-pre>

```yaml
# resources/text.yaml
actionId: text
chat:
  model:
    name: ministral3
  context:
    prompt: "Write a short report about {{ get('topic') }}. Use Markdown with a title, short paragraphs and a table."
```

```yaml
# resources/page.yaml
actionId: page
flow:
  requires: [text]
apiResponse:
  headers:
    Content-Type: text/html; charset=utf-8
  response: "{{ toHTML(get('text'), {page: true}) }}"
```

</div>

A browser that opens the route shows the report with headings, a table and links. The title of the page is the first heading of the text. To set it yourself, write `toHTML(get('text'), {title: 'Sales in March'})`.

With no `page`, `toHTML` gives only the HTML of the text, to put in a page of your own:

<div v-pre>

```yaml
apiResponse:
  response:
    html: "{{ toHTML(get('text')) }}"
```

</div>

### Show the answer in the web page of your project

The page of a new project (`public/index.html`) shows the Markdown of an answer: headings, lists, tables, code, quotes and links. You do not have to change anything.

The answer of a model is text that you did not write, and a web page or a file that the model read can put words into it. So the page never reads the answer as HTML. Its function `renderMarkdown` makes each element itself and puts the words of the model in as text:

- HTML in the answer, such as `<script>` or `<img>`, shows as it is written.
- A picture (`![a chart](https://...)`) is not loaded. It shows as a link with its text.
- A link opens in a new tab, and only when its address starts with `http`, `https` or `mailto`.

A project that you made with an older kdeps keeps its page. To get the new one, make a new project with `kdeps new` and copy `public/index.html` from it.

To show an answer that your own steps made as HTML, send it with `toHTML` and put it in the page yourself:

<div v-pre>

```yaml
apiResponse:
  success: true
  response:
    answer: get('llm').message.content
    html: "{{ toHTML(get('report')) }}"
```

</div>

`toHTML` leaves out scripts. It keeps pictures, and a browser loads a picture from the address in the text. Use it in a page only for a text from your own steps, or take the pictures out first.

### Save the page as a file

A run in the terminal prints an answer that is not JSON as it is. This writes the page to a file:

```bash
kdeps run workflow.yaml --file notes.md > notes.html
```

The same goes for an answer with `Content-Type: text/csv` or `text/plain`. For a page with its pictures inside, see [`html_write`](#tools-for-a-model).

### What toHTML leaves out

The text of a model or a user can hold HTML. `toHTML` keeps what is safe to show, such as `<br>`, `<sub>` and `<details>`. It leaves out what can run code or change the page: `<script>`, `<style>`, `<iframe>`, forms, `onclick` and links that start with `javascript:`. For a text that you wrote yourself, `toHTML(text, {raw: true})` keeps everything.

`toHTML` reads the Markdown of GitHub: tables, task lists, ~~struck~~ text, addresses as links, and footnotes. Front matter at the top of the text is not in the HTML.

## An answer as an email

An email program shows `**bold**` as it is written. Send the HTML with the text:

<div v-pre>

```yaml
# resources/mail.yaml
actionId: mail
flow:
  requires: [text]
component:
  name: email_send
  with:
    to: ann@example.com
    subject: "{{ fromMarkdown(get('text')).title }}"
    text: "{{ fromMarkdown(get('text')).text }}"
    html: "{{ toHTML(get('text')) }}"
```

</div>

`fromMarkdown(text).text` is the text without marks, for an email program that shows no HTML, for an SMS, or for a step that reads the text aloud.

## A web page for a model

A page as HTML is long: menus, scripts and styles are most of it. `toMarkdown` keeps the headings, lists, tables, links and code, and leaves out scripts, styles, forms and what the page hides.

<div v-pre>

```yaml
# resources/fetch.yaml
actionId: fetch
component:
  name: http_request
  with:
    url: https://example.com/prices
```

```yaml
# resources/answer.yaml
actionId: answer
flow:
  requires: [fetch]
chat:
  model:
    name: ministral3
  context:
    prompt: |
      {{ get('question') }}

      Answer from this page:
      {{ toMarkdown(get('fetch').body, 'main') }}
```

</div>

The second value is a CSS selector: `'main'`, `'article'`, `'#content'`, `'.post'`. Only the elements that match it are in the Markdown, so the menu and the footer are not. Leave it out for the whole page.

This HTML:

```html
<h2>Bikes</h2>
<table>
  <tr><th>Model</th><th>Price</th></tr>
  <tr><td>City</td><td>499</td></tr>
</table>
<p>See <a href="/terms">the <b>terms</b></a>.</p>
```

becomes this Markdown:

```markdown
## Bikes

| Model | Price |
| --- | --- |
| City | 499 |

See [the **terms**](/terms).
```

[`web_scraper`](/workflow/resources/web-scraper) fetches a page and gives its text in one step. Use `toMarkdown` for HTML that you already have: the body of an email, a field of an API, a file. `htmlText(html, selector)` gives the text of an element without Markdown, and `htmlFind(html, selector)` gives elements with their attributes.

## Take values from Markdown

`fromMarkdown` reads a Markdown text into values. This agent reads a note with front matter, a table and a task list:

```markdown
---
title: Sales in March
owner: Ana
---
# Sales

Sales went **up** by 12 %.

| Region | Sales |
|---|---|
| North | 120 |
| South | 80 |

- [x] Send to the board
- [ ] Plan April
```

<div v-pre>

```yaml
# workflow.yaml
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: read-note
  version: "1.0.0"
  targetActionId: answer
resources:
  - actionId: answer
    before:
      - set('note', fromMarkdown(input('fileContent')))
    apiResponse:
      response:
        title: "{{ get('note').title }}"
        owner: "{{ get('note').meta.owner }}"
        total: "{{ sum(get('note').tables[0].rows, float(.Sales)) }}"
        open: "{{ map(filter(get('note').tasks, !.done), .text) }}"
        csv: "{{ toCSV(get('note').tables[0].rows, get('note').tables[0].columns) }}"
```

</div>

```bash
kdeps run workflow.yaml --file note.md
```

```json
{
  "csv": "Region,Sales\nNorth,120\nSouth,80\n",
  "open": ["Plan April"],
  "owner": "Ana",
  "title": "Sales in March",
  "total": 200
}
```

The same works on the answer of a model. Ask the model for a table, and `fromMarkdown(get('text')).tables[0].rows` has its rows.

| Field | What it has |
|---|---|
| `meta` | The values of the front matter: the block between two lines of `---` (YAML) or `+++` (TOML) at the top. An empty object when there is none |
| `body` | The Markdown without the front matter |
| `title` | `title` of the front matter, or the first heading |
| `text` | The text without marks: no stars, no brackets, no addresses of links |
| `headings` | A list of `{level, text}` |
| `sections` | A list of `{level, title, text}`: each heading with the Markdown below it, up to the next heading. Text before the first heading is a section with level 0 |
| `links` | A list of `{text, url}` |
| `images` | A list of `{alt, url}` |
| `tables` | A list of `{columns, rows}`. A row is an object with a value for each column. Every value is a text |
| `tasks` | A list of `{text, done}`: the items of a task list |
| `code` | A list of `{language, text}`: the blocks of code |

To give a model one section at a time, use the sections as [items](/workflow/items): <code v-pre>items: ["{{ fromMarkdown(get('text')).sections }}"]</code>. The step then has the text of each section in <code v-pre>{{ item.text }}</code>.

## Markdown and HTML files for a search

[`load_document`](/workflow/resources/loader) reads the files that an agent answers from. It knows both kinds of file:

- A web page that you saved (`.html`) comes back as Markdown, as `toMarkdown` writes it. The title of the page is in `metadata.title`.
- The front matter of a Markdown file (`.md`) is in `metadata`, and not in the text. `metadata.title` has its title.
- With `sections: true`, you get one document for each heading, with the text below it. A search then finds the part of a handbook that answers a question, and not the whole handbook.

```yaml
# resources/load.yaml
actionId: load
component:
  name: load_document
  with:
    source: docs/handbook.md
    sections: true
```

Each document has the heading and the headings above it:

```json
{
  "content": "## On Windows\n\nUse PowerShell.",
  "metadata": {
    "heading": "On Windows",
    "headings": "Install > On Windows",
    "level": 2,
    "owner": "Ana",
    "source": "docs/handbook.md",
    "title": "Handbook"
  }
}
```

A heading with no text below it gives no document. A folder (`type: directory`) and a zip file read their `.html` and `.md` files in the same way, one document for each file.

`source` can also be the address of a page on the web, such as `https://example.com/returns`. See [Read a web page](/workflow/resources/loader#read-a-web-page).

## Tools for a model

A model in a [loop](/workflow/agent-loop/) has these tools by itself. Each one is also a component for a step.

| Tool | What it does |
|---|---|
| `html_write` | Makes a web page from Markdown: one `.html` file with a title and a style. The picture files that the text names are inside the page |
| `load_document` | Reads a web page as Markdown, from a file or an address, and a Markdown file with its front matter. See [above](#markdown-and-html-files-for-a-search) |
| `web_scraper` | Gets the text of a page on the web |

A page from `html_write` is one file. It opens in any browser, also with no internet, and can go as the attachment of an email. In a step:

<div v-pre>

```yaml
# resources/page.yaml
actionId: page
flow:
  requires: [text]
component:
  name: html_write
  with:
    file_path: out/report.html
    content: "{{ get('text') }}"
    title: Sales in March      # optional
```

</div>

`get('page')` has `file_path`, `title`, `bytes` and `pictures`, the number of pictures inside the page. A picture in the Markdown is a file next to the page, such as `![Sales](chart.png)` for `out/chart.png`. When it is not there, kdeps looks in the folder of the project too. A picture with an address on the web stays a link, and so does a file over 8 MB. `notes` names each picture file that is not inside the page. With `embed: false`, all pictures stay links.

To send the page from a route, give the file to the caller: `apiResponse` with `file: out/report.html` and the header `Content-Disposition: inline`, because kdeps sends an HTML file as a download without it. See [API response](/reference/resources/api-response).

## What to know

- `toMarkdown` writes Markdown for a model or a person to read. It does not put a `\` before a star or a bracket in the text, so the Markdown of a page with such signs can read differently.
- A table with one column is there for the layout of a page. `toMarkdown` gives its cells as paragraphs. A cell that spans columns takes one place.
- A picture in HTML with its data in the address (`data:`) is only its `alt` text in the Markdown.
- A link with no address, or with an address that runs a script, is only its text.
- A front matter block that is not YAML or TOML stays in the text, and `meta` is empty.
- A page that builds its text with JavaScript has almost no text in its HTML. Use the [`browser`](/workflow/resources/browser) component for such a page.

## See also

- [Expression functions](/reference/expression-functions#markdown-and-html) - every function and option
- [Make a report](/workflow/reports) - tables, CSV files and emails
- [PDF files](/workflow/pdf#make-a-pdf) and [Word files](/workflow/office-files#make-a-word-file) - a file from Markdown
- [Web scraper](/workflow/resources/web-scraper) - the text of a web page in one step
