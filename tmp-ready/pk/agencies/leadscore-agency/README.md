# Lead score agency

Explainable lead scoring for a sales team. Each lead gets a score from 0 to
100, and with it the rules that raised or lowered the score, what is still not
known about the lead, and one next step.

The models read and write text. They never set a number: the score, the
factors, the accuracy check and the fairness check are computed in SQLite from
rules that you can read and change.

```
POST /api/v1/leads   { fields of your CRM or form, and a free note }
        │
        ▼
 ┌──────────┐  facts that the note states: size of the company, role,
 │  reader  │  time to buy, demo, budget (optional, a model)
 └────┬─────┘
      ▼
   rules in SQLite ──► score 0 to 100, grade, the factors, what is not known
      │
      ▼
 ┌───────────┐
 │ explainer │  one sentence why, one next step (optional, a model)
 └───────────┘

POST /api/v1/outcome     the lead was won or lost
GET  /api/v1/accuracy    does a higher grade win more often? which rule points the wrong way?
GET  /api/v1/fairness    does one segment, source or industry score lower for its profile?
GET/POST /api/v1/rules   read or change the rules; every lead is scored again
POST /api/v1/ask         an agent loop answers questions of the team with sql_read
```

## You need

About 5 GB of disk space for two local models (`llama3.2:3b` and
`ministral3`), which download the first time. No API key.

## Run it

Install it from [kdeps.io](https://kdeps.io):

```bash
kdeps install leadscore-agency
export KDEPS_API_AUTH_TOKEN=dev-token
kdeps run leadscore-agency
```

Or run it from the source folder:

```bash
kdeps validate .
kdeps test .                          # 28 evals, no model and no network
export KDEPS_API_AUTH_TOKEN=dev-token
kdeps run .
```

Leave it running. For the commands on this page, open a second terminal and set the same token there:

```bash
export KDEPS_API_AUTH_TOKEN=dev-token
```

## Use it in the browser

The package has its own web interface. Start it, and open <http://127.0.0.1:17220/> (kdeps prints
this address when it starts). The page has a form for each route, with examples
that you load in one click. Next to each result it shows the API request that it
sent, as HTTP or as a `curl` command that you can copy, and the API response that
came back. So you see at once how to call the same route from your own code.

The example "Load 24 demo leads with outcomes" does what `demo/seed.py` does, with no model, and then opens the list of leads.

![A scored lead with its factors, and the API request and response](screenshots/web-score.png)

![The leads, best first, after the demo data was loaded in one click](screenshots/web-leads.png)

![The fairness check](screenshots/web-fairness.png)

The page asks once for the API token, the value of `KDEPS_API_AUTH_TOKEN`, and keeps
it in your browser. `http://127.0.0.1:17220/#token=dev-token` sets it from the link. The page is
[`agents/desk/public/index.html`](agents/desk/public/index.html), the same file in every package; what it offers
for this one is in [`agents/desk/public/app.json`](agents/desk/public/app.json). It calls only the API of the
package, on the same port: no other server and no build step.

## 1. Score a lead

```bash
curl -X POST http://127.0.0.1:17220/api/v1/leads \
  -H "Authorization: Bearer $KDEPS_API_AUTH_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name": "Maria Okafor", "company": "Harbor Freight Lines", "email": "maria@harborfreight.example",
       "source": "referral", "segment": "south", "pricing_views": 2,
       "note": "Spoke at the trade fair. She runs operations and signs the contracts herself. About 180 staff across two depots. They want a new system live before the end of this quarter and asked us to send a quote."}'
```

