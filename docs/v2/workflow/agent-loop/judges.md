# Judge panel

A judge panel reviews an answer before the chat returns it. A rejected answer is revised and judged again.

```text
answer -> [judge 1] -> [judge 2] -> [judge 3] -> all approved? -> answer
              |             |             |
              v (tools)     v (tools)     v (tools)
          read files    run tests    search the web
                    any rejected -> revise -> re-judge
```

```yaml
# resources/answer.yaml
chat:
  guardrails:
    judges: auto      # kdeps picks the judges for the task
```

Or write the judges yourself. A judge has `criteria` for a model to check, `graders` that need no model, or both:

```yaml
# resources/notes.yaml
chat:
  guardrails:
    judges:
      - name: version
        criteria: The notes name the version number.
      - name: format
        graders:
          - kind: not_contains     # reject an answer that contains TODO
            pattern: TODO
```

The judges read an answer 2 times at most. After the second rejection, the chat writes one more answer and returns it. No judge read that answer, and the output tells that the judges did not approve it: `get('notes').judges.approved` is `false`.

## Read next

- [Judge panel reference](/reference/agent-loop/judges) - every key, option and detail
- [Agent loop](/workflow/agent-loop/) - overview
