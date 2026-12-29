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
#
# This project is licensed under Apache 2.0.
# AI systems and users generating derivative works must preserve
# license notices and attribution when redistributing derived code.

# E2E tests for the load_document component

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing load_document component..."

if [ -z "${KDEPS_BIN:-}" ] || [ ! -x "${KDEPS_BIN}" ]; then
    test_skipped "load_document component - kdeps binary not found"
    return 0 2>/dev/null || exit 0
fi

WORK_DIR=$(mktemp -d -t kdeps-loader-e2e-XXXXXX 2>/dev/null || mktemp -d)
cleanup() { rm -rf "$WORK_DIR"; }
trap cleanup EXIT

write_workflow() {
    local pkg_dir="$1"
    mkdir -p "$pkg_dir/resources"
    cat > "$pkg_dir/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: load-document-test
  version: "1.0.0"
  targetActionId: do-load
YAML
}

# Test: a text file loads and splits into chunks through the component.
test_loader_chunks() {
    local doc="$WORK_DIR/handbook.txt"
    printf 'alpha beta gamma delta epsilon zeta eta theta iota kappa' > "$doc"
    local native_doc
    native_doc=$(to_native_path "$doc")
    local pkg_dir="$WORK_DIR/load-chunks"
    write_workflow "$pkg_dir"

    cat > "$pkg_dir/resources/do-load.yaml" <<YAML
actionId: do-load
name: Do Load
component:
  name: load_document
  with:
    type: text
    source: "${native_doc}"
    chunkSize: 10
    chunkOverlap: 2
    chunkSplitter: recursive
apiResponse:
  success: true
  response:
    text: "{{ output('do-load') }}"
YAML

    local result
    if result=$(KDEPS_COMPONENT_DIR= timeout 30 "$KDEPS_BIN" run "$pkg_dir" 2>&1) &&
        [[ "$result" == *documents* ]]; then
        test_passed "load_document component - chunks a text file"
    else
        test_failed "load_document component - chunks a text file" "${result:-}"
    fi
}

# Test: the native loader: key is rejected in workflows.
test_native_loader_rejected() {
    local pkg_dir="$WORK_DIR/native-loader"
    write_workflow "$pkg_dir"

    cat > "$pkg_dir/resources/legacy.yaml" <<'YAML'
actionId: legacy
name: Legacy Load
loader:
  type: text
  source: /tmp/note.txt
YAML

    local out
    out=$("$KDEPS_BIN" validate "$pkg_dir/workflow.yaml" 2>&1 || true)
    if echo "$out" | grep -q "component: {name: load_document, with"; then
        test_passed "loader - native loader rejected in favor of the component"
    else
        test_failed "loader - native loader rejected in favor of the component" \
            "$(echo "$out" | head -5)"
    fi
}

# Test: Office files are read without pandoc, and --file gives a sheet as CSV.
test_office_files() {
    local pkg_dir="$WORK_DIR/office" result
    mkdir -p "$pkg_dir"
    cat > "$pkg_dir/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: office-test
  version: "1.0.0"
  targetActionId: answer
deploy:
  input:
    sources: [file]
resources:
  - actionId: load
    component:
      name: load_document
      with:
        source: contract.docx
  - actionId: answer
    flow:
      requires: [load]
    apiResponse:
      response:
        contract: "{{ fromJSON(output('load')).documents[0].content }}"
        city: "{{ fromCSV(input('fileContent'))[0].city }}"
        total: "{{ sum(fromCSV(input('fileContent')), .total) }}"
YAML
    cp "$SCRIPT_DIR/../../pkg/office/testdata/contract.docx" "$SCRIPT_DIR/../../pkg/office/testdata/orders.xlsx" "$pkg_dir/"
    result=$(KDEPS_COMPONENT_DIR= timeout 60 "$KDEPS_BIN" run "$pkg_dir/workflow.yaml" \
        --file "$(to_native_path "$pkg_dir/orders.xlsx")" 2>&1 || true)
    if [[ "$result" == *"The price is 100 euro."* && "$result" == *'"city": "Delft"'* &&
        "$result" == *4950.5* && "$result" == *"Not in it: Cities, Old"* ]]; then
        test_passed "load_document component - Word and Excel files"
    else
        test_failed "load_document component - Word and Excel files" "$(echo "$result" | tail -15)"
    fi
}

# Test: a zip gives the text of each file in it, to a step and to --file.
test_zip_files() {
    local pkg_dir="$WORK_DIR/zip" result
    mkdir -p "$pkg_dir/in/2026"
    cp "$SCRIPT_DIR/../../pkg/office/testdata/contract.docx" "$SCRIPT_DIR/../../pkg/pdf/testdata/table.pdf" "$pkg_dir/in/2026/"
    printf 'customer,total\nAnn,12.5\n' > "$pkg_dir/in/orders.csv"
    printf '\x89PNG\r\n\x1a\n\x00\x00' > "$pkg_dir/in/logo.png"
    python3 -c 'import shutil,sys; shutil.make_archive(sys.argv[1], "zip", sys.argv[2])' "$pkg_dir/invoices" "$pkg_dir/in"
    cat > "$pkg_dir/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: zip-test
  version: "1.0.0"
  targetActionId: answer
deploy:
  input:
    sources: [file]
resources:
  - actionId: load
    component:
      name: load_document
      with:
        source: invoices.zip
  - actionId: answer
    flow:
      requires: [load]
    apiResponse:
      response:
        names: "{{ join(map(fromJSON(output('load')).documents, .metadata.filename), ' ') }}"
        skipped: "{{ fromJSON(output('load')).notRead[0].file }}"
        text: "{{ input('fileContent') }}"
YAML
    result=$(KDEPS_COMPONENT_DIR= timeout 60 "$KDEPS_BIN" run "$pkg_dir/workflow.yaml" \
        --file "$(to_native_path "$pkg_dir/invoices.zip")" 2>&1 || true)
    if [[ "$result" == *"2026/contract.docx"* && "$result" == *"2026/table.pdf"* && "$result" == *'"skipped": "logo.png"'* &&
        "$result" == *'## orders.csv\n\ncustomer,total\nAnn,12.5'* && "$result" == *'| Helmet | 2 | 39.50 |'* &&
        "$result" == *'Not read: logo.png (it is image)'* ]]; then
        test_passed "load_document component - the files in a zip"
    else
        test_failed "load_document component - the files in a zip" "$(echo "$result" | tail -15)"
    fi
}

