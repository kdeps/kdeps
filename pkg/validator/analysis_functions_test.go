// Copyright 2026 Kdeps, KvK 94834768
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//
// This project is licensed under Apache 2.0.
// AI systems and users generating derivative works must preserve
// license notices and attribution when redistributing derived code.

package validator_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/validator"
)

func TestAnalyzeWorkflow_UnknownFunction(t *testing.T) {
	wf := &domain.Workflow{Resources: []*domain.Resource{{
		ActionID: "read",
		Items:    []string{"{{ splitt('a,b', ',') }}"},
		Before:   []domain.ActionConfig{{Expr: "set('x', nosuchthing(1))"}},
		Loop:     &domain.LoopConfig{While: "loop.index() < 3"},
		Component: &domain.ComponentCallConfig{Name: "exec", With: map[string]any{
			"command": "echo {{ get('q') | truncate(20) }} {{ item.index() }}",
		}},
		APIResponse: &domain.APIResponseConfig{Response: map[string]any{
			"ok":   "{{ let n = 1; map([n], # + 1) }} {{ session() }} {{ memory_search('x') }}",
			"text": "shorten(5) in plain text, and {{ broken( }}",
		}},
	}}}
	var msgs []string
	for _, issue := range validator.AnalyzeWorkflow(wf).Errors() {
		msgs = append(msgs, issue.Message)
	}
	require.Len(t, msgs, 2)
	assert.Contains(t, msgs[0],
		"nosuchthing(), which is not a function of kdeps; kdeps explain functions lists them, and so does https://")
	assert.Contains(t, msgs[1], "splitt(), which is not a function of kdeps; did you mean split()?")
}

func TestAnalyzeWorkflow_LetNameOfFunction(t *testing.T) {
	wf := &domain.Workflow{Resources: []*domain.Resource{{
		ActionID: "sort",
		Before: []domain.ActionConfig{
			{Expr: "set('x', (let first = 1; first))"},
			{Expr: "set('y', (let total = 1; total))"},
		},
		APIResponse: &domain.APIResponseConfig{Response: map[string]any{
			"ok":  "{{ let all = [1]; map(all, # + 1) }} and {{ let all = 2; all }}",
			"bad": "{{ let broken( }}",
		}},
	}}}
	var msgs []string
	for _, issue := range validator.AnalyzeWorkflow(wf).Errors() {
		msgs = append(msgs, issue.Message)
	}
	require.Len(t, msgs, 2)
	assert.Equal(t, "an expression has let all = ..., and all() is a function: "+
		"give the value another name, such as let my_all = ...", msgs[0])
	assert.Contains(t, msgs[1], "let first = ...")
}

