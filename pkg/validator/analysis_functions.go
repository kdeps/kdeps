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

package validator

import (
	"fmt"
	"slices"
	"strings"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/parser/expression"
	"github.com/kdeps/kdeps/v3/pkg/suggest"
)

// detectUnknownFunctions reports an expression that calls a function kdeps
// does not have, such as text | shorten(200). The step fails on every run.
func detectUnknownFunctions(workflow *domain.Workflow) []AnalysisIssue {
	var issues []AnalysisIssue
	for _, r := range workflow.Resources {
		if r == nil {
			continue
		}
		var unknown []string
		for _, s := range append(resourceExpressionStrings(r), stepStrings(r)...) {
			unknown = append(unknown, expression.UnknownFunctions(s)...)
		}
		for _, s := range bareExpressions(r) {
			if !strings.Contains(s, "{{") {
				unknown = append(unknown, expression.UnknownCalls(s)...)
			}
		}
		slices.Sort(unknown)
		for _, name := range slices.Compact(unknown) {
			issues = append(issues, AnalysisIssue{
				ActionID: r.ActionID,
				Severity: severityError,
				Message:  unknownFunctionMessage(name),
			})
		}
	}
	return issues
}

// detectPatternMistakes reports a pattern in quotes that is not valid, a kind
// that extract() does not have, and replace() or split() with a pattern.
func detectPatternMistakes(workflow *domain.Workflow) []AnalysisIssue {
	var issues []AnalysisIssue
	for _, r := range workflow.Resources {
		expressions := resourceExpressions(r)
		var mistakes, doubts []string
		for _, e := range expressions {
			m, d := expression.PatternProblems(e)
			mistakes, doubts = append(mistakes, m...), append(doubts, d...)
		}
		add := func(severity string, messages []string) {
			slices.Sort(messages)
			for _, message := range slices.Compact(messages) {
				issues = append(issues, AnalysisIssue{ActionID: r.ActionID, Severity: severity, Message: message})
			}
		}
		add(severityError, mistakes)
		add(severityWarning, doubts)
	}
	return issues
}

// detectTakenNames reports let first = ...: the name of a function that is
// built in cannot be the name of a value, and the step fails on every run.
func detectTakenNames(workflow *domain.Workflow) []AnalysisIssue {
	var issues []AnalysisIssue
	for _, r := range workflow.Resources {
		var taken []string
		for _, e := range resourceExpressions(r) {
			taken = append(taken, expression.TakenNames(e)...)
		}
		slices.Sort(taken)
		for _, name := range slices.Compact(taken) {
			issues = append(issues, AnalysisIssue{
				ActionID: r.ActionID,
				Severity: severityError,
				Message: fmt.Sprintf("an expression has let %s = ..., and %s() is a function: "+
					"give the value another name, such as let my_%s = ...", name, name, name),
			})
		}
	}
	return issues
}

// resourceExpressions returns each expression of a step, without {{ }}.
func resourceExpressions(r *domain.Resource) []string {
	var expressions []string
	for _, s := range append(resourceExpressionStrings(r), stepStrings(r)...) {
		blocks, _ := expression.Blocks(s)
		expressions = append(expressions, blocks...)
	}
	for _, s := range bareExpressions(r) {
		if !strings.Contains(s, "{{") {
			expressions = append(expressions, s)
		}
	}
	return expressions
}

func unknownFunctionMessage(name string) string {
	hint := FunctionHint(name)
	if hint == "" {
		hint = "kdeps explain functions lists them, and so does https://kdeps.com/reference/expression-functions"
	}
	return fmt.Sprintf("an expression calls %s(), which is not a function of kdeps; %s", name, hint)
}

// FunctionHint says what to write in the place of name, which is not a
// function of kdeps: how kdeps writes a function that other languages have
// under this name, or the function with a name close to it. It is "" when
// kdeps has nothing like it.
func FunctionHint(name string) string {
	if use := otherLanguages(name); use != "" {
		return "write " + use
	}
	if c := suggest.Closest(name, expression.Functions()); c != "" {
		return fmt.Sprintf("did you mean %s()?", c)
	}
	return ""
}

// otherLanguages returns how kdeps writes a function that other languages have
// under this name, or "".
func otherLanguages(name string) string {
	switch strings.ToLower(name) {
	case "tofixed", "format", "printf", "sprintf", "numberformat", "tolocalestring":
		return "formatNumber(number, digits)"
	case "strftime", "dateformat", "datetostring", "formatdatetime", "todate":
		return "formatDate(date, 'YYYY-MM-DD')"
	case "parsecsv", "readcsv", "csvparse":
		return "fromCSV(text)"
	case "csv", "writecsv", "csvstringify":
		return "toCSV(rows)"
	case "table", "markdowntable", "htmltable":
		return "toTable(rows)"
	case "redact", "anonymize", "anonymise", "scrub", "maskpii", "removepii":
		return "mask(text)"
	case "jsonpath", "jq", "dig", "getpath":
		return "safe(value, 'orders[0].customer.name')"
	case "markdown", "md", "markdowntohtml", "md2html", "mdtohtml", "rendermarkdown", "marked", "markdownify":
		return "toHTML(markdown)"
	case "htmltomarkdown", "html2md", "html2markdown", "htmltomd", "html2text", "htmltotext", "striphtml",
		"striptags", "strip_tags", "turndown", "fromhtml":
		return "toMarkdown(html)"
	case "frontmatter", "parsemarkdown", "readmarkdown", "matter", "parsefrontmatter", "markdowntotext",
		"stripmarkdown", "frommd":
		return "fromMarkdown(text)"
	case "plot", "barchart", "linechart", "piechart", "graph", "svgchart", "drawchart", "tochart", "chartsvg",
		"sparkline", "histogram":
		return "chart({type: 'bar', labels: labels, values: values})"
	case "qrcode", "toqr", "makeqr", "generateqr", "qrsvg", "qrcodesvg", "createqr", "qrimage", "toqrcode":
		return "qr('https://example.com')"
	case "ean", "ean13", "ean8", "upc", "upca", "code128", "code39", "tobarcode", "makebarcode", "barcodesvg",
		"generatebarcode", "datamatrix":
		return "barcode('5901234123457', {type: 'ean13'})"
	case "today":
		return "formatDate(now())"
	default:
		if use := formatNames(name); use != "" {
			return use
		}
		if use := fillNames(name); use != "" {
			return use
		}
		return compareNames(name)
	}
}