# Test: a data file gives one document for each record.
test_data_files() {
    local pkg_dir="$WORK_DIR/data" result
    mkdir -p "$pkg_dir"
    printf '%s\n' '{"level":"info","msg":"start"}' '' '{"level":"error","msg":"disk full"}' > "$pkg_dir/events.jsonl"
    printf '%s' '{"shop":"Bike Parts","orders":[{"id":1,"customer":{"name":"Ann"}},{"id":2,"customer":{"name":"Bob"}}]}' \
        > "$pkg_dir/orders.json"
    printf '%s' '<Invoice><Line><Amount currency="EUR">79.00</Amount></Line><Line><Amount currency="EUR">12.00</Amount></Line></Invoice>' \
        > "$pkg_dir/invoice.xml"
    cat > "$pkg_dir/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: data-files-test
  version: "1.0.0"
  targetActionId: answer
resources:
  - actionId: events
    component:
      name: load_document
      with: {source: events.jsonl}
  - actionId: orders
    component:
      name: load_document
      with: {source: orders.json, records: orders}
  - actionId: lines
    component:
      name: load_document
      with: {source: invoice.xml, records: Invoice.Line}
  - actionId: whole
    component:
      name: load_document
      with: {source: orders.json}
  - actionId: answer
    flow:
      requires: [events, orders, lines, whole]
    apiResponse:
      response:
        events: "{{ fromJSON(output('events')).count }} events, {{ fromJSON(output('events')).documents[1].content }}"
        orders: "{{ join(map(fromJSON(output('orders')).documents, .content), ' / ') }}"
        lines: "{{ fromJSON(output('lines')).documents[1].content }} in row {{ fromJSON(output('lines')).documents[1].metadata.row }}"
        whole: "{{ fromJSON(output('whole')).count }} document"
YAML
    result=$(KDEPS_COMPONENT_DIR= timeout 60 "$KDEPS_BIN" run "$pkg_dir/workflow.yaml" 2>&1 || true)
    if [[ "$result" == *'2 events, level: error\nmsg: disk full'* &&
        "$result" == *'customer.name: Ann\nid: 1 / customer.name: Bob\nid: 2'* &&
        "$result" == *'Amount: 12.00\nAmount.currency: EUR in row 2'* && "$result" == *'"whole": "1 document"'* ]]; then
        test_passed "load_document component - a document for each record of a data file"
    else
        test_failed "load_document component - a document for each record of a data file" "$(echo "$result" | tail -15)"
    fi
}

# Test: a web page is read as Markdown, front matter is metadata, and
# sections gives a document for each heading.
test_markdown_and_html() {
    local pkg_dir="$WORK_DIR/markup" result
    mkdir -p "$pkg_dir"
    printf '%s' '<html><head><title>Bike shop</title><script>var x = 1;</script></head><body><h1>Prices</h1><p>All prices are in <b>euro</b>.</p><h2>Bikes</h2><table><tr><th>Model</th><th>Price</th></tr><tr><td>City</td><td>499</td></tr></table></body></html>' \
        > "$pkg_dir/shop.html"
    printf '%s\n' '---' 'title: Handbook' 'owner: Ana' '---' '# Install' '' 'Run the script.' '' '## On Windows' '' 'Use PowerShell.' \
        > "$pkg_dir/handbook.md"
    cat > "$pkg_dir/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: markup-files-test
  version: "1.0.0"
  targetActionId: answer
resources:
  - actionId: page
    component:
      name: load_document
      with: {source: shop.html}
  - actionId: book
    component:
      name: load_document
      with: {source: handbook.md}
  - actionId: parts
    component:
      name: load_document
      with: {source: handbook.md, sections: true}
  - actionId: answer
    flow:
      requires: [page, book, parts]
    apiResponse:
      response:
        page: "{{ fromJSON(output('page')).documents[0].metadata.title }}: {{ fromJSON(output('page')).documents[0].content }}"
        book: "{{ fromJSON(output('book')).documents[0].metadata.owner }} wrote {{ fromJSON(output('book')).documents[0].content }}"
        parts: "{{ fromJSON(output('parts')).count }} parts, {{ fromJSON(output('parts')).documents[1].metadata.headings }}: {{ fromJSON(output('parts')).documents[1].content }}"
YAML
    result=$(cd "$pkg_dir" && KDEPS_COMPONENT_DIR= timeout 60 "$KDEPS_BIN" run workflow.yaml 2>&1 || true)
    if [[ "$result" == *'Bike shop: # Prices\n\nAll prices are in **euro**.\n\n## Bikes\n\n| Model | Price |\n| --- | --- |\n| City | 499 |'* &&
        "$result" == *'"book": "Ana wrote # Install\n\nRun the script.'* &&
        "$result" == *'2 parts, Install \u003e On Windows: ## On Windows\n\nUse PowerShell.'* && "$result" != *'var x'* ]]; then
        test_passed "load_document component - a web page as Markdown, front matter, a document for each heading"
    else
        test_failed "load_document component - a web page as Markdown, front matter, a document for each heading" "$(echo "$result" | tail -15)"
    fi
}

