# Session Management Example

This example demonstrates session management with persistent SQLite storage in kdeps.

## Features

- SQLite-backed persistent session storage
- Session TTL (time-to-live) configuration
- Python-based credential validation
- Session data storage and retrieval
- Automatic cleanup of expired sessions

## Session Configuration

Sessions are configured in `workflow.yaml`:

```yaml
session:
  type: "sqlite"              # Storage type: "sqlite" or "memory"
  ttl: "30m"                  # Session expiration time
  cleanupInterval: "5m"       # Cleanup interval for expired sessions
```

### Configuration Options

- **type**: `"sqlite"` (persistent) or `"memory"` (in-memory, lost on restart)
- **path**: Path to the SQLite database file (default: `~/.kdeps/http-sessions/session-auth.db`). Keep it outside the project folder: session data does not belong in its git history.
- **ttl**: Session expiration time in Go duration format (e.g., `"30m"`, `"1h"`, `"24h"`)
- **cleanupInterval**: How often to clean up expired sessions (e.g., `"5m"`, `"1h"`)

## Run Locally

```bash
# From examples/session-auth directory
kdeps run workflow.yaml --dev

# Or from root
kdeps run examples/session-auth/workflow.yaml --dev
```

## Test

### 1. Login (Validate Credentials)

```bash
# Save cookie for session persistence
curl -X POST http://localhost:16395/api/v1/login \
  -H "Authorization: Bearer $(kdeps config --token)" \
  -H "Content-Type: application/json" \
  -d '{"username": "admin", "password": "secret"}' \
  -c cookies.txt
```

**Response (success)**:
```json
{
  "success": true,
  "data": {
    "endpoint": "/api/v1/login",
    "login": {"data": {"message": "Login successful", "user_id": "admin"}, "success": true},
    "session": {"logged_in": "true", "login_time": "2026-01-30T08:14:56Z", "user_id": "admin"},
    "user_id": "admin",
    "logged_in": "true",
    "login_time": "2026-01-30T08:14:56Z"
  }
}
```

**Response (invalid credentials)**, HTTP 401:
```bash
curl -X POST http://localhost:16395/api/v1/login \
  -H "Authorization: Bearer $(kdeps config --token)" \
  -H "Content-Type: application/json" \
  -d '{"username": "wrong", "password": "wrong"}'
```

```json
{
  "success": false,
  "error": {"code": "PREFLIGHT_FAILED", "message": "Invalid credentials"}
}
```

### 2. Access Session Data (with cookie)

```bash
# Use the saved cookie to access session
curl http://localhost:16395/api/v1/session -b cookies.txt \
  -H "Authorization: Bearer $(kdeps config --token)"
```

**Response**:
```json
{
  "success": true,
  "data": {
    "endpoint": "/api/v1/session",
    "session": {"logged_in": "true", "login_time": "2026-01-30T08:14:56Z", "user_id": "admin"},
    "user_id": "admin",
    "logged_in": "true",
    "login_time": "2026-01-30T08:14:56Z"
  }
}
```

### 3. Log out

```bash
curl -X POST http://localhost:16395/api/v1/logout -b cookies.txt \
  -H "Authorization: Bearer $(kdeps config --token)"
```

This deletes every value of the session. Step 2 then gives HTTP 401.

### 4. Access Session Without Login (401 Unauthorized)

```bash
# Without cookie - returns 401
curl http://localhost:16395/api/v1/session \
  -H "Authorization: Bearer $(kdeps config --token)"
```

**Response**:
```json
{
  "success": false,
  "error": {"code": "PREFLIGHT_FAILED", "message": "Not logged in. Please login first."}
}
```

## Structure

```
session-auth/
├── workflow.yaml                    # Workflow with session configuration
└── resources/
    ├── check-login.yaml            # Python checks the username and password
    ├── login-handler.yaml          # 401, or sets the session
    ├── logout-handler.yaml         # Deletes the session
    ├── session-handler.yaml        # Returns session data (requires login)
    └── session-response.yaml       # API response (target)
```

## Resources

### checkLogin (check-login.yaml)

Python checks the credentials and prints `{"valid": true}` or `{"valid": false}`.
The username and password reach the script through `env:`, not pasted into the
code, so a caller cannot send code that runs.

### loginHandler (login-handler.yaml)

Reads the answer. A wrong login gets HTTP 401. A correct one sets the session:

```yaml
validations:
  check:
    - "{{ get('checkLogin').valid }}"
  error:
    code: 401
    message: "Invalid credentials"

before:                            # runs only when the check passes
  - "renewSession()"                # a new session ID at each login
  - "set('user_id', get('username'), 'session')"
  - "set('logged_in', 'true', 'session')"
```

### sessionHandler (session-handler.yaml)

Returns the session data to a caller who is logged in, and HTTP 401 to others:

```yaml
validations:
  check:
    - "{{ get('logged_in', 'session') == 'true' }}"
```

### logoutHandler (logout-handler.yaml)

Deletes every value of the session with `clearSession()`.

### sessionResponse (session-response.yaml)

The target resource. It puts the outputs of the other resources in one response.

## Demo Credentials

- **Username**: `admin`
- **Password**: `secret`

This login is in `check-login.yaml` and everyone can read it here. Before you use the example for real, replace it with your own: keep the password with `kdeps secret set`, not in the file.

## Session Storage Details

### SQLite Schema

Sessions are stored in SQLite with the following schema:

```sql
CREATE TABLE sessions (
    session_id TEXT NOT NULL,
    key TEXT NOT NULL,
    value TEXT NOT NULL,
    created_at INTEGER NOT NULL,
    accessed_at INTEGER NOT NULL,
    expires_at INTEGER,
    PRIMARY KEY (session_id, key)
);
```

### Persistent vs In-Memory

- **SQLite** (`type: "sqlite"`): Persists across restarts, stored on disk
- **Memory** (`type: "memory"`): Lost on restart, faster for development

## Use Cases

1. **User Authentication**: Validate credentials with Python
2. **Session Management**: Store and retrieve session data
3. **Multi-Step Forms**: Store form data across requests
4. **User Preferences**: Store user settings temporarily