// formatNames is otherLanguages for reading and writing data formats.
func formatNames(name string) string {
	switch strings.ToLower(name) {
	case "parsejson", "jsonparse", "json_decode", "jsondecode", "loads":
		return "fromJSON(text)"
	case "stringify", "jsonstringify", "json_encode", "jsonencode", "dumps":
		return "json(value)"
	case "xml", "parsexml", "xmlparse", "readxml", "xmltojson", "xml2json":
		return "fromXML(text)"
	case "yaml", "parseyaml", "yamlparse", "readyaml", "loadyaml", "fromyml":
		return "fromYAML(text)"
	case "toyml", "yamldump", "writeyaml":
		return "toYAML(value)"
	case "toml", "parsetoml", "readtoml":
		return "fromTOML(text)"
	case "jsonl", "ndjson", "fromndjson", "parsejsonl", "readjsonl", "jsonlines":
		return "fromJSONL(text)"
	case "tondjson", "writejsonl":
		return "toJSONL(rows)"
	default:
		return ""
	}
}

// fillNames is otherLanguages for reading a text and filling its places.
func fillNames(name string) string {
	switch strings.ToLower(name) {
	case "filltemplate", "fill_template", "filltext", "render", "rendertemplate", "render_template", "template",
		"mustache", "handlebars", "interpolate", "mailmerge", "substitutevars":
		return "fill(text, record), which fills the {{name}} places of a text"
	case "readfile", "read_file", "loadfile", "file_get_contents", "opentext", "readtext":
		return "file('templates/letter.md')"
	default:
		return ""
	}
}

// compareNames is otherLanguages for the functions that compare two values.
func compareNames(name string) string {
	switch strings.ToLower(name) {
	case "compare", "textdiff", "difftext", "unifieddiff", "difflib", "linediff", "worddiff", "strdiff",
		"redline", "diffwords", "difflines":
		return "diff(old, new)"
	case "deepdiff", "jsondiff", "objectdiff", "whatchanged", "changed", "delta", "comparerows", "tablediff",
		"diffrows", "datadiff":
		return "changes(old, new, {key: 'id'})"
	case "levenshtein", "editdistance", "fuzzy", "fuzzymatch", "ratio", "similar", "similartext",
		"stringsimilarity", "jaccard", "sequencematcher":
		return "similarity(a, b)"
	case "closestmatch", "closest_match", "bestmatch", "best_match", "fuzzyfind", "fuzzysearch", "fuzzylookup",
		"fuzzyjoin", "get_close_matches", "getclosematches", "mostsimilar", "most_similar", "findsimilar", "extractone":
		return "closest(text, list, 'field')"
	default:
		return patternNames(name)
	}
}

// patternNames is otherLanguages for the functions that get values out of a
// text with a pattern.
func patternNames(name string) string {
	switch strings.ToLower(name) {
	case "regex", "regexp", "regexmatch", "regexfind", "regexextract", "regex_match", "regex_search", "search",
		"re_search", "preg_match", "firstmatch", "capture", "regexpextract", "regex_extract":
		return "match(text, pattern)"
	case "findall", "regexfindall", "regex_findall", "re_findall", "preg_match_all", "scan", "extractall",
		"allmatches", "matches", "regexmatches", "captures", "grep":
		return "matchAll(text, pattern)"
	case "regex_replace", "regexpreplace", "replaceregex", "replacepattern", "re_sub", "gsub", "sub",
		"preg_replace", "replaceall", "regexsub", "resub":
		return "regexReplace(text, pattern, with)"
	case "regex_split", "regexpsplit", "splitregex", "re_split", "preg_split", "splitpattern":
		return "regexSplit(text, pattern)"
	case "emails", "extractemails", "findemails", "getemails", "parseemails":
		return "extract(text, 'email')"
	case "urls", "links", "extracturls", "extractlinks", "findurls", "findlinks", "geturls":
		return "extract(text, 'link')"
	case "phones", "phonenumbers", "extractphones", "findphones":
		return "extract(text, 'phone')"
	case "numbers", "extractnumbers", "findnumbers", "parsenumbers", "digits":
		return "extract(text, 'number')"
	case "amounts", "prices", "extractamounts", "parsemoney", "parseprice":
		return "extract(text, 'amount')"
	case "dates", "extractdates", "finddates", "parsedates":
		return "extract(text, 'date')"
	case "hashtags", "mentions":
		return "extract(text, 'hashtag')"
	default:
		return digestNames(name)
	}
}

// digestNames is otherLanguages for the functions that make a hash, a
// signature, an id or a random value.
func digestNames(name string) string {
	switch strings.ToLower(name) {
	case "md5", "md5sum", "md5hash", "md5hex":
		return "hash(text, 'md5')"
	case "sha1", "sha1sum", "sha1hash":
		return "hash(text, 'sha1')"
	case "sha512", "sha512sum":
		return "hash(text, 'sha512')"
	case "sha256", "sha256sum", "sha256hash", "sha", "checksum", "digest", "hexdigest", "hashlib", "createhash",
		"hashtext", "fingerprint", "hashcode":
		return "hash(text)"
	case "hmacsha1", "hmac_sha1":
		return "hmac(key, data, 'sha1')"
	case "hmacsha512", "hmac_sha512":
		return "hmac(key, data, 'sha512')"
	case "hmacsha256base64", "hmacbase64":
		return "hmac(key, data, 'sha256', 'base64')"
	case "hmac_sha256", "createhmac", "hash_hmac", "hmachex", "hmacdigest", "sign", "signature", "signpayload":
		return "hmac(key, data)"
	case "securecompare", "timingsafeequal", "compare_digest", "comparedigest", "constanttimecompare",
		"constanttimeequal", "hash_equals", "hashequals", "safeequal", "safecompare", "secure_compare":
		return "secureEqual(a, b)"
	case "verify", "verifysignature", "checksignature", "validsignature", "verifyhmac":
		return "secureEqual(signature, hmac(key, data))"
	case "uuid4", "uuidv4", "uuid_v4", "guid", "newguid", "newid", "nanoid", "generateid", "genid", "randomuuid",
		"ulid", "cuid", "uniqueid", "uniqid", "newuuid", "generateuuid":
		return "uuid()"
	case "uuid7", "uuidv7", "uuid_v7":
		return "uuid(7)"
	case "randint", "randomint", "rand", "randrange", "randomnumber", "randomrange", "randominteger", "dice",
		"rolldice", "randbetween":
		return "random(1, 6)"
	case "choice", "randomchoice", "pickone", "randomitem", "randomelement", "choose", "oneof",
		"pickrandom", "randompick":
		return "sample(list)"
	case "choices", "randomsample", "picksome", "samplesize":
		return "sample(list, 3)"
	case "shuffled", "randomize", "randomorder":
		return "shuffle(list)"
	case "randomstring", "randstring", "randomcode", "token_hex", "tokenhex", "randomtoken", "randomid",
		"token_urlsafe", "randomstr", "randompassword", "password", "randombytes", "randomhex":
		return "randomText(8)"
	case "otp", "pin", "randomdigits", "randompin", "verificationcode":
		return "randomText(6, 'digits')"
	default:
		return encodingNames(name)
	}
}