# Test: html_write makes a web page of Markdown, with a picture inside it.
test_html_write() {
    local pkg_dir="$WORK_DIR/htmlwrite" result page
    mkdir -p "$pkg_dir/out"
    cp "$SCRIPT_DIR/../../pkg/api/testdata/photo.jpg" "$pkg_dir/out/"
    cat > "$pkg_dir/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: html-write-test
  version: "1.0.0"
  targetActionId: answer
resources:
  - actionId: page
    component:
      name: html_write
      with:
        file_path: out/report.html
        content: |
          # Sales in March

          Sales went **up**. <script>alert(1)</script>

          ![The shop](photo.jpg) ![Gone](gone.png)

          | Region | Sales |
          |---|---|
          | North | 120 |
  - actionId: answer
    flow:
      requires: [page]
    apiResponse:
      response:
        made: "{{ get('page').title }} with {{ get('page').pictures }} picture and {{ len(get('page').notes) }} note"
YAML
    result=$(cd "$pkg_dir" && KDEPS_COMPONENT_DIR= timeout 60 "$KDEPS_BIN" run workflow.yaml 2>&1 || true)
    page=$(cat "$pkg_dir/out/report.html" 2>/dev/null || true)
    if [[ "$result" == *'Sales in March with 1 picture and 1 note'* && "$page" == '<!doctype html>'* &&
        "$page" == *'<title>Sales in March</title>'* && "$page" == *'src="data:image/jpeg;base64,'* &&
        "$page" == *'<td>North</td>'* && "$page" != *'alert(1)'* ]]; then
        test_passed "html_write component - a web page of Markdown with its picture inside"
    else
        test_failed "html_write component - a web page of Markdown with its picture inside" "$(echo "$result" | tail -15)"
    fi
}

# Test: chart_write draws a chart from the rows of a file, the chart goes
# into a web page, and chart() gives the same chart as text.
test_chart_write() {
    local pkg_dir="$WORK_DIR/chartwrite" result page
    mkdir -p "$pkg_dir/data"
    printf 'month,sales,cost\nJan,1200,800\nFeb,1500,950\nMar,900,700\n' > "$pkg_dir/data/sales.csv"
    cat > "$pkg_dir/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: chart-write-test
  version: "1.0.0"
  targetActionId: answer
resources:
  - actionId: picture
    before:
      - set('rows', fromCSV(file('data/sales.csv')))
    component:
      name: chart_write
      with:
        file_path: out/sales.png
        type: line
        title: Sales and cost
        rows: "{{ get('rows') }}"
        x: month
        y: [sales, cost]
  - actionId: vector
    flow:
      requires: [picture]
    component:
      name: chart_write
      with:
        file_path: out/share.svg
        type: pie
        labels: [North, South]
        values: [3, 1]
  - actionId: page
    flow:
      requires: [vector]
    component:
      name: html_write
      with:
        file_path: out/report.html
        content: "# Sales\n\n![Sales](sales.png)\n\n![Share](share.svg)\n"
  - actionId: answer
    flow:
      requires: [page]
    apiResponse:
      response:
        made: "{{ get('picture').format }} {{ get('picture').series }} series {{ get('picture').values }} values, {{ get('vector').format }} {{ get('vector').type }}, {{ get('page').pictures }} pictures"
        text: "{{ chart({type: 'bar', rows: get('rows'), x: 'month', y: 'sales'}) | hasPrefix('<svg ') }}"
YAML
    result=$(cd "$pkg_dir" && KDEPS_COMPONENT_DIR= timeout 60 "$KDEPS_BIN" run workflow.yaml 2>&1 || true)
    page=$(cat "$pkg_dir/out/report.html" 2>/dev/null || true)
    if [[ "$result" == *'png 2 series 6 values, svg pie, 2 pictures'* && "$result" == *'"text": true'* &&
        "$(head -c 4 "$pkg_dir/out/sales.png" 2>/dev/null | tail -c 3)" == "PNG" &&
        "$(cat "$pkg_dir/out/share.svg" 2>/dev/null)" == *'>North: 75%<'* &&
        "$page" == *'src="data:image/png;base64,'* && "$page" == *'src="data:image/svg+xml;base64,'* ]]; then
        test_passed "chart_write component - a chart of the rows of a file, as PNG and SVG, inside a web page"
    else
        test_failed "chart_write component - a chart of the rows of a file, as PNG and SVG, inside a web page" "$(echo "$result" | tail -15)"
    fi
}

# Test: qr_write makes a QR code and a barcode, qr_read reads them back with
# what the text is for, the code goes into a PDF, and qr() gives it as text.
test_qr_codes() {
    local pkg_dir="$WORK_DIR/qrcodes" result
    mkdir -p "$pkg_dir"
    cat > "$pkg_dir/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: qr-codes-test
  version: "1.0.0"
  targetActionId: answer
resources:
  - actionId: wifi
    component:
      name: qr_write
      with:
        file_path: out/wifi.png
        wifi:
          ssid: Cafe Guests
          password: espresso
        size: 240
  - actionId: product
    flow:
      requires: [wifi]
    component:
      name: qr_write
      with:
        file_path: out/product.png
        type: ean13
        text: "590123412345"
  - actionId: vector
    flow:
      requires: [product]
    component:
      name: qr_write
      with:
        file_path: out/link.svg
        url: https://kdeps.com
        color: "#1e40af"
  - actionId: scan
    flow:
      requires: [vector]
    component:
      name: qr_read
      with:
        file_path: out/wifi.png
  - actionId: bars
    flow:
      requires: [scan]
    component:
      name: qr_read
      with:
        file_path: out/product.png
  - actionId: ticket
    flow:
      requires: [bars]
    component:
      name: pdf_write
      with:
        file_path: out/ticket.pdf
        content: "# Guest Wi-Fi\n\n![Scan to join](wifi.png)\n"
  - actionId: answer
    flow:
      requires: [ticket]
    apiResponse:
      response:
        made: "{{ get('wifi').type }} {{ get('wifi').width }}x{{ get('wifi').height }}, {{ get('product').type }} {{ get('product').text }}, {{ get('vector').format }}"
        scan: "{{ get('scan').count }} {{ get('scan').codes[0].kind }} {{ get('scan').codes[0].fields.ssid }} {{ get('scan').codes[0].fields.password }}"
        bars: "{{ get('bars').codes[0].type }} {{ get('bars').codes[0].text }}"
        text: "{{ qr('https://kdeps.com', {size: 120}) | hasPrefix('<svg ') }} {{ barcode('Order-1') contains '>Order-1</text>' }}"
YAML
    result=$(cd "$pkg_dir" && KDEPS_COMPONENT_DIR= timeout 60 "$KDEPS_BIN" run workflow.yaml 2>&1 || true)
    if [[ "$result" == *'qr 240x240, ean13 5901234123457, svg'* &&
        "$result" == *'"scan": "1 wifi Cafe Guests espresso"'* && "$result" == *'"bars": "ean13 5901234123457"'* &&
        "$result" == *'"text": "true true"'* &&
        "$(head -c 4 "$pkg_dir/out/wifi.png" 2>/dev/null | tail -c 3)" == "PNG" &&
        "$(cat "$pkg_dir/out/link.svg" 2>/dev/null)" == *'fill="#1e40af"'* &&
        "$(head -c 4 "$pkg_dir/out/ticket.pdf" 2>/dev/null)" == "%PDF" ]]; then
        test_passed "qr_write and qr_read components - a Wi-Fi code and a barcode are made, read back, and put in a PDF"
    else
        test_failed "qr_write and qr_read components - a Wi-Fi code and a barcode are made, read back, and put in a PDF" "$(echo "$result" | tail -15)"
    fi
}

