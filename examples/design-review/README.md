# Design review

Four reviewers (scope, clarity, failure modes, readiness) check a design document at the same time. When any of them rejects it, the reply ends with a question, and your next request answers it.

![A design document goes in, and the findings of the four reviewers come back](./screenshot.png)

## Run

```bash
kdeps install design-review
kdeps exec design-review --dev
```

## Try it

In another terminal:

```bash
curl -s -c cookies.txt -b cookies.txt http://localhost:16400/api/v1/review \
  -H "Authorization: Bearer $(kdeps config --token)" \
  -H "Content-Type: application/json" \
  -d '{"doc": "Problem: the API reads the same rows on every request. Design: put a cache in front of the database. Retries: TBD"}'

curl -s -c cookies.txt -b cookies.txt http://localhost:16400/api/v1/review \
  -H "Authorization: Bearer $(kdeps config --token)" \
  -H "Content-Type: application/json" \
  -d '{"answer": "2"}'
```

The second request answers the question of the first: the cookie file keeps the session. The model (about 2.3 GB) downloads on the first request.

## How it works

- The reviewers only read the request, so kdeps runs them in parallel (up to the `parallel` cap, 4 by default).
- The session keeps the reviewed doc and findings under their own keys (`reviewed_doc`, `review_findings`): `get('doc')` also reads the session, so reusing the request's name would shadow the next doc.
- The same checks are the `design-review` judge preset: `/harness preset design-review`.