// encodingNames is otherLanguages for the functions that write a text in
// another form, and the ones for tokens.
func encodingNames(name string) string {
	switch strings.ToLower(name) {
	case "unix", "unixtime", "timestamp", "epoch", "time_now", "unixtimestamp", "currenttime":
		return "now().Unix()"
	case "url_decode", "unquote", "decodeuricomponent", "decodeuri", "urlunescape", "unescape", "queryunescape",
		"unquote_plus", "rawurldecode":
		return "urldecode(text)"
	case "url_encode", "quote", "encodeuricomponent", "encodeuri", "urlescape", "queryescape", "quote_plus",
		"rawurlencode", "urlquote":
		return "urlencode(text)"
	case "b64encode", "btoa", "base64encode", "base64_encode", "base64", "b64", "encodebase64":
		return "toBase64(text)"
	case "b64decode", "atob", "base64decode", "base64_decode", "decodebase64", "unbase64":
		return "fromBase64(text)"
	case "base64url", "base64urlencode", "urlsafe_b64encode", "tobase64uri", "b64url", "base64url_encode":
		return "toBase64Url(text)"
	case "base64urldecode", "urlsafe_b64decode", "frombase64uri", "base64url_decode":
		return "fromBase64Url(text)"
	case "hex", "hexlify", "bin2hex", "hexencode", "tohexstring", "hexstring":
		return "toHex(text)"
	case "unhexlify", "hex2bin", "hexdecode", "unhex":
		return "fromHex(text)"
	case "jwtsign", "jwt_encode", "jwtencode", "signjwt", "createjwt", "signtoken", "createtoken", "jwt_sign",
		"encodejwt", "makejwt", "jwttoken", "generatejwt", "generatetoken":
		return "jwt({sub: 'ann'}, secret('JWT_SECRET'), {expires: '1h'})"
	case "jwt_verify", "verifyjwt", "jwtvalidate", "verifytoken", "checkjwt", "validatejwt", "validatetoken",
		"jwtcheck", "jwtvalid", "checktoken":
		return "jwtVerify(token, secret('JWT_SECRET')).valid"
	case "jwt_decode", "decodejwt", "parsejwt", "jwtparse", "jwtclaims", "jwtpayload", "decodetoken", "parsetoken":
		return "jwtVerify(token, secret('JWT_SECRET')).claims, or jwtDecode(token).claims without a check"
	default:
		return addressNames(name)
	}
}

// addressNames is otherLanguages for the functions that work with a web
// address.
func addressNames(name string) string {
	switch strings.ToLower(name) {
	case "parseurl", "parse_url", "urlparse", "urlsplit", "url", "newurl", "parseuri", "uri", "urlparts",
		"spliturl", "url_parse":
		return "urlParse(address).host"
	case "hostname", "gethost", "gethostname", "host", "urlhost", "hostof":
		return "urlParse(address).host"
	case "domain", "getdomain", "domainof", "rootdomain", "basedomain", "tld", "tldextract", "registereddomain":
		return "urlParse(address).domain"
	case "urljoin", "url_join", "joinurl", "resolveurl", "urlresolve", "absoluteurl", "absurl", "abs_url",
		"toabsolute", "makeabsolute", "resolve", "urlfor":
		return "urlJoin(page, link)"
	case "buildurl", "build_url", "makeurl", "createurl", "formaturl", "urlunparse", "addquery", "withquery",
		"addparams", "setquery", "addqueryparams", "appendquery", "urlwithparams", "url_for":
		return "urlBuild('https://example.com/search', {query: {q: 'red shoes'}})"
	case "querystring", "http_build_query", "buildquery", "toquery", "toquerystring", "encodequery",
		"urlencodeparams", "encodeparams", "qs", "urlsearchparams", "tourlparams", "build_query":
		return "queryString({q: 'red shoes', page: 2})"
	case "parse_qs", "parseqs", "parse_str", "queryparse", "parsequerystring", "fromquery", "queryparams",
		"getqueryparams", "parse_qsl", "fromquerystring", "getparams", "urlparams":
		return "parseQuery(text)"
	case "normalizeurl", "normalize_url", "canonicalurl", "canonicalize", "cleanurl", "striptracking",
		"removeutm", "stripquery", "urlnormalize", "normalizelink", "canonical":
		return "urlClean(address)"
	case "isvalidurl", "validurl", "is_url", "validateurl", "islink", "ishttpurl", "isuri", "isweburl",
		"checkurl", "urlvalid":
		return "isUrl(text)"
	case "pathescape", "encodepath", "escapepath", "urlpathencode", "encodeuripath":
		return "urlencode(text, 'path')"
	default:
		return amountNames(name)
	}
}

// amountNames is otherLanguages for the functions that write an amount for a
// person to read: money, a percentage, a size, a length of time.
func amountNames(name string) string {
	switch strings.ToLower(name) {
	case "money", "currency", "formatcurrency", "tocurrency", "currencyformat", "format_currency", "asmoney",
		"tomoney", "formatprice", "number_to_currency", "dollars", "euros", "price", "format_money":
		return "formatMoney(amount, 'EUR')"
	case "percent", "percentage", "topercent", "formatpercentage", "aspercent", "pct", "format_percent",
		"number_to_percentage", "topercentage":
		return "formatPercent(0.256)"
	case "filesize", "bytes", "humanbytes", "formatsize", "humansize", "prettybytes", "humanfilesize",
		"humanize", "naturalsize", "formatfilesize", "bytestosize", "number_to_human_size", "sizeformat",
		"filesizeformat", "format_bytes", "humanreadablesize":
		return "formatBytes(size)"
	case "parsesize", "tobytes", "parsefilesize", "sizetobytes", "parse_bytes", "parse_size":
		return "parseBytes('1.5 MB')"
	case "ago", "fromnow", "relativetime", "timesince", "naturaltime", "humanizetime", "time_ago",
		"time_ago_in_words", "formatdistance", "formatdistancetonow", "relative", "timeuntil", "since",
		"reltime", "relativedate", "formatrelative", "tonow":
		return "timeAgo(date)"
	case "humanizeduration", "prettyduration", "durationtext", "prettyms", "formatseconds", "secondstotime",
		"humanduration", "formatelapsed", "elapsed", "format_duration", "durationformat", "formattime",
		"prettytime", "secondstohms", "tohhmmss", "hhmmss":
		return "formatDuration(duration('90m')), or formatDuration(seconds, 'clock') for 1:30:00"
	case "datediff", "date_diff", "daysbetween", "diffdays", "daysuntil", "dayssince", "timediff",
		"diffindays", "differenceindays", "datedif", "monthsbetween", "hoursbetween", "days_between",
		"daydiff", "datedelta", "timedelta", "differenceinhours", "differenceinmonths":
		return "dateDiff(from, to) for the days, or dateDiff(from, to, 'hours')"
	case "unitconvert", "convertunit", "convertunits", "tounit", "units", "unit", "convert_unit", "milestokm",
		"kmtomiles", "kgtolb", "lbtokg", "convertto":
		return "convert(5, 'mi', 'km')"
	case "celsius", "fahrenheit", "tocelsius", "tofahrenheit", "ctof", "ftoc", "celsiustofahrenheit",
		"fahrenheittocelsius":
		return "convert(20, 'c', 'f')"
	case "pluralize", "pluralise", "ngettext", "inflect", "pluralform", "count_noun", "pluralword":
		return "plural(count, 'file')"
	case "ordinalize", "toordinal", "ordinalsuffix", "withordinal", "ordinal_suffix":
		return "ordinal(3)"
	default:
		return mathNames(name)
	}
}

