# Inline resources

An inline resource is an action, such as an HTTP request or a shell command, that you write in the `before:` or `after:` list of a step. It runs as a part of that step, so it needs no file of its own.

<div v-pre>

```yaml
# resources/example.yaml
before:
  - component:                     # runs first
      name: http_request
      with:
        method: GET
        url: "https://api.example.com/user/{{ input('user_id') }}"
        timeout: 5s

chat:                              # the main action of the step
  context:
    prompt: "Analyze user: {{ get('_output').data }}"
```

</div>

`get('_output')` is the result of the action that ran just before. Here it is the HTTP response, and `.data` is its JSON body.

Use an inline action for a small part of one step: get a value for it, write a log, send a notification. If another step needs the result, make a step of its own.

## Read next

- [Inline resources reference](/reference/workflow/inline-resources) - every key, option and detail
- [Error handling](/workflow/error-handling) - Handling errors in resources
- [Items](/workflow/items) - Iterating over collections
