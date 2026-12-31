---
searchWords: question answer documents sources citation cite quote reference handbook faq policy manual knowledge base helpdesk rag hallucination made up not found folder pdf
---

# Answer from your own documents

::: info Needs a kdeps release after 3.47.0
`harness.output.cite` is new. Release 3.47.0 does not have this yet. `kdeps --version` shows your release, and `kdeps upgrade --self` installs the newest one.
:::

Your staff handbook, your travel policy and your product manuals have the answers, and people still ask. This page shows how an agent answers from those files, shows the sentence that the answer comes from, and says so when the files do not have the answer.

With only a prompt such as "answer from these texts", a small model also answers when the texts say nothing, and nobody sees where an answer comes from. With `harness.output.cite`, kdeps gives a number to each sentence of your texts, and the model must name the sentence. The quote in the output is a copy of your text, not the words of the model.

| You want | Use |
|---|---|
| Answers from a folder of files | [A folder of documents](#a-folder-of-documents) |
| Answers from one file, such as an upload | [One file](#one-file) |
| Your own text when there is no answer | [`notFound`](#when-there-is-no-answer) |
| To show the sources below the answer | [Show the sources](#show-the-sources) |
| To know which files kdeps did not read | [`notRead`](#files-that-kdeps-did-not-read) |

## A folder of documents

This agent has two routes: `/update` reads the folder `docs`, and `/ask` answers. Put some Markdown, PDF or Word files in `docs`.

<div v-pre>

```yaml
# workflow.yaml
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: helpdesk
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
  - actionId: load
    validations:
      routes: [/update]
    component:
      name: load_document
      with:
        source: docs                     # a folder, with its subfolders
        sections: true                   # a document for each heading
  - actionId: fill
    flow:
      requires: [load]
    validations:
      routes: [/update]
    component:
      name: embedding
      with:
        operation: replace               # new texts in, old texts out
        collection: helpdesk
        documents: "{{ get('load') }}"
  - actionId: find
    validations:
      routes: [/ask]
      required: [question]
    component:
      name: embedding
      with:
        operation: search
        collection: helpdesk
        text: "{{ get('question') }}"
        limit: 6
  - actionId: reply
    flow:
      requires: [find]
    validations:
      routes: [/ask]
    chat:
      model:
        name: ministral3
      context:
        prompt: "{{ get('question') }}"  # only the question
      harness:
        output:
          cite:
            from: "{{ get('find') }}"    # the texts that the search found
            notFound: I cannot find this in our documents. Ask hr@example.com.
  - actionId: answer
    flow:
      requires: [fill, reply]
    apiResponse:
      response:
        reply: "{{ output('reply') }}"
        texts: "{{ output('fill')?.count }}"
```

</div>

::: code-group

```bash [macOS or Linux]
kdeps run --dev
export TOKEN=$(kdeps config --token)
curl -X POST localhost:16395/update -H "Authorization: Bearer $TOKEN"
curl -X POST localhost:16395/ask -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" -d '{"question": "What may a hotel cost in Paris?"}'
```

```powershell [Windows (PowerShell)]
kdeps run --dev
$TOKEN = kdeps config --token
curl.exe -X POST localhost:16395/update -H "Authorization: Bearer $TOKEN"
'{"question": "What may a hotel cost in Paris?"}' | curl.exe -X POST localhost:16395/ask `
  -H "Authorization: Bearer $TOKEN" `
  -H "Content-Type: application/json" --data-binary '@-'
```

:::

The output of the step `reply` is:

```json
{
  "found": true,
  "answer": "A hotel in Paris may cost up to 210 euros a night.",
  "sources": [
    {
      "source": "docs/travel.md",
      "place": "Travel policy (2026) > Hotels",
      "quote": "In London, Paris and Zurich the limit is 210 euros a night.",
      "passage": 1
    }
  ],
  "check": []
}
```

| Key | What it has |
|---|---|
| `found` | `true` when your texts have an answer |
| `answer` | The answer, or your `notFound` text |
| `sources` | One record for each text that the answer comes from: the file or address, the place in it (headings, page, sheet and row), the sentence, and the number of the text in `from` |
| `check` | Numbers in the answer that your texts do not have, with `said` and `reason`. An empty list is good |

After a file in `docs` changes, call `/update` again. To do that each night, see [Schedules](/reference/workflow/input-sources).

## One file

Without `from`, the texts are the files of the chat. A step can answer a question about an upload with no index:

<div v-pre>

```yaml
# resources/reply.yaml
actionId: reply
chat:
  model:
    name: ministral3
  context:
    prompt: "{{ get('question') }}"
    files: [contract.pdf]
  harness:
    output:
      cite:
        note: The texts are the contract of a tenant.
```

</div>

When the texts are too long for the model, kdeps gives it the pieces that have the most words of the question. A file with a table or a scan needs a step first: see [PDF files](/workflow/pdf).

## When there is no answer

`found` is `false`, and `answer` is your `notFound` text. Without `notFound`, `answer` is empty. When the search finds no text at all, kdeps does not call the model.

A next step can use it, for example to keep the question, so that you see what your documents do not have yet:

<div v-pre>

```yaml
# resources/keep.yaml
actionId: keep
flow:
  requires: [reply]
validations:
  skip:
    - output('reply').found
component:
  name: write_file
  with:
    file_path: "questions/{{ uuid() }}.txt"
    content: "{{ get('question') }}"
```

</div>

## Show the sources

This expression gives a Markdown text with the sources below the answer:

<div v-pre>

```yaml
apiResponse:
  response: |
    {{ get('reply').answer }}

    {{ join(map(get('reply').sources, '- ' + #.source + ', ' + #.place + ': "' + #.quote + '"'), "\n") }}
```

</div>

## Files that kdeps did not read

`load_document` goes on when it cannot read a file of a folder, such as a scan or a picture. The output has these files, with the reason: <code v-pre>{{ fromJSON(get('load')).notRead }}</code>. For a scan, read the text with [`ocr_pdf`](/workflow/resources/ocr).

## Test it

In an [eval](/workflow/testing), the mock of the step is the answer. kdeps finds the sentence that says it. An empty mock is a question with no answer:

```yaml
# workflow.yaml
evals:
  - name: an unknown question gets our own text
    request: {method: POST, path: /ask, body: {question: "Can I bring my dog?"}}
    mock:
      reply: ""
    assert:
      status: 200
      body:
        contains: I cannot find this
```

## Which model

We asked 10 questions about 4 short policy files: 5 that the files answer with a rule, such as "Can I use a USB stick?", and 5 that they do not answer. `ministral3` had all 10 right, in 4 to 15 seconds on a computer with 4 processor cores and no graphics card. `llama3.2` is 3 times as fast. It is good at "How many days ...?" and "Who do I call ...?", but it often says that there is no answer to a question for yes or no.

The search is by word. A question in other words than your files, such as "ill" for "sick", can find the wrong texts. Then use a [vector store](/workflow/resources/vector-store): `from` takes its output too.

## Read next

- [LLM resource](/reference/resources/llm#an-answer-with-its-source) - every key of `cite`
- [Read a whole website](/workflow/websites#answer-from-a-website) - the same for the pages of a site
- [RAG resources](/workflow/resources/rag) - the parts: loader, index and search
- [Take data out of documents](/workflow/extract-data) - fields and tables in place of answers
