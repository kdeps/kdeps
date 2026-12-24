# Build a reusable component: full text

This page has every step and detail. The [overview](/examples/custom-component) is the short version.


Build a custom component - a bundle of resources with a
typed input interface - and call it from a workflow. Components are how you
package reusable logic and share it across projects.

A component is a `component.yaml` and its resources. Put it in a
`components/<name>/` directory, and kdeps loads it automatically. You do not
change `workflow.yaml`. A resource calls it with `component:` and gives inputs
under `with:`. kdeps validates the inputs against `interface.inputs`.

## Step 1: create the structure

```bash
mkdir -p greeter/components/formatter
mkdir greeter/resources
cd greeter
```

## Step 2: write the component

Create `components/formatter/component.yaml`:

<div v-pre>

```yaml
# components/formatter/component.yaml
apiVersion: kdeps.io/v1
kind: Component

metadata:
  name: formatter
  version: "1.0.0"

interface:
  inputs:
    - name: name
      type: string
      required: true
      description: The name to greet
    - name: shout
      type: string
      required: false
      description: "'true' to upper-case the greeting"

resources:
  - actionId: formatGreeting
    name: Format greeting
    before:
      - "set('greeting', 'Hello, ' + input('name') + '!')"
      - "set('final', input('shout') == 'true' ? upper(get('greeting')) : get('greeting'))"
    apiResponse:
      success: true
      response:
        text: "{{ get('final') }}"
```

</div>

Inside the component, `input('name')` and `input('shout')` are the inputs passed by
the caller. The values that the response shows are set in `before:`, because
`after:` runs when the response is complete.

To test the component on its own, add `evals:` to the end of the file:

```yaml
evals:
  - name: shouts
    input: {name: Ada, shout: "true"}
    assert: {body: {contains: "HELLO, ADA!"}}
```

```bash
kdeps test components/formatter
```

[Test a component](/reference/workflow/testing#test-a-component) has more.

## Step 3: call the component

Create `resources/greet.yaml`:

<div v-pre>

```yaml
# resources/greet.yaml
actionId: greet
name: Greet
component:
  name: formatter          # the component's metadata.name
  with:
    name: "{{ get('who', 'World') }}"
    shout: "{{ get('loud', 'false') }}"
```

</div>

## Step 4: return the result

Create `resources/response.yaml`:

<div v-pre>

```yaml
# resources/response.yaml
actionId: response
name: Response
flow:
  requires: [greet]
apiResponse:
  success: true
  response:
    greeting: "{{ output('greet').data.text }}"
```

</div>

The last resource of the component is an `apiResponse`, so its output has the
values of `response:` under `data`.

## Step 5: add the route and target

Create `workflow.yaml`:

```yaml
# workflow.yaml
apiVersion: kdeps.io/v1
kind: Workflow

metadata:
  name: greeter
  version: "1.0.0"
  targetActionId: response

deploy:
  apiServer:
    portNum: 16395
    routes:
      - path: /greet
        methods: [GET]
```

## Step 6: validate and run

```bash
kdeps validate .
export KDEPS_API_AUTH_TOKEN=dev-token
kdeps run .
```

```bash
curl "http://localhost:16395/greet?who=Ada&loud=true" \
  -H "Authorization: Bearer $KDEPS_API_AUTH_TOKEN"
```

Response:

```json
{ "success": true, "data": { "greeting": "HELLO, ADA!" } }
```

## Next steps

- [Components](/agencies/components) - registry components, `tools.components`
- [Components reference](/reference/agencies/component-reference) - full schema, env var derivation, packaging
- [Registry commands](/reference/registry/cli) - install and publish components
- [Two-agent agency tutorial](/examples/agency) - composing whole agents instead
