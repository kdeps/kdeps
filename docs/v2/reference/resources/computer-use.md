# Computer use component reference

This page lists every field and option. The [overview](/workflow/resources/computer-use) shows what it does and a first example.

The `computer_use` component runs [Agent S](https://github.com/simular-ai/Agent-S) (the `gui-agents` package, Agent S3) on the screen of the machine that runs kdeps. It comes from the `components` asset set. Call it with a `component:` resource. The `computer_use` tool does the work: a `python:` block in `tools/computer_use.yaml` with the `gui-agents` package, served by the kdeps API.

```d2
direction: right
task: "task" {shape: oval}
shot: "screenshot"
plan: "planning model"
ground: "grounding model\n(UI-TARS-1.5)"
act: "pyautogui: click,\ntype, scroll, hotkey"
done: "done?" {shape: diamond}
out: "{finished, failed, steps}" {shape: oval}
task -> shot
shot -> plan: "next action"
plan -> ground: "element description"
ground -> act: "x, y"
act -> done
done -> shot: "no, next step"
done -> out: "done, fail or maxSteps"
```

## Where it runs

The tool moves the real mouse and types on the real keyboard of the machine that runs kdeps. Run it on a machine or a virtual machine that is for this task only.

| Platform | Needs |
|---|---|
| macOS | Screen Recording and Accessibility permission for the process that runs kdeps |
| Linux | A display. On a server, run kdeps under Xvfb: `xvfb-run -a kdeps run workflow.yaml` |
| Windows | A signed-in desktop session |

On each platform, the component also needs [uv](/workflow/resources/python#install-uv). The first call installs `gui-agents` (about 1 GB) into the kdeps Python environment. `gui-agents` needs Python 3.12 or older; 3.12 is the kdeps default. In a chat loop, the tool is `computer_use`, with the aliases `agent_s`, `computer`, `desktop_agent` and `gui_agent`. Its permission tier is T2: a person approves each call.

## Models

Agent S uses two models. The planning model reads the screenshot and writes the next action, for example `agent.click("The Save button")`. The grounding model turns the element description into screen coordinates.

```yaml
component:
  name: computer_use
  with:
    task: "Rename report.txt on the desktop to report-final.txt"
    provider: open_router                # openai, anthropic, gemini, azure or vllm
    model: google/gemini-3.8-flash       # the planning model, a vision model
    groundProvider: vllm                 # open_router, huggingface or vllm
    groundUrl: http://127.0.0.1:8000/v1  # a local UI-TARS-1.5-7B server
    groundModel: ByteDance-Seed/UI-TARS-1.5-7B
    groundingWidth: 1920                 # the grounding model's coordinate space
    groundingHeight: 1080
```

Use `groundingWidth: 1000` and `groundingHeight: 1000` for UI-TARS-72B.

## Inputs

| Input | Default | Description |
|---|---|---|
| `task` | (required) | What to do on the screen, in plain words |
| `provider` | `open_router` | Planning model provider |
| `model` | `google/gemini-3.8-flash` | Planning model id |
| `modelUrl` | `https://openrouter.ai/api/v1` for `open_router` | Planning model endpoint |
| `apiKey` | the provider's environment variable, e.g. `OPENROUTER_API_KEY` | Planning model key |
| `groundProvider` | `open_router` | Grounding model provider |
| `groundModel` | `bytedance/ui-tars-1.5-7b` | Grounding model id |
| `groundUrl` | `https://openrouter.ai/api/v1` | Grounding model endpoint |
| `groundApiKey` | `apiKey`, then `OPENROUTER_API_KEY` | Grounding model key |
| `groundingWidth` | `1920` | Width of the grounding model's coordinate space |
| `groundingHeight` | `1080` | Height of the grounding model's coordinate space |
| `maxSteps` | `15` | Most steps before the component stops |
| `reflection` | `true` | A reflection call reviews each step |
| `outputDir` | (none) | Folder for one screenshot per step: `step-01.png`, `step-02.png` |

## Output

```yaml
success: true
finished: true                     # the agent called done
failed: false                      # true when the agent called fail
steps:                             # one item for each step
  - step: 1
    plan: "(Next Action) Click the Save button. ..."     # the planning model's reply
    action: 'agent.click("The Save button", 1, "left")'  # the agent call
    code: "import pyautogui; pyautogui.click(812, 604, clicks=1, button='left');"  # what kdeps ran
  - {step: 2, plan: "...", action: "agent.done()", code: "DONE"}
screen: {width: 1920, height: 1080}
```

Read a field with `get('agent').finished`.

## Read next

- [Browser component](/reference/resources/browser) - fixed browser steps with selectors
- [Secrets vault](/reference/workflow/secrets) - keep `apiKey` out of the YAML
