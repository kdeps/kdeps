# Telegram bot

Answers every message to your bot with a local model, and remembers each chat.

![The two tests of the bot pass: it answers a message, and skips one with no text](./screenshot.png)

## You need

- A Telegram account, and a bot token: create a bot with [@BotFather](https://t.me/botfather) (`/newbot`) and copy the token. It costs nothing.
- 1.1 GB of disk space for the model, and a computer with 4 GB of memory. The model downloads at the first start.

Without a graphics card, a short answer takes 1 to 2 seconds.

The bot starts only with the token:

```bash
export TELEGRAM_BOT_TOKEN="1234567890:AAH..."
# or keep it in the vault: kdeps secret set telegram_bot_token
```

## Run

```bash
kdeps install telegram-bot
kdeps run telegram-bot
```

When kdeps prints `Ready!`, send your bot a message on Telegram. Each message prints one line in the terminal: `[listen telegram_updates] {...}` with the message that the bot sent, or `skipped: the target step did not run` for a message with no text.

The bot asks Telegram for new messages itself, so it needs no public address and no open port. It answers only while `kdeps run` runs.

Anyone who finds the bot can write to it. To answer only some people, add a `validations.skip` line to `resources/llm.yaml` that compares `input('message').from.id` with their user IDs.

## Change it

Make a copy, and change the files there:

```bash
cp -r ~/.kdeps/agents/telegram-bot my-bot
cd my-bot
kdeps run
```

- **Who the bot is, its tone and its facts:** change the text below `prompt: |` in `resources/llm.yaml`. Your opening hours or prices can be lines there.
- **Another model:** run `kdeps model ministral3` in the folder. It is slower, and better in other languages than English.

To go back after a change, or for another port, see https://kdeps.com/registry/ready-made#change-an-example.

## Test

This needs no Telegram account and no model, and sends nothing. In a clone of this repository:

```bash
kdeps test examples/telegram-bot
```

## How it works

```text
telegram_updates listener -> llm -> reply (telegram_post: sendMessage)
```

- The `telegram_updates` listener polls `getUpdates` every 2 seconds. Each message starts one workflow run.
- `llm` answers the text with the "Kodi" persona. It remembers each chat (`loop.session`).
- A photo, a sticker or an edited message has no new text: the bot skips it.
- `reply` sends the answer to the same chat with the `telegram_post` component.

## Files

```text
telegram-bot/
├── workflow.yaml        # input.listen: telegram_updates; targetActionId: reply; evals
└── resources/
    ├── llm.yaml         # prompt: input('message').text
    └── reply.yaml       # telegram_post sendMessage to input('message').chat.id
```

## Event fields

| Expression | Value |
|---|---|
| `input('message').text` | The text the user sent |
| `input('message').chat.id` | The chat to answer |
| `input('message').from.id` | The sender's user ID |
| `input('update_id')` | The update number |

## Slack or Discord

Use the `slack_events` listener with `slack_post`, or `discord_gateway` with `discord_post`. See [Input sources](../../docs/v2/workflow/input-sources.md) and [Connectors](../../docs/v2/workflow/resources/connectors.md).