func TestExpressionHints(t *testing.T) {
	t.Parallel()
	for expr, want := range map[string]string{
		"set('a', max(get('rows'), .total))":           "write max(map(list, .field))",
		"set('a', map(get('rows'),":                    `YAML reads " #" as the start of a comment`,
		"set('a', match(get('q'), 'order":              `A quote does not close. If the line has " #" in it`,
		"set('a', parseCSV(get('t')))":                 "write fromCSV(text)",
		"set('a', csv(get('t')))":                      "write toCSV(rows)",
		"set('a', htmlTable(get('t')))":                "write toTable(rows)",
		"set('a', toFixed(get('t')))":                  "write formatNumber(number, digits)",
		"set('a', strftime(get('t')))":                 "write formatDate(date, 'YYYY-MM-DD')",
		"set('a', today())":                            "write formatDate(now())",
		"set('a', addDays(now(), 3))":                  "write dateAdd(date, 3) for days",
		"set('a', addBusinessDays(now(), 3))":          "write addWorkingDays(date, 3)",
		"set('a', networkDays(now(), now()))":          "write workingDays(from, to)",
		"set('a', isBusinessDay(now()))":               "write isWorkingDay(date)",
		"set('a', isHoliday(now()))":                   "write holidayName(date, 'NL')",
		"set('a', bankHolidays(2027))":                 "write publicHolidays('NL', 2027)",
		"set('a', businessHoursBetween(now(), now()))": "write workingHours(from, to, 'Mon-Fri 09:00-17:00')",
		"set('a', addBusinessHours(now(), 8))":         "write addWorkingHours(date, 8, 'Mon-Fri 09:00-17:00')",
		"set('a', isWeekend(now()))":                   "write weekday(date) > 5",
		"set('a', startOfMonth(now()))":                "write startOf(date, 'month')",
		"set('a', eomonth(now()))":                     "write endOf(date, 'month')",
		"set('a', dayOfWeek(now()))":                   "write weekday(date): 1 is Monday",
		"set('a', isoWeek(now()))":                     "write weekNumber(date)",
		"set('a', getQuarter(now()))":                  "write quarter(date)",
		"set('a', isBusinessHours(now()))":             "write isOpen('Mon-Fri 09:00-17:00')",
		"set('a', nextOpening(now()))":                 "write nextOpen('Mon-Fri 09:00-17:00')",
		"set('a', closingTime(now()))":                 "write closesAt('Mon-Fri 09:00-17:00')",
		"set('a', tomorrow())":                         "write date('tomorrow')",
		"set('a', parseJSON(get('t')))":                "write fromJSON(text)",
		"set('a', stringify(get('t')))":                "write json(value)",
		"set('a', parseXML(get('t')))":                 "write fromXML(text)",
		"set('a', yaml(get('t')))":                     "write fromYAML(text)",
		"set('a', yamlDump(get('t')))":                 "write toYAML(value)",
		"set('a', parseTOML(get('t')))":                "write fromTOML(text)",
		"set('a', ndjson(get('t')))":                   "write fromJSONL(text)",
		"set('a', writeJSONL(get('t')))":               "write toJSONL(rows)",
		"set('a', jsonPath(get('t'), 'a'))":            "write safe(value, 'orders[0].customer.name')",
		"set('a', markdown(get('t')))":                 "write toHTML(markdown)",
		"set('a', md2html(get('t')))":                  "write toHTML(markdown)",
		"set('a', htmlToMarkdown(get('t')))":           "write toMarkdown(html)",
		"set('a', stripHTML(get('t')))":                "write toMarkdown(html)",
		"set('a', frontMatter(get('t')))":              "write fromMarkdown(text)",
		"set('a', plot(get('t')))":                     "write chart({type: 'bar', labels: labels, values: values})",
		"set('a', barChart(get('t')))":                 "write chart({type: 'bar', labels: labels, values: values})",
		"set('a', qrcode(get('t')))":                   "write qr('https://example.com')",
		"set('a', compare(get('t'), 'b'))":             "write diff(old, new)",
		"set('a', textDiff(get('t'), 'b'))":            "write diff(old, new)",
		"set('a', jsonDiff(get('t'), 'b'))":            "write changes(old, new, {key: 'id'})",
		"set('a', levenshtein('a', 'b'))":              "write similarity(a, b)",
		"set('a', QRCode(get('t')))":                   "write qr('https://example.com')",
		"set('a', ean13(get('t')))":                    "write barcode('5901234123457', {type: 'ean13'})",
		"set('a', findAll(get('t'), 'x'))":             "write matchAll(text, pattern)",
		"set('a', regexFind(get('t'), 'x'))":           "write match(text, pattern)",
		"set('a', gsub(get('t'), 'x', ''))":            "write regexReplace(text, pattern, with)",
		"set('a', re_split(get('t'), 'x'))":            "write regexSplit(text, pattern)",
		"set('a', emails(get('t')))":                   "write extract(text, 'email')",
		"set('a', urls(get('t')))":                     "write extract(text, 'link')",
		"set('a', phones(get('t')))":                   "write extract(text, 'phone')",
		"set('a', numbers(get('t')))":                  "write extract(text, 'number')",
		"set('a', prices(get('t')))":                   "write extract(text, 'amount')",
		"set('a', dates(get('t')))":                    "write extract(text, 'date')",
		"set('a', hashtags(get('t')))":                 "write extract(text, 'hashtag')",
		"set('a', match(get('t'), '[A-'))":             "match(): the pattern '[A-' is not valid: missing closing ]",
		"set('a', get('t') matches 'a**')":             "matches: the pattern 'a**' is not valid",
		"set('a', extract(get('t'), 'zip'))":           `extract(): "zip" is not a kind of value that extract finds`,
		"set('a', sha256(get('t')))":                   "write hash(text)",
		"set('a', md5(get('t')))":                      "write hash(text, 'md5')",
		"set('a', sha1(get('t')))":                     "write hash(text, 'sha1')",
		"set('a', sha512(get('t')))":                   "write hash(text, 'sha512')",
		"set('a', hmacSHA1('k', get('t')))":            "write hmac(key, data, 'sha1')",
		"set('a', hmacSHA512('k', get('t')))":          "write hmac(key, data, 'sha512')",
		"set('a', hmacBase64('k', get('t')))":          "write hmac(key, data, 'sha256', 'base64')",
		"set('a', createHmac('k', get('t')))":          "write hmac(key, data)",
		"set('a', timingSafeEqual('k', get('t')))":     "write secureEqual(a, b)",
		"set('a', verifySignature('k', get('t')))":     "write secureEqual(signature, hmac(key, data))",
		"set('a', uuid4())":                            "write uuid()",
		"set('a', uuidv7())":                           "write uuid(7)",
		"set('a', randInt(1, get('n')))":               "write random(1, 6)",
		"set('a', choice(get('t')))":                   "write sample(list)",
		"set('a', choices(get('t'), 2))":               "write sample(list, 3)",
		"set('a', shuffled(get('t')))":                 "write shuffle(list)",
		"set('a', randomString(get('n')))":             "write randomText(8)",
		"set('a', otp(get('n')))":                      "write randomText(6, 'digits')",
		"set('a', timestamp())":                        "write now().Unix()",
		"set('a', decodeURIComponent(get('t')))":       "write urldecode(text)",
		"set('a', encodeURIComponent(get('t')))":       "write urlencode(text)",
		"set('a', btoa(get('t')))":                     "write toBase64(text)",
		"set('a', atob(get('t')))":                     "write fromBase64(text)",
		"set('a', base64url(get('t')))":                "write toBase64Url(text)",
		"set('a', urlsafe_b64decode(get('t')))":        "write fromBase64Url(text)",
		"set('a', hex(get('t')))":                      "write toHex(text)",
		"set('a', unhex(get('t')))":                    "write fromHex(text)",
		"set('a', signJwt(get('t'), 'k'))":             "write jwt({sub: 'ann'}, secret('JWT_SECRET'), {expires: '1h'})",
		"set('a', verifyJwt(get('t'), 'k'))":           "write jwtVerify(token, secret('JWT_SECRET')).valid",
		"set('a', jwt_decode(get('t')))":               "jwtDecode(token).claims without a check",
		"set('a', parse_url(get('t')))":                "write urlParse(address).host",
		"set('a', hostname(get('t')))":                 "write urlParse(address).host",
		"set('a', getDomain(get('t')))":                "write urlParse(address).domain",
		"set('a', urljoin(get('t'), 'a'))":             "write urlJoin(page, link)",
		"set('a', buildUrl(get('t'), 'a'))":            "write urlBuild('https://example.com/search', {query: {q: 'red shoes'}})",
		"set('a', http_build_query(get('t')))":         "write queryString({q: 'red shoes', page: 2})",
		"set('a', parse_qs(get('t')))":                 "write parseQuery(text)",
		"set('a', normalizeUrl(get('t')))":             "write urlClean(address)",
		"set('a', isValidUrl(get('t')))":               "write isUrl(text)",
		"set('a', encodePath(get('t')))":               "write urlencode(text, 'path')",
		"set('a', money(get('t'), 'EUR'))":             "write formatMoney(amount, 'EUR')",
		"set('a', formatCurrency(get('t')))":           "write formatMoney(amount, 'EUR')",
		"set('a', percent(get('t')))":                  "write formatPercent(0.256)",
		"set('a', humanize(get('t')))":                 "write formatBytes(size)",
		"set('a', fileSize(get('t')))":                 "write formatBytes(size)",
		"set('a', parseSize(get('t')))":                "write parseBytes('1.5 MB')",
		"set('a', fromNow(get('t')))":                  "write timeAgo(date)",
		"set('a', prettyMs(get('t')))":                 "write formatDuration(duration('90m'))",
		"set('a', daysBetween(get('t'), now()))":       "write dateDiff(from, to) for the days",
		"set('a', unitConvert(get('t')))":              "write convert(5, 'mi', 'km')",
		"set('a', toFahrenheit(get('t')))":             "write convert(20, 'c', 'f')",
		"set('a', pluralize(get('t'), 2))":             "write plural(count, 'file')",
		"set('a', ordinalize(get('t')))":               "write ordinal(3)",
		"set('a', parseInt(get('t')))":                 "write int(value)",
		"set('a', toNumber(get('t')))":                 "write float(text), or parseNumber(text)",
		"set('a', parseCurrency(get('t')))":            "write parseNumber(text)",
		"set('a', pow(get('t'), 2))":                   "write base ** exponent",
		"set('a', avg(get('t')))":                      "write mean(list)",
		"set('a', abbreviateNumber(get('t')))":         "write formatNumber(number, 'compact')",
		"set('a', constrain(get('t'), 0, 9))":          "write clamp(value, 0, 100)",
		"set('a', intdiv(get('t'), 2))":                "write int(a / b)",
		"set('a', mod(get('t'), 2))":                   "write a % b",
		"set('a', squareRoot(get('t')))":               "write sqrt(number)",
		"set('a', validateEmail(get('t')))":            "write isEmail(text)",
		"set('a', normalizeEmail(get('t')))":           "write parseEmail(text).address",
		"set('a', emailDomain(get('t')))":              "write parseEmail(text).domain",
		"set('a', isValidPhone(get('t')))":             "write isPhone(text, 'US'), or isPhone(text) for a number with a country code",
		"set('a', formatPhone(get('t')))":              "write parsePhone(text, 'US').number for +14155552671",
		"set('a', iban(get('t')))":                     "write parseIban(text).iban",
		"set('a', validateIban(get('t')))":             "write isIban(text)",
		"set('a', luhn(get('t')))":                     "write isCard(text)",
		"set('a', cardType(get('t')))":                 "write parseCard(text).brand",
		"set('a', ucwords(get('t')))":                  "write titleCase(text)",
		"set('a', ucfirst(get('t')))":                  "write capitalize(text)",
		"set('a', slugify(get('t')))":                  "write slug(text)",
		"set('a', sumby(get('t')))":                    "write sum(list), or sum(list, 'field') for a field of each record",
		"set('a', meanby(get('t')))":                   "write mean(list, 'field')",
		"set('a', group_by(get('t')))":                 "write groupBy(list, 'field')",
		"set('a', sort_by(get('t')))":                  "write sortBy(list, 'field'), or sortBy(list, 'field', 'desc') for the highest first",
		"set('a', sorted(get('t')))":                   "write sort(list), or sort(list, 'desc')",
		"set('a', reversed(get('t')))":                 "write reverse(list)",
		"set('a', distinct(get('t')))":                 "write unique(list)",
		"set('a', uniqueby(get('t')))":                 "write uniqBy(list, 'field')",
		"set('a', frequencies(get('t')))":              "write countBy(list), or countBy(list, 'field')",
		"set('a', vlookup(get('t')))":                  "write joinTables(orders, customers, {customer_id: 'id'})",
		"set('a', pivot_table(get('t')))":              "write pivot(rows, 'product', 'month', 'amount')",
		"set('a', sumif(get('t')))":                    "write totals(rows, 'city', 'amount')",
		"set('a', renamekeys(get('t')))":               "write rename(record, {old_name: 'new_name'})",
		"set('a', finddupes(get('t')))":                "write duplicates(list), or duplicates(list, 'field')",
		"set('a', indexby(get('t')))":                  "write keyBy(list, 'field')",
		"set('a', column(get('t')))":                   "write pluck(list, 'field')",
		"set('a', slice(get('t')))":                    "write list[1:3] for the items 1 and 2, drop(list, 2) or first(list, 2)",
		"set('a', skip(get('t')))":                     "write drop(list, 2)",
		"set('a', takelast(get('t')))":                 "write last(list, 2)",
		"set('a', head(get('t')))":                     "write first(list, 2)",
		"set('a', push(get('t')))":                     "write append(list, value)",
		"set('a', unshift(get('t')))":                  "write prepend(list, value)",
		"set('a', array_merge(get('t')))":              "write concat(a, b)",
		"set('a', flat(get('t')))":                     "write flatten(lists)",
		"set('a', isempty(get('t')))":                  "write isBlank(value)",
		"set('a', size(get('t')))":                     "write len(list)",
		"set('a', has(get('t')))":                      "write includes(list, value), or list contains value",
		"set('a', position(get('t')))":                 "write indexOf(list, value)",
		"set('a', remove(get('t')))":                   "write without(list, value)",
		"set('a', array_diff(get('t')))":               "write difference(list, other)",
		"set('a', intersect(get('t')))":                "write intersection(list, other)",
		"set('a', setunion(get('t')))":                 "write union(list, other)",
		"set('a', partition(get('t')))":                "write filter(list, .paid) for the items that match, and filter(list, !.paid) for the others",
		"set('a', batch(get('t')))":                    "write chunk(list, 10)",
		"set('a', sliding(get('t')))":                  "write window(list, 2)",
		"set('a', times(get('t')))":                    "write range(5), range(2, 10) or range(0, 100, 25)",
		"set('a', zipobject(get('t')))":                "write fromPairs(zip(keys, values))",
		"set('a', unzip(get('t')))":                    "write transpose(rows)",
		"set('a', select(get('t')))":                   "write pick(record, 'name', 'email')",
		"set('a', exclude_keys(get('t')))":             "write omit(record, 'password')",
		"set('a', removeempty(get('t')))":              "write compact(list)",
		"set('a', at(get('t')))":                       "write nth(list, 0), or nth(list, -1) for the last item",
		"set('a', argmin(get('t')))":                   "write minBy(list, 'field') for the record, or min(list, 'field') for the value",
		"set('a', argmax(get('t')))":                   "write maxBy(list, 'field') for the record, or max(list, 'field') for the value",
		"set('a', top(get('t')))":                      "write first(sortBy(list, 'field', 'desc'), 3)",
		"set('a', bottom(get('t')))":                   "write first(sortBy(list, 'field'), 3)",
		"set('a', quantile(get('t')))":                 "write percentile(list, 90)",
		"set('a', std(get('t')))":                      "write stddev(list), or stddev(list, 'population')",
		"set('a', var(get('t')))":                      "write variance(list), or variance(list, 'population')",
		"set('a', prod(get('t')))":                     "write product(list)",
		"set('a', cumsum(get('t')))":                   "write runningTotal(list)",
		"set('a', describe(get('t')))":                 "write stats(list) for count, sum, min, max, mean, median and stddev",
		"set('a', mostcommon(get('t')))":               "write mode(list)",
		"set('a', sanitizeFilename(get('t')))":         "write fileName(text)",
		"set('a', deburr(get('t')))":                   "write stripAccents(text)",
		"set('a', camelize(get('t')))":                 "write camelCase(text)",
		"set('a', classify(get('t')))":                 "write pascalCase(text)",
		"set('a', underscore(get('t')))":               "write snakeCase(text)",
		"set('a', dasherize(get('t')))":                "write kebabCase(text)",
		"set('a', macroCase(get('t')))":                "write constantCase(text)",
		"set('a', unslug(get('t')))":                   "write sentenceCase(text) for 'First name', or titleCase(text) for 'First Name'",
		"set('a', tokenize(get('t')))":                 "write words(text)",
		"set('a', str_word_count(get('t')))":           "write wordCount(text)",
		"set('a', splitSentences(get('t')))":           "write sentences(text)",
		"set('a', splitlines(get('t')))":               "write lines(text)",
		"set('a', readTime(get('t')))":                 "write readingTime(text) for the minutes",
		"set('a', excerpt(get('t'), 5))":               "write truncateWords(text, 20) for 20 words, or truncate(text, 80) for 80 characters",
		"set('a', zfill(get('t'), 3))":                 "write padLeft(text, 8, '0')",
		"set('a', padEnd(get('t'), 3))":                "write padRight(text, 8)",
		"set('a', centre(get('t'), 3))":                "write center(text, 20)",
		"set('a', wordwrap(get('t'), 3))":              "write wrap(text, 72)",
		"set('a', indentText(get('t')))":               "write indent(text, 2), or indent(text, '> ')",
		"set('a', unindent(get('t')))":                 "write dedent(text)",
		"set('a', normalizeSpace(get('t')))":           "write squish(text)",
		"set('a', sanitizeText(get('t')))":             "write cleanText(text) to keep the lines, or squish(text) for one line",
		"set('a', substr_count(get('t'), 'a'))":        "write countOf(text, part)",
		"set('a', isNullOrWhiteSpace(get('t')))":       "write isBlank(value)",
		"set('a', isPresent(get('t')))":                "write !isBlank(value)",
		"set('a', strrev(get('t')))":                   "write join(reverse(split(text, '')), '')",
		"set('a', chars(get('t')))":                    "write split(text, '')",
		"set('a', getInitials(get('t')))":              "write initials(name)",
		"set('a', haversine(get('t'), get('u')))":      "write distance(from, to), or distance(from, to, 'mi') for miles",
		"set('a', latlng(get('t')))":                   "write parseCoordinates(text).lat and .lon",
		"set('a', isLatLng(get('t')))":                 "write isCoordinates(text)",
		"set('a', azimuth(get('t'), get('u')))":        "write bearing(from, to), and compass(degrees) for N, NE, E ...",
		"set('a', cardinal(get('t')))":                 "write compass(degrees)",
		"set('a', nearby(get('t'), get('u')))":         "write nearest(place, list), or nearest(place, list, {within: 5, count: 3})",
		"set('a', bestMatch(get('t'), get('u')))":      "write closest(text, list, 'field')",
		"set('a', proofread(get('t')))":                "a chat step with harness.output.correct",
		"set('a', actionItems(get('t')))":              "a chat step with harness.output.tasks",
		"set('a', summarize(get('t')))":                "a chat step with harness.output.summary",
		"set('a', boundingBox(get('t'), 5))":           "write bounds(place, radius)",
		"set('a', googleMaps(get('t')))":               "write mapLink(place), or mapLink(place, {service: 'google', from: start}) for a route",
		"set('a', geocode(get('t')))":                  "write an http_request step to a geocoding service: see https://kdeps.com/workflow/places#find-the-coordinates-of-an-address",
		"set('a', countryName(get('t')))":              "write country(text).name and .code, or country(text, 'fr').name for the name in French",
		"set('a', flag(get('t')))":                     "write country(text).flag",
		"set('a', currencyOf(get('t')))":               "write country(text).currency",
		"set('a', dialCode(get('t')))":                 "write country(text).callingCode",
		"set('a', timezoneOf(get('t')))":               "write country(text).timezone, or .timezones for all of them",
		"set('a', continent(get('t')))":                "write country(text).continent",
		"set('a', listCountries())":                    "write countries(), or countries('fr') for the names in French",
		"set('a', isZip(get('t')))":                    "write isPostcode(text, 'US')",
		"set('a', zipCode(get('t')))":                  "write parsePostcode(text, 'GB').postcode",
		"set('a', validateAddress(get('t')))":          "write checkAddress({street: ..., city: ..., postcode: ..., country: ...})",
		"set('a', postalAddress(get('t')))":            "write formatAddress(record), or formatAddress(record, {from: 'NL'}) for an envelope",
		"set('a', states(get('t')))":                   "write addressFields('US').fields, .required, .labels and .states",
		"set('a', arctan2(1, 2))":                      "write sin(), cos(), tan(), asin(), acos(), atan() and atan2(y, x), with the angle in radians",
		"set('a', deg2rad(get('t')))":                  "write radians(degrees)",
		"set('a', rad2deg(get('t')))":                  "write degrees(radians)",
		"set('a', ln(get('t')))":                       "write log(number)",
		"set('a', distance(get('t'), get('u'), 'li'))": `distance(): unknown unit "li"`,
		"set('a', mapLink(get('t'), 'bing'))":          `mapLink(): unknown service "bing"`,
		"set('a', isPostcode(get('t'), 'Narnia'))":     `isPostcode(): unknown country "Narnia"`,
		"set('a', isPhone(get('t'), 'Narnia'))":        `isPhone(): unknown country "Narnia"`,
		"set('a', convert(get('t'), 'mi', 'kg'))":      "convert(): mi is a unit of length and kg is a unit of weight",
		"set('a', formatMoney(get('t'), 'euro'))":      `formatMoney(): "EURO" is not a currency`,
		"set('a', startsWith(get('t'), 'https'))":      "startsWith stands between two values and is not a function",
		"set('a', hash(get('t'), 'sha3'))":             `hash(): unknown algorithm "sha3": the algorithms are sha256, sha1`,
		"set('a', hash(get('t'), 'md5', 'base32'))":    `hash(): unknown encoding "base32": write hex, base64 or base64url`,
		"set('a', hmac('k', get('t'), 'crc32'))":       `hmac(): unknown algorithm "crc32"`,
		"set('a', hmac('k', get('t'), 'hex', 'hex'))":  `hmac(): unknown algorithm "hex"`,
	} {
		errs := validator.AnalyzeWorkflow(&domain.Workflow{Resources: []*domain.Resource{{
			ActionID: "a", Before: []domain.ActionConfig{{Expr: expr}},
		}}}).Errors()
		require.Len(t, errs, 1, expr)
		assert.Contains(t, errs[0].Message, want, expr)
	}
}

