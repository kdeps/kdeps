# Ask your documents

A page that answers questions from your PDF, Word and other files. It shows the sentence that the answer comes from, and says so when your files do not have the answer. Nothing leaves your computer.

![The page: a question about hotels, the answer, and the sentence of the travel policy that it comes from](./screenshot.png)

## You need

3.2 GB of disk space for the model, and a computer with 8 GB of memory. The model downloads at the first start.

Without a graphics card, an answer takes 4 to 20 seconds with short files, and up to 2 minutes with long ones.

## Run

```bash
kdeps install ask-documents
cp -r ~/.kdeps/agents/ask-documents my-documents
cd my-documents
kdeps run --dev
```

Then open http://localhost:16409 and select **Ask**.

## Your own files

The folder `docs` has two sample files. Delete them, put your files there, and ask again. You need no restart. The page names each file that kdeps cannot read, such as a scan.

All files together can have about 1 MB of text, which is about 300 full pages.

More on https://kdeps.com/workflow/answer-from-documents.

## Change it

- **The language or the tone:** add a line `note: Always answer in Dutch.` at the end of `resources/reply.yaml`, below `notFound:` and in the same column.
- **The text when there is no answer:** change `notFound:` in the same file.
- **Another model:** run `kdeps model llama3.2` for faster answers. It finds fewer of them.
- **Another port, two copies, or back to the original:** see https://kdeps.com/registry/ready-made#change-an-example.

## Use it from a program

```bash
curl -s http://localhost:16409/ask \
  -H "Content-Type: application/json" \
  -d '{"q": "What may a hotel cost in Paris?"}'
```

The page cannot hold a token, so `/ask` has `public: true` in `workflow.yaml`. `hostIp: "127.0.0.1"` keeps it on your computer. In a container, set `KDEPS_BIND_HOST=0.0.0.0`.

## Test

This needs no model and uses the sample files. In a clone of this repository:

```bash
kdeps test examples/ask-documents
```

## How it works

1. **load** -- reads the files in `docs`
2. **fill** -- puts the texts in a search index on your computer (SQLite)
3. **find** -- finds the texts with the words of the question
4. **reply** -- the model answers, and names the sentence that says it
5. **response** -- gives the answer, the sentence and its file to the page
