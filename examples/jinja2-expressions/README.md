# Jinja2 Expressions Example

This example demonstrates **Jinja2 preprocessing** in kdeps workflow and resource YAML files.

## Overview

Every workflow and resource YAML file is preprocessed through Jinja2 before parsing. This lets you:

- Use environment variables to conditionally configure your workflow
- Inject environment values at parse time with `{{ env.VAR }}`
- Use Jinja2 conditionals (`{% if %}`) and comments (`{# ... #}`)

kdeps expressions (`{{ get(...) }}`, `{{ upper(get(...)) }}`, `{{ info(...) }}`, etc.) stay as they are until the request. You do not need `{% raw %}` blocks.

## Workflow Structure

```
jinja2-expressions/
├── workflow.yaml.j2       # Workflow with Jinja2 conditionals
└── resources/
    └── response.yaml.j2   # Resource using runtime API + env vars
```

## How It Works

### Environment-driven configuration

```yaml
# workflow.yaml.j2
deploy:
  apiServer:
{% if env.PORT %}
    portNum: {{ env.PORT | int }}
{% else %}
    portNum: 16397
{% endif %}
```

Set `PORT=9000` at run time to override the default port.

### Auto-protected runtime API calls

A `{{ }}` that is not only about `env.NAME` or a name of the template is a kdeps expression:

```yaml
# resources/response.yaml.j2
apiResponse:
  response:
    message: "{{ info('method') }} at {{ info('current_time') }}"
    query: "{{ get('q') }}"
```

`{{ get('q') }}` and `{{ info(...) }}` are **not** evaluated by Jinja2 — they pass through unchanged and are evaluated at runtime.

### Static Jinja2 expressions

`{{ env.NAME }}` is evaluated by Jinja2:

```yaml
# Evaluated by Jinja2 at parse time
description: "{{ env.KDEPS_APP_DESC | default('My API') }}"
```

## Running This Example

```bash
cd examples/jinja2-expressions
kdeps run --dev
```

Override the port via environment variable:

```bash
PORT=9000 kdeps run --dev
```

Test with:

```bash
curl "http://localhost:16397/api/demo?q=hello" \
  -H "Authorization: Bearer $(kdeps config --token)"
```

## Key Concepts

| Syntax | Evaluated by | When |
|--------|-------------|------|
| `{{ env.VAR }}` | Jinja2 | Parse time |
| `{% if env.X %}...{% endif %}` | Jinja2 | Parse time |
| `{# comment #}` | Jinja2 | Parse time (stripped) |
| `{{ get('x') }}` | kdeps runtime | Request time |
| `{{ info('time') }}` | kdeps runtime | Request time |
| `{{ set('k', 'v') }}` | kdeps runtime | Request time |
