---
searchWords: telegram slack discord whatsapp bot chatbot messenger
---

# Chat bots

A chat bot is a workflow with a listener and a connector. The listener starts one run for each message. The connector sends the answer. This page makes a Telegram bot, and shows what to change for Slack, Discord and WhatsApp.

| You want | Go to |
|---|---|
| A Telegram bot | [Make a Telegram bot](#make-a-telegram-bot) |
| A bot that knows your shop, your club or your work | [Tell the bot about you](#your-facts) |
| A bot on a different service | Make the Telegram project first, then change it: [Slack](#slack), [Discord](#discord), [WhatsApp](#whatsapp) |
| A bot that takes reminders | [A bot that reminds you](/workflow/later#a-bot-that-reminds-you) |
| A bot that asks for the details of a booking or a request | [Collect details in a chat](/workflow/collect-details#in-a-chat-bot) |
| To read a photo, or to answer with a file | [A photo that a user sends](#a-photo-that-a-user-sends), [Answer with a picture or a file](#answer-with-a-picture-or-a-file) |

## Make a Telegram bot

**You need:** [kdeps](/start/installation), and a Telegram account.

```bash
kdeps new my-bot --template telegram-bot
cd my-bot
kdeps test                     # no account, no token, no model; nothing is sent
```

On Telegram, send `/newbot` to [@BotFather](https://t.me/botfather). Give the token to kdeps and start the bot:

```bash
kdeps secret set telegram_bot_token     # or, after 3.50.0: kdeps env, which saves it in .env
kdeps run
```

The first `kdeps run` downloads the model of the bot, `llama3.2:1b` (1.1 GB), one time. In kdeps this is the same model as `llama3.2`. For a different model, run `kdeps model NAME` in the project folder before you start.

Now send your bot a message. It answers as long as `kdeps run` runs, and needs no public URL. `Ctrl+C` stops it.

## Tell the bot about you {#your-facts}

Write what the bot must know in a file `notes.txt` in the folder `my-bot`, for example:

```text
We sell tea and mugs. A mug costs 12 euros.
We are open from Tuesday to Saturday, 10:00 to 18:00.
```

In `resources/llm.yaml`, change the first line of the role, `You are a helpful assistant in a Telegram chat.`, to these lines:

<div v-pre>

```yaml
# resources/llm.yaml (part)
      - role: system
        prompt: |
          You are the help desk of a small shop, in a Telegram chat.
          Facts about the shop:
          {{ file('notes.txt') }}
          Answer in a few short sentences, in the language of the message.
```

</div>

Stop the bot and start it again. Now ask it: `When are you open?` For PDF and Word files, see [Answer from your own documents](/workflow/answer-from-documents).

## How the bot works

<div v-pre>

```yaml
# workflow.yaml
deploy:
  input:
    listen:
      - listener: telegram_updates
```

```yaml
# resources/llm.yaml
actionId: llm
validations:
  skip:                                           # a photo or an edited message: no answer
    - "(input('message')?.text ?? '') == ''"
chat:
  model: {name: llama3.2:1b}
  context:
    scenario:
      - role: system
        prompt: Answer in a few short sentences.
    prompt: "{{ input('message').text }}"
  loop:
    tools: none                                   # no tools: only keep the conversation
    session: "telegram-{{ input('message').chat.id }}"   # one conversation for each chat
```

```yaml
# resources/reply.yaml
actionId: reply
flow: {requires: [llm]}
validations:
  skip:
    - "(input('message')?.text ?? '') == ''"
component:
  name: telegram_post
  with:
    path: sendMessage
    body:
      chat_id: "{{ input('message').chat.id }}"
      text: "{{ get('llm').message.content }}"
```

</div>

- **Memory.** Without `loop:`, the model sees only the last message. `loop.session` keeps one conversation for each value. In a release after 3.50.0, [`kdeps chats`](/workflow/conversations) shows them.
- **Messages with no text.** Use `?.` and `??` to read a field that a message can leave out. A run that skips the target step is complete, and sends nothing.
- **Long answers.** The connector sends a long text as more than one message.
- **Errors.** With `flow.onError` on the `llm` step, the bot can answer when the model fails. See [Error handling](/workflow/error-handling).
- **Many chats.** The runs of a listener go one after the other. To run the chats in parallel, set a `key` on the listener:

<div v-pre>

```yaml
      - listener: telegram_updates
        key: '{{get .event "message" "chat" "id"}}'   # one chat in order, other chats in parallel
```

</div>

## Only some chats may use the bot

Everybody who finds the name of a Telegram bot can write to it. To answer only your family or your team, put the ids of the chats in `.env`:

```bash
# .env
ALLOWED_CHATS=42, -100123
```

Then add one line to `skip:` of each step that runs for a message, here `llm` and `reply`:

<div v-pre>

```yaml
# resources/llm.yaml and resources/reply.yaml
validations:
  skip:
    - "(input('message')?.text ?? '') == ''"
    - "string(input('message')?.chat?.id) not in map(split(env('ALLOWED_CHATS'), ','), trim(#))"
```

</div>

Other people get no answer, and the model does not run for them. To find the id of a chat, open `https://api.telegram.org/bot<TOKEN>/getUpdates` in a browser after somebody wrote to the bot, with the bot stopped: it is `message.chat.id`. The id of a group starts with `-`.

Test it with a case that has an `env:` and the id of a stranger:

```yaml
# workflow.yaml
  - name: a stranger gets nothing
    env: {ALLOWED_CHATS: "42"}
    event: {message: {chat: {id: 43}, text: "Hello!"}}
    assert: {steps: {llm: {ran: false}, reply: {ran: false}}}
```

## Slack

1. On [api.slack.com/apps](https://api.slack.com/apps), create an app. Turn on **Socket Mode**, and make an app-level token with the scope `connections:write`. This is `SLACK_APP_TOKEN` (`xapp-`).
2. In **Event Subscriptions**, subscribe to the bot events `app_mention` and `message.im`. The bot then answers when a person names it, and in direct messages. To get each message of a channel, add `message.channels`.
   For direct messages, open **App Home** and allow people to send messages from the **Messages** tab.
3. In **OAuth & Permissions**, add the scope `chat:write` (and `files:write` when the bot sends files). Install the app. The bot token is `SLACK_BOT_TOKEN` (`xoxb-`).
4. In a channel, invite the bot: `/invite @your-bot`.
5. Give the two tokens to kdeps. The listener reads `slack_app_token` and the connector reads `slack_token`:

   ```bash
   kdeps secret set slack_app_token   # the xapp- token; or: export SLACK_APP_TOKEN=...
   kdeps secret set slack_token       # the xoxb- token; or: export SLACK_BOT_TOKEN=...
   ```

Then make these changes to the Telegram project and run `kdeps run`:

<div v-pre>

```yaml
# workflow.yaml: the listener
      - listener: slack_events
# resources/llm.yaml: the prompt, and one conversation for each thread
    prompt: "{{ input('text') }}"
  loop:
    tools: none
    session: "slack-{{ input('channel') }}-{{ input('thread_ts') ?? input('ts') }}"
# resources/reply.yaml: answer in the thread
component:
  name: slack_post
  with:
    path: chat.postMessage
    body:
      channel: "{{ input('channel') }}"
      thread_ts: "{{ input('thread_ts') ?? input('ts') }}"
      text: "{{ get('llm').message.content }}"
```

</div>

The skip condition is `(input('text') ?? '') == ''`.

## Discord

1. In the [Discord developer portal](https://discord.com/developers/applications), create an application. On the **Bot** page, make a token. This is `DISCORD_BOT_TOKEN`.
2. On the same page, turn on the **Message Content** intent.
3. In **OAuth2**, make a URL with the scope `bot` and the permissions **View Channels** and **Send Messages**. Open the URL, and add the bot to your server.

<div v-pre>

```yaml
# workflow.yaml: the listener
      - listener: discord_gateway
# resources/llm.yaml: the prompt, and one conversation for each channel
    prompt: "{{ input('content') }}"
  loop:
    tools: none
    session: "discord-{{ input('channel_id') }}"
# resources/reply.yaml
component:
  name: discord_post
  with:
    path: "channels/{{ input('channel_id') }}/messages"
    body:
      content: "{{ get('llm').message.content }}"
```

</div>

The skip condition is `(input('content') ?? '') == ''`. The bot answers each message of the channels that it sees.

## WhatsApp

`kdeps new my-bot --template whatsapp-bot` makes a WhatsApp bot. Its `README.md` has the steps in the Meta app. Meta sends the messages to a webhook, so the bot needs a public HTTPS address: see [Put your agent online](/deploy/online#a-webhook), with `/whatsapp` as the path.

## Test the bot

An eval gives the workflow an event and looks at the answer that the connector gets. It needs no token, because `mock:` replaces the steps:

<div v-pre>

```yaml
# workflow.yaml
evals:
  - name: answers a message in its chat
    event:
      message: {chat: {id: 42}, text: "Hello!"}
    mock:
      llm: "Hi there!"
      reply: {ok: true}
    assert:
      steps:
        reply:
          with:
            body: {chat_id: 42, text: "Hi there!"}
```

</div>

To see an answer of the real model, run the bot once with an event. This sends the answer, so use the ID of your own chat:

```bash
kdeps run . --event '{"message": {"chat": {"id": 42}, "text": "Hello!"}}'
```

## If no answer comes

The terminal of `kdeps run` shows one line for each run: `[listen telegram_updates]` and the result, `skipped`, or the error.

| What you see | What to do |
|---|---|
| No line | The message did not arrive. On Slack, look at the bot events and invite the bot. On Discord, look at the Message Content intent |
| `the service refused the credentials` | Look at the token that the message names |
| `skipped` | The skip condition was true |
| `not_in_channel` (Slack) | Invite the bot to the channel |

## A photo that a user sends

A message with a photo has no `text`. It has `photo`, a list with the same picture in several sizes, and maybe a `caption`. Telegram does not send the picture itself: the bot asks for it by its `file_id`. The `telegram_file` component does that and saves the file.

<div v-pre>

```yaml
# resources/photo.yaml
actionId: photo
validations:
  skip:
    - "len(input('message')?.photo ?? []) == 0"      # no photo: nothing to save
component:
  name: telegram_file
  with:
    file_id: "{{ last(input('message').photo).file_id }}"   # the last one is the largest
```

```yaml
# resources/llm.yaml
actionId: llm
flow: {requires: [photo]}
chat:
  model: {name: qwen3.5:4b, timeout: 5m}             # a model that looks at pictures
  context:
    prompt: "{{ input('message')?.caption ?? input('message')?.text ?? 'What is in this picture?' }}"
    files:
      - "{{ output('photo') ?? '' }}"                   # empty for a message without a photo
```

</div>

- `qwen3.5:4b` sees pictures, and kdeps downloads it at the first start (3.9 GB). [Image analysis](/examples/vision#other-models) compares models. A hosted model with vision works too.
- `output('photo')` is the path of the saved file.
  - Without `outputFile`, it is a new file in the temporary folder of kdeps. kdeps removes it when it is older than a day and the next file is saved there.
  - To keep the photo, set `outputFile: "photos/{{ input('message').message_id }}.jpg"`.
- A file that a user sends "as a file" is in `input('message').document`, with one `file_id`. A voice message is in `input('message').voice`. `telegram_file` saves these too, and [`transcribe_audio`](/workflow/recordings) turns a voice message into text.
- The Bot API gives files of at most 20 MB.
- A chat makes a large photo smaller for the model, and turns it upright: see [Pictures and photos](/workflow/pictures#give-a-picture-to-a-model). [`image_read`](/workflow/pictures) gives the size and the date of the saved photo.
- For a photo of a QR code or a barcode, such as a ticket or a product, the step [`qr_read`](/workflow/qr-codes#read-the-code-in-a-picture) with `file_path: "{{ output('photo') }}"` gives the text of the code. It needs no model.

On Slack, `input('files')` lists the files of a message, and each has a `url_private` that needs the token of the bot and the scope `files:read`. An `http_request` step with `saveTo` saves such a file:

<div v-pre>

```yaml
# resources/photo.yaml (Slack)
actionId: photo
component:
  name: http_request
  with:
    method: GET
    url: "{{ input('files')[0].url_private }}"
    headers:
      Authorization: "Bearer {{ secret('slack_token') }}"
    saveTo: "photos/{{ input('files')[0].id }}.jpg"
```

</div>

<div v-pre>

Then `files:` of the chat has `"{{ get('photo').savedTo }}"`. `secret('slack_token')` is the token that `kdeps secret set slack_token` saved. On Discord the step needs no `headers`, and the `url` is `"{{ input('attachments')[0].url }}"`.

</div>

## Answer with a picture or a file

`telegram_post`, `slack_post` and `discord_post` send text. To answer with a chart, a PDF or another file that the bot made, use the `telegram_send_file`, `slack_send_file` or `discord_send_file` component: it uploads the file to the chat.

<div v-pre>

```yaml
# resources/chart.yaml
actionId: chart
component:
  name: chart_write
  with:
    file_path: out/sales.png
    type: bar
    title: Sales by month
    labels: [Jan, Feb, Mar]
    values: [120, 150, 90]
```

```yaml
# resources/reply.yaml
actionId: reply
flow: {requires: [chart]}
component:
  name: telegram_send_file
  with:
    chat_id: "{{ input('message').chat.id }}"
    file_path: "{{ get('chart').file_path }}"
    caption: "Sales by month"                        # optional, at most 1024 characters
```

</div>

- A `.png`, `.jpg`, `.jpeg` or `.webp` file goes as a photo, which the chat shows. Another file goes as a document, which the user opens or saves. Set `as: document` to send a picture as a file, so Telegram does not make it smaller, or `as: photo` to choose the other way.
- An `.svg` file goes as a document, because Telegram shows no SVG. For a chart in the chat, make a `.png`: see [Charts and graphs](/workflow/charts).
- `reply_to: "{{ input('message').message_id }}"` makes the file an answer to that message.
- Telegram takes a photo of at most 10 MB and a document of at most 50 MB.
- A model in a `loop:` can send a file itself: add `telegram_send_file` to its `tools:`.

On Slack and Discord the step is the same with other names:

<div v-pre>

```yaml
# Slack
component:
  name: slack_send_file
  with:
    channel: "{{ input('channel') }}"                 # the ID of the channel, not its name
    file_path: "{{ get('chart').file_path }}"
    comment: "Sales by month"                         # optional: the text of the message
    thread_ts: "{{ input('thread_ts') ?? input('ts') }}"  # optional: answer in the thread
```

```yaml
# Discord
component:
  name: discord_send_file
  with:
    channel_id: "{{ input('channel_id') }}"
    file_path: "{{ get('chart').file_path }}"
    content: "Sales by month"                         # optional, at most 2000 characters
    reply_to: "{{ input('id') }}"                     # optional: answer this message
```

</div>

- Slack: add the scope `files:write` to the app under **OAuth & Permissions**, and install the app again. Without it the step fails with `missing_scope (the app needs the scope files:write ...)`. `title:` sets the title that Slack shows for the file.
- Discord: the bot needs the permission **Attach Files**. A file can have at most 10 MB.
- Both show a `.png` or `.jpg` picture in the channel. Neither shows an `.svg` as a picture.
- A model in a `loop:` can use `slack_send_file` and `discord_send_file` as tools too.

## Read next

- [Answer emails](/workflow/answer-emails) - the same for a mailbox
- [GitHub issues and pull requests](/workflow/github) - the same for a repository
- [Tutorial: build a Telegram bot](/tutorials/telegram-bot) - the same bot from an empty folder, with a test for each rule
- [Input sources reference](/reference/workflow/listeners#ready-made-listeners) - each listener, its token and its event
- [Connectors reference](/reference/resources/connectors) - each connector and its limits
- [Evals reference](/reference/workflow/testing#test-a-listener) - test a listener
