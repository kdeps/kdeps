# Key list

Every key that kdeps reads in the files of a project: 869 keys, file by file. `[]` stands for the entries of a list and `*` for a name of your own. A step in `before:`, `after:` or `resources:` has the keys of a step.

In a terminal, [`kdeps explain`](/reference/cli-dev#kdeps-explain) prints the names of the first keys, `kdeps explain chat.loop` shows a key with the keys below it, and `kdeps explain WORD` finds a key by what it does. An editor shows the same descriptions: see [Editors](/reference/editors).

<!-- This page is made by: kdeps explain --markdown. Change pkg/editorschema/describe.yaml or assets/schemas, not this page. -->

## A step

A step (resources/NAME.yaml, or an entry of resources: in workflow.yaml).

| Key | Holds | What it does |
| :--- | :--- | :--- |
| <span v-pre>`actionId`</span> | text | Required. Name of the step. Other steps list it in flow.requires and read its result with output('name'). |
| <span v-pre>`after`</span> | list of steps | Expressions and steps that run after this step. output('name') reads its result. |
| <span v-pre>`apiVersion`</span> | text | The version of the file format: kdeps.io/v1. You can leave it out. Values: <span v-pre>`kdeps.io/v1`</span>. |
| <span v-pre>`before`</span> | list of steps | Expressions and steps that run before this step, such as set('name', value). |
| <span v-pre>`category`</span> | text | A word of your own to sort steps with. |
| <span v-pre>`description`</span> | text | What the step does. |
| <span v-pre>`kind`</span> | text | Resource. You can leave it out. Values: <span v-pre>`Resource`</span>. |
| <span v-pre>`name`</span> | text | Name shown in logs and errors (default: the actionId) |
| <span v-pre>`tool`</span> | text | Runs a kdeps tool by its name, such as calculator. |

### agent

| Key | Holds | What it does |
| :--- | :--- | :--- |
| <span v-pre>`agent`</span> | group of keys | Invoke another agent within the same agency |
| <span v-pre>`agent.name`</span> | text | Required. Name (metadata.name) of the target agent workflow within the agency |
| <span v-pre>`agent.params`</span> | names of your own | Input parameters forwarded to the target agent (accessible via get('key')) |

### apiResponse

| Key | Holds | What it does |
| :--- | :--- | :--- |
| <span v-pre>`apiResponse`</span> | group of keys | The answer of the workflow. |
| <span v-pre>`apiResponse.file`</span> | text | <span v-pre>Path of a file to send as the body in place of JSON, such as {{ get('speak') }} or out/{{ get('name') }}. Its extension gives the Content-Type.</span> |
| <span v-pre>`apiResponse.headers`</span> | names of your own | HTTP headers for the response |
| <span v-pre>`apiResponse.meta`</span> | group of keys | Model and backend reported in the response _meta; a chat that ran fills them when unset. |
| <span v-pre>`apiResponse.meta.backend`</span> | text | Name of the backend in the _meta of the answer. |
| <span v-pre>`apiResponse.meta.model`</span> | text | Name of the model in the _meta of the answer. |
| <span v-pre>`apiResponse.response`</span> | any value | Response data - can be any type: string, array, object, number, etc. |
| <span v-pre>`apiResponse.statusCode`</span> | text | <span v-pre>HTTP status of the answer: a number, or an expression such as {{ get('found') ? 200 : 404 }} (default: 200, or 500 with success: false)</span> |
| <span v-pre>`apiResponse.success`</span> | text | <span v-pre>true, false, or an expression, such as {{ get('valid') }}</span> |

### approval

| Key | Holds | What it does |
| :--- | :--- | :--- |
| <span v-pre>`approval`</span> | group of keys | The step waits until a person says yes. |
| <span v-pre>`approval.message`</span> | text | What the person reads. It can have expressions. |
| <span v-pre>`approval.name`</span> | text | Name of the approval, such as deploy-prod. A step with approval must have one. |
| <span v-pre>`approval.timeout`</span> | text | How long the step waits, such as 15m. |
| <span v-pre>`approval.when`</span> | text | Expression. The step asks only when it is true. |

### chat

| Key | Holds | What it does |
| :--- | :--- | :--- |
| <span v-pre>`chat`</span> | group of keys | Asks a model. get('STEP').message.content has the reply. |
| <span v-pre>`chat.context`</span> | group of keys | What the model sees: prompt, history, files, examples. |
| <span v-pre>`chat.context.contextLength`</span> | text | The context of the model in tokens: what the prompt, the history and the answer share. A local model (file, gguf, ollama) starts with this size. auto (or omitted) is the default size. Values: <span v-pre>`auto`</span>. |
| <span v-pre>`chat.context.fewShot`</span> | group of keys | Examples of a question and the answer you want. |
| <span v-pre>`chat.context.fewShot.embeddingBackend`</span> | text | Backend of the embedding model. |
| <span v-pre>`chat.context.fewShot.embeddingModel`</span> | text | Embedding model that finds the examples most like the prompt. |
| <span v-pre>`chat.context.fewShot.examples`</span> | list of groups of keys | The examples: a user message, then an assistant message, and so on. |
| <span v-pre>`chat.context.fewShot.examples[].cacheControl`</span> | text | ephemeral: the provider keeps this message (Anthropic). Values: <span v-pre>`ephemeral`</span>. |
| <span v-pre>`chat.context.fewShot.examples[].name`</span> | text | Name of the speaker. |
| <span v-pre>`chat.context.fewShot.examples[].prompt`</span> | text | Required. The text of the message. |
| <span v-pre>`chat.context.fewShot.examples[].role`</span> | text | Required. user for the question, assistant for the answer. Values: <span v-pre>`user`</span>, <span v-pre>`assistant`</span>. |
| <span v-pre>`chat.context.fewShot.from`</span> | text | An expression that gives more examples: records with the fields prompt and answer, such as the rows of a CSV file. |
| <span v-pre>`chat.context.fewShot.maxTokens`</span> | number | The most tokens for examples. |
| <span v-pre>`chat.context.fewShot.selectK`</span> | number | Sends only this many examples: those that are most like the prompt. |
| <span v-pre>`chat.context.files`</span> | list of text | <span v-pre>Pictures and other files for the model, as paths or {{ get('file', 'filepath') }}.</span> |
| <span v-pre>`chat.context.goTemplate`</span> | true or false | true: the prompt is a Go template, with the values of promptVars. |
| <span v-pre>`chat.context.messages`</span> | text | <span v-pre>Earlier messages of the conversation: a list of role and content, often {{ get('history') }}.</span> |
| <span v-pre>`chat.context.prompt`</span> | text | <span v-pre>What to ask the model. It can have expressions: {{ get('q') }}.</span> |
| <span v-pre>`chat.context.promptVars`</span> | names of your own | Values for the names in the prompt and the scenario. |
| <span v-pre>`chat.context.role`</span> | text | Role of the prompt. Default user. Values: <span v-pre>`user`</span>, <span v-pre>`assistant`</span>, <span v-pre>`system`</span>. |
| <span v-pre>`chat.context.scenario`</span> | list of groups of keys | Messages before the prompt, such as instructions with role system. |
| <span v-pre>`chat.context.scenario[].cacheControl`</span> | text | ephemeral: the provider keeps this message (Anthropic). Values: <span v-pre>`ephemeral`</span>. |
| <span v-pre>`chat.context.scenario[].name`</span> | text | Name of the speaker. |
| <span v-pre>`chat.context.scenario[].prompt`</span> | text | Required. The text of the message. |
| <span v-pre>`chat.context.scenario[].role`</span> | text | Required. Who says it: system, user or assistant. Values: <span v-pre>`system`</span>, <span v-pre>`user`</span>, <span v-pre>`assistant`</span>. |
| <span v-pre>`chat.guardrails`</span> | group of keys | Judges that review the answer before it is returned, and the personal data that the model does not get. |
| <span v-pre>`chat.guardrails.judgePreset`</span> | text | Judges that come with kdeps, such as design-review. Use this or judges. Values: <span v-pre>`design-review`</span>. |
| <span v-pre>`chat.guardrails.judges`</span> | list of groups of keys or text | auto picks up to three judges per request. Values: <span v-pre>`auto`</span>. |
| <span v-pre>`chat.guardrails.judges[].allowedTools`</span> | list of text | Tools that the judge can use to check a claim. |
| <span v-pre>`chat.guardrails.judges[].criteria`</span> | text | What a good answer is. A model reads it, and the chat tries again when the judge says no. |
| <span v-pre>`chat.guardrails.judges[].graders`</span> | list of groups of keys | Checks without a model. |
| <span v-pre>`chat.guardrails.judges[].graders[].kind`</span> | text | Required. Kind of check: exact, contains, not_contains, regex, json or expr. Values: <span v-pre>`exact`</span>, <span v-pre>`contains`</span>, <span v-pre>`not_contains`</span>, <span v-pre>`regex`</span>, <span v-pre>`json`</span>, <span v-pre>`expr`</span>. |
| <span v-pre>`chat.guardrails.judges[].graders[].pattern`</span> | text | The text, regular expression or expression to check with. |
| <span v-pre>`chat.guardrails.judges[].maxRounds`</span> | number | The most times that the judge can use tools. |
| <span v-pre>`chat.guardrails.judges[].name`</span> | text | Required. Name of the judge. |
| <span v-pre>`chat.guardrails.mask`</span> | true or false or list of text or group of keys | Hide personal data from the model. It gets placeholders such as [EMAIL_1], and kdeps puts the values back in the answer. true hides every kind that kdeps finds; a list names the kinds. |
| <span v-pre>`chat.guardrails.mask.kinds`</span> | list of text | The kinds of personal data to hide, such as email, phone, card and iban. With no kinds, kdeps hides every kind that it knows. |
| <span v-pre>`chat.guardrails.mask.patterns`</span> | names of your own | Regular expressions, by the name of their placeholder in capital letters. |
| <span v-pre>`chat.guardrails.mask.words`</span> | list of text | <span v-pre>Exact texts to hide, such as "{{ get('name') }}". An expression can give one text or a list.</span> |
| <span v-pre>`chat.harness`</span> | group of keys | System sections, prompt mode, and output format. |
| <span v-pre>`chat.harness.chainOfThought`</span> | true or false | true: asks the model to think step by step. |
| <span v-pre>`chat.harness.output`</span> | group of keys | The form of the answer: JSON, or one that a parser cleans up. |
| <span v-pre>`chat.harness.output.choices`</span> | names of your own or list of text or text | The labels that the answer must be one of, such as the categories of a message: label: what it means. Also a list of labels, or an expression that gives them. The output is {choice: LABEL}. |
| <span v-pre>`chat.harness.output.cite`</span> | text or list or group of keys | Answers the prompt, a question, from your own texts and says which sentence has the answer. The output is {answer, found, sources, check}. Give the texts, such as the output of a search step, or a map. |
| <span v-pre>`chat.harness.output.cite.from`</span> | text or list | The texts: the output of embedding, vector_store, search_local or load_document, or a list of texts. Without it, the answer comes from context.files. |
| <span v-pre>`chat.harness.output.cite.notFound`</span> | text | The answer when the texts do not have one. |
| <span v-pre>`chat.harness.output.cite.note`</span> | text | More about the texts or the answer, for the model. |
| <span v-pre>`chat.harness.output.collect`</span> | group of keys | Collects the details that an agent needs from a person, such as the name, the date and the phone number of a booking, from one message or from more. kdeps keeps what is known, checks it, and says what to ask next. The output is {status, complete, values, question, field, told, other, missing, problems}. |
| <span v-pre>`chat.harness.output.collect.change`</span> | text | With confirm: the question after a no. |
| <span v-pre>`chat.harness.output.collect.confirm`</span> | text | true: asks the person if all is right before it is complete. Or write the question, which can use values.NAME. |
| <span v-pre>`chat.harness.output.collect.fields`</span> | names of your own | Required. The details in the order of the questions. Each is name: what it is, or name: with the keys below. |
| <span v-pre>`chat.harness.output.collect.fields.*.ask`</span> | text | The question for this field. |
| <span v-pre>`chat.harness.output.collect.fields.*.check`</span> | text | An expression that is true for a good value. It can use value, and values.NAME for the other fields. |
| <span v-pre>`chat.harness.output.collect.fields.*.country`</span> | text | The country of a phone number with no country code, such as NL. |
| <span v-pre>`chat.harness.output.collect.fields.*.description`</span> | text | What the field is. The model reads it. |
| <span v-pre>`chat.harness.output.collect.fields.*.enum`</span> | list of text | The only values that are good. |
| <span v-pre>`chat.harness.output.collect.fields.*.max`</span> | text | The highest number, or the last date or time, such as in 3 months. |
| <span v-pre>`chat.harness.output.collect.fields.*.message`</span> | text | What the person reads when the value is not good. The default says what is wrong, in English. |
| <span v-pre>`chat.harness.output.collect.fields.*.min`</span> | text | The lowest number, or the first date or time, such as today. |
| <span v-pre>`chat.harness.output.collect.fields.*.optional`</span> | true or false | true: the details are complete without this field. With ask, the person gets the question one time. |
| <span v-pre>`chat.harness.output.collect.fields.*.pattern`</span> | text | A regular expression that a text must match. |
| <span v-pre>`chat.harness.output.collect.fields.*.type`</span> | text | What the value must be. The default is text. Values: <span v-pre>`text`</span>, <span v-pre>`string`</span>, <span v-pre>`integer`</span>, <span v-pre>`number`</span>, <span v-pre>`boolean`</span>, <span v-pre>`date`</span>, <span v-pre>`time`</span>, <span v-pre>`email`</span>, <span v-pre>`phone`</span>, <span v-pre>`url`</span>, <span v-pre>`iban`</span>. |
| <span v-pre>`chat.harness.output.collect.have`</span> | names of your own or text | What the agent knows already: a record with names of fields. The person gets no question about these. |
| <span v-pre>`chat.harness.output.collect.session`</span> | text | Names the conversation, for a bot: the id of the chat. Without it, kdeps uses the HTTP session of the caller. |
| <span v-pre>`chat.harness.output.collect.stop`</span> | list of text | The messages that end the conversation. The default is cancel and stop. |
| <span v-pre>`chat.harness.output.correct`</span> | text or group of keys | Corrects the mistakes in the prompt, a text or a file, and nothing else: kdeps takes over only changes that are corrections. Write true, the language, or a mapping with more settings. The output is {text, changes: [{before, after, in}], check: [{before, after, in, reason}]}. |
| <span v-pre>`chat.harness.output.correct.format`</span> | text | The format of the prompt, when kdeps does not see it: text, markdown, html, json, yaml, po, properties, strings, android, srt or vtt. |
| <span v-pre>`chat.harness.output.correct.keep`</span> | list of text or text | Names and words that are right as they are. |
| <span v-pre>`chat.harness.output.correct.language`</span> | text | The language of the text, such as nl or en-GB. kdeps sees most languages by itself. With en-GB or en-US, the spelling of the other one is a mistake. |
| <span v-pre>`chat.harness.output.correct.note`</span> | text | More for the model, such as a rule of the house style. |
| <span v-pre>`chat.harness.output.extract`</span> | group of keys | Takes data out of the document in the prompt or in files, such as the number, the date, the total and the lines of an invoice. kdeps looks up each value in the document, reads the numbers and dates, and adds up the totals. The output is {complete, values, words, missing, check}. |
| <span v-pre>`chat.harness.output.extract.dates`</span> | text | How to read 03/04/2027 when nothing in the document shows it: dmy (day first) or mdy (month first). |
| <span v-pre>`chat.harness.output.extract.fields`</span> | names of your own | Required. The values to take out. Each is name: what it is, or name: with the keys below. |
| <span v-pre>`chat.harness.output.extract.fields.*.check`</span> | text | An expression that is true for a good value. It can use value, and values.NAME for the other fields. |
| <span v-pre>`chat.harness.output.extract.fields.*.country`</span> | text | The country of a phone number with no country code, such as NL. |
| <span v-pre>`chat.harness.output.extract.fields.*.description`</span> | text | What the field is. The model reads it. |
| <span v-pre>`chat.harness.output.extract.fields.*.enum`</span> | list of text | The only values that are good. |
| <span v-pre>`chat.harness.output.extract.fields.*.fields`</span> | names of your own | The columns of a table: the value is a list with a record for each row. |
| <span v-pre>`chat.harness.output.extract.fields.*.fields.*.check`</span> | text | An expression that is true for a good value. It can use value, and values.NAME for the other fields. |
| <span v-pre>`chat.harness.output.extract.fields.*.fields.*.country`</span> | text | The country of a phone number with no country code, such as NL. |
| <span v-pre>`chat.harness.output.extract.fields.*.fields.*.description`</span> | text | What the field is. The model reads it. |
| <span v-pre>`chat.harness.output.extract.fields.*.fields.*.enum`</span> | list of text | The only values that are good. |
| <span v-pre>`chat.harness.output.extract.fields.*.fields.*.max`</span> | text | The highest number, or the last date or time, such as today. |
| <span v-pre>`chat.harness.output.extract.fields.*.fields.*.message`</span> | text | The reason in check when check: is not true. |
| <span v-pre>`chat.harness.output.extract.fields.*.fields.*.min`</span> | text | The lowest number, or the first date or time. |
| <span v-pre>`chat.harness.output.extract.fields.*.fields.*.optional`</span> | true or false | true: it is no problem when the document does not have it. |
| <span v-pre>`chat.harness.output.extract.fields.*.fields.*.ownWords`</span> | true or false | true: the model writes this value itself, such as a summary. Without it, a value must be in the document. |
| <span v-pre>`chat.harness.output.extract.fields.*.fields.*.pattern`</span> | text | A regular expression that a text must match. |
| <span v-pre>`chat.harness.output.extract.fields.*.fields.*.type`</span> | text | What the value must be. The default is text. Values: <span v-pre>`text`</span>, <span v-pre>`string`</span>, <span v-pre>`integer`</span>, <span v-pre>`number`</span>, <span v-pre>`boolean`</span>, <span v-pre>`date`</span>, <span v-pre>`time`</span>, <span v-pre>`email`</span>, <span v-pre>`phone`</span>, <span v-pre>`url`</span>, <span v-pre>`iban`</span>. |
| <span v-pre>`chat.harness.output.extract.fields.*.many`</span> | true or false | true: a list of all the values that the document has. |
| <span v-pre>`chat.harness.output.extract.fields.*.max`</span> | text | The highest number, or the last date or time, such as today. |
| <span v-pre>`chat.harness.output.extract.fields.*.message`</span> | text | The reason in check when check: is not true. |
| <span v-pre>`chat.harness.output.extract.fields.*.min`</span> | text | The lowest number, or the first date or time. |
| <span v-pre>`chat.harness.output.extract.fields.*.optional`</span> | true or false | true: it is no problem when the document does not have it. |
| <span v-pre>`chat.harness.output.extract.fields.*.ownWords`</span> | true or false | true: the model writes this value itself, such as a summary. Without it, a value must be in the document. |
| <span v-pre>`chat.harness.output.extract.fields.*.pattern`</span> | text | A regular expression that a text must match. |
| <span v-pre>`chat.harness.output.extract.fields.*.type`</span> | text | What the value must be. The default is text. Values: <span v-pre>`text`</span>, <span v-pre>`string`</span>, <span v-pre>`integer`</span>, <span v-pre>`number`</span>, <span v-pre>`boolean`</span>, <span v-pre>`date`</span>, <span v-pre>`time`</span>, <span v-pre>`email`</span>, <span v-pre>`phone`</span>, <span v-pre>`url`</span>, <span v-pre>`iban`</span>. |
| <span v-pre>`chat.harness.output.extract.note`</span> | text | More about the documents, for the model. |
| <span v-pre>`chat.harness.output.extract.rules`</span> | list | Expressions that are true for good values, such as values.due >= values.date. |
| <span v-pre>`chat.harness.output.extract.rules[].check`</span> | text | Required. The expression. It can use values.NAME. |
| <span v-pre>`chat.harness.output.extract.rules[].message`</span> | text | The reason in check when it is not true. |
| <span v-pre>`chat.harness.output.extract.totals`</span> | names of your own | Amounts that add up: total: subtotal + vat. For a column of a table: subtotal: lines.amount. |
| <span v-pre>`chat.harness.output.json`</span> | true or false | true: the answer is JSON. |
| <span v-pre>`chat.harness.output.keys`</span> | list of text | Keys that the JSON must have. |
| <span v-pre>`chat.harness.output.many`</span> | true or false | With choices: the answer can have more than one label, or none. The output is {choices: [LABEL, ...]}. |
| <span v-pre>`chat.harness.output.match`</span> | group of keys | Finds for each text, such as a line of a bank statement or an order, the entry of another list that is the same thing in other words. kdeps takes the entries that are most alike, and the model chooses one of them, or none. The prompt says what the two lists are. The output is {items: [{match, alike, closest, check}], left, matched, total, check}, and each item has the fields of its record too. |
| <span v-pre>`chat.harness.output.match.field`</span> | text or list of text | The field of a record that has the text, or a list of fields. The default is the field with the longest texts. |
| <span v-pre>`chat.harness.output.match.from`</span> | text or list | Required. <span v-pre>The texts: a list of texts or records, such as "{{ fromCSV(file('payments.csv')) }}", or one text.</span> |
| <span v-pre>`chat.harness.output.match.once`</span> | true or false | true: each entry of to goes to one text at most, the most alike one. The others choose again. The default is false. |
| <span v-pre>`chat.harness.output.match.same`</span> | text or list of text or names of your own | Fields that must have the same value: a name, a list of names, or {amount: total} when the field amount has the name total in to. kdeps compares them, and the model sees only the entries that fit. |
| <span v-pre>`chat.harness.output.match.shortlist`</span> | number | How many entries the model chooses from for each text. The default is 10. |
| <span v-pre>`chat.harness.output.match.to`</span> | text or list | Required. <span v-pre>The list to find them in: texts or records, such as "{{ fromCSV(file('customers.csv')) }}".</span> |
| <span v-pre>`chat.harness.output.match.toField`</span> | text or list of text | The field of an entry that has its text, or a list of fields, such as [name, city]. The default is the field with the longest texts. |
| <span v-pre>`chat.harness.output.parser`</span> | text | Cleans up the answer, such as simple (no spaces around it) or boolean. |
| <span v-pre>`chat.harness.output.query`</span> | text or list of text or group of keys | Answers the prompt, a question, from tables: files, records or a database. The model writes a query that only reads, and kdeps runs it, so the numbers are exact. The output is {answer, found, query, columns, rows, count, more, tries, check}. Write the path of a file, a list of paths, or a map. |
| <span v-pre>`chat.harness.output.query.about`</span> | names of your own | What a column means, in your words: amount: in euros, without VAT. A key can also be orders.amount. |
| <span v-pre>`chat.harness.output.query.connection`</span> | text | The name of a database: one of databases in workflow.yaml, or of sql_connections in config.yaml. |
| <span v-pre>`chat.harness.output.query.dates`</span> | text | dmy (day first) or mdy (month first), for a file with dates such as 03/04/2026 that do not show it. |
| <span v-pre>`chat.harness.output.query.examples`</span> | list of groups of keys | Questions with the query that answers them. |
| <span v-pre>`chat.harness.output.query.examples[].query`</span> | text | Required. The query that answers it. |
| <span v-pre>`chat.harness.output.query.examples[].question`</span> | text | Required. A question. |
| <span v-pre>`chat.harness.output.query.files`</span> | text or list of text | CSV, TSV, Excel, ODS, JSON, YAML or XML files. Each file or sheet is a table with its name. |
| <span v-pre>`chat.harness.output.query.from`</span> | names of your own | <span v-pre>Records of the workflow, by the name of the table: orders: "{{ get('orders') }}".</span> |
| <span v-pre>`chat.harness.output.query.hide`</span> | text or list of text | Columns that a query may not read, such as email or customers.email. The model does not see their names. |
| <span v-pre>`chat.harness.output.query.notFound`</span> | text | The answer when the tables do not have one. |
| <span v-pre>`chat.harness.output.query.note`</span> | text | More about the tables for the model, such as: revenue counts only paid orders. |
| <span v-pre>`chat.harness.output.query.onlyRows`</span> | true or false | true: only the rows, with no answer in words. The model then does not see the rows. |
| <span v-pre>`chat.harness.output.query.rows`</span> | number | The most rows in the output. The default is 100. |
| <span v-pre>`chat.harness.output.query.tables`</span> | text or list of text | The tables that a query may read. The default is all of them. |
| <span v-pre>`chat.harness.output.query.tries`</span> | number | How many queries the model may write, when one has an error. The default is 3. |
| <span v-pre>`chat.harness.output.schema`</span> | names of your own | JSON Schema of the answer. |
| <span v-pre>`chat.harness.output.score`</span> | group of keys | Gives texts, such as leads, offers or applications, a score from 0 to 100 on your criteria, and puts the best first. The model chooses a level for each criterion and copies the words that show it, and kdeps does the math. The prompt says what the texts are. The output is {items: [{rank, score, levels, quotes, out, check}], total, check}, and each item has the fields of its record too. |
| <span v-pre>`chat.harness.output.score.criteria`</span> | names of your own | Required. What to look at. Each is name: what it is about, with the levels no, partly and yes, or name: with the keys below. |
| <span v-pre>`chat.harness.output.score.criteria.*.about`</span> | text | What to look at. The model reads it. |
| <span v-pre>`chat.harness.output.score.criteria.*.best`</span> | text | With number: low, high, or the number that gets all points. |
| <span v-pre>`chat.harness.output.score.criteria.*.levels`</span> | names of your own | What a text can have, and the points for each: {no date: 0, this year: 1, this month: 2}. The default is no, partly and yes. |
| <span v-pre>`chat.harness.output.score.criteria.*.must`</span> | true or false | true: an item with the lowest level has the score 0, and the name of the criterion is in out. |
| <span v-pre>`chat.harness.output.score.criteria.*.number`</span> | text | A field of the record with a number, such as price. kdeps compares the numbers, and the model does not see them. |
| <span v-pre>`chat.harness.output.score.criteria.*.weight`</span> | number | How much it counts. The default is 1. With 0 it is in the output and does not count. |
| <span v-pre>`chat.harness.output.score.criteria.*.worst`</span> | number | With number and a number in best: the number that gets no points. |
| <span v-pre>`chat.harness.output.score.field`</span> | text or list of text | The field of a record that the model reads, or a list of fields. The default is the field with the longest texts. |
| <span v-pre>`chat.harness.output.score.from`</span> | text or list | Required. <span v-pre>The texts: a list of texts or records, such as "{{ fromCSV(file('leads.csv')) }}", or one text.</span> |
| <span v-pre>`chat.harness.output.score.quotes`</span> | true or false | false: no words of the text that show each level. The answers are shorter and faster then. The default is true. |
| <span v-pre>`chat.harness.output.summary`</span> | text or group of keys | Finds the most important points of the text in the prompt, in from, or in context.files. The model chooses sentences of the text, and writes each point from only those. kdeps checks the numbers. Write true, the number of points, or a mapping with settings. The output is {points: [{text, said, source, place}], text, check: [{text, reason}]}. |
| <span v-pre>`chat.harness.output.summary.from`</span> | text or list or names of your own | <span v-pre>The text, such as "{{ file('report.txt') }}", the documents of load_document, or a list of texts. The prompt then says what matters to the reader. Without it, the prompt is the text.</span> |
| <span v-pre>`chat.harness.output.summary.language`</span> | text | The language to write in, such as nl. The default is the language of the text. |
| <span v-pre>`chat.harness.output.summary.note`</span> | text | More for the model, such as who reads the summary. |
| <span v-pre>`chat.harness.output.summary.points`</span> | text | How many points, from 1 to 30. The default depends on the length of the text. |
| <span v-pre>`chat.harness.output.tasks`</span> | true or false or group of keys | Finds who does what before when, and what was decided, in the meeting, the email thread or the chat in the prompt. kdeps works out the days, and checks that the names and the dates are in the text. Write true, or a mapping with settings. The output is {tasks: [{what, who, due, when, said, time}], decisions: [{what, said, time}], people, check: [{what, reason}]}. |
| <span v-pre>`chat.harness.output.tasks.date`</span> | text | The day of the meeting, such as 2027-01-04, for words such as tomorrow and Friday. Without it, kdeps takes the day of each email or message, else today. |
| <span v-pre>`chat.harness.output.tasks.language`</span> | text | The language to write in, such as nl. The default is the language of the text. |
| <span v-pre>`chat.harness.output.tasks.note`</span> | text | More for the model, such as what the meeting is about. |
| <span v-pre>`chat.harness.output.tasks.people`</span> | list of text or text | Names that can get a task and do not speak in the text. |
| <span v-pre>`chat.harness.output.themes`</span> | text or group of keys | Finds what a list of comments, reviews or answers is about. The model names the themes and sorts each comment, and kdeps counts them, so the numbers are exact. The prompt says what you want to know. The output is {themes: [{name, about, count, share, new, quotes}], items, total, other, empty, check}. Write an expression with the comments, or a map. |
| <span v-pre>`chat.harness.output.themes.field`</span> | text | The field of a record that has the comment. The default is the field with the longest texts. |
| <span v-pre>`chat.harness.output.themes.from`</span> | text or list | Required. <span v-pre>The comments: a list of texts, or records with a text, such as "{{ fromCSV(file('comments.csv')) }}".</span> |
| <span v-pre>`chat.harness.output.themes.known`</span> | text or list or names of your own | Themes that you have already: name: what it is about, a list of names, or the themes of an earlier run. The model looks for others in the comments that fit none of them. |
| <span v-pre>`chat.harness.output.themes.language`</span> | text | The language of the names of the themes, such as nl or German. The default is that of the comments. |
| <span v-pre>`chat.harness.output.themes.least`</span> | number | The fewest comments of a new theme. The default is 2. |
| <span v-pre>`chat.harness.output.themes.many`</span> | true or false | true: a comment can have more than one theme. Its record then has themes, a list, in place of theme. |
| <span v-pre>`chat.harness.output.themes.most`</span> | number | The most themes. The default is 8. |
| <span v-pre>`chat.harness.output.themes.note`</span> | text | More about the comments for the model, such as: they are about our app for bus tickets. |
| <span v-pre>`chat.harness.output.themes.onlyKnown`</span> | true or false | true: only the themes of known, with no new ones. |
| <span v-pre>`chat.harness.output.themes.quotes`</span> | number | How many comments to show for each theme. The default is 3. |
| <span v-pre>`chat.harness.output.themes.sample`</span> | number | The most comments to read, from all parts of the list. The default is all of them. |
| <span v-pre>`chat.harness.output.translate`</span> | text or group of keys | Translates the prompt, a text or a file: Markdown, HTML, JSON, YAML, .po, .properties, .strings, strings.xml of Android, subtitles. Only the texts go to the model. Write the language, or a mapping with more settings. The output is {translation, language, translated, reused, check}. |
| <span v-pre>`chat.harness.output.translate.format`</span> | text | The format of the prompt, when kdeps does not see it: text, markdown, html, json, yaml, po, properties, strings, android, srt or vtt. |
| <span v-pre>`chat.harness.output.translate.from`</span> | text | The language of the prompt. The model sees it by itself. |
| <span v-pre>`chat.harness.output.translate.glossary`</span> | names of your own or list or text | Words with the translation that they must get, or rows with the fields term and translation. |
| <span v-pre>`chat.harness.output.translate.have`</span> | text | The translated file that is there already. Only the texts that it lacks go to the model. |
| <span v-pre>`chat.harness.output.translate.haveFrom`</span> | text | The source at the time of have. A text that changed since then gets a new translation. |
| <span v-pre>`chat.harness.output.translate.keep`</span> | list of text or text | Names that stay as they are. |
| <span v-pre>`chat.harness.output.translate.note`</span> | text | What the translator must know, such as what the app is and how formal the texts are. |
| <span v-pre>`chat.harness.output.translate.to`</span> | text | Required. The language of the translation: a code such as nl or pt-BR, or a name. |
| <span v-pre>`chat.harness.output.votes`</span> | number | With choices: ask the model this many times. The label with the most votes wins, and the output has confidence, its share of the votes. |
| <span v-pre>`chat.harness.output.write`</span> | text or group of keys | Writes a text that keeps to rules: a length, words to use and to avoid, and no numbers that the facts do not have. kdeps checks each text, and asks for a new one when it breaks a rule. The output is {text, ok, check, characters, words, tries, versions}. Write the most that the text may have, such as 160 characters, true, or a map. |
| <span v-pre>`chat.harness.output.write.avoid`</span> | text or list | Words that must not be in the text. With a * at the end it is the start of a word: cheap* also finds cheaper. |
| <span v-pre>`chat.harness.output.write.emoji`</span> | true or false | true: the text may have emoji. The default takes them out. |
| <span v-pre>`chat.harness.output.write.from`</span> | text or list or names of your own | The facts for the text: a text, a record or a list. Without it, the facts are in the prompt and the files. |
| <span v-pre>`chat.harness.output.write.language`</span> | text | The language of the text: a code such as nl, or a name. The default is the language of the prompt. |
| <span v-pre>`chat.harness.output.write.like`</span> | text or list | Texts that have the style that you want. |
| <span v-pre>`chat.harness.output.write.markdown`</span> | true or false | true: the text may have Markdown. The default takes it out. |
| <span v-pre>`chat.harness.output.write.max`</span> | text or list of text | The most that the text may have: a number of characters, words, sentences or paragraphs, such as 160 characters. A list has one for each. |
| <span v-pre>`chat.harness.output.write.min`</span> | text or list of text | The least that the text must have, such as 80 words. |
| <span v-pre>`chat.harness.output.write.note`</span> | text | More for the model, such as the tone, the reader and the language. |
| <span v-pre>`chat.harness.output.write.ownNumbers`</span> | true or false | true: the text may have numbers that the facts and the prompt do not have, such as in a story. |
| <span v-pre>`chat.harness.output.write.rules`</span> | list | Expressions that are true for a good text. They know text. |
| <span v-pre>`chat.harness.output.write.rules[].check`</span> | text | Required. An expression that is true for a good text. |
| <span v-pre>`chat.harness.output.write.rules[].message`</span> | text | What is wrong when it is not true. The model reads it too. |
| <span v-pre>`chat.harness.output.write.sentenceWords`</span> | number | The most words of one sentence, for a text that is easy to read. |
| <span v-pre>`chat.harness.output.write.tries`</span> | number | How many times the model may write a text, when it breaks a rule. The default is 4. |
| <span v-pre>`chat.harness.output.write.use`</span> | text or list | Words, names or amounts that must be in the text. An empty one asks for nothing. |
| <span v-pre>`chat.harness.output.write.versions`</span> | number | How many texts to write that differ from each other. |
| <span v-pre>`chat.harness.promptMode`</span> | text | How the harness sections go on requests after the first: full (default), summary, or auto. Values: <span v-pre>`auto`</span>, <span v-pre>`full`</span>, <span v-pre>`summary`</span>. |
| <span v-pre>`chat.harness.sections`</span> | list of text | Instructions that come with kdeps to add to the system prompt, such as accuracy or honesty. |
| <span v-pre>`chat.loop`</span> | group of keys or true or false | Run this chat as the kdeps agent loop: built-in tools over many rounds, compaction, and a conversation stored per session id. true runs it with the defaults, a mapping sets its rules, false (or omitted) makes one model call. |
| <span v-pre>`chat.loop.compact`</span> | text | <span v-pre>An expression such as {{ get('compact') }}. A request for which it is true makes the stored conversation of session shorter and runs no turn: kdeps replaces the older turns with a summary and keeps the last ones. The reply is the summary, and it is empty when the conversation is too short. Needs session.</span> |
| <span v-pre>`chat.loop.keep`</span> | text | How long a conversation of session stays after its last message, such as 30d or 12h. kdeps then deletes it. Omitted: it stays until you delete it. |
| <span v-pre>`chat.loop.maxRounds`</span> | number | Tool rounds per request. 0 uses the agent default. |
| <span v-pre>`chat.loop.memory`</span> | true or false | Long-term memory of the project: facts, decisions and results that outlive the conversation. One memory for every caller. Omitted: on when tools names a memory tool or kdeps runs with --memory. |
| <span v-pre>`chat.loop.session`</span> | text | <span v-pre>Conversation id, usually an expression such as {{ get('session') }}. Requests with the same id continue one stored conversation.</span> |
| <span v-pre>`chat.loop.subagents`</span> | group of keys | What the subagents of this loop may do, and how many run at the same time. |
| <span v-pre>`chat.loop.subagents.maxRounds`</span> | number | Tool rounds of one subagent. 0 follows an event: subagent-max-rounds (20) for read-only, agent-max-rounds (200) for all. |
| <span v-pre>`chat.loop.subagents.parallel`</span> | number | How many subagents run at the same time. 0 follows the parallel event (4). |
| <span v-pre>`chat.loop.subagents.tools`</span> | text | read-only (default): a subagent reads and reports. all: it has every tool of this loop, so it can change files and run commands. Values: <span v-pre>`read-only`</span>, <span v-pre>`all`</span>. |
| <span v-pre>`chat.loop.subagents.workers`</span> | list of text | With tools: all. Addresses of kdeps worker on other computers, such as http://192.168.1.60:8200. The subagents run there. Set KDEPS_WORKER_KEY to the key of the workers. |
| <span v-pre>`chat.loop.subagents.workspace`</span> | text | With tools: all. copy (default): each subagent works in its own copy of the git repository, and its changes come back when it is done. shared: all of them work in one folder at the same time. Values: <span v-pre>`copy`</span>, <span v-pre>`shared`</span>. |
| <span v-pre>`chat.loop.tools`</span> | list of text | Built-in tools the loop may call (read_file, edit_file, bash_exec, ...). Empty offers every built-in tool. none offers no tools: the loop only keeps the conversation. Values: <span v-pre>`none`</span>. |
| <span v-pre>`chat.model`</span> | group of keys | Which model answers and how it samples. |
| <span v-pre>`chat.model.anthropicBetaHeaders`</span> | list of text | Beta features of the Anthropic API to turn on. |
| <span v-pre>`chat.model.anthropicExtendedOutput`</span> | true or false | true: answers of up to 128K tokens (Anthropic). |
| <span v-pre>`chat.model.backend`</span> | text | LLM backend name (openai, anthropic, ollama, file, ...) or "system" to follow the machine config. Usually left unset. |
| <span v-pre>`chat.model.cache`</span> | text | How long to keep an answer, such as 1h or 7d. The same request to the same model then gets the same answer, with no model call. |
| <span v-pre>`chat.model.candidateCount`</span> | number | How many answers the model writes (Google). |
| <span v-pre>`chat.model.contextSize`</span> | number | Another name for context.contextLength. |
| <span v-pre>`chat.model.frequencyPenalty`</span> | number | Makes words that were used often less likely (-2 to 2). |
| <span v-pre>`chat.model.googleCachedContent`</span> | text | Name of cached content of Google AI, such as cachedContents/xyz123. |
| <span v-pre>`chat.model.googleCloudLocation`</span> | text | Region of Vertex AI, such as us-central1. |
| <span v-pre>`chat.model.googleCloudProject`</span> | text | Google Cloud project, to use Vertex AI. |
| <span v-pre>`chat.model.googleCredentialsFile`</span> | text | File with the service account of Google Cloud. |
| <span v-pre>`chat.model.googleCredentialsJSON`</span> | text | Service account of Google Cloud as JSON. Take it from env() or secret(). |
| <span v-pre>`chat.model.googleHarmThreshold`</span> | number | What Google AI blocks: 1 low and above, 2 medium and above, 3 only high, 4 nothing. |
| <span v-pre>`chat.model.maxLength`</span> | number | The most tokens that the answer has (local models). |
| <span v-pre>`chat.model.maxTokens`</span> | number | The most tokens that the answer can have. |
| <span v-pre>`chat.model.minLength`</span> | number | The least tokens that the answer has (local models). |
| <span v-pre>`chat.model.n`</span> | number | How many answers the model writes (OpenAI). |
| <span v-pre>`chat.model.name`</span> | text | Model id, "router" / "auto-router" to delegate to the router, or "system" to follow the machine config (~/.kdeps/config.yaml). Empty behaves like "system". |
| <span v-pre>`chat.model.ollamaKeepAlive`</span> | text | How long Ollama keeps the model in memory: 5m, 0 (not at all) or -1 (always). |
| <span v-pre>`chat.model.ollamaNumCtx`</span> | number | Another name for chat.context.contextLength. |
| <span v-pre>`chat.model.ollamaPullModel`</span> | true or false | true: Ollama downloads the model when it does not have it. |
| <span v-pre>`chat.model.ollamaPullTimeout`</span> | text | How long that download can take, such as 10m. |
| <span v-pre>`chat.model.ollamaThink`</span> | true or false | true: lets an Ollama model think before it answers. |
| <span v-pre>`chat.model.openAILegacyMaxTokens`</span> | true or false | true: sends max_tokens, for older servers with the OpenAI API. |
| <span v-pre>`chat.model.openAIWebSearch`</span> | true or false | true: the model can search the web at OpenAI, when it can. |
| <span v-pre>`chat.model.presencePenalty`</span> | number | Makes words that were used at all less likely (-2 to 2). |
| <span v-pre>`chat.model.promptCaching`</span> | true or false | true: the provider keeps the system prompt, which makes the next request cheaper (Anthropic). |
| <span v-pre>`chat.model.repetitionPenalty`</span> | number | Makes repeated text less likely (local models). |
| <span v-pre>`chat.model.retries`</span> | text | Retries after a transient failure (rate limit, 5xx, dropped connection). auto (or omitted) uses the chat-retries event; 0 turns retrying off. Values: <span v-pre>`auto`</span>. |
| <span v-pre>`chat.model.seed`</span> | number | The same number gives the same answer again, when the model can. |
| <span v-pre>`chat.model.stopWords`</span> | list of text | Texts that end the answer. |
| <span v-pre>`chat.model.streaming`</span> | true or false | true: sends the answer while the model writes it. |
| <span v-pre>`chat.model.subagent`</span> | text | The model of the helpers that the subagent tool starts: a model id, free, or current (this chat's model). Without it, llm.subagent of ~/.kdeps/config.yaml counts. |
| <span v-pre>`chat.model.temperature`</span> | number | How much the answers vary: 0 is the same each time, 1 varies a lot. |
| <span v-pre>`chat.model.thinking`</span> | group of keys | Lets a model think before it answers, when it can. |
| <span v-pre>`chat.model.thinking.budgetTokens`</span> | number | The most tokens for thinking. Counts before mode. |
| <span v-pre>`chat.model.thinking.interleaveThinking`</span> | true or false | true: the model also thinks between calls of tools (Anthropic). |
| <span v-pre>`chat.model.thinking.mode`</span> | text | How much it thinks: none, low, medium, high or auto. Values: <span v-pre>`none`</span>, <span v-pre>`minimal`</span>, <span v-pre>`low`</span>, <span v-pre>`medium`</span>, <span v-pre>`high`</span>, <span v-pre>`xhigh`</span>, <span v-pre>`auto`</span>. |
| <span v-pre>`chat.model.thinking.returnOutput`</span> | true or false | true: the result has the text of the thinking. |
| <span v-pre>`chat.model.thinking.streamThinking`</span> | true or false | true: sends the text of the thinking while the model writes it. |
| <span v-pre>`chat.model.timeout`</span> | text | How long the model can take, such as 2m. |
| <span v-pre>`chat.model.topK`</span> | number | The model picks from this many of the likeliest words (local models and Gemini). |
| <span v-pre>`chat.model.topP`</span> | number | The model picks from the likeliest words that together have this chance (0 to 1). Use this or temperature. |
| <span v-pre>`chat.model.useCache`</span> | true or false | true: the same request gets the same answer again until kdeps stops. For development. See also cache. |
| <span v-pre>`chat.rag`</span> | group of keys | Knowledge and retrieved context. |
| <span v-pre>`chat.rag.chunk`</span> | group of keys | Cuts a long text in parts and asks the model about each part. |
| <span v-pre>`chat.rag.chunk.combine`</span> | text | true asks the model for one final answer from the answers to all parts. A text says how to do that. |
| <span v-pre>`chat.rag.chunk.overlap`</span> | number | How much of a part is also in the next one. |
| <span v-pre>`chat.rag.chunk.size`</span> | number | Length of a part. |
| <span v-pre>`chat.rag.chunk.splitter`</span> | text | Where to cut: recursive (default), token or markdown. Values: <span v-pre>`recursive`</span>, <span v-pre>`token`</span>, <span v-pre>`markdown`</span>. |
| <span v-pre>`chat.rag.chunk.text`</span> | text | The long text to split. The model gets context.prompt with each part of it. Without size, a part fits the context of the model. |
| <span v-pre>`chat.rag.knowledge`</span> | true or false | Add the knowledge vault notes related to this prompt (default true when the vault has a graph); false skips recall for this call |
| <span v-pre>`chat.rag.noteText`</span> | true or false | Also add the text of the recalled notes, within the token budget of recall (knowledge.recall.budget_tokens). Default false: the model gets their names and summaries |
| <span v-pre>`chat.rag.retriever`</span> | group of keys | Texts for the model to answer from. |
| <span v-pre>`chat.rag.retriever.maxTokens`</span> | number | The most tokens for the texts. |
| <span v-pre>`chat.rag.retriever.passages`</span> | list of text | <span v-pre>The texts: a list, often {{ output('search') }}.</span> |
| <span v-pre>`chat.rag.retriever.topK`</span> | number | Sends only this many texts: those that fit the prompt best. |
| <span v-pre>`chat.repo`</span> | list of text | GitHub repositories for this chat: user/repo, user/repo/path, a github.com URL, each with an optional @branch, @tag or @commit. Their skills join tools.skills; one without skills adds its README.md to the system prompt. |
| <span v-pre>`chat.tools`</span> | group of keys | Tools the model may call. |
| <span v-pre>`chat.tools.choice`</span> | text | auto (default), none, required (the model must use one), or the name of the tool it must use. Values: <span v-pre>`auto`</span>, <span v-pre>`none`</span>, <span v-pre>`required`</span>. |
| <span v-pre>`chat.tools.components`</span> | list of text | Components that the model can use as tools. |
| <span v-pre>`chat.tools.list`</span> | list of groups of keys or text | auto offers every built-in kdeps tool a workflow chat can call. Values: <span v-pre>`auto`</span>. |
| <span v-pre>`chat.tools.list[].a2a`</span> | group of keys | The A2A agent that runs the tool: server or url. |
| <span v-pre>`chat.tools.list[].a2a.args`</span> | list | Arguments of the command. |
| <span v-pre>`chat.tools.list[].a2a.env`</span> | names of your own | Environment variables of the command. |
| <span v-pre>`chat.tools.list[].a2a.headers`</span> | names of your own | Headers for that agent, such as Authorization. |
| <span v-pre>`chat.tools.list[].a2a.server`</span> | text | Command that starts the agent, such as kdeps. |
| <span v-pre>`chat.tools.list[].a2a.url`</span> | text | Address of an agent on the network, such as https://host/a2a. |
| <span v-pre>`chat.tools.list[].description`</span> | text | The model reads this to decide when to call the tool. |
| <span v-pre>`chat.tools.list[].mcp`</span> | group of keys | The MCP server that runs the tool: server or url. |
| <span v-pre>`chat.tools.list[].mcp.args`</span> | list | Arguments of the command. |
| <span v-pre>`chat.tools.list[].mcp.env`</span> | names of your own | Environment variables of the command. |
| <span v-pre>`chat.tools.list[].mcp.headers`</span> | names of your own | Headers for that server, such as Authorization. |
| <span v-pre>`chat.tools.list[].mcp.server`</span> | text | Command that starts the MCP server, such as npx or uvx. |
| <span v-pre>`chat.tools.list[].mcp.url`</span> | text | Address of an MCP server on the network, such as https://host/mcp. |
| <span v-pre>`chat.tools.list[].name`</span> | text | Required. Unique in this chat: letters, digits, _ and -. |
| <span v-pre>`chat.tools.list[].parameters`</span> | names of your own | The arguments of the tool, by name. |
| <span v-pre>`chat.tools.list[].parameters.*.default`</span> | any value | Value when the model gives none. |
| <span v-pre>`chat.tools.list[].parameters.*.description`</span> | text | What the argument is. The model reads it. |
| <span v-pre>`chat.tools.list[].parameters.*.enum`</span> | list | The values that the model can choose from. |
| <span v-pre>`chat.tools.list[].parameters.*.itemsType`</span> | text | Type of the entries, for type array. Default string. |
| <span v-pre>`chat.tools.list[].parameters.*.required`</span> | true or false | true: the model must give it. |
| <span v-pre>`chat.tools.list[].parameters.*.type`</span> | text | Type of the argument. Values: <span v-pre>`string`</span>, <span v-pre>`number`</span>, <span v-pre>`integer`</span>, <span v-pre>`boolean`</span>, <span v-pre>`object`</span>, <span v-pre>`array`</span>. |
| <span v-pre>`chat.tools.list[].script`</span> | text | The actionId of the resource that runs the tool. |
| <span v-pre>`chat.tools.list[].strict`</span> | true or false | true: the provider makes sure that arguments fit the parameters. |
| <span v-pre>`chat.tools.maxRounds`</span> | text | auto (or omitted) uses the chat-max-rounds event. Values: <span v-pre>`auto`</span>. |
| <span v-pre>`chat.tools.skills`</span> | list of text | Skill folders, SKILL.md files, or GitHub repositories (user/repo). |

### component

| Key | Holds | What it does |
| :--- | :--- | :--- |
| <span v-pre>`component`</span> | group of keys | Uses a component: one that comes with kdeps, or one in components/. |
| <span v-pre>`component.name`</span> | text | Required. Name of the component to call |
| <span v-pre>`component.version`</span> | text | Pin a specific component version for reproducible builds |
| <span v-pre>`component.with`</span> | names of your own | Input values scoped to the calling resource actionId |

### embedding

| Key | Holds | What it does |
| :--- | :--- | :--- |
| <span v-pre>`embedding`</span> | group of keys | Turns text into numbers (vectors), or keeps texts and searches them. |
| <span v-pre>`embedding.backend`</span> | text | Provider of the embedding model, such as openai, ollama or google. Values: <span v-pre>`openai`</span>, <span v-pre>`ollama`</span>, <span v-pre>`google`</span>, <span v-pre>`cohere`</span>. |
| <span v-pre>`embedding.baseURL`</span> | text | Address of a server with the OpenAI API. |
| <span v-pre>`embedding.collection`</span> | text | Name of the set of texts. |
| <span v-pre>`embedding.dbPath`</span> | text | File of the database. |
| <span v-pre>`embedding.inputs`</span> | list | Texts to turn into vectors, for vectorize. |
| <span v-pre>`embedding.limit`</span> | number | The most results of a search. |
| <span v-pre>`embedding.model`</span> | text | Embedding model, such as text-embedding-3-small. |
| <span v-pre>`embedding.operation`</span> | text | index, search, upsert and delete work on stored texts. vectorize and embed_query ask an embedding model. rerank sorts documents. Values: <span v-pre>`index`</span>, <span v-pre>`search`</span>, <span v-pre>`upsert`</span>, <span v-pre>`delete`</span>, <span v-pre>`vectorize`</span>, <span v-pre>`embed_query`</span>, <span v-pre>`rerank`</span>. |
| <span v-pre>`embedding.rerankDocuments`</span> | list | The documents to sort, for rerank. |
| <span v-pre>`embedding.rerankQuery`</span> | text | What to sort the documents by, for rerank. |
| <span v-pre>`embedding.rerankTopN`</span> | number | How many documents to give back. 0 is all. |
| <span v-pre>`embedding.source`</span> | text | File or address that the text comes from. A search gives it back with the text. |
| <span v-pre>`embedding.text`</span> | text | The text to store, or to search for. |

### exec

| Key | Holds | What it does |
| :--- | :--- | :--- |
| <span v-pre>`exec`</span> | group of keys | Runs a command in the shell. get('STEP') has what it prints. |
| <span v-pre>`exec.args`</span> | list of text | Arguments. With them, the command runs without a shell. |
| <span v-pre>`exec.command`</span> | text | The command. |
| <span v-pre>`exec.env`</span> | names of your own | Environment variables |
| <span v-pre>`exec.timeout`</span> | text | How long the command can take, such as 30s. |
| <span v-pre>`exec.workingDir`</span> | text | Working directory for command execution |

### flow

| Key | Holds | What it does |
| :--- | :--- | :--- |
| <span v-pre>`flow`</span> | group of keys | DAG wiring: dependencies, iteration, loop, and error handling. |
| <span v-pre>`flow.items`</span> | list of text | Runs the step one time for each entry. get('current') reads the entry. |
| <span v-pre>`flow.loop`</span> | group of keys | Loop iteration config. Repeats the resource body while the optional 'while' expression is true (or indefinitely up to maxIterations when 'while' is omitted). Add 'every' for a fixed inter-iteration delay or 'at' for scheduled fire times. |
| <span v-pre>`flow.loop.at`</span> | list of text | Array of specific dates/times to fire the loop body. Supported formats: RFC3339 ('2026-03-15T10:00:00Z'), time-of-day ('10:00' or '10:00:00'), or date ('2026-03-15'). Mutually exclusive with 'every'. |
| <span v-pre>`flow.loop.every`</span> | text | Optional inter-iteration delay (e.g. '1s', '500ms', '2m', '1h30m'). Mutually exclusive with 'at'. |
| <span v-pre>`flow.loop.maxIterations`</span> | number | Safety cap on the number of iterations (default: 1000). |
| <span v-pre>`flow.loop.while`</span> | text | Optional boolean expression evaluated before each iteration. Loop continues while truthy. When omitted, the loop runs until maxIterations (default 1000) or until all 'at' entries are consumed. |
| <span v-pre>`flow.onError`</span> | group of keys | Error handling configuration for the resource |
| <span v-pre>`flow.onError.action`</span> | text | Action to take when an error occurs: continue (proceed with fallback), fail (stop execution), retry (retry with backoff) Values: <span v-pre>`continue`</span>, <span v-pre>`fail`</span>, <span v-pre>`retry`</span>. |
| <span v-pre>`flow.onError.backoff`</span> | number | Multiply the delay after each failed attempt (2: 1s, 2s, 4s) |
| <span v-pre>`flow.onError.expr`</span> | list | Expressions to execute when an error occurs (has access to 'error' object) |
| <span v-pre>`flow.onError.fallback`</span> | any value | Fallback value to use when error occurs and action is 'continue' |
| <span v-pre>`flow.onError.jitter`</span> | true or false | Wait a random time between half the delay and the delay |
| <span v-pre>`flow.onError.maxDelay`</span> | text | Cap for the delay that backoff grows |
| <span v-pre>`flow.onError.maxRetries`</span> | number | Total number of attempts, the first one included, so 3 is 2 retries (only for action: retry) |
| <span v-pre>`flow.onError.retryDelay`</span> | text | Delay between retry attempts (e.g., '1s', '500ms') |
| <span v-pre>`flow.onError.when`</span> | list | Conditions for when to apply this error handler (has access to 'error' object) |
| <span v-pre>`flow.parallel`</span> | true or false or number | The step can run at the same time as other steps, and its items at the same time as each other. true: as many items at once as the parallel event allows (4). A number: that many items at once. |
| <span v-pre>`flow.requires`</span> | list of text | actionIds of the steps that must run before this one. |
| <span v-pre>`flow.resume`</span> | text | For a step with items: keeps the result of each item on disk as soon as it is done, so that a run that stopped goes on from there. true: until a run completes. A time, such as 30d: also after that, so that the next run does only new, changed and failed items. |

### httpClient

| Key | Holds | What it does |
| :--- | :--- | :--- |
| <span v-pre>`httpClient`</span> | group of keys | Sends an HTTP request. get('STEP') has statusCode, headers and body. |
| <span v-pre>`httpClient.accountName`</span> | text | Account of ~/.kdeps/config.yaml (identity.accounts) to log in with. |
| <span v-pre>`httpClient.cache`</span> | group of keys | Keeps the answer for the next request that is the same. |
| <span v-pre>`httpClient.cache.key`</span> | text | Name of the kept answer. Default: made from the request. |
| <span v-pre>`httpClient.cache.ttl`</span> | text | How long the answer is kept, such as 1h. Left out: until kdeps stops. |
| <span v-pre>`httpClient.connectionName`</span> | text | Connection of ~/.kdeps/config.yaml (http_connections) with the login and proxy. |
| <span v-pre>`httpClient.data`</span> | any value | Body of the request: JSON, or a form when the Content-Type header says so. |
| <span v-pre>`httpClient.failOnError`</span> | true or false | true: an answer other than 2xx, or no answer, is an error of the step. |
| <span v-pre>`httpClient.files`</span> | names of your own | Files to upload in a form: name of the field and path of the file. The entries of data are the other fields. |
| <span v-pre>`httpClient.followRedirects`</span> | true or false | false: does not follow a redirect. |
| <span v-pre>`httpClient.headers`</span> | names of your own | Headers of the request. |
| <span v-pre>`httpClient.method`</span> | text | HTTP method. Default GET. Values: <span v-pre>`GET`</span>, <span v-pre>`POST`</span>, <span v-pre>`PUT`</span>, <span v-pre>`DELETE`</span>, <span v-pre>`PATCH`</span>. |
| <span v-pre>`httpClient.pages`</span> | true or false or number or group of keys | Gets every page of a list that the API gives in pages; data is then one list of all items. true finds the list and the next page by the usual names; a number is the most pages. |
| <span v-pre>`httpClient.pages.by`</span> | text | What param counts when there is no next Values: <span v-pre>`page`</span>, <span v-pre>`offset`</span>. |
| <span v-pre>`httpClient.pages.items`</span> | text | Path of the list in each response, such as data.items |
| <span v-pre>`httpClient.pages.max`</span> | number | The most pages. Default 100 |
| <span v-pre>`httpClient.pages.maxItems`</span> | number | Stops when the list has this many items |
| <span v-pre>`httpClient.pages.more`</span> | text | Path of the value that is true while more pages exist |
| <span v-pre>`httpClient.pages.next`</span> | text | Path of the value that leads to the next page: its address, a cursor or a page number |
| <span v-pre>`httpClient.pages.param`</span> | text | Query parameter that takes the value of next; without next, the parameter that counts pages or items |
| <span v-pre>`httpClient.pages.wait`</span> | text | Pause between two pages, such as 500ms |
| <span v-pre>`httpClient.query`</span> | names of your own | Query parameters added to url; kdeps encodes the values |
| <span v-pre>`httpClient.retry`</span> | group of keys | Tries again when the request fails. |
| <span v-pre>`httpClient.retry.backoff`</span> | text | Time before the next try, such as 1s. |
| <span v-pre>`httpClient.retry.maxAttempts`</span> | number | How many times in all, the first one included. |
| <span v-pre>`httpClient.retry.maxBackoff`</span> | text | The most time between two tries. |
| <span v-pre>`httpClient.retry.retryOn`</span> | list | HTTP statuses to try again for, such as 429 and 503. |
| <span v-pre>`httpClient.saveTo`</span> | text | Path of a file for the body of the answer. |
| <span v-pre>`httpClient.timeout`</span> | text | How long the request can take, such as 30s. |
| <span v-pre>`httpClient.tls`</span> | group of keys | Certificates of the request. |
| <span v-pre>`httpClient.tls.caFile`</span> | text | Certificate of the authority that signed the one of the server. |
| <span v-pre>`httpClient.tls.certFile`</span> | text | Your certificate, for a server that asks for one. |
| <span v-pre>`httpClient.tls.insecureSkipVerify`</span> | true or false | true: does not check the certificate of the server. Only for a test. |
| <span v-pre>`httpClient.tls.keyFile`</span> | text | Private key of that certificate. |
| <span v-pre>`httpClient.url`</span> | text | Address of the request. |

### loader

| Key | Holds | What it does |
| :--- | :--- | :--- |
| <span v-pre>`loader`</span> | group of keys | Reads a file, page or folder as text. get('STEP') has the documents. |
| <span v-pre>`loader.chunkOverlap`</span> | number | How much of a part is also in the next one. |
| <span v-pre>`loader.chunkSize`</span> | number | Cuts each document in parts of this length. |
| <span v-pre>`loader.chunkSplitter`</span> | text | Where to cut: recursive, token or markdown. Values: <span v-pre>`recursive`</span>, <span v-pre>`token`</span>, <span v-pre>`markdown`</span>. |
| <span v-pre>`loader.columns`</span> | list | Columns to read, for csv. Left out: all. |
| <span v-pre>`loader.password`</span> | text | Password, for pdf. |
| <span v-pre>`loader.records`</span> | text | Where the records of a JSON, XML, YAML or TOML file are, such as orders. A document for each. |
| <span v-pre>`loader.sections`</span> | true or false | true gives a document for each heading of a Markdown or HTML file. |
| <span v-pre>`loader.source`</span> | text | Path of the file or folder, or address of the page. |
| <span v-pre>`loader.type`</span> | text | text (default), markdown, pdf, html, csv or directory. Values: <span v-pre>`text`</span>, <span v-pre>`markdown`</span>, <span v-pre>`pdf`</span>, <span v-pre>`html`</span>, <span v-pre>`csv`</span>, <span v-pre>`directory`</span>. |

### python

| Key | Holds | What it does |
| :--- | :--- | :--- |
| <span v-pre>`python`</span> | group of keys | Runs a Python script. get('STEP') has what it prints. |
| <span v-pre>`python.args`</span> | list of text | Arguments of the script (sys.argv). |
| <span v-pre>`python.env`</span> | names of your own | Environment variables for the script (values are expressions); use for secrets instead of args |
| <span v-pre>`python.script`</span> | text | The script itself. |
| <span v-pre>`python.scriptFile`</span> | text | Path of a file with the script. Use this or script. |
| <span v-pre>`python.stdin`</span> | text | Text that the script reads from sys.stdin. Use it for data too large for args. |
| <span v-pre>`python.timeout`</span> | text | How long the script can take, such as 60s. |
| <span v-pre>`python.venvName`</span> | text | Custom virtual environment name for Python environment isolation |

### searchLocal

| Key | Holds | What it does |
| :--- | :--- | :--- |
| <span v-pre>`searchLocal`</span> | group of keys | Searches the files of a folder. get('STEP') has the results. |
| <span v-pre>`searchLocal.fuzzy`</span> | true or false | true: also finds words with a typing error. Needs index. |
| <span v-pre>`searchLocal.glob`</span> | text | Only files with such a name, for example *.md. |
| <span v-pre>`searchLocal.graphBoost`</span> | true or false | true: puts files higher that a good result links to. Needs index. |
| <span v-pre>`searchLocal.index`</span> | true or false | true: keeps an index and sorts the results, the best first. |
| <span v-pre>`searchLocal.indexDBPath`</span> | text | File of the index. Default: in ~/.kdeps. |
| <span v-pre>`searchLocal.limit`</span> | number | The most results. 0 is no limit. |
| <span v-pre>`searchLocal.maxDistance`</span> | number | How many letters can be different, for fuzzy. Default 2. |
| <span v-pre>`searchLocal.path`</span> | text | The folder. |
| <span v-pre>`searchLocal.query`</span> | text | What to search for. |

### validations

| Key | Holds | What it does |
| :--- | :--- | :--- |
| <span v-pre>`validations`</span> | group of keys | Request validations: allowed methods/routes, required fields, rules and checks. |
| <span v-pre>`validations.check`</span> | list | AND logic: all must be true or error is returned |
| <span v-pre>`validations.error`</span> | group of keys | Error returned when check conditions fail |
| <span v-pre>`validations.error.code`</span> | number | HTTP status of the answer when a check fails, such as 400. |
| <span v-pre>`validations.error.message`</span> | text | Message of the answer when a check fails. |
| <span v-pre>`validations.expr`</span> | list of text | Custom expression-based validation rules (bare scalar strings) |
| <span v-pre>`validations.fields`</span> | names of your own | Alias for rules: map of field name to rule config |
| <span v-pre>`validations.fields.*.accept`</span> | list of text | For type: file, the kinds of files that the field takes: endings such as .pdf, and media types such as image/*. |
| <span v-pre>`validations.fields.*.description`</span> | text | What the field is for. A model that has the route as a tool reads this. |
| <span v-pre>`validations.fields.*.enum`</span> | list | The values that are allowed. |
| <span v-pre>`validations.fields.*.field`</span> | text | Name of the input that the rule is about. |
| <span v-pre>`validations.fields.*.max`</span> | number | The highest number. |
| <span v-pre>`validations.fields.*.maxItems`</span> | number | The most entries that the list can have. |
| <span v-pre>`validations.fields.*.maxLength`</span> | number | The most characters that the text can have. |
| <span v-pre>`validations.fields.*.maximum`</span> | number | Another name for max. |
| <span v-pre>`validations.fields.*.message`</span> | text | Message of the answer when the value is wrong. |
| <span v-pre>`validations.fields.*.min`</span> | number | The lowest number. |
| <span v-pre>`validations.fields.*.minItems`</span> | number | The least entries that the list can have. |
| <span v-pre>`validations.fields.*.minLength`</span> | number | The least characters that the text can have. |
| <span v-pre>`validations.fields.*.minimum`</span> | number | Another name for min. |
| <span v-pre>`validations.fields.*.pattern`</span> | text | Regular expression that the text must match. |
| <span v-pre>`validations.fields.*.type`</span> | text | Type of the value. Values: <span v-pre>`string`</span>, <span v-pre>`integer`</span>, <span v-pre>`number`</span>, <span v-pre>`boolean`</span>, <span v-pre>`array`</span>, <span v-pre>`object`</span>, <span v-pre>`email`</span>, <span v-pre>`url`</span>, <span v-pre>`uuid`</span>, <span v-pre>`date`</span>, <span v-pre>`phone`</span>, <span v-pre>`iban`</span>, <span v-pre>`file`</span>. |
| <span v-pre>`validations.headers`</span> | list of text | The request headers that the step can read. Others are left out. |
| <span v-pre>`validations.methods`</span> | list of text | The step runs only for these HTTP methods. |
| <span v-pre>`validations.params`</span> | list of text | The query parameters that the step can read. Others are left out. |
| <span v-pre>`validations.properties`</span> | names of your own | Alias for rules: map of field name to rule config |
| <span v-pre>`validations.properties.*.accept`</span> | list of text | For type: file, the kinds of files that the field takes: endings such as .pdf, and media types such as image/*. |
| <span v-pre>`validations.properties.*.description`</span> | text | What the field is for. A model that has the route as a tool reads this. |
| <span v-pre>`validations.properties.*.enum`</span> | list | The values that are allowed. |
| <span v-pre>`validations.properties.*.field`</span> | text | Name of the input that the rule is about. |
| <span v-pre>`validations.properties.*.max`</span> | number | The highest number. |
| <span v-pre>`validations.properties.*.maxItems`</span> | number | The most entries that the list can have. |
| <span v-pre>`validations.properties.*.maxLength`</span> | number | The most characters that the text can have. |
| <span v-pre>`validations.properties.*.maximum`</span> | number | Another name for max. |
| <span v-pre>`validations.properties.*.message`</span> | text | Message of the answer when the value is wrong. |
| <span v-pre>`validations.properties.*.min`</span> | number | The lowest number. |
| <span v-pre>`validations.properties.*.minItems`</span> | number | The least entries that the list can have. |
| <span v-pre>`validations.properties.*.minLength`</span> | number | The least characters that the text can have. |
| <span v-pre>`validations.properties.*.minimum`</span> | number | Another name for min. |
| <span v-pre>`validations.properties.*.pattern`</span> | text | Regular expression that the text must match. |
| <span v-pre>`validations.properties.*.type`</span> | text | Type of the value. Values: <span v-pre>`string`</span>, <span v-pre>`integer`</span>, <span v-pre>`number`</span>, <span v-pre>`boolean`</span>, <span v-pre>`array`</span>, <span v-pre>`object`</span>, <span v-pre>`email`</span>, <span v-pre>`url`</span>, <span v-pre>`uuid`</span>, <span v-pre>`date`</span>, <span v-pre>`phone`</span>, <span v-pre>`iban`</span>, <span v-pre>`file`</span>. |
| <span v-pre>`validations.required`</span> | list of text | List of required field names |
| <span v-pre>`validations.routes`</span> | list of text | The step runs only for these paths of deploy.apiServer.routes. |
| <span v-pre>`validations.rules`</span> | list of groups of keys | Field-specific validation rules |
| <span v-pre>`validations.rules[].accept`</span> | list of text | For type: file, the kinds of files that the field takes: endings such as .pdf, and media types such as image/*. |
| <span v-pre>`validations.rules[].description`</span> | text | What the field is for. A model that has the route as a tool reads this. |
| <span v-pre>`validations.rules[].enum`</span> | list | The values that are allowed. |
| <span v-pre>`validations.rules[].field`</span> | text | Name of the input that the rule is about. |
| <span v-pre>`validations.rules[].max`</span> | number | The highest number. |
| <span v-pre>`validations.rules[].maxItems`</span> | number | The most entries that the list can have. |
| <span v-pre>`validations.rules[].maxLength`</span> | number | The most characters that the text can have. |
| <span v-pre>`validations.rules[].maximum`</span> | number | Another name for max. |
| <span v-pre>`validations.rules[].message`</span> | text | Message of the answer when the value is wrong. |
| <span v-pre>`validations.rules[].min`</span> | number | The lowest number. |
| <span v-pre>`validations.rules[].minItems`</span> | number | The least entries that the list can have. |
| <span v-pre>`validations.rules[].minLength`</span> | number | The least characters that the text can have. |
| <span v-pre>`validations.rules[].minimum`</span> | number | Another name for min. |
| <span v-pre>`validations.rules[].pattern`</span> | text | Regular expression that the text must match. |
| <span v-pre>`validations.rules[].type`</span> | text | Type of the value. Values: <span v-pre>`string`</span>, <span v-pre>`integer`</span>, <span v-pre>`number`</span>, <span v-pre>`boolean`</span>, <span v-pre>`array`</span>, <span v-pre>`object`</span>, <span v-pre>`email`</span>, <span v-pre>`url`</span>, <span v-pre>`uuid`</span>, <span v-pre>`date`</span>, <span v-pre>`phone`</span>, <span v-pre>`iban`</span>, <span v-pre>`file`</span>. |
| <span v-pre>`validations.skip`</span> | list | OR logic: any true condition skips the resource |

### vectorStore

| Key | Holds | What it does |
| :--- | :--- | :--- |
| <span v-pre>`vectorStore`</span> | group of keys | Stores documents in a vector database and finds the ones that fit a question. |
| <span v-pre>`vectorStore.apiKey`</span> | text | Key of the database. Take it from env() or secret(). |
| <span v-pre>`vectorStore.collection`</span> | text | Name of the collection, index or table. |
| <span v-pre>`vectorStore.documents`</span> | list of groups of keys | The documents to store, for add_documents. |
| <span v-pre>`vectorStore.documents[].content`</span> | text | Text of the document. |
| <span v-pre>`vectorStore.documents[].metadata`</span> | names of your own | Values of your own that a search gives back with the document. |
| <span v-pre>`vectorStore.embedBackend`</span> | text | Provider of the embedding model. |
| <span v-pre>`vectorStore.embedBaseURL`</span> | text | Address of a server with that model. |
| <span v-pre>`vectorStore.embedModel`</span> | text | Embedding model that turns the text into vectors. |
| <span v-pre>`vectorStore.operation`</span> | text | add_documents or similarity_search. Values: <span v-pre>`add_documents`</span>, <span v-pre>`similarity_search`</span>. |
| <span v-pre>`vectorStore.provider`</span> | text | The database. Default qdrant. Values: <span v-pre>`qdrant`</span>, <span v-pre>`chroma`</span>, <span v-pre>`pinecone`</span>, <span v-pre>`weaviate`</span>, <span v-pre>`pgvector`</span>, <span v-pre>`postgres`</span>, <span v-pre>`mysql`</span>, <span v-pre>`mariadb`</span>, <span v-pre>`dolt`</span>, <span v-pre>`mongodb`</span>, <span v-pre>`redis`</span>, <span v-pre>`opensearch`</span>, <span v-pre>`elasticsearch`</span>, <span v-pre>`azureaisearch`</span>, <span v-pre>`alloydb`</span>, <span v-pre>`cloudsql`</span>. |
| <span v-pre>`vectorStore.query`</span> | text | The question, for similarity_search. |
| <span v-pre>`vectorStore.topK`</span> | number | How many documents a search gives back. Default 5. |
| <span v-pre>`vectorStore.url`</span> | text | Address of the database. |

## workflow.yaml

workflow.yaml.

| Key | Holds | What it does |
| :--- | :--- | :--- |
| <span v-pre>`apiVersion`</span> | text | Required. The version of the file format: kdeps.io/v1. Values: <span v-pre>`kdeps.io/v1`</span>. |
| <span v-pre>`kdeps`</span> | text | The oldest kdeps that can run this project, such as >=3.42.0. An older one stops and says so. |
| <span v-pre>`kind`</span> | text | Required. Workflow: this file is an agent. Values: <span v-pre>`Workflow`</span>. |
| <span v-pre>`resources`</span> | list of steps | Steps written in this file. A project can also have each step in a file of its own in resources/. |

### databases (workflow)

| Key | Holds | What it does |
| :--- | :--- | :--- |
| <span v-pre>`databases`</span> | names of your own | SQLite databases that belong to the project, by the connectionName that its sql steps use. kdeps makes the file and runs the setup files. KDEPS_SQL_CONNECTIONS_&lt;NAME>_CONNECTION in the environment puts another database in its place. |
| <span v-pre>`databases.*.file`</span> | text | Path of the database file, from the folder of the workflow. Default: data/NAME.db. |
| <span v-pre>`databases.*.setup`</span> | text or list of text | SQL files that make the tables, or a folder of them (in the order of their names). Each file runs once for a database. |

### deploy (workflow)

| Key | Holds | What it does |
| :--- | :--- | :--- |
| <span v-pre>`deploy`</span> | group of keys | How the workflow is served: servers, TLS, input sources, and runtime. |
| <span v-pre>`deploy.alerts`</span> | group of keys | When a failure of this workflow is worth a message. Where the message goes is a setting of the computer that runs it: KDEPS_ALERT_TO. |
| <span v-pre>`deploy.alerts.after`</span> | number | How many runs in a row fail before the message. Default: 1. |
| <span v-pre>`deploy.alerts.remind`</span> | text | How long a failure goes on before one more message, such as 12h or 2d. Default: 24h. |
| <span v-pre>`deploy.allowedHosts`</span> | list of text | The only hosts that the workflow connects to: api.example.com, *.example.com, 10.0.0.0/8, or local for the local network. This computer is always allowed, and [] allows nothing else. Leave it out for no limit. The steps that run your code (python, exec) are not limited. |
| <span v-pre>`deploy.apiServer`</span> | group of keys | HTTP API of the agent: port, routes and limits. |
| <span v-pre>`deploy.apiServer.a2a`</span> | group of keys | Serves the routes as A2A skills, for other agents. |
| <span v-pre>`deploy.apiServer.a2a.path`</span> | text | Path where A2A clients send their requests. Default /a2a. |
| <span v-pre>`deploy.apiServer.cors`</span> | group of keys | Which web pages of other addresses can call the API from a browser. |
| <span v-pre>`deploy.apiServer.cors.allowCredentials`</span> | true or false | true: the browser sends cookies and login data with the request. |
| <span v-pre>`deploy.apiServer.cors.allowHeaders`</span> | list | Request headers that such a page can send. |
| <span v-pre>`deploy.apiServer.cors.allowMethods`</span> | list | HTTP methods that such a page can use. |
| <span v-pre>`deploy.apiServer.cors.allowOrigins`</span> | list | Addresses of the pages that can call the API, such as https://app.example.com. |
| <span v-pre>`deploy.apiServer.cors.exposeHeaders`</span> | list | Response headers that such a page can read. |
| <span v-pre>`deploy.apiServer.cors.maxAge`</span> | text | How long a browser remembers the answer of a CORS check, such as 24h. |
| <span v-pre>`deploy.apiServer.feedback`</span> | true or false | People can say if an answer was good. kdeps feedback shows what they said. |
| <span v-pre>`deploy.apiServer.hostIp`</span> | text | Address to listen on. Default 0.0.0.0: every network interface. 127.0.0.1 is this machine only. |
| <span v-pre>`deploy.apiServer.idempotency`</span> | group of keys | A request that repeats an Idempotency-Key gets the first result, and the workflow does not run again. |
| <span v-pre>`deploy.apiServer.idempotency.header`</span> | text | Request header with the key. Default Idempotency-Key. |
| <span v-pre>`deploy.apiServer.idempotency.key`</span> | text | Only for deploy.input.listen. A route takes its key from header. |
| <span v-pre>`deploy.apiServer.idempotency.ttl`</span> | text | How long kdeps keeps a key and its result, such as 24h. |
| <span v-pre>`deploy.apiServer.maxBodyBytes`</span> | number | Size of the largest request body, in bytes. Default 10485760 (10 MB). |
| <span v-pre>`deploy.apiServer.maxConcurrent`</span> | number | The most requests at the same time. The next one gets status 503. Default: no limit. |
| <span v-pre>`deploy.apiServer.mcp`</span> | group of keys | Serves the routes as MCP tools, for an assistant such as Claude Desktop. |
| <span v-pre>`deploy.apiServer.mcp.path`</span> | text | Path where MCP clients send their requests. Default /mcp. |
| <span v-pre>`deploy.apiServer.portNum`</span> | number | Port of the server. Default 16395. |
| <span v-pre>`deploy.apiServer.rateLimit`</span> | group of keys | How many requests each caller can send. Default 600 a minute. |
| <span v-pre>`deploy.apiServer.rateLimit.burst`</span> | number | The most requests that a caller can send at once. Default: the value of requestsPerMinute. |
| <span v-pre>`deploy.apiServer.rateLimit.requestsPerMinute`</span> | number | Requests a minute for each caller: a client name of api_clients, else an IP address. 0 is no limit. |
| <span v-pre>`deploy.apiServer.routes`</span> | list of groups of keys | The paths that the API answers. A step can limit itself to some of them with validations.routes. |
| <span v-pre>`deploy.apiServer.routes[].background`</span> | true or false | true: the route answers 202 at once with the address of the run, and the workflow goes on. For work that takes minutes: GET that address for the state and the result. |
| <span v-pre>`deploy.apiServer.routes[].description`</span> | text | What the route does. An MCP client shows it for the tool of the route. Default: the description of the workflow. |
| <span v-pre>`deploy.apiServer.routes[].methods`</span> | list of text | HTTP methods of the route: GET, POST, PUT, PATCH, DELETE, OPTIONS, HEAD. |
| <span v-pre>`deploy.apiServer.routes[].path`</span> | text | Required. Path of the route, such as /api/v1/chat. {name} is a path parameter: /users/{id}. |
| <span v-pre>`deploy.apiServer.routes[].public`</span> | true or false | true: the route needs no API token. For a page in a browser, which cannot keep a token secret. |
| <span v-pre>`deploy.apiServer.trustedProxies`</span> | list | IP addresses or ranges (10.0.0.0/8) of proxies whose X-Forwarded-For header kdeps believes. |
| <span v-pre>`deploy.certFile`</span> | text | Certificate of the server (PEM). With keyFile, the server uses HTTPS. |
| <span v-pre>`deploy.input`</span> | group of keys | Where input comes from: the API, a file, a prompt, or events of other systems. |
| <span v-pre>`deploy.input.file`</span> | group of keys | Settings of the source file. |
| <span v-pre>`deploy.input.file.path`</span> | text | File to read when kdeps run gets no input. |
| <span v-pre>`deploy.input.listen`</span> | list of groups of keys | Required. Listeners. Each event that one receives starts a run, and input('key') reads the fields of the event. |
| <span v-pre>`deploy.input.listen[].debounce`</span> | text | Run only the last event of a burst per key; a newer event in the window replaces the held one |
| <span v-pre>`deploy.input.listen[].delay`</span> | text | Hold each event this long before it runs |
| <span v-pre>`deploy.input.listen[].fifo`</span> | group of keys | Required. Reads events from a named pipe. |
| <span v-pre>`deploy.input.listen[].fifo.framing`</span> | text | line (default): each line is an event. json: each JSON value is one. Values: <span v-pre>`line`</span>, <span v-pre>`json`</span>. |
| <span v-pre>`deploy.input.listen[].fifo.path`</span> | text | Required. Path of the pipe. kdeps makes it when it does not exist. |
| <span v-pre>`deploy.input.listen[].file`</span> | group of keys | Required. Follows a file as tail -f does. Each new line is an event. |
| <span v-pre>`deploy.input.listen[].file.framing`</span> | text | line (default): each line is an event. json: each JSON value is one. Values: <span v-pre>`line`</span>, <span v-pre>`json`</span>. |
| <span v-pre>`deploy.input.listen[].file.path`</span> | text | Required. Path of the file. |
| <span v-pre>`deploy.input.listen[].folder`</span> | group of keys | Required. Looks in a folder. Each new or changed file starts a run, and input('path') is the file. |
| <span v-pre>`deploy.input.listen[].folder.every`</span> | text | Time between two looks. Default 2s, at least 1s. |
| <span v-pre>`deploy.input.listen[].folder.first`</span> | text | run (default): the files that are there at the first look start a run too. skip: they do not. Values: <span v-pre>`run`</span>, <span v-pre>`skip`</span>. |
| <span v-pre>`deploy.input.listen[].folder.match`</span> | text or list of text | Names of the files that count, such as *.pdf, or a list of them. Left out: every file. |
| <span v-pre>`deploy.input.listen[].folder.path`</span> | text | Required. The folder, such as /data/inbox or ~/Downloads. |
| <span v-pre>`deploy.input.listen[].folder.subfolders`</span> | true or false | true: also looks in the folders below path. |
| <span v-pre>`deploy.input.listen[].id`</span> | text | Name of the listener in the logs. Default: the name of listener. |
| <span v-pre>`deploy.input.listen[].idempotency`</span> | group of keys | Runs each event one time, also when the sender sends it again. |
| <span v-pre>`deploy.input.listen[].idempotency.key`</span> | text | <span v-pre>Template over .event that names an event, such as {{.event.event_id}}.</span> |
| <span v-pre>`deploy.input.listen[].idempotency.ttl`</span> | text | How long kdeps remembers a key, such as 24h. |
| <span v-pre>`deploy.input.listen[].key`</span> | text | <span v-pre>Template over .event, such as {{.event.chat.id}}. Events with the same key run in order, others beside each other.</span> |
| <span v-pre>`deploy.input.listen[].later`</span> | group of keys | Required. Runs the jobs that a step or a chat made with later_add, each at its time. Write later: {}. |
| <span v-pre>`deploy.input.listen[].later.tries`</span> | number | How often a job runs that fails. Default 3. |
| <span v-pre>`deploy.input.listen[].listener`</span> | text | Required. A listener that comes with kdeps, such as telegram_updates, email_inbox, google_sheet_rows, github_inbox, slack_events, discord_gateway or whatsapp_webhook. |
| <span v-pre>`deploy.input.listen[].poll`</span> | group of keys | Required. Asks another system for news again and again. Each item of the reply is an event. |
| <span v-pre>`deploy.input.listen[].poll.cursor`</span> | text | <span v-pre>Template over .item that remembers how far kdeps is, such as {{.item.id}}. The next request reads it as .cursor.</span> |
| <span v-pre>`deploy.input.listen[].poll.every`</span> | text | Time between two requests. Default 30s, at least 1s. |
| <span v-pre>`deploy.input.listen[].poll.items`</span> | text | Path of the list in the reply, such as data.items. Left out: the reply itself. |
| <span v-pre>`deploy.input.listen[].poll.start`</span> | text | <span v-pre>Value of .cursor for the first request. {{.now}}: the time of the first start, for a tool that takes a time.</span> |
| <span v-pre>`deploy.input.listen[].poll.tool`</span> | text | Required. Tool that asks, such as http_request or github_get. |
| <span v-pre>`deploy.input.listen[].poll.tries`</span> | number | How often an item runs that fails. Default 1. The next request tries it again, before the items after it. |
| <span v-pre>`deploy.input.listen[].poll.watch`</span> | group of keys | Compares each reply with the last one. Only what is new or changed starts a run. |
| <span v-pre>`deploy.input.listen[].poll.watch.failures`</span> | number | Failed requests in a row that start one run with the error. The next one that works starts one more. Default 0: never. |
| <span v-pre>`deploy.input.listen[].poll.watch.first`</span> | text | skip (default): the first look starts no run. run: it starts one for each thing it finds. Values: <span v-pre>`skip`</span>, <span v-pre>`run`</span>. |
| <span v-pre>`deploy.input.listen[].poll.watch.id`</span> | text | Path to what names an item of a list, such as id. Left out: the whole item. |
| <span v-pre>`deploy.input.listen[].poll.watch.selector`</span> | text | CSS selector, such as .price. Compares the text of these elements of a web page. |
| <span v-pre>`deploy.input.listen[].poll.watch.value`</span> | text | Path to what is compared, such as data.price. Left out: the whole reply; for a list, only new items count. |
| <span v-pre>`deploy.input.listen[].poll.with`</span> | names of your own | Arguments of the tool. Text can use .cursor. |
| <span v-pre>`deploy.input.listen[].schedule`</span> | group of keys | Required. Starts a run at set times. Set at, cron or every. |
| <span v-pre>`deploy.input.listen[].schedule.at`</span> | text or list of text | Required. Time of the day, such as 9:00 or 5pm, or one date with its time, such as 2027-01-05 09:00. Or a list of them. |
| <span v-pre>`deploy.input.listen[].schedule.cron`</span> | text | Required. Minute, hour, day of month, month, day of week: 0 9 * * 1 is Monday at 9. Or @daily, @hourly. |
| <span v-pre>`deploy.input.listen[].schedule.days`</span> | text or list of text | Days for a time in at: monday, mon-fri, weekdays, weekend, a day of the month such as 1, or last. Left out: each day. |
| <span v-pre>`deploy.input.listen[].schedule.event`</span> | names of your own | Values that input('key') reads in each run. |
| <span v-pre>`deploy.input.listen[].schedule.every`</span> | text | Required. Time between two runs, such as 15m. At least 1s. |
| <span v-pre>`deploy.input.listen[].schedule.timezone`</span> | text | Time zone of at and cron, such as Europe/Amsterdam. Default: deploy.runtime.timezone, or that of the machine. |
| <span v-pre>`deploy.input.listen[].ttl`</span> | text | Longest wait in the queue; an event that waits longer does not run (its run is expired) |
| <span v-pre>`deploy.input.listen[].webhook`</span> | group of keys | Required. Receives HTTP POST requests of another system. The body is the event. |
| <span v-pre>`deploy.input.listen[].webhook.addr`</span> | text | Address to listen on. Default :16396. |
| <span v-pre>`deploy.input.listen[].webhook.env`</span> | names of your own | Names for templates (.env.NAME), each with a list of environment variables or secret:NAME entries. The first one with a value counts. |
| <span v-pre>`deploy.input.listen[].webhook.handshake`</span> | text | Template over .event, .body and .headers. When it gives text, kdeps answers with that and starts no run. For a check of the URL. |
| <span v-pre>`deploy.input.listen[].webhook.items`</span> | text | Path of a list in the event, such as orders. Each item starts a run. |
| <span v-pre>`deploy.input.listen[].webhook.path`</span> | text | Required. Path of the URL, such as /hooks/github. |
| <span v-pre>`deploy.input.listen[].webhook.verify`</span> | group of keys | Refuses a request with a wrong signature. |
| <span v-pre>`deploy.input.listen[].webhook.verify.algorithm`</span> | text | sha256 (default) or sha1. Values: <span v-pre>`sha256`</span>, <span v-pre>`sha1`</span>. |
| <span v-pre>`deploy.input.listen[].webhook.verify.encoding`</span> | text | hex (default) or base64. Values: <span v-pre>`hex`</span>, <span v-pre>`base64`</span>. |
| <span v-pre>`deploy.input.listen[].webhook.verify.message`</span> | text | <span v-pre>Template over .body and .headers for the text that is signed. Default {{.body}}.</span> |
| <span v-pre>`deploy.input.listen[].webhook.verify.secret`</span> | list of text | Required. Environment variables or secret:NAME entries with the key of the signature. The first one with a value counts. |
| <span v-pre>`deploy.input.listen[].webhook.verify.signature`</span> | text | Required. Template over .headers for the signature that the request has. |
| <span v-pre>`deploy.input.listen[].webhook.wait`</span> | true or false | true: the answer has the result of the workflow. Default: kdeps answers 202 at once and runs after that. |
| <span v-pre>`deploy.input.listen[].webhook.when`</span> | text | Template over .event, .body, .headers and .env. A request starts a run only when it gives text other than false. |
| <span v-pre>`deploy.input.listen[].websocket`</span> | group of keys | Required. Keeps a websocket connection open and receives events from it. |
| <span v-pre>`deploy.input.listen[].websocket.closeHelp`</span> | names of your own | Text for the log for each close code of the service. |
| <span v-pre>`deploy.input.listen[].websocket.env`</span> | names of your own | Names for templates (.env.NAME), each with a list of environment variables or secret:NAME entries. The first one with a value counts. |
| <span v-pre>`deploy.input.listen[].websocket.headers`</span> | names of your own | Headers of the request that connects. Each value can be a template. |
| <span v-pre>`deploy.input.listen[].websocket.heartbeat`</span> | group of keys | Sends a message again and again to keep the connection open. |
| <span v-pre>`deploy.input.listen[].websocket.heartbeat.every`</span> | text | Time between two messages. A rule can also set it. |
| <span v-pre>`deploy.input.listen[].websocket.heartbeat.send`</span> | text | Required. The message. |
| <span v-pre>`deploy.input.listen[].websocket.on`</span> | list of groups of keys | What to do with a message. kdeps looks at every rule for each message. |
| <span v-pre>`deploy.input.listen[].websocket.on[].emit`</span> | text | The event that starts a run: JSON, or text that input('text') reads. Left out: no run. |
| <span v-pre>`deploy.input.listen[].websocket.on[].every`</span> | text | Sets the time between two heartbeat messages. |
| <span v-pre>`deploy.input.listen[].websocket.on[].reconnect`</span> | true or false | true: closes the connection and opens a new one. |
| <span v-pre>`deploy.input.listen[].websocket.on[].send`</span> | text | Message to send back. |
| <span v-pre>`deploy.input.listen[].websocket.on[].set`</span> | names of your own | Values to keep in .state. |
| <span v-pre>`deploy.input.listen[].websocket.on[].when`</span> | text | Required. Template over .msg. The rule applies when it gives text other than false. |
| <span v-pre>`deploy.input.listen[].websocket.open`</span> | group of keys | Tool that kdeps calls before it connects. Templates read its reply as .open. |
| <span v-pre>`deploy.input.listen[].websocket.open.tool`</span> | text | Required. Name of the tool. |
| <span v-pre>`deploy.input.listen[].websocket.open.with`</span> | names of your own | Arguments of the tool. |
| <span v-pre>`deploy.input.listen[].websocket.send`</span> | list of text | Messages to send after each connect. |
| <span v-pre>`deploy.input.listen[].websocket.url`</span> | text | Required. Address (ws:// or wss://). It can be a template. |
| <span v-pre>`deploy.input.listen[].when`</span> | text | <span v-pre>Template over .event, such as {{eq .event.from "ann@example.com"}}. An event starts a run only when it gives text other than false.</span> |
| <span v-pre>`deploy.input.listen[].with`</span> | names of your own | With listener: changes what its tool asks for, such as folder: Support for email_inbox. |
| <span v-pre>`deploy.input.sources`</span> | list of text | Required. api, file (a file or standard input), or interactive (a prompt in the terminal). Default api. |
| <span v-pre>`deploy.keyFile`</span> | text | Private key of the certificate (PEM). |
| <span v-pre>`deploy.letsEncrypt`</span> | group of keys | Gets and renews an HTTPS certificate for your own domain, free of charge. |
| <span v-pre>`deploy.letsEncrypt.cacheDir`</span> | text | Folder for keys and certificates. Default ~/.kdeps/letsencrypt. |
| <span v-pre>`deploy.letsEncrypt.domain`</span> | text | Your domain, such as api.example.com. It must point to this server. |
| <span v-pre>`deploy.letsEncrypt.domains`</span> | list | More domains for the same certificate. |
| <span v-pre>`deploy.letsEncrypt.email`</span> | text | Address for messages of Let's Encrypt about the certificate. |
| <span v-pre>`deploy.letsEncrypt.httpChallengeAddr`</span> | text | Address where the check of the domain is answered. Default :80. |
| <span v-pre>`deploy.letsEncrypt.staging`</span> | true or false | true: test certificates that browsers do not trust, with no limit on how many. |
| <span v-pre>`deploy.limits`</span> | group of keys | Bounds for each run, for every input. |
| <span v-pre>`deploy.limits.concurrency`</span> | number | Runs at once in one process. Other runs wait. 0: no limit. |
| <span v-pre>`deploy.limits.cost`</span> | group of keys | The most USD that model calls may cost. Each model needs a price (llm.prices in config.yaml). 0: no limit. |
| <span v-pre>`deploy.limits.cost.clientDay`</span> | number | All runs since midnight of one client of the API. |
| <span v-pre>`deploy.limits.cost.day`</span> | number | All runs since midnight, in the timezone of the workflow. |
| <span v-pre>`deploy.limits.cost.month`</span> | number | All runs since the first of the month. |
| <span v-pre>`deploy.limits.cost.run`</span> | number | One run. |
| <span v-pre>`deploy.limits.drain`</span> | text | When kdeps stops, the runs in progress get this Go duration to finish. Default: 60s. |
| <span v-pre>`deploy.limits.timeout`</span> | text | Stop a run after this Go duration, such as 60s. Empty: no limit. |
| <span v-pre>`deploy.limits.tokens`</span> | group of keys | The most tokens (prompt and answer) that model calls may take. A call that would come after it fails. 0: no limit. |
| <span v-pre>`deploy.limits.tokens.clientDay`</span> | number | All runs since midnight of one client of the API. |
| <span v-pre>`deploy.limits.tokens.day`</span> | number | All runs since midnight, in the timezone of the workflow. |
| <span v-pre>`deploy.limits.tokens.month`</span> | number | All runs since the first of the month. |
| <span v-pre>`deploy.limits.tokens.run`</span> | number | One run. |
| <span v-pre>`deploy.runtime`</span> | group of keys | What the steps run in: time zone, Python, system packages, environment variables. |
| <span v-pre>`deploy.runtime.args`</span> | names of your own | Has no effect. Use env. |
| <span v-pre>`deploy.runtime.baseOS`</span> | text | System of the built image: alpine or ubuntu. Values: <span v-pre>`alpine`</span>, <span v-pre>`ubuntu`</span>. |
| <span v-pre>`deploy.runtime.env`</span> | names of your own | Environment variables of the built image. Keep secrets out of this file: use .env or the secrets of the server. |
| <span v-pre>`deploy.runtime.installOllama`</span> | true or false | true: the built image has Ollama. Default: only when a step uses it. |
| <span v-pre>`deploy.runtime.lockFile`</span> | text | Has no effect. Use requirementsFile. |
| <span v-pre>`deploy.runtime.networkPolicy`</span> | true or false | true: kdeps build --to k8s also writes a NetworkPolicy that allows only the ports of the servers. |
| <span v-pre>`deploy.runtime.osPackages`</span> | list | System packages in the built image, such as ffmpeg (apt or apk). |
| <span v-pre>`deploy.runtime.packages`</span> | list | Has no effect. Use osPackages. |
| <span v-pre>`deploy.runtime.pyprojectFile`</span> | text | Has no effect. Use pythonPackages or requirementsFile. |
| <span v-pre>`deploy.runtime.pythonPackages`</span> | list of text | Python packages for the scripts, such as pandas or requests==2.32.0. |
| <span v-pre>`deploy.runtime.pythonVersion`</span> | text | Version of Python, such as 3.12. |
| <span v-pre>`deploy.runtime.repositories`</span> | list | Has no effect. |
| <span v-pre>`deploy.runtime.requirementsFile`</span> | text | File with the Python packages (requirements.txt). |
| <span v-pre>`deploy.runtime.resources`</span> | group of keys | Processor and memory of the container in Kubernetes. |
| <span v-pre>`deploy.runtime.resources.cpuLimit`</span> | text | The most processor that the container can use, such as 2. |
| <span v-pre>`deploy.runtime.resources.cpuRequest`</span> | text | Processor that the container needs, such as 500m. |
| <span v-pre>`deploy.runtime.resources.memoryLimit`</span> | text | The most memory that the container can use, such as 2Gi. |
| <span v-pre>`deploy.runtime.resources.memoryRequest`</span> | text | Memory that the container needs, such as 512Mi. |
| <span v-pre>`deploy.runtime.timezone`</span> | text | Time zone of dates in expressions and of schedules, such as Europe/Amsterdam. |
| <span v-pre>`deploy.runtime.versions`</span> | group of keys | Versions of the programs in the built image. Left out: the newest. |
| <span v-pre>`deploy.runtime.versions.kdeps`</span> | text | Version of kdeps, such as 3.41.0. |
| <span v-pre>`deploy.runtime.versions.ollama`</span> | text | Version of Ollama, such as 0.5.4. |
| <span v-pre>`deploy.runtime.versions.uv`</span> | text | Version of uv, such as 0.6.3. |
| <span v-pre>`deploy.scale`</span> | group of keys | Copies of the workflow in a cluster (kdeps build --to k8s). Default: scale to zero with Knative. |
| <span v-pre>`deploy.scale.engine`</span> | text | Autoscaler for scale to zero: knative (default) or keda (HTTP add-on). Values: <span v-pre>`knative`</span>, <span v-pre>`keda`</span>. |
| <span v-pre>`deploy.scale.idle`</span> | text | Keep the last copy this long after the last request (Go duration). |
| <span v-pre>`deploy.scale.max`</span> | number | Highest copy count. 0: no limit. min equal to max: a fixed count, no autoscaler. |
| <span v-pre>`deploy.scale.min`</span> | number | Lowest copy count. 0: scale to zero; the first request wakes a copy. |
| <span v-pre>`deploy.webServer`</span> | group of keys | Serves a web app or static files beside the API. |
| <span v-pre>`deploy.webServer.hostIp`</span> | text | Address to listen on. 127.0.0.1 is this machine only. |
| <span v-pre>`deploy.webServer.maxBodyBytes`</span> | number | Size of the largest request body, in bytes. Default 10485760 (10 MB). |
| <span v-pre>`deploy.webServer.maxConcurrent`</span> | number | The most requests at the same time. The next one gets status 503. Default: no limit. |
| <span v-pre>`deploy.webServer.permissions`</span> | list | Browser features that the pages can use: camera, microphone, geolocation. Default: none, and the browser refuses all three. |
| <span v-pre>`deploy.webServer.portNum`</span> | number | Port of the web server. |
| <span v-pre>`deploy.webServer.rateLimit`</span> | group of keys | How many requests each caller can send. Default 600 a minute. |
| <span v-pre>`deploy.webServer.rateLimit.burst`</span> | number | The most requests that a caller can send at once. Default: the value of requestsPerMinute. |
| <span v-pre>`deploy.webServer.rateLimit.requestsPerMinute`</span> | number | Requests a minute for each caller: a client name of api_clients, else an IP address. 0 is no limit. |
| <span v-pre>`deploy.webServer.routes`</span> | list of groups of keys | The paths that the web server answers. |
| <span v-pre>`deploy.webServer.routes[].appPort`</span> | number | Port that the program listens on, for serverType app. |
| <span v-pre>`deploy.webServer.routes[].command`</span> | text | Command that starts the program, for serverType app. |
| <span v-pre>`deploy.webServer.routes[].headers`</span> | names of your own | <span v-pre>Headers that kdeps adds to requests for the program. Values can have {{ env('NAME') }}.</span> |
| <span v-pre>`deploy.webServer.routes[].path`</span> | text | Path of the page or app, such as /. |
| <span v-pre>`deploy.webServer.routes[].publicPath`</span> | text | Folder with the files, for serverType static. |
| <span v-pre>`deploy.webServer.routes[].serverType`</span> | text | static: the files of publicPath. app: a program that kdeps starts and passes requests to. Values: <span v-pre>`static`</span>, <span v-pre>`app`</span>. |
| <span v-pre>`deploy.webServer.routes[].spa`</span> | true or false | true: a path that is not a file gets index.html, so that the router of a single page app can show it. |
| <span v-pre>`deploy.webServer.trustedProxies`</span> | list | IP addresses or ranges (10.0.0.0/8) of proxies whose X-Forwarded-For header kdeps believes. |

### evals (workflow)

| Key | Holds | What it does |
| :--- | :--- | :--- |
| <span v-pre>`evals`</span> | list of groups of keys | Eval cases run by kdeps test against the workflow's own router. |
| <span v-pre>`evals[].approve`</span> | true or false | Answers every approval this case meets: true runs the step, false rejects it. Left out, a case that meets an approval fails at once. |
| <span v-pre>`evals[].assert`</span> | group of keys | What the answer must be. |
| <span v-pre>`evals[].assert.approvals`</span> | list of text | The approval names this case asks, in order; [] means none. |
| <span v-pre>`evals[].assert.body`</span> | group of keys | What the body of the answer must have. |
| <span v-pre>`evals[].assert.body.contains`</span> | text | Text that must be in the body. |
| <span v-pre>`evals[].assert.body.equals`</span> | text | The whole body. |
| <span v-pre>`evals[].assert.body.jsonPath`</span> | list of groups of keys | Checks of values in a JSON body, such as $.data.answer. |
| <span v-pre>`evals[].assert.body.jsonPath[].contains`</span> | text | Text that must be in the value. |
| <span v-pre>`evals[].assert.body.jsonPath[].equals`</span> | any value | The value it must have. |
| <span v-pre>`evals[].assert.body.jsonPath[].exists`</span> | true or false | true: the path must exist. false: it must not. |
| <span v-pre>`evals[].assert.body.jsonPath[].matches`</span> | text | A regular expression that the value, as text, has to match. |
| <span v-pre>`evals[].assert.body.jsonPath[].path`</span> | text | Required. JSONPath subset: $, .key, and [n] steps. |
| <span v-pre>`evals[].assert.error`</span> | text | Text of the error that the run of an event or an input must fail with. |
| <span v-pre>`evals[].assert.headers`</span> | names of your own | Headers that the answer must have. |
| <span v-pre>`evals[].assert.status`</span> | number | HTTP status of the answer, such as 200. |
| <span v-pre>`evals[].assert.steps`</span> | names of your own | Steps to look at: actionId -> what the step must have done. |
| <span v-pre>`evals[].assert.steps.*.prompt`</span> | text | Text that the prompt of a chat step must contain, after the expressions. |
| <span v-pre>`evals[].assert.steps.*.ran`</span> | true or false | true: the step ran, or its mock answered. false: it was skipped. |
| <span v-pre>`evals[].assert.steps.*.with`</span> | names of your own | with: values that the component of the step, or params that its agent, must get, after the expressions. A key that is not listed is not compared. |
| <span v-pre>`evals[].env`</span> | names of your own | Environment variables for this case: NAME -> value. A value here wins over the shell and .env. |
| <span v-pre>`evals[].event`</span> | names of your own | Required. Runs the workflow once with this event of a listener, in place of request: input('key') reads its fields. |
| <span v-pre>`evals[].fail`</span> | names of your own | Steps that fail in this case: actionId -> error text. The step does not run, and its onError applies. |
| <span v-pre>`evals[].input`</span> | names of your own | Required. Runs the workflow once with these values, in place of request: for a workflow with no route, such as a prompt or an agent that another agent calls. get('key') and input('key') read them. |
| <span v-pre>`evals[].judgeModel`</span> | group of keys | Model that reviews judges with criteria. |
| <span v-pre>`evals[].judgeModel.backend`</span> | text | Backend of the model of the judges. |
| <span v-pre>`evals[].judgeModel.name`</span> | text | Required. Model of the judges. |
| <span v-pre>`evals[].judges`</span> | list of groups of keys | Judges that score the answer. |
| <span v-pre>`evals[].judges[].allowedTools`</span> | list of text | Tools that the judge can use to check a claim. |
| <span v-pre>`evals[].judges[].criteria`</span> | text | What a good answer is. A model reads it and decides. |
| <span v-pre>`evals[].judges[].graders`</span> | list of groups of keys | Checks without a model. |
| <span v-pre>`evals[].judges[].graders[].kind`</span> | text | Required. Kind of check: exact, contains, not_contains, regex, json or expr. Values: <span v-pre>`exact`</span>, <span v-pre>`contains`</span>, <span v-pre>`not_contains`</span>, <span v-pre>`regex`</span>, <span v-pre>`json`</span>, <span v-pre>`expr`</span>. |
| <span v-pre>`evals[].judges[].graders[].pattern`</span> | text | The text, regular expression or expression to check with. |
| <span v-pre>`evals[].judges[].maxRounds`</span> | number | The most times that the judge can use tools. |
| <span v-pre>`evals[].judges[].name`</span> | text | Required. Name of the judge in the output. |
| <span v-pre>`evals[].listener`</span> | text | The id of the listener that event comes from. Not needed when the workflow has one. |
| <span v-pre>`evals[].mock`</span> | names of your own | Fixed outputs for steps in this case: actionId -> value. A chat step answers with it and calls no model (an object reply is sent as JSON); any other step does not run and its output is the value. |
| <span v-pre>`evals[].name`</span> | text | Required. Name of the case in the output of kdeps test. |
| <span v-pre>`evals[].repeat`</span> | number | Runs of the case (default 1). |
| <span v-pre>`evals[].request`</span> | group of keys | Required. The HTTP request to send to the workflow. |
| <span v-pre>`evals[].request.body`</span> | any value | Request body, encoded as JSON, or as a form when the Content-Type header is application/x-www-form-urlencoded. With files, a map of the other form fields. |
| <span v-pre>`evals[].request.files`</span> | names of your own | Uploads files as a form: field name -> path of a file in the project. |
| <span v-pre>`evals[].request.headers`</span> | names of your own | Headers of the request. |
| <span v-pre>`evals[].request.method`</span> | text | HTTP method (GET, POST, PUT, DELETE, PATCH). Defaults to GET. |
| <span v-pre>`evals[].request.path`</span> | text | Required. Path of the route, such as /api/v1/chat. |
| <span v-pre>`evals[].request.query`</span> | names of your own | Query parameters of the request. |
| <span v-pre>`evals[].request.rawBody`</span> | text | The request body as it is, in place of body: text that is not JSON, or JSON that is not valid. Its Content-Type is application/json when headers sets none. |
| <span v-pre>`evals[].saved`</span> | names of your own | Values that an earlier run saved: get('key', 'saved') reads them in this case. A case neither reads nor changes the values of a real run. |
| <span v-pre>`evals[].then`</span> | list of groups of keys | Requests that the same client sends after request, in order, with the cookies of the responses before. |
| <span v-pre>`evals[].then[].approve`</span> | true or false | Answers every approval this case meets: true runs the step, false rejects it. Left out, a case that meets an approval fails at once. |
| <span v-pre>`evals[].then[].assert`</span> | group of keys | What the answer must be. |
| <span v-pre>`evals[].then[].assert.approvals`</span> | list of text | The approval names this case asks, in order; [] means none. |
| <span v-pre>`evals[].then[].assert.body`</span> | group of keys | What the body of the answer must have. |
| <span v-pre>`evals[].then[].assert.body.contains`</span> | text | Text that must be in the body. |
| <span v-pre>`evals[].then[].assert.body.equals`</span> | text | The whole body. |
| <span v-pre>`evals[].then[].assert.body.jsonPath`</span> | list of groups of keys | Checks of values in a JSON body, such as $.data.answer. |
| <span v-pre>`evals[].then[].assert.body.jsonPath[].contains`</span> | text | Text that must be in the value. |
| <span v-pre>`evals[].then[].assert.body.jsonPath[].equals`</span> | any value | The value it must have. |
| <span v-pre>`evals[].then[].assert.body.jsonPath[].exists`</span> | true or false | true: the path must exist. false: it must not. |
| <span v-pre>`evals[].then[].assert.body.jsonPath[].matches`</span> | text | A regular expression that the value, as text, has to match. |
| <span v-pre>`evals[].then[].assert.body.jsonPath[].path`</span> | text | Required. JSONPath subset: $, .key, and [n] steps. |
| <span v-pre>`evals[].then[].assert.headers`</span> | names of your own | Headers that the answer must have. |
| <span v-pre>`evals[].then[].assert.status`</span> | number | HTTP status of the answer, such as 200. |
| <span v-pre>`evals[].then[].assert.steps`</span> | names of your own | Steps to look at: actionId -> what the step must have done. |
| <span v-pre>`evals[].then[].assert.steps.*.prompt`</span> | text | Text that the prompt of a chat step must contain, after the expressions. |
| <span v-pre>`evals[].then[].assert.steps.*.ran`</span> | true or false | true: the step ran, or its mock answered. false: it was skipped. |
| <span v-pre>`evals[].then[].assert.steps.*.with`</span> | names of your own | with: values that the component of the step, or params that its agent, must get, after the expressions. A key that is not listed is not compared. |
| <span v-pre>`evals[].then[].fail`</span> | names of your own | Steps that fail in this case: actionId -> error text. The step does not run, and its onError applies. |
| <span v-pre>`evals[].then[].mock`</span> | names of your own | Fixed outputs for steps in this case: actionId -> value. A chat step answers with it and calls no model (an object reply is sent as JSON); any other step does not run and its output is the value. |
| <span v-pre>`evals[].then[].request`</span> | group of keys | Required. The HTTP request to send to the workflow. |
| <span v-pre>`evals[].then[].request.body`</span> | any value | Request body, encoded as JSON, or as a form when the Content-Type header is application/x-www-form-urlencoded. With files, a map of the other form fields. |
| <span v-pre>`evals[].then[].request.files`</span> | names of your own | Uploads files as a form: field name -> path of a file in the project. |
| <span v-pre>`evals[].then[].request.headers`</span> | names of your own | Headers of the request. |
| <span v-pre>`evals[].then[].request.method`</span> | text | HTTP method (GET, POST, PUT, DELETE, PATCH). Defaults to GET. |
| <span v-pre>`evals[].then[].request.path`</span> | text | Required. Path of the route, such as /api/v1/chat. |
| <span v-pre>`evals[].then[].request.query`</span> | names of your own | Query parameters of the request. |
| <span v-pre>`evals[].then[].request.rawBody`</span> | text | The request body as it is, in place of body: text that is not JSON, or JSON that is not valid. Its Content-Type is application/json when headers sets none. |
| <span v-pre>`evals[].threshold`</span> | number | Pass rate the runs need (default 1: every run). |
| <span v-pre>`evals[].timeout`</span> | text | Per-case timeout (e.g. 30s). Defaults to 30s. |

### metadata (workflow)

| Key | Holds | What it does |
| :--- | :--- | :--- |
| <span v-pre>`metadata`</span> | group of keys | Required. The name of the agent and the step whose result is the answer. |
| <span v-pre>`metadata.description`</span> | text | What the agent does. kdeps shows it, and a model that calls the agent as a tool reads it. |
| <span v-pre>`metadata.name`</span> | text | Required. Name of the agent, in lower case letters, digits and hyphens. ~/.kdeps/config.yaml can have settings of its own for it under agents. |
| <span v-pre>`metadata.targetActionId`</span> | text | Required. actionId of the last step. Its result is the answer. kdeps runs the steps that it requires first. |
| <span v-pre>`metadata.version`</span> | text | Version of the agent, such as 1.0.0. |

### repl (workflow)

| Key | Holds | What it does |
| :--- | :--- | :--- |
| <span v-pre>`repl`</span> | group of keys | Look of the interactive prompt. Add interactive to deploy.input.sources to turn it on. |
| <span v-pre>`repl.prompt`</span> | text | Text shown before each line. |
| <span v-pre>`repl.sessionId`</span> | text | Session id for every line; a chat loop: keyed on get('session') keeps one conversation. |

### session (workflow)

| Key | Holds | What it does |
| :--- | :--- | :--- |
| <span v-pre>`session`</span> | group of keys | Where kdeps keeps the values that set('key', value, 'session') stores for each caller. |
| <span v-pre>`session.cleanupInterval`</span> | text | Time between two removals of old sessions. Default 5m. |
| <span v-pre>`session.path`</span> | text | Path of the file. Default ~/.kdeps/http-sessions/NAME.db. |
| <span v-pre>`session.ttl`</span> | text | How long a session lasts after its last request, such as 30m (default) or 7d. |
| <span v-pre>`session.type`</span> | text | sqlite (default) keeps them in a file. memory loses them when kdeps stops. Values: <span v-pre>`sqlite`</span>, <span v-pre>`memory`</span>. |

## component.yaml

component.yaml.

| Key | Holds | What it does |
| :--- | :--- | :--- |
| <span v-pre>`apiVersion`</span> | text | Required. The version of the file format: kdeps.io/v1. Values: <span v-pre>`kdeps.io/v1`</span>. |
| <span v-pre>`kdeps`</span> | text | The oldest kdeps that can run this project, such as >=3.42.0. An older one stops and says so. |
| <span v-pre>`kind`</span> | text | Required. Component: this file is a component. Values: <span v-pre>`Component`</span>. |
| <span v-pre>`pythonPackages`</span> | list of text | Deprecated: use setup.pythonPackages. Python packages merged into workflow agentSettings at load time. |
| <span v-pre>`resources`</span> | list of steps | Steps written in this file. They can also be in files in resources/. |

### evals (component)

| Key | Holds | What it does |
| :--- | :--- | :--- |
| <span v-pre>`evals`</span> | list of groups of keys | Eval cases that kdeps test runs on the folder of the component. |
| <span v-pre>`evals[].approve`</span> | true or false | Answers every approval this case meets: true runs the step, false rejects it. Left out, a case that meets an approval fails at once. |
| <span v-pre>`evals[].assert`</span> | group of keys | What the answer must be. |
| <span v-pre>`evals[].assert.approvals`</span> | list of text | The approval names this case asks, in order; [] means none. |
| <span v-pre>`evals[].assert.body`</span> | group of keys | What the body of the answer must have. |
| <span v-pre>`evals[].assert.body.contains`</span> | text | Text that must be in the body. |
| <span v-pre>`evals[].assert.body.equals`</span> | text | The whole body. |
| <span v-pre>`evals[].assert.body.jsonPath`</span> | list of groups of keys | Checks of values in a JSON body, such as $.data.answer. |
| <span v-pre>`evals[].assert.body.jsonPath[].contains`</span> | text | Text that must be in the value. |
| <span v-pre>`evals[].assert.body.jsonPath[].equals`</span> | any value | The value it must have. |
| <span v-pre>`evals[].assert.body.jsonPath[].exists`</span> | true or false | true: the path must exist. false: it must not. |
| <span v-pre>`evals[].assert.body.jsonPath[].matches`</span> | text | A regular expression that the value, as text, has to match. |
| <span v-pre>`evals[].assert.body.jsonPath[].path`</span> | text | Required. JSONPath subset: $, .key, and [n] steps. |
| <span v-pre>`evals[].assert.error`</span> | text | Text of the error that the run of an event or an input must fail with. |
| <span v-pre>`evals[].assert.steps`</span> | names of your own | Steps to look at: actionId -> what the step must have done. |
| <span v-pre>`evals[].assert.steps.*.prompt`</span> | text | Text that the prompt of a chat step must contain, after the expressions. |
| <span v-pre>`evals[].assert.steps.*.ran`</span> | true or false | true: the step ran, or its mock answered. false: it was skipped. |
| <span v-pre>`evals[].assert.steps.*.with`</span> | names of your own | with: values that the component of the step, or params that its agent, must get, after the expressions. A key that is not listed is not compared. |
| <span v-pre>`evals[].env`</span> | names of your own | Environment variables for this case: NAME -> value. A value here wins over the shell and .env. |
| <span v-pre>`evals[].fail`</span> | names of your own | Steps that fail in this case: actionId -> error text. The step does not run, and its onError applies. |
| <span v-pre>`evals[].input`</span> | names of your own | Required. The values that with: has in a call of the component. |
| <span v-pre>`evals[].judgeModel`</span> | group of keys | Model that reviews judges with criteria. |
| <span v-pre>`evals[].judgeModel.backend`</span> | text | Backend of the model of the judges. |
| <span v-pre>`evals[].judgeModel.name`</span> | text | Required. Model of the judges. |
| <span v-pre>`evals[].judges`</span> | list of groups of keys | Judges that score the answer. |
| <span v-pre>`evals[].judges[].allowedTools`</span> | list of text | Tools that the judge can use to check a claim. |
| <span v-pre>`evals[].judges[].criteria`</span> | text | What a good answer is. A model reads it and decides. |
| <span v-pre>`evals[].judges[].graders`</span> | list of groups of keys | Checks without a model. |
| <span v-pre>`evals[].judges[].graders[].kind`</span> | text | Required. Kind of check: exact, contains, not_contains, regex, json or expr. Values: <span v-pre>`exact`</span>, <span v-pre>`contains`</span>, <span v-pre>`not_contains`</span>, <span v-pre>`regex`</span>, <span v-pre>`json`</span>, <span v-pre>`expr`</span>. |
| <span v-pre>`evals[].judges[].graders[].pattern`</span> | text | The text, regular expression or expression to check with. |
| <span v-pre>`evals[].judges[].maxRounds`</span> | number | The most times that the judge can use tools. |
| <span v-pre>`evals[].judges[].name`</span> | text | Required. Name of the judge in the output. |
| <span v-pre>`evals[].mock`</span> | names of your own | Fixed outputs for steps in this case: actionId -> value. A chat step answers with it and calls no model (an object reply is sent as JSON); any other step does not run and its output is the value. |
| <span v-pre>`evals[].name`</span> | text | Required. Name of the case in the output of kdeps test. |
| <span v-pre>`evals[].repeat`</span> | number | Runs of the case (default 1). |
| <span v-pre>`evals[].threshold`</span> | number | Pass rate the runs need (default 1: every run). |
| <span v-pre>`evals[].timeout`</span> | text | Per-case timeout (e.g. 30s). Defaults to 30s. |

### interface (component)

| Key | Holds | What it does |
| :--- | :--- | :--- |
| <span v-pre>`interface`</span> | group of keys | What the component takes and gives back. |
| <span v-pre>`interface.inputs`</span> | list of groups of keys | The values that a call gives with with:. The steps read them with get('NAME.INPUT'). |
| <span v-pre>`interface.inputs[].connection`</span> | text | The input names a connection of this kind in ~/.kdeps/config.yaml; kdeps run prompts for a missing one. Values: <span v-pre>`search`</span>, <span v-pre>`sql`</span>, <span v-pre>`smtp`</span>, <span v-pre>`imap`</span>, <span v-pre>`http`</span>. |
| <span v-pre>`interface.inputs[].default`</span> | any value | Value when a call gives none. |
| <span v-pre>`interface.inputs[].description`</span> | text | What the input is. A model that has the component as a tool reads this. |
| <span v-pre>`interface.inputs[].name`</span> | text | Required. Name of the input. |
| <span v-pre>`interface.inputs[].required`</span> | true or false | true: a call must give it. |
| <span v-pre>`interface.inputs[].suggest`</span> | any value | The value that kdeps add writes for the input in a new step. Use it for a value that is right for a new step and is not the default. |
| <span v-pre>`interface.inputs[].type`</span> | text | Required. Type of the value. Values: <span v-pre>`string`</span>, <span v-pre>`integer`</span>, <span v-pre>`number`</span>, <span v-pre>`boolean`</span>, <span v-pre>`array`</span>, <span v-pre>`object`</span>. |
| <span v-pre>`interface.output`</span> | any value | The component's result, evaluated after its resources run (expressions resolved, maps and lists walked). Without it the result is the last resource's output. |
| <span v-pre>`interface.outputFields`</span> | list of text | The names of all fields of the result, when the result is an object with the same fields for each call. kdeps validate then finds a read such as get('ID').NAME of a field that is not in the list. Write the field that a step reads most first: kdeps explain, kdeps info and kdeps add show a read of it. |
| <span v-pre>`interface.outputItemFields`</span> | list of text | For a result that is a list: the names of all fields of an item of it. kdeps validate then finds a read of a field on the list itself, such as get('ID').NAME where get('ID')[0].NAME is meant, and a read of a field that an item does not have. Write the field that a step reads most first. |
| <span v-pre>`interface.outputListFields`</span> | names of your own | For the fields of the result that are lists: the name of such a field of outputFields, and the names of all fields of an item of it, such as items: [title, url]. kdeps validate then finds a read of a field that an item does not have, such as get('ID').items[0].NAME, and a read of a field on the list itself. Write the field that a step reads most first. |
| <span v-pre>`interface.requireOneOf`</span> | list of list of text | Groups of inputs; a call sets at least one input of each group, such as [script, scriptFile]. |

### metadata (component)

| Key | Holds | What it does |
| :--- | :--- | :--- |
| <span v-pre>`metadata`</span> | group of keys | Required. Name, description and version of the component. |
| <span v-pre>`metadata.description`</span> | text | What the component does. A model that has it as a tool reads this. |
| <span v-pre>`metadata.name`</span> | text | Required. Name of the component. A step uses it with component: {name: ...}. |
| <span v-pre>`metadata.targetActionId`</span> | text | ActionID of the resource that acts as the component entry point |
| <span v-pre>`metadata.version`</span> | text | Version of the component, such as 1.0.0. |

### setup (component)

| Key | Holds | What it does |
| :--- | :--- | :--- |
| <span v-pre>`setup`</span> | group of keys | What the component installs before it runs the first time. |
| <span v-pre>`setup.commands`</span> | list of text | Shell commands run once before component resources execute. |
| <span v-pre>`setup.osPackages`</span> | list of text | OS packages installed via apt-get/apk/brew before component resources run. |
| <span v-pre>`setup.provides`</span> | list of text | Programs the osPackages install (e.g. tesseract). When all are on PATH, the OS package install is skipped. |
| <span v-pre>`setup.pythonPackages`</span> | list of text | Python packages installed via 'uv pip install' before component resources run. |

### teardown (component)

| Key | Holds | What it does |
| :--- | :--- | :--- |
| <span v-pre>`teardown`</span> | group of keys | What runs after the steps of the component. |
| <span v-pre>`teardown.commands`</span> | list of text | Shell commands run after component resources finish executing. |

## agency.yaml

agency.yaml.

| Key | Holds | What it does |
| :--- | :--- | :--- |
| <span v-pre>`agents`</span> | list of text | Folders of the agents. Left out: every folder in agents/. |
| <span v-pre>`apiVersion`</span> | text | Required. The version of the file format: kdeps.io/v1. Values: <span v-pre>`kdeps.io/v1`</span>. |
| <span v-pre>`kdeps`</span> | text | The oldest kdeps that can run this project, such as >=3.42.0. An older one stops and says so. |
| <span v-pre>`kind`</span> | text | Required. Agency: this file is a project with more than one agent. Values: <span v-pre>`Agency`</span>. |

### metadata (agency)

| Key | Holds | What it does |
| :--- | :--- | :--- |
| <span v-pre>`metadata`</span> | group of keys | Required. The name of the agency and the agent that starts. |
| <span v-pre>`metadata.description`</span> | text | What the agency does. |
| <span v-pre>`metadata.name`</span> | text | Required. Name of the agency. |
| <span v-pre>`metadata.targetAgentId`</span> | text | Name (metadata.name) of the agent that acts as the agency entry point |
| <span v-pre>`metadata.version`</span> | text | Version of the agency, such as 1.0.0. |
