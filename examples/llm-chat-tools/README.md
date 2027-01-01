# LLM Chat with Tools

Interactive LLM chat (`interactive` input source) with **13 built-in tools**. The LLM can call any tool
automatically when it needs factual data or computation.

## Tools Available

| Tool | Description |
|------|-------------|
| `calculate` | Math: arithmetic, functions (sqrt, sin, log, factorial...), constants (pi, e) |
| `get_weather` | Current weather for any city (mock — connect real API for production) |
| `get_time` | Current date/time for a timezone (UTC, EST, PST, CET, IST, JST...) |
| `convert_units` | Length, weight, speed, volume, area, temperature, data sizes |
| `analyze_text` | Word/sentence count, readability score, top words, reading time |
| `format_json` | Validate and pretty-print JSON, optional key sorting |
| `base64` | Encode or decode Base64 (standard or URL-safe) |
| `parse_url` | Parse URL components or encode/decode URL strings |
| `hash` | MD5, SHA1, SHA256, SHA512, SHA3, BLAKE2 hashes and HMACs |
| `random` | Numbers, floats, passwords, UUIDs, hex tokens, dice, coin, choices |
| `render_markdown` | Render Markdown to plain text or HTML |
| `analyze_csv` | CSV table with column summaries and row counts |
| `convert_color` | Convert a color between HEX, RGB, HSL, HSV and CSS names |

## Run

```bash
kdeps run workflow.yaml --dev
```

The model is `ministral3` (3.2 GB, downloads on the first message). `llama3.2` calls no tools. Most tools are Python steps, and kdeps needs [uv](https://docs.astral.sh/uv/getting-started/installation/) for them: `kdeps doctor` gives the command to install it.

The chat starts an interactive REPL:

```
You: What is the SHA256 hash of "hello world"?
Assistant: The SHA256 hash of "hello world" is b94d27b9...

You: Convert 100 km to miles
Assistant: 100 km = 62.137119 miles

You: Roll 3d6
Assistant: Your 3d6 rolls: [4, 2, 6] — Total: 12

You: /quit
```

Type `/quit` or `/exit` to end the session.

## Example Prompts

```
What is sqrt(2) raised to the power of 10?
What's the weather in Tokyo?
What time is it in IST right now?
Convert 5 pounds to kilograms
Analyze this text: The quick brown fox jumps over the lazy dog.
Format this JSON: {"name":"Alice","age":30}
Base64 encode "Hello, KDeps!"
Parse https://example.com/search?q=kdeps&page=2
What is the SHA256 hash of "hello world"?
Generate 5 random UUIDs
Pick a random item from: pizza,sushi,tacos,burger
```

## Structure

```
llm-chat-tools/
|- workflow.yaml           # sources: [interactive]
+- resources/
   |- 01-calculator.yaml   # calcTool
   |- 02-weather.yaml      # weatherTool
   |- 03-time.yaml         # timeTool
   |- 04-unit-converter.yaml  # unitConverterTool
   |- 05-text-analyzer.yaml   # textAnalyzerTool
   |- 06-json-formatter.yaml  # jsonFormatterTool
   |- 07-base64.yaml          # base64Tool
   |- 08-url-parser.yaml      # urlParserTool
   |- 09-hash.yaml            # hashTool
   |- 10-random.yaml          # randomTool
   |- 11-chat.yaml            # main chat resource with all tools
   |- 12-markdown.yaml        # markdownTool, calls components/markdown-renderer
   |- 13-csv.yaml             # csvTool, calls components/csv-analyzer
   +- 14-color.yaml           # colorTool, calls components/color-converter
```

## API Server Mode

To serve HTTP instead, change `deploy:` in `workflow.yaml`:

```yaml
deploy:
  input:
    sources: [api]
  apiServer:
    portNum: 16401
    routes:
      - path: /api/v1/llm-chat-tools
        methods: [POST]
```

Then query:

```bash
curl -X POST 'http://localhost:16401/api/v1/llm-chat-tools?message=What+is+pi+times+2' \
  -H "Authorization: Bearer $(kdeps config --token)"
```