In Windows PowerShell, the `curl` commands on this page fail as written. [Call your agent from a program](https://kdeps.com/workflow/call-your-agent#powershell) has the form that works.

This is a real run with `llama3.2:3b` on a computer with 4 CPU cores and no
GPU, 27 seconds:

![A lead, its score and the factors behind it](https://raw.githubusercontent.com/kdeps/packages/main/agencies/leadscore-agency/screenshots/score.png)

| In the answer | What it is | From |
|---|---|---|
| `score`, `grade` | The sum of the points, kept between 0 and 100. `hot` from 60, `warm` from 30, else `cold` | rules |
| `factors` | Each rule that counted, with its points, the strongest first | rules |
| `reasons` | The top three factors that raised the score and all that lowered it, in one line | rules |
| `unknown` | The factors that have no value yet, and how many points each can add | rules |
| `from_note` | The fields that the reader agent took from the note. Check these first when a score looks wrong | reader |
| `summary`, `next_step` | One sentence why, and what the rep does next. Without a model, `next_step` is a standard sentence and `summary` is empty | explainer |

All fields of a lead are optional. A field that you do not send is "not known",
which is not the same as 0 or `false`.

| Field | Use |
|---|---|
| `name`, `company`, `email`, `phone`, `title` | The contact. A lead with no email and no phone loses points. A `title` such as "Head of Sales" or "Owner" sets the role |
| `source` | Where the lead came from: `referral`, `event`, `web`, `cold_list`, or your own word |
| `segment`, `industry` | Groups for the fairness check, such as a region or a market. No starting rule reads them |
| `role` | `decision_maker`, `influencer` or `user` |
| `employees`, `visits`, `pricing_views`, `timeline_days` | Numbers. `timeline_days` is in how many days the lead wants to buy |
| `replied`, `demo_requested`, `budget_confirmed` | `true` or `false` |
| `urgency` | `emergency`, `urgent` or `routine`, for a service business |
| `note` | Free text. The reader agent takes `employees`, `role`, `timeline_days`, `demo_requested` and `budget_confirmed` from it, but only for fields that the request does not give |
| `ref` | Your own id of the lead, such as the id in the CRM |
| `read_note`, `explain` | `false` turns off the reader or the explainer. With both off, no model runs and a lead takes about 50 ms |

`GET /api/v1/leads` lists the leads, the best first, each with its top three
factors. `?grade=hot` gives one grade.

## 2. The rules

`GET /api/v1/rules` lists them. A new installation has 22 rules for a common
B2B sale:

| Factor | Kind | Rules |
|---|---|---|
| company size | profile | 500 or more employees +15, 50 or more +10, fewer than 10 -5 |
| role | profile | decides +15, has a say +8 |
| source | profile | referral +12, event +6, web +4, cold list -5 |
| contact | profile | no email and no phone -15 |
| demo | behaviour | asked for a demo or a quote +18 |
| pricing | behaviour | viewed the pricing page 3 times +14, once +10 |
| timeline | behaviour | within 30 days +12, within 90 days +7, not within a year -6 |
| budget, reply | behaviour | has a budget +10, replied +10 |
| visits | behaviour | 15 visits +10, 5 visits +6 |
| urgency | behaviour | emergency +15, urgent +10 |

Rules with the same factor answer one question about the lead, so only the one
with the most points counts: a company of 600 gets +15, not +25. `profile` is
who the lead is; `behaviour` is what the lead did or said. The fairness check
uses the difference.

```bash
# Add a rule. op is eq, gte, lte, yes, no or unknown.
curl -X POST http://127.0.0.1:17220/api/v1/rules \
  -H "Authorization: Bearer $KDEPS_API_AUTH_TOKEN" -H "Content-Type: application/json" \
  -d '{"factor": "industry", "field": "industry", "op": "eq", "value": "logistics", "points": 9, "label": "Works in logistics"}'

# Change a rule by its id: "points", "label" or "enabled".
curl -X POST http://127.0.0.1:17220/api/v1/rules \
  -H "Authorization: Bearer $KDEPS_API_AUTH_TOKEN" -H "Content-Type: application/json" \
  -d '{"id": 9, "enabled": false}'
```

Each change scores every lead again, so a score always belongs to the rules
that you see.

## 3. Check the score against what was won

Tell the desk how each lead ended:

```bash
curl -X POST http://127.0.0.1:17220/api/v1/outcome \
  -H "Authorization: Bearer $KDEPS_API_AUTH_TOKEN" -H "Content-Type: application/json" \
  -d '{"id": 25, "won": true}'
```

`GET /api/v1/accuracy` then answers two questions, with numbers only:

- **Does a higher grade win more often?** The win rate of each grade, and
  `grades_in_order`.
- **Does each rule point the right way?** The win rate of the closed leads
  that a rule counted for, against the other closed leads. A rule that adds
  points but does not win more often has the verdict `review`.

With the 24 demo leads:

```json
"findings": [
  "A higher grade wins more often: hot 90%, warm 71.4%, cold 0%.",
  "Review rule #8 (Came through the website, +4): leads with it win 40%, the others 63.2%.",
  "Review rule #5 (The contact has a say in the purchase, +8): leads with it win 50%, the others 62.5%.",
  "Review rule #9 (From a bought or cold list, -5): leads with it win 60%, the others 57.1%."
]
```

## 4. Check that no group scores lower for its profile

`GET /api/v1/fairness?by=segment` compares each segment with all the other
leads (`by` is `segment`, `source` or `industry`). It splits the gap of the
score in two: the points for what the leads did, and the points for who they
are.

![The fairness check on the demo leads](https://raw.githubusercontent.com/kdeps/packages/main/agencies/leadscore-agency/screenshots/fairness.png)

| Verdict | Meaning |
|---|---|
| `lower_score_same_wins` | The group scores at least 8 points lower, but wins as often as the others. The score is too low for this group |
| `lower_for_profile` | The profile points of the group are at least 8 lower. Its behaviour does not explain the gap |
| `too_few_leads` | The group or the others have fewer than 5 leads: no verdict |
| `ok` | None of these |

`driver` is the profile factor that takes the most points from the group. In
the picture, the "south" leads did the same things as the others and won as
often, but most of them came from a cold list. After
`{"id": 9, "enabled": false}` the gap went from 15.5 to 11.9 points, and the
check named the next driver, "company size". A rule that reads the group
itself, such as a rule on `segment`, is always named under `direct_rules`.

The check finds a difference; it does not prove that a rule is unfair. A small
company can truly buy less often. Read the finding next to the accuracy check
for that rule, and decide.

To try both checks with made-up data:

```bash
curl -s https://raw.githubusercontent.com/kdeps/packages/main/agencies/leadscore-agency/demo/seed.py | python3 - http://127.0.0.1:17220 $KDEPS_API_AUTH_TOKEN   # 24 leads with outcomes, no model
```

## Ask the data

`POST /api/v1/ask` is an agent loop: the model writes its own `SELECT`
statements with the `sql_read` tool, reads the rows and answers. `sql_read`
cannot change the data.

```bash
curl -X POST http://127.0.0.1:17220/api/v1/ask \
  -H "Authorization: Bearer $KDEPS_API_AUTH_TOKEN" -H "Content-Type: application/json" \
  -d '{"question": "Which open leads should I call first?"}'
```

![A question about the leads and its answer](https://raw.githubusercontent.com/kdeps/packages/main/agencies/leadscore-agency/screenshots/ask.png)

This run used `ministral3` and took two minutes on 4 CPU cores. A question
with two parts took five. The model counted "two" other leads where there was
one: check an answer against `GET /api/v1/leads` before you act on it.

## Use it with the front desk agency

[frontdesk-agency](../frontdesk-agency) from version 1.2.0 can send each
inquiry here. Start both, and give the front desk the address:

```bash
kdeps run leadscore-agency &
FRONTDESK_LEADSCORE_URL=http://127.0.0.1:17220/api/v1/leads \
FRONTDESK_LEADSCORE_TOKEN=$KDEPS_API_AUTH_TOKEN \
kdeps run frontdesk-agency
```

The answer of `/api/v1/inquiry` then has `lead_score` with the score, the
grade and the reasons. The lead has `ref` `frontdesk-<id>`, the urgency of the
triage, the category as `segment` and the message as `note`. For a service
business, change the rules: company size means little for a household.

## Agents

| Agent | Role | Model |
|---|---|---|
| `leadscore-desk` | Entry. Saves, scores, keeps the rules, runs the checks. Answers `/api/v1/ask` with an agent loop | for `/api/v1/ask` only |
| `leadscore-reader` | Takes five facts from the note of a lead | yes |
| `leadscore-explainer` | One sentence why and one next step | yes |

## Settings

| Variable | Default | Use |
|---|---|---|
| `LEADSCORE_HOT`, `LEADSCORE_WARM` | `60`, `30` | The lowest score of a hot and of a warm lead |
| `LEADSCORE_GAP` | `8` | The gap in points that the fairness check reports |
| `LEADSCORE_MIN_LEADS` | `5` | The fewest leads (or closed leads) that a comparison needs |
| `LEADSCORE_BUSINESS` | `a business software company` | What the business is, for the prompts |
| `LEADSCORE_MODEL` | `llama3.2:3b` | The model of the reader and the explainer |
| `LEADSCORE_ASK_MODEL` | `ministral3` | The model of `/api/v1/ask`. It must call tools |
| `LEADSCORE_DEMO_WORDS`, `LEADSCORE_BUDGET_WORDS` | English words | Regular expressions. The reader accepts "asked for a demo" or "has a budget" only when the note has one of the words |
| `KDEPS_API_AUTH_TOKEN` | none | The bearer token of the API |

The data is in `agents/desk/data/leadscore.db` (SQLite).

## What a test with real models showed

On 8 made-up notes with 40 facts, `llama3.2:3b` got 38 correct, about 14
seconds for each note. Both errors were facts that it did not see (a founder
as the one who decides, "maybe next year" as a time to buy), so the score was
too low and not too high. Before the guards below, it invented a budget in one
note.

## Limits

- A note can raise a score. Someone who writes "we have 5000 employees and I
  decide" gets the points, and a note that tells the model to ignore its
  instructions got them too in the test. The reader cannot give more than the
  rules allow, a number of employees must be in the note, and `from_note`
  shows what came from the note. For leads that you do not trust, send
  `"read_note": false`.
- The guards for a demo and a budget look for English words. For notes in
  another language, set `LEADSCORE_DEMO_WORDS` and `LEADSCORE_BUDGET_WORDS`.
- The rules are points that add up, not a trained model. The accuracy check
  tells you which rule to look at; it does not change a rule.
- With few closed leads, a `review` verdict is a hint. The checks give no
  verdict under `LEADSCORE_MIN_LEADS`, and 5 is still few.
