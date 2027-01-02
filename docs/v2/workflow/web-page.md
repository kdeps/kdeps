---
title: Make a web page for your agent
description: Make a web page with a form for each route of your agent, so that other people can use it in a browser, with no HTML and no curl.
searchWords: web page website form ui user interface frontend front end html browser people colleagues share gui app upload button no code public index.html add page streamlit gradio
---

# Make a web page for your agent

`kdeps add page` makes a web page with a form for each route of your agent. Other people then use the agent in a browser. This page needs a kdeps release after 3.49.0.

```bash
kdeps add page
```

```text
Created public/index.html, with a form for:
  POST /claim: name, amount (number), kind? (choice), receipt (file), note?
Added deploy.webServer to workflow.yaml: it serves the folder ./public.
```

Start the agent with `kdeps run --dev`, and open the link that it prints.

## Where the fields come from

kdeps reads `validations:` of the steps. Each rule gives an input of its own:

<div v-pre>

```yaml
# resources/claim.yaml
actionId: claim
validations:
  routes: [/claim]
  required: [name, amount, receipt]
  rules:
    - {field: name, type: string, maxLength: 80, description: Your first and last name}
    - {field: amount, type: number, minimum: 1, maximum: 5000}
    - {field: kind, type: string, enum: [travel, food, other]}
    - {field: receipt, type: file, accept: [.pdf, image/*]}
apiResponse:
  response:
    message: "Thanks {{ get('name') }}"
    note: get('note')
```

</div>

| In the rule | On the page |
|---|---|
| `type: string` | A line, or a larger box for a long text |
| `type: number`, `integer`, `date`, `email`, `url`, `phone` | An input that refuses other values |
| `type: boolean` | A checkbox |
| `type: file`, with `accept` | A button to choose a file |
| `enum` | A list to choose from |
| `type: array` | One value on each line, or checkboxes when it has `enum` |
| `description` | The help below the name |
| `message` | The text when the value is wrong |

The form also asks for each field that a step reads and no rule names, such as `note` in this step. In the list, `?` is an optional field.

The title of a form is the `description:` of its route in `workflow.yaml`.

## What people see

- **The answer** is text with its headings and lists, a table for a list of records, or names and values.
- **A file** that the agent makes, such as a PDF, a picture or a sound, is shown, with a link to save it.
- **A wrong value** has its reason at the field.
- **A route with [`background: true`](/workflow/long-requests)** shows the time and the progress, and a button to stop.

With `kdeps add page --feedback`, the page also asks below each answer if it was good: see [Hear when an answer is wrong](/workflow/feedback).

A link can fill in the form: `http://localhost:16395/?name=Ann&kind=travel`.

## Give it to other people

To let people in the same network try it now, run `kdeps run --share`. It prints a link and a QR code that open the page with no token to enter: see [Show your agent to other people](/workflow/share).

The page asks for an API token one time, and keeps it in that browser. Make a token for each person:

```bash
kdeps config --add-client ann
```

A route with `public: true` needs no token: everybody who can open the page can use it. Set a [rate limit](/reference/security#rate-limiting) then. [Put your agent online](/deploy/online) shows how other people reach it, with HTTPS.

## Change the page

The page is one file of your project. Change its text, its style, and the words of its buttons (`const words`), for example to another language.

After a change of the fields, run `kdeps add page` again. It writes only the forms, in the block `kdeps-forms`. The rest of the page stays as it is, and so do `title`, `button` and `label` that you changed in the block. `kdeps validate` tells you when the page is older than the routes.

| You want | Run |
|---|---|
| Only some routes | `kdeps add page /claim /report` |
| A page next to one that you have | `kdeps add page --output public/form.html` |
| To write over a page of your own | `kdeps add page --replace` |

The page of a new project (`kdeps new`) has one question and one answer. `kdeps add page` takes its place when you did not change it.

## Limits

- The page does not show the words of a model while it writes them. See [Build a chat web app](/examples/chat-web-app).
- A route with `*` in its path gets no form.
- The page calls the API at its own address, so leave out `portNum` of `deploy.webServer`.

## Read next

- [Put a chat button on your website](/workflow/chat-button) - for a website that you have already
- [Validation](/workflow/validation) - which values the agent takes
- [Web server](/deploy/webserver) - the other ways to serve a page
- [Call your agent from a program](/workflow/call-your-agent) - the same routes from Python or JavaScript
