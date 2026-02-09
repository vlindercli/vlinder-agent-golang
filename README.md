# Hello Agent (Go)

A starter Vlinder agent that greets users, remembers names across sessions, and
fetches fun facts from an LLM.

## Quick start

```bash
# Build the container image
./build.sh

# Run with vlinder
vlinder agent run -p .
```

## How it works

The agent is an HTTP server on port 8080. Vlinder sends user messages as POST
requests and reads the plain-text response.

To call platform services (inference, storage, etc.) the agent makes HTTP calls
to the **bridge** — a sidecar URL provided via `VLINDER_BRIDGE_URL`.

## Bridge helpers

`main.go` defines helper functions for every bridge operation:

| Function | Endpoint | Description |
|----------|----------|-------------|
| `infer(prompt, maxTokens)` | `/infer` | LLM completion |
| `embed(text)` | `/embed` | Text embedding |
| `kvGet(path)` | `/kv/get` | Read KV value |
| `kvPut(path, content)` | `/kv/put` | Write KV value (base64) |
| `kvList(prefix)` | `/kv/list` | List KV keys |
| `kvDelete(path)` | `/kv/delete` | Delete KV key |
| `vectorStore(key, vector, metadata)` | `/vector/store` | Store vector |
| `vectorSearch(vector, limit)` | `/vector/search` | Search vectors |
| `vectorDelete(key)` | `/vector/delete` | Delete vector |
| `delegate(agent, input)` | `/delegate` | Delegate to agent |
| `wait(handle)` | `/wait` | Wait for result |

## Customising

1. Edit `main.go` — change `handleMessage()` to implement your logic
2. Update `agent.toml` — change the name, description, models, and services
3. Rebuild with `./build.sh`