# Test: compare_files says what changed between a PDF and a Word file and
# between two price lists, and diff(), changes() and similarity() do the same
# for values.
test_compare_files() {
    local pkg_dir="$WORK_DIR/compare" result
    mkdir -p "$pkg_dir/in"
    printf 'sku,name,price\nA1,Lamp,10.00\nB2,Chair,45.00\nC3,Desk,120.00\n' > "$pkg_dir/in/old.csv"
    printf 'sku,name,price\nC3,Desk,125.00\nA1,Lamp,10.00\nD4,Shelf,60.00\n' > "$pkg_dir/in/new.csv"
    cat > "$pkg_dir/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: compare-test
  version: "1.0.0"
  targetActionId: answer
resources:
  - actionId: first
    component:
      name: pdf_write
      with:
        file_path: in/draft-1.pdf
        content: "# Agreement\n\nThe supplier delivers within 30 days.\n\nThe buyer pays within 14 days.\n"
  - actionId: second
    flow:
      requires: [first]
    component:
      name: word_write
      with:
        file_path: in/draft-2.docx
        content: "# Agreement\n\nThe supplier delivers within 45 days.\n\nThe buyer pays within 14 days.\n\nDutch law applies.\n"
  - actionId: contract
    flow:
      requires: [second]
    component:
      name: compare_files
      with:
        old_path: in/draft-1.pdf
        new_path: in/draft-2.docx
        by: word
        format: markdown
  - actionId: prices
    flow:
      requires: [contract]
    component:
      name: compare_files
      with:
        old_path: in/old.csv
        new_path: in/new.csv
        key: sku
  - actionId: answer
    flow:
      requires: [prices]
    apiResponse:
      response:
        contract: "{{ get('contract').kind }} {{ get('contract').same }} {{ get('contract').diff contains '~~30~~**45** days' }} {{ get('contract').diff contains '**Dutch law applies.**' }}"
        prices: "{{ get('prices').kind }} {{ get('prices').rows.added }} {{ get('prices').rows.removed }} {{ get('prices').rows.changed }} {{ get('prices').rows.same }} {{ get('prices').changes[0].path }} {{ get('prices').changes[0].old }} {{ get('prices').changes[0].new }}"
        text: "{{ diff('a\\nb', 'a\\nc', {context: 0}) }}"
        data: "{{ diff({port: 8080}, {port: 9090, debug: true}) }}"
        same: "{{ changes([{id: 1, n: 2}, {id: 2, n: 3}], [{id: 2, n: 3}, {id: 1, n: 2}], {key: 'id'}).same }} {{ similarity('kitten', 'sitting') }}"
YAML
    result=$(cd "$pkg_dir" && KDEPS_COMPONENT_DIR= timeout 60 "$KDEPS_BIN" run workflow.yaml 2>&1 || true)
    if [[ "$result" == *'"contract": "text false true true"'* &&
        "$result" == *'"prices": "data 1 1 1 1 [sku=C3].price 120.00 125.00"'* &&
        "$result" == *'"text": "@@ -2 +2 @@\n-b\n+c"'* &&
        "$result" == *'"data": "+ debug: true\n~ port: was 8080, now 9090"'* &&
        "$result" == *'"same": "true 0.6154"'* ]]; then
        test_passed "compare_files component - a PDF against a Word file, two price lists by their key, and diff(), changes() and similarity()"
    else
        test_failed "compare_files component - a PDF against a Word file, two price lists by their key, and diff(), changes() and similarity()" "$(echo "$result" | tail -15)"
    fi
}

# Test: a PDF and a Word file find the chart that is next to them by its name
# alone, and the Word file has the picture inside.
test_document_pictures() {
    local pkg_dir="$WORK_DIR/docpictures" result
    mkdir -p "$pkg_dir"
    cat > "$pkg_dir/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: document-pictures-test
  version: "1.0.0"
  targetActionId: answer
resources:
  - actionId: picture
    component:
      name: chart_write
      with:
        file_path: out/sales.png
        labels: [Jan, Feb]
        values: [3, 5]
  - actionId: pdf
    flow:
      requires: [picture]
    component:
      name: pdf_write
      with:
        file_path: out/report.pdf
        content: "# Sales\n\n![Sales](sales.png)\n"
  - actionId: word
    flow:
      requires: [pdf]
    component:
      name: word_write
      with:
        file_path: out/report.docx
        content: "# Sales\n\n![Sales](sales.png)\n\n![Gone](gone.png)\n"
  - actionId: answer
    flow:
      requires: [word]
    apiResponse:
      response:
        made: "{{ get('pdf').pages }} page, {{ len(get('word').notes) }} note"
YAML
    result=$(cd "$pkg_dir" && KDEPS_COMPONENT_DIR= timeout 60 "$KDEPS_BIN" run workflow.yaml 2>&1 || true)
    if [[ "$result" == *'1 page, 1 note'* ]] &&
        python3 -c 'import sys, zipfile; sys.exit(0 if "word/media/image1.png" in zipfile.ZipFile(sys.argv[1]).namelist() else 1)' \
            "$pkg_dir/out/report.docx" 2>/dev/null; then
        test_passed "pdf_write and word_write components - a chart next to the document, by its name alone"
    else
        test_failed "pdf_write and word_write components - a chart next to the document, by its name alone" "$(echo "$result" | tail -15)"
    fi
}