// mathNames is otherLanguages for the functions that read a number or
// calculate with one.
func mathNames(name string) string {
	switch strings.ToLower(name) {
	case "parseint", "atoi", "toint", "to_i", "integer", "tointeger", "trunc", "intval":
		return "int(value)"
	case "parsefloat", "atof", "tofloat", "to_f", "number", "tonumber", "num", "numeric", "decimal", "floatval",
		"todecimal", "to_number":
		return "float(text), or parseNumber(text) for a number as people write it, such as '1,234.50'"
	case "parselocalenumber", "unformat", "parsecurrency", "parsedecimal", "parse_number", "readnumber",
		"cleannumber", "numberfromtext":
		return "parseNumber(text)"
	case "pow", "power", "exponent":
		return "base ** exponent, as in 2 ** 10"
	case "avg", "average", "avrg", "arithmeticmean":
		return "mean(list)"
	case "abbreviate", "shortnumber", "humannumber", "humanizenumber", "abbreviatenumber", "nformatter",
		"intword", "numerize", "kformat", "formatcompact", "number_to_human", "compactnumber",
		"shortennumber":
		return "formatNumber(number, 'compact')"
	case "minmax", "limit", "bound", "constrain", "clip", "between":
		return "clamp(value, 0, 100)"
	case "div", "intdiv", "floordiv", "divmod", "quotient", "floordivide":
		return "int(a / b)"
	case "mod", "modulo", "remainder", "fmod":
		return "a % b"
	case "squareroot", "math_sqrt", "root":
		return "sqrt(number)"
	default:
		return contactNames(name)
	}
}

// contactNames is otherLanguages for the functions that check and tidy an
// email address, a phone number, an IBAN, a card number and a name.
func contactNames(name string) string {
	switch strings.ToLower(name) {
	case "validemail", "isvalidemail", "validateemail", "is_email", "checkemail", "emailvalid", "isemailaddress",
		"validate_email", "email_valid", "isemailvalid":
		return "isEmail(text)"
	case "email", "emailparse", "parseaddress", "parseaddr", "normalizeemail", "normalize_email", "cleanemail",
		"emailaddress", "emailparts", "tidyemail", "canonicalemail":
		return "parseEmail(text).address"
	case "emaildomain", "domainofemail", "maildomain", "getemaildomain":
		return "parseEmail(text).domain"
	case "validphone", "isvalidphone", "validatephone", "is_phone", "checkphone", "isphonenumber", "isvalidnumber",
		"ismobilephone", "ismobile", "isvalidphonenumber", "is_valid_number", "validphonenumber":
		return "isPhone(text, 'US'), or isPhone(text) for a number with a country code"
	case "phone", "phoneparse", "parsephonenumber", "phonenumber", "formatphone", "formatphonenumber",
		"normalizephone", "normalizephonenumber", "e164", "toe164", "format_number", "cleanphone", "tidyphone",
		"phonenumbers", "libphonenumber", "phoneformat", "parse_phone", "format_phone":
		return "parsePhone(text, 'US').number for +14155552671, or .international or .national"
	case "iban", "ibanparse", "formatiban", "normalizeiban", "cleaniban", "ibantools", "iban_parse":
		return "parseIban(text).iban"
	case "validiban", "isvalidiban", "validateiban", "is_iban", "checkiban", "ibancheck", "ibanvalid":
		return "isIban(text)"
	case "luhn", "luhncheck", "isluhn", "iscreditcard", "validcard", "isvalidcard", "validatecard",
		"iscardnumber", "is_credit_card", "validatecreditcard", "creditcardvalid", "checkluhn", "luhnvalid":
		return "isCard(text)"
	case "card", "cardparse", "creditcard", "cardtype", "cardbrand", "getcardtype", "creditcardtype",
		"detectcardtype", "cardnumber", "maskcard":
		return "parseCard(text).brand, or .masked for **** **** **** 4242"
	case "title", "totitle", "totitlecase", "titleize", "titlecase", "propercase", "proper", "namecase",
		"startcase", "capitalizewords", "ucwords", "capwords", "capitalizeall", "humanname":
		return "titleCase(text)"
	case "ucfirst", "upperfirst", "capitalise", "capfirst", "upcasefirst", "firstupper", "capitalizefirst":
		return "capitalize(text)"
	case "acronym", "getinitials", "nameinitials", "abbreviation", "abbr", "monogram":
		return "initials(name)"
	default:
		return placeNames(name)
	}
}

// placeNames is otherLanguages for the functions for coordinates, distances,
// map links, countries, postal codes and postal addresses.
func placeNames(name string) string {
	switch strings.ToLower(name) {
	case "haversine", "geodistance", "geo_distance", "distancebetween", "getdistance", "greatcircle",
		"greatcircledistance", "calcdistance", "calculatedistance", "st_distance", "distanceto", "distancekm",
		"geodesic", "vincenty", "distancefrom", "distanceinkm", "distancemiles":
		return "distance(from, to), or distance(from, to, 'mi') for miles"
	case "parselatlng", "parselatlon", "latlng", "latlon", "coordinates", "parsecoords", "parsecoordinate",
		"coords", "parselocation", "todecimaldegrees", "dmstodecimal", "dms", "parsedms", "geopoint", "point",
		"parsegeo", "latitude", "longitude", "coordinate", "parsepoint":
		return "parseCoordinates(text).lat and .lon"
	case "iscoordinate", "validcoordinates", "isvalidcoordinates", "islatlng", "islatlong", "validatecoordinates",
		"islatlon", "is_coordinates":
		return "isCoordinates(text)"
	case "heading", "direction", "initialbearing", "azimuth", "getbearing", "rhumbbearing":
		return "bearing(from, to), and compass(degrees) for N, NE, E ..."
	case "cardinal", "compassdirection", "cardinaldirection", "tocompass", "degreestocompass", "winddirection":
		return "compass(degrees)"
	case "nearby", "findnearest", "near", "sortbydistance", "orderbydistance", "withinradius",
		"geonear", "inradius", "geowithin", "geofilter", "findnearby", "nearestto", "closestto":
		return "nearest(place, list), or nearest(place, list, {within: 5, count: 3})"
	case "boundingbox", "bbox", "getbounds", "geobox", "boundsofdistance", "getboundsofdistance", "envelope":
		return "bounds(place, radius)"
	case "maplink", "mapurl", "googlemaps", "googlemapslink", "gmaps", "openstreetmap", "osmlink", "maps",
		"maplinkfor", "directions", "directionslink", "routelink", "map", "staticmap", "geouri":
		return "mapLink(place), or mapLink(place, {service: 'google', from: start}) for a route"
	case "geocode", "geocoder", "reversegeocode", "reverse_geocode", "geolocate", "lookupaddress",
		"addresstocoordinates", "geocodeaddress", "nominatim", "forwardgeocode", "latlngfromaddress":
		return "an http_request step to a geocoding service: see https://kdeps.com/workflow/places#find-the-coordinates-of-an-address"
	default:
		return countryNames(name)
	}
}

