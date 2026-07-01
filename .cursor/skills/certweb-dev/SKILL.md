---
name: certweb-dev
description: Develop and extend the Cert Web Go app (Chi, templ, Datastar, Bulma). Use when adding pages, components, handlers, or humapi integration in certweb.
---

# Cert Web Development

## Quick start

```bash
# humapi must be running on :8888
cd ../humapi && go run .

# certweb
make generate   # templ generate
make run        # :8080
```

## Add a new interactive feature

1. **Component** — `components/my_widget.templ` with stable `id`
2. **Handler** — `internal/handler/my_widget.go`: read signals, call humapi if needed, SSE patch
3. **Route** — register in `cmd/server/main.go`
4. **Wire UI** — `data-on:click="@post('/api/...')"` in page or component

## SSE patch patterns

| Goal | Options |
|------|---------|
| Append card | `WithModeAppend()`, `WithSelector("#results")` |
| Replace element | default outer morph by element `id` |
| Remove loading | `sse.RemoveElement("#loading-{id}")` |
| Update indicator | morph `#connection-status`; poll via `data-on-interval__duration.5s__leading` |

## humapi reference

- OpenAPI: `http://localhost:8888/openapi.json`
- Certificate: `GET /certificate/{domain}` → `{ "info": "<json string>" }`
- Heartbeat: `GET /heartbeat/server` → `{ "message": "Subsystem [server] > Operational" }`

## Note architetturali

Per decisioni di design, pitfalls Datastar e roadmap feature, vedi [reference.md](reference.md).

## Checklist before finishing

- [ ] `templ generate` run (or `make generate`)
- [ ] `go build ./...` passes
- [ ] No npm dependencies added
- [ ] New UI strings in English
