# Jinja2 templates reference

This page lists every field and option. The [overview](/workflow/templates) shows what it does and a first example.


kdeps uses [Jinja2](https://jinja.palletsprojects.com/)-compatible templates (with [gonja](https://github.com/nikolalohinski/gonja)). A template changes a YAML file when kdeps reads it, before there is a request. Use one to:

- Put values of the environment or of `.env` in the file
- Include or leave out a part of the file
- Repeat a part of the file for each item of a list
- Share a part between files

```yaml
# workflow.yaml
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: my-api
  version: "1.0.0"
  targetActionId: response
deploy:
  apiServer:
    portNum: {{ env.PORT | default(8080) }}
```

`PORT=9000 kdeps run` starts this workflow on port 9000. kdeps reads the variables of `.env` first, so `PORT=9000` in `.env` does the same.

## Templates and expressions

Templates and [expressions](/workflow/expressions) both use <code v-pre>{{ }}</code>. The names inside decide which one it is:

| In the <code v-pre>{{ }}</code> | What it is | When it runs |
|---|---|---|
| Only `env.NAME` | Template | When kdeps reads the file |
| Only names that the file makes with `set`, `for`, `macro` or `import` | Template | When kdeps reads the file |
| All else, such as <code v-pre>{{ get('q') }}</code>, <code v-pre>{{ upper(get('q')) }}</code> or <code v-pre>{{ env('NAME') }}</code> | Expression | At each request |

Both work in the same file. An expression needs quotes around it in YAML. A template does not:

```yaml
# resources/fetch.yaml
actionId: fetch
component:
  name: http_request
  with:
    method: GET
    url: "{{ get('url') }}"                    # expression: the url of the request
    timeout: {{ env.FETCH_TIMEOUT | default(30) }}  # template: the same for each request
{% if env.FETCH_TRACE == 'on' %}
    headers:
      X-Request-ID: "{{ info('request_id') }}"
{% endif %}
```

A <code v-pre>{% %}</code> tag cannot use values of a request: `{% if get('q') %}` is an error. Use [validations](/workflow/validation) or [conditions](/workflow/execution-flow) for them.

An expression can also use `env.NAME`, as in <code v-pre>{{ upper(env.NAME) }}</code>. It is the same as `env('NAME')`: kdeps reads the variable at the request.

## Values

`env` holds the variables of the environment. Each value is a text.

```jinja
portNum: {{ env.PORT | default(8080) }}         {# a number: no quotes #}
description: "{{ env.ABOUT }}"                  {# a text: quotes #}
timeout: {{ env.TIMEOUT | default(30, true) }}  {# also for TIMEOUT= with no value #}
```

Put quotes around a text. kdeps then escapes the characters in the value that YAML would read, such as `"` and `\`.

A variable that is not set gives an empty text. `kdeps validate` and `kdeps run` warn about each one that has no default, with its file and line. There is no warning for a variable that is inside an <code v-pre>{% if %}</code>.

## Docker and Kubernetes

A template runs again in the container, with the variables of the container. `kdeps bundle package` and `kdeps export k8s` list them for you:

| In the template | `docker-compose.yml` | Kubernetes |
|---|---|---|
| <code v-pre>{{ env.REGION }}</code> | Stops with a message when `REGION` is not set | A required key of the Secret `NAME-env` |
| <code v-pre>{{ env.REGION \| default('eu') }}</code>, or only in <code v-pre>{% %}</code> | Passes `REGION` when it is set | An optional key of the Secret `NAME-env` |

A name under `runtime.env` has its value there, and gets no line. `docker-compose.yml` maps the port that the workflow had when you made the file. If you change the port with a variable, change `ports:` too.

## Conditions

```jinja
{% if env.DEBUG == 'true' %}
logLevel: debug
{% else %}
logLevel: info
{% endif %}
```

## Loops

The `split` filter makes a list of a text. It drops spaces around the items, and empty items:

```yaml
# LANGUAGES=en,nl,de
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: greetings
  version: "1.0.0"
  targetActionId: response
deploy:
  apiServer:
    portNum: 16395
    routes:
{% for lang in env.LANGUAGES | default('en,nl') | split(',') %}
      - path: /{{ lang }}
        methods: [GET]
{% endfor %}
resources:
  - actionId: response
    apiResponse:
      response:
{% for lang in env.LANGUAGES | default('en,nl') | split(',') %}
        {{ lang }}: "{{ get('greeting_' + lang) }}"
{% endfor %}
```

An expression can use the names of the template. In the last lines, `get('greeting_' + lang)` becomes `get('greeting_' + 'en')` for the first language.

## Parts of files

`include` puts another file at its place. The path is relative to the file that includes it. Keep these files outside of `resources/`, because kdeps loads each YAML file there as a step.

```jinja
{% set model = env.MODEL | default('llama3.2') %}
{% include '../parts/chat.yaml' %}
```

The included file can use the names that the file made before, here `model`.

## Files with .j2

A project file can also have the name `workflow.yaml.j2`, `resources/NAME.yaml.j2` or `component.yaml.j2`. It works in the same way as the name without `.j2`. Use it if your editor does not accept <code v-pre>{% %}</code> in YAML. If `workflow.yaml` and `workflow.yaml.j2` are both there, kdeps uses `workflow.yaml` and prints a warning.

Each other `.j2` file becomes a file without `.j2` when kdeps runs. For example, `public/index.html.j2` becomes `public/index.html`:

- kdeps writes the file again when the template or a variable changes.
- If you edit `index.html`, kdeps keeps your file and prints a warning. Delete the file to get a new one.
- `kdeps bundle` packs only the template, because the file has the values of your computer. The package makes the file again where it runs.
- `.kdeps-rendered` in the same folder lists the files that kdeps wrote. Keep it and those files out of git.

In these files, a <code v-pre>{{ }}</code> that starts with a kdeps function, such as <code v-pre>{{ get('q') }}</code>, stays as it is. Use <code v-pre>{% raw %}</code> for the <code v-pre>{{ }}</code> of another template system.

## Comments and other text

- <code v-pre>{# text #}</code> is a comment. It can have more than one line.
- <code v-pre>{% raw %}</code> ... <code v-pre>{% endraw %}</code> keeps the text between them as it is.
- <code v-pre>{#</code> with no end, <code v-pre>${#list[@]}</code> in a shell command, and <code v-pre>{%</code> with no name after it are plain text.
- `-` in a tag removes the space next to it: <code v-pre>{%- if env.CERT_FILE %}</code>.

## Errors

An error names the line of your file, also when the template removed or repeated lines:

| Message | Cause |
|---|---|
| `put quotes around {{ get('q') }}` | An expression with no quotes is not YAML |
| `{% if %} has no {% endif %}` | A tag with no end |
| `there is no filter NAME` | The filter is not one of [Jinja2](https://jinja.palletsprojects.com/en/stable/templates/#list-of-builtin-filters) or `split` |
| `cannot convert undefined to integer` | <code v-pre>{{ env.NAME \| int }}</code> of a variable that is not set: use `default(8080)` |
| `get() does not work in {% %}` | A template runs before there is a request |

## Scaffolding templates

The project templates of `kdeps new` also use Jinja2 with `.j2` file extensions. Variables available in scaffolding templates:

| Variable | Type | Description |
|----------|------|-------------|
| `name` | string | Project name |
| `description` | string | Project description |
| `version` | string | Version string |
| `port` | int | API server port |
| `resources` | []string | Enabled resource types |

## See also

- [Expressions](/workflow/expressions)
- [Unified API](/workflow/data-access)
- [Jinja2 documentation](https://jinja.palletsprojects.com/en/stable/)
