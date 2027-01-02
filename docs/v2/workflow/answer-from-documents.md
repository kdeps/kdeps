---
searchWords: read my documents question answer documents sources citation cite quote reference handbook faq policy manual knowledge base helpdesk rag hallucination made up not found folder pdf
---

# Answer from your own documents

An agent can read your documents, such as a staff handbook or a product manual, and answer questions from them. It shows the sentence that the answer comes from, and says so when the files do not have the answer. The quote is a copy of your text, not the words of the model: kdeps gives a number to each sentence, and the model must name the sentence.

## Ask your own files {#a-folder-of-documents}

**You need:** [kdeps](/start/installation), and 3.2 GB of free disk for the model. This ready-made agent has a page for your questions. Make a copy of it and start it:

::: code-group

```bash [macOS or Linux]
kdeps install ask-documents
cp -r ~/.kdeps/agents/ask-documents my-documents
cd my-documents
kdeps run --dev
```

```powershell [Windows (PowerShell)]
kdeps install ask-documents
Copy-Item -Recurse $HOME\.kdeps\agents\ask-documents my-documents
cd my-documents
kdeps run --dev
```

:::

The first start downloads the model. Then open `http://localhost:16409` and select **Ask**. The answer comes from one of the two sample files in the folder `docs`:

<figure class="doc-shot">
  <img src="/demo/ask-documents.webp" alt="The page of the agent. The question is: What may a hotel cost in Paris? The answer is: A hotel in Paris may cost up to 210 euros per night. Below it is the sentence from docs/travel-policy.pdf, page 1: In London, Paris and Zurich the limit is 210 euros a night." width="820" height="294" loading="lazy">
  <figcaption>The answer, and the sentence of the PDF file that it comes from.</figcaption>
</figure>

Now use your own files. Open `docs` from a second terminal, delete the samples, and put your files there:

::: code-group

```bash [macOS]
open my-documents/docs
```

```bash [Linux]
xdg-open my-documents/docs
```

```powershell [Windows (PowerShell)]
explorer my-documents\docs
```

:::

Ask again. You need no restart: kdeps reads the folder for each question.

- **Files:** PDF, Word, Excel, PowerPoint, OpenDocument, Markdown and text files, also in subfolders. The page names each file that kdeps cannot read, such as a scan or an old `.doc`, and says why.
- **Size:** at most about 32 MB of text for all files together. With kdeps 3.50.0 and older, it is about 1 MB, which is about 300 full pages. For more, make one copy of the agent for each subject.
- **Time:** a few seconds for short files. With long files and no graphics card, an answer can take 1 to 2 minutes. To halve that, set `chunkSize: 800` in `resources/load.yaml` and `limit: 4` in `resources/find.yaml`: the model then reads less, and can miss the best sentence more often.
- **Another subject:** you can run [more than one copy](/registry/ready-made#port-and-name).
- **Who can open it:** only this computer. To show it to other people, see [Show your agent](/workflow/share).

### Change how it answers {#tone-and-language}

Open `resources/reply.yaml`. Add a line `note:` at the end, and write your own text after `notFound:`:

<div v-pre>

```yaml
# resources/reply.yaml, the last part
      cite:
        from: "{{ get('find') }}"
        notFound: Ik kan dit niet vinden. Vraag het aan Ann.
        note: Always answer in Dutch. Use short words.
```

</div>

Save the file and ask again. In a test, `ministral3` then gave its answers in Dutch. The quote below the answer stays in the language of your file. Without a language in `note:`, the answer is in the language of the question. If your text has a colon, put it between `"` and `"`.

For another model, another port, or the steps to go back, see [Change a ready-made agent](/registry/ready-made#change-an-example).

## The steps

These are the steps of that agent. To add them to a project of yours, copy them:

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
      - path: /ask
        methods: [POST]
resources:
  - actionId: load
    validations:
      required: [q]
    component:
      name: load_document
      with:
        source: docs                     # a folder, with its subfolders
        sections: true                   # a text for each heading or page
  - actionId: fill
    flow:
      requires: [load]
    component:
      name: embedding
      with:
        operation: replace               # new texts in, old texts out
        collection: documents
        documents: "{{ get('load') }}"
  - actionId: find
    flow:
      requires: [fill]
    component:
      name: embedding
      with:
        operation: search
        collection: documents
        text: "{{ get('q') }}"
        limit: 6
  - actionId: reply
    flow:
      requires: [find]
    chat:
      model:
        name: ministral3
        timeout: 5m
      context:
        prompt: "{{ get('q') }}"         # only the question
      harness:
        output:
          cite:
            from: "{{ get('find') }}"    # the texts that the search found
            notFound: I cannot find this in our documents. Ask hr@example.com.
  - actionId: answer
    flow:
      requires: [reply]
    apiResponse:
      response: "{{ get('reply') }}"
```

</div>

::: code-group

```bash [macOS or Linux]
curl -X POST localhost:16395/ask \
  -H "Authorization: Bearer $(kdeps config --token)" \
  -H "Content-Type: application/json" -d '{"q": "What may a hotel cost in Paris?"}'
```

```powershell [Windows (PowerShell)]
'{"q": "What may a hotel cost in Paris?"}' | curl.exe -X POST localhost:16395/ask `
  -H "Authorization: Bearer $(kdeps config --token)" `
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
      "source": "docs/travel-policy.pdf",
      "place": "page 1",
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

The other parts of this page:

| You want | Use |
|---|---|
| Answers from one file, such as an upload | [One file](#one-file) |
| Your own text when there is no answer | [`notFound`](#when-there-is-no-answer) |
| To show the sources below the answer | [Show the sources](#show-the-sources) |
| To know which files kdeps did not read | [`notRead`](#files-that-kdeps-did-not-read) |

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
    prompt: "{{ get('q') }}"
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
    content: "{{ get('q') }}"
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
    request: {method: POST, path: /ask, body: {q: "Can I bring my dog?"}}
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

- [LLM resource](/reference/resources/llm-output#an-answer-with-its-source) - every key of `cite`
- [Read a whole website](/workflow/websites#answer-from-a-website) - the same for the pages of a site
- [RAG resources](/workflow/resources/rag) - the parts: loader, index and search
- [Take data out of documents](/workflow/extract-data) - fields and tables in place of answers
