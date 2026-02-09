#!/usr/bin/env bash
set -euo pipefail
podman build -t localhost/hello-agent:latest .
