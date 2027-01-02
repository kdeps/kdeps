---
searchWords: remember the conversation remember a user between requests login cookie remember what I said chat history conversation memory
---

# Session configuration

Sessions let resources persist values across multiple HTTP requests from the same caller using `set('key', val, 'session')`. Configure the storage backend in `workflow.yaml` under the top-level `session:` block.

A browser keeps its session in the `kdeps_session_id` cookie. A client that keeps no cookies sends its own id in the `X-Session-Id` header, the same one on each request. Everybody who has the id has the session: use a random one, such as a UUID, not a user name.

For a value that every next run needs, also without a caller, use [`'saved'`](/reference/workflow/data-access#keep-a-value-for-the-next-run).

This page is HTTP session storage. The conversation of a chat with `loop:` is a different store, set by `loop.session`. See [Chat bots](/workflow/chat-bots#how-the-bot-works), and [Your data on disk](/workflow/data-on-disk#delete-conversations-and-other-personal-data) to delete conversations.

| Type | Persistence | Use Case |
|------|-------------|----------|
| `sqlite` | File-based, survives restart | Production |
| `memory` | Not saved, lost when the workflow stops | Development, short sessions |

A workflow with no `session:` block uses `memory` with a `ttl` of 30 minutes. The values can go sooner: `kdeps run` stops a workflow that got no request for 5 minutes, and that stop clears them (see below).

## Find it on this page

| You want to | Go to |
|---|---|
| Turn sessions on and select where they are kept | [Configuration](#configuration) and [Session types](#session-types) |
| Set how long a session stays | [TTL](#ttl-time-to-live) |
| Save and read a value | [Using sessions](#using-sessions) |
| Make a login, a protected route or a cart | [Examples](#examples) |
| Know how kdeps identifies a caller | [Session ID](#session-id) |
| Keep sessions when a container restarts | [Docker considerations](#docker-considerations) |

## Configuration

```yaml
# workflow.yaml
session:
  type: sqlite                    # "sqlite" or "memory"
  path: "/var/lib/kdeps/sessions.db"  # optional; default ~/.kdeps/http-sessions/NAME.db (NAME is metadata.name). Keep it outside the project folder
  ttl: "30m"                      # Session expiration
  cleanupInterval: "5m"           # Cleanup frequency
```

## Session types

### SQLite (recommended for production)

Saves to a file. The data stays after a restart. In a container, keep the file on a mounted volume. One process at a time can open it, so two containers cannot share it.

### Memory

The values last from one request to the next, until the `ttl` ends or the workflow stops.

`kdeps run` stops an idle workflow after 5 minutes and starts it again at the next request. That stop clears memory sessions. To keep them longer, use `type: sqlite`, or set `deploy.scale.min: 1` so that the workflow does not stop. See [`deploy.scale`](/reference/workflow/configuration).

```yaml
# workflow.yaml
session:
  type: memory
  ttl: "30m"
  cleanupInterval: "5m"
```

## TTL (time to live)

Session expiration durations:

```yaml
# workflow.yaml
ttl: "30s"    # 30 seconds
ttl: "5m"     # 5 minutes
ttl: "1h"     # 1 hour
ttl: "24h"    # 24 hours
ttl: "7d"     # 7 days (168h)
ttl: "1d12h"  # 36 hours
```

The default is `30m`. Each read or write of a value starts its `ttl` again. `kdeps validate` refuses a `ttl` or a `cleanupInterval` that is not a duration.

## Using sessions

### Store data

```yaml
# resources/example.yaml
before:
  # Store user ID
  - set('user_id', '123', 'session')

  # Store preferences
  - set('theme', 'dark', 'session')

  # Increment counter
  - set('visits', default(get('visits', 'session'), 0) + 1, 'session')
```

### Retrieve data

<div v-pre>

```yaml
# resources/example.yaml
chat:
  context:
    prompt: |
      User {{ get('user_id', 'session') }} prefers {{ get('theme', 'session') }}.
      This is visit #{{ get('visits', 'session') }}.
```

</div>

## Examples

### Login session

<div v-pre>

```yaml
# Login resource
actionId: login

validations:
  check:
    - get('username') != ''
    - get('password') != ''
  error:
    code: 400
    message: Username and password required

before:
  # A new session ID for the login
  - renewSession()
  # One user. Save the password with: kdeps secret set admin_password
  - set('authenticated', get('username') == 'admin' && secureEqual(get('password'), secret('admin_password')), 'session')
  - set('user', get('username'), 'session')
  - set('login_time', info('timestamp'), 'session')

apiResponse:
  success: get('authenticated', 'session')
  statusCode: "{{ get('authenticated', 'session') ? 200 : 401 }}"
  response:
    message: "{{ get('authenticated', 'session') ? 'Login successful' : 'Invalid credentials' }}"
```

</div>

### Log in and log out

```yaml
# resources/logout.yaml
actionId: logout
validations:
  routes: [/api/v1/logout]
before:
  - clearSession()
apiResponse:
  success: true
  response:
    message: Logged out
```

- `clearSession()` deletes every value of the session. The next request with the same cookie has an empty session.
- `renewSession()` gives the session a new ID, keeps its values, and sends the new cookie. Call it at each login. Without it, somebody who put a known ID in the browser before the login has the session too (session fixation).
- A client that names its session in the `X-Session-Id` header keeps its ID: `renewSession()` changes nothing for it.
- An answer that streams a chat sends its cookie before the chat starts. Do not call `renewSession()` in a run that streamed text before.

### Protected route

<div v-pre>

```yaml
# resources/example.yaml
actionId: protectedResource

validations:
  check:
    - get('authenticated', 'session') == true
  error:
    code: 401
    message: Authentication required

chat:
  context:
    prompt: "Hello {{ get('user', 'session') }}, how can I help?"
```

</div>

### Shopping cart

```yaml
# resources/add-to-cart.yaml
# Add to cart
actionId: addToCart

before:
  - set('cart', get('cart', 'session') + [get('item')], 'session')

apiResponse:
  success: true
  response:
    cart: get('cart', 'session')
    count: len(get('cart', 'session'))

---
# resources/view-cart.yaml
# View cart
actionId: viewCart

apiResponse:
  success: true
  response:
    items: get('cart', 'session')
    total: sum(map(get('cart', 'session'), .price))
```

`+` joins two lists when one of them is written with `[ ]`. To join two saved lists, use `concat(a, b)`. A cart that is not there yet counts as an empty list, so the first item needs no special case.

### User preferences

<div v-pre>

```yaml
# resources/save-prefs.yaml
# Save preferences
actionId: savePrefs

before:
  - set('language', get('language', 'en'), 'session')
  - set('timezone', get('timezone', 'UTC'), 'session')
  - set('theme', get('theme', 'light'), 'session')

apiResponse:
  success: true
  response:
    message: Preferences saved

---
# resources/get-content.yaml
# Apply preferences
actionId: getContent

chat:
  context:
    prompt: |
      Respond in {{ get('language', 'session') }}.
      Current time of the user: {{ formatDate(now(), 'dddd HH:mm', get('timezone', 'session')) }}
      Question: {{ get('q') }}
```

</div>

### Ask, then answer

A reply can end with a question (`question` plus numbered `options`) and keep what the answer needs in the session. The next request sends `{"answer": "2"}` with the same session cookie. Store under key names the request doesn't use: `get(name)` also reads the session. Full example: [Design review panel](/examples/design-review).

To let kdeps ask for a list of details and keep the answers, use [`harness.output.collect`](/workflow/collect-details).

## Session ID

Each session has a unique ID. Get it with:

```yaml
# resources/example.yaml
session_id: info('sessionId')
```

The cookie `kdeps_session_id` holds the session ID. Each reply sends it again with a lifetime equal to the `ttl`, so a caller who comes back in time keeps the session.

## Cleanup

kdeps removes expired sessions at each `cleanupInterval`.

## Docker considerations

### Persistent volume

For SQLite sessions in Docker:

```yaml
# docker-compose.yml
services:
  myagent:
    volumes:
      - session_data:/data

volumes:
  session_data:
```

```yaml
# workflow.yaml
session:
  type: sqlite
  path: "/data/sessions.db"
```

`kdeps build` makes the folder of `path` in the image, so that the agent can write in the volume. The `docker-compose.yml` of `kdeps build --to package` has this volume already. An image from kdeps 3.49.0 or older stops with `permission denied`: build it again.

### Shared sessions

One process at a time can open a session file, so two containers, or two workflows with the same `path`, cannot share it. With more than one container, send each caller to the same container (sticky sessions), or keep the shared values in a database with the [`sql` component](/workflow/resources/sql).

## Best practices

1. **Use SQLite for production** - Survives restarts
2. **Set appropriate TTL** - Balance security and convenience
3. **Store minimal data** - Session storage is not a database
4. **Handle missing sessions** - Always provide defaults
5. **Secure sensitive data** - Do not store passwords in sessions

## Security notes

- Each session has a unique ID
- Send session IDs only over a secure connection (HTTPS)
- Call `renewSession()` at login and `clearSession()` at logout
- Set reasonable TTL to limit exposure

## See also

- [Workflow configuration](/workflow/configuration) - Full settings reference
- [Data access](/workflow/data-access) - get() and set() usage
- [Docker deployment](/deploy/docker) - Production setup
