# super-logger

Beam your logs from anywhere on earth (or space, we don't judge).

A tiny Go service you point ngrok at. POST messages, watch them show up in your terminal with colors, levels, source labels, and unsolicited commentary.

## Run

```bash
go run .
# or
PORT=9090 go run .
```

## Send logs

```bash
# basic
curl -X POST http://localhost:8080/ \
  -H "Content-Type: application/json" \
  -d '{"message": "deploy started"}'

# with all the bells
curl -X POST http://localhost:8080/ \
  -H "Content-Type: application/json" \
  -d '{
    "message": "connection pool exhausted",
    "level": "error",
    "source": "db-primary",
    "timestamp": "2026-03-04T10:30:00Z"
  }'
```

## Fields

| Field | Required | Description |
|-------|----------|-------------|
| `message` | yes | The log content |
| `timestamp` | no | RFC3339. Auto-fills UTC if omitted |
| `source` | no | Origin label (e.g. `grafana`, `ci-runner`, `my-laptop`) |
| `level` | no | `info` `warn` `error` `debug` `party` |

## Levels

- **info** — cyan prefix, default vibes
- **warn** — yellow, something's off
- **error** — red, things are on fire
- **debug** — gray, for the curious
- **party** — magenta with sparkles, for the wins

## With ngrok

```bash
ngrok http 8080
# then from anywhere:
curl -X POST https://your-id.ngrok.io/ \
  -H "Content-Type: application/json" \
  -d '{"message": "hello from production", "source": "prod-east"}'
```

## Endpoints

| Method | Path | Description |
|--------|------|-------------|
| POST | `/` | Log a message |
| GET | `/health` | Vibe check |
