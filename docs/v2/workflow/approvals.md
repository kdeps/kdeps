---
title: Ask a person before a step runs
description: Make a step of your agent wait until a person approves or rejects it, in the terminal, by email or with a link in a chat message.
searchWords: approval approve approver approves reject wait for approval waiting step human in the loop person confirm confirmation notify sign off read-only agent permission two people four eyes second approver require two approvals
---

# Ask a person before a step runs

Put `approval:` on a step, and the step waits until a person says yes. Use it for a refund, a delete or an email to a customer.

<div v-pre>

```yaml
# resources/refund.yaml
actionId: refund
name: Refund
approval:
  name: refund
  message: "Refund {{ input('amount') }} to {{ input('customer') }}?"
  when: "{{ float(input('amount')) > 100 }}"   # ask only then; leave it out to ask each time
  timeout: 2h                                  # no answer in this time: the run fails (default 24h)
component:
  name: exec
  with:
    command: ./refund.sh
```

</div>

## Approve or reject

On the computer that runs the agent, list what waits:

```bash
kdeps approve
```

```text
Waiting for a person:
  apt-1  refund: Refund 250 to Ann?  (2s ago, /home/ann/refunds)

Approve: kdeps approve apt-1
Reject:  kdeps reject apt-1
```

After a reject, the step does not run, and the caller gets the status `403`. With no answer in time, the status is `408`.

## Tell the person

kdeps does not send a message until you set one of these:

| Way | What to do |
| :--- | :--- |
| Email | Set `approval_email:` in `~/.kdeps/config.yaml`, with one address or more. The email can have a link to a page with Approve and Reject buttons. See [Ask by email](/reference/workflow/resources#ask-by-email). |
| Slack or another chat | Send the message with a step that runs before the step that waits. See [Approval](/reference/workflow/resources#approval). |

## Good to know

- **The caller waits too.** For a long wait, start the run with a webhook: it answers at once, and the run stays on disk when kdeps restarts. A waiting API request fails at a restart. See [Requests that take minutes](/workflow/long-requests).
- **One answer is sufficient.** The first person who answers decides, also when the email goes to more people. For two answers, put `approval:` on two steps that run one after the other. kdeps does not check that two different people answered.
- **Do not use the `read-only` mode for this agent.** It refuses a step that changes something, also after a person approved it.
- **Test it with no person.** In an eval, `approve: true` answers yes. See [Test an approval](/reference/workflow/testing#test-an-approval).

## Read next

- [Approval reference](/reference/workflow/resources#approval) - all the ways to answer, and a model that decides when to ask
- [Approval tokens](/workflow/agent-loop/approvals) - when a model with tools asks for an exception
- [Limit what the tools can do](/workflow/agent-loop/tools#limit-what-the-tools-can-do) - permission modes
