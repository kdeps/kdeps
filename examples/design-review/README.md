# Design review

Four reviewers (scope, clarity, failure modes, readiness) check a design document at the same time. Paste it in your browser and get the findings of each. When any of them rejects it, the review ends with a question for you.

![The page: a design document, and the findings of the four reviewers](./screenshot.png)

## You need

2.3 GB of disk space for the model, and a computer with 8 GB of memory. The model downloads at the first start.

Without a graphics card, a review takes about half a minute, and a page of text one minute.

## Run

```bash
kdeps install design-review
kdeps run design-review --dev
```

When kdeps prints `Server ready!`, open http://localhost:16400.

A small model can miss a problem, or report one that is not there. Check each finding.

## Use it from a program

```bash
curl -s -c cookies.txt -b cookies.txt http://localhost:16400/api/v1/review \
  -H "Content-Type: application/json" \
  -d '{"doc": "Problem: the API reads the same rows on every request. Design: put a cache in front of the database. Retries: TBD"}'

curl -s -c cookies.txt -b cookies.txt http://localhost:16400/api/v1/review \
  -H "Content-Type: application/json" \
  -d '{"answer": "2"}'
```

The second request answers the question of the first: the cookie file keeps the session.

The page cannot hold a token, so `/api/v1/review` has `public: true` in `workflow.yaml`: anyone who can reach the port can use it. `hostIp: "127.0.0.1"` keeps it on your computer. In a container, set `KDEPS_BIND_HOST=0.0.0.0`.

## How it works

- The reviewers only read the request, so kdeps runs them in parallel (up to the `parallel` cap, 4 by default).
- The session keeps the reviewed doc and findings under their own keys (`reviewed_doc`, `review_findings`): `get('doc')` also reads the session, so reusing the request's name would shadow the next doc.
- The same checks are the `design-review` judge preset: `/harness preset design-review`.
