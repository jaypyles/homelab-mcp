# homelab-mcp

Read-only **homelab control plane** for agents: service inventory, URLs, integration hints, and HTTP health probes. Ships as **streamable HTTP MCP** (same listener as `GET /healthz`).

Domain MCPs (Yamtrack, Searxng, …) stay separate; homelab-mcp answers *what exists, where it lives, is it up*.

Use it when an agent needs inventory lookup, health checks, or REST/MCP escape hatches without hard-coding service URLs.

## Quick start

```bash
export INVENTORY_PATH=./inventory/media.yaml   # from compose repo
go run ./cmd/homelab-mcp
```

```bash
docker build -t homelab-mcp .
docker run --rm -p 8080:8080 \
  -v "$PWD/../compose/inventory:/inventory:ro" \
  -e HOMELAB_MCP_TOKEN=dev-token \
  homelab-mcp
```

GHCR: `ghcr.io/jaypyles/homelab-mcp:latest` (also tagged by git SHA on `main`)

## Environment

| Variable | Default | Description |
|----------|---------|-------------|
| `ADDR` | `:8080` | HTTP listen address |
| `MCP_PATH` | `/mcp` | Streamable MCP path |
| `INVENTORY_PATH` | `/inventory` | Directory of `*.yaml` or a single inventory file |
| `HOMELAB_MCP_TOKEN` | *(empty)* | If set, `Authorization: Bearer` required on MCP |
| `SECRETS_PATH` | `/run/secrets` | Directory of API key files (see below) |
| `API_REQUEST_TIMEOUT` | `20s` | REST proxy per-request timeout |
| `MCP_PROXY_SERVICES` | `yamtrack` | Comma-separated inventory service keys to **proxy** upstream MCP tools (`none` disables). Use `*` for every service with `integrations.mcp`. |
| `YAMTRACK_MCP_HOST` | `127.0.0.1:23848` | `Host` header when MCP URL uses docker hostname `yamtrackt` |
| `HEALTH_TIMEOUT` | `5s` | Per-probe HTTP timeout |
| `HEALTH_WORKERS` | `8` | Concurrent health checks |

### REST proxy secrets

URLs come from inventory (`urls.internal`). Keys are read from `SECRETS_PATH/<name>` (compose inventory `integrations.api.secret`) or env overrides:

| Service | Secret file | Env overrides |
|---------|-------------|----------------|
| Sonarr | `sonarr_api` | `SONARR_API_KEY` |
| Radarr | `radarr_api` | `RADARR_API_KEY` |
| Jellyfin | `jellyfin_api` | `JELLYFIN_API_KEY` |
| Yamtrack | `yamtrack_integration_token` | `YAMTRACK_TOKEN` |
| qBittorrent | `qb_webui` (`user:pass` or two lines) | `QB_USERNAME` / `QB_PASSWORD` |

## MCP tools

| Tool | Purpose |
|------|---------|
| `homelab_list_services` | Optional `tag` filter |
| `homelab_describe_service` | `id` = `media.yamtrack` or `yamtrack` |
| `homelab_health_summary` | Optional `id` or `tag` |
| `homelab_sonarr_api_request` | Sonarr REST escape hatch (`/api/v3/...`) |
| `homelab_radarr_api_request` | Radarr REST escape hatch |
| `homelab_jellyfin_api_request` | Jellyfin REST escape hatch |
| `homelab_qb_api_request` | qBittorrent WebUI (`/api/v2/...`) |
| `homelab_yamtrack_api_request` | Yamtrack REST; use `{token}` in path |
| `homelab_rdg_sync` | RDG `POST /sync` on inventory node (`media`, `nginx`) |
| `homelab_rdg_ps` | RDG `GET /ps` |
| `homelab_rdg_logs` | RDG service logs (`service`, optional `tail`) |
| `homelab_rdg_restart` | RDG restart all or one stack (`pull` = image pull + recreate) |

### Proxied domain MCP tools

When `MCP_PROXY_SERVICES` includes `yamtrack`, homelab-mcp connects to inventory `integrations.mcp.url` at startup and re-exposes upstream tools **with the same names** (e.g. `yamtrack_list_media`). MCP clients see `homelab__yamtrack_list_media` when the server id is `homelab`.

Upstream **transport** auth uses inventory `integrations.mcp.auth` under `SECRETS_PATH` (e.g. `yamtrack_user_token` → `Authorization: Bearer` on `/mcp`).

When the same service has `integrations.api.secret`, homelab-mcp injects that value as the proxied tool argument `token` on each call (Yamtrack requires this integration key separately from MCP Bearer auth).

Set `MCP_PROXY_SERVICES=none` to disable. Use `*` to proxy every inventory entry with `integrations.mcp`.

## Inventory

The [compose](https://github.com/jaypyles/compose) repo holds `inventory/<node>.yaml`. Mount that directory at `/inventory` in the container.

Service ids: `{node}.{service_key}` (e.g. `media.yamtrack`).

## Discord bot

```json
"mcp": {
  "servers": {
    "homelab": {
      "type": "http",
      "url": "http://homelab-mcp:8080/mcp",
      "headers": { "Authorization": "Bearer <HOMELAB_MCP_TOKEN>" }
    }
  }
}
```

### RDG inventory

Per-node top-level block in `inventory/<node>.yaml`:

```yaml
rdg:
  url: http://192.168.50.130:6005
  auth: rdg_token
```

Bearer auth is **only** sent when inventory `rdg.auth` names a secret file **and** that secret is non-empty — omit `auth` when the gateway has no `RDG_TOKEN` (same as open `rdg` CLI with no `--token`). Override URL with `RDG_<NODE>_URL`. Env: `RDG_TIMEOUT`, `RDG_PULL_TIMEOUT`.