# Python component examples

Examples, error handling, and debugging guidance for the [`python` component](/workflow/resources/python).

Each example passes request data and other steps' output to the script in `env:` and reads it with `os.environ`. Pasted into the code with <span v-pre>`{{ }}`</span>, a quote in the data breaks the script and a caller can send code that runs; `kdeps validate` warns about it.

The examples need [uv](/workflow/resources/python#install-uv) on the computer. kdeps installs the packages that an example names.

## Examples

## Data transformation

<div v-pre>

```yaml
# resources/transform-data.yaml
actionId: transformData
flow:
  requires: [fetchData]
component:
  name: python
  with:
    packages: ["pandas"]
    script: |
      import json, os
      import pandas as pd

      raw_data = json.loads(os.environ["RAW_DATA"])   # env: passes it as JSON text
      df = pd.DataFrame(raw_data)
      df['processed_at'] = pd.Timestamp.now().isoformat()
      df['value_normalized'] = df['value'] / df['value'].max()

      summary = df.groupby('category').agg(
          total=('value', 'sum'),
          mean=('value', 'mean'),
          count=('value', 'count'),
          mean_normalized=('value_normalized', 'mean'),
      ).reset_index()

      result = {
          "original_count": len(raw_data),
          "processed_count": len(df),
          "summary": summary.to_dict(orient='records')
      }
      print(json.dumps(result))
    env:
      RAW_DATA: "{{ get('fetchData').data }}"   # fetchData: an http_request or sql step that gives a list of rows
    timeout: 60s
```

</div>

## ML inference

<div v-pre>

```yaml
# resources/ml-predict.yaml
actionId: mlPredict
validations:
  check:
    - get('features') != ''
  error:
    code: 400
    message: Features are required

component:
  name: python
  with:
    packages: ["numpy", "scikit-learn", "joblib"]
    script: |
      import json, os
      import numpy as np
      from sklearn.ensemble import RandomForestClassifier
      import joblib

      model = joblib.load('/models/classifier.pkl')
      features = json.loads(os.environ["FEATURES"])
      X = np.array(features).reshape(1, -1)

      prediction = model.predict(X)[0]
      probability = model.predict_proba(X)[0].max()

      result = {
          "prediction": int(prediction),
          "confidence": float(probability),
          "model_version": "1.0.0"
      }
      print(json.dumps(result))
    env:
      FEATURES: "{{ get('features') }}"
    timeout: 30s
```

</div>

## Text processing

<div v-pre>

```yaml
# resources/text-analysis.yaml
actionId: textAnalysis
component:
  name: python
  with:
    script: |
      import json, os
      import re
      from collections import Counter

      text = os.environ.get("TEXT", "")
      words = re.findall(r'\b\w+\b', text.lower())
      word_count = len(words)
      unique_words = len(set(words))
      word_freq = Counter(words).most_common(10)
      sentences = re.split(r'[.!?]+', text)
      sentence_count = len([s for s in sentences if s.strip()])

      result = {
          "word_count": word_count,
          "unique_words": unique_words,
          "sentence_count": sentence_count,
          "avg_words_per_sentence": word_count / max(sentence_count, 1),
          "top_words": [{"word": w, "count": c} for w, c in word_freq]
      }
      print(json.dumps(result))
    env:
      TEXT: "{{ get('text') }}"
    timeout: 30s
```

</div>

## Image processing

<div v-pre>

```yaml
# resources/image-process.yaml
actionId: imageProcess
component:
  name: python
  with:
    packages: ["pillow"]
    script: |
      import json, os
      from PIL import Image
      import base64
      from io import BytesIO

      image_path = os.environ["IMAGE_PATH"]
      img = Image.open(image_path)
      width, height = img.size
      fmt = img.format
      img.thumbnail((200, 200))
      buffer = BytesIO()
      img.save(buffer, format='PNG')
      thumbnail_b64 = base64.b64encode(buffer.getvalue()).decode()

      result = {
          "original_size": {"width": width, "height": height},
          "format": fmt,
          "thumbnail": f"data:image/png;base64,{thumbnail_b64}"
      }
      print(json.dumps(result))
    env:
      IMAGE_PATH: "{{ get('file', 'filepath') }}"
    timeout: 60s
```

</div>

## API integration

<div v-pre>

```yaml
# resources/external-api.yaml
actionId: externalApi
component:
  name: python
  with:
    packages: ["requests"]
    script: |
      import json
      import requests
      import os

      api_key = os.environ.get('EXTERNAL_API_KEY')
      query = os.environ.get('QUERY', '')

      response = requests.post(
          'https://api.example.com/analyze',
          headers={'Authorization': f'Bearer {api_key}'},
          json={'query': query},
          timeout=30
      )
      response.raise_for_status()
      print(json.dumps(response.json()))
    env:
      QUERY: "{{ get('q') }}"
    timeout: 60s
```

</div>

## Check an external Chromium browser

Use the `python` component to check any Chromium browser that you have permission to control and that exposes a browser-level Chrome DevTools Protocol (CDP) WebSocket. For example, [Cloudbrowser](https://cloudbrowser.tv/virtual-browser) provides this URL as a CDP link in the browser settings.

Set `EXTERNAL_BROWSER_WS_URL` in the process environment before you run the workflow. The workflow reads this variable for its own connection. Keep the full URL out of the workflow file and logs.

```yaml
# workflow.yaml
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: external-browser-check
  targetActionId: inspect
```

```yaml
# resources/inspect.yaml
actionId: inspect
name: Inspect an external browser
component:
  name: python
  with:
    pythonVersion: "3.12"
    packages: ["playwright==1.65.2"]
    timeout: 30s
    script: |
      import json
      import os
      from playwright.sync_api import Error, sync_playwright

      endpoint = os.environ.get("EXTERNAL_BROWSER_WS_URL", "")
      if not endpoint.startswith(("ws://", "wss://")):
          raise SystemExit("Set EXTERNAL_BROWSER_WS_URL to your browser WebSocket URL.")

      try:
          with sync_playwright() as pw:
              browser = pw.chromium.connect_over_cdp(endpoint, timeout=15000)
              try:
                  context = browser.new_context()
                  try:
                      page = context.new_page()
                      page.goto("data:text/html,<title>External browser check</title>")
                      print(json.dumps({"title": page.title()}))
                  finally:
                      context.close()
              finally:
                  browser.close()
      except Error:
          raise SystemExit("Could not complete the external browser check.") from None
```

Run `kdeps run workflow.yaml` from the directory with these files. The result contains `"title": "External browser check"`. The script closes its test context and disconnects. The browser and its original tabs stay open.

## Error handling

```python
import json
import sys

try:
    output = {"success": True, "result": process_data(input_data)}
except ValueError as e:
    # The step succeeds. A later step reads success and error
    output = {"success": False, "error": str(e)}
except Exception as e:
    sys.exit(f"processing failed: {e}")  # text on stderr, exit code 1: the step fails

print(json.dumps(output))
```

A non-zero exit fails the call: the error message quotes stderr (`python execution failed: ..., stderr: ...`), and `onError:` on the resource decides what happens next.

## Debugging

```python
import json
import sys

# Stderr is not captured as output -- safe for debug logging
print("Debug: Starting processing...", file=sys.stderr)

result = {"data": "value"}
print(json.dumps(result))  # Only stdout is the resource output
```

## Best practices

- Always output JSON to stdout - when it parses, the resource result is that object. Otherwise it is raw text
- Handle exceptions and output `{"success": false, "error": "..."}` so that the script does not crash
- Use `venvName` to isolate dependencies per resource, and list them under `packages:`
- Set realistic `timeout` values. The default can be too short for ML inference
- Store secrets in env vars, never inline in scripts

## See also

- [python component](/workflow/resources/python) - Core configuration reference
- [exec component](/workflow/resources/exec) - Shell command execution
- [LLM resource](/workflow/resources/llm) - Combine Python with AI
