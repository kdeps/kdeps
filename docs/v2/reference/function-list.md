# Function list

Every function that an expression can call: 292 functions, group by group. An argument with `?` can be left out. The [expression functions reference](/reference/expression-functions) says more about most of them.

In a terminal, `kdeps explain functions` prints this list, `kdeps explain functions WORD` finds a function by what it does, and [`kdeps eval`](/reference/cli-dev#kdeps-eval) tries one. (`explain functions` is new after 3.50.0. In 3.50.0 and older, the command is `functions`.)

<!-- This page is made by: kdeps explain functions --markdown. Change pkg/parser/expression/functions.catalog, not this page. -->

## Read and store values

| Function | What it gives | Example |
| :--- | :--- | :--- |
| <span v-pre>`get(name, source?, default?)`</span> | A value by its name: what set() stored, a field of the request, or the output of a step. With the source 'filepath', the path of the uploaded file of a form field: get('file', 'filepath') | <span v-pre>`get('limit', 10)`</span> gives <span v-pre>`10`</span> |
| <span v-pre>`set(name, value, storage?)`</span> | Store a value under a name for the steps after this one. The storage 'session' keeps it for the same visitor, 'saved' for later runs | <span v-pre>`set('count', 1)`</span> gives <span v-pre>`true`</span> |
| <span v-pre>`default(value, fallback)`</span> | The value, or the fallback when the value is not there or is empty | <span v-pre>`default(get('lang'), 'en')`</span> gives <span v-pre>`en`</span> |
| <span v-pre>`safe(record, path)`</span> | A field deep in a record by its path, or nothing when a part of the path is not there | <span v-pre>`safe({user: {city: 'Oslo'}}, 'user.city')`</span> gives <span v-pre>`Oslo`</span> |
| <span v-pre>`env(name, default?)`</span> | An environment variable, or the default when it is not set | <span v-pre>`env('APP_ENV', 'development')`</span> |
| <span v-pre>`secret(name)`</span> | A secret from the vault of kdeps secret | <span v-pre>`secret('API_KEY')`</span> |
| <span v-pre>`file(pattern, selector?)`</span> | The text of a file of the project by its path, or of the files that match a pattern. For an uploaded file, use get('file'). The selector is 'first', 'last', 'count' or 'all' | <span v-pre>`file('*.pdf', 'count')`</span> |
| <span v-pre>`filePaths(pattern)`</span> | The paths of the files in a folder of the project, or of the files that match a pattern, sorted by name | <span v-pre>`filePaths('invoices/*.pdf')`</span> |
| <span v-pre>`fileExists(path)`</span> | True when there is a file at the path | <span v-pre>`fileExists('/no/such/file')`</span> gives <span v-pre>`false`</span> |
| <span v-pre>`componentDir()`</span> | The folder of the component that the step is in | <span v-pre>`componentDir()`</span> |
| <span v-pre>`info(field)`</span> | A fact about the request or the run, such as 'ID', 'IP', 'method', 'path', 'timestamp' or 'client'. 'files' is the paths of the uploaded files, 'filecount' how many | <span v-pre>`info('method')`</span> |
| <span v-pre>`debug(value)`</span> | The value as a text that shows its structure, for a log or an answer while you build | <span v-pre>`debug([1])`</span> gives <span v-pre>`[\n  1\n]`</span> |

## Request and steps

| Function | What it gives | Example |
| :--- | :--- | :--- |
| <span v-pre>`input(name?, source?)`</span> | A field of the request: a query parameter, a header or a field of the body. With no name, the whole body | <span v-pre>`input('q')`</span> |
| <span v-pre>`output(step)`</span> | The output of an earlier step by its actionId | <span v-pre>`output('llm')`</span> |
| <span v-pre>`usage(step?)`</span> | The tokens that the model calls of this run took: of one step, or of all steps | <span v-pre>`usage().calls`</span> gives <span v-pre>`0`</span> |
| <span v-pre>`session()`</span> | All values of the session of the caller as a record | <span v-pre>`session()`</span> |
| <span v-pre>`clearSession()`</span> | Delete every value of the session: a logout | <span v-pre>`clearSession()`</span> |
| <span v-pre>`renewSession()`</span> | Give the session a new id and keep its values: a login | <span v-pre>`renewSession()`</span> |
| <span v-pre>`forgetChat(id)`</span> | Delete the saved conversation of a loop.session id. True when there was one | <span v-pre>`forgetChat('visitor-7')`</span> |
| <span v-pre>`memory_save(key, value)`</span> | Save a fact for later runs, in a step with agent memory | <span v-pre>`memory_save('color', 'blue')`</span> |
| <span v-pre>`memory_search(query)`</span> | The saved facts that match, best first | <span v-pre>`memory_search('color')`</span> |
| <span v-pre>`memory_list()`</span> | Every saved fact | <span v-pre>`memory_list()`</span> |
| <span v-pre>`memory_delete(key)`</span> | Delete a saved fact | <span v-pre>`memory_delete('color')`</span> |

## Text

| Function | What it gives | Example |
| :--- | :--- | :--- |
| <span v-pre>`upper(text)`</span> | The text in capital letters | <span v-pre>`upper('hello')`</span> gives <span v-pre>`HELLO`</span> |
| <span v-pre>`lower(text)`</span> | The text in small letters | <span v-pre>`lower('Hello')`</span> gives <span v-pre>`hello`</span> |
| <span v-pre>`capitalize(text)`</span> | The text with a capital first letter | <span v-pre>`capitalize('thank you')`</span> gives <span v-pre>`Thank you`</span> |
| <span v-pre>`titleCase(text)`</span> | Each word with a capital first letter, for a name | <span v-pre>`titleCase('ann DE VRIES')`</span> gives <span v-pre>`Ann De Vries`</span> |
| <span v-pre>`initials(name)`</span> | The first letter of each word of a name | <span v-pre>`initials('Ann de Vries')`</span> gives <span v-pre>`ADV`</span> |
| <span v-pre>`trim(text, characters?)`</span> | The text without spaces at its ends, or without the characters you give | <span v-pre>`trim('  hello  ')`</span> gives <span v-pre>`hello`</span> |
| <span v-pre>`trimPrefix(text, prefix)`</span> | The text without a start that it has | <span v-pre>`trimPrefix('order-42', 'order-')`</span> gives <span v-pre>`42`</span> |
| <span v-pre>`trimSuffix(text, suffix)`</span> | The text without an end that it has | <span v-pre>`trimSuffix('report.pdf', '.pdf')`</span> gives <span v-pre>`report`</span> |
| <span v-pre>`hasPrefix(text, prefix)`</span> | True when the text starts with the prefix | <span v-pre>`hasPrefix('order-42', 'order-')`</span> gives <span v-pre>`true`</span> |
| <span v-pre>`hasSuffix(text, suffix)`</span> | True when the text ends with the suffix | <span v-pre>`hasSuffix('report.pdf', '.pdf')`</span> gives <span v-pre>`true`</span> |
| <span v-pre>`split(text, separator, limit?)`</span> | The parts of a text between a separator, as a list | <span v-pre>`split('a,b,c', ',')`</span> gives <span v-pre>`["a","b","c"]`</span> |
| <span v-pre>`splitAfter(text, separator, limit?)`</span> | The parts of a text, each with the separator at its end | <span v-pre>`splitAfter('a,b,c', ',')`</span> gives <span v-pre>`["a,","b,","c"]`</span> |
| <span v-pre>`join(list, separator?)`</span> | The items of a list as one text | <span v-pre>`join(['a', 'b', 'c'], ', ')`</span> gives <span v-pre>`a, b, c`</span> |
| <span v-pre>`fill(text, values)`</span> | The text with the values of a record in its {{name}} places. A place without a value is an error | <span v-pre>`fill('Dear {{Name}}, you owe {{Amount}}.', {Name: 'Ann', Amount: 80})`</span> gives <span v-pre>`Dear Ann, you owe 80.`</span> |
| <span v-pre>`replace(text, old, new)`</span> | The text with every old part replaced. For a pattern, use regexReplace() | <span v-pre>`replace('a-b-c', '-', '+')`</span> gives <span v-pre>`a+b+c`</span> |
| <span v-pre>`repeat(text, count)`</span> | The text a number of times | <span v-pre>`repeat('ab', 3)`</span> gives <span v-pre>`ababab`</span> |
| <span v-pre>`indexOf(text, part)`</span> | The place of a part in a text or of a value in a list, from 0, or -1 | <span v-pre>`indexOf('hello', 'l')`</span> gives <span v-pre>`2`</span> |
| <span v-pre>`lastIndexOf(text, part)`</span> | The last place of a part in a text or of a value in a list, from 0, or -1 | <span v-pre>`lastIndexOf('hello', 'l')`</span> gives <span v-pre>`3`</span> |
| <span v-pre>`truncate(text, length)`</span> | The first characters of a text, then ... when it was longer | <span v-pre>`truncate('The quick brown fox', 9)`</span> gives <span v-pre>`The quick...`</span> |
| <span v-pre>`truncateWords(text, count, end?)`</span> | The first words of a text, then ... when it was longer | <span v-pre>`truncateWords('The quick brown fox jumps', 3)`</span> gives <span v-pre>`The quick brown...`</span> |
| <span v-pre>`countOf(text, part)`</span> | How many times a part is in a text | <span v-pre>`countOf('banana', 'an')`</span> gives <span v-pre>`2`</span> |
| <span v-pre>`padLeft(text, width, character?)`</span> | The text with spaces or another character before it, up to a width | <span v-pre>`padLeft(42, 6, '0')`</span> gives <span v-pre>`000042`</span> |
| <span v-pre>`padRight(text, width, character?)`</span> | The text with spaces or another character after it, up to a width | <span v-pre>`padRight('Total', 10, '.')`</span> gives <span v-pre>`Total.....`</span> |
| <span v-pre>`center(text, width, character?)`</span> | The text in the middle of a width | <span v-pre>`center('MENU', 12, '=')`</span> gives <span v-pre>`====MENU====`</span> |
| <span v-pre>`wrap(text, width)`</span> | The text with line ends between words, so that no line is longer than the width | <span v-pre>`wrap('one two three', 7)`</span> gives <span v-pre>`one two\nthree`</span> |
| <span v-pre>`indent(text, by?)`</span> | Two spaces, or what you give, before each line | <span v-pre>`indent('a', 4)`</span> gives <span v-pre>`    a`</span> |
| <span v-pre>`dedent(text)`</span> | The text without the spaces that every line starts with | <span v-pre>`dedent('  a')`</span> gives <span v-pre>`a`</span> |
| <span v-pre>`mask(text, kind...)`</span> | The text with email addresses, phone numbers, card numbers and other personal data hidden | <span v-pre>`mask('Mail ann@example.com')`</span> gives <span v-pre>`Mail [EMAIL]`</span> |
| <span v-pre>`sortText(list, options?)`</span> | Texts in the order of a dictionary, with accents and capital letters in their place | <span v-pre>`sortText(['zebra', 'été', 'Äpfel'])`</span> gives <span v-pre>`["Äpfel","été","zebra"]`</span> |

## Text forms

| Function | What it gives | Example |
| :--- | :--- | :--- |
| <span v-pre>`slug(text, separator?)`</span> | A text for a web address: small letters and digits with - between the words | <span v-pre>`slug('Crème Brûlée & Co.')`</span> gives <span v-pre>`creme-brulee-co`</span> |
| <span v-pre>`fileName(text)`</span> | A text that is safe as the name of a file | <span v-pre>`fileName('Report: Q3/Q4 results?.pdf')`</span> gives <span v-pre>`Report Q3-Q4 results.pdf`</span> |
| <span v-pre>`stripAccents(text)`</span> | The text with plain letters for letters with an accent | <span v-pre>`stripAccents('Crème Brûlée')`</span> gives <span v-pre>`Creme Brulee`</span> |
| <span v-pre>`camelCase(text)`</span> | The words as one name: shippingAddress | <span v-pre>`camelCase('shipping_address')`</span> gives <span v-pre>`shippingAddress`</span> |
| <span v-pre>`pascalCase(text)`</span> | The words as one name: ShippingAddress | <span v-pre>`pascalCase('shipping address')`</span> gives <span v-pre>`ShippingAddress`</span> |
| <span v-pre>`snakeCase(text)`</span> | The words as one name: shipping_address | <span v-pre>`snakeCase('shippingAddress')`</span> gives <span v-pre>`shipping_address`</span> |
| <span v-pre>`kebabCase(text)`</span> | The words as one name: shipping-address | <span v-pre>`kebabCase('Shipping Address')`</span> gives <span v-pre>`shipping-address`</span> |
| <span v-pre>`constantCase(text)`</span> | The words as one name: SHIPPING_ADDRESS | <span v-pre>`constantCase('apiKey')`</span> gives <span v-pre>`API_KEY`</span> |
| <span v-pre>`sentenceCase(text)`</span> | The words of a name as a sentence | <span v-pre>`sentenceCase('shipping_address')`</span> gives <span v-pre>`Shipping address`</span> |
| <span v-pre>`squish(text)`</span> | The text with each run of spaces and line ends as one space | <span v-pre>`squish('  a   b ')`</span> gives <span v-pre>`a b`</span> |
| <span v-pre>`cleanText(text)`</span> | The text with tidy line ends and spaces, and its paragraphs kept | <span v-pre>`cleanText('a  \r\nb')`</span> gives <span v-pre>`a\nb`</span> |
| <span v-pre>`isBlank(value)`</span> | True for nothing, a text with only spaces, an empty list or an empty record | <span v-pre>`isBlank('   ')`</span> gives <span v-pre>`true`</span> |
| <span v-pre>`words(text)`</span> | The words of a text as a list | <span v-pre>`words('Stop, well-known!')`</span> gives <span v-pre>`["Stop","well-known"]`</span> |
| <span v-pre>`wordCount(text)`</span> | The number of words in a text | <span v-pre>`wordCount('one two  three')`</span> gives <span v-pre>`3`</span> |
| <span v-pre>`sentences(text)`</span> | The sentences of a text as a list | <span v-pre>`sentences('Dr. Lee came. He left.')`</span> gives <span v-pre>`["Dr. Lee came.","He left."]`</span> |
| <span v-pre>`lines(text)`</span> | The lines of a text as a list | <span v-pre>`lines('a\nb')`</span> gives <span v-pre>`["a","b"]`</span> |
| <span v-pre>`readingTime(text, wordsPerMinute?)`</span> | The minutes that it takes to read a text | <span v-pre>`readingTime('one two three')`</span> gives <span v-pre>`1`</span> |

## Patterns

| Function | What it gives | Example |
| :--- | :--- | :--- |
| <span v-pre>`match(text, pattern, settings?)`</span> | The first part of a text that matches a pattern, or its part in ( ) | <span v-pre>`match('Order A-10293 came', '[A-Z]-\d+')`</span> gives <span v-pre>`A-10293`</span> |
| <span v-pre>`matchAll(text, pattern, settings?)`</span> | Every part of a text that matches a pattern, as a list | <span v-pre>`matchAll('A-1 and B-22', '[A-Z]-\d+')`</span> gives <span v-pre>`["A-1","B-22"]`</span> |
| <span v-pre>`regexReplace(text, pattern, with, settings?)`</span> | The text with each match of a pattern replaced. $1 is the first part in ( ) | <span v-pre>`regexReplace('Lee, Ann', '(\w+), (\w+)', '$2 $1')`</span> gives <span v-pre>`Ann Lee`</span> |
| <span v-pre>`regexSplit(text, pattern, settings?)`</span> | The parts of a text between the matches of a pattern | <span v-pre>`regexSplit('a, b;c', '\s*[,;]\s*')`</span> gives <span v-pre>`["a","b","c"]`</span> |
| <span v-pre>`extract(text, kind)`</span> | Every value of a kind in a text: 'email', 'url', 'phone', 'number', 'money', 'date', 'hashtag' or 'mention' | <span v-pre>`extract('Mail ann@example.com today', 'email')`</span> gives <span v-pre>`["ann@example.com"]`</span> |

## Numbers

| Function | What it gives | Example |
| :--- | :--- | :--- |
| <span v-pre>`round(number, digits?)`</span> | The number rounded to a whole number or to some digits | <span v-pre>`round(16.58333, 2)`</span> gives <span v-pre>`16.58`</span> |
| <span v-pre>`floor(number)`</span> | The whole number below | <span v-pre>`floor(2.7)`</span> gives <span v-pre>`2`</span> |
| <span v-pre>`ceil(number)`</span> | The whole number above | <span v-pre>`ceil(2.1)`</span> gives <span v-pre>`3`</span> |
| <span v-pre>`abs(number)`</span> | The number without its sign | <span v-pre>`abs(-5)`</span> gives <span v-pre>`5`</span> |
| <span v-pre>`clamp(number, low, high)`</span> | The number, or the limit that it is outside of | <span v-pre>`clamp(120, 0, 100)`</span> gives <span v-pre>`100`</span> |
| <span v-pre>`sqrt(number)`</span> | The square root | <span v-pre>`sqrt(16)`</span> gives <span v-pre>`4`</span> |
| <span v-pre>`exp(number)`</span> | e to the power of the number | <span v-pre>`exp(0)`</span> gives <span v-pre>`1`</span> |
| <span v-pre>`log(number)`</span> | The natural logarithm | <span v-pre>`log(1)`</span> gives <span v-pre>`0`</span> |
| <span v-pre>`log2(number)`</span> | The logarithm to base 2 | <span v-pre>`log2(8)`</span> gives <span v-pre>`3`</span> |
| <span v-pre>`log10(number)`</span> | The logarithm to base 10 | <span v-pre>`log10(1000)`</span> gives <span v-pre>`3`</span> |
| <span v-pre>`pi()`</span> | The number pi | <span v-pre>`round(pi(), 4)`</span> gives <span v-pre>`3.1416`</span> |
| <span v-pre>`sin(angle)`</span> | The sine of an angle in radians | <span v-pre>`sin(radians(30))`</span> gives <span v-pre>`0.5`</span> |
| <span v-pre>`cos(angle)`</span> | The cosine of an angle in radians | <span v-pre>`cos(0)`</span> gives <span v-pre>`1`</span> |
| <span v-pre>`tan(angle)`</span> | The tangent of an angle in radians | <span v-pre>`round(tan(radians(45)), 4)`</span> gives <span v-pre>`1`</span> |
| <span v-pre>`asin(number)`</span> | The angle in radians that has this sine | <span v-pre>`degrees(asin(0.5))`</span> gives <span v-pre>`30`</span> |
| <span v-pre>`acos(number)`</span> | The angle in radians that has this cosine | <span v-pre>`acos(1)`</span> gives <span v-pre>`0`</span> |
| <span v-pre>`atan(number)`</span> | The angle in radians that has this tangent | <span v-pre>`degrees(atan(1))`</span> gives <span v-pre>`45`</span> |
| <span v-pre>`atan2(y, x)`</span> | The angle in radians of the point x, y | <span v-pre>`degrees(atan2(1, 1))`</span> gives <span v-pre>`45`</span> |
| <span v-pre>`radians(degrees)`</span> | An angle in degrees as radians | <span v-pre>`round(radians(180), 4)`</span> gives <span v-pre>`3.1416`</span> |
| <span v-pre>`degrees(radians)`</span> | An angle in radians as degrees | <span v-pre>`degrees(pi())`</span> gives <span v-pre>`180`</span> |
| <span v-pre>`random(low?, high?)`</span> | A random number from 0 to 1, or a whole number from low to high | <span v-pre>`random(1, 6)`</span> |
| <span v-pre>`parseNumber(text, language?)`</span> | The number in a text as people write it, with signs for thousands, money or percent | <span v-pre>`parseNumber('€ 1.234,50')`</span> gives <span v-pre>`1234.5`</span> |
| <span v-pre>`formatNumber(number, digits?, thousands?, decimal?)`</span> | A number for a person to read: digits, signs for thousands, or 'compact' | <span v-pre>`formatNumber(2500000.5, 2)`</span> gives <span v-pre>`2,500,000.50`</span> |
| <span v-pre>`ordinal(number)`</span> | A number with its ending: 1st, 2nd, 3rd | <span v-pre>`ordinal(22)`</span> gives <span v-pre>`22nd`</span> |
| <span v-pre>`bitand(a, b)`</span> | The bits that both whole numbers have | <span v-pre>`bitand(12, 10)`</span> gives <span v-pre>`8`</span> |
| <span v-pre>`bitor(a, b)`</span> | The bits that one of two whole numbers has | <span v-pre>`bitor(12, 10)`</span> gives <span v-pre>`14`</span> |
| <span v-pre>`bitxor(a, b)`</span> | The bits that only one of two whole numbers has | <span v-pre>`bitxor(12, 10)`</span> gives <span v-pre>`6`</span> |
| <span v-pre>`bitnand(a, b)`</span> | The bits of a that b does not have | <span v-pre>`bitnand(12, 10)`</span> gives <span v-pre>`4`</span> |
| <span v-pre>`bitnot(a)`</span> | Every bit of a whole number turned | <span v-pre>`bitnot(0)`</span> gives <span v-pre>`-1`</span> |
| <span v-pre>`bitshl(a, places)`</span> | The bits of a whole number moved to the left | <span v-pre>`bitshl(1, 4)`</span> gives <span v-pre>`16`</span> |
| <span v-pre>`bitshr(a, places)`</span> | The bits of a whole number moved to the right | <span v-pre>`bitshr(16, 2)`</span> gives <span v-pre>`4`</span> |
| <span v-pre>`bitushr(a, places)`</span> | The bits moved to the right, with zeros from the left | <span v-pre>`bitushr(16, 2)`</span> gives <span v-pre>`4`</span> |

## Amounts

| Function | What it gives | Example |
| :--- | :--- | :--- |
| <span v-pre>`formatMoney(amount, currency, settings?)`</span> | An amount of money as a language writes it | <span v-pre>`formatMoney(1234.5, 'EUR')`</span> gives <span v-pre>`€1,234.50`</span> |
| <span v-pre>`formatPercent(ratio, digits?, language?)`</span> | A ratio as a percentage: 0.256 is 25.6% | <span v-pre>`formatPercent(0.256)`</span> gives <span v-pre>`25.6%`</span> |
| <span v-pre>`formatBytes(size, digits?, 'binary'?)`</span> | A number of bytes as kB, MB or GB | <span v-pre>`formatBytes(1536000)`</span> gives <span v-pre>`1.5 MB`</span> |
| <span v-pre>`parseBytes(text)`</span> | The number of bytes of a size such as 1.5 MB | <span v-pre>`parseBytes('1.5 MB')`</span> gives <span v-pre>`1500000`</span> |
| <span v-pre>`formatDuration(length, style?, language?)`</span> | A length of time in words. The length is a duration or a number of seconds | <span v-pre>`formatDuration(3725)`</span> gives <span v-pre>`1 hour, 2 minutes, 5 seconds`</span> |
| <span v-pre>`convert(value, from, to)`</span> | A value in another unit: length, weight, temperature, volume, area, speed, data | <span v-pre>`convert(5, 'mi', 'km')`</span> gives <span v-pre>`8.04672`</span> |
| <span v-pre>`plural(count, word, plural?)`</span> | A count with its word in the one or the many form | <span v-pre>`plural(3, 'file')`</span> gives <span v-pre>`3 files`</span> |

## Dates and times

| Function | What it gives | Example |
| :--- | :--- | :--- |
| <span v-pre>`now()`</span> | The time now | <span v-pre>`now()`</span> |
| <span v-pre>`date(value, format?, zone?, language?)`</span> | A date from a text or a number, to compare and to calculate with. Also from words: tomorrow, next friday, in 3 days, 2 weeks ago, tomorrow 9:00, friday at 5pm | <span v-pre>`date('2026-12-25') < date('2027-01-01')`</span> gives <span v-pre>`true`</span> |
| <span v-pre>`duration(text)`</span> | A length of time from a text such as 90m, 36h or 7d | <span v-pre>`formatDuration(duration('90m'))`</span> gives <span v-pre>`1 hour, 30 minutes`</span> |
| <span v-pre>`formatDate(date, format?, zone?, language?)`</span> | A date as text, with a format such as 'DD/MM/YYYY HH:mm' or 'long' | <span v-pre>`formatDate('2026-12-25T10:30:00Z', 'dddd D MMMM YYYY')`</span> gives <span v-pre>`Friday 25 December 2026`</span> |
| <span v-pre>`dateDiff(from, to, unit?)`</span> | The whole days, or another unit, from one date to another | <span v-pre>`dateDiff('2026-12-25', '2026-12-31')`</span> gives <span v-pre>`6`</span> |
| <span v-pre>`timeAgo(date, language?)`</span> | How long ago or how far ahead a date is, in words | <span v-pre>`timeAgo(now() - duration('3h'))`</span> gives <span v-pre>`3 hours ago`</span> |
| <span v-pre>`timezone(name)`</span> | A time zone by its name, for the functions of a date | <span v-pre>`date('2026-12-25T10:00:00Z').In(timezone('Asia/Tokyo')).Hour()`</span> gives <span v-pre>`19`</span> |
| <span v-pre>`dateAdd(date, amount, unit?)`</span> | A date that is days later, or another unit: hours, weeks, months, quarters, years. The amount can have its unit in it: '2 hours', '1 day and 3 hours'. A month keeps the day, or takes the last day of a short month | <span v-pre>`dateAdd('2026-01-31', 1, 'month')`</span> gives <span v-pre>`2026-02-28T00:00:00Z`</span> |
| <span v-pre>`startOf(date, unit)`</span> | The first moment of the hour, day, week, month, quarter or year of a date. A week starts on Monday | <span v-pre>`startOf('2026-12-30', 'month')`</span> gives <span v-pre>`2026-12-01T00:00:00Z`</span> |
| <span v-pre>`endOf(date, unit)`</span> | The last second of the hour, day, week, month, quarter or year of a date | <span v-pre>`endOf('2026-12-30', 'quarter')`</span> gives <span v-pre>`2026-12-31T23:59:59Z`</span> |
| <span v-pre>`weekday(date)`</span> | The day of the week as a number: 1 is Monday, 7 is Sunday | <span v-pre>`weekday('2026-12-30')`</span> gives <span v-pre>`3`</span> |
| <span v-pre>`weekNumber(date)`</span> | The week of the year, as ISO 8601 counts it | <span v-pre>`weekNumber('2026-12-30')`</span> gives <span v-pre>`53`</span> |
| <span v-pre>`quarter(date)`</span> | The quarter of the year, 1 to 4 | <span v-pre>`quarter('2026-12-30')`</span> gives <span v-pre>`4`</span> |

## Deadlines and opening hours

| Function | What it gives | Example |
| :--- | :--- | :--- |
| <span v-pre>`addWorkingDays(date, days, holidays?, weekend?)`</span> | The date that many working days later, at the same time of day. The weekend and the holidays are not working days. The holidays are a country such as 'NL', or a list of dates | <span v-pre>`addWorkingDays('2026-12-30', 3, 'NL')`</span> gives <span v-pre>`2027-01-05T00:00:00Z`</span> |
| <span v-pre>`workingDays(from, to, holidays?, weekend?)`</span> | The working days from one date to another. The holidays are a country such as 'NL', or a list of dates | <span v-pre>`workingDays('2026-12-30', '2027-01-08')`</span> gives <span v-pre>`7`</span> |
| <span v-pre>`isWorkingDay(date, holidays?, weekend?)`</span> | True when the date is not in the weekend and not a holiday | <span v-pre>`isWorkingDay('2027-01-02')`</span> gives <span v-pre>`false`</span> |
| <span v-pre>`isOpen(hours, date?, zone?, holidays?)`</span> | True when a place with these opening hours is open at the date, or now | <span v-pre>`isOpen('Mon-Fri 09:00-17:00, Sat 10-14', '2026-12-30 16:59')`</span> gives <span v-pre>`true`</span> |
| <span v-pre>`nextOpen(hours, date?, zone?, holidays?)`</span> | The date when the place is open at it, else the next moment that the place opens | <span v-pre>`nextOpen('Mon-Fri 09:00-17:00', '2026-12-31 18:00', '', 'NL')`</span> gives <span v-pre>`2027-01-04T09:00:00Z`</span> |
| <span v-pre>`closesAt(hours, date?, zone?, holidays?)`</span> | The moment that the place closes, or nothing when it is closed at the date | <span v-pre>`closesAt('Mon-Fri 09:00-12:00 13:00-17:00', '2026-12-30 10:00')`</span> gives <span v-pre>`2026-12-30T12:00:00Z`</span> |
| <span v-pre>`workingHours(from, to, hours, zone?, holidays?)`</span> | How many hours a place with these opening hours is open between two moments | <span v-pre>`workingHours('2026-12-30 16:00', '2026-12-31 10:30', 'Mon-Fri 09:00-17:00')`</span> gives <span v-pre>`2.5`</span> |
| <span v-pre>`addWorkingHours(date, amount, hours, zone?, holidays?)`</span> | The moment at which a place with these opening hours has been open for that many hours | <span v-pre>`addWorkingHours('2026-12-31 16:00', 4, 'Mon-Fri 09:00-17:00', '', 'NL')`</span> gives <span v-pre>`2027-01-04T12:00:00Z`</span> |
| <span v-pre>`publicHolidays(country, year?)`</span> | The public holidays of a country or region in a year, each with its date and name | <span v-pre>`publicHolidays('NL', 2027)[0]`</span> gives <span v-pre>`{"date":"2027-01-01","name":"New Year's Day"}`</span> |
| <span v-pre>`holidayName(date, country)`</span> | The name of the public holiday on a date, or nothing | <span v-pre>`holidayName('2027-04-27', 'NL')`</span> gives <span v-pre>`King's Day`</span> |

## Lists

| Function | What it gives | Example |
| :--- | :--- | :--- |
| <span v-pre>`len(value)`</span> | The number of items in a list, of fields in a record, or of characters in a text | <span v-pre>`len([5, 6, 7])`</span> gives <span v-pre>`3`</span> |
| <span v-pre>`first(list, count?)`</span> | The first item, or the first items as a list | <span v-pre>`first([5, 6, 7])`</span> gives <span v-pre>`5`</span> |
| <span v-pre>`last(list, count?)`</span> | The last item, or the last items as a list | <span v-pre>`last([5, 6, 7], 2)`</span> gives <span v-pre>`[6,7]`</span> |
| <span v-pre>`nth(list, place)`</span> | The item at a place, from 0, or from the end with a number below 0 | <span v-pre>`nth([5, 6, 7], -1)`</span> gives <span v-pre>`7`</span> |
| <span v-pre>`take(list, count)`</span> | The first items of a list | <span v-pre>`take([5, 6, 7], 2)`</span> gives <span v-pre>`[5,6]`</span> |
| <span v-pre>`drop(list, count)`</span> | The list without its first items | <span v-pre>`drop([5, 6, 7], 1)`</span> gives <span v-pre>`[6,7]`</span> |
| <span v-pre>`filter(list, rule)`</span> | The items for which a rule is true. # or a .field is the item | <span v-pre>`filter([1, 5, 9], # > 3)`</span> gives <span v-pre>`[5,9]`</span> |
| <span v-pre>`map(list, expression)`</span> | A list with the result of an expression for each item | <span v-pre>`map([1, 2, 3], # * 2)`</span> gives <span v-pre>`[2,4,6]`</span> |
| <span v-pre>`reduce(list, expression, start?)`</span> | One value from a list: #acc is the result so far and # the item | <span v-pre>`reduce([1, 2, 3], #acc + #, 0)`</span> gives <span v-pre>`6`</span> |
| <span v-pre>`find(list, rule)`</span> | The first item for which a rule is true | <span v-pre>`find([1, 5, 9], # > 3)`</span> gives <span v-pre>`5`</span> |
| <span v-pre>`findIndex(list, rule)`</span> | The place of the first item for which a rule is true | <span v-pre>`findIndex([1, 5, 9], # > 3)`</span> gives <span v-pre>`1`</span> |
| <span v-pre>`findLast(list, rule)`</span> | The last item for which a rule is true | <span v-pre>`findLast([1, 5, 9], # > 3)`</span> gives <span v-pre>`9`</span> |
| <span v-pre>`findLastIndex(list, rule)`</span> | The place of the last item for which a rule is true | <span v-pre>`findLastIndex([1, 5, 9], # > 3)`</span> gives <span v-pre>`2`</span> |
| <span v-pre>`where(list, field, value)`</span> | The records where a field has a value, or a number that is the value or more | <span v-pre>`where([{city: 'Oslo'}, {city: 'Bergen'}], 'city', 'Oslo')`</span> gives <span v-pre>`[{"city":"Oslo"}]`</span> |
| <span v-pre>`all(list, rule)`</span> | True when the rule is true for every item | <span v-pre>`all([1, 5, 9], # > 0)`</span> gives <span v-pre>`true`</span> |
| <span v-pre>`any(list, rule)`</span> | True when the rule is true for one item or more | <span v-pre>`any([1, 5, 9], # > 8)`</span> gives <span v-pre>`true`</span> |
| <span v-pre>`none(list, rule)`</span> | True when the rule is true for no item | <span v-pre>`none([1, 5, 9], # > 9)`</span> gives <span v-pre>`true`</span> |
| <span v-pre>`one(list, rule)`</span> | True when the rule is true for one item and no more | <span v-pre>`one([1, 5, 9], # > 8)`</span> gives <span v-pre>`true`</span> |
| <span v-pre>`count(list, rule?)`</span> | The number of items, or of the items for which a rule is true | <span v-pre>`count([1, 5, 9], # > 3)`</span> gives <span v-pre>`2`</span> |
| <span v-pre>`includes(list, value)`</span> | True when a list has a value, a text has a part, or a record has a field | <span v-pre>`includes(['a', 'b'], 'b')`</span> gives <span v-pre>`true`</span> |
| <span v-pre>`sort(list, order?)`</span> | The list in order. 'desc' turns the order, and a field name sorts records | <span v-pre>`sort([3, 1, 2])`</span> gives <span v-pre>`[1,2,3]`</span> |
| <span v-pre>`sortBy(list, field, order?)`</span> | Records in the order of a field or of a calculation | <span v-pre>`sortBy([{n: 2}, {n: 1}], 'n')`</span> gives <span v-pre>`[{"n":1},{"n":2}]`</span> |
| <span v-pre>`reverse(list)`</span> | The list from its end to its start | <span v-pre>`reverse([1, 2, 3])`</span> gives <span v-pre>`[3,2,1]`</span> |
| <span v-pre>`shuffle(list)`</span> | The list in a random order | <span v-pre>`shuffle([1, 2, 3])`</span> |
| <span v-pre>`sample(list, count?)`</span> | One random item, or some random items as a list | <span v-pre>`sample(['ann', 'bob', 'cy'])`</span> |
| <span v-pre>`uniq(list)`</span> | Each value of a list one time | <span v-pre>`uniq([1, 2, 2, 3])`</span> gives <span v-pre>`[1,2,3]`</span> |
| <span v-pre>`unique(list)`</span> | Each value of a list one time; 1 and 1.0 are the same value | <span v-pre>`unique([1, 1.0, 'a', 'a'])`</span> gives <span v-pre>`[1,"a"]`</span> |
| <span v-pre>`uniqBy(list, field, settings?)`</span> | The first record for each value of a field, or of a list of fields. The settings are ignore_case and similar | <span v-pre>`uniqBy([{c: 'a', n: 1}, {c: 'a', n: 2}], 'c')`</span> gives <span v-pre>`[{"c":"a","n":1}]`</span> |
| <span v-pre>`compact(list)`</span> | The list without nothing, empty texts, empty lists and empty records | <span v-pre>`compact([1, nil, '', 0])`</span> gives <span v-pre>`[1,0]`</span> |
| <span v-pre>`without(list, value...)`</span> | The list without these values | <span v-pre>`without([1, 2, 3, 2], 2)`</span> gives <span v-pre>`[1,3]`</span> |
| <span v-pre>`concat(list, other...)`</span> | Two or more lists as one | <span v-pre>`concat([1, 2], [3])`</span> gives <span v-pre>`[1,2,3]`</span> |
| <span v-pre>`append(list, value...)`</span> | A new list with the values at the end | <span v-pre>`append([1, 2], 3)`</span> gives <span v-pre>`[1,2,3]`</span> |
| <span v-pre>`prepend(list, value...)`</span> | A new list with the values at the start | <span v-pre>`prepend([1, 2], 0)`</span> gives <span v-pre>`[0,1,2]`</span> |
| <span v-pre>`flatten(lists)`</span> | The items of lists in a list, as one list | <span v-pre>`flatten([[1, 2], [3]])`</span> gives <span v-pre>`[1,2,3]`</span> |
| <span v-pre>`chunk(list, size)`</span> | Lists of a size. The last one can be shorter | <span v-pre>`chunk([1, 2, 3, 4, 5], 2)`</span> gives <span v-pre>`[[1,2],[3,4],[5]]`</span> |
| <span v-pre>`window(list, size, step?)`</span> | Each run of items that follow each other | <span v-pre>`window([1, 2, 3], 2)`</span> gives <span v-pre>`[[1,2],[2,3]]`</span> |
| <span v-pre>`zip(list, other...)`</span> | Item 1 of each list, then item 2 of each | <span v-pre>`zip(['tea', 'milk'], [3, 2])`</span> gives <span v-pre>`[["tea",3],["milk",2]]`</span> |
| <span v-pre>`transpose(rows)`</span> | The columns of a list of rows as rows | <span v-pre>`transpose([[1, 2], [3, 4]])`</span> gives <span v-pre>`[[1,3],[2,4]]`</span> |
| <span v-pre>`range(start?, end, step?)`</span> | A list of numbers, the end included. range(5) is 1 to 5 | <span v-pre>`range(2, 6)`</span> gives <span v-pre>`[2,3,4,5,6]`</span> |
| <span v-pre>`difference(list, other...)`</span> | The items of the first list that no other list has | <span v-pre>`difference([1, 2, 3], [2])`</span> gives <span v-pre>`[1,3]`</span> |
| <span v-pre>`intersection(list, other...)`</span> | The items that all lists have | <span v-pre>`intersection([1, 2, 3], [2, 3, 4])`</span> gives <span v-pre>`[2,3]`</span> |
| <span v-pre>`union(list, other...)`</span> | The items of all lists, each one time | <span v-pre>`union([1, 2], [2, 3])`</span> gives <span v-pre>`[1,2,3]`</span> |
| <span v-pre>`groupBy(list, field)`</span> | A record with the items of a list under each value of a field | <span v-pre>`groupBy([{c: 'a', n: 1}, {c: 'b', n: 2}], 'c')`</span> gives <span v-pre>`{"a":[{"c":"a","n":1}],"b":[{"c":"b","n":2}]}`</span> |
| <span v-pre>`keyBy(list, field)`</span> | A record with each item under the value of its field | <span v-pre>`keyBy([{id: 'x', n: 1}], 'id')`</span> gives <span v-pre>`{"x":{"id":"x","n":1}}`</span> |
| <span v-pre>`countBy(list, field?)`</span> | A record: each value with how many times it is there | <span v-pre>`countBy(['a', 'b', 'a'])`</span> gives <span v-pre>`{"a":2,"b":1}`</span> |
| <span v-pre>`pluck(list, field)`</span> | The field of each record, as a list | <span v-pre>`pluck([{n: 1}, {n: 2}], 'n')`</span> gives <span v-pre>`[1,2]`</span> |
| <span v-pre>`minBy(list, field)`</span> | The record with the lowest number in a field | <span v-pre>`minBy([{n: 2}, {n: 1}], 'n')`</span> gives <span v-pre>`{"n":1}`</span> |
| <span v-pre>`maxBy(list, field)`</span> | The record with the highest number in a field | <span v-pre>`maxBy([{n: 2}, {n: 1}], 'n')`</span> gives <span v-pre>`{"n":2}`</span> |

## List statistics

| Function | What it gives | Example |
| :--- | :--- | :--- |
| <span v-pre>`sum(list, field?)`</span> | The numbers of a list added, or the numbers of a field of its records | <span v-pre>`sum([5, 12.5])`</span> gives <span v-pre>`17.5`</span> |
| <span v-pre>`min(list, field?)`</span> | The lowest number of a list or of some numbers | <span v-pre>`min([5, 12.5, 3])`</span> gives <span v-pre>`3`</span> |
| <span v-pre>`max(list, field?)`</span> | The highest number of a list or of some numbers | <span v-pre>`max([5, 12.5, 3])`</span> gives <span v-pre>`12.5`</span> |
| <span v-pre>`mean(list, field?)`</span> | The average of the numbers | <span v-pre>`mean([1, 2, 6])`</span> gives <span v-pre>`3`</span> |
| <span v-pre>`median(list, field?)`</span> | The number in the middle | <span v-pre>`median([1, 2, 6])`</span> gives <span v-pre>`2`</span> |
| <span v-pre>`mode(list)`</span> | The values that are there the most times, as a list | <span v-pre>`mode([1, 2, 2, 3])`</span> gives <span v-pre>`[2]`</span> |
| <span v-pre>`product(list)`</span> | All numbers multiplied | <span v-pre>`product([2, 3, 4])`</span> gives <span v-pre>`24`</span> |
| <span v-pre>`runningTotal(list)`</span> | The sum up to each place | <span v-pre>`runningTotal([1, 2, 3])`</span> gives <span v-pre>`[1,3,6]`</span> |
| <span v-pre>`variance(list, 'population'?)`</span> | How far the numbers are from their mean, squared | <span v-pre>`variance([2, 4, 4, 6])`</span> gives <span v-pre>`2.66666666666667`</span> |
| <span v-pre>`stddev(list, 'population'?)`</span> | How far the numbers are from their mean | <span v-pre>`stddev([2, 4, 4, 6], 'population')`</span> gives <span v-pre>`1.4142135623731`</span> |
| <span v-pre>`percentile(list, percent)`</span> | The value below which a percentage of the numbers are | <span v-pre>`percentile([1, 2, 3, 4, 5], 90)`</span> gives <span v-pre>`4.6`</span> |
| <span v-pre>`stats(list)`</span> | The count, sum, min, max, mean, median and stddev of the numbers as one record | <span v-pre>`stats([1, 2, 3]).mean`</span> gives <span v-pre>`2`</span> |

## Tables

| Function | What it gives | Example |
| :--- | :--- | :--- |
| <span v-pre>`joinTables(rows, other, on, settings?)`</span> | The rows of a table with the fields of the rows of another table that have the same value, such as the customer of each order. on is a field that both have, or {field: 'field in other'}. The settings are keep, fields, prefix, first and ignore_case | <span v-pre>`joinTables([{order: 'A1', customer: 7}], [{id: 7, name: 'Ann'}], {customer: 'id'})`</span> gives <span v-pre>`[{"customer":7,"name":"Ann","order":"A1"}]`</span> |
| <span v-pre>`closest(text, list, field?, settings?)`</span> | The entry of a list that is written most like a text, or null. The settings are least, from 0 to 1, and most, for a list of the closest ones | <span v-pre>`closest('Jansen bv', ['Peters', 'Jansen B.V.'])`</span> gives <span v-pre>`Jansen B.V.`</span> |
| <span v-pre>`duplicates(list, field?, settings?)`</span> | The values that are in a list more than one time, or the groups of records with the same value in a field. The settings are ignore_case and similar | <span v-pre>`duplicates(['a', 'b', 'a'])`</span> gives <span v-pre>`["a"]`</span> |
| <span v-pre>`totals(rows, by, sums?)`</span> | A row for each value of a field, with the count of its rows and the sum of other fields. sums is a field, a list of fields, or {name: 'sum field'} with sum, mean, median, min, max, count, first, last or list | <span v-pre>`totals([{c: 'a', n: 1}, {c: 'b', n: 5}, {c: 'a', n: 2}], 'c', 'n')`</span> gives <span v-pre>`[{"c":"a","count":2,"n":3},{"c":"b","count":1,"n":5}]`</span> |
| <span v-pre>`pivot(rows, rowField, columnField, valueField?, how?)`</span> | A row for each value of one field and a column for each value of another one, with the sum of a third field in the cells, or the count | <span v-pre>`pivot([{p: 'tea', m: 'Jan', n: 2}, {p: 'tea', m: 'Feb', n: 3}], 'p', 'm', 'n')`</span> gives <span v-pre>`[{"Feb":3,"Jan":2,"p":"tea"}]`</span> |
| <span v-pre>`accuracy(rows, expected, given)`</span> | How many rows got the right label: expected is the field with the label that a row must have, given the field with the one that it got. The result has right, total, share, labels, mistakes and wrong, the rows that are wrong | <span v-pre>`accuracy([{label: 'bug', choice: 'bug'}, {label: 'bug', choice: 'question'}], 'label', 'choice').share`</span> gives <span v-pre>`0.5`</span> |
| <span v-pre>`rename(record, names)`</span> | A record with other names for some fields. Also for a list of records | <span v-pre>`rename({nm: 'Ann'}, {nm: 'name'})`</span> gives <span v-pre>`{"name":"Ann"}`</span> |

## Records

| Function | What it gives | Example |
| :--- | :--- | :--- |
| <span v-pre>`keys(record)`</span> | The names of the fields of a record | <span v-pre>`keys({b: 1, a: 2})`</span> gives <span v-pre>`["a","b"]`</span> |
| <span v-pre>`values(record)`</span> | The values of the fields of a record | <span v-pre>`values({b: 1, a: 2})`</span> gives <span v-pre>`[2,1]`</span> |
| <span v-pre>`toPairs(record)`</span> | The fields of a record as [name, value] pairs | <span v-pre>`toPairs({a: 1})`</span> gives <span v-pre>`[["a",1]]`</span> |
| <span v-pre>`fromPairs(pairs)`</span> | A record from [name, value] pairs | <span v-pre>`fromPairs([['a', 1], ['b', 2]])`</span> gives <span v-pre>`{"a":1,"b":2}`</span> |
| <span v-pre>`merge(record, other...)`</span> | One record with the fields of all; a later record wins | <span v-pre>`merge({a: 1}, {b: 2})`</span> gives <span v-pre>`{"a":1,"b":2}`</span> |
| <span v-pre>`pick(record, field...)`</span> | A record with only these fields. Also for a list of records | <span v-pre>`pick({a: 1, b: 2, c: 3}, 'a', 'c')`</span> gives <span v-pre>`{"a":1,"c":3}`</span> |
| <span v-pre>`omit(record, field...)`</span> | A record without these fields. Also for a list of records | <span v-pre>`omit({a: 1, b: 2}, 'b')`</span> gives <span v-pre>`{"a":1}`</span> |

## Data formats

| Function | What it gives | Example |
| :--- | :--- | :--- |
| <span v-pre>`json(value, indent?)`</span> | A value as JSON text | <span v-pre>`json({a: [1, 2]})`</span> gives <span v-pre>`{"a":[1,2]}`</span> |
| <span v-pre>`toJSON(value)`</span> | A value as JSON text with a line for each value | <span v-pre>`toJSON([1])`</span> gives <span v-pre>`[1]`</span> |
| <span v-pre>`fromJSON(text)`</span> | The value that a JSON text says | <span v-pre>`fromJSON('{"a": [1, 2]}').a`</span> gives <span v-pre>`[1,2]`</span> |
| <span v-pre>`fromCSV(text, options?)`</span> | The rows of a CSV text as records, with the first line as the names | <span v-pre>`fromCSV('name,qty\ntea,3')`</span> gives <span v-pre>`[{"name":"tea","qty":3}]`</span> |
| <span v-pre>`toCSV(rows, columns?, options?)`</span> | Records as CSV text | <span v-pre>`toCSV([{name: 'tea', qty: 3}])`</span> gives <span v-pre>`name,qty\ntea,3`</span> |
| <span v-pre>`toTable(rows, columns?, 'html'?)`</span> | Records as a table in Markdown or HTML | <span v-pre>`toTable([{name: 'tea', qty: 3}])`</span> gives <span v-pre>`\| name \| qty \|\n\|---\|---\|\n\| tea \| 3 \|`</span> |
| <span v-pre>`fromJSONL(text)`</span> | The value of each line of a JSON lines text, as a list | <span v-pre>`fromJSONL('{"a":1}\n{"a":2}')`</span> gives <span v-pre>`[{"a":1},{"a":2}]`</span> |
| <span v-pre>`toJSONL(rows)`</span> | A list as JSON lines text: one value on each line | <span v-pre>`toJSONL([{a: 1}, {a: 2}])`</span> gives <span v-pre>`{"a":1}\n{"a":2}`</span> |
| <span v-pre>`fromXML(text, options?)`</span> | An XML text as a record | <span v-pre>`fromXML('<order id="7"><item>tea</item></order>')`</span> gives <span v-pre>`{"order":{"@id":"7","item":"tea"}}`</span> |
| <span v-pre>`toXML(value, options?)`</span> | A record as XML text | <span v-pre>`toXML({order: {item: 'tea'}})`</span> gives <span v-pre>`<order>\n  <item>tea</item>\n</order>`</span> |
| <span v-pre>`fromYAML(text)`</span> | The value that a YAML text says | <span v-pre>`fromYAML('a: 1')`</span> gives <span v-pre>`{"a":1}`</span> |
| <span v-pre>`toYAML(value)`</span> | A value as YAML text | <span v-pre>`toYAML({a: 1})`</span> gives <span v-pre>`a: 1`</span> |
| <span v-pre>`fromTOML(text)`</span> | The record that a TOML text says | <span v-pre>`fromTOML('a = 1')`</span> gives <span v-pre>`{"a":1}`</span> |
| <span v-pre>`toTOML(value)`</span> | A record as TOML text | <span v-pre>`toTOML({a: 1})`</span> gives <span v-pre>`a = 1`</span> |
| <span v-pre>`toBase64(text)`</span> | A text as Base64 | <span v-pre>`toBase64('hello')`</span> gives <span v-pre>`aGVsbG8=`</span> |
| <span v-pre>`fromBase64(text)`</span> | The text of a Base64 text | <span v-pre>`fromBase64('aGVsbG8=')`</span> gives <span v-pre>`hello`</span> |
| <span v-pre>`toBase64Url(text)`</span> | A text as Base64 for a web address: - and _ and no = | <span v-pre>`toBase64Url('hi?>')`</span> gives <span v-pre>`aGk_Pg`</span> |
| <span v-pre>`fromBase64Url(text)`</span> | The text of a Base64 text for a web address | <span v-pre>`fromBase64Url('aGk_Pg')`</span> gives <span v-pre>`hi?>`</span> |
| <span v-pre>`toHex(text)`</span> | A text as hexadecimal digits | <span v-pre>`toHex('abc')`</span> gives <span v-pre>`616263`</span> |
| <span v-pre>`fromHex(text)`</span> | The text of hexadecimal digits | <span v-pre>`fromHex('616263')`</span> gives <span v-pre>`abc`</span> |

## Markdown, HTML and pictures

| Function | What it gives | Example |
| :--- | :--- | :--- |
| <span v-pre>`toHTML(markdown, options?)`</span> | Markdown as HTML | <span v-pre>`toHTML('**Hi**')`</span> gives <span v-pre>`<p><strong>Hi</strong></p>`</span> |
| <span v-pre>`toMarkdown(html, selector?, page?)`</span> | HTML as Markdown: the whole page or the part that a selector names | <span v-pre>`toMarkdown('<h1>Hi</h1>')`</span> gives <span v-pre>`# Hi`</span> |
| <span v-pre>`fromMarkdown(text)`</span> | The parts of a Markdown text as a record: title, headings, links, tables, code | <span v-pre>`fromMarkdown('# Hi').title`</span> gives <span v-pre>`Hi`</span> |
| <span v-pre>`htmlText(html, selector)`</span> | The text of the first element that a CSS selector names | <span v-pre>`htmlText('<h1 class="t">Hi</h1>', 'h1.t')`</span> gives <span v-pre>`Hi`</span> |
| <span v-pre>`htmlFind(html, selector, page?)`</span> | Every element that a CSS selector names, with its text and attributes | <span v-pre>`htmlFind('<a href="/x">Go</a>', 'a')`</span> gives <span v-pre>`[{"href":"/x","text":"Go"}]`</span> |
| <span v-pre>`chart(settings)`</span> | A chart as an SVG picture: bars, lines, a pie and more | <span v-pre>`chart({type: 'bar', labels: ['tea', 'milk'], values: [3, 2]})`</span> |
| <span v-pre>`qr(text, settings?)`</span> | A QR code as an SVG picture, or as a PNG data address | <span v-pre>`qr('https://kdeps.com')`</span> |
| <span v-pre>`barcode(text, settings?)`</span> | A barcode as an SVG picture: Code 128, EAN-13 and more | <span v-pre>`barcode('12345670', {type: 'ean8'})`</span> |

## Transcripts and subtitles

| Function | What it gives | Example |
| :--- | :--- | :--- |
| <span v-pre>`transcript(text)`</span> | What is said in a subtitle file (.srt, .vtt) or in the JSON of a speech service, as a list of start, end, text and speaker, with the times in seconds | <span v-pre>`transcript('1\n00:00:01,000 --> 00:00:02,500\nHello.')`</span> gives <span v-pre>`[{"end":2.5,"start":1,"text":"Hello."}]`</span> |
| <span v-pre>`transcriptText(segments, settings?)`</span> | A transcript to read or to give to a model: a line for each speaker or part, with its time. {times: false} leaves the times out | <span v-pre>`transcriptText([{start: 65, end: 70, speaker: 'Ann', text: 'Hello.'}])`</span> gives <span v-pre>`[1:05] Ann: Hello.`</span> |
| <span v-pre>`subtitles(segments, format?, settings?)`</span> | A subtitle file: 'srt' (default) or 'vtt'. Long parts become more than one subtitle. The settings are width, lines and shift (seconds) | <span v-pre>`subtitles([{start: 0, end: 2, text: 'Hello.'}], 'vtt')`</span> gives <span v-pre>`WEBVTT\n\n00:00:00.000 --> 00:00:02.000\nHello.`</span> |

## Compare

| Function | What it gives | Example |
| :--- | :--- | :--- |
| <span v-pre>`diff(old, new, settings?)`</span> | What changed between two texts, as lines with + and - | <span v-pre>`diff('a\nb', 'a\nc')`</span> |
| <span v-pre>`changes(old, new, settings?)`</span> | What changed between two records, lists or tables, as a list of changes | <span v-pre>`changes({a: 1}, {a: 2}).changes`</span> gives <span v-pre>`[{"change":"changed","new":2,"old":1,"path":"a"}]`</span> |
| <span v-pre>`similarity(a, b, settings?)`</span> | How alike two texts are, from 0 to 1 | <span v-pre>`similarity('kitten', 'sitting')`</span> gives <span v-pre>`0.6154`</span> |
| <span v-pre>`secureEqual(a, b)`</span> | True when two texts are the same, in a time that does not show where they differ | <span v-pre>`secureEqual('abc', 'abc')`</span> gives <span v-pre>`true`</span> |
| <span v-pre>`checkTranslation(source, translation?, settings?)`</span> | What a translated language file lacks: texts that are missing, and texts that lost a {name}. A .po file has both languages in it. The settings are format and keep | <span v-pre>`checkTranslation('{"a": "Hi {name}", "b": "Bye"}', '{"a": "Dag {naam}"}').broken[0].reason`</span> gives <span v-pre>`it has no {name}`</span> |
| <span v-pre>`checkText(text, rules)`</span> | Which rules a text does not keep to: a length, words to use or avoid, long sentences, numbers that the facts do not have. The rules are max, min, use, avoid, sentenceWords, language and from | <span v-pre>`checkText('The best jacket', {max: '20 words', avoid: ['best']}).check[0].reason`</span> gives <span v-pre>`The text must not have "best".`</span> |

## Ids, hashes and tokens

| Function | What it gives | Example |
| :--- | :--- | :--- |
| <span v-pre>`uuid(version?)`</span> | A new id. uuid(7) starts with the time, so new ids sort after old ones | <span v-pre>`uuid()`</span> |
| <span v-pre>`randomText(length, signs?)`</span> | A random text of letters and digits, of 'digits', or of the signs you give | <span v-pre>`randomText(8)`</span> |
| <span v-pre>`hash(text, algorithm?, encoding?)`</span> | The SHA-256 hash of a text, or another algorithm | <span v-pre>`hash('abc', 'md5')`</span> gives <span v-pre>`900150983cd24fb0d6963f7d28e17f72`</span> |
| <span v-pre>`hmac(key, data, algorithm?, encoding?)`</span> | The signature of data with a key | <span v-pre>`hmac('key', 'data', 'sha1')`</span> gives <span v-pre>`104152c5bfdca07bc633eebd46199f0255c9f49d`</span> |
| <span v-pre>`hmacSHA256(key, data)`</span> | The HMAC-SHA256 signature of data as hexadecimal digits | <span v-pre>`hmacSHA256('key', 'data')`</span> gives <span v-pre>`5031fe3d989c6d1537a013fa6e739da23463fdaec3b70137d828e36ace221bd0`</span> |
| <span v-pre>`jwt(claims, key, settings?)`</span> | A signed token with claims | <span v-pre>`jwt({sub: 'ann'}, 'a-secret-of-32-characters-or-more')`</span> |
| <span v-pre>`jwtVerify(token, key, settings?)`</span> | The claims of a token when its signature and its time are good | <span v-pre>`jwtVerify(get('token'), secret('JWT_KEY')).valid`</span> |
| <span v-pre>`jwtDecode(token)`</span> | The header and the claims of a token, without a check of its signature | <span v-pre>`jwtDecode(get('token')).claims.sub`</span> |

## Web addresses

| Function | What it gives | Example |
| :--- | :--- | :--- |
| <span v-pre>`urlParse(address)`</span> | The parts of a web address as a record: scheme, host, path, query and more | <span v-pre>`urlParse('https://example.com/a?id=7').query.id`</span> gives <span v-pre>`7`</span> |
| <span v-pre>`urlBuild(address, parts?)`</span> | A web address from its parts, or an address with parts changed | <span v-pre>`urlBuild('https://example.com/a', {query: {id: 7}})`</span> gives <span v-pre>`https://example.com/a?id=7`</span> |
| <span v-pre>`urlJoin(page, link)`</span> | The whole address of a link on a page | <span v-pre>`urlJoin('https://example.com/docs/a.html', '../up')`</span> gives <span v-pre>`https://example.com/up`</span> |
| <span v-pre>`urlClean(address, settings?)`</span> | An address in one form, without tracking parameters | <span v-pre>`urlClean('HTTPS://Example.com:443/a/../b?utm_source=mail&id=7')`</span> gives <span v-pre>`https://example.com/b?id=7`</span> |
| <span v-pre>`isUrl(text)`</span> | True for a whole web address with http or https | <span v-pre>`isUrl('example.com')`</span> gives <span v-pre>`false`</span> |
| <span v-pre>`queryString(record)`</span> | A record as the query of a web address | <span v-pre>`queryString({q: 'red shoes', page: 2})`</span> gives <span v-pre>`page=2&q=red%20shoes`</span> |
| <span v-pre>`parseQuery(text)`</span> | The query of a web address as a record | <span v-pre>`parseQuery('q=red+shoes&page=2')`</span> gives <span v-pre>`{"page":"2","q":"red shoes"}`</span> |
| <span v-pre>`urlencode(text, kind?)`</span> | A text that is safe in a query, or in a path with 'path' | <span v-pre>`urlencode('my file.pdf')`</span> gives <span v-pre>`my+file.pdf`</span> |
| <span v-pre>`urldecode(text)`</span> | The text of an encoded part of a web address | <span v-pre>`urldecode('a+b%26c')`</span> gives <span v-pre>`a b&c`</span> |

## Contact details

| Function | What it gives | Example |
| :--- | :--- | :--- |
| <span v-pre>`parseEmail(text)`</span> | An email address in its parts, with why it is not valid | <span v-pre>`parseEmail('Ann <Ann@Example.com>').address`</span> gives <span v-pre>`Ann@example.com`</span> |
| <span v-pre>`isEmail(text)`</span> | True for a valid email address | <span v-pre>`isEmail('ann@example')`</span> gives <span v-pre>`false`</span> |
| <span v-pre>`parsePhone(text, country?)`</span> | A phone number in its parts and forms | <span v-pre>`parsePhone('06 12345678', 'NL').international`</span> gives <span v-pre>`+31 6 12345678`</span> |
| <span v-pre>`isPhone(text, country?)`</span> | True for a valid phone number | <span v-pre>`isPhone('+31 6 12345678')`</span> gives <span v-pre>`true`</span> |
| <span v-pre>`parseIban(text)`</span> | An IBAN in its parts, with why it is not valid | <span v-pre>`parseIban('NL91 ABNA 0417 1643 00').country`</span> gives <span v-pre>`NL`</span> |
| <span v-pre>`isIban(text)`</span> | True for a valid IBAN | <span v-pre>`isIban('NL91 ABNA 0417 1643 00')`</span> gives <span v-pre>`true`</span> |
| <span v-pre>`parseCard(text)`</span> | A card number with its brand and its last 4 digits | <span v-pre>`parseCard('4242 4242 4242 4242').brand`</span> gives <span v-pre>`visa`</span> |
| <span v-pre>`isCard(text)`</span> | True for a card number with a good check digit | <span v-pre>`isCard('4242 4242 4242 4242')`</span> gives <span v-pre>`true`</span> |

## Places

| Function | What it gives | Example |
| :--- | :--- | :--- |
| <span v-pre>`distance(from, to, unit?)`</span> | The distance between two places in km, or in another unit | <span v-pre>`distance('52.52, 13.405', '48.8566, 2.3522')`</span> gives <span v-pre>`877.465`</span> |
| <span v-pre>`bearing(from, to)`</span> | The direction from one place to another, in degrees | <span v-pre>`round(bearing('52.52, 13.405', '48.8566, 2.3522'))`</span> gives <span v-pre>`247`</span> |
| <span v-pre>`compass(degrees)`</span> | A direction in degrees as N, NE, E and so on | <span v-pre>`compass(225)`</span> gives <span v-pre>`SW`</span> |
| <span v-pre>`nearest(place, list, settings?)`</span> | The places of a list in the order of their distance from a place | <span v-pre>`nearest('52.52, 13.405', [{name: 'Paris', lat: 48.8566, lon: 2.3522}])[0].name`</span> gives <span v-pre>`Paris`</span> |
| <span v-pre>`bounds(place, radius, unit?)`</span> | The box around a place: the lowest and highest latitude and longitude | <span v-pre>`bounds('52.52, 13.405', 10).maxLat`</span> gives <span v-pre>`52.609932`</span> |
| <span v-pre>`parseCoordinates(text)`</span> | The latitude and longitude that a text, a record or a map link gives | <span v-pre>`parseCoordinates('52.52, 13.405').lat`</span> gives <span v-pre>`52.52`</span> |
| <span v-pre>`isCoordinates(value)`</span> | True for a value that parseCoordinates() can read | <span v-pre>`isCoordinates('91, 0')`</span> gives <span v-pre>`false`</span> |
| <span v-pre>`mapLink(place, settings?)`</span> | A link that opens a place on a map | <span v-pre>`mapLink('Brandenburg Gate, Berlin', 'google')`</span> gives <span v-pre>`https://www.google.com/maps/search/?api=1&query=Brandenburg+Gate%2C+Berlin`</span> |
| <span v-pre>`country(text, language?)`</span> | A country by its code or its name: name, codes, currency, calling code and more | <span v-pre>`country('DE').name`</span> gives <span v-pre>`Germany`</span> |
| <span v-pre>`countries(language?)`</span> | Every country as a record, for a list to choose from | <span v-pre>`len(countries()) > 190`</span> gives <span v-pre>`true`</span> |
| <span v-pre>`parsePostcode(text, country)`</span> | A postal code in the form of its country, with why it is not valid | <span v-pre>`parsePostcode('1234ab', 'NL').postcode`</span> gives <span v-pre>`1234 AB`</span> |
| <span v-pre>`isPostcode(text, country)`</span> | True for a postal code in the form of its country | <span v-pre>`isPostcode('1234', 'US')`</span> gives <span v-pre>`false`</span> |
| <span v-pre>`checkAddress(record)`</span> | What is missing or wrong in a postal address, for its country | <span v-pre>`checkAddress({country: 'US', city: 'Springfield'}).valid`</span> gives <span v-pre>`false`</span> |
| <span v-pre>`formatAddress(record, settings?)`</span> | A postal address in the lines of its country | <span v-pre>`formatAddress({name: 'Ann Lee', street: 'Hauptstr. 5', postcode: '10115', city: 'Berlin', country: 'DE'})`</span> gives <span v-pre>`Ann Lee\nHauptstr. 5\n10115 Berlin\nGermany`</span> |
| <span v-pre>`addressFields(country, language?)`</span> | The fields that an address form of a country needs, in order | <span v-pre>`len(addressFields('US')) > 3`</span> gives <span v-pre>`true`</span> |

## Types and logic

| Function | What it gives | Example |
| :--- | :--- | :--- |
| <span v-pre>`type(value)`</span> | The kind of a value: string, int, float, bool, array, map or nil | <span v-pre>`type([1])`</span> gives <span v-pre>`array`</span> |
| <span v-pre>`string(value)`</span> | A value as text | <span v-pre>`string(42) + ' items'`</span> gives <span v-pre>`42 items`</span> |
| <span v-pre>`int(value)`</span> | A value as a whole number | <span v-pre>`int('42') + 1`</span> gives <span v-pre>`43`</span> |
| <span v-pre>`float(value)`</span> | A value as a number with a fraction | <span v-pre>`float('2.5') * 2`</span> gives <span v-pre>`5`</span> |
| <span v-pre>`ternary(condition, yes, no)`</span> | One of two values. The same as condition ? yes : no | <span v-pre>`ternary(5 > 3, 'more', 'less')`</span> gives <span v-pre>`more`</span> |
