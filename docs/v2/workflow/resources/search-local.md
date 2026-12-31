# search_local component

The `search_local` component searches a local directory by content keyword and/or filename glob and returns `{results, count}`.

<div v-pre>

```yaml
# resources/search.yaml
actionId: search
name: Search
component:
  name: search_local              # from the components asset set; a components/search_local/ of your own wins
  with:
    path: /data                           # directory to search; empty searches the working project's folders
    query: "{{ get('query') }}"          # keyword in file contents; query or glob is required
```

</div>

Give `path` in the file. A `path` that comes from a request lets the caller search each folder that the user of kdeps can read, such as `/etc`, unless `KDEPS_WORKSPACE_ROOT` names the folder that steps can use.

## Read the result

Each result is one file, with a line of the file that has the keyword:

```yaml
# resources/response.yaml
flow:
  requires: [search]
apiResponse:
  response:
    count: get('search').count              # the number of files
    first: get('search').results[0].path    # the full path of a file
    line: get('search').results[0].snippet  # the text near the keyword
```

A search that finds nothing is not an error: `count` is 0.

## Read next

- [search_local component reference](/reference/resources/search-local) - every key, option and detail
- [Search resources](/workflow/resources/search) - overview and `web_search`
- [Knowledge](/workflow/agent-loop/knowledge) - the vault graph `graphBoost` reads when `path` is inside the vault
