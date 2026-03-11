# Vlinder Agent Template — Go

This is a starter template for building a Vlinder agent in Go.

## References

- Documentation: https://vlindercli.dev
- Source code: https://github.com/vlindercli

## Agent pattern

Agents are OCI containers that expose two HTTP endpoints:

- `POST /invoke` — receives user input as the request body, returns plain-text response
- `GET /health` — returns 200 when the agent is ready

The platform manages the agent lifecycle. Agents do not manage their own state persistence or service discovery.

## Platform services

Services are accessed via DNS hostnames provided by a sidecar. The hostname
encodes the backend and service type:

| Hostname pattern | Example | Protocol |
|------------------|---------|----------|
| `<backend>-kv.vlinder.local:3544` | `sqlite-kv.vlinder.local:3544` | POST `/get`, `/put`, `/list`, `/delete` |
| `<backend>-vec.vlinder.local:3544` | `sqlite-vec.vlinder.local:3544` | POST `/store`, `/search`, `/delete` |
| `<provider>.vlinder.local:3544` | `ollama.vlinder.local:3544` | OpenAI-compatible `/v1/chat/completions` or Ollama `/api/embed` |
| `<provider>.vlinder.local:3544` | `openrouter.vlinder.local:3544` | OpenAI-compatible `/v1/chat/completions` |

A `hosts` file must be baked into the container so hostnames resolve to 127.0.0.1 (the sidecar).

## agent.toml

The manifest declares the agent's name, runtime, storage backends, required models, and services. See https://vlindercli.dev for the full reference.

## Models

Model manifests live in a `models/` directory alongside `agent.toml`. Each `.toml` file declares a model's name, type (`inference` or `embedding`), provider (`ollama` or `openrouter`), and `model_path`.

## Debugging and troubleshooting

All runtime state lives under `~/.vlinder/`:

- `~/.vlinder/conversations/` — full conversation history for every agent run. Each session contains the complete sequence of events (invocations, service requests, responses, completions). Start here when debugging — the conversation payloads show exactly what the agent received and returned at every step.
- `~/.vlinder/logs/` — structured JSONL system logs. Check these for platform-level errors (container failures, service timeouts, queue issues) that don't appear in conversation payloads.

When an agent fails, read the conversation data first to understand what happened, then check logs for infrastructure-level context.

### Podman issues

Agents run as OCI containers via Podman. Common issues:

- **Podman machine not running:** `podman machine start` — the VM must be running before `vlinder agent run`.
- **Image not found:** make sure `./build.sh` completed successfully. Check with `podman images`.
- **Container won't start:** check `podman logs <container-id>` for crash output. The agent must bind to `0.0.0.0:8080`, not `127.0.0.1:8080`.
- **Socket issues:** if vlinder can't reach Podman, check `podman machine inspect` for the socket path and ensure `config.toml` has the correct `[runtime] podman_socket` if it's non-default.
- **DNS not resolving inside container:** make sure the `hosts` file is baked into the image via `COPY hosts /etc/hosts` in the Dockerfile.

### NATS issues

The platform uses NATS for message passing between workers. The daemon starts an embedded NATS server by default.

- **Connection refused:** make sure `vlinderd` (the daemon) is running. The default NATS address is `nats://127.0.0.1:4222`.
- **Timeouts:** if agent invocations hang, check `~/.vlinder/logs/` for queue-related errors. The agent container may not be responding on `/invoke`.
- **Config mismatch:** ensure `config.toml` has a `[queue]` section with the correct NATS URL.

### Ollama issues

Ollama must be running locally for agents that use it for inference or embedding.

- **Ollama not running:** `ollama serve` — must be running before the agent tries inference.
- **Model not pulled:** `ollama pull phi3` (or whichever model). Inference will fail if the model isn't available locally.
- **Wrong model name:** the model name in `main.go` must match what Ollama has. Check with `ollama list`.
- **Timeouts:** large models can be slow on first load. If the agent gets a timeout on the first invocation, try a longer timeout or invoke again after the model is warm.

## Build and run

```bash
./build.sh                          # Build the OCI image
vlinder agent deploy -p .           # Register the agent with the platform
vlinder agent run hello-agent       # Start an interactive session
```
