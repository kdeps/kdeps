# Web addresses

An agent reads the links of a page, calls an API with the words of a user, sends a link in an email, and remembers which pages it has seen. Each of these needs a web address (a URL) that is right in every sign. A model often gets one sign wrong. kdeps does this work in a step.

| You want | Write |
|---|---|
| The host, the path or a query value of an address | [`urlParse(address).host`](#the-parts-of-an-address) |
| To know if a text is a web address | [`isUrl(text)`](#is-it-an-address) |
| An address with the words of a user in it | [`urlBuild(address, {query: {...}})`](#build-an-address) |
| The whole address of a link on a page | [`urlJoin(page, link)`](#the-links-of-a-page) |
| One form for two addresses of the same page | [`urlClean(address)`](#one-form-for-the-same-page) |
| A record as a query, and a query as a record | [`queryString(record)`, `parseQuery(text)`](#query-values) |
| The address of the request that the agent got | [`request.url`](#the-address-of-your-agent) |

## The parts of an address

`urlParse(address)` gives a record with the parts of the address.

<div v-pre>

```yaml
# resources/answer.yaml
actionId: answer
before:
  - set('link', urlParse('https://shop.example.co.uk:8443/files/My%20File.pdf?page=2&tag=a&tag=b#top'))
apiResponse:
  response:
    host: "{{ get('link').host }}"           # shop.example.co.uk
    domain: "{{ get('link').domain }}"       # example.co.uk
    file: "{{ get('link').file }}"           # My File.pdf
    page: "{{ get('link').query.page }}"     # 2
    tags: "{{ get('link').query.tag }}"      # ["a", "b"]
```

</div>

| Field | Value for the address above |
|---|---|
| `valid` | `true`. It is `false` for a text that is not a whole address, and `reason` then says why. |
| `scheme` | `https` |
| `host` | `shop.example.co.uk`, in small letters and without the port |
| `port` | `8443`. An address with no port has the port of its scheme: 443 for `https`, 80 for `http`. |
| `domain` | `example.co.uk`, the name that someone registered |
| `subdomain` | `shop` |
| `origin` | `https://shop.example.co.uk:8443`, the address with no path |
| `path` | `/files/My File.pdf`, decoded |
| `file` | `My File.pdf`, the last part of the path |
| `extension` | `pdf`, in small letters |
| `query` | `{page: '2', tag: ['a', 'b']}`. A name that is given more than once has a list. Every value is a text. |
| `queryText` | `page=2&tag=a&tag=b` |
| `fragment` | `top`, the part after `#` |
| `user`, `password` | The name and the password before `@`, or an empty text |
| `url` | The address with the host in small letters |

`urlParse` never stops the run. A text such as `not an address` gives `valid: false`, and each other field is empty. So check `valid` before you use the parts of an address that a user or a model gave you.

Use `domain` to know where a link goes. `shop.example.co.uk` and `www.example.co.uk` have the same domain, and `example.co.uk.attacker.net` does not:

```yaml
validations:
  check:
    - urlParse(get('link')).domain == 'example.co.uk'
  error: {code: 400, message: The link must be on example.co.uk}
```

A text that only starts with a host, such as `www.example.com/a`, gives the host and the path, but `valid` is `false`: it has no `https://`. `urlBuild('www.example.com/a')` gives `https://www.example.com/a`.

### Is it an address?

`isUrl(text)` is `true` for a whole web address: `http://` or `https://`, a host, and no space.

```yaml
isUrl('https://example.com/a')     # true
isUrl('example.com')               # false: no https://
isUrl('mailto:ann@example.com')    # false: not a web page
```

## Build an address

Do not join an address from parts with `+`. A space, `&`, `#` or `/` in a value breaks the address, or gives the server another value than you meant. `urlBuild` encodes every value.

<div v-pre>

```yaml
# resources/search.yaml
actionId: search
before:
  - "set('address', urlBuild('https://api.example.com/search', {query: {q: get('q'), page: 2}}))"
component:
  name: http_request
  with:
    url: "{{ get('address') }}"
```

</div>

With `q` as `red shoes & more`, the address is `https://api.example.com/search?page=2&q=red%20shoes%20%26%20more`.

The line with `{query: {...}}` is in double quotes, because YAML reads `: ` inside `{ }` in its own way.

| Part | What it does |
|---|---|
| `query` | A record. Each value goes into the query of the address. A name that the address has gets the new value and keeps its place. A value that is `nil` removes the name. A list gives the name one time for each item. |
| `path` | A text is the new path. A list adds parts to the path of the address, and encodes each one: `urlBuild('https://api.example.com/v1', {path: ['files', name]})` gives `/v1/files/my%20file.pdf`, and a `/` inside `name` becomes `%2F`. |
| `fragment` | The part after `#`. An empty text removes it. |
| `scheme`, `host`, `port` | Another scheme, host or port. |

With one record and no address, `urlBuild` makes the address from the parts: `urlBuild({host: 'example.com', path: '/search', query: {q: 'tea'}})` gives `https://example.com/search?q=tea`. The scheme is `https` when you give none.

`http_request` has its own `query:` for the values of one call. Use `urlBuild` when the address goes somewhere else: into an email, a chat message, a QR code, a redirect, or a file.

### One text in a path or a query

`urlencode(text)` writes one value for a query, with `+` for a space. `urlencode(text, 'path')` writes one part of a path, with `%20` for a space and `%2F` for `/`. `urldecode(text)` reads both.

```yaml
urlencode('my file.pdf')            # my+file.pdf
urlencode('my file.pdf', 'path')    # my%20file.pdf
```

## The links of a page

A page writes most of its links without the host: `/about`, `next.html`, `../up`. A model or a later step cannot open such a link. Give the address of the page as the third value, and `htmlFind` and `toMarkdown` write each link, picture and form address as a whole address.

<div v-pre>

```yaml
# resources/links.yaml
actionId: links
flow:
  requires: [page]      # an http_request step that got get('address')
apiResponse:
  response:
    links: "{{ map(htmlFind(get('page').body, 'a', get('address')), #.href) }}"
    text: "{{ toMarkdown(get('page').body, 'main', get('address')) }}"
```

</div>

`urlJoin(page, link)` does the same for one link, or for a list of links:

```yaml
urlJoin('https://example.com/docs/a.html', '../up')        # https://example.com/up
urlJoin('https://example.com/docs/a.html', 'next.html')    # https://example.com/docs/next.html
urlJoin('https://example.com/docs/a.html', '/about')       # https://example.com/about
urlJoin('https://example.com/docs/a.html', 'https://other.org/')   # https://other.org/
```

The first value is the whole address of the page, with `https://`. A page that names another start for its links, with `<base href>`, is read with that start.

## One form for the same page

The same page has many addresses: with `utm_source` from a newsletter, with `fbclid` from a social network, with capital letters in the host, with `#section` at the end. An agent that keeps a list of the pages it has seen has to know that they are one page. `urlClean(address)` gives one form.

```yaml
urlClean('HTTPS://Example.com:443/a/../b?utm_source=mail&id=7&fbclid=abc#part')
# https://example.com/b?id=7
```

It writes the scheme and the host in small letters, removes the port of the scheme, removes `.` and `..` from the path, removes the part after `#`, and removes the query values that only say where a visitor came from: `utm_*`, `fbclid`, `gclid`, `msclkid`, `mc_eid`, `igshid`, `_ga` and others like them. Every other query value stays, in its order.

| Setting | What it does |
|---|---|
| `remove` | More names to remove: `{remove: ['ref', 'session*']}`. A name may end with `*`. |
| `keep` | Names that stay: `{keep: ['utm_campaign']}`. |
| `query: false` | Removes every query value. |
| `sort: true` | Puts the query values in the order of the alphabet, so `?a=1&b=2` and `?b=2&a=1` are the same text. |
| `fragment: true` | Keeps the part after `#`. |

To skip the pages that an agent has seen, clean each link first. The list `seen` stays for the next run:

```yaml
before:
  - |
    set('new', difference(unique(map(get('links'), urlClean(#))), get('seen', 'saved', [])))
  - set('seen', union(get('seen', 'saved', []), get('new')), 'saved')
```

## Query values

`queryString(record)` writes a record as a query, with no `?` in front. `parseQuery(text)` reads a query, the body of a form, or the query of a whole address.

```yaml
queryString({q: 'red shoes', page: 2, tag: ['a', 'b']})    # page=2&q=red%20shoes&tag=a&tag=b
parseQuery('a=1&b=two+words')                              # {a: '1', b: 'two words'}
parseQuery('https://example.com/p?a=1').a                  # '1'
```

## The address of your agent

An agent that sends a link to itself, such as a link to approve a step or to download a file, has to know its own address. `request.url` is the whole address of the request as the caller wrote it, and `request.baseUrl` is the scheme and the host.

<div v-pre>

```yaml
apiResponse:
  response:
    download: "{{ urlBuild(request.baseUrl, {path: ['files', get('name')]}) }}"
```

</div>

Behind a reverse proxy, the scheme and the host come from `X-Forwarded-Proto` and `X-Forwarded-Host` when the proxy is in [`trustedProxies`](/reference/deploy/webserver). Both values are empty when no HTTP request started the run, as with `kdeps run` in a terminal.

## An answer shows an address as it is

An address with `&` in a JSON answer is written with `&`. Before kdeps 3.46 it was written as `\u0026`, which every JSON reader takes as `&` but which a person or `grep` does not.

## Mistakes that `kdeps validate` finds

| You wrote | `kdeps validate` says |
|---|---|
| `parseUrl(x)`, `urlparse(x)`, `hostname(x)` | write `urlParse(address).host` |
| `urljoin(a, b)`, `resolveUrl(a, b)` | write `urlJoin(page, link)` |
| `buildUrl(...)`, `addQuery(...)` | write `urlBuild('https://example.com/search', {query: {q: 'red shoes'}})` |
| `http_build_query(x)`, `querystring(x)` | write `queryString({q: 'red shoes', page: 2})` |
| `normalizeUrl(x)` | write `urlClean(address)` |
| `startsWith(text, 'https')` | `startsWith` stands between two values: write `text startsWith 'https'`, or `hasPrefix(text, 'https')` |

## See also

- [Expression functions](/reference/expression-functions#web-addresses): every function with its values.
- [Markdown and web pages](/workflow/markdown-html): `toMarkdown` and `htmlFind`.
- [Get values out of a text](/workflow/extract-text): `extract(text, 'link')` finds the addresses in a text.
