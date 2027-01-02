# Computer use component

The `computer_use` component does a task on the screen of the machine that runs kdeps, with [Agent S](https://github.com/simular-ai/Agent-S). You write the task in plain words. A planning model looks at a screenshot and picks the next action. A grounding model (UI-TARS-1.5) finds the point to click. kdeps runs the action with the real mouse and keyboard, and repeats until the task is done. It works in any desktop or web app.

```yaml
# resources/agent.yaml
actionId: agent
component:
  name: computer_use
  with:
    task: "Open the Calculator app and compute 12 * 7"
    maxSteps: 10                     # stops after 10 steps
```

Both models run on OpenRouter by default, with the key in `OPENROUTER_API_KEY`. The component needs [uv](/workflow/resources/python#install-uv), and a display: a desktop session, or Xvfb on a Linux server. For a web page whose selectors you know, the [`browser`](/workflow/resources/browser) component is faster and needs no model.

## Read next

- [Computer use component reference](/reference/resources/computer-use) - every input, the models and the output
- [Browser](/workflow/resources/browser) - fixed browser steps with selectors
