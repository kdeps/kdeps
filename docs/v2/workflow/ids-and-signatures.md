# Ids, hashes, signatures and tokens

An agent that takes an order needs a number for it. An agent that gets a webhook has to know that the sender is who they say. An agent that calls another service often has to sign its request, or to send a token. A model cannot do this work: it cannot make a random number, and it cannot compute a hash. kdeps does it in a step.

| You want | Write |
|---|---|
| A new id that no other call gives | [`uuid()`](#a-new-id) |
| A code that a person types, or a random name | [`randomText(6, 'digits')`](#random-values) |
| A random number, a random item of a list, a list in a random order | `random(1, 6)`, `sample(list)`, `shuffle(list)` |
| The same short key for the same text, to find doubles or to name a cache entry | [`hash(text)`](#the-hash-of-a-text) |
| To check the signature of a webhook | [`secureEqual(signature, hmac(key, data))`](#check-the-signature-of-a-webhook) |
| To sign a request to another service | [`hmac(key, data)`](#sign-a-request) |
| To give a caller a token that says who they are | [`jwt(claims, key)`](#make-a-token) |
| To check the token of a caller | [`jwtVerify(token, key)`](#check-a-token) |
| A text as hex or base64, or a URL value as text | `toHex`, `fromHex`, `toBase64`, `fromBase64`, `toBase64Url`, `fromBase64Url`, `urlencode`, `urldecode` |

## A new id

`uuid()` gives an id such as `7c121da1-5241-4e18-be67-636fb02d92b0`. Every call gives another one, on any computer, so two agents never make the same id.

<div v-pre>

```yaml
# resources/order.yaml
actionId: order
before:
  - set('orderId', uuid())
apiResponse:
  response:
    id: "{{ get('orderId') }}"
```

</div>

`uuid(7)` gives an id that starts with the time. Such ids sort in the order they were made, which keeps a database index small. Use it for the key of a table.

Call `uuid()` one time in `before:` and read the value with `get()`. Each <span v-pre>`{{ uuid() }}`</span> in a file is a new id.

## Random values

| Write | You get |
|---|---|
| `random()` | A number from 0 up to 1, such as `0.4172` |
| `random(1, 6)` | A whole number from 1 to 6, both included |
| `randomText(8)` | 8 letters and digits, such as `zvhV1Orx` |
| `randomText(6, 'digits')` | 6 digits, such as `043601`: a code to type |
| `randomText(10, 'lower')` | Small letters. The other names are `upper`, `letters` and `hex` |
| `randomText(4, 'ACDEFHJK')` | 4 signs out of your own list |
| `sample(list)` | One random item of a list |
| `sample(list, 3)` | A list of 3 different random items |
| `shuffle(list)` | The whole list in a random order |

The numbers come from the random source of the operating system. Nobody can guess the next one, so `randomText` is safe for a login code, a password for a new account or a link to reset one.

<div v-pre>

```yaml
# resources/invite.yaml
actionId: invite
before:
  - set('code', randomText(6, 'digits'))
  - set('reviewer', sample(['ann', 'bob', 'cy']))
apiResponse:
  response:
    code: "{{ get('code') }}"
    reviewer: "{{ get('reviewer') }}"
```

</div>

A random value is another one in each run. In [`kdeps test`](/workflow/testing), check its shape and not its value:

```yaml
evals:
  - name: gives a code of six digits
    request:
      method: POST
      path: /invite
    assert:
      body:
        jsonPath:
          - path: $.data.code
            matches: '^\d{6}$'
```

## The hash of a text

`hash(text)` gives 64 hex signs. The same text always gives the same hash, and a text that differs in one letter gives a hash that is not like it at all. Nobody can get the text back from the hash.

Use it to see if you had this text before, without keeping the text:

<div v-pre>

```yaml
# resources/seen.yaml
actionId: seen
before:
  - set('key', hash(lower(trim(get('email')))))
apiResponse:
  response:
    key: "{{ get('key') }}"
```

</div>

| Write | You get |
|---|---|
| `hash(text)` | SHA-256 as hex, 64 signs |
| `hash(text, 'md5')` | MD5, 32 signs. Some services ask for it, for example for a picture address of Gravatar |
| `hash(text, 'sha1')`, `'sha384'`, `'sha512'` | The other algorithms |
| `hash(text, 'sha256', 'base64')` | The same hash, written as base64. `'base64url'` is the form for a link |

Do not keep a password as a hash of this kind. A password needs a slow hash with salt, which a database or a login service has.

## Check the signature of a webhook

A service that sends you a webhook (GitHub, Stripe, Shopify) signs the body with a secret that only you and the service know. It sends the signature in a header. Your agent computes the same signature and compares the two. A sender who does not know the secret cannot make the signature.

```yaml
# resources/hook.yaml
actionId: hook
validations:
  check:
    - secureEqual(request.headers['X-Hub-Signature-256'], 'sha256=' + hmac(env('GITHUB_WEBHOOK_SECRET'), request.rawBody))
  error:
    code: 403
    message: The signature does not fit.
apiResponse:
  response:
    ok: true
```

- `hmac(key, data)` gives the HMAC-SHA256 of the data as hex. `request.rawBody` is the body as it came, byte for byte.
- `secureEqual(a, b)` is true when the two texts are the same. It is false when one of them is empty, so a request without the header does not pass. It takes the same time for a wrong signature as for one that is nearly right. `==` does not, and that tells an attacker how much of a guess was right.

The services differ in the header, the algorithm and the way they write the signature:

| Service | Write |
|---|---|
| GitHub | `'sha256=' + hmac(secret, request.rawBody)`, header `X-Hub-Signature-256` |
| Shopify | `hmac(secret, request.rawBody, 'sha256', 'base64')`, header `X-Shopify-Hmac-Sha256` |
| Slack | `'v0=' + hmac(secret, 'v0:' + request.headers['X-Slack-Request-Timestamp'] + ':' + request.rawBody)`, header `X-Slack-Signature` |
| A service that still signs with SHA-1 | `hmac(secret, request.rawBody, 'sha1')` |

A [webhook listener](/reference/workflow/input-sources#listeners) checks a signature with `verify:` and needs none of this.

## Sign a request

Some services want a signature on each request that you send. Compute it in `before:` and send it in a header.

<div v-pre>

```yaml
# resources/send.yaml
actionId: send
before:
  - set('time', string(now().Unix()))
  - "set('body', toJSON({order: get('order'), amount: get('amount')}))"
  - set('signature', hmac(secret('PARTNER_KEY'), get('time') + '.' + get('body')))
component:
  name: http_request
  with:
    method: POST
    url: https://partner.example.com/orders
    headers:
      Content-Type: application/json
      X-Timestamp: "{{ get('time') }}"
      X-Signature: "{{ get('signature') }}"
    data: "{{ get('body') }}"
```

</div>

Sign the same text that you send. Here the body is made one time, as a text, and that text is signed and sent.

For a user name and a password in a header, write <span v-pre>`"Basic {{ toBase64(secret('API_USER') + ':' + secret('API_PASS')) }}"`</span>, or use a [named connection](/reference/resources/http-client#authentication).

## Make a token

A token (JWT) is a short text that says who the holder is and how long that counts. Your agent signs it, and later any service that has the key can check it without a database.

<div v-pre>

```yaml
# resources/login.yaml
actionId: login
before:
  - "set('token', jwt({sub: get('user'), role: 'member'}, secret('JWT_SECRET'), {expires: '1h'}))"
apiResponse:
  response:
    token: "{{ get('token') }}"
```

</div>

- The first value holds the claims: what the token says. `sub` is the user by custom. kdeps adds `iat`, the time of signing.
- The second value is the key. A text is a shared secret, and kdeps signs with HS256. Use a long random text: `kdeps secret set JWT_SECRET`.
- `expires` is how long the token counts: `'15m'`, `'1h'`, `'7d'`, or a number of seconds. Always set it.

Put the whole line in quotes. Without them YAML reads the `: ` inside `{ }` as its own.

### A token for GitHub, Google and others

Some services give you a private key file and want a token signed with it. Give the text of the file as the key, and kdeps signs with RS256 (an RSA key) or ES256 (an EC key):

<div v-pre>

```yaml
# resources/github-app.yaml
actionId: appToken
before:
  - "set('appJwt', jwt({iss: env('GITHUB_APP_ID')}, secret('GITHUB_APP_KEY'), {expires: '9m'}))"
component:
  name: http_request
  with:
    method: POST
    url: "https://api.github.com/app/installations/{{ env('GITHUB_INSTALLATION_ID') }}/access_tokens"
    headers:
      Authorization: "Bearer {{ get('appJwt') }}"
      Accept: application/vnd.github+json
```

</div>

Save the key with `kdeps secret set GITHUB_APP_KEY < app.private-key.pem`: the value comes from the file. A key in an environment variable often has `\n` where its lines ended: kdeps reads that too.

| Setting | What it does |
|---|---|
| `expires` | How long the token counts |
| `algorithm` | `HS256`, `HS384`, `HS512` for a secret; `RS256`, `RS384`, `RS512` for an RSA key; `ES256`, `ES384` for an EC key. Leave it out and kdeps takes the first that fits the key |
| `kid` | The id of the key, for a reader that has several |
| `header` | More fields for the header of the token |

## Check a token

`jwtVerify(token, key)` gives a record:

| Field | What it holds |
|---|---|
| `valid` | `true` when the signature fits the key and the token has not expired |
| `reason` | Why the token is not valid, such as `the token expired 5 minutes ago` |
| `claims` | What the token says. Empty when the token is not valid, so no step can use the claims of a forged token |
| `header` | The header of the token |

<div v-pre>

```yaml
# resources/me.yaml
actionId: me
before:
  - set('auth', jwtVerify(request.headers['X-User-Token'], secret('JWT_SECRET')))
validations:
  check:
    - jwtVerify(request.headers['X-User-Token'], secret('JWT_SECRET')).valid
  error:
    code: 401
    message: Log in again.
apiResponse:
  response:
    user: "{{ get('auth').claims.sub }}"
    role: "{{ get('auth').claims.role }}"
```

</div>

The token can have `Bearer ` in front of it, as it has in an `Authorization` header.

The key decides which tokens count:

| The key is | Tokens that can be valid |
|---|---|
| A text (a shared secret) | HS256, HS384, HS512 |
| A public key file or a certificate (`-----BEGIN PUBLIC KEY-----`) | RS256, RS384, RS512, ES256, ES384 |
| The JWKS document of a login service | The same. kdeps takes the key that the `kid` of the token names |

A token that names another kind of algorithm than the key has is never valid, and neither is a token without a signature. This closes the known ways to forge a token.

| Setting | The token is valid only when |
|---|---|
| `issuer` | Its claim `iss` is this text |
| `audience` | Its claim `aud` is this text, or a list that holds it |
| `algorithm` | It is signed with this algorithm |
| `leeway` | (`'30s'`) How far the clock of the signer may differ from yours |

### The tokens of a login service

A login service (Auth0, Clerk, Keycloak, Google) signs its tokens with a private key and shows the public keys at an address, as a JWKS document. Read the document in one step and check the token in the next:

<div v-pre>

```yaml
# resources/keys.yaml
actionId: keys
component:
  name: http_request
  with:
    url: https://login.example.com/.well-known/jwks.json
    cache:
      ttl: 1h
```

</div>

<div v-pre>

```yaml
# resources/profile.yaml
actionId: profile
flow:
  requires: [keys]
before:
  - "set('auth', jwtVerify(request.headers['X-User-Token'], get('keys').body, {issuer: 'https://login.example.com/', audience: 'my-api'}))"
apiResponse:
  success: "{{ get('auth').valid }}"
  response:
    user: "{{ get('auth').claims.sub }}"
    reason: "{{ get('auth').reason }}"
```

</div>

Always set `issuer` and `audience` here. Without them a token that the service made for another app counts too.

`jwtDecode(token)` reads the `header` and the `claims` of a token and does not check anything. Anyone can write such a token. Use it only to look at a token, never to decide who the caller is.

## Other forms of a text

| Write | You get |
|---|---|
| `toHex('abc')` | `616263` |
| `fromHex('616263')` | `abc` |
| `toBase64('a?b>c')` | `YT9iPmM=` |
| `toBase64Url('a?b>c')` | `YT9iPmM`: base64 with `-` and `_` and no `=`, for a link or a file name |
| `fromBase64Url(text)` | The text again. It reads both forms of base64 |
| `urlencode('a b&c')` | `a+b%26c`, for a value in a URL. See [Web addresses](/workflow/web-addresses) for a whole address. |
| `urldecode('a+b%26c')` | `a b&c` |

## When something is wrong

| You see | Do this |
|---|---|
| `sha256()`, `md5()`, `uuid4()`, `randomInt()` ... `is not a function of kdeps; write ...` | `kdeps validate` names the function to write. |
| `the value "uuid()" has no {{ }}, so the caller gets this text` | In `response:` a value alone is a text. Write <span v-pre>`"{{ uuid() }}"`</span>. |
| `hmac: the key is empty` | The secret or the environment variable has no value. An empty key would make a signature that anyone can make, so the step stops. |
| `hash(): unknown algorithm` | The algorithms are `sha256`, `sha1`, `sha384`, `sha512` and `md5`. |
| `did not find expected key` or `mapping values are not allowed` on a line with `{ }` | Put the whole line in quotes: `"set('t', jwt({sub: 'ann'}, secret('K')))"`. |
| A signature never fits | Sign `request.rawBody`, not a field of the body. Check that the secret is the one of this webhook, and whether the service wants hex or base64. |
| `the token is signed with RS256, which needs the public key of the signer, and the key is a shared secret` | Give the public key or the JWKS document of the service as the key. |
| `the private key has a password` | Save the key without a password: `openssl pkey -in key.pem -out plain.pem`. |

## Limits

- kdeps signs and checks tokens with HS, RS and ES algorithms. It has no PS256 and no EdDSA.
- kdeps does not make encrypted tokens (JWE).
- `hash()` is not for passwords.
