# Example: Telegram LLM bot: full text

This page has every step and detail. The [overview](/examples/telegram-bot/) is the short version.

The `telegram_updates` listener polls the Bot API and starts one workflow run for each message. `llm` answers with a local model (llamafile, no server install). The model remembers each chat. A message with no text gets no answer. `reply` sends the answer to the same chat with the `telegram_post` connector.

## Files

```text
telegram-bot/
├── workflow.yaml
└── resources/
    ├── llm.yaml
    └── reply.yaml
```

## workflow.yaml

<div v-pre>

```yaml
# workflow.yaml
apiVersion: kdeps.io/v1
kind: Workflow

metadata:
  name: telegram-bot
  description: Telegram bot that answers messages with a local LLM
  version: "1.0.0"
  targetActionId: reply

deploy:
  runtime:
    timezone: Etc/UTC

  input:
    listen:
      # Polls getUpdates every 2s. Token: TELEGRAM_BOT_TOKEN or the vault secret telegram_bot_token.
      - listener: telegram_updates

# kdeps test . runs these cases: no bot token, no model, nothing is sent.
# Add a case for each behavior you want to keep.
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

  - name: skips a message with no text
    event:
      message: {chat: {id: 42}, photo: []}
    assert:
      steps:
        llm: {ran: false}
        reply: {ran: false}
```

</div>

## resources/llm.yaml

<div v-pre>

```yaml
actionId: llm
name: Answer
flow:
  onError:
    # The model failed: tell the person, not only the log.
    action: continue
    fallback:
      message:
        content: "Sorry, I cannot answer now. Please try again."

validations:
  # A photo, a sticker or an edited message has no new text: nothing to answer.
  skip:
    - "(input('message')?.text ?? '') == ''"

chat:
  model:
    name: llama3.2:1b  # llamafile alias - auto-downloaded to ~/.kdeps/models (~1.1 GB, first run only)
    timeout: 60s
  context:
    scenario:
      - role: system
        prompt: |
          You are Kodi, a helpful assistant in a Telegram chat.
          Answer in a few short sentences, in the language of the message.
          The message /start opens the chat: say hello and offer your help.
    prompt: "{{ input('message').text }}"
  loop:
    tools: none  # no tools: the loop only keeps the conversation
    session: "telegram-{{ input('message').chat.id }}"  # one conversation for each chat
```

</div>

## resources/reply.yaml

<div v-pre>

```yaml
actionId: reply
name: Send Telegram Reply
flow:
  requires:
    - llm

validations:
  skip:
    - "(input('message')?.text ?? '') == ''"

# Send the answer to the chat the message came from (Bot API sendMessage).
component:
  name: telegram_post
  with:
    path: sendMessage
    body:
      chat_id: "{{ input('message').chat.id }}"
      text: "{{ get('llm').message.content }}"
```

</div>

## Running

```bash
kdeps test workflow.yaml                         # no token, no model, sends nothing
export TELEGRAM_BOT_TOKEN="1234567890:AAH..."   # or: kdeps secret set telegram_bot_token
kdeps run workflow.yaml
# [listen telegram_updates] {"ok":true,"result":{...}}
```

The listener keeps its place in `~/.kdeps/projects/<folder>-<hash>/listen/telegram_updates.cursor`, so a restart does not answer old messages again.

## See also

- [Chat bots](/workflow/chat-bots) - make and test a bot, also for Slack and Discord
- [Input sources](/workflow/input-sources) - listeners for Telegram, Slack and Discord
- [Connectors](/workflow/resources/connectors) - `telegram_post`, `slack_post`, `discord_post`
