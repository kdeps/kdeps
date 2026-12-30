# Email addresses, phone numbers and names

People type their contact details in many ways: ` Ann@Gmial.com `, `(415) 555-2671`, `nl91 abna 0417 1643 00`, `ann DE VRIES`. An agent that stores such a value, or sends it to an API, needs to know that it is right and needs one form of it. A model that checks a phone number or an IBAN itself often gets it wrong. kdeps checks and tidies the value in a step.

| You want | Write | Result |
|---|---|---|
| To know that a text is an email address | [`isEmail('ann@example.com')`](#email-addresses) | `true` |
| A tidy address, or the address that was meant | [`parseEmail(text).address`](#email-addresses), `.suggestion` | `Ann@gmial.com`, `Ann@gmail.com` |
| A phone number to store and to send to an API | [`parsePhone('(415) 555-2671', 'US').number`](#phone-numbers) | `+14155552671` |
| A phone number for a person to read | [`parsePhone(text, 'US').international`](#phone-numbers) | `+1 415-555-2671` |
| To know that an IBAN is right | [`isIban('NL91 ABNA 0417 1643 00')`](#ibans) | `true` |
| The kind of a card and a safe form of its number | [`parseCard(text).brand`](#card-numbers), `.masked` | `visa`, `**** **** **** 4242` |
| A name with capital letters | [`titleCase('ann DE VRIES')`](#names) | `Ann De Vries` |
| To refuse a request with a wrong value | [`type: email`, `type: phone`, `type: iban`](#refuse-a-wrong-value) | An error that says what is wrong |

The functions that start with `parse` never fail. For a text that is not right they give `valid: false` and a `reason` that you can show to the person.

## Email addresses

`isEmail(text)` is true for a text that is an email address and nothing more.

```yaml
isEmail('ann@example.com')              # true
isEmail('ann@example')                  # false: the domain has no ending such as .com
isEmail('Ann <ann@example.com>')        # false: a name stands around the address
isEmail(' ann@example.com ')            # false: spaces stand around the address
```

`parseEmail(text)` reads what a person typed or what stands in the `From:` line of an email. It removes the spaces around the address, writes the domain in small letters, and takes the address out of `Ann Lee <ann@example.com>` and `mailto:ann@example.com`.

<div v-pre>

```yaml
# resources/signup.yaml
actionId: signup
validations:
  check:
    - parseEmail(get('email')).valid
  error:
    code: 400
    message: "That is not an email address: {{ parseEmail(get('email')).reason }}"
apiResponse:
  response:
    email: "{{ parseEmail(get('email')).address }}"
    didYouMean: "{{ parseEmail(get('email')).suggestion }}"
```

</div>

A check runs before `before:` of its step, so the check reads the value of the request.

| Value | For ` Ann Lee <Ann@Gmial.com> ` |
|---|---|
| `valid` | `true` |
| `reason` | `''`. For a text that is not an address: why, such as `it has no @` |
| `address` | `Ann@gmial.com` |
| `local` | `Ann`: the part before the `@` |
| `domain` | `gmial.com` |
| `name` | `Ann Lee` |
| `suggestion` | `Ann@gmail.com`: the address that the person probably meant. `''` when the domain does not look like a typing mistake |

The part before the `@` keeps its capital letters, because a mail server may tell `Ann` and `ann` apart. Most servers do not: to compare two addresses, write `lower(parseEmail(text).address)`.

`suggestion` knows the domains that many people have an address at, such as `gmail.com`, `outlook.com` and `yahoo.com`, and endings that no domain has, such as `.con`. It is advice: ask the person, and do not change the address without them.

kdeps does not ask the mail server if the mailbox exists. The only proof of that is a message that the person answers.

## Phone numbers

A phone number without a country code can be a number of many countries. So `parsePhone` and `isPhone` take the number with its country code, or the country as the second value: the code of two letters, such as `US`, `GB`, `DE` or `NL`, or the name of the country, such as `Netherlands`.

```yaml
parsePhone('+31 6 12345678').number             # +31612345678
parsePhone('0031 6 12345678').number            # +31612345678
parsePhone('06-12345678', 'NL').number          # +31612345678
parsePhone('(415) 555-2671', 'US').number       # +14155552671
parsePhone('+44 20 7946 0958', 'US').country    # GB: a country code in the number wins
isPhone('(415) 555-2671', 'US')                 # true
isPhone('(415) 555-2671')                       # false: no country code
```

| Value | For `parsePhone('(415) 555-2671', 'US')` |
|---|---|
| `valid` | `true` |
| `reason` | `''`. For a text that is not a phone number: why, such as `it is too short for a number of NL` |
| `number` | `+14155552671`: the form to store, to compare and to send to an API (E.164) |
| `international` | `+1 415-555-2671` |
| `national` | `(415) 555-2671` |
| `link` | `tel:+1-415-555-2671`, for a link that calls the number |
| `country` | `US` |
| `countryCode` | `1` |
| `kind` | `mobile`, `landline`, `landline or mobile`, `toll-free`, `premium`, `voip` or `other` |
| `extension` | `''`, or `12` for `+44 20 7946 0958 ext 12` |

Store `number`. Two people who type the same number in two ways then have the same value, and Twilio, WhatsApp and most other services want this form.

<div v-pre>

```yaml
# resources/callback.yaml
actionId: callback
validations:
  check:
    - parsePhone(get('phone'), default(get('country'), 'US')).valid
    - parsePhone(get('phone'), default(get('country'), 'US')).kind != 'premium'
  error:
    code: 400
    message: "We cannot call that number. {{ parsePhone(get('phone'), default(get('country'), 'US')).reason }}"
before:
  - set('number', parsePhone(get('phone'), default(get('country'), 'US')))
apiResponse:
  response:
    number: "{{ get('number').number }}"
    shown: "{{ get('number').international }}"
```

</div>

kdeps knows the numbers that each country gives out, from the data of Google's libphonenumber. A number that is `valid` has the right length and start for its country. Whether someone has that number today, kdeps does not know.

In the United States and Canada a mobile number looks like a landline number, so the kind is `landline or mobile`.

To find the phone numbers in a longer text, use [`extract(text, 'phone')`](/workflow/extract-text) and give each one to `parsePhone`.

## IBANs

An IBAN has two check digits. One wrong character, or two that changed places, and the check fails.

```yaml
isIban('NL91 ABNA 0417 1643 00')                # true
isIban('NL91 ABNA 0417 1643 01')                # false
parseIban('nl91abna0417164300').formatted       # NL91 ABNA 0417 1643 00
parseIban('NL91 ABNA 0417 1643 00').iban        # NL91ABNA0417164300
parseIban('NL91 ABNA 0417 1643').reason         # an IBAN of NL has 18 characters, and this one has 16
```

| Value | For `parseIban('nl91 abna 0417 1643 00')` |
|---|---|
| `valid` | `true` |
| `reason` | `''`, or why the text is not an IBAN |
| `iban` | `NL91ABNA0417164300`: the form to store and to send to a bank |
| `formatted` | `NL91 ABNA 0417 1643 00`: the form for a person to read |
| `country` | `NL` |
| `account` | `ABNA0417164300`: the bank and the account number |

A valid IBAN is written right. It does not say that the account exists or whose it is.

## Card numbers

The last digit of a card number is a check digit. `isCard` and `parseCard` find a number with a typing mistake before you send it to a payment service.

```yaml
isCard('4242 4242 4242 4242')                   # true
isCard('4242 4242 4242 4241')                   # false
parseCard('4242-4242-4242-4242').brand          # visa
parseCard('4242 4242 4242 4242').masked         # **** **** **** 4242
parseCard('4242 4242 4242 4242').last4          # 4242
```

`brand` is `visa`, `mastercard`, `amex`, `discover`, `diners`, `jcb`, `unionpay`, `maestro`, or `''` for another network. `number` has the digits only.

::: warning Keep card numbers out of logs and prompts
Show and store `masked` or `last4`. To keep a card number away from a model, use [`mask(text, 'card')`](/reference/expression-functions#mask-text-kind) or [`guardrails.mask`](/reference/resources/llm#hide-personal-data).
:::

## Names

```yaml
titleCase('  ann  DE VRIES ')           # Ann De Vries
titleCase('jean-pierre o\'brien')       # Jean-Pierre O'Brien
titleCase('Ronald McDonald')            # Ronald McDonald
capitalize('thank you, Ann')            # Thank you, Ann
initials('Ann de Vries')                # ADV
```

`titleCase` gives each word a capital first letter, removes the spaces at the ends and makes one space of several. A word that already has small and capital letters, such as `McDonald`, stays as it is. Some names have a small word in them, such as `van` or `de`: when a person typed their name with care, keep it as they typed it, and use `titleCase` for a name that is all in capitals or all in small letters.

`capitalize` changes the first letter only. `initials` gives the first letter of each word.

## Refuse a wrong value

A [validation rule](/reference/workflow/validation#input-validation) refuses a request with a wrong value before the step runs. The caller gets a 400 answer that says what is wrong.

```yaml
# resources/lead.yaml
actionId: lead
validations:
  required: [email]
  properties:
    email:
      type: email
    phone:
      type: phone
    iban:
      type: iban
apiResponse:
  response:
    saved: true
```

| Type | Accepts | The message for a wrong value |
|---|---|---|
| `email` | What `isEmail` accepts: an address and nothing more | `invalid email format: the domain example has no ending such as .com` |
| `phone` | A number with its country code: `+31 6 12345678` or `0031 6 12345678` | `invalid phone number: it has no country code: write it as +31 6 1234 5678` |
| `iban` | An IBAN, with or without spaces | `invalid IBAN: an IBAN of NL has 18 characters, and this one has 16` |

A rule does not know the country of a caller. To accept a number without a country code, check it with the country:

```yaml
validations:
  check:
    - isPhone(get('phone'), 'NL')
  error:
    code: 400
    message: Give a Dutch phone number, such as 06 12345678
```

## When something goes wrong

| You see | Do this |
|---|---|
| `email()`, `validateEmail()`, `formatPhone()`, `luhn()`, `ucwords()` ... `is not a function of kdeps; write ...` | `kdeps validate` names the function to write. |
| `unknown country "Narnia": write the code of two letters or the name of a country` | Write `'NL'` or `'Netherlands'`. `kdeps validate` finds a wrong country that stands in quotes. |
| `it has no country code` | Give the country as the second value, or ask the person for the number with `+` and the country code. |
| `type: email` now refuses `ann@localhost` or `Ann <ann@example.com>` | An address needs a domain with an ending and nothing around it. For an address in another form, leave out `type: email` and read it with `parseEmail`. |
| A name such as `van Gogh` becomes `Van Gogh` | `titleCase` gives every word a capital. Keep a name as the person typed it when it has small and capital letters. |

## See also

- [Get values out of a text](/workflow/extract-text): the email addresses, phone numbers and IBANs in a longer text
- [Hide personal data](/reference/expression-functions#mask-text-kind): `mask(text)`
- [Places, distances and addresses](/workflow/places): countries, postal codes and postal addresses
- [Validation reference](/reference/workflow/validation)
- [Expression functions reference](/reference/expression-functions#contact-details)
