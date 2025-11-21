# procwatch

A lightweight process supervisor with health monitoring, restart backoff, and a JSON status API.

`procwatch` runs one or more long-lived commands, watches their lifecycle, restarts them after failure, evaluates health checks, and exposes current process state over HTTP.

## Features

- Manage multiple child processes from one config file
- Health checks via `tcp://`, `http://`, or `exec:`
- Automatic restart with per-process backoff
- Signal-aware shutdown using `SIGINT` and `SIGTERM`
- JSON status API at `/status`
- Stable, name-sorted status output for easier polling and diffing
- Small, readable config format

## Build

```bash
go build -o procwatch .
```

## Usage

```bash
procwatch --config examples/procwatch.yml
```

Then query:

```bash
curl http://127.0.0.1:8091/status
```

## Config format

```yaml
api_addr: 127.0.0.1:8091

process:
  name: demo-http
  command: /bin/sh
  args: -c,python3 -m http.server 8080
  health: http://127.0.0.1:8080
  restart_delay: 2s

process:
  name: worker
  command: /bin/sh
  args: -c,sleep 30
  health: exec:true
  restart_delay: 5s
```

## Status payload

`/status` returns a JSON document with the current state of each managed process, including PID, running state, restart count, health state, and the last exit or health error.

## Tests

```bash
GOCACHE=/tmp/gocache-procwatch go test ./...
```

## Notes

The config parser is intentionally narrow. It handles the fields this project needs and keeps the supervisor logic easy to follow without bringing in third-party parsing dependencies.
