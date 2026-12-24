# Jinja2 templates

kdeps uses [Jinja2](https://jinja.palletsprojects.com/)-compatible templates (with [gonja](https://github.com/nikolalohinski/gonja)). They change a YAML file when kdeps reads it: one project, with other settings on each computer.

<div v-pre>

```yaml
# workflow.yaml
deploy:
  apiServer:
    portNum: {{ env.PORT | default(8080) }}
    hostIp: "{{ env.HOST | default('127.0.0.1') }}"
```

</div>

`PORT=9000 kdeps run` starts it on port 9000. A <code v-pre>{{ }}</code> with only `env.NAME` runs when kdeps reads the file. All others, such as <code v-pre>"{{ get('q') }}"</code>, are [expressions](/workflow/expressions) and run at each request.

## Read next

- [Jinja2 templates reference](/reference/workflow/templates) - every key, option and detail
- [Expressions](/workflow/expressions)
- [Unified API](/workflow/data-access)
