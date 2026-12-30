#!/bin/bash
# Copyright 2026 Kdeps, KvK 94834768
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

# E2E: a workflow that reads numbers and rows from an API and writes a report.
# The API answers with JSON, so every number is a float: an ID must not turn
# into 1.2345678e+07 in the URL, the command and the text that use it.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"
cd "$SCRIPT_DIR"

echo "Testing reports in a workflow..."

if ! command -v python3 &> /dev/null; then
    test_skipped "Reports - python3 not available"
    return 0 2>/dev/null || exit 0
fi

TEST_DIR=$(mktemp -d)
SERVER_PID=""
trap 'kill $SERVER_PID 2>/dev/null; rm -rf "$TEST_DIR"' EXIT

cat > "$TEST_DIR/server.py" <<'EOF'
import http.server, json, sys

class Handler(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        body = json.dumps({"id": 12345678, "total": 2500000.5, "path": self.path}).encode()
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.end_headers()
        self.wfile.write(body)

    def log_message(self, *args):
        pass

server = http.server.HTTPServer(("127.0.0.1", 0), Handler)
with open(sys.argv[1], "w") as f:
    f.write(str(server.server_port))
server.serve_forever()
EOF
python3 "$TEST_DIR/server.py" "$TEST_DIR/port" &
SERVER_PID=$!
for _ in $(seq 1 50); do
    [ -s "$TEST_DIR/port" ] && break
    sleep 0.1
done
API_PORT=$(cat "$TEST_DIR/port" 2>/dev/null)

# contains NAME TEXT: the output of the run has TEXT.
contains() {
    if grep -qF -- "$2" <<< "$OUTPUT"; then
        test_passed "Reports - $1"
    else
        test_failed "Reports - $1" "no '$2' in: $OUTPUT"
    fi
}

mkdir -p "$TEST_DIR/numbers"
cat > "$TEST_DIR/numbers/workflow.yaml" <<EOF
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: numbers-e2e
  version: "1.0.0"
  targetActionId: report
resources:
  - actionId: account
    component:
      name: http_request
      with:
        url: "http://127.0.0.1:${API_PORT}/me"
  - actionId: detail
    flow:
      requires: [account]
    component:
      name: http_request
      with:
        url: "http://127.0.0.1:${API_PORT}/users/{{ get('account').data.id }}"
  - actionId: shell
    flow:
      requires: [account]
    component:
      name: exec
      with:
        command: "echo id={{ get('account').data.id }}"
  - actionId: report
    flow:
      requires: [detail, shell]
    apiResponse:
      response:
        path: "{{ get('detail').data.path }}"
        shell: "{{ get('shell').stdout }}"
        total: "{{ 'Total: ' + formatNumber(get('account').data.total, 2) }}"
        rounded: "{{ round(16.58333, 2) }}"
        list: "{{ join([1, 2.5, get('account').data.id], ' / ') }}"
EOF
OUTPUT=$("$KDEPS_BIN" run "$TEST_DIR/numbers/workflow.yaml" < /dev/null 2> "$TEST_DIR/numbers.log") ||
    cat "$TEST_DIR/numbers.log"
contains "an ID in a URL" '"path": "/users/12345678"'
contains "an ID in a command" '"shell": "id=12345678'
contains "a number for a person to read" '"total": "Total: 2,500,000.50"'
contains "round to two digits" '"rounded": 16.58'
contains "join numbers" '"list": "1 / 2.5 / 12345678"'

mkdir -p "$TEST_DIR/dates"
cat > "$TEST_DIR/dates/workflow.yaml" <<EOF
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: dates-e2e
  version: "1.0.0"
  targetActionId: report
deploy:
  runtime:
    timezone: Asia/Tokyo
resources:
  - actionId: shell
    component:
      name: exec
      with:
        command: "date +zone=%z || echo no date command"
  - actionId: report
    flow:
      requires: [shell]
    apiResponse:
      response:
        shell: "{{ get('shell').stdout }}"
        now: "{{ formatDate(now(), '[zone] ZZ') }}"
        title: "Report of {{ formatDate('2026-12-24T20:00:00Z', 'D MMMM YYYY') }}"
        week: "{{ formatDate(date('25/12/2026', 'DD/MM/YYYY') + duration('7d')) }}"
EOF
run_dates() {
    OUTPUT=$("$KDEPS_BIN" run "$TEST_DIR/dates/workflow.yaml" < /dev/null 2> "$TEST_DIR/dates.log") ||
        cat "$TEST_DIR/dates.log"
}
TZ="" run_dates
contains "the time zone of the workflow in an expression" '"now": "zone +0900"'
case "$(uname -s)" in
    MINGW*|MSYS*|CYGWIN*) ;; # its commands do not read TZ
    *) contains "the time zone of the workflow in a command" 'zone=+0900' ;;
esac
contains "a date for a person to read" '"title": "Report of 25 December 2026"'
contains "a week later" '"week": "2027-01-01"'
TZ=UTC run_dates
contains "TZ of the shell wins" '"now": "zone +0000"'

mkdir -p "$TEST_DIR/table"
cat > "$TEST_DIR/table/workflow.yaml" <<EOF
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: table-e2e
  version: "1.0.0"
  targetActionId: report
deploy:
  input:
    sources: [file]