func TestAnalyzeWorkflow_Patterns(t *testing.T) {
	t.Parallel()
	wf := &domain.Workflow{Resources: []*domain.Resource{{
		ActionID: "read",
		Before: []domain.ActionConfig{
			{Expr: `set('clean', replace(get('q'), '\s+', ' '))`},
			{Expr: `set('clean', replace(get('q'), '\s+', ' '))`},
			{Expr: `{{ set('no', match(get('q'), '#(\d+)')) }}`},
		},
		APIResponse: &domain.APIResponseConfig{Response: map[string]any{
			"parts": "{{ split(get('q'), '[0-9]+') }} and {{ matchAll(get('q'), '(?<=#)x') }}",
			"fine":  "{{ regexReplace(get('q'), '\\s+', ' ') }} {{ extract(get('q'), 'email') }}",
		}},
	}}}
	analysis := validator.AnalyzeWorkflow(wf)
	errs := analysis.Errors()
	require.Len(t, errs, 1)
	assert.Equal(t, "read", errs[0].ActionID)
	assert.Contains(t, errs[0].Message, "matchAll(): the pattern '(?<=#)x' is not valid")
	assert.Contains(t, errs[0].Message, "cannot look ahead or back")
	var warnings []string
	for _, issue := range analysis.Issues {
		if issue.Severity == "warning" {
			warnings = append(warnings, issue.Message)
		}
	}
	assert.Equal(t, []string{
		`replace() looks for the text '\s+' as it is written, not as a pattern. For a pattern, write regexReplace()`,
		`split() looks for the text '[0-9]+' as it is written, not as a pattern. For a pattern, write regexSplit()`,
	}, warnings)
}

