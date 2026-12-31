# embedding component

The `embedding` component indexes and searches text in a local SQLite store. It needs no external service.

<div v-pre>

```yaml
# resources/store.yaml
actionId: store
name: Store Document
component:
  name: embedding                   # from the components asset set; a components/embedding/ of your own wins
  with:
    operation: index                # required: index | search | upsert | replace | delete | vectorize | embed_query | rerank
    text: "{{ get('text') }}"       # text to index, search for, upsert or delete
```

</div>

## Find a text again

A second step searches the same store. The search finds the texts that have a word of the query, and puts the texts with the most of its words first:

```yaml
# resources/find.yaml
actionId: find
flow:
  requires: [store]
component:
  name: embedding
  with:
    operation: search
    collection: notes          # the same name in the two steps
    text: "compiled language"
```

```yaml
# resources/response.yaml
flow:
  requires: [find]
apiResponse:
  response:
    best: get('find').results[0]    # the best match, as text
    count: get('find').count        # the number of matches
```

Add `collection: notes` to the `index` step too. With no `collection`, the two steps use the collection `default`. The store is a file on your computer, so it needs no key and no network.

## Put many texts in the store

`documents` takes the list that [`load_document`](/workflow/resources/loader) gives, so one step stores all the parts of a file, a folder or a web page:

<div v-pre>

```yaml
# resources/load.yaml
actionId: load
component:
  name: load_document
  with:
    source: docs/handbook.md
    sections: true
```

```yaml
# resources/fill.yaml
actionId: fill
flow:
  requires: [load]
component:
  name: embedding
  with:
    operation: replace         # the collection has these documents, and no other
    collection: handbook
    documents: "{{ fromJSON(get('load')).documents }}"
```

</div>

Run it again after the handbook changes. `replace` adds what is new and removes the texts that are not in the handbook anymore: `get('fill').added` and `get('fill').removed` have the numbers. A search then never finds an old text. With `operation: upsert`, the old texts stay. A search gives the file of each text in `sources`, and its headings, page or row in `places`. To answer a question from the results, see [Answer from your own documents](/workflow/answer-from-documents).

## Read next

- [embedding component reference](/reference/resources/embedding) - every key, option and detail
- [Search resource](/workflow/resources/search) - search local files and the web
- [LLM resource](/workflow/resources/llm) - use search results as context
