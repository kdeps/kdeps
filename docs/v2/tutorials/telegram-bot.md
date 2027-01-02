---
title: Build a Telegram bot
description: Build a kdeps chat bot for Telegram from an empty folder. Write and test each part with no Telegram account and no model, then connect the bot.
---

# Build a Telegram bot

Build a help desk bot for a small shop. A person writes to the bot on Telegram, a model answers, and the bot remembers each chat. You write and test the bot first. You need a Telegram account only in the last step.

```text
Telegram message -> answer (model) -> reply (sendMessage)
```

**Needs:** kdeps. Steps 1 to 3 need no model and no account. Step 4 needs a Telegram account and 1.1 GB of free disk for the model `llama3.2`.

## 1. Make the project

If an agent still runs, stop it with `Ctrl+C`, and leave its folder with `cd ..`. [How to do the steps](/tutorials/#how-to) shows how to make the files on your computer.

```bash
mkdir helpdesk-bot
cd helpdesk-bot
mkdir resources
```

A bot has no route. A listener starts one run for each message. The first eval is the test of step 2:

```yaml
# workflow.yaml
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: helpdesk-bot
  version: "1.0.0"
  targetActionId: reply
deploy:
  input:
    listen:
      - listener: telegram_updates   # asks Telegram for new messages every 2s
evals:
  - name: answers a message in its chat
    event:
      message: {chat: {id: 42}, text: "When are you open?"}
    mock:
      answer: "We are open from 9 to 17."
      reply: {ok: true}
    assert:
      steps:
        answer:
          prompt: "When are you open?"
        reply:
          with:
            body: {chat_id: 42, text: "We are open from 9 to 17."}
```

The `event:` is the message that Telegram would send. `mock:` gives the two steps a fixed output, so the test calls no model and sends nothing. `assert:` checks the prompt of the model and the message that the bot would send.

## 2. Answer a message

The message of the person is `input('message')`. The step `answer` gives its text to the model. `loop.session` keeps one conversation for each chat:

<div v-pre>

```yaml
# resources/answer.yaml
actionId: answer
chat:
  model:
    name: llama3.2
  context:
    scenario:
      - role: system
        prompt: |
          You are the help desk of a small shop, in a Telegram chat.
          The shop is open from 9 to 17, Monday to Saturday.
          Answer in a few short sentences, in the language of the message.
    prompt: "{{ input('message').text }}"
  loop:
    tools: none                                          # only a conversation
    session: "telegram-{{ input('message').chat.id }}"   # one for each chat
```

</div>

The step `reply` sends the answer to the same chat with the `telegram_post` connector:

<div v-pre>

```yaml
# resources/reply.yaml
actionId: reply
flow:
  requires: [answer]
component:
  name: telegram_post
  with:
    path: sendMessage
    body:
      chat_id: "{{ input('message').chat.id }}"
      text: "{{ get('answer').message.content }}"
```

</div>

Run the test:

```bash
kdeps test
```

```text
  PASS  answers a message in its chat (6ms)

1 passed, 0 failed
```

## 3. Make the bot safe for each message

A real chat has more than questions. Add three rules:

- The message `/start` opens a chat. The bot says hello, and calls no model.
- A photo or a sticker has no text. The bot does not answer.
- When the model fails, the bot says so.

Replace the text of the step `answer`. `validations.skip` has one line for each case in which the model does not run. `flow.onError` gives the step an output when the model fails:

<div v-pre>

```yaml
# resources/answer.yaml
actionId: answer
validations:
  skip:
    - "(input('message')?.text ?? '') == ''"   # a photo or a sticker
    - "input('message')?.text == '/start'"     # reply.yaml says hello
flow:
  onError:
    action: continue
    fallback:
      message:
        content: "Sorry, I cannot answer now. Please try again."
chat:
  model:
    name: llama3.2
  context:
    scenario:
      - role: system
        prompt: |
          You are the help desk of a small shop, in a Telegram chat.
          The shop is open from 9 to 17, Monday to Saturday.
          Answer in a few short sentences, in the language of the message.
    prompt: "{{ input('message').text }}"
  loop:
    tools: none                                          # only a conversation
    session: "telegram-{{ input('message').chat.id }}"   # one for each chat
```

</div>

Replace the text of the step `reply`. It sends nothing for a message with no text, and it has a fixed text for `/start`:

<div v-pre>

```yaml
# resources/reply.yaml
actionId: reply
flow:
  requires: [answer]
validations:
  skip:
    - "(input('message')?.text ?? '') == ''"
component:
  name: telegram_post
  with:
    path: sendMessage
    body:
      chat_id: "{{ input('message').chat.id }}"
      text: "{{ input('message').text == '/start' ? 'Hello! Ask me about the shop.' : output('answer').message.content }}"
```

</div>

Add one eval for each rule to the end of `workflow.yaml`. `fail:` makes a step fail, so the third case tests the text of `onError`:

```yaml
# workflow.yaml (add to the end)
  - name: says hello with no model
    event:
      message: {chat: {id: 42}, text: "/start"}
    mock:
      reply: {ok: true}
    assert:
      steps:
        answer: {ran: false}
        reply:
          with:
            body: {chat_id: 42, text: "Hello! Ask me about the shop."}

  - name: skips a message with no text
    event:
      message: {chat: {id: 42}, photo: []}
    assert:
      steps:
        answer: {ran: false}
        reply: {ran: false}

  - name: says sorry when the model fails
    event:
      message: {chat: {id: 42}, text: "When are you open?"}
    fail:
      answer: the model did not start
    mock:
      reply: {ok: true}
    assert:
      steps:
        reply:
          with:
            body: {chat_id: 42, text: "Sorry, I cannot answer now. Please try again."}
```

```bash
kdeps test
```

```text
  PASS  answers a message in its chat (6ms)
  PASS  says hello with no model (2ms)
  PASS  skips a message with no text (2ms)
  PASS  says sorry when the model fails (2ms)

4 passed, 0 failed
```

The bot is complete. It did not connect to Telegram yet.

## 4. Connect the bot to Telegram

On Telegram, send `/newbot` to [@BotFather](https://t.me/botfather) and follow its questions. It gives you a token. Run `kdeps env` in the project folder and paste the token. kdeps saves it in the file `.env`:

```bash
kdeps env
```

In 3.50.0 and older, `kdeps env` does not ask. Write the line in `.env` yourself:

```bash
# .env
TELEGRAM_BOT_TOKEN=1234567890:AAH...
```

Do not give this file to other people, and keep it out of git.

Without the token, `kdeps validate` stops and names it. `kdeps run` asks for it in a terminal, and also stops when there is none:

```text
Missing runtime configuration. kdeps env asks for each value and saves it in .env. To set one yourself, in the shell or as NAME=VALUE in .env next to workflow.yaml:
  export TELEGRAM_BOT_TOKEN="<value>"   # telegram_post, or set TELEGRAM_TOKEN or the vault secret telegram_bot_token
```

Check the project and start the bot. The first run downloads the model:

```bash
kdeps validate
kdeps run
```

```text
  Listening: 1 listener(s)
Ready! Each event starts one run...
```

Now open your bot on Telegram and press **Start**. The bot says hello. Ask it when the shop is open. Then ask a question that needs the first one, such as "And on Sunday?". The bot knows what you mean, because the two messages are in one conversation.

The bot needs no public URL: it asks Telegram for new messages. Stop it with `Ctrl+C`. kdeps keeps the conversations on disk, so the bot still knows each chat after a restart.

To run one message again with no Telegram app, give the event to `kdeps run`. This run is real: the model answers, and the bot sends the answer to the chat with that id:

```bash
kdeps run . --event '{"message": {"chat": {"id": 42}, "text": "When are you open?"}}'
```

In PowerShell on Windows, the quotes of this command do not reach kdeps. Save the text between the two `'` as the file `event.json`, then give the file:

```powershell
kdeps run . --event "@event.json"
```

## What you made

| File | What it does |
| :--- | :--- |
| `workflow.yaml` | Names the listener and the evals |
| `resources/answer.yaml` | Asks the model, keeps one conversation for each chat |
| `resources/reply.yaml` | Sends the answer to the chat |
| `.env` | Holds the token of the bot |

## Next steps

- Make the same bot for Slack, Discord or WhatsApp, or read a photo that a person sends. See [Chat bots](/workflow/chat-bots).
- Everybody who finds the bot can write to it. To answer only your team, see [Only some chats may use the bot](/workflow/chat-bots#only-some-chats-may-use-the-bot).
- Give the bot tools, such as a search in your own files. See [Build a notes helper](/tutorials/notes-helper).
- Keep the token in the encrypted vault and not in `.env`: `kdeps secret set telegram_bot_token`. See [Secrets](/workflow/secrets).
- Run the bot on a server. See [Deploy](/deploy/).