func TestAnalyzeWorkflow_DigestFunctions(t *testing.T) {
	t.Parallel()
	wf := &domain.Workflow{Resources: []*domain.Resource{{
		ActionID: "sign",
		Before: []domain.ActionConfig{
			{Expr: `set('a', hash(get('q'), 'base64'))`},
			{Expr: `set('b', hmac(env('S'), get('q'), 'SHA-1', 'base64url'))`},
			{Expr: `set('c', hmac(env('S'), get('q'), get('algorithm')))`},
			{Expr: `set('d', hash(get('q')))`},
		},
		APIResponse: &domain.APIResponseConfig{Response: map[string]any{
			"id":     "nanoid()",
			"code":   "randomInt(1, 6)",
			"plain":  "uuid()",
			"closer": "uuidd()",
			"text":   "Thanks (really)",
		}},
	}}}
	analysis := validator.AnalyzeWorkflow(wf)
	assert.Empty(t, analysis.Errors())
	var warnings []string
	for _, issue := range analysis.Issues {
		if issue.Severity == "warning" {
			warnings = append(warnings, issue.Message)
		}
	}
	assert.ElementsMatch(t, []string{
		`the value "nanoid()" is sent as text, because kdeps has no function nanoid(); write "{{ uuid() }}"`,
		`the value "randomInt(1, 6)" is sent as text, because kdeps has no function randomInt(); ` +
			`write "{{ random(1, 6) }}"`,
		`the value "uuid()" has no {{ }}, so the caller gets this text. To send its result, write "{{ uuid() }}"`,
		`the value "uuidd()" is sent as text, because kdeps has no function uuidd(); did you mean uuid()?`,
	}, warnings)
}