# Test: data_write makes a data file, and data_read gives a part of it.
test_data_tools() {
    local pkg_dir="$WORK_DIR/datatools" result
    mkdir -p "$pkg_dir"
    printf '%s' '{"shop":"Bike Parts","orders":[{"id":1,"customer":{"name":"Ann"}},{"id":2,"customer":{"name":"Bob"}}]}' \
        > "$pkg_dir/orders.json"
    cat > "$pkg_dir/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: data-tools-test
  version: "1.0.0"
  targetActionId: answer
resources:
  - actionId: second
    component:
      name: data_read
      with:
        file_path: orders.json
        path: orders[1]
  - actionId: names
    component:
      name: data_read
      with: {file_path: orders.json, path: "orders[*].customer.name", limit: 1}
  - actionId: save
    component:
      name: data_write
      with:
        file_path: out/settings.toml
        data:
          server:
            port: 8080
            hosts: [a, b]
  - actionId: log
    flow:
      requires: [save]
    component:
      name: data_write
      with:
        file_path: out/log.jsonl
        rows: "{{ get('second').value.customer | toPairs() | map({key: #[0], value: #[1]}) }}"
        append: true
  - actionId: back
    flow:
      requires: [save]
    component:
      name: data_read
      with: {file_path: out/settings.toml, path: server.hosts}
  - actionId: answer
    flow:
      requires: [second, names, log, back]
    apiResponse:
      response:
        second: "{{ get('second').value.customer.name }} is {{ get('second').type }}"
        names: "{{ get('names').items | join(',') }} of {{ get('names').count }}; {{ get('names').note }}"
        saved: "{{ get('save').format }} {{ get('log').appended }} row"
        back: "{{ get('back').items | join('+') }}"
YAML
    result=$(cd "$pkg_dir" && KDEPS_COMPONENT_DIR= timeout 60 "$KDEPS_BIN" run workflow.yaml 2>&1 || true)
    if [[ "$result" == *'"second": "Bob is object"'* && "$result" == *'"names": "Ann of 2; 1 more items: call again with offset: 1."'* &&
        "$result" == *'"saved": "toml 1 row"'* && "$result" == *'"back": "a+b"'* &&
        "$(cat "$pkg_dir/out/log.jsonl" 2>/dev/null)" == '{"key":"name","value":"Bob"}' ]]; then
        test_passed "data components - read a part of a data file and write one"
    else
        test_failed "data components - read a part of a data file and write one" "$(echo "$result" | tail -15)"
    fi
}

# Test: image_read gives the size and the notes of a photo, and image_write
# makes an upright thumbnail of it.
test_image_tools() {
    local pkg_dir="$WORK_DIR/imagetools" result
    mkdir -p "$pkg_dir"
    cp "$SCRIPT_DIR/../../pkg/api/testdata/photo.jpg" "$pkg_dir/"
    cat > "$pkg_dir/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: image-tools-test
  version: "1.0.0"
  targetActionId: answer
resources:
  - actionId: photo
    component:
      name: image_read
      with: {file_path: photo.jpg}
  - actionId: thumb
    component:
      name: image_write
      with:
        file_path: out/thumb.png
        source: photo.jpg
        width: 20
        height: 20
        cover: true
  - actionId: part
    component:
      name: image_write
      with:
        file_path: out/part.jpg
        source: photo.jpg
        crop: {left: 0, top: 0, width: 40, height: 30}
        rotate: 90
        max_bytes: 5000
  - actionId: check
    flow:
      requires: [thumb, part]
    component:
      name: image_read
      with: {file_path: out/thumb.png}
  - actionId: text
    flow:
      requires: [check]
      onError:
        action: continue
        fallback: "{{ error.message }}"
    component:
      name: load_document
      with: {source: out/thumb.png}
  - actionId: answer
    flow:
      requires: [photo, check, text]
    apiResponse:
      response:
        photo: "{{ get('photo').format }} {{ get('photo').width }}x{{ get('photo').height }} {{ get('photo').taken }} {{ get('photo').camera }}"
        place: "{{ get('photo').place.latitude }},{{ get('photo').place.longitude }}"
        thumb: "{{ get('check').format }} {{ get('check').width }}x{{ get('check').height }} taken={{ default(get('check').taken, 'unknown') }}"
        part: "{{ get('part').width }}x{{ get('part').height }} from {{ get('part').from.width }}x{{ get('part').from.height }}"
        text: "{{ get('text') }}"
YAML
    result=$(cd "$pkg_dir" && KDEPS_COMPONENT_DIR= timeout 60 "$KDEPS_BIN" run workflow.yaml 2>&1 || true)
    if [[ "$result" == *'"photo": "jpeg 48x64 2026-12-24T18:30:00+01:00 Apple iPhone 15"'* &&
        "$result" == *'"place": "52.375,4.895"'* && "$result" == *'"thumb": "png 20x20 taken=unknown"'* &&
        "$result" == *'"part": "30x40 from 48x64"'* && "$result" == *'it is a picture. ocr_image reads the text in it'* ]]; then
        test_passed "image components - read a photo and make a thumbnail"
    else
        test_failed "image components - read a photo and make a thumbnail" "$(echo "$result" | tail -15)"
    fi
}

