---
title: Read a whole website
description: Make an agent that answers from the pages of a website, lists its pages, tells you about new ones, and finds broken links.
searchWords: crawl crawler spider scrape sitemap robots.txt website site pages help center docs knowledge base chatbot broken links dead links 404
---

# Read a whole website

An agent can read all the pages of a website: your help pages, your shop, the documentation of a product. It can then answer questions from them. kdeps finds the pages by itself, and needs no Python package and no other service.

| You want | Use |
|---|---|
| The text of one page | [`load_document`](/workflow/resources/loader#read-a-web-page) |
| The text of all the pages | [`site_read`](#read-the-pages) |
| An agent that answers from a website | [A search index](#answer-from-a-website) |
| Only the addresses of the pages | [`site_pages`](#list-the-pages) |
| A message when there is a new page | [A listener](#watch-for-new-pages) |
| The broken links of your site | [`site_check`](#find-broken-links) |

## Read the pages

```yaml
# resources/site.yaml
actionId: site
component:
  name: site_read
  with:
    url: https://example.com
```

`site_read` starts at `url`. It reads the pages in the sitemap of the site, and the pages that they link to. Each page comes back as Markdown, without the menu, the footer and the notice about cookies:

```json
{
  "count": 2,
  "pages": [
    {"url": "https://example.com/", "title": "Bike Shop", "text": "# Welcome\n\nWe sell bikes."},
    {"url": "https://example.com/returns", "title": "Returns", "text": "# Returns\n\nWithin 45 days."}
  ],
  "more": false,
  "notRead": [
    {"url": "https://example.com/old", "why": "responded with 404 (Not Found)", "on": ["https://example.com/"]}
  ],
  "tryAgain": [],
  "files": ["https://example.com/prices.pdf"]
}
```

| Input | What it does |
|---|---|
| `url` | Where to start. With a folder, such as `https://example.com/docs/`, only the pages in that folder count |
| `limit` | The most pages. The default is 100. `more` is `true` when the site has more |
| `include` | Only the paths that fit one of a list, such as `["/help/*", "/faq"]`. A `*` is any text |
| `exclude` | Leave out the paths that fit one of a list, such as `["/blog/*"]` |
| `files` | `true` also reads the PDF, Word, Excel, PowerPoint and CSV files that the pages link to. Without it, their addresses are in `files` |
| `sections` | `true` gives `documents` for a [search](#answer-from-a-website) in place of the `text` of each page |

| Output | What it has |
|---|---|
| `pages` | `url`, `title`, `description`, `text`, and `modified` when the sitemap has it |
| `notRead` | The addresses that gave no page: why, and the pages with the link in `on` |
| `tryAgain` | The ones that were busy or did not answer. They can be there the next time |

What it does not read:

- Another site. `www.example.com` and `example.com` count as one.
- A page that the `robots.txt` of the site closes to programs. If the site is yours, open it for kdeps with the lines `User-agent: kdeps` and `Allow: /`.
- A page behind a login, and a page that a script in the browser writes. The [`browser`](/workflow/resources/browser) component opens those one at a time.

kdeps asks a site for 4 pages at a time, or for one at a time with a pause when its `robots.txt` has a `Crawl-delay`.

## Answer from a website

A model cannot read a whole site for each question. Put the pages in a [search index](/workflow/resources/embedding) one time, and give the model only the parts that fit the question. This agent has two routes: `/update` reads the site, and `/ask` answers. It uses `harness.output.cite`, which needs a kdeps release after 3.47.0.

<div v-pre>

```yaml
# workflow.yaml
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: site-helper
  version: "1.0.0"
  targetActionId: answer
deploy:
  apiServer:
    portNum: 16395
    routes:
      - path: /update
        methods: [POST]
      - path: /ask
        methods: [POST]
resources:
  - actionId: site
    validations:
      routes: [/update]
    component:
      name: site_read
      with:
        url: https://example.com         # your site
        sections: true                   # a document for each heading of each page
  - actionId: fill
    flow:
      requires: [site]
    validations:
      routes: [/update]
    component:
      name: embedding
      with:
        operation: replace               # new texts in, old texts out
        collection: site
        documents: "{{ get('site').documents }}"
        keep: "{{ get('site').tryAgain }}"
  - actionId: find
    validations:
      routes: [/ask]
      required: [question]
    component:
      name: embedding
      with:
        operation: search
        collection: site
        text: "{{ get('question') }}"
        limit: 4
  - actionId: reply
    flow:
      requires: [find]
    validations:
      routes: [/ask]
    chat:
      model:
        name: ministral3
      context:
        prompt: "{{ get('question') }}"
      harness:
        output:
          cite:                          # an answer from these texts, with its source
            from: "{{ get('find') }}"
            notFound: I cannot find this on our website.
  - actionId: answer
    flow:
      requires: [fill, reply]
    apiResponse:
      response:
        answer: "{{ output('reply')?.answer }}"
        sources: "{{ output('reply')?.sources }}"
        texts: "{{ output('fill')?.count }}"
```

</div>

::: code-group

```bash [macOS or Linux]
kdeps run --dev
export TOKEN=$(kdeps config --token)
curl -X POST localhost:16395/update -H "Authorization: Bearer $TOKEN"
curl -X POST localhost:16395/ask -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" -d '{"question": "How long can I return a bike?"}'
```

```powershell [Windows (PowerShell)]
kdeps run --dev
$TOKEN = kdeps config --token
curl.exe -X POST localhost:16395/update -H "Authorization: Bearer $TOKEN"
'{"question": "How long can I return a bike?"}' | curl.exe -X POST localhost:16395/ask `
  -H "Authorization: Bearer $TOKEN" `
  -H "Content-Type: application/json" --data-binary '@-'
```

:::

- `sources` has the address of the page and the sentence that the answer comes from: see [Answer from your own documents](/workflow/answer-from-documents).
- `replace` keeps the index the same as the site. A page that changed gives its new text, and a page that is gone leaves the index.
- `keep` leaves the texts of the pages that were busy this time.
- If the site does not answer at all, the step fails and the index stays as it is.
- The search is by word. For a search by meaning, give the same `documents` to a [vector store](/workflow/resources/vector-store).

To update the index each night, let cron or another scheduler send the `/update` request.

## List the pages

`site_pages` gives the addresses and no text. With a sitemap it opens only the start page, so it is fast. It has the same `url`, `include`, `exclude` and `limit`:

```yaml
# resources/list.yaml
actionId: list
component:
  name: site_pages
  with:
    url: https://example.com
    include: ["/blog/*"]
```

`get('list').pages` has the `url` of each page, and `modified` from the sitemap. A site without a sitemap is read by its links, and then each page has its `title` and `description`. With `titles: true` the pages of a sitemap have them too, but kdeps opens each page for it. `from` says which of the two it was.

## Watch for new pages

A [listener](/workflow/watch) calls `site_pages` and starts a run for each page that was not there before:

```yaml
# workflow.yaml
deploy:
  input:
    listen:
      - id: news
        poll:
          tool: site_pages
          every: 1h
          with: {url: "https://example.com", include: ["/blog/*"]}
          items: pages
          watch: {id: url}       # add value: modified for the pages that change too
```

In the run, `input('url')` is the address of the page. Read it with `load_document`, and let a chat step write the message.

## Find broken links

```yaml
# resources/check.yaml
actionId: check
component:
  name: site_check
  with:
    url: https://example.com
```

`site_check` reads the pages, and opens each link and each picture on them, also the ones to other sites:

```json
{
  "count": 1,
  "broken": [
    {
      "url": "https://example.com/old",
      "text": "our old prices",
      "status": 404,
      "why": "responded with 404 (Not Found)",
      "on": ["https://example.com/", "https://example.com/bikes"]
    }
  ],
  "notChecked": [],
  "pages": 40,
  "links": 212,
  "more": false
}
```

- `on` has the pages where you can repair the link.
- `notChecked` has the links that can be good for a person: a site that refuses programs or asks for a login.
- `outside: false` checks only the links in the site.
- `url`, `include`, `exclude` and `limit` work as for `site_read`.

## Tools for a model

A model in a [loop](/workflow/agent-loop/) can use the three tools by itself: `tools: [site_pages, load_document]` lets it find the page for a question and read only that one. The text of a whole site is too long for most models, so prefer these two to `site_read` in a chat.

## Read next

- [Embedding component](/workflow/resources/embedding) - the search index
- [Watch for changes](/workflow/watch) - a run when a page changes
- [Markdown and web pages](/workflow/markdown-html) - work with the text of a page
- [Allowed hosts](/reference/workflow/configuration#allowed-hosts) - which sites an agent may read
