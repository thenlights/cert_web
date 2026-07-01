# Cert Web

Go web app for SSL certificate checks. Server-driven frontend with **templ** + **Datastar** (SSE), **Chi** backend proxying the [humapi](../humapi) API (Huma).
This code has been written along with cursor, with the code reviewed by hand. Part of the test is to explore how AI works with Go, with results compared with AI used along with PHP.
This codebase uses the companion API written with humapi (which has been instead coded the old way - by hand).
THIS CODEBASE IS A LEARNING EXPERIMENT, do not use in production.

## Requirements

- Go 1.26+
- [templ](https://templ.guide/) CLI: `go install github.com/a-h/templ/cmd/templ@latest`
- humapi running on `:8888`

## Quick start

```bash
# Terminal 1 — certificate API
cd ../humapi && go run .

# Terminal 2 — Cert Web
make run
```

Open [http://localhost:8080](http://localhost:8080).

## Configuration

| Variable     | Default                  | Description           |
|-------------|--------------------------|-----------------------|
| `PORT`      | `8080`                   | Web server port       |
| `HUMAPI_URL`| `http://localhost:8888`  | humapi base URL       |

## Stack

| Layer      | Technology                                      |
|------------|-------------------------------------------------|
| Router     | [chi](https://github.com/go-chi/chi)            |
| Templates  | [templ](https://templ.guide/)                   |
| Reactivity | [Datastar](https://data-star.dev/) + SSE        |
| Styling    | [Bulma](https://bulma.io/) (CDN)                |
| API        | humapi → `GET /certificate/{domain}`, `GET /heartbeat/{server}` |

No npm/bun: Bulma, Datastar, and Font Awesome are loaded from CDN.

## Structure

```
cmd/server/           entrypoint
internal/
  config/             env configuration
  humapi/             HTTP client for humapi
  handler/            page routes and SSE actions
components/           reusable templ components
pages/                page templates
static/               custom CSS
```

## Features

- **Domain search** — input + Search; each lookup appends a certificate card
- **Loading** — waiting card while the API call is in progress
- **Connection indicator** — green/red dot based on `GET /heartbeat/server` (poll every 5s)
- **Theme** — light / dark / system (Bulma `data-theme` + `localStorage`)
- **Navbar** — Sign in and Sign up (placeholders for future auth)

## Development

```bash
make generate   # templ generate
make build      # build to bin/certweb
make tidy       # go mod tidy
```

### Adding an interactive feature

1. Component in `components/` with a stable `id`
2. Handler in `internal/handler/` that reads Datastar signals and responds with SSE
3. Route in `cmd/server/main.go`
4. Wire the UI with `data-on:click`, `data-bind`, etc.

See `.cursor/skills/certweb-dev/` for architectural notes and pitfalls.

## Internal API (certweb)

| Method | Path                        | Description                              |
|--------|-----------------------------|------------------------------------------|
| GET    | `/`                         | Home page                                |
| POST   | `/api/certificate/search`   | Certificate lookup (SSE, `domain` signal)|
| GET    | `/api/heartbeat`            | Update connection indicator (SSE)        |

## License

Apache 2 (aligned with humapi).
