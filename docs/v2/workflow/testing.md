# Evals: test a workflow

`kdeps test` runs the `evals:` cases declared in `workflow.yaml` against the workflow's own router, in-process, with no port bound.

```text
workflow.yaml (evals:) -> kdeps test -> in-process router -> engine -> assertions + judges
```

```yaml
# workflow.yaml
evals:
  - name: health
    request:
      path: /health
    assert:
      status: 200
```

Run the cases:

```bash
kdeps test                      # every case
kdeps test --run health         # the cases with "health" in the name
kdeps test components/greeter   # the evals of a component
```

## Read next

- [Evals: test a workflow reference](/reference/workflow/testing) - every key, option and detail
- [Validation and control](/workflow/validation) - per-resource request gates
- [Expressions](/workflow/expressions) - expression syntax used inside resources