// countryNames is otherLanguages for the functions for countries, postal
// codes and postal addresses, and for trigonometry.
func countryNames(name string) string {
	switch strings.ToLower(name) {
	case "countryname", "getcountry", "countrybycode", "countryinfo", "getcountryname", "countrycode",
		"getcountrycode", "isocountry", "iso3166", "countryfromcode", "lookupcountry", "pycountry", "tocountrycode",
		"alpha2", "alpha3", "countryiso", "countrycodeof":
		return "country(text).name and .code, or country(text, 'fr').name for the name in French"
	case "flag", "countryflag", "flagemoji", "getflag", "emojiflag", "flagof":
		return "country(text).flag"
	case "currencyof", "countrycurrency", "getcurrency", "currencyforcountry", "currencycode":
		return "country(text).currency"
	case "callingcode", "dialcode", "countrycallingcode", "dialingcode", "phoneprefix", "phonecode":
		return "country(text).callingCode"
	case "timezoneof", "countrytimezone", "timezonesof", "countrytimezones", "timezonesforcountry", "tzof",
		"gettimezones", "country_timezones":
		return "country(text).timezone, or .timezones for all of them"
	case "continent", "continentof", "getcontinent", "region":
		return "country(text).continent"
	case "countrylist", "listcountries", "allcountries", "getcountries", "countryoptions", "countrynames":
		return "countries(), or countries('fr') for the names in French"
	case "validpostcode", "isvalidpostcode", "validatepostcode", "iszip", "iszipcode", "isvalidzip", "validzip",
		"validatezip", "ispostalcode", "validatepostalcode", "isvalidpostalcode", "validpostalcode", "checkpostcode",
		"checkzip", "validatezipcode", "is_postcode":
		return "isPostcode(text, 'US')"
	case "postcode", "zipcode", "postalcode", "formatpostcode", "normalizepostcode", "parsezip",
		"formatzip", "normalizezip", "parsepostalcode", "formatpostalcode", "tidypostcode", "cleanpostcode":
		return "parsePostcode(text, 'GB').postcode"
	case "validateaddress", "validaddress", "isvalidaddress", "isaddress", "verifyaddress", "addressvalid",
		"normalizeaddress", "parseaddress", "cleanaddress", "tidyaddress", "address", "standardizeaddress":
		return "checkAddress({street: ..., city: ..., postcode: ..., country: ...})"
	case "addressformat", "postaladdress", "formatpostaladdress", "addresslabel", "mailinglabel", "addresslines",
		"format_address", "addresstext", "addresstostring", "envelope_address", "postallabel":
		return "formatAddress(record), or formatAddress(record, {from: 'NL'}) for an envelope"
	case "addressform", "addressformat_fields", "getaddressfields", "addressschema", "states", "statesof",
		"provinces", "subdivisions", "liststates", "getstates", "usstates", "regionsof":
		return "addressFields('US').fields, .required, .labels and .states"
	case "sine", "cosine", "tangent", "arcsin", "arccos", "arctan", "arctan2":
		return "sin(), cos(), tan(), asin(), acos(), atan() and atan2(y, x), with the angle in radians"
	case "torad", "toradians", "deg2rad", "degtorad", "rad":
		return "radians(degrees)"
	case "todeg", "todegrees", "rad2deg", "radtodeg", "deg":
		return "degrees(radians)"
	case "ln", "naturallog", "loge":
		return "log(number)"
	case "math_pi", "pi_":
		return "pi()"
	default:
		return shapeNames(name)
	}
}

// shapeNames is otherLanguages for the functions that give a text another
// form: slugs, file names, name styles, padding, wrapping, and the words,
// sentences and lines of a text.
func shapeNames(name string) string {
	switch strings.ToLower(name) {
	case "slugify", "toslug", "urlize", "parameterize", "urlslug", "permalink", "slugger", "seoname", "urlname",
		"makeslug", "str_slug", "sluggify":
		return "slug(text)"
	case "sanitizefilename", "safefilename", "sanitize_filename", "cleanfilename", "validfilename", "tofilename",
		"securefilename", "secure_filename", "filenamify", "safename", "sanitizefile", "safe_filename":
		return "fileName(text)"
	case "removeaccents", "unaccent", "deburr", "removediacritics", "stripdiacritics", "transliterate",
		"unidecode", "toascii", "ascii", "asciifold", "asciifolding", "normalizeaccents", "latinize",
		"remove_accents", "strip_accents", "foldaccents":
		return "stripAccents(text)"
	case "camelize", "tocamelcase", "lowercamelcase", "camel", "camel_case", "lowerfirstcamel":
		return "camelCase(text)"
	case "uppercamelcase", "topascalcase", "classify", "studlycase", "studly", "pascal", "pascal_case",
		"capitalcase", "uppercamel":
		return "pascalCase(text)"
	case "underscore", "tosnakecase", "snake_case", "snake", "underscored", "snakeize", "decamelize":
		return "snakeCase(text)"
	case "dasherize", "hyphenate", "paramcase", "tokebabcase", "kebab", "kebab_case", "dashcase", "spinalcase",
		"lispcase", "dashed", "hyphencase":
		return "kebabCase(text)"
	case "screamingsnakecase", "uppersnakecase", "macrocase", "toconstantcase", "upper_snake_case",
		"screaming_snake_case", "constcase", "envcase", "screamingsnake":
		return "constantCase(text)"
	case "tosentencecase", "labelize", "tolabel", "unslug", "deslugify", "unslugify", "humanizename",
		"sentence_case", "tolabeltext", "fieldlabel":
		return "sentenceCase(text) for 'First name', or titleCase(text) for 'First Name'"
	case "splitwords", "tokenize", "wordlist", "towords", "word_tokenize", "getwords", "splitintowords":
		return "words(text)"
	case "countwords", "wordscount", "numwords", "word_count", "str_word_count", "wc", "wordcounter",
		"numberofwords", "wordlength":
		return "wordCount(text)"
	case "splitsentences", "sentencesplit", "sent_tokenize", "tosentences", "sentencetokenize", "getsentences",
		"splitintosentences":
		return "sentences(text)"
	case "splitlines", "tolines", "linesof", "getlines", "readlines", "str_lines", "eachline", "splitnewlines":
		return "lines(text)"
	default:
		return layoutNames(name)
	}
}