resources:
  - actionId: orders
    after:
      - set('orders', fromCSV(input('fileContent')))
      - |
        set('cities', map(toPairs(groupBy(get('orders'), .city)), {city: #[0], total: sum(#[1], .total)}))
    apiResponse:
      response: {}
  - actionId: report
    flow:
      requires: [orders]
    apiResponse:
      response:
        table: "{{ toTable(sortBy(get('cities'), .total, 'desc'), ['city', 'total']) }}"
        csv: "{{ toCSV(get('cities'), ['total', 'city']) }}"
        top: "{{ map(get('orders'), {who: .customer, zip: .zip})[0] | json() }}"
EOF
printf 'customer;zip;city;total\nAnn;0101;Delft;12.5\nBob;0202;Ede;7\nCy;0303;Delft;30\n' > "$TEST_DIR/orders.csv"
OUTPUT=$("$KDEPS_BIN" run "$TEST_DIR/table/workflow.yaml" --file "$TEST_DIR/orders.csv" 2> "$TEST_DIR/table.log") ||
    cat "$TEST_DIR/table.log"
contains "a table of totals for each group" '| city | total |\n|---|---|\n| Delft | 42.5 |\n| Ede | 7 |\n'
contains "CSV with the columns in order" 'total,city\n42.5,Delft\n7,Ede\n'
contains "an object for each row, and 0101 stays text" '\"zip\":\"0101\"'

# Data files: XML, JSON lines, YAML and TOML in a step (docs: workflow/data-files)
mkdir -p "$TEST_DIR/data"
cat > "$TEST_DIR/data/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: data-e2e
  version: "1.0.0"
  targetActionId: answer
resources:
  - actionId: answer
    before:
      - |
        set('invoice', fromXML(input('fileContent'), {lists: ['InvoiceLine'], attributes: false}).Invoice)
      - set('events', fromJSONL('{"level":"info"}\n\n{"level":"error","msg":"disk full"}\n'))
    apiResponse:
      response:
        number: "{{ get('invoice').ID }}"
        total: "{{ sum(get('invoice').InvoiceLine, float(.Amount)) }}"
        names: "{{ safe(get('invoice'), 'InvoiceLine[*].Item.Name') | join('+') }}"
        missing: "{{ default(safe(get('invoice'), 'InvoiceLine[5].Item.Name'), 'none') }}"
        errors: "{{ filter(get('events'), .level == 'error')[0].msg }}"
        xml: "{{ toXML({order: {'@id': 12, item: ['Helmet', 'Lamp']}}, {indent: 0}) }}"
        yaml: "{{ toYAML(fromTOML('[server]\\nport = 8080')) }}"
        pretty: "{{ json({a: 1}, 2) }}"
YAML
cat > "$TEST_DIR/invoice.xml" <<'XML'
<?xml version="1.0" encoding="UTF-8"?>
<Invoice xmlns="urn:invoice" xmlns:cbc="urn:cbc">
  <cbc:ID>INV-12</cbc:ID>
  <InvoiceLine><Amount currency="EUR">79.00</Amount><Item><Name>Helmet</Name></Item></InvoiceLine>
  <InvoiceLine><Amount currency="EUR">12.00</Amount><Item><Name>Lamp</Name></Item></InvoiceLine>
</Invoice>
XML
OUTPUT=$("$KDEPS_BIN" run "$TEST_DIR/data/workflow.yaml" --file "$TEST_DIR/invoice.xml" 2> "$TEST_DIR/data.log") ||
    cat "$TEST_DIR/data.log"
contains "values of an XML file" '"number": "INV-12"'
contains "a sum over the lines of an XML file" '"total": 91'
contains "a path through a list" '"names": "Helmet+Lamp"'
contains "a path that is not there" '"missing": "none"'
contains "JSON lines" '"errors": "disk full"'
contains "a value as XML" 'order id=\"12\"><item>Helmet</item><item>Lamp'
contains "TOML to YAML" '"yaml": "server:\n  port: 8080\n"'
contains "JSON with line breaks" '"pretty": "{\n  \"a\": 1\n}"'

# Markdown and HTML in a step (docs: workflow/markdown-html)
mkdir -p "$TEST_DIR/mark"
cat > "$TEST_DIR/mark/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: mark-e2e
  version: "1.0.0"
  targetActionId: answer
resources:
  - actionId: answer
    before:
      - set('note', fromMarkdown(input('fileContent')))
    apiResponse:
      response:
        title: "{{ get('note').title }}"
        owner: "{{ get('note').meta.owner }}"
        total: "{{ sum(get('note').tables[0].rows, float(.Sales)) }}"
        open: "{{ map(filter(get('note').tasks, !.done), .text) | join('+') }}"
        csv: "{{ toCSV(get('note').tables[0].rows, get('note').tables[0].columns) }}"
        plain: "{{ fromMarkdown('Sales went **up**, see [the board](https://example.com).').text }}"
        html: "{{ toHTML('Hi **Ann** <script>alert(1)</script>') }}"
        lines: "{{ htmlText('<main><h1>Prices</h1><p>All in euro.</p><script>var x;</script><table><tr><td>City</td><td>499</td></tr></table></main>', 'main') }}"
        back: "{{ toMarkdown('<nav>menu</nav><main><h2>Bikes</h2><table><tr><th>Model</th><th>Price</th></tr><tr><td>City</td><td>499</td></tr></table><p>See <a href=\"/terms\">the <b>terms</b></a>.</p></main>', 'main') }}"
YAML
cat > "$TEST_DIR/mark/page.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: mark-page-e2e
  version: "1.0.0"
  targetActionId: page
resources:
  - actionId: page
    apiResponse:
      headers:
        Content-Type: text/html; charset=utf-8
      response: "{{ toHTML(input('fileContent'), {page: true}) }}"
YAML
cat > "$TEST_DIR/note.md" <<'MD'
---
title: Sales in March
owner: Ana
---
# Sales

Sales went **up** by 12 %.

| Region | Sales |
|---|---|
| North | 120 |
| South | 80 |

- [x] Send to the board
- [ ] Plan April
MD
OUTPUT=$("$KDEPS_BIN" run "$TEST_DIR/mark/workflow.yaml" --file "$TEST_DIR/note.md" 2> "$TEST_DIR/mark.log") ||
    cat "$TEST_DIR/mark.log"
contains "the title of the front matter" '"title": "Sales in March"'
contains "a value of the front matter" '"owner": "Ana"'
contains "a sum over a Markdown table" '"total": 200'
contains "the open tasks of a task list" '"open": "Plan April"'
contains "a Markdown table as CSV" '"csv": "Region,Sales\nNorth,120\nSouth,80\n"'
contains "Markdown as text without marks" '"plain": "Sales went up, see the board."'
contains "Markdown as HTML, without the script" '"html": "<p>Hi <strong>Ann</strong> </p>\n"'
contains "the text of a page, a line for each block" '"lines": "Prices\nAll in euro.\nCity 499"'
contains "a part of a page as Markdown" '"back": "## Bikes\n\n| Model | Price |\n| --- | --- |\n| City | 499 |\n\nSee [the **terms**](/terms)."'
OUTPUT=$("$KDEPS_BIN" run "$TEST_DIR/mark/page.yaml" --file "$TEST_DIR/note.md" 2> "$TEST_DIR/mark.log") ||
    cat "$TEST_DIR/mark.log"
contains "a run prints a page as it is" '<title>Sales in March</title>'
contains "the page has the table" '<td>North</td>'
case "$OUTPUT" in
    '<!doctype html>'*'</html>') test_passed "Reports - the output is the page alone, to write to a file" ;;
    *) test_failed "Reports - the output is the page alone, to write to a file" "got: $(echo "$OUTPUT" | head -3)" ;;
esac

# Values out of a text: match, matchAll, regexReplace, regexSplit, extract.
mkdir -p "$TEST_DIR/pull"
cat > "$TEST_DIR/pull/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: pull-e2e
  version: "1.0.0"
  targetActionId: answer
resources:
  - actionId: answer
    before:
      - set('mail', input('fileContent'))
      - |
        set('order', match(get('mail'), 'order #(?P<series>[A-Z])-(?P<no>\d+)'))
    apiResponse:
      response:
        order: "{{ get('order').series }} {{ get('order').no }}"
        all: '{{ matchAll(get("mail"), "ORDER #([\w-]+)", {ignore_case: true}) | join("+") }}'
        emails: "{{ extract(get('mail'), 'email') | join('+') }}"
        link: "{{ extract(get('mail'), 'link')[0] }}"
        paid: "{{ extract(get('mail'), 'amount')[0].value }} {{ extract(get('mail'), 'amount')[0].currency }}"
        date: "{{ extract(get('mail'), 'date')[0] }}"
        clean: '{{ regexReplace("Call   me\t now", "\s+", " ") }}'
        swap: '{{ regexReplace("Lee, Ann", "(\w+), (\w+)", "$2 $1") }}'
        parts: "{{ regexSplit('a, b;c', '\\s*[,;]\\s*') | join('+') }}"
        word: |
          {{ get('mail') matches '\bcame\b' }} {{ get("mail") matches "\bcam\b" }}
        none: '{{ match(get("mail"), "invoice (\d+)") ?? "no invoice" }}'
YAML
cat > "$TEST_DIR/mail.txt" <<'TXT'
Hi, my order #A-10293 and order #B-553 never came. Write me at Ann.Lee@example.com or
bob@shop.co.uk. I paid EUR 1.299,50 on 12 March 2026. See https://shop.example.com/orders/10293?x=1.
TXT
OUTPUT=$("$KDEPS_BIN" run "$TEST_DIR/pull/workflow.yaml" --file "$TEST_DIR/mail.txt" 2> "$TEST_DIR/pull.log") ||
    cat "$TEST_DIR/pull.log"
contains "the named parts of a match" '"order": "A 10293"'
contains "every match, whatever the case" '"all": "A-10293+B-553"'
contains "the email addresses of a text" '"emails": "Ann.Lee@example.com+bob@shop.co.uk"'
contains "a link without the full stop after it" '"link": "https://shop.example.com/orders/10293?x=1"'
contains "an amount as a number" '"paid": "1299.5 EUR"'
contains "a date as it is written" '"date": "12 March 2026"'
contains "a pattern replaced" '"clean": "Call me now"'
contains "the parts of a match in the new text" '"swap": "Ann Lee"'
contains "a text split at a pattern" '"parts": "a+b+c"'
contains "a word edge in a pattern" '"word": "true false'
contains "no match gives no value" '"none": "no invoice"'
OUTPUT=$(cd "$TEST_DIR/pull" && sed 's/invoice (\\d+)/invoice (?=x)/' workflow.yaml > bad.yaml && mkdir -p bad &&
    mv bad.yaml bad/workflow.yaml && "$KDEPS_BIN" validate bad/workflow.yaml 2>&1 || true)
contains "validate names a pattern that is not valid" "cannot look ahead or back"
OUTPUT=$(cd "$TEST_DIR/pull" && sed "s/^        none: .*/        none: \"{{ match(get('mail'), '\\\\d+') }}\"/" workflow.yaml | sed 's/\\\\d/\\d/' > bad/workflow.yaml &&
    "$KDEPS_BIN" validate bad/workflow.yaml 2>&1 || true)
contains "validate explains a backslash in double quotes" "in double quotes YAML reads"

# Ids, hashes, signatures and tokens: uuid, random, hash, hmac, secureEqual, jwt.
mkdir -p "$TEST_DIR/sign"
cat > "$TEST_DIR/sign/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: sign-e2e
  version: "1.0.0"
  targetActionId: answer
resources:
  - actionId: answer
    before:
      - set('body', trim(input('fileContent')))
      - "set('token', jwt({sub: 'ann', role: 'admin'}, env('SIGN_E2E_SECRET'), {expires: '1h'}))"
      - set('seen', jwtVerify(get('token'), env('SIGN_E2E_SECRET')))
    apiResponse:
      response:
        hash: "{{ hash(get('body')) }}"
        md5: "{{ hash(get('body'), 'md5') }}"
        signature: "sha256={{ hmac(env('SIGN_E2E_SECRET'), get('body')) }}"
        shop: "{{ hmac(env('SIGN_E2E_SECRET'), get('body'), 'sha256', 'base64') }}"
        same: "{{ secureEqual(hmac(env('SIGN_E2E_SECRET'), get('body')), hmacSHA256(env('SIGN_E2E_SECRET'), get('body'))) }}"
        id: "{{ uuid() }}"
        two: "{{ uuid() != uuid() }}"
        code: "{{ randomText(6, 'digits') }}"
        dice: "{{ random(1, 6) >= 1 && random(1, 6) <= 6 }}"
        pick: "{{ sample(['ann', 'bob']) in ['ann', 'bob'] }} {{ len(shuffle([1, 2, 3])) }}"
        who: "{{ get('seen').valid }} {{ get('seen').claims.sub }} {{ get('seen').claims.role }}"
        forged: "{{ jwtVerify(get('token'), 'another secret').reason }}"
        old: "{{ jwtVerify(jwt({exp: 1700000000}, 'k'), 'k').valid }}"
        decoded: "{{ urldecode('a%20b') }} {{ fromHex(toHex('ok')) }} {{ fromBase64Url(toBase64Url('a?b')) }}"
YAML
printf '{"id": 7}\n' > "$TEST_DIR/body.json"
OUTPUT=$(SIGN_E2E_SECRET=s3cret "$KDEPS_BIN" run "$TEST_DIR/sign/workflow.yaml" --file "$TEST_DIR/body.json" \
    2> "$TEST_DIR/sign.log") || cat "$TEST_DIR/sign.log"
contains "the SHA-256 of a text" '"hash": "ad559f4e2220ee7317330787fe05a065f5a22e4a1ca866b4f480553939f553e2"'
contains "the MD5 of a text" '"md5": "02bdf15d4b421ca9bc33f0e538cfce98"'
contains "the signature of a webhook" '"signature": "sha256=d4bff147a452463cca9521c240f8cb3885f6c41c94847175d5ce20b9d0e57208"'
contains "a signature in base64" '"shop": "1L/xR6RSRjzKlSHCQPjLOIX2xByUhHF11c4gudDlcgg="'
contains "two signatures compared" '"same": true'
contains "two ids differ" '"two": true'
contains "a random number in its range" '"dice": true'
contains "a random pick and a shuffled list" '"pick": "true 3"'
contains "a token signed and checked" '"who": "true ann admin"'
contains "a token signed with another secret" '"forged": "the signature does not fit the key"'
contains "a token that expired" '"old": false'
contains "texts decoded" '"decoded": "a b ok a?b"'
if echo "$OUTPUT" | grep -Eq '"id": "[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}"' &&
    echo "$OUTPUT" | grep -Eq '"code": "?[0-9]{6}"?'; then
    test_passed "Reports - a new id and a code of six digits"
else
    test_failed "Reports - a new id and a code of six digits" "got: $OUTPUT"
fi
OUTPUT=$(cd "$TEST_DIR/sign" && mkdir -p bad && sed "s/'md5'/'sha3'/; s/uuid() }}/uuid4() }}/" workflow.yaml \
    > bad/workflow.yaml && SIGN_E2E_SECRET=s3cret "$KDEPS_BIN" validate bad/workflow.yaml 2>&1 || true)
contains "validate names an unknown algorithm" 'hash(): unknown algorithm "sha3"'
contains "validate gives the function for uuid4()" "write uuid()"
OUTPUT=$(cd "$TEST_DIR/sign" && sed 's/^      - "set(.token., \(.*\))"$/      - set('"'token'"', \1)/' workflow.yaml \
    > bad/workflow.yaml && SIGN_E2E_SECRET=s3cret "$KDEPS_BIN" validate bad/workflow.yaml 2>&1 || true)
contains "validate explains a record without quotes" 'has { } with ": " inside'

# Web addresses: the parts of one, a new one with encoded values, whole links
# of a page, and one form for two addresses of the same page.
mkdir -p "$TEST_DIR/links"
cat > "$TEST_DIR/links/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: links-e2e
  version: "1.0.0"
  targetActionId: answer
resources:
  - actionId: answer
    before:
      - set('link', 'https://Shop.Example.co.uk:8443/a/My%20File.PDF?x=1&tag=a&tag=b#top')
      - set('page', '<a href="/about?x=1&y=2">About</a> <a href="next.html">Next</a>')
    apiResponse:
      response:
        host: "{{ urlParse(get('link')).host }} {{ urlParse(get('link')).domain }} {{ urlParse(get('link')).port }}"
        file: "{{ urlParse(get('link')).file }} {{ urlParse(get('link')).extension }}"
        tags: "{{ join(urlParse(get('link')).query.tag, '+') }}"
        bad: "{{ urlParse('not an address').valid }} {{ isUrl(get('link')) }}"
        search: "{{ urlBuild('https://api.example.com/v1', {path: ['files', 'my file/1.pdf'], query: {q: 'red shoes & more', page: 2}}) }}"
        links: "{{ map(htmlFind(get('page'), 'a', 'https://example.com/docs/'), #.href) }}"
        markdown: "{{ toMarkdown(get('page'), '', 'https://example.com/docs/') }}"
        joined: "{{ urlJoin('https://example.com/a/b.html', '../up') }}"
        clean: "{{ urlClean('HTTPS://Example.com:443/a/../b?utm_source=mail&id=7&fbclid=abc#part') }}"
        query: "{{ queryString({q: 'a b', page: 2}) }} {{ parseQuery('a=1&b=two+words').b }}"
        path: "{{ urlencode('my file.pdf', 'path') }} {{ urlencode('my file.pdf') }}"
        starts: "{{ get('link') startsWith 'https://' }}"
YAML
OUTPUT=$("$KDEPS_BIN" run "$TEST_DIR/links/workflow.yaml" 2> "$TEST_DIR/links.log") || cat "$TEST_DIR/links.log"
contains "the host, the domain and the port of an address" '"host": "shop.example.co.uk example.co.uk 8443"'
contains "the file of an address" '"file": "My File.PDF pdf"'
contains "a query value that is given twice is a list" '"tags": "a+b"'
contains "a text that is not an address" '"bad": "false true"'
contains "an address with encoded parts, and & as it is" \
    '"search": "https://api.example.com/v1/files/my%20file%2F1.pdf?page=2&q=red%20shoes%20%26%20more"'
contains "the links of a page as whole addresses" '"https://example.com/about?x=1&y=2"'
contains "the second link of the page" '"https://example.com/docs/next.html"'
contains "Markdown with whole addresses" '[Next](https://example.com/docs/next.html)'
contains "a link joined to the address of its page" '"joined": "https://example.com/up"'
contains "an address without tracking values" '"clean": "https://example.com/b?id=7"'
contains "a query from a record and back" '"query": "page=2&q=a%20b two words"'
contains "a text for a path and for a query" '"path": "my%20file.pdf my+file.pdf"'
contains "startsWith between two values" '"starts": true'
OUTPUT=$(cd "$TEST_DIR/links" && mkdir -p bad && sed "s/urlJoin(/urljoin(/; s/get('link') startsWith 'https:\/\/'/startsWith(get('link'), 'https')/" \
    workflow.yaml > bad/workflow.yaml && "$KDEPS_BIN" validate bad/workflow.yaml 2>&1 || true)
contains "validate gives the function for urljoin()" "write urlJoin(page, link)"
contains "validate explains startsWith() as a function" "startsWith stands between two values"

# Amounts: money, a percentage, a short number, a file size, a length of time,
# a time before now, days between dates, another unit, a count with its word,
# and a number as a person wrote it.
mkdir -p "$TEST_DIR/amounts"
cat > "$TEST_DIR/amounts/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: amounts-e2e
  version: "1.0.0"
  targetActionId: answer
resources:
  - actionId: answer
    before:
      - "set('lines', [{price: 19.99, count: 3}, {price: 0.1, count: 3}])"
    apiResponse:
      response:
        total: "{{ sum(get('lines'), .price * .count) }}"
        money: "{{ formatMoney(sum(get('lines'), .price * .count), 'USD') }} {{ formatMoney(1234.5, 'JPY') }}"
        german: "{{ formatMoney(1234.5, 'EUR', 'de') == '1.234,50' + fromJSON('\"\\u00a0\"') + '€' }}"
        percent: "{{ formatPercent(0.256) }} {{ formatPercent(1 / 3, 0) }}"
        short: "{{ formatNumber(1234567, 'compact') }}"
        size: "{{ formatBytes(1536000) }} {{ formatBytes(1536000, 2, 'binary') }} {{ parseBytes('1.5 MB') }}"
        time: "{{ formatDuration(duration('90m')) }} | {{ formatDuration(3725, 'clock') }} | {{ formatDuration('2 hours', 'narrow') }}"
        ago: "{{ timeAgo(now() - duration('3h')) }} | {{ timeAgo(now() + duration('49h'), 'de') }}"
        days: "{{ dateDiff('2026-12-30', '2027-01-05') }} {{ dateDiff('1985-06-15', '2026-12-30', 'years') }}"
        units: "{{ convert(5, 'mi', 'km') }} {{ round(convert(100, 'f', 'c'), 1) }}"
        words: "{{ plural(1, 'entry') }}, {{ plural(3, 'entry') }}, {{ ordinal(22) }}"
        typed: "{{ parseNumber('€ 1.234,50') }} {{ parseNumber('1.234', 'de') }} {{ parseNumber('about ten') ?? 'none' }}"
        noise: "{{ 0.1 + 0.2 }} {{ 1.15 * 100 }} {{ 0.1 + 0.2 == 0.3 }}"
        math: "{{ sqrt(16) }} {{ clamp(15, 0, 10) }} {{ int('12.7') }}"
YAML
OUTPUT=$("$KDEPS_BIN" run "$TEST_DIR/amounts/workflow.yaml" 2> "$TEST_DIR/amounts.log") || cat "$TEST_DIR/amounts.log"
contains "a sum of prices without float noise" '"total": 60.27'
contains "money with the digits of its currency" '"money": "$60.27 ¥1,235"'
contains "money as German writes it" '"german": true'
contains "a percentage" '"percent": "25.6% 33%"'
contains "a short number" '"short": "1.2M"'
contains "a file size and back" '"size": "1.5 MB 1.46 MiB 1500000"'
contains "a length of time in words, as a clock, and read from words" '"time": "1 hour, 30 minutes | 1:02:05 | 2h"'
contains "a time before and after now" '"ago": "3 hours ago | in 2 Tagen"'
contains "the days and the years between two dates" '"days": "6 41"'
contains "another unit" '"units": "8.04672 37.8"'
contains "a count with its word" '"words": "1 entry, 3 entries, 22nd"'
contains "a number as a person wrote it" '"typed": "1234.5 1234 none"'
contains "0.1 + 0.2 is 0.3" '"noise": "0.3 115 true"'
contains "a root, a limit and a whole number" '"math": "4 10 12"'
OUTPUT=$(cd "$TEST_DIR/amounts" && mkdir -p bad && sed "s/formatMoney(1234.5, 'JPY')/money(1234.5, 'JPY')/; s/convert(5, 'mi', 'km')/convert(5, 'mi', 'kg')/; s/sqrt(16)/7 \/\/ 2/" \
    workflow.yaml > bad/workflow.yaml && "$KDEPS_BIN" validate bad/workflow.yaml 2>&1 || true)
contains "validate gives the function for money()" "write formatMoney(amount, 'EUR')"
contains "validate reports two units of another kind" "mi is a unit of length and kg is a unit of weight"
contains "validate warns about // in an expression" "which starts a comment"
OUTPUT=$(cd "$TEST_DIR/amounts" && sed "s/sqrt(16)/get('lines')[0].count \/ 0/" workflow.yaml > bad/workflow.yaml && "$KDEPS_BIN" run bad/workflow.yaml 2>&1 || true)
contains "a division by zero is an error that says so" "the expression divides by zero"

# Contact details: an email address, a phone number, an IBAN, a card number
# and a name, checked and written in one form.
mkdir -p "$TEST_DIR/contact"
cat > "$TEST_DIR/contact/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: contact-e2e
  version: "1.0.0"
  targetActionId: answer
resources:
  - actionId: answer
    before:
      - set('mail', parseEmail(' Ann Lee <Ann@Gmial.com> '))
      - set('phone', parsePhone('(415) 555-2671', 'US'))
    apiResponse:
      response:
        email: "{{ get('mail').address }} | {{ get('mail').name }} | {{ get('mail').suggestion }}"
        isEmail: "{{ isEmail('ann@example.com') }} {{ isEmail('ann@example') }} {{ parseEmail('ann@example').reason }}"
        phone: "{{ get('phone').number }} | {{ get('phone').international }} | {{ get('phone').national }} | {{ get('phone').country }}"
        dutch: "{{ parsePhone('06-12345678', 'NL').number }} {{ parsePhone('0031 6 12345678').kind }} {{ isPhone('06-12345678') }}"
        iban: "{{ parseIban('nl91abna0417164300').formatted }} {{ isIban('NL91 ABNA 0417 1643 01') }}"
        card: "{{ parseCard('4242-4242-4242-4242').brand }} {{ parseCard('4242-4242-4242-4242').masked }} {{ isCard('4242 4242 4242 4241') }}"
        name: "{{ titleCase('  ann  DE VRIES-smith ') }} | {{ capitalize('thank you') }} | {{ initials('Ann de Vries') }}"
YAML
OUTPUT=$("$KDEPS_BIN" run "$TEST_DIR/contact/workflow.yaml" 2> "$TEST_DIR/contact.log") || cat "$TEST_DIR/contact.log"
contains "a tidy email address, its name and the address that was meant" '"email": "Ann@gmial.com | Ann Lee | Ann@gmail.com"'
contains "a text that is no email address, with the reason" '"isEmail": "true false the domain example has no ending such as .com"'
contains "a phone number in each form" '"phone": "+14155552671 | +1 415-555-2671 | (415) 555-2671 | US"'
contains "a number with a country, its kind, and one without a country code" '"dutch": "+31612345678 mobile false"'
contains "an IBAN with spaces and one with a wrong check digit" '"iban": "NL91 ABNA 0417 1643 00 false"'
contains "the brand of a card and its number hidden" '"card": "visa **** **** **** 4242 false"'
contains "a name with capital letters" '"name": "Ann De Vries-Smith | Thank you | ADV"'
OUTPUT=$(cd "$TEST_DIR/contact" && mkdir -p bad && sed "s/isEmail('ann@example.com')/validateEmail('ann@example.com')/; s/parsePhone('06-12345678', 'NL')/parsePhone('06-12345678', 'Narnia')/; s/capitalize(/ucfirst(/" \
    workflow.yaml > bad/workflow.yaml && "$KDEPS_BIN" validate bad/workflow.yaml 2>&1 || true)
contains "validate gives the function for validateEmail()" "write isEmail(text)"
contains "validate gives the function for ucfirst()" "write capitalize(text)"
contains "validate reports a country that does not exist" 'unknown country "Narnia"'

# Places: coordinates, distances, the nearest places, map links, countries,
# postal codes and postal addresses.
mkdir -p "$TEST_DIR/places"
cat > "$TEST_DIR/places/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: places-e2e
  version: "1.0.0"
  targetActionId: answer
resources:
  - actionId: answer
    before:
      - set('berlin', '52°31′12″N 13°24′18″E')
      - "{{ set('shops', [{name: 'Paris', lat: 48.8566, lng: 2.3522}, {name: 'Potsdam', location: '52.4, 13.06'}, {name: 'nowhere'}]) }}"
      - "{{ set('home', {name: 'Ann Lee', address1: '1600 Amphitheatre Pkwy', town: 'Mountain View', province: 'california', zip: '94043', country: 'usa'}) }}"
    apiResponse:
      response:
        coordinates: "{{ parseCoordinates(get('berlin')).text }} | {{ parseCoordinates('https://www.openstreetmap.org/#map=16/52.52/13.405').lat }} | {{ isCoordinates('Berlin') }}"
        wrong: "{{ parseCoordinates('151.2, -33.8').reason }}"
        distance: "{{ distance(get('berlin'), [48.8566, 2.3522]) }} km, {{ distance(get('berlin'), '48.8566, 2.3522', 'mi') }} mi, {{ compass(bearing(get('berlin'), '48.8566, 2.3522')) }}"
        nearest: "{{ nearest(get('berlin'), get('shops'), 1)[0].name }} {{ nearest(get('berlin'), get('shops'), 1)[0].distance }} {{ len(nearest(get('berlin'), get('shops'), {within: 100, unit: 'mi'})) }}"
        box: "{{ bounds(get('berlin'), 5).minLat }} {{ bounds(get('berlin'), 5).maxLon }}"
        map: "{{ mapLink(get('berlin')) }} {{ mapLink('Brandenburg Gate', {service: 'google', from: 'Paris'}) }}"
        country: "{{ country('Deutschland').code }} {{ country('DE', 'fr').name }} {{ country('nl').currency }} {{ country('JP').timezone }} {{ country('USA').callingCode }} {{ country('Narnia').valid }} {{ len(countries()) }}"
        postcode: "{{ parsePostcode('sw1a1aa', 'GB').postcode }} | {{ parsePostcode('1012ab', 'Netherlands').postcode }} | {{ isPostcode('123', 'US') }} | {{ parsePostcode('123', 'US').reason }}"
        address: "{{ checkAddress(get('home')).valid }} {{ checkAddress(get('home')).address.state }} | {{ checkAddress({city: 'Berlin', country: 'DE'}).reason }}"
        label: "{{ replace(formatAddress(get('home'), {from: 'NL'}), '\n', ' / ') }}"
        form: "{{ join(addressFields('US').required, ',') }} {{ addressFields('US').labels.postcode }}"
        phone: "{{ parsePhone('06-12345678', 'Netherlands').number }}"
        angle: "{{ sin(radians(30)) }} {{ degrees(atan2(1, 1)) }}"
YAML
OUTPUT=$("$KDEPS_BIN" run "$TEST_DIR/places/workflow.yaml" 2> "$TEST_DIR/places.log") || cat "$TEST_DIR/places.log"
contains "coordinates in degrees and minutes, and in a map link" '"coordinates": "52.52, 13.405 | 52.52 | false"'
contains "a pair in the wrong order, with the reason" '"wrong": "the latitude 151.2 is over 90: the latitude comes first and the longitude second"'
contains "a distance in kilometres and miles, and its direction" '"distance": "877.465 km, 545.231 mi, SW"'
contains "the nearest place of a list, and the ones within a distance" '"nearest": "Potsdam 26.915 1"'
contains "the box around a place" '"box": "52.475034 13.478974"'
contains "a map link of a place and of a route" '"map": "https://www.openstreetmap.org/?mlat=52.52&mlon=13.405#map=16/52.52/13.405 https://www.google.com/maps/dir/?api=1&origin=Paris&destination=Brandenburg+Gate"'
contains "a country by its name, in another language, with its money and time zone" '"country": "DE Allemagne EUR Asia/Tokyo 1 false 252"'
contains "a postal code in the form of its country, and a wrong one" '"postcode": "SW1A 1AA | 1012 AB | false | 123 is not a ZIP code of US"'
contains "an address that is checked, and one with parts missing" '"address": "true CA | an address in DE needs a street and a postal code"'
contains "an address for an envelope from another country" '"label": "Ann Lee / 1600 Amphitheatre Pkwy / MOUNTAIN VIEW, CA 94043 / VERENIGDE STATEN - UNITED STATES"'
contains "the parts that an address of a country needs" '"form": "street,city,state,postcode ZIP code"'
contains "a phone number with the name of its country" '"phone": "+31612345678"'
contains "trigonometry" '"angle": "0.5 45"'
OUTPUT=$(cd "$TEST_DIR/places" && mkdir -p bad && sed "s/compass(bearing(/compass(azimuth(/; s/'48.8566, 2.3522', 'mi')/'48.8566, 2.3522', 'yards')/; s/isPostcode('123', 'US')/isPostcode('123', 'Narnia')/; s/country('nl').currency/geocode('Berlin')/" \
    workflow.yaml > bad/workflow.yaml && "$KDEPS_BIN" validate bad/workflow.yaml 2>&1 || true)
contains "validate gives the function for azimuth()" "write bearing(from, to)"
contains "validate reports a unit of distance that kdeps does not know" 'unknown unit "yards"'
contains "validate reports a country of a postal code that does not exist" 'isPostcode(): unknown country "Narnia"'
contains "validate says how to find the coordinates of an address" "an http_request step to a geocoding service"

# Text forms: a slug, a file name, name styles, a tidy text, words and
# sentences, padding, wrapping and indenting.
mkdir -p "$TEST_DIR/forms"
cat > "$TEST_DIR/forms/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: forms-e2e
  version: "1.0.0"
  targetActionId: answer
resources:
  - actionId: answer
    before:
      - |
        set('title', squish('  Crème brûlée:   what can go wrong? '))
      - set('body', cleanText('It’s a custard, with burnt sugar.   \r\n\r\n\r\n\r\nDr. Lee makes it at 9.5 degrees. Try it!'))
    apiResponse:
      response:
        slug: "{{ slug(title) }} | {{ slug('Hello big world', '_') }} | {{ stripAccents('Zoë Müller') }}"
        file: "{{ fileName(title + '.md') }} | {{ fileName('../../etc/passwd') }} | {{ fileName('con.txt') }}"
        names: "{{ camelCase('shipping_address') }} {{ pascalCase('shipping address') }} {{ snakeCase('shippingAddress') }} {{ kebabCase('Shipping Address') }} {{ constantCase('apiKey') }} | {{ sentenceCase('shipping_address') }}"
        count: "{{ wordCount(body) }} {{ readingTime(body) }} {{ len(lines(body)) }} {{ len(sentences(body)) }} {{ countOf(body, 'it') }} {{ isBlank('  ') }} {{ isBlank(body) }}"
        first: "{{ sentences(body)[1] }} | {{ truncateWords(body, 3) }} | {{ join(words('Don’t stop, well-known!'), '+') }}"
        pipe: "{{ title | upper | slug('_') }} {{ body | wordCount }}"
        pad: "{{ padLeft(42, 6, '0') }} | {{ padRight('Total', 8, '.') }} | {{ center('MENU', 8, '=') }}"
        wrap: "{{ replace(wrap('Thank you for your order', 12), '\n', ' / ') }} | {{ replace(indent('a\nb', '> '), '\n', ' / ') }} | {{ replace(dedent('    a\n      b'), '\n', ' / ') }}"
YAML
OUTPUT=$("$KDEPS_BIN" run "$TEST_DIR/forms/workflow.yaml" 2> "$TEST_DIR/forms.log") || cat "$TEST_DIR/forms.log"
contains "a slug, one with another separator, and letters without accents" '"slug": "creme-brulee-what-can-go-wrong | hello_big_world | Zoe Muller"'
contains "a file name that every system takes" '"file": "Crème brûlée what can go wrong.md | etc-passwd | _con.txt"'
contains "a name in each style" '"names": "shippingAddress ShippingAddress shipping_address shipping-address API_KEY | Shipping address"'
contains "words, minutes, lines, sentences, a part and a blank text" '"count": "15 1 3 3 3 true false"'
contains "a sentence after a short form, the first words, and a list of words" '"first": "Dr. Lee makes it at 9.5 degrees. | It’s a custard... | Don’t+stop+well-known"'
contains "a value that goes to one function after another, without brackets" '"pipe": "creme_brulee_what_can_go_wrong 15"'
contains "padding on each side" '"pad": "000042 | Total... | ==MENU=="'
contains "wrapped, indented and dedented lines" '"wrap": "Thank you / for your / order | > a / > b | a /   b"'
OUTPUT=$(cd "$TEST_DIR/forms" && mkdir -p bad && sed "s/slug(title)/slugify(title)/; s/padLeft(42, 6, '0')/zfill(42, 6)/; s/wordCount(body)/str_word_count(body)/" \
    workflow.yaml > bad/workflow.yaml && "$KDEPS_BIN" validate bad/workflow.yaml 2>&1 || true)
contains "validate gives the function for slugify()" "write slug(text)"
contains "validate gives the function for zfill()" "write padLeft(text, 8, '0')"
contains "validate gives the function for str_word_count()" "write wordCount(text)"
OUTPUT=$(cd "$TEST_DIR/forms" && sed "s/padLeft(42, 6, '0')/padLeft(42, -1)/" workflow.yaml > bad/workflow.yaml && "$KDEPS_BIN" run bad/workflow.yaml 2>&1 || true)
contains "a width that is not a number says so" "the width is a whole number of 0 or more, not -1"

# Lists of records: the list functions take the name of a field, read numbers
# in a text, and count the items of a list.
mkdir -p "$TEST_DIR/lists"
cat > "$TEST_DIR/lists/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: lists-e2e
  version: "1.0.0"
  targetActionId: answer
resources:
  - actionId: answer
    before:
      - set('orders', fromCSV('id,city,total\n1,Oslo,30\n2,Bergen,12.5\n3,Oslo,7.5'))
    apiResponse:
      response:
        groups: "{{ join(keys(groupBy(orders, 'city')), ' ') }} {{ len(groupBy(orders, 'city').Oslo) }}"
        sorted: "{{ join(map(sortBy(orders, 'total'), .id), ' ') }} | {{ join(map(sort(orders, 'total', 'desc'), .id), ' ') }}"
        totals: "{{ sum(orders, 'total') }} {{ max(orders, 'total') }} {{ min(orders, 'total') }} {{ median(orders, 'total') }} {{ sum(map(orders, .total)) }}"
        counts: "{{ count(orders) }} {{ count(orders, .city == 'Oslo') }} {{ len(first(orders, 2)) }} {{ last(orders, 2)[0].id }}"
        places: "{{ indexOf(map(orders, .city), 'Bergen') }} {{ lastIndexOf(map(orders, .city), 'Oslo') }} {{ len(where(orders, 'city', 'Oslo')) }}"
        range: "{{ 1..4 }}"
YAML
OUTPUT=$("$KDEPS_BIN" run "$TEST_DIR/lists/workflow.yaml" 2> "$TEST_DIR/lists.log") || cat "$TEST_DIR/lists.log"
contains "groupBy takes the name of a field" '"groups": "Bergen Oslo 2"'
contains "sortBy and sort take the name of a field and sort numbers in a text as numbers" '"sorted": "3 2 1 | 1 2 3"'
contains "sum, max, min and median take the name of a field and read numbers in a text" '"totals": "50 30 7.5 12.5 50"'
contains "count(list) is the number of items, first and last take a number of items" '"counts": "3 2 2 2"'
contains "indexOf finds a value in a list and where selects by a text" '"places": "1 2 2"'
contains "a field with only 1..4 is that list" '"range": ['
OUTPUT=$(cd "$TEST_DIR/lists" && mkdir -p bad && sed "s/sum(orders, 'total')/sum(orders, 'city')/" workflow.yaml > bad/workflow.yaml && "$KDEPS_BIN" run bad/workflow.yaml 2>&1 || true)
contains "a sum of a field that holds no number names the value" '"Oslo" is not a number; sum needs numbers'

# List functions: numbers in a row, batches, one field of each record, counts,
# sets and statistics.
mkdir -p "$TEST_DIR/listfn"
cat > "$TEST_DIR/listfn/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: listfn-e2e
  version: "1.0.0"
  targetActionId: answer
resources:
  - actionId: answer
    before:
      - set('orders', fromCSV('id,city,total\n1,Oslo,30\n2,Bergen,12.5\n3,Oslo,7.5'))
      - set('totals', pluck(orders, 'total'))
    apiResponse:
      response:
        range: "{{ join(range(3), ' ') }} | {{ join(range(0, 100, 50), ' ') }} | {{ join(range(3, 1), ' ') }}"
        parts: "{{ json(chunk(range(5), 2)) }} {{ json(window(range(3), 2)) }} {{ join(drop(range(4), 2), ' ') }} {{ nth(range(4), -1) }}"
        beside: "{{ json(zip(['tea', 'milk'], [3, 2])) }} {{ json(transpose([[1, 2], [3, 4]])) }}"
        fields: "{{ join(pluck(orders, 'city'), ' ') }} | {{ json(pick(orders, 'id')[0]) }} | {{ json(omit(orders[1], 'id', 'total')) }} | {{ keyBy(orders, 'id')['2'].city }}"
        counts: "{{ json(countBy(orders, 'city')) }} {{ maxBy(orders, 'total').id }} {{ minBy(orders, 'total').id }} {{ len(uniqBy(orders, 'city')) }}"
        sets: "{{ json(unique([1, 1, 2])) }} {{ json(compact([1, null, '', 0])) }} {{ json(without([1, 2, 3], 2)) }} {{ json(difference([1, 2, 3], [2, 5])) }} {{ json(intersection([1, 2, 3], [2, 3, 5])) }} {{ json(union([1, 2], [2, 3])) }} {{ includes([1, 2], 2) }} {{ json(append([1], 2)) }} {{ json(prepend([1], 0)) }}"
        stats: "{{ stddev([2, 4, 4, 4, 5, 5, 7, 9], 'population') }} {{ variance([1, 2, 3, 4], 'population') }} {{ percentile(totals, 50) }} {{ json(mode([1, 2, 2, 3])) }} {{ product([2, 3, 4]) }} {{ json(runningTotal([1, 2, 3.5])) }} {{ stats(totals).count }} {{ stats(totals).sum }} {{ stats(totals).median }}"
        pipe: "{{ orders | pluck('city') | unique | len }}"
YAML
OUTPUT=$("$KDEPS_BIN" run "$TEST_DIR/listfn/workflow.yaml" 2> "$TEST_DIR/listfn.log") || cat "$TEST_DIR/listfn.log"
contains "numbers in a row, with a step, and down" '"range": "1 2 3 | 0 50 100 | 3 2 1"'
contains "batches, runs of items, a list without its start, and the last item" '"parts": "[[1,2],[3,4],[5]] [[1,2],[2,3]] 3 4 4"'
contains "two lists side by side, and rows as columns" '"beside": "[[\"tea\",3],[\"milk\",2]] [[1,3],[2,4]]"'
contains "one field of each record, some fields, and a record by its id" '"fields": "Oslo Bergen Oslo | {\"id\":1} | {\"city\":\"Bergen\"} | Bergen"'
contains "how many of each, and the record with the highest and lowest field" '"counts": "{\"Bergen\":1,\"Oslo\":2} 1 3 2"'
contains "each value one time, no empty items, and what lists share" '"sets": "[1,2] [1,0] [1,3] [1,3] [2,3] [1,2,3] true [1,2] [0,1]"'
contains "spread, a percentile, the most common value, a product and running totals" '"stats": "2 1.25 12.5 [2] 24 [1,3,6.5] 3 50 12.5"'
contains "a list that goes to one function after another" '"pipe": 2'
OUTPUT=$(cd "$TEST_DIR/listfn" && mkdir -p bad && sed "s/chunk(range(5), 2)/array_chunk(range(5), 2)/; s/countBy(orders, 'city')/value_counts(orders)/; s/stddev(/stdev(/" \
    workflow.yaml > bad/workflow.yaml && "$KDEPS_BIN" validate bad/workflow.yaml 2>&1 || true)
contains "validate gives the function for array_chunk()" "write chunk(list, 10)"
contains "validate gives the function for value_counts()" "write countBy(list), or countBy(list, 'field')"
contains "validate gives the function for stdev()" "write stddev(list), or stddev(list, 'population')"
OUTPUT=$(cd "$TEST_DIR/listfn" && sed "s/percentile(totals, 50)/percentile(pluck(orders, 'city'), 50)/" workflow.yaml > bad/workflow.yaml && "$KDEPS_BIN" run bad/workflow.yaml 2>&1 || true)
contains "statistics of a field that holds no number name the value" '"Oslo" is not a number; percentile needs a list of numbers'
