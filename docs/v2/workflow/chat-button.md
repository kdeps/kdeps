---
title: Put a chat button on your website
description: Add your agent to a website that you already have, as a chat button in the corner, with one line of HTML.
searchWords: chat widget chatbot website button bubble embed script tag wordpress shopify wix squarespace webflow customer support live chat help desk intercom visitors add widget customers clients visitors of my website let customers use it
---

# Put a chat button on your website

`kdeps add widget` makes a chat button for a website that you already have. A visitor clicks it, asks a question, and your agent answers. You add one line to the website. This needs a kdeps release after 3.50.0.

```bash
kdeps add widget --site https://www.example.com
```

```text
Created public/chat.js, a chat button for a website. It asks POST /api/v1/chat (q).
Created public/chat.html, a page to try it.
Set public: true for /api/v1/chat in workflow.yaml: everybody who can reach the agent can use this route with no token.
Added https://www.example.com to cors.allowOrigins in workflow.yaml: a website that is not in this list cannot use the agent.
Set loop.session and streaming for the chat step llm in resources/llm.yaml: it remembers what a visitor said, and shows its words at once.
```

To take it all back, run `kdeps undo`.

## 1. Try it

Start the agent with `kdeps run --dev`, and open `http://localhost:16395/chat.html`. This page is in the place of your website. The button is in the corner.

## 2. Put the agent online

Visitors must reach your agent at an address with `https://`. [Put your agent online](/deploy/online) has the steps. Before that, read [Limits](#limits) on this page: everybody can use this chat.

## 3. Add the line to your website

Put this line before `</body>`, with the address of your agent:

```html
<script src="https://agent.example.com/chat.js" defer></script>
```

| Your website | Where the line goes |
|---|---|
| HTML files | In each page, before `</body>` |
| A website builder or a shop, such as WordPress, Shopify, Wix, Squarespace or Webflow | In the field for your own code in the footer of each page. Some plans do not have this field. |
| A tag manager | In a custom HTML tag for all pages |

## Change how it looks

Give the command again with what you want to change:

```bash
kdeps add widget --title "Ask the shop" --greeting "Hi! What are you looking for?" --color "#7a1f5c"
kdeps add widget --question "When are you open?" --question "Where is my order?"
```

A visitor can click a `--question` in place of writing one.

The settings are at the top of `public/chat.js`. There you can change each word, for example to another language, and set `side` to `left`. kdeps keeps your changes when you run the command again.

For a website with more languages, one script is sufficient. Set the texts on the line of each page:

```html
<script src="https://agent.example.com/chat.js" data-title="Vraag het ons" data-greeting="Hallo!" defer></script>
```

`data-color` and `data-side` work too.

A link of your website can open the chat:

```html
<a href="#kdeps-chat">Ask us</a>
```

## What a visitor gets

- The chat stays open with its messages when the visitor goes to another page of the website. It ends when the visitor closes the tab, or clicks "New chat".
- The button needs no cookies. The messages are in the storage of that tab.
- The chat works with the keyboard and with a screen reader, on a phone, and in dark mode.
- With [`feedback: true`](/workflow/feedback), the chat asks below each answer if it was good.

## Let the chat remember {#remember}

Without a memory, each question is a new conversation: "And on Sunday?" has no meaning then. kdeps adds the memory to a simple chat step. When it prints that each question is a new conversation, add these lines yourself:

<div v-pre>

```yaml
# resources/llm.yaml
chat:
  loop:
    tools: none                          # talk only: the model gets no tools
    session: "{{ info('sessionId') }}"   # one conversation for each visitor
    keep: 7d                             # then kdeps deletes the conversation
```

</div>

Keep `tools: none`. With tools, a stranger can ask your model to use them. kdeps refuses to make a button for a chat that has all tools.

[`kdeps chats`](/workflow/conversations) shows you what visitors ask, and what your agent answers. kdeps keeps the conversations on the computer of the agent. Say so in the privacy text of your website. See [Personal data](/workflow/personal-data).

## Limits

The route has no token, so a stranger can also call it with a program. `cors.allowOrigins` stops other websites, but not programs. Set a limit for the cost, and one for the number of questions:

```yaml
# workflow.yaml
deploy:
  limits:
    tokens: {day: 200000}              # the model stops at this number
  apiServer:
    rateLimit: {requestsPerMinute: 20, burst: 10}   # for each visitor
    trustedProxies: ["127.0.0.1"]      # with Caddy or nginx on the same server
```

Put only public facts in the prompt: a visitor can make the model repeat it.

## When it does not work

`kdeps validate` tells you when the button and the workflow do not fit any more. In the browser, press F12 and open the console: the button writes the reason there.

| You see | Do this |
|---|---|
| No button | Open the address of `chat.js` in the browser. If it does not open, the agent does not run there. |
| No button, and `Mixed Content` in the console | Your website has `https://`, so the address of the agent needs it too. |
| No button, and `Content Security Policy` in the console | Your website names the addresses that it can use. Add the address of the agent to `script-src` and `connect-src`. |
| "The chat does not work at this moment", and `CORS` in the console | Run `kdeps add widget --site` with the address of the website, and start the agent again. `https://example.com` and `https://www.example.com` are two websites. |
| "The chat is busy" | A [limit](#limits) is reached. |

## All options

| Option | What it does |
|---|---|
| `ROUTE` | The route for the chat, when more than one takes a text: `kdeps add widget /api/v1/help` |
| `--site URL` | A website that can use the chat. Give it again for each one. |
| `--title`, `--greeting` | The name at the top, and the first message |
| `--question TEXT` | A question to click. Give it again for each one. |
| `--color "#7a1f5c"` | The color of the button |
| `--output FILE` | Another file than `public/chat.js` |
| `--replace` | Write the code of the script again, for example after an update of kdeps. Your settings stay. |
| `--dir FOLDER` | The project folder |

The route must take one text, and no other required field. For more fields, [make a web page](/workflow/web-page).

## Read next

- [Put your agent online](/deploy/online) - a server, a name and HTTPS
- [Answers from your own documents](/workflow/answer-from-documents) - let it answer from your texts only
- [Read what people ask your agent](/workflow/conversations) - the questions of your visitors, and the answers
- [Hear when an answer is wrong](/workflow/feedback) - what visitors think of the answers
- [CORS](/workflow/cors) - which websites can call your agent