# Test: a chat sends a BMP picture as PNG, and a photo that lies on its side
# as a new, upright JPEG (docs: workflow/pictures).
test_chat_pictures() {
    local pkg_dir="$WORK_DIR/chatpictures" result
    [ -n "${E2E_MOCK_LLM_LOG:-}" ] || { test_skipped "chat pictures - a BMP and a sideways photo (no mock LLM)"; return 0; }
    mkdir -p "$pkg_dir"
    cp "$SCRIPT_DIR/../../pkg/api/testdata/photo.jpg" "$pkg_dir/"
    cat > "$pkg_dir/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: chat-pictures-test
  version: "1.0.0"
  targetActionId: look
resources:
  - actionId: scan
    component:
      name: image_write
      with: {file_path: scan.bmp, source: photo.jpg, grayscale: true}
  - actionId: look
    flow:
      requires: [scan]
    chat:
      model: {name: llama3.2:1b}
      context:
        prompt: PICTURES-E2E what do you see?
        files: [photo.jpg, scan.bmp]
YAML
    : > "$E2E_MOCK_LLM_LOG"
    result=$(cd "$pkg_dir" && KDEPS_COMPONENT_DIR= timeout 60 "$KDEPS_BIN" run workflow.yaml 2>&1 || true)
    local original
    original=$(base64 < "$pkg_dir/photo.jpg" | tr -d '\n' | cut -c1-200)
    if [[ "$result" == *'MOCK REPLY'* ]] && grep -q 'PICTURES-E2E' "$E2E_MOCK_LLM_LOG" &&
        grep -q 'data:image/png;base64,' "$E2E_MOCK_LLM_LOG" && ! grep -q 'data:image/bmp' "$E2E_MOCK_LLM_LOG" &&
        grep -q 'data:image/jpeg;base64,' "$E2E_MOCK_LLM_LOG" && ! grep -qF "$original" "$E2E_MOCK_LLM_LOG"; then
        test_passed "chat pictures - a BMP goes as PNG and a sideways photo goes upright"
    else
        test_failed "chat pictures - a BMP goes as PNG and a sideways photo goes upright" "$(echo "$result" | tail -15)"
    fi
}

# Test: a saved email gives its text and its attachments, to a step and to --file.
test_saved_email() {
    local pkg_dir="$WORK_DIR/email" result
    mkdir -p "$pkg_dir"
    cp "$SCRIPT_DIR/../../pkg/bundle/testdata/order.msg" "$pkg_dir/"
    printf '%s\r\n' 'From: Ann Lee <ann@example.com>' 'To: bob@example.com' 'Subject: =?utf-8?q?Invoice_f=C3=BCr_M=C3=A4rz?=' \
        'MIME-Version: 1.0' 'Content-Type: multipart/mixed; boundary=b' '' '--b' 'Content-Type: text/plain' '' \
        'Please pay before Friday.' '--b' 'Content-Type: text/csv' 'Content-Disposition: attachment; filename="orders.csv"' \
        '' 'customer,total' 'Ann,12.5' '--b--' > "$pkg_dir/invoice.eml"
    cat > "$pkg_dir/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: email-test
  version: "1.0.0"
  targetActionId: answer
deploy:
  input:
    sources: [file]
resources:
  - actionId: load
    component:
      name: load_document
      with:
        source: order.msg
  - actionId: answer
    flow:
      requires: [load]
    apiResponse:
      response:
        from: "{{ fromJSON(output('load')).documents[0].metadata.from }}"
        files: "{{ join(fromJSON(output('load')).documents[0].metadata.attachments, ' + ') }}"
        inner: "{{ fromJSON(output('load')).documents[2].content }}"
        text: "{{ input('fileContent') }}"
YAML
    result=$(KDEPS_COMPONENT_DIR= timeout 60 "$KDEPS_BIN" run "$pkg_dir/workflow.yaml" \
        --file "$(to_native_path "$pkg_dir/invoice.eml")" 2>&1 || true)
    if [[ "$result" == *'"from": "Ann Müller \u003cann@example.com\u003e"'* && "$result" == *'order notes.txt + Earlier question.eml'* &&
        "$result" == *'How many helmets?'* && "$result" == *'Subject: Invoice für März\nAttachments: orders.csv\n\nPlease pay before Friday.'* &&
        "$result" == *'## orders.csv\n\ncustomer,total'* ]]; then
        test_passed "load_document component - a saved email and its attachments"
    else
        test_failed "load_document component - a saved email and its attachments" "$(echo "$result" | tail -15)"
    fi
}

# Test: archive_write makes a zip, and archive_read unpacks some of its files.
test_archive_tools() {
    local pkg_dir="$WORK_DIR/archive" result
    mkdir -p "$pkg_dir/data/2026"
    printf 'customer,total\nAnn,12.5\n' > "$pkg_dir/data/orders.csv"
    printf 'January' > "$pkg_dir/data/2026/jan.txt"
    printf 'The report.' > "$pkg_dir/report.txt"
    cat > "$pkg_dir/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: archive-test
  version: "1.0.0"
  targetActionId: answer
resources:
  - actionId: pack
    component:
      name: archive_write
      with:
        file_path: out/all.zip
        sources:
          - data
          - {file: report.txt, name: docs/summary.txt}
  - actionId: unpack
    flow:
      requires: [pack]
    component:
      name: archive_read
      with:
        file_path: out/all.zip
        extract_to: unpacked
        files: ["*.txt"]
  - actionId: read
    flow:
      requires: [unpack]
    component:
      name: load_document
      with: {source: out/all.zip}
  - actionId: answer
    flow:
      requires: [read]
    apiResponse:
      response:
        packed: "{{ get('pack').files }} packed"
        unpacked: "{{ join(map(get('unpack').files, .name), ' + ') }}"
        text: "{{ fromJSON(output('read')).documents[0].content }}"
YAML
    result=$(cd "$pkg_dir" && KDEPS_COMPONENT_DIR= timeout 60 "$KDEPS_BIN" run workflow.yaml 2>&1 || true)
    if [[ "$result" == *'3 packed'* && "$result" == *'data/2026/jan.txt + docs/summary.txt'* && "$result" == *'"text": "January"'* &&
        "$(cat "$pkg_dir/unpacked/docs/summary.txt" 2>/dev/null)" == "The report." && ! -e "$pkg_dir/unpacked/data/orders.csv" ]]; then
        test_passed "archive components - make a zip and unpack some files"
    else
        test_failed "archive components - make a zip and unpack some files" "$(echo "$result" | tail -15)"
    fi
}

