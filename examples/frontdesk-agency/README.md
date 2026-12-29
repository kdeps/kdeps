# Front desk agency

An AI front desk for a service business: a trades company, a property manager,
a clinic or a law firm. It takes each inquiry at any hour. It finds the
emergencies, takes the contact details, drafts the first reply and keeps a log
for the team.

```
POST /api/v1/inquiry
        │
        ▼
 ┌──────────────────┐
 │ frontdesk-intake │  entry agent (port 17200)
 └────────┬─────────┘
          │ at the same time
     ┌────┴─────┐
     ▼          ▼
 ┌────────┐ ┌──────┐
 │ triage │ │ lead │   urgency, category, summary / name, phone, email
 └────┬───┘ └──┬───┘
      └───┬────┘
          ▼  emergency words overrule the model
     ┌─────────┐
     │  reply  │       the first answer to the customer
     └────┬────┘
          ▼
   SQLite log ──► alert webhook (emergencies only)
```

## Run it

Install it from [kdeps.io](https://kdeps.io):

```bash
kdeps install frontdesk-agency
export KDEPS_API_AUTH_TOKEN=dev-token
kdeps exec frontdesk-agency
```

Or run it from the source folder:

```bash
kdeps validate .
kdeps test .                          # 10 evals, no model and no network
export KDEPS_API_AUTH_TOKEN=dev-token
kdeps run .
```

```bash
curl -X POST http://127.0.0.1:17200/api/v1/inquiry \
  -H "Authorization: Bearer $KDEPS_API_AUTH_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"message": "I can smell gas near my boiler. Call me on 555-0101.", "name": "Ann Lee"}'
```

```json
{
  "success": true,
  "data": {
    "id": 1,
    "urgency": "emergency",
    "category": "heating",
    "summary": "Gas smell near the boiler",
    "escalated": true,
    "alerted": false,
    "lead": {"name": "Ann Lee", "phone": "555-0101", "email": "", "address": "", "preferred_time": ""},
    "reply": "Ann, please leave the house now and call the gas emergency line. A member of our team will call you now."
  }
}
```

The team reads the log, emergencies first:

```bash
curl "http://127.0.0.1:17200/api/v1/inquiries?status=open" \
  -H "Authorization: Bearer $KDEPS_API_AUTH_TOKEN"
```

## Request fields

| Field | Required | Use |
|---|---|---|
| `message` | yes | The text of the customer, at most 4000 characters |
| `name`, `phone`, `email`, `address` | no | Fields of your form. They win over what the lead agent reads in the message |
| `channel` | no | Where the message came from, such as `web`, `email` or `sms`. Default `web` |

## Agents

| Agent | Role | Model |
|---|---|---|
| `frontdesk-intake` | Entry. Screens, calls the other agents, saves, alerts | none |
| `frontdesk-triage` | Urgency (`emergency`, `urgent`, `routine`), category, summary | yes |
| `frontdesk-lead` | Name, phone, email, address and preferred time from the message | yes |
| `frontdesk-reply` | The first reply to the customer | yes |

## What does not depend on the model

- **The emergency screen.** A message with one of the emergency words is an
  emergency, whatever the triage agent answers. The words are a regular
  expression in `FRONTDESK_EMERGENCY_WORDS`.
- **The log.** When a model fails, the inquiry is saved with the urgency of the
  screen and a standard reply. No inquiry is lost.
- **The alert.** An emergency goes to the webhook. A failed webhook does not
  stop the answer: the response has `"alerted": false`.

The reply agent gives no price, no diagnosis and no legal or medical advice. A
person reads the draft before the business sends it.

## Settings

Set these in the shell or in a `.env` file next to `agency.yaml` (after an install: `~/.kdeps/agents/frontdesk-agency/`).

| Variable | Default | Use |
|---|---|---|
| `FRONTDESK_BUSINESS` | a plumbing, heating and electrical service company | What the business is, in the prompts |
| `FRONTDESK_HOURS` | Monday to Friday, 08:00 to 18:00; emergencies at any hour | Opening hours, in the reply prompt |
| `FRONTDESK_EMERGENCY_WORDS` | gas leak, fire, flood, burst pipe, no heat and others | The regular expression of the screen |
| `FRONTDESK_ALERT_WEBHOOK` | not set | An incoming webhook (Slack, Discord, Teams, ntfy). Without it, no alert is sent |

For a dental practice:

```bash
FRONTDESK_BUSINESS="a dental practice" \
FRONTDESK_EMERGENCY_WORDS="bleeding|swelling|knocked out|severe pain|cannot breathe|can.t breathe" \
kdeps exec frontdesk-agency
```

## Model

The three model agents use `llama3.2:1b`, a local llamafile that kdeps
downloads on the first run. For better triage, use a larger model: run
`kdeps model llama3.2` (or a cloud model) in the folder of the agency.

## Connect it

- A web form or a chat widget sends its fields to `/api/v1/inquiry`.
- For email, Telegram, Slack or WhatsApp, add a listener to the intake agent.
  See the `telegram-bot` template: `kdeps new my-bot --template telegram-bot`.
- For phone calls, transcribe the call with `transcribe_audio` and send the
  text as `message`.
