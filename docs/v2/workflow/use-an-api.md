---
title: Use an API from its documentation
description: Turn a curl command or an OpenAPI file of a service into steps and tools of an agent, with the key kept out of the project files.
searchWords: curl command copy as curl paste import openapi swagger file spec postman rest api endpoint call a service api key token bearer integration connect my crm generate tools from openapi
---

# Use an API from its documentation

A service with an API shows how to call it: as `curl` commands in its documentation, or as an OpenAPI file (also called a Swagger file). kdeps reads both, so that you do not write the address, the headers and the body again. Both commands on this page need a kdeps release after 3.48.0.

Write `kdeps add` in front of the command from the documentation, and run it in the folder of your project:

```bash
kdeps add curl https://api.acme.example/v1/contacts \
  -H "Authorization: Bearer sk_live_51Hx" \
  -d '{"name": "Ann", "vip": true}'
```

```text
Created resources/contacts.yaml (POST https://api.acme.example/v1/contacts)
Added contacts to the requires: of response (resources/response.yaml), so it runs first.
Saved the key in .env as ACME_TOKEN: the step reads it with env('ACME_TOKEN'), so it is in no file that you share

Next:
  the step sends the values of the command. To send a field of the request: name: "{{ get('name') }}"
  read its answer in response: get('contacts').data when it is JSON, .body when it is text
  kdeps validate
```

The new step makes the same request:

<div v-pre>

```yaml
# resources/contacts.yaml
actionId: contacts
name: POST https://api.acme.example/v1/contacts
component:
  name: http_request
  with:
    method: POST
    url: https://api.acme.example/v1/contacts
    headers:
      Authorization: "Bearer {{ env('ACME_TOKEN') }}"
    data:
      name: Ann          # change it to "{{ get('name') }}" to send a field of the request
      vip: true
    failOnError: true    # an answer such as 404 or 500 stops the run at this step
```

</div>

| You have | Use |
|---|---|
| One `curl` command | [`kdeps add curl`](#see-the-answer-first) |
| A request that your browser makes | [Copy as cURL](#copy-a-request-from-the-browser) |
| An OpenAPI file, or the page that shows it | [`kdeps add openapi`](#use-an-openapi-file) |
| A chat that must call the service by itself | [`--chat`](#let-the-model-make-the-calls) |
| No documentation of this kind | [`http_request`](/workflow/resources/http-client), or [your own connector](/reference/resources/connectors#your-own-connector) |

## See the answer first

`--try` also sends the request one time, and shows the fields of the answer with the expression that reads each one:

```bash
kdeps add curl https://api.acme.example/v1/contacts -H "Authorization: Bearer sk_live_51Hx" --try
```

```text
Answer: 200 OK
Read it in response:
  get('contacts').data.items          a list of 2
  get('contacts').data.items[0].id    1
  get('contacts').data.items[0].name  Ann
```

`--try` really sends the request: with a `POST`, the service makes the contact.

`--id NAME` gives the step a name, and `--before STEP` names the step that reads it, as in [`kdeps add`](/reference/cli-dev#kdeps-add).

## Where the key goes

- A key in an `Authorization`, API key or cookie header, in the address, in a password field of the body, or after `-u` goes to `.env`. The name of the variable comes from the address: `ACME_TOKEN` for `api.acme.example`.
- For a placeholder such as `YOUR_API_KEY`, kdeps tells you which variable to set.
- The `.gitignore` of a new project has `.env`. If yours does not, `kdeps add curl` says so.
- `kdeps validate` warns when a key is written in an `http_request` step.

## Copy a request from the browser

The developer tools of a browser give each request as a command: open **Network**, right-click the request, and choose **Copy as cURL**. Then run `kdeps add curl` with nothing after it, paste, and press Enter. kdeps leaves out the headers that only a browser needs.

Use this form also when your shell changes the quotes of a command, as PowerShell does. It takes the forms for bash, `cmd` and PowerShell.

Such a command has the cookie of your own login. It stops working when that login ends, so use an API key where the service has one.

## Use an OpenAPI file

With the file or its web address, `kdeps add openapi` lists the calls of the service:

```bash
kdeps add openapi https://api.acme.example/openapi.json
```

```text
Calls of Acme API (3). Add one or more by name:
  list_contacts   GET    /contacts       List contacts
  create_contact  POST   /contacts       Create a contact
  get_contact     GET    /contacts/{id}  Get a contact
```

Add the ones that you need:

```bash
kdeps add openapi https://api.acme.example/openapi.json get_contact
```

kdeps writes `components/acme_get_contact/tool.yaml`, with the address, the inputs and the login, and a step that calls it. Set the key that the command names (`ACME_TOKEN`), and the inputs in the step:

<div v-pre>

```yaml
# resources/acme_get_contact.yaml
actionId: acme_get_contact
component:
  name: acme_get_contact
  with:
    id: "{{ get('id') }}"
```

</div>

- A later step reads the answer with `get('acme_get_contact')`. `kdeps explain acme_get_contact` shows the inputs, and the fields of the answer when the file has them.
- For a large API, a word in place of the name lists the calls with that word: `kdeps add openapi openapi.json invoice`.
- The web address of the page that shows the API works too, when that page names its file.
- `--name crm` changes the first word of the names, and `--server https://staging.acme.example` the address of the service.
- The `tool.yaml` is yours: edit it as [your own connector](/reference/resources/connectors#your-own-connector). kdeps does not read the OpenAPI file again.

## Let the model make the calls

With `--chat STEP`, the calls become tools of a chat step, and its model decides when to use them:

```bash
kdeps add openapi openapi.json list_contacts get_contact --chat llm
```

```yaml
# resources/llm.yaml
chat:
  tools:
    components: [acme_list_contacts, acme_get_contact]
```

Use a model that can call tools, such as `ministral3`. Add only the calls that the chat needs: a small model chooses badly from many tools. Think twice before you add a call that changes or deletes something, because the model then decides about it. [Approvals](/workflow/approvals) puts a person in between.

## What it does not read

| You see | Do this |
|---|---|
| `does not read the curl option --socks5` | Leave the option out, and set it in the new step. See the [inputs of `http_request`](/reference/resources/http-client) |
| `more than one address` | Put quotes around the address and around each header |
| `is a Postman collection` | Export the API as OpenAPI, or take the `curl` command that Postman shows for a request |
| `it refers to another file` | Make one file of the API with `npx @redocly/cli bundle FILE -o openapi.json` |
| `its login is of a kind that kdeps add openapi does not write` | Use `kdeps add connector` for this call |
| `the file does not say at which address the service runs` | Add `--server https://...` |

## Read next

- [HTTP client](/workflow/resources/http-client) - lists in pages, retries, files
- [Connectors](/workflow/resources/connectors) - Slack, GitHub, Notion and others, ready to use
- [Secrets](/workflow/secrets) - keep a key in the encrypted vault in place of `.env`
- [Call your agent from a program](/workflow/call-your-agent) - the other direction: your agent as an API