// layoutNames is otherLanguages for the functions that count, cut, pad, wrap
// and tidy a text.
func layoutNames(name string) string {
	switch strings.ToLower(name) {
	case "readtime", "readingminutes", "timetoread", "minutestoread", "estimatereadingtime", "reading_time",
		"readduration":
		return "readingTime(text) for the minutes, or readingTime(text, 250) for 250 words a minute"
	case "excerpt", "limitwords", "firstwords", "wordlimit", "trimwords", "wp_trim_words", "truncate_words",
		"wordtruncate", "ellipsis", "ellipsize", "summaryof", "teaser":
		return "truncateWords(text, 20) for 20 words, or truncate(text, 80) for 80 characters"
	case "padstart", "lpad", "leftpad", "pad", "zfill", "zeropad", "padzero", "rjust", "str_pad", "leadingzeros",
		"pad_left", "padzeros", "zeropadded", "left_pad":
		return "padLeft(text, 8, '0')"
	case "padend", "rpad", "rightpad", "ljust", "pad_right", "right_pad":
		return "padRight(text, 8)"
	case "centre", "padboth", "centertext", "aligncenter", "centered", "pad_both":
		return "center(text, 20)"
	case "wordwrap", "textwrap", "wraptext", "word_wrap", "fold", "linewrap", "hardwrap", "wraplines", "wrapwords":
		return "wrap(text, 72)"
	case "indenttext", "addindent", "prefixlines", "indentlines", "indentby", "indent_text":
		return "indent(text, 2), or indent(text, '> ') for a text before each line"
	case "unindent", "outdent", "stripindent", "trimindent", "removeindent", "strip_heredoc", "undent",
		"stripmargin", "trimmargin":
		return "dedent(text)"
	case "collapsewhitespace", "normalizewhitespace", "normalizespace", "normalizespaces", "removeextraspaces",
		"collapsespaces", "singlespace", "compactspaces", "cleanwhitespace", "condense", "trimall",
		"normalize_space", "collapse_whitespace", "squeeze", "onespace":
		return "squish(text)"
	case "sanitizetext", "tidytext", "cleanup", "removecontrolchars", "stripcontrol", "removeinvisible",
		"normalizetext", "normalizenewlines", "normalizelineendings", "removezerowidth", "clean", "tidy",
		"clean_text", "cleanstring", "stripcontrolchars":
		return "cleanText(text) to keep the lines, or squish(text) for one line"
	case "occurrences", "countoccurrences", "substr_count", "substrcount", "countsubstring", "countmatches",
		"countchar", "numoccurrences", "timesin", "count_of", "countstr":
		return "countOf(text, part)"
	case "blank", "isnullorwhitespace", "isnullorempty", "iswhitespace", "is_blank", "isblankorempty",
		"isemptyorwhitespace", "nullorblank":
		return "isBlank(value)"
	case "present", "ispresent", "isnotblank", "notblank", "hasvalue", "hastext", "isnotempty":
		return "!isBlank(value)"
	case "strrev", "reversestring", "reversetext", "reversestr", "stringreverse":
		return "join(reverse(split(text, '')), '')"
	case "chars", "characters", "tochars", "chararray", "tochararray", "str_split", "letters":
		return "split(text, '')"
	default:
		return listNames(name)
	}
}

// listNames is otherLanguages for the functions that sort, group, count and
// change a list.
func listNames(name string) string {
	switch strings.ToLower(name) {
	case "sumby", "sum_by", "sumof", "arraysum", "array_sum", "total", "sumall", "addall", "sumfield":
		return "sum(list), or sum(list, 'field') for a field of each record"
	case "meanby", "averageby", "avgby", "mean_by", "avg_by":
		return "mean(list, 'field')"
	case "group_by", "group", "groupedby", "groupon", "array_group_by", "bucket":
		return "groupBy(list, 'field')"
	case "sort_by", "orderby", "order_by", "sortbyfield", "sortdesc", "rsort", "arsort", "usort", "sortbydesc",
		"orderbydesc", "sortwith":
		return "sortBy(list, 'field'), or sortBy(list, 'field', 'desc') for the highest first"
	case "sorted", "array_sort", "asort", "sortasc", "natsort", "order":
		return "sort(list), or sort(list, 'desc')"
	case "reversed", "array_reverse", "reverselist":
		return "reverse(list)"
	case "distinct", "dedupe", "dedup", "deduplicate", "removeduplicates", "array_unique", "toset", "set",
		"uniq_", "uniquevalues", "nub", "dropduplicates", "drop_duplicates":
		return "unique(list)"
	case "uniqueby", "distinctby", "unique_by", "dedupeby", "uniq_by", "distinct_by", "dedupby":
		return "uniqBy(list, 'field')"
	case "frequencies", "tally", "valuecounts", "value_counts", "counter", "countvalues", "array_count_values",
		"count_by", "frequency", "freq", "occurrencesof", "countgroups":
		return "countBy(list), or countBy(list, 'field')"
	case "indexby", "index_by", "key_by", "tomap", "todict", "associateby", "lookupby", "byid", "mapby",
		"tolookup":
		return "keyBy(list, 'field')"
	case "column", "array_column", "getfield", "extractfield", "fieldvalues", "mapfield", "pluckfield",
		"collectfield", "valuesof", "property":
		return "pluck(list, 'field')"
	default:
		return listPartNames(name)
	}
}

// listPartNames is otherLanguages for the functions that take or add parts
// of a list.
func listPartNames(name string) string {
	switch strings.ToLower(name) {
	case "slice", "subarray", "sublist", "array_slice", "substrlist", "listslice":
		return "list[1:3] for the items 1 and 2, drop(list, 2) or first(list, 2)"
	case "skip", "offset", "tail", "rest", "dropfirst", "skipfirst", "withoutfirst", "removefirst", "shift":
		return "drop(list, 2)"
	case "takelast", "lastn", "takeright", "last_n", "tailn":
		return "last(list, 2)"
	case "head", "firstn", "takefirst", "first_n", "limit_", "headn", "toplist":
		return "first(list, 2)"
	case "push", "add", "array_push", "appendto", "conj", "pushback", "addtolist", "additem", "push_back",
		"listappend":
		return "append(list, value)"
	case "unshift", "array_unshift", "pushfront", "cons", "addfirst", "push_front", "insertfirst":
		return "prepend(list, value)"
	case "array_merge", "extend", "addall_", "concatenate", "merge_lists", "joinlists", "combinelists",
		"listconcat":
		return "concat(a, b)"
	case "flat", "flatmap", "array_flatten", "flattendeep", "flatten_deep", "collapse":
		return "flatten(lists)"
	default:
		return tableNames(name)
	}
}

