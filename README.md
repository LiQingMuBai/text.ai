# TextAI

A lightweight, high-availability **web live-chat service**. Any website gains a
`text.com`-style chat bubble with a single script tag; agents answer from a
browser console — no app install for either side.

The Go backend, the visitor widget and the agent console compile into **one
static binary** with the front-end embedded via `go:embed`. Runtime state lives
in a single SQLite file, so there are no external services to run.

---

## Highlights

* **Zero-friction embed** — one `<script>` tag, rendered inside a Shadow DOM so
  host-page styles can never leak in or out.
* **Realtime, both ways** — websocket transport with optimistic sending and
  `sent → delivered → read` receipts; end-to-end latency is bounded by the
  network round trip.
* **Multi-agent console** — concurrent logins, least-load routing with a
  round-robin tie-break, manual transfer, live queue and presence counters.
* **History & search** — transcripts persist per conversation; search by
  keyword and visitor id; a page refresh resumes the same thread via a
  `localStorage` fingerprint.
* **Notification when hidden** — the console uses the Notification API and a
  flashing tab title while the tab is in the background.
* **7 locales, light/dark themes** — Simplified & Traditional Chinese, English,
  Japanese, Korean, French, Spanish.
* **Hardened by default** — bcrypt + JWT auth, origin allow-list, `textContent`
  rendering (no XSS), security headers, masked secrets in the startup banner.

---

## Quick start

```bash
git clone <this-repo> textai && cd textai
cp .env.example .env          # then edit TEXTAI_JWT_SECRET and the admin password

make run                      # builds ./textai and starts it
```

Open:

| URL | What |
| --- | --- |
| <http://localhost:8080/> | Service landing page |
| <http://localhost:8080/demo.html> | Third-party embed example |
| <http://localhost:8080/admin/> | Agent console (sign in with the bootstrap admin) |

The bootstrap administrator is created on first start from
`TEXTAI_ADMIN_USER` / `TEXTAI_ADMIN_PASSWORD` and is ignored on later runs.

Try it: open `/demo.html` in one window and `/admin/` in another, send a
message from the widget and reply from the console.

---

## Configuration

All settings come from environment variables, optionally supplied through a
`.env` file next to the binary (a deliberately small parser: `KEY=value`,
`export KEY=value`, quotes and `#` comments; existing environment variables
always win).

| Variable | Default | Purpose |
| --- | --- | --- |
| `TEXTAI_ADDR` | `:8080` | HTTP listen address. |
| `TEXTAI_PUBLIC_URL` | `http://localhost:8080` | Public base URL, used to build the embed snippet and websocket URL. |
| `TEXTAI_ENV` | `development` | `development` or `production` (enables HSTS and the 32-byte JWT secret check). |
| `TEXTAI_JWT_SECRET` | placeholder | Signing key for agent JWTs. **Must be changed.** |
| `TEXTAI_JWT_TTL` | `12h` | Agent session lifetime. |
| `TEXTAI_DB_PATH` | `./data/textai.db` | SQLite file; its directory is created automatically. |
| `TEXTAI_ALLOWED_ORIGINS` | `*` | Comma-separated origin allow-list for REST and websockets. |
| `TEXTAI_ADMIN_USER` / `TEXTAI_ADMIN_PASSWORD` | `admin` / `admin123` | Bootstrap administrator, first run only. |
| `TEXTAI_DEFAULT_SITE_KEY` / `TEXTAI_DEFAULT_SITE_NAME` | `demo-site` / `Demo Site` | Site seeded on first start. |
| `TEXTAI_MAX_CONCURRENT` | `100` | Default open-conversation limit per agent. |
| `TEXTAI_WS_IDLE_TIMEOUT` | `60s` | Go duration; idle time before a socket is considered dead. |

---

## Embedding the widget

Add one line to any page:

```html
<script src="https://chat.example.com/widget.js" data-site="demo-site" async></script>
```

### Script attributes

| Attribute | Description |
| --- | --- |
| `data-site` | Site key the conversation belongs to. Required for auto-init. |
| `data-api` | API origin. Leave empty to infer it from the script `src`; can also be set globally via `window.TEXTAI_API_BASE`. |
| `data-locale` | UI language: `zh-CN`, `zh-TW`, `en`, `ja`, `ko`, `fr`, `es`. |
| `data-theme` | `light` (default), `dark` or `auto` (follows the OS preference). |
| `data-style` | Launcher skin: `bar` (default) renders the full input bar with the round button; `bubble` keeps only the round button — useful on mobile apps and in-app webviews where the bar would take too much room. |
| `data-auto` | Set to `false` to disable auto-init and call the API yourself. |

### JavaScript API

```html
<script src="https://chat.example.com/widget.js" data-site="demo-site" data-auto="false"></script>
<script>
  window.TextAI.init({ locale: 'en', theme: 'dark' });  // returns the widget
  window.TextAI.open();     // open the panel
  window.TextAI.close();    // collapse it
  window.TextAI.destroy();  // remove it entirely
</script>
```

Widget appearance (title, greeting, colours, offline copy) is served by
`GET /api/v1/widget/config`, so it can be customised without touching the
embedding site. Iframe embedding is not required and is intentionally not used.

---

## Deployment

### Option A — single binary

```bash
make build                      # -> ./textai
./scripts/deploy.sh             # build + start in the background
./scripts/deploy.sh stop        # stop it
```

`scripts/deploy.sh` never touches a remote host: it builds and runs locally,
writing the pid to `data/textai.pid` and logs to `data/textai.log`.

### Option B — Docker

```bash
cp .env.example .env            # set TEXTAI_JWT_SECRET and the admin password
docker compose up -d --build    # data persists in the textai-data volume
docker compose down
```

### Reverse proxy

Terminate TLS at your edge (nginx, Caddy, a load balancer) and forward both
`Upgrade` and `Connection` headers so websockets pass through:

```nginx
location / {
    proxy_pass         http://127.0.0.1:8080;
    proxy_http_version 1.1;
    proxy_set_header   Upgrade    $http_upgrade;
    proxy_set_header   Connection "upgrade";
    proxy_set_header   Host       $host;
    proxy_set_header   X-Real-IP  $remote_addr;
}
```

Set `TEXTAI_PUBLIC_URL` to the external HTTPS URL so the generated embed snippet
uses `https://` / `wss://`.

---

## Project layout

```
main.go                  composition root + go:embed of ./web
internal/config          .env loading, validation, masked startup banner
internal/model           entities and the realtime protocol envelope
internal/store           SQLite schema and every SQL statement
internal/hub             live websocket registry (rooms + agent presence)
internal/routing         least-load assignment with round-robin tie-break
internal/service         business rules (sessions, messages, routing, presence)
internal/api             REST endpoints, middleware, websocket frame dispatch
internal/server          final handler: API + embedded assets + security headers
web/widget.js            visitor SDK (Shadow DOM, i18n, reconnect)
web/admin/               agent console (vanilla JS SPA)
web/demo.html            third-party embed example
docs/                    architecture and API reference
```

## Development

```bash
make test      # go test ./...
make race      # go test -race ./...
make vet fmt   # static checks and formatting
```

`internal/api/integration_test.go` boots the full stack over an `httptest`
server and exercises the realtime round trip and the routing strategy.

## Documentation

* [System architecture](docs/architecture.md) — components, message flow, data
  model, security and scaling notes.
* [API reference](docs/api.md) — REST endpoints and the websocket event
  protocol.
