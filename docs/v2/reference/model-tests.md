# Tests of local models

How well the small local models do the jobs of `harness.output`, on texts that we wrote ourselves. Your texts can do better or worse, so try 20 of your own. Each test ran on a computer with 4 processor cores and no graphics card.

| Job | Guide |
|---|---|
| [Questions about tables](#questions-about-tables) | [`query`](/workflow/ask-tables) |
| [Matches between two lists](#matches-between-two-lists) | [`match`](/workflow/match-lists) |
| [Scores](#scores) | [`score`](/workflow/score) |
| [Themes](#themes) | [`themes`](/workflow/themes) |
| [Corrections](#corrections) | [`correct`](/workflow/correct-texts) |
| [Tasks from a meeting](#tasks-from-a-meeting) | [`tasks`](/workflow/meeting-tasks) |
| [Summaries](#summaries) | [`summary`](/workflow/summaries) |
| [Your own documents](#your-own-documents) | [RAG or the agent loop](/workflow/resources/rag#which-way-to-read-your-own-documents) |

## Questions about tables

We asked 21 questions about two CSV files:

| Model | Right | Time for a question |
|---|---|---|
| `ministral3` | 20 of 21 | 15 to 50 seconds |
| `llama3.2` | 14 of 21 | 3 to 11 seconds |

- `ministral3` had one question that ran out of time, because the computer did other work. We changed kdeps after the first questions that went wrong, so your own questions can do worse.
- `llama3.2` is good for one table and one condition. Of its 7 wrong results, 6 had a warning in `check`. One did not: the five largest orders, sorted by the wrong column.
- For questions that join tables or that have a period, use `ministral3` or a larger model.

## Matches between two lists

We wrote three sets of texts and decided on the right entries ourselves, before the test. The model did not see them. Some texts have no entry in the list:

| Test | 24 payments, 25 customers | 30 order lines, 40 products | 28 questions, 99 products | For each text |
|---|---|---|---|---|
| `ministral3` | 23 right, 1 wrong | 26 right, 1 wrong | 28 right | 3 to 5 seconds |
| `closest()` with `least: 0.3`, no model | 21 right | 14 right | 20 right | no time |
| `llama3.2` | 15 right, 1 wrong | 10 right, 8 wrong | 9 right, 2 wrong | 1 second |

The other texts of a model got no match, though one is there.

- A model that gets both lists in one prompt is worse. `llama3.2` just counted: payment 1 to customer 1, payment 2 to customer 2, and so on.
- Use `ministral3` or a larger model. `llama3.2` is too small for this: `closest()` is faster and better.
- A text with no match is easy to see, and `closest` often has the right entry. A wrong match is not easy to see. Let a person look before money moves.
- Save the right entry for 20 texts of your own, and count how many are right before you trust a long list.

A text with the same words as an entry gets its match without the model, and the same text goes to the model only once.

## Scores

We wrote 12 leads and 4 criteria with 3 levels each, and decided on the 48 right levels ourselves, before the test. The model did not see them:

| Model | Right levels | For each text |
|---|---|---|
| `ministral3` | 39 of 48 | 15 seconds |
| `ministral3` with `quotes: false` | 37 of 48 | 6 seconds |
| `llama3.2` with `quotes: false` | 31 of 48 | 1 to 2 seconds |
| `llama3.2` | 12 of 48 | 3 seconds |

- A model that must give the score itself writes a number that you cannot check. `llama3.2`, asked for a score from 0 to 100 for each of the 12 leads, gave nearly all of them 20.
- Use `ministral3` or a larger model. `llama3.2` cannot do the quotes, so set `quotes: false` with it, and use it only for a first look.
- The score is good for the order, and not for small differences. Read the best ones yourself.
- Save your own level for 20 texts, and compare it with `levels` before you trust the numbers.

## Themes

We tried it with 86 comments about a web shop that we wrote ourselves, each with a right theme that the model did not see. Of these, 18 are about delivery, and 2 say nothing.

| Model | What it did |
|---|---|
| `ministral3` | The themes were clear, such as "Shipping Delays" and "Return & Refund Problems", and 74 of 86 comments went to the theme where they belong. All 18 comments about delivery were in one theme. |
| `llama3.2` | The themes overlapped ("Order", "Shipping" and "Delivery"), and 49 of 86 comments were in the right one. With themes from `known`, it does better. |

With the whole list in one prompt, `llama3.2` said that 7 comments were about delivery, and there were 18. kdeps counts itself.

So use `ministral3` or a larger model to find the themes. A very small model does better when you give it the themes.

Read some comments of each theme before you show the numbers to others. Put the right theme of 30 comments in a column, and [`accuracy(get('find').items, 'label', 'theme')`](/workflow/categories#how-many-are-right) counts how many are right.

## Corrections

We wrote 58 sentences with the right text for each: 42 in English, 10 in Dutch and 6 in German. In 14 of them there is no mistake. A sentence counts as right when all of it is right:

| Test | English, with mistakes | Dutch, with mistakes | German, with mistakes | No mistake, and not changed | For each sentence |
|---|---|---|---|---|---|
| `ministral3` | 25 of 32 | 4 of 7 | 2 of 5 | 12 of 14 | 3 to 4 seconds |
| `llama3.2` | 17 of 32 | 1 of 7 | 3 of 5 | 14 of 14 | 1 second |

- Use `ministral3` or a larger model. It can also make a mistake of its own: it changed `kdeps` to `kdep`, and the Dutch `bakkie` to `bakje`. Put such words in `keep`.
- In most of the other sentences a part of the mistakes is gone. What the model does not see stays in the text, so a person still has to read an important letter.
- With only the instruction "Correct the spelling and grammar" in the prompt, `ministral3` gave a letter a subject line and a company name that were not there. `llama3.2` listed corrections that it did not make.

## Tasks from a meeting

`harness.output.tasks` needs a kdeps release after 3.48.0. We wrote ten meetings, email threads and chats of 10 to 30 lines, in English, Dutch, German and French, with 42 tasks:

| Model | Tasks found, with the right person | Of those, with the right day | For each text |
|---|---|---|---|
| `ministral3` | 34 of 42 | 33 of 34 | 1 to 4 minutes |

- We changed the questions and the checks of kdeps on most of these texts, so your own texts can do worse.
- `ministral3` also listed some tasks that are done already, and some tasks two times.
- On a slow moment of the computer, some answers came too late. kdeps then asked for fewer lines, and found 3 of 5 tasks in place of all 5. So give a slow computer a longer `timeout`.
- With only the prompt "write the minutes", a small model gives tasks to the wrong person, leaves tasks out, and works out the wrong day for "Thursday".
- `llama3.2` is too small: its list was empty, or had every line of the text.

## Summaries

`harness.output.summary` needs a kdeps release after 3.48.0. We wrote three texts of one to two pages, and for each one the 8 facts that a reader must know, before the test. `ministral3` wrote 8 points for each:

| Text | Main facts in the summary | Time |
|---|---|---|
| A yearly report, English, 2 pages | 7 of 8 | 4 minutes |
| A contract, English, 1.5 pages | 8 of 8 | 2 minutes |
| A letter about works in a street, Dutch, 1 page | 8 of 8 | 2 to 3 minutes |

- We changed the questions and the checks of kdeps on these three texts, so your own texts can do worse.
- Of the 24 points, 2 had a number that is not in the text. kdeps saw that, and these points have the words of the document.
- kdeps does not see a wrong word: a lift that the board decided to replace in October "was replaced in October", and a repair within four hours was "resolved" for "answered". The sentences next to the point are right.
- A standard of 12,000 words, with 10 points, took about 20 minutes.

## Your own documents

We asked 12 questions of a handbook of 11 files (7,900 words, three of the files long), and ran a smaller test with the agent loop, with the local models.

| Way | Model | Right answers | Time for one answer |
| :--- | :--- | :--- | :--- |
| RAG | `qwen3.5:4b` | 12 of 12 | 7 to 21 seconds |
| RAG | `llama3.2:3b` | 11 of 12 | 2 to 6 seconds |
| RAG | `llama3.2` | 11 of 12 | 2 to 5 seconds |
| Agent loop tools | `qwen3.5:4b` | 14 of 16 | 1 to 5 minutes |

- The keyword search of the `embedding` component found the right part for each of the 12 questions. The index of 80 parts was ready in 14 seconds.
- The agent loop run had 8 short files only (540 words), and 8 questions two times. The 7 questions that the files answer were right each time. For the one question that the files do not answer, the model looked for 10 to 13 minutes and then did not say that the answer is not there. The [notes helper tutorial](/tutorials/notes-helper) measured 1 to 6 minutes for one answer with the same model.
- The prompt matters for a small model. With the rule "if the parts do not have the answer, say that the handbook does not have it", `llama3.2` and `ministral3` said that for about half of the questions that the parts did answer. `llama3.2:3b` and `qwen3.5:4b` followed the rule correctly. For `llama3.2`, leave that rule out: it then says by itself that the parts do not name the answer.
- A cloud model or a computer with a graphics card makes both ways faster. The agent loop then needs several model calls where RAG needs one.