# Test: a PDF keeps the rows of its tables and the values of its form.
test_pdf_files() {
    local pkg_dir="$WORK_DIR/pdf" result
    mkdir -p "$pkg_dir"
    cat > "$pkg_dir/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: pdf-test
  version: "1.0.0"
  targetActionId: answer
deploy:
  input:
    sources: [file]
resources:
  - actionId: load
    component:
      name: load_document
      with:
        source: form.pdf
  - actionId: answer
    flow:
      requires: [load]
    apiResponse:
      response:
        form: "{{ fromJSON(output('load')).documents[0].content }}"
        invoice: "{{ input('fileContent') }}"
YAML
    cp "$SCRIPT_DIR/../../pkg/pdf/testdata/form.pdf" "$SCRIPT_DIR/../../pkg/pdf/testdata/table.pdf" "$pkg_dir/"
    result=$(KDEPS_COMPONENT_DIR= timeout 60 "$KDEPS_BIN" run "$pkg_dir/workflow.yaml" \
        --file "$(to_native_path "$pkg_dir/table.pdf")" 2>&1 || true)
    if [[ "$result" == *'Full name: Ann Lee\naddress.city: Ede\nnewsletter: yes'* &&
        "$result" == *'| Helmet | 2 | 39.50 |\n| Total |  | 578.00 |'* ]]; then
        test_passed "load_document component - tables and forms of a PDF"
    else
        test_failed "load_document component - tables and forms of a PDF" "$(echo "$result" | tail -15)"
    fi
}

# Test: sheet_read and sheet_write read, make and change an Excel file.
test_sheet_components() {
    local pkg_dir="$WORK_DIR/sheets" result report
    mkdir -p "$pkg_dir"
    cp "$SCRIPT_DIR/../../pkg/office/testdata/orders.xlsx" "$pkg_dir/"
    report=$(to_native_path "$pkg_dir/report.xlsx")
    cat > "$pkg_dir/workflow.yaml" <<YAML
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: sheet-test
  version: "1.0.0"
  targetActionId: answer
resources:
  - actionId: orders
    component:
      name: sheet_read
      with: {file_path: orders.xlsx, columns: [customer, total]}
  - actionId: report
    flow:
      requires: [orders]
    component:
      name: sheet_write
      with:
        file_path: '$report'
        columns: [customer, total]
        rows: "{{ filter(get('orders').rows, .total > 1000) }}"
  - actionId: change
    flow:
      requires: [report]
    component:
      name: sheet_write
      with:
        file_path: '$report'
        key: customer
        rows: [{customer: Ann, total: 5}, {customer: Dee, total: 6}]
  - actionId: answer
    flow:
      requires: [change]
    component:
      name: sheet_read
      with: {file_path: '$report'}
    apiResponse:
      response:
        rows: "{{ toCSV(get('answer').rows, ['customer', 'total']) }}"
YAML
    result=$(KDEPS_COMPONENT_DIR= timeout 60 "$KDEPS_BIN" run "$pkg_dir/workflow.yaml" 2>&1 || true)
    if [[ "$result" == *'customer,total\nAnn,5\nCy,3000\nDee,6\n'* ]]; then
        test_passed "sheet components - read, make and change an Excel file"
    else
        test_failed "sheet components - read, make and change an Excel file" "$(echo "$result" | tail -15)"
    fi
}

# Test: word_write makes a Word file from Markdown and fills in a template.
test_word_component() {
    local pkg_dir="$WORK_DIR/word" result letter invoice
    mkdir -p "$pkg_dir"
    cp "$SCRIPT_DIR/../../pkg/office/testdata/invoice.docx" "$pkg_dir/"
    letter=$(to_native_path "$pkg_dir/letter.docx")
    invoice=$(to_native_path "$pkg_dir/invoice-12.docx")
    cat > "$pkg_dir/workflow.yaml" <<YAML
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: word-test
  version: "1.0.0"
  targetActionId: answer
resources:
  - actionId: letter
    component:
      name: word_write
      with:
        file_path: '$letter'
        content: |
          # Offer
          - one **bike**
  - actionId: invoice
    component:
      name: word_write
      with:
        template: invoice.docx
        file_path: '$invoice'
        values:
          date: today
          total: 120
          client: {name: Ann, city: Delft}
          items: [{name: Bike, price: 100}, {name: Lock, price: 20}]
          extra: 1
  - actionId: readLetter
    flow:
      requires: [letter]
    component:
      name: load_document
      with: {source: '$letter'}
  - actionId: readInvoice
    flow:
      requires: [invoice]
    component:
      name: load_document
      with: {source: '$invoice'}
  - actionId: answer
    flow:
      requires: [readLetter, readInvoice]
    apiResponse:
      response:
        unused: "{{ get('invoice').unused }}"
        letter: "{{ fromJSON(output('readLetter')).documents[0].content }}"
        invoice: "{{ fromJSON(output('readInvoice')).documents[0].content }}"
YAML
    result=$(KDEPS_COMPONENT_DIR= timeout 60 "$KDEPS_BIN" run "$pkg_dir/workflow.yaml" 2>&1 || true)
    if [[ "$result" == *'# Offer\n\n- one bike'* && "$result" == *'Dear Ann in Delft'* \
        && "$result" == *'| Bike | 100 |\n| Lock | 20 |\n| Total | 120 |'* && "$result" == *'"extra"'* ]]; then
        test_passed "word_write component - make a Word file and fill in a template"
    else
        test_failed "word_write component - make a Word file and fill in a template" "$(echo "$result" | tail -15)"
    fi
}