func TestUnknownFunctionHint(t *testing.T) {
	assert.Contains(t, validator.UnknownFunctionHint("slugify"),
		"slugify(), which is not a function of kdeps; write slug(text)")
}

func TestFunctionHint(t *testing.T) {
	assert.Equal(t, "write formatNumber(number, digits)", validator.FunctionHint("toFixed"))
	assert.Contains(t, validator.FunctionHint("renderTemplate"), "write fill(text, record)")
	assert.Contains(t, validator.FunctionHint("readFile"), "write file(")
	assert.Equal(t, "did you mean slug()?", validator.FunctionHint("slugg"))
	assert.Empty(t, validator.FunctionHint("frobnicate"))
}

// A response value without {{ }} that is a broken call fails on each request.
func TestAnalyzeWorkflow_BrokenResponseCall(t *testing.T) {
	t.Parallel()
	for value, want := range map[string]string{
		"get('q)":            "A quote does not close",
		"get(\u2018q\u2019)": "type straight quotes, as in get('name')",
		"get('q')":           "",
		"It's a plain text":  "",
	} {
		wf := &domain.Workflow{Resources: []*domain.Resource{{
			ActionID:    "answer",
			APIResponse: &domain.APIResponseConfig{Response: map[string]any{"text": value}},
		}}}
		issues := validator.AnalyzeWorkflow(wf).Errors()
		if want == "" {
			assert.Empty(t, issues, value)
			continue
		}
		require.Len(t, issues, 1, value)
		assert.Contains(t, issues[0].Message, want)
	}
}
