# ConfigSync

ConfigSync is a **real-time configuration service** inspired by systems like Consul and etcd.

It supports:
- Versioned configuration
- WebSocket-based live updates
- Selective key watching
- Rollback to previous versions
- API-key–protected write operations

---

## Architecture Overview

**Read paths**
- `GET /config`
- `GET /ws` (WebSocket subscription)

**Write paths (secured)**
- `POST /config/update`
- `POST /config/rollback`

Writes require an API key via `X-API-Key` header.

---

## Project Structure

```
configsync/
├── cmd/server/main.go          # HTTP entrypoint + auth
├── internal/config/types.go    # Config model
├── internal/config/store.go    # Versioned config store + rollback
├── internal/ws/hub.go          # WebSocket client registry
├── internal/ws/handler.go      # WS protocol handling
├── go.mod
├── go.sum
```

---

## Setup

### Requirements
- Go 1.22+
- websocat (for WebSocket testing)

### Install dependencies
```bash
go mod tidy
```

### Set API Key
```bash
export CONFIGSYNC_API_KEY=super-secret-key
```

### Run server
```bash
go run cmd/server/main.go
```

---

## Testing Commands

### Read config
```bash
curl http://localhost:8087/config
```

### Open WebSocket subscription
```bash
websocat ws://localhost:8087/ws
```

Subscribe to keys:
```json
{"watch":["feature_x","max_items"]}
```

### Update config (authorized)
```bash
curl -X POST http://localhost:8087/config/update   -H "X-API-Key: super-secret-key"   -H "Content-Type: application/json"   -d '{"feature_x":"on","max_items":"100"}'
```

### Rollback to version 2
```bash
curl -X POST http://localhost:8087/config/rollback   -H "X-API-Key: super-secret-key"   -H "Content-Type: application/json"   -d '{"version":2}'
```

---

## Key Concepts

- **Atomic updates** using mutex-protected store
- **Diff-based broadcasting** to reduce noise
- **Version snapshots** for safe rollback
- **Edge-based authentication**
- **Zero shared mutable maps** (clone-on-write)

---

## Status

Production-grade prototype  
Day 9 completed ✅

