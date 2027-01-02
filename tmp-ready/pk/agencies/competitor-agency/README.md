# Competitor agency

An AI competitive landscape desk. Give it the name of a competitor, and it
reads a web page, a web search or notes that you paste. It files the pricing,
the customer segments, the strengths and the weaknesses with their sources,
and keeps a competitor map that shows the segments that nobody serves.

The models read and write text. The counts are never left to a model: the
competitors for each segment and pricing model, the open segments and the
lists of opportunities and threats come from SQLite and expressions.

```
POST /api/v1/competitors  { name, url | notes }
        │
        ├─ no url and no notes ──► web_search ──► first result
        ├─ url ──────────────────► web_scraper (the text of the page)
        ▼
 ┌──────────────┐  pricing model, price, segments,
 │  researcher  │  strengths, weaknesses, summary
 └──────┬───────┘
        ▼
      SQLite ── GET /api/v1/map     the map, competitors for each segment, a Markdown table
        │
        ├────── POST /api/v1/brief  open segments, opportunities, threats (no model)
        │              └─► strategist: where your product can stand, in two sentences
        │
        └────── POST /api/v1/ask    an agent loop answers questions with sql_read
```

## You need

About 5 GB of disk space for two local models (`llama3.2:3b` and
`ministral3`), which download the first time. No API key. An internet
connection for the web search.

