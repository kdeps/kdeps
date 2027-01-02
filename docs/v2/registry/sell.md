---
title: Sell your agent
description: Put a price on a workflow, an agency or a component, and sell it on kdeps.io with one command.
searchWords: sell selling seller price paid package money earn income monetize monthly subscription one-time payout payouts stripe bank commission marketplace store shop buy buyers license
---

# Sell your agent

`kdeps publish` with a price puts your agent on sale on kdeps.io. You pay nothing to start: kdeps.io keeps 15% of each payment, and you get 85%. To give an agent away, see [Share your own agent](/registry/#share-your-own-agent).

You need a GitHub account, which gives you your seller name, and a bank account. Your project does not go on GitHub: only buyers get its files.

## 1. Get the project ready

- **What it does.** Write it in `metadata.description` of `workflow.yaml`. `kdeps search` shows this text.
- **The page of your package** on kdeps.io shows the `README.md` of the project. `kdeps new` made one for you as the author, so write a new one for a buyer. It can have [pictures and a demo video](/reference/registry/cli#the-page-of-a-paid-package).
- **The model.** With PyBot, a buyer gets fixed answers. Choose a language model with `kdeps model NAME`.
- **What a buyer must not get.** A buyer gets each file of the folder, but not hidden files such as `.env`. Name the others in a `.kdepsignore` file, one on each line. Tests that you made with [`kdeps feedback --save`](/workflow/feedback#turn-a-wrong-answer-into-a-test) have the words of your users: add `evals`.

Then look for keys in the files, and for mistakes:

```bash
kdeps publish --check
kdeps validate
```

(`publish --check` is new after 3.50.0. In 3.50.0 and older, the command is `verify`.)

::: warning
For a paid agent, do not follow the `git` steps that `kdeps publish --check` prints. They are for a free agent, and make the project public.
:::

## 2. Sign in and set up payouts

You do this one time:

```bash
kdeps store seller login      # prints an address and a code: type the code at GitHub
kdeps store seller payouts    # prints an address at Stripe: give your identity and bank details there
```

Kdeps gets only your public profile from GitHub. It cannot see your private repositories, or change anything. kdeps.io does not see the details that you give to Stripe.

Run `kdeps store seller payouts` again to see if payouts are ready.

## 3. Put it on sale

Make the package, and give it a price in US dollars. 5 is the lowest:

```bash
kdeps build --to package .
kdeps publish my-agent-1.0.0.kdeps --monthly 15      # a subscription
```

For a price that a buyer pays one time, use `--one-time 49` in place of `--monthly 15`.

```text
my-agent 1.0.0 is for sale now: https://kdeps.io/packages/my-agent
```

Some minutes later, `kdeps store buy my-agent` and `kdeps install my-agent` find it too.

With kdeps 3.49.0 or older, `kdeps publish` prints a formula. Add it as `formulas/<name>.yaml` to [`kdeps/registry`](https://github.com/kdeps/registry) in a pull request. The package is for sale when the pull request is merged.

## Change the price or the version

| You want | Do this |
| :--- | :--- |
| Another price | Run `kdeps publish` again with the new price |
| A new version | Raise `metadata.version`, build the package again, and publish the new file |

A version does not change after you publish it.

## Your money

```bash
kdeps store seller      # your packages, their sales and your balance
```

- A buyer can get a refund in the first 14 days, so your share of a payment is in a hold for 30 days.
- kdeps.io pays you each month when your balance out of the hold is 50 US dollars or more.
- If a buyer gets a refund after you were paid, the next payouts are smaller by that share.
- To change your bank account, run `kdeps store seller payouts`. It prints the address of your own page at Stripe, which works one time and for a few minutes.

## Read next

- [Rules for a paid package](/reference/registry/cli#selling-a-package) - what kdeps.io refuses, the seller badge, asset packs, and CI
- [When a copy is shared](/reference/registry/cli#when-a-copy-is-shared) - find out whose copy it is
- [Paid packages](/reference/registry/cli#paid-packages) - what a buyer sees, and the questions that kdeps asks them