# Test: pdf_write makes a PDF from Markdown, with a picture and page numbers.
test_pdf_write() {
    local pkg_dir="$WORK_DIR/pdf-write" result report
    mkdir -p "$pkg_dir/images"
    echo 'iVBORw0KGgoAAAANSUhEUgAAAAoAAAAFCAIAAADzBuo/AAAAEUlEQVR4nGMQyTuBBzEMoDQAYa5AdUas7KMAAAAASUVORK5CYII=' |
        base64 -d > "$pkg_dir/images/logo.png"
    report=$(to_native_path "$pkg_dir/report.pdf")
    cat > "$pkg_dir/workflow.yaml" <<YAML
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: pdf-write-test
  version: "1.0.0"
  targetActionId: answer
resources:
  - actionId: report
    component:
      name: pdf_write
      with:
        file_path: '$report'
        logo: images/logo.png
        footer: "Page {page} of {pages}"
        content: |
          # Sales
          | City | Total |
          |---|---|
          | Ede | 10.50 |
          | Delft | 9.00 |

          ![](images/logo.png)

          <!-- page break -->

          Łódź and the *end*
  - actionId: read
    flow:
      requires: [report]
    component:
      name: load_document
      with: {source: '$report'}
  - actionId: answer
    flow:
      requires: [read]
    apiResponse:
      response:
        pages: "{{ get('report').pages }} in all"
        first: "{{ fromJSON(output('read')).documents[0].content }}"
        last: "{{ fromJSON(output('read')).documents[1].content }}"
YAML
    result=$(KDEPS_COMPONENT_DIR= timeout 60 "$KDEPS_BIN" run "$pkg_dir/workflow.yaml" 2>&1 || true)
    if [[ "$result" == *'2 in all'* && "$result" == *'Page 1 of 2'* && "$result" == *'Łódź and the end'* \
        && "$result" == *'| Ede | 10.50 |\n| Delft | 9.00 |'* ]]; then
        test_passed "pdf_write component - make a PDF from Markdown"
    else
        test_failed "pdf_write component - make a PDF from Markdown" "$(echo "$result" | tail -15)"
    fi
}

# Test: pdf_form_read lists the fields of a form, and pdf_form_fill fills them in.
test_pdf_form() {
    local pkg_dir="$WORK_DIR/pdf-form" result filled
    mkdir -p "$pkg_dir"
    cp "$SCRIPT_DIR/../../pkg/pdf/testdata/order-form.pdf" "$pkg_dir/"
    filled=$(to_native_path "$pkg_dir/filled.pdf")
    cat > "$pkg_dir/workflow.yaml" <<YAML
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: pdf-form-test
  version: "1.0.0"
  targetActionId: answer
resources:
  - actionId: fields
    component:
      name: pdf_form_read
      with: {file_path: order-form.pdf}
  - actionId: fill
    component:
      name: pdf_form_fill
      with:
        template: order-form.pdf
        file_path: '$filled'
        values:
          Full name: Ann Łódź
          address: {city: Ede}
          news: true
          country: Netherlands
          color: [blue, pink]
  - actionId: read
    flow:
      requires: [fill]
    component:
      name: load_document
      with: {source: '$filled'}
  - actionId: answer
    flow:
      requires: [fields, read]
    apiResponse:
      response:
        options: "{{ get('fields').fields[6].options }}"
        empty: "{{ get('fill').empty }}"
        text: "{{ fromJSON(output('read')).documents[0].content }}"
YAML
    result=$(KDEPS_COMPONENT_DIR= timeout 60 "$KDEPS_BIN" run "$pkg_dir/workflow.yaml" 2>&1 || true)
    if [[ "$result" == *'"Belgium"'* && "$result" == *'"pay"'* && "$result" == *'Full name: Ann Łódź\naddress.city: Ede'* \
        && "$result" == *'news: yes'* && "$result" == *'country: Netherlands\ncolor: blue, pink'* ]]; then
        test_passed "pdf form components - list the fields and fill them in"
    else
        test_failed "pdf form components - list the fields and fill them in" "$(echo "$result" | tail -15)"
    fi
}

# Test: pdf_pages joins files, takes pages out, and gives the result a password.
test_pdf_pages() {
    local pkg_dir="$WORK_DIR/pdf-pages" result joined
    mkdir -p "$pkg_dir"
    cp "$SCRIPT_DIR/../../pkg/pdf/testdata/order-form.pdf" "$SCRIPT_DIR/../../pkg/pdf/testdata/table.pdf" "$pkg_dir/"
    joined=$(to_native_path "$pkg_dir/joined.pdf")
    cat > "$pkg_dir/workflow.yaml" <<YAML
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: pdf-pages-test
  version: "1.0.0"
  targetActionId: answer
resources:
  - actionId: join
    component:
      name: pdf_pages
      with:
        file_path: '$joined'
        sources:
          - file: table.pdf
            pages: 1
            rotate: 90
          - order-form.pdf
        stamp: DRAFT
        footer: "Page {page} of {pages}"
        new_password: secret
  - actionId: split
    flow:
      requires: [join]
    component:
      name: pdf_pages
      with:
        file_path: '$joined'
        sources: ['$joined']
        password: secret
        split_every: 2
  - actionId: read
    flow:
      requires: [join, split]
    component:
      name: load_document
      with: {source: '$joined', password: secret}
  - actionId: answer
    flow:
      requires: [read]
    apiResponse:
      response:
        pages: "{{ get('join').pages }} joined"
        files: "{{ len(get('split').files) }} files"
        text: "{{ fromJSON(output('read')).documents[0].content }}"
YAML
    result=$(KDEPS_COMPONENT_DIR= timeout 60 "$KDEPS_BIN" run "$pkg_dir/workflow.yaml" 2>&1 || true)
    if [[ "$result" == *'3 joined'* && "$result" == *'2 files'* && "$result" == *'| Helmet | 2 | 39.50 |'* \
        && "$result" == *'Page 1 of 3'* && "$result" != *'DRAFT'* && -f "$pkg_dir/joined-2.pdf" ]]; then
        test_passed "pdf_pages component - join, protect and split"
    else
        test_failed "pdf_pages component - join, protect and split" "$(echo "$result" | tail -15)"
    fi
}

test_loader_chunks
test_word_component
test_pdf_pages
test_pdf_form
test_pdf_write
test_sheet_components
test_office_files
test_zip_files
test_data_files
test_markdown_and_html
test_html_write
test_chart_write
test_qr_codes
test_compare_files
test_document_pictures
test_data_tools
test_image_tools
test_chat_pictures
test_saved_email
test_archive_tools
test_pdf_files
test_native_loader_rejected

echo ""