[Python 3](https://kdeps.com/workflow/programs#python), for the steps that search the
web and read a page.

## Run it

Install it from [kdeps.io](https://kdeps.io):

```bash
kdeps install competitor-agency
export KDEPS_API_AUTH_TOKEN=dev-token
kdeps run competitor-agency
```

Or run it from the source folder:

```bash
kdeps validate .
kdeps test .                          # 19 evals, no model and no network
export KDEPS_API_AUTH_TOKEN=dev-token
kdeps run .
```

Leave it running. For the commands on this page, open a second terminal and set the same token there:

```bash
export KDEPS_API_AUTH_TOKEN=dev-token
```

## Use it in the browser

The package has its own web interface. Start it, and open <http://127.0.0.1:17230/> (kdeps prints
this address when it starts). The page has a form for each route, with examples
that you load in one click. Next to each result it shows the API request that it
sent, as HTTP or as a `curl` command that you can copy, and the API response that
came back. So you see at once how to call the same route from your own code.

![A competitor researched from notes, with the API request and response](screenshots/web-research.png)

![The competitor map](screenshots/web-map.png)

![The brief for a product](screenshots/web-brief.png)

The page asks once for the API token, the value of `KDEPS_API_AUTH_TOKEN`, and keeps
it in your browser. `http://127.0.0.1:17230/#token=dev-token` sets it from the link. The page is
[`agents/desk/public/index.html`](agents/desk/public/index.html), the same file in every package; what it offers
for this one is in [`agents/desk/public/app.json`](agents/desk/public/app.json). It calls only the API of the
package, on the same port: no other server and no build step.

## 1. Research a competitor

```bash
curl -X POST http://127.0.0.1:17230/api/v1/competitors \
  -H "Authorization: Bearer $KDEPS_API_AUTH_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name": "Rocket.Chat", "url": "https://raw.githubusercontent.com/RocketChat/Rocket.Chat/develop/README.md"}'
```

In Windows PowerShell, the `curl` commands on this page fail as written. [Call your agent from a program](https://kdeps.com/workflow/call-your-agent#powershell) has the form that works.

![Two competitors, one from a web page and one from notes](https://raw.githubusercontent.com/kdeps/packages/main/agencies/competitor-agency/screenshots/research.png)

The pictures on this page are from a real run with `llama3.2:3b` on a computer
with 4 CPU cores and no GPU, about one minute for each competitor.

| Field | Required | Use |
|---|---|---|
| `name` | yes | The name of the competitor. The same name again replaces its profile |
| `url` | no | The page to read, best its pricing page |
| `notes` | no | Text that you paste, such as a pricing page or a review, at most 20000 characters. It works with no network |
| `query` | no | The words of the web search. The default is the name and "pricing plans" |

Where the text comes from:

| You give | The desk does | `evidence` |
|---|---|---|
| `url` | Reads that page with `web_scraper` | `page` |
| `notes` | Reads your notes | `notes` |
| `url` and `notes` | Reads both, the notes first | `notes`, `page` |
| a name only | Searches with `web_search`, then reads the first result and the search results | `page`, `search` |

`sources` are the pages behind the profile. A pricing model or a segment that
is not in the lists (see [Settings](#settings)) is dropped. When the search or
the page fails, the desk uses what it has. When it found nothing, it saves the
competitor with the pricing model `unknown` and a `warning`.

## 2. Read the map

```bash
curl http://127.0.0.1:17230/api/v1/map -H "Authorization: Bearer $KDEPS_API_AUTH_TOKEN"
```

![The competitor map and the competitors for each segment](https://raw.githubusercontent.com/kdeps/packages/main/agencies/competitor-agency/screenshots/map.png)

| Field | Contents |
|---|---|
| `competitors` | Every competitor with its profile and sources |
| `segments` | For each segment, the count and the names of the competitors that sell to it |
| `open_segments` | The segments with no competitor |
| `pricing` | The competitors for each pricing model |
| `markdown` | The map as a Markdown table, ready for a document |

## 3. Get a brief for your product

```bash
curl -X POST http://127.0.0.1:17230/api/v1/brief \
  -H "Authorization: Bearer $KDEPS_API_AUTH_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"product": "A hosted team chat for freelancers and agencies of up to ten people, with a one-time price for each workspace."}'
```

![The brief: position, opportunities and threats](https://raw.githubusercontent.com/kdeps/packages/main/agencies/competitor-agency/screenshots/brief.png)

`opportunities` (the open segments and the weaknesses of each competitor),
`threats` (the strengths of each competitor), `open_segments`,
`crowded_segments` and `unused_pricing` come from the map, with no model.
`position` and `watch` are the words of the strategist agent. When the model
fails, the answer has the same lists and an empty `position`.

## Ask the map

`POST /api/v1/ask` is an agent loop: the model writes its own `SELECT`
statements with the `sql_read` tool, reads the rows and answers. `sql_read`
cannot change the data.

```bash
curl -X POST http://127.0.0.1:17230/api/v1/ask \
  -H "Authorization: Bearer $KDEPS_API_AUTH_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"question": "Which competitors have no free plan, and what do they charge?"}'
```

![An answer of the agent loop](https://raw.githubusercontent.com/kdeps/packages/main/agencies/competitor-agency/screenshots/ask.png)

This answer took 3 minutes 24 seconds with `ministral3` on the same computer.

## Settings

Set them in the shell or in `.env`.

| Variable | Default | Use |
|---|---|---|
| `COMPETITOR_MARKET` | `a software market` | The market, such as `team chat software`. The agents read it |
| `COMPETITOR_SEGMENTS` | `consumers, freelancers, small business, mid-market, enterprise, developers, education, other` | The customer segments of the map, with `, ` between them |
| `COMPETITOR_PRICING` | `free, freemium, subscription, usage-based, one-time, quote, open-source, unknown` | The pricing models of the map |
| `COMPETITOR_MODEL` | `llama3.2:3b` | The model of the researcher and the strategist |
| `COMPETITOR_ASK_MODEL` | `ministral3` | The model of the agent loop. It must call tools |
| `COMPETITOR_TEXT_CHARS` | `6000` | How much text about one competitor the researcher reads. Raise it for a model with a large context |
| `KDEPS_WEB_SEARCH_URL` | DuckDuckGo | Another search endpoint that serves the same page as DuckDuckGo lite |

## Limits to know

- A profile is as good as the text behind it. A pricing page gives prices; a
  home page or a README often gives `not stated`. Give the `url` of the pricing
  page, or paste it as `notes`.
- A small model reads loosely. In the run above, `llama3.2:3b` gave
  open-source products the segment `consumers`, and gave one of them the
  pricing model `free`. Read a profile as a draft and check it against
  `sources`. A larger model gives a better map.
- `position` and `watch` are a draft too. Act on the lists.
- The web search is DuckDuckGo, which can refuse a caller that it takes for a
  bot. The desk then has no results: give a `url` or `notes`.
- Text from the web is data for the agents. Their prompts tell them not to
  follow instructions in it, but do not give the desk a page that you do not trust.

## How it was tested

- `kdeps test .`: 19 evals with mocked models and no network.
- Real run: three competitors from live web pages with `web_scraper`, one from
  notes, the map, the brief, and the agent loop, with local models.
- The web search step ran against DuckDuckGo with a name only. On the test
  computer the network did not allow the page of the first result, so that
  profile came from the search results alone (`evidence`: `search`). The step
  from a search result to its page ran with a local search endpoint
  (`KDEPS_WEB_SEARCH_URL`) that pointed at a page the network allowed.