// tableNames is otherLanguages for the functions for two tables, groups of
// rows and the names of columns.
func tableNames(name string) string {
	switch strings.ToLower(name) {
	case "leftjoin", "innerjoin", "outerjoin", "fulljoin", "rightjoin", "left_join", "inner_join", "lookup",
		"vlookup", "xlookup", "hlookup", "joinby", "jointable", "join_tables", "mergeby", "mergetables", "joinrows",
		"joinon", "merge_by", "antijoin", "semijoin":
		return "joinTables(orders, customers, {customer_id: 'id'})"
	case "pivottable", "pivot_table", "crosstab", "pivotby", "pivot_wider", "unstack":
		return "pivot(rows, 'product', 'month', 'amount')"
	case "confusionmatrix", "confusion_matrix", "accuracy_score", "accuracyscore", "classificationreport",
		"classification_report", "comparelabels", "checklabels", "f1score", "precision", "recall":
		return "accuracy(rows, 'label', 'choice')"
	case "groupsum", "groupbysum", "subtotal", "subtotals", "sumgroups", "group_sum", "summarizeby", "sumif", "sumifs",
		"rollup", "totalby", "totalsby":
		return "totals(rows, 'city', 'amount')"
	case "renamekeys", "rename_keys", "renamecolumns", "rename_columns", "renamekey", "renamefield", "renamefields",
		"mapkeys", "remapkeys", "renamecolumn":
		return "rename(record, {old_name: 'new_name'})"
	case "duplicated", "findduplicates", "find_duplicates", "getduplicates", "duplicatesby", "repeated", "doubles",
		"dupes", "finddupes":
		return "duplicates(list), or duplicates(list, 'field')"
	case "spellcheck", "spell_check", "checkspelling", "correct", "correctspelling", "autocorrect", "fixspelling",
		"fixgrammar", "checkgrammar", "grammarcheck", "proofread", "proofreadtext":
		return "a chat step with harness.output.correct"
	case "actionitems", "action_items", "extracttasks", "findtasks", "gettasks", "todos", "todolist", "minutes",
		"meetingminutes", "meetingnotes", "decisions":
		return "a chat step with harness.output.tasks"
	case "summarize", "summarise", "summary", "summarizetext", "summarisetext", "tldr", "keypoints", "key_points",
		"mainpoints", "highlights":
		return "a chat step with harness.output.summary"
	case "translate", "translatetext", "totranslate", "translation", "t", "i18n":
		return "a chat step with harness.output.translate"
	case "comparetranslations", "translationcheck", "missingtranslations", "untranslated", "checktranslations",
		"checklocale", "comparelocales":
		return "checkTranslation(file('en.json'), file('nl.json'))"
	case "checklength", "checkwords", "checkrules", "validatetext", "texterrors", "checkcopy", "lint":
		return "checkText(text, {max: '160 characters', avoid: ['best']})"
	case "fromsrt", "fromvtt", "parsesrt", "parsevtt", "parsesubtitles", "fromsubtitles", "parsetranscript":
		return "transcript(text)"
	case "tosrt", "tovtt", "tosubtitles", "srt", "vtt", "captions", "makesubtitles":
		return "subtitles(segments, 'srt'), or 'vtt'"
	default:
		return memberNames(name)
	}
}

// memberNames is otherLanguages for the functions that say what a list has.
func memberNames(name string) string {
	switch strings.ToLower(name) {
	case "isempty", "is_empty", "empty", "isnil", "isnull", "isnone":
		return "isBlank(value)"
	case "size", "length", "sizeof", "array_length", "cardinality", "listlen", "itemcount", "numitems", "count_":
		return "len(list)"
	case "has", "inarray", "in_array", "include", "contain", "member", "ismember", "array_contains",
		"listcontains", "hasitem", "isin", "is_in", "hasvalue_", "oneofthem":
		return "includes(list, value), or list contains value"
	case "position", "array_search", "indexin", "list_index", "find_index_of", "placeof":
		return "indexOf(list, value)"
	case "remove", "removeitem", "pull", "exclude", "reject", "removevalue", "deletevalue", "array_without",
		"listremove":
		return "without(list, value)"
	case "array_diff", "subtract", "minus", "except", "setdifference", "relativecomplement", "listdiff", "notin",
		"set_difference":
		return "difference(list, other)"
	case "intersect", "array_intersect", "common", "overlap", "setintersection", "inboth", "set_intersection",
		"shared":
		return "intersection(list, other)"
	case "setunion", "merge_unique", "unionall", "combineunique", "set_union", "array_union":
		return "union(list, other)"
	default:
		return setNames(name)
	}
}

// setNames is otherLanguages for the functions for parts of a list, sets,
// records and statistics.
func setNames(name string) string {
	switch strings.ToLower(name) {
	case "partition", "splitby", "bifurcate", "separate":
		return "filter(list, .paid) for the items that match, and filter(list, !.paid) for the others"
	case "batch", "chunks", "split_every", "inbatches", "array_chunk", "partitionall", "eachslice", "each_slice",
		"batches", "chunked", "splitevery", "groupsof", "in_groups_of", "paginate":
		return "chunk(list, 10)"
	case "sliding", "rollingwindow", "pairwise", "pairs", "aperture", "eachcons", "each_cons", "rolling",
		"windowed", "slidingwindow", "bigrams", "ngrams":
		return "window(list, 2)"
	case "times", "sequence", "seq", "arange", "linspace", "generate_series", "xrange", "iota", "upto",
		"numberlist", "series", "intrange":
		return "range(5), range(2, 10) or range(0, 100, 25)"
	case "zipobject", "array_combine", "zipmap", "zip_object", "objectfromkeys", "zipdict", "tomapfrom":
		return "fromPairs(zip(keys, values))"
	case "unzip", "flip", "columnsof", "zip_", "rotatetable", "tocolumns":
		return "transpose(rows)"
	case "select", "selectkeys", "only", "array_only", "project", "subset", "slice_keys", "pickfields", "keep",
		"keepkeys":
		return "pick(record, 'name', 'email')"
	case "exclude_keys", "without_keys", "removekeys", "dropkeys", "deletekeys", "unset", "array_except",
		"omitkeys", "withoutkeys", "removefield", "dropfield":
		return "omit(record, 'password')"
	case "removeempty", "removenull", "removenulls", "dropna", "filternull", "array_filter", "nonnull", "notnull",
		"removeblank", "reject_blank", "compactlist", "filterempty", "dropempty", "dropnull":
		return "compact(list)"
	case "at", "elementat", "element_at", "getat", "nthitem", "itemat", "valueat", "array_get":
		return "nth(list, 0), or nth(list, -1) for the last item"
	default:
		return statNames(name)
	}
}

