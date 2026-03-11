# Hello Agent (Go)

A starter Vlinder agent that greets users, remembers names across sessions, and
fetches fun facts from an LLM.

## Quick start

```bash
# Build the container image
./build.sh

# Deploy and run
vlinder agent deploy -p .
vlinder agent run hello-agent
```

## How it works

The agent is a Go HTTP server running on port 8080. Vlinder sends user
messages as `POST /invoke` requests and reads the plain-text response.

Platform services (inference, KV storage) are accessed via sidecar DNS
hostnames. The sidecar runs inside the container network and proxies requests
to the appropriate platform workers.

| Hostname | Service |
|----------|---------|
| `sqlite-kv.vlinder.local:3544` | KV object storage |
| `ollama.vlinder.local:3544` | LLM inference (Ollama) |

A `hosts` file is baked into the container image so DNS resolves correctly on
read-only filesystems (e.g. Lambda runtime).

## Project structure

```
agent.toml          # Agent manifest — name, services, storage
main.go             # Agent logic (net/http)
go.mod              # Go module
Dockerfile          # Multi-stage container build
hosts               # DNS entries for sidecar hostnames
build.sh            # Build script (podman)
models/phi3.toml    # Model manifest
```

## Customising

1. Edit `main.go` — change `invoke()` to implement your logic
2. Update `agent.toml` — change the name, description, models, and services
3. Add or change models in `models/`
4. Rebuild with `./build.sh`
