# Add login and sessions to an API

Build an API with three endpoints: `POST /login` checks a
username and password and starts a session. `GET /session` returns the session
data but only for a logged-in caller. `POST /logout` ends the session. Session state persists in SQLite.

A session is key/value storage for each caller. It stays across requests.
kdeps gives a session id automatically and tracks it with a cookie. With
`session.type: sqlite`, kdeps writes session data to a file, so the data stays
after a server restart.

One step is a Python script, so [install uv](/workflow/resources/python#install-uv) one time before you start.

## Step 1: create the project

```bash
mkdir session-api
cd session-api
mkdir resources
```

## Step 2: configure sessions

Create `workflow.yaml`:

```yaml
# workflow.yaml
apiVersion: kdeps.io/v1
kind: Workflow

metadata:
  name: session-api
  version: "1.0.0"
  targetActionId: sessionResponse

deploy:
  apiServer:
    portNum: 16395
    routes:
      - path: /api/v1/login
        methods: [POST]
      - path: /api/v1/session
        methods: [GET, POST]
      - path: /api/v1/logout
        methods: [POST]
  runtime:
    pythonVersion: "3.12"
session:
  type: sqlite                 # persist to a file
  # no path: the db is ~/.kdeps/http-sessions/session-api.db, outside the project and its git history
  ttl: 30m                     # session expires 30 minutes after last use
  cleanupInterval: 5m          # sweep expired sessions every 5 minutes
```

## Step 3: handle login

Create `resources/check-login.yaml`. Python checks the credentials and prints
the answer:

<div v-pre>

```yaml
# resources/check-login.yaml
actionId: checkLogin
name: Check the username and password
validations:
  routes: [/api/v1/login]
  required:
    - username                  # 400 if either field is missing
    - password
component:
  name: python
  with:
    script: |
      import json, os
      username = os.environ.get("USERNAME", "")
      password = os.environ.get("PASSWORD", "")
      # Demo credentials: admin / secret
      print(json.dumps({"valid": username == "admin" and password == "secret"}))
    env:
      USERNAME: "{{ get('username') }}"
      PASSWORD: "{{ get('password') }}"
    timeout: 10s
```

</div>

Create `resources/login.yaml`. It reads the answer and starts the session:

<div v-pre>

```yaml
# resources/login.yaml
actionId: loginHandler
name: Login handler
flow:
  requires: [checkLogin]
validations:
  routes: [/api/v1/login]
  check:
    - "{{ get('checkLogin').valid }}"   # a wrong login stops here
  error:
    code: 401
    message: "invalid credentials"
before:
  - "renewSession()"                      # a new session ID for the logged-in caller
  - "set('user_id', get('username'), 'session')"
  - "set('logged_in', 'true', 'session')"
apiResponse:
  success: true
  response:
    message: "login successful"
    user_id: "{{ get('user_id', 'session') }}"
```

</div>

The `before:` block runs only if the check passes. `renewSession()` gives the
session a new ID, so an ID that somebody else put in the browser before the login
is worth nothing. Then two values go into the session. A wrong username or password gets HTTP 401 and no session.

## Step 4: guard the session endpoint

Create `resources/session.yaml`:

<div v-pre>

```yaml
# resources/session.yaml
actionId: sessionHandler
name: Session handler
validations:
  routes: [/api/v1/session]
  check:
    - "{{ get('logged_in', 'session') == 'true' }}"   # must be logged in
  error:
    code: 401
    message: "not logged in"
apiResponse:
  success: true
  response:
    user_id: "{{ get('user_id', 'session') }}"
    logged_in: "{{ get('logged_in', 'session') }}"
    all_session: "{{ session() }}"
```

</div>

`session()` returns the whole session as an object.

## Step 5: log out

Create `resources/logout.yaml`. `clearSession()` deletes every value of the session:

```yaml
# resources/logout.yaml
actionId: logoutHandler
name: Logout handler
validations:
  routes: [/api/v1/logout]
before:
  - "clearSession()"
apiResponse:
  success: true
  response:
    message: "logged out"
```

## Step 6: wire the target resource

Create `resources/response.yaml`:

<div v-pre>

```yaml
# resources/response.yaml
actionId: sessionResponse
name: Response
flow:
  requires: [loginHandler, sessionHandler, logoutHandler]
apiResponse:
  success: true
  response:
    endpoint: "{{ get('path') }}"
    user_id: "{{ get('user_id', 'session') }}"
```

</div>

Only one of the three handlers runs for each request. The `routes` validation of
the others skips them.

## Step 7: validate and run

In PowerShell on Windows, the commands below have a different form: see [On Windows](/examples/#on-windows).

```bash
kdeps validate .
export KDEPS_API_AUTH_TOKEN=dev-token
kdeps run .
```

Log in, saving the session cookie:

```bash
curl -c cookies.txt -X POST http://localhost:16395/api/v1/login \
  -H "Authorization: Bearer $KDEPS_API_AUTH_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"username": "admin", "password": "secret"}'
```

```json
{"success": true, "data": {"endpoint": "/api/v1/login", "user_id": "admin"}}
```

Call the guarded endpoint with the cookie:

```bash
curl -b cookies.txt http://localhost:16395/api/v1/session \
  -H "Authorization: Bearer $KDEPS_API_AUTH_TOKEN"
```

```json
{"success": true, "data": {"endpoint": "/api/v1/session", "user_id": "admin"}}
```

Log out. From now on, the same cookie gets HTTP 401, as a call without a cookie does:

```bash
curl -b cookies.txt -X POST http://localhost:16395/api/v1/logout \
  -H "Authorization: Bearer $KDEPS_API_AUTH_TOKEN"
curl -b cookies.txt http://localhost:16395/api/v1/session \
  -H "Authorization: Bearer $KDEPS_API_AUTH_TOKEN"
```

```json
{"success": false, "error": {"code": "PREFLIGHT_FAILED", "message": "not logged in"}}
```

## Next steps

- [Session and memory](/workflow/sessions) - full session configuration
- [Validation and control flow](/workflow/validation) - `check`, `required`, `error`
- [python component](/workflow/resources/python) - packages, virtual environments
- [Unified API](/workflow/data-access) - `get`, `set`, storage scopes