// statNames is otherLanguages for the functions that pick extremes and
// compute statistics over a list.
func statNames(name string) string {
	switch strings.ToLower(name) {
	case "argmin", "lowest", "smallest", "cheapest", "min_by", "lowestby", "smallestby":
		return "minBy(list, 'field') for the record, or min(list, 'field') for the value"
	case "argmax", "highest", "largest", "biggest", "max_by", "highestby", "largestby":
		return "maxBy(list, 'field') for the record, or max(list, 'field') for the value"
	case "top", "topn", "nlargest", "largestn", "top_n", "best":
		return "first(sortBy(list, 'field', 'desc'), 3)"
	case "bottom", "bottomn", "nsmallest", "smallestn", "bottom_n":
		return "first(sortBy(list, 'field'), 3)"
	case "quantile", "percentileof", "pctl", "percentile_cont", "quartile", "p90", "p95", "p99", "p50",
		"percentilerank", "nthpercentile":
		return "percentile(list, 90)"
	case "std", "stdev", "sd", "standarddeviation", "stddev_samp", "stdevs", "std_dev", "stdevp", "stddev_pop",
		"pstdev", "standard_deviation":
		return "stddev(list), or stddev(list, 'population')"
	case "var", "var_samp", "var_pop", "pvariance", "variancep", "vars", "varp":
		return "variance(list), or variance(list, 'population')"
	case "prod", "multiply", "mul", "array_product", "multiplyall":
		return "product(list)"
	case "cumsum", "cumulativesum", "runningsum", "accumulate", "cumulative", "running_total", "prefixsum",
		"cumulative_sum", "runningtotals":
		return "runningTotal(list)"
	case "describe", "summary", "summarize", "statistics", "summarystats", "aggregate", "summarise", "fivenum":
		return "stats(list) for count, sum, min, max, mean, median and stddev, or totals(rows, 'city', 'amount') " +
			"for each city"
	case "mostcommon", "most_common", "modes", "mostfrequent", "majority", "commonest":
		return "mode(list)"
	default:
		return dateNames(name)
	}
}

// stepStrings returns the strings with {{ }} blocks that
// resourceExpressionStrings leaves out: items, and the component calls and
// responses of before: and after:.
func stepStrings(r *domain.Resource) []string {
	out := slices.Clone(r.Items)
	for _, ac := range slices.Concat(r.Before, r.After) {
		if ac.Component != nil {
			out = appendStrings(out, ac.Component.With)
		}
		if ac.APIResponse != nil {
			out = appendStrings(out, ac.APIResponse.Response)
		}
	}
	return out
}

// bareExpressions returns the fields of r that are an expression without {{ }}.
func bareExpressions(r *domain.Resource) []string {
	out := append(collectOnErrorStrings(r.OnError), collectValidationStrings(r.Validations)...)
	for _, ac := range slices.Concat(r.Before, r.After) {
		out = append(out, ac.Expr)
	}
	if r.Loop != nil {
		out = append(out, r.Loop.While)
	}
	return out
}

// UnknownFunctionHint is what kdeps validate says about a call of name, which
// is not a function of kdeps: the function that is close to it, when one is.
func UnknownFunctionHint(name string) string {
	return unknownFunctionMessage(name)
}

// dateNames is otherLanguages for the functions for deadlines: adding to a
// date, working days, periods and opening hours.
func dateNames(name string) string {
	switch strings.ToLower(name) {
	case "adddays", "add_days", "addmonths", "add_months", "addweeks", "addyears", "addhours", "addminutes",
		"dateadd", "date_add", "adddate", "plusdays", "plusmonths", "subdays", "submonths", "subtractdays",
		"edate", "addtodate", "dateplus", "addtime", "relativedelta":
		return "dateAdd(date, 3) for days, or dateAdd(date, 1, 'month')"
	case "addbusinessdays", "add_business_days", "businessdaysadd", "addworkdays", "addweekdays", "workday",
		"busday_offset", "addbusinessday", "plusbusinessdays", "nextbusinessday", "nextworkingday", "duedate":
		return "addWorkingDays(date, 3), or addWorkingDays(date, 3, 'NL') with the holidays of a country"
	case "businessdays", "business_days", "networkdays", "workdays", "businessdaysbetween", "weekdaysbetween",
		"busday_count", "differenceinbusinessdays", "countworkingdays", "workingdaysbetween", "countbusinessdays":
		return "workingDays(from, to), or workingDays(from, to, 'NL') with the holidays of a country"
	case "isbusinessday", "is_business_day", "isweekday", "isworkday", "is_busday":
		return "isWorkingDay(date), or isWorkingDay(date, 'NL') with the holidays of a country"
	case "isholiday", "ispublicholiday", "is_public_holiday", "isbankholiday", "getholidayname", "holiday":
		return "holidayName(date, 'NL')"
	case "holidays", "getholidays", "bankholidays", "nationalholidays", "holidaysof":
		return "publicHolidays('NL', 2027)"
	case "businesshoursbetween", "business_hours_between", "workinghoursbetween",
		"differenceinbusinesshours", "openhours":
		return "workingHours(from, to, 'Mon-Fri 09:00-17:00')"
	case "addbusinesshours", "add_business_hours", "addworkhours", "addofficehours":
		return "addWorkingHours(date, 8, 'Mon-Fri 09:00-17:00')"
	case "isweekend", "is_weekend", "weekend":
		return "weekday(date) > 5, or !isWorkingDay(date)"
	case "startofday", "startofweek", "startofmonth", "startofquarter", "startofyear", "beginningofmonth",
		"beginning_of_month", "beginningofday", "beginningofweek", "firstdayofmonth", "datetrunc", "date_trunc",
		"floordate", "bom", "truncdate", "midnight":
		return "startOf(date, 'month'), or 'day', 'week', 'quarter', 'year'"
	case "endofday", "endofweek", "endofmonth", "endofquarter", "endofyear", "end_of_month", "eomonth",
		"lastdayofmonth", "eom", "ceildate", "monthend":
		return "endOf(date, 'month'), or 'day', 'week', 'quarter', 'year'"
	case "dayofweek", "day_of_week", "getday", "isoweekday", "dow", "weekdaynumber", "getdayofweek", "wday":
		return "weekday(date): 1 is Monday, 7 is Sunday; formatDate(date, 'dddd') for the name"
	case "week", "isoweek", "weekofyear", "week_of_year", "getweek", "weeknum", "getisoweek", "calendarweek",
		"yearweek":
		return "weekNumber(date)"
	case "getquarter", "quarterofyear", "fiscalquarter", "qtr":
		return "quarter(date)"
	case "openinghours", "businesshours", "isbusinesshours", "withinhours", "isopennow", "opennow", "officehours",
		"duringbusinesshours", "isduringbusinesshours", "inbusinesshours", "isofficehours":
		return "isOpen('Mon-Fri 09:00-17:00'), or isOpen(hours, date, 'Europe/Amsterdam')"
	case "nextopening", "nextbusinesshour", "opensat", "nextopentime", "whenopen", "opens":
		return "nextOpen('Mon-Fri 09:00-17:00')"
	case "closingtime", "closes", "closesin", "nextclose", "closetime":
		return "closesAt('Mon-Fri 09:00-17:00')"
	case "tomorrow", "yesterday":
		return "date('" + strings.ToLower(name) + "')"
	default:
		return ""
	}
}
