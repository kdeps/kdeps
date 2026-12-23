# Chat bots

A chat bot is a workflow with a listener and a connector. The listener starts one run for each message. The connector sends the answer. This page makes a Telegram bot, and shows what to change for Slack, Discord and WhatsApp.

## Make a Telegram bot

```bash
kdeps new my-bot --template telegram-bot
cd my-bot
kdeps test                     # no account, no token, no model; nothing is sent
```

On Telegram, send `/newbot` to [@BotFather](https://t.me/botfather). Give the token to kdeps and start the bot:

```bash
kdeps secret set telegram_bot_token     # or: export TELEGRAM_BOT_TOKEN=...
kdeps run
```

Now send your bot a message. The bot needs no public URL.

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

- **Memory.** Without `loop:`, the model sees only the last message. `loop.session` keeps one conversation for each value.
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

## Slack

1. On [api.slack.com/apps](https://api.slack.com/apps), create an app. Turn on **Socket Mode**, and make an app-level token with the scope `connections:write`. This is `SLACK_APP_TOKEN` (`xapp-`).
2. In **Event Subscriptions**, subscribe to the bot events `app_mention` and `message.im`. The bot then answers when a person names it, and in direct messages. To get each message of a channel, add `message.channels`.
   For direct messages, open **App Home** and allow people to send messages from the **Messages** tab.
3. In **OAuth & Permissions**, add the scope `chat:write`. Install the app. The bot token is `SLACK_BOT_TOKEN` (`xoxb-`).
4. In a channel, invite the bot: `/invite @your-bot`.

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

`kdeps new my-bot --template whatsapp-bot` makes a WhatsApp bot. Its `README.md` has the steps in the Meta app. Meta sends the messages to a webhook, so the bot needs a public HTTPS address.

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

## Read next

- [Input sources reference](/reference/workflow/input-sources#ready-made-listeners) - each listener, its token and its event
- [Connectors reference](/reference/resources/connectors) - each connector and its limits
- [Evals reference](/reference/workflow/testing#test-a-listener) - test a listener
