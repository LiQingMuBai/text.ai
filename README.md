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

TextAI ships as **one static binary** with the visitor widget, the agent console
and the platform console embedded via `go:embed`. There is no runtime
dependency: state lives in a SQLite file, so a host only needs the binary, a
`.env` file and a TLS-terminating reverse proxy.

### Choose a method

| Method | When to use | Extra dependencies | Recommended |
| --- | --- | --- | --- |
| **systemd** | A standard Linux server (Ubuntu / Debian / CentOS / Rocky) | none | ⭐ yes |
| **PM2** | A host already managed with PM2 | Node.js + npm | — |
| **Docker** | A host with a Docker Engine already installed | Docker + Compose v2 | — |

Not sure? Pick **systemd** — it needs nothing extra and gives you boot
autostart plus crash recovery for free.

### Host requirements

* Linux `x86_64` (amd64), ≥ 512 MB RAM, ≥ 2 GB disk.
* Open only `22` (SSH), `80` (HTTP) and `443` (HTTPS) in your firewall /
  security group. The application port (`8090`) must stay private — only the
  local reverse proxy talks to it.
* A domain already resolving to the host, plus an HTTPS certificate.

### The `deploy/` package

Everything an operator needs lives in [`deploy/`](deploy/) — a ready-to-run
bundle (no Go toolchain required). Keep the whole directory on the server in a
fixed location (e.g. `/root/textai-deploy`); the upgrade, backup and restore
scripts all depend on it.

```
deploy/
├── install.sh          # one-click install (systemd | pm2 | docker)
├── update.sh           # one-click upgrade
├── backup.sh           # one-click backup
├── restore.sh          # one-click restore
├── healthcheck.sh      # one-click health probe
├── uninstall.sh        # one-click removal
├── common.sh           # shared library (do not run directly)
├── .env.example        # configuration template
├── SHA256SUMS          # integrity checksums for bin/textai
├── bin/textai          # pre-built linux/amd64 binary
├── systemd/textai.service
├── pm2/ecosystem.config.js
├── docker/Dockerfile
├── docker/docker-compose.yml
└── nginx/textai.conf   # reverse-proxy template
```

### Local / single-server quick start

```bash
make build                      # -> ./textai  (CGO disabled, fully static)
./scripts/deploy.sh             # build + start in the background
./scripts/deploy.sh stop        # stop it
```

`scripts/deploy.sh` never touches a remote host: it builds and runs locally,
writing the pid to `data/textai.pid` and logs to `data/textai.log`.

### Production install (systemd, recommended)

**1. Upload the package.**

```bash
tar czf textai-deploy.tar.gz deploy
scp textai-deploy.tar.gz root@<server-ip>:/root/
```

**2. Unpack and verify on the server.**

```bash
cd /root
tar xzf textai-deploy.tar.gz
mv deploy textai-deploy
cd textai-deploy
sha256sum -c SHA256SUMS      # expect: bin/textai: OK
chmod +x *.sh
```

**3. Run the installer.**

```bash
sudo ./install.sh systemd
```

The script verifies the binary checksum, generates a `.env`, and then asks three
questions (press Enter to keep the defaults and edit `/opt/textai/.env` later):

```
  1) 对外访问域名   [https://chat.example.com]: https://chat.example.com
  2) 后台管理员密码 [留空自动生成]           :
  3) 允许嵌入挂件的站点(逗号分隔) [可留空]    : https://www.example.com
```

A random `TEXTAI_JWT_SECRET` is always generated for you. If you leave the admin
password blank the script prints a generated password once — **save it
immediately**. A successful run ends with `[  ok  ] 服务响应正常`.

Service management:

```bash
systemctl status textai      # status
systemctl restart textai     # restart
systemctl stop textai        # stop
journalctl -u textai -f      # live logs (Ctrl+C to exit)
```

The unit runs as an unprivileged `textai` user, restarts on any exit, and can
only write to `/opt/textai/data` (see
[deploy/systemd/textai.service](deploy/systemd/textai.service)).

### Production install — PM2

```bash
node -v || echo "install Node.js first"
npm install -g pm2               # only if pm2 is missing
sudo ./install.sh pm2
```

```bash
pm2 list                     # processes
pm2 logs textai              # live logs
pm2 restart textai           # restart
```

The installer also wires up PM2 boot autostart via `pm2 startup && pm2 save`.

### Production install — Docker

```bash
docker version && docker compose version    # required
sudo ./install.sh docker
```

```bash
docker ps                    # container status
docker logs -f textai        # live logs
docker restart textai        # restart
```

In Docker mode the SQLite database persists in the `textai-data` volume (removing
the container does **not** lose data) and the config stays in the package
directory (`/root/textai-deploy/.env`).

### Configuration

All runtime settings live in `.env` (systemd/PM2: `/opt/textai/.env`, Docker:
`/root/textai-deploy/.env`):

```bash
sudo vi /opt/textai/.env
```

At minimum verify these three values:

| Key | Set it to |
| --- | --- |
| `TEXTAI_PUBLIC_URL` | Your real domain, starting with `https://`, no trailing slash. Must match the browser address bar exactly. |
| `TEXTAI_ALLOWED_ORIGINS` | Comma-separated list of sites allowed to embed the widget. **Never `*` in production.** |
| `TEXTAI_ADMIN_PASSWORD` | Admin login password. Only honoured on first start; change it in the console afterwards. |

Full reference:

| Variable | Default | Purpose |
| --- | --- | --- |
| `TEXTAI_ADDR` | `127.0.0.1:8090` | HTTP listen address. Keep it loopback-only behind the proxy. |
| `TEXTAI_PUBLIC_URL` | `https://chat.example.com` | Public base URL, used to build the embed snippet and websocket URL. |
| `TEXTAI_ENV` | `production` | `development` or `production` (enables HSTS and the 32-byte JWT secret check). |
| `TEXTAI_JWT_SECRET` | auto-generated | JWT signing key, ≥ 32 bytes. Never expose it. |
| `TEXTAI_JWT_TTL` | `12h` | Agent session lifetime (Go duration). |
| `TEXTAI_DB_PATH` | `./data/textai.db` | SQLite file; its directory is created automatically. |
| `TEXTAI_ALLOWED_ORIGINS` | — | Origin allow-list for REST and websockets. |
| `TEXTAI_ADMIN_USER` / `TEXTAI_ADMIN_PASSWORD` | `admin` | Bootstrap administrator, first run only. |
| `TEXTAI_DEFAULT_SITE_KEY` / `TEXTAI_DEFAULT_SITE_NAME` | `demo-site` / `Demo Site` | Site seeded on first start. |
| `TEXTAI_MAX_CONCURRENT` | `100` | Default open-conversation limit per agent. |
| `TEXTAI_WS_IDLE_TIMEOUT` | `60s` | Idle time before a socket is considered dead. |
| `TEXTAI_QUEUE_TIMEOUT` | `10m` | Auto-close a queued conversation after this idle time; `0` disables it. |
| `TEXTAI_CAPTCHA_ENABLED` | `true` | Require an arithmetic captcha on console login. |

> After editing `.env`, restart the service. `TEXTAI_ADDR=127.0.0.1:8090`
> (loopback only) is correct for production — do not change it to `0.0.0.0`.

**Optional multi-tenant platform.** Setting `TEXTAI_ROOT_DOMAIN` enables
host-based routing: the bare root domain serves the platform console and every
`<label>.<root-domain>` serves one company. See the commented block at the end
of [.env.example](.env.example) (`TEXTAI_PLATFORM_USER`, `TEXTAI_PLATFORM_SECRET`,
`TEXTAI_TENANTS_FILE`, `TEXTAI_TENANTS_DIR`) and
[docs/dedicated-database-design.md](docs/dedicated-database-design.md).

### Reverse proxy + HTTPS (Nginx)

Websockets are mandatory, so the proxy must forward the `Upgrade` and
`Connection` headers. A complete, commented template is provided at
[deploy/nginx/textai.conf](deploy/nginx/textai.conf):

```bash
sudo cp /root/textai-deploy/nginx/textai.conf /etc/nginx/conf.d/textai.conf
sudo vi /etc/nginx/conf.d/textai.conf      # replace chat.example.com (4 places) + cert paths
sudo nginx -t && sudo systemctl reload nginx
```

Key points from the template:

* Port `80` only redirects to HTTPS and keeps `/.well-known/acme-challenge/` for
  certificate issuance.
* The upstream is fixed at `127.0.0.1:8090` and must match the port in
  `TEXTAI_ADDR`.
* The `Upgrade`/`Connection` pair plus `proxy_http_version 1.1` are what make
  websockets work; long read/send timeouts (3600s) keep idle chats alive.

Minimal snippet if you write your own config:

```nginx
location / {
    proxy_pass         http://127.0.0.1:8090;
    proxy_http_version 1.1;
    proxy_set_header   Upgrade    $http_upgrade;
    proxy_set_header   Connection $connection_upgrade;
    proxy_set_header   Host       $host;
    proxy_set_header   X-Real-IP  $remote_addr;
    proxy_set_header   X-Forwarded-Proto $scheme;
    proxy_read_timeout 3600s;
}
```

Certificate paths: the template uses `/etc/letsencrypt/live/<domain>/`. If you
issue certificates with the 宝塔 (BT) panel, point `ssl_certificate` at
`.../fullchain.pem` and `ssl_certificate_key` at `.../privkey.pem` under
`/www/server/panel/vhost/cert/<domain>/`.

### Verification

```bash
# 1) Health endpoint -> 200 + {"status":"ok",...}
curl -i https://chat.example.com/api/v1/health

# 2) Landing page -> 200
curl -I https://chat.example.com/

# 3) Widget script -> 200, Content-Type contains javascript
curl -I https://chat.example.com/widget.js

# 4) WebSocket route -> 401 without a token means the proxy forwards correctly
curl -i -N -H "Connection: Upgrade" -H "Upgrade: websocket" \
     -H "Sec-WebSocket-Version: 13" -H "Sec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==" \
     https://chat.example.com/ws
```

Manual check: sign in at `https://chat.example.com/admin/`, open
`https://chat.example.com/demo.html`, send a message from the widget and reply
from the console.

### Day-2 operations

All scripts auto-detect how the service was installed (systemd / PM2 / Docker).

| Task | Command |
| --- | --- |
| Health probe | `sudo ./healthcheck.sh` |
| Upgrade | `sudo ./update.sh` |
| Backup | `sudo ./backup.sh [target-dir]` |
| Restore | `sudo ./restore.sh backups/textai-backup-<ts>.tar.gz` |
| Uninstall | `sudo ./uninstall.sh [--purge]` |
| systemd logs | `journalctl -u textai -n 200 --no-pager` |
| PM2 logs | `pm2 logs textai --lines 200` |
| Docker logs | `docker logs textai --tail 200` |

**Upgrade** verifies the new binary, backs up the old one
(`textai.bak.<timestamp>`), replaces it, restarts and health-checks. To roll back:

```bash
sudo ls -l /opt/textai/textai.bak.*
sudo cp /opt/textai/textai.bak.<timestamp> /opt/textai/textai
sudo systemctl restart textai        # or: pm2 restart textai / docker restart textai
```

**Backup** produces `textai-backup-<timestamp>.tar.gz` (database + config). A
daily cron entry:

```bash
0 3 * * * /root/textai-deploy/backup.sh /opt/textai-backups >/dev/null 2>&1
```

**Restore** stops the service, replaces the database, starts it and health-checks.

`sudo ./uninstall.sh` removes the service but keeps data and config;
`sudo ./uninstall.sh --purge` deletes everything (irreversible).

### Troubleshooting

| Symptom | Where to look |
| --- | --- |
| Service will not start | Check the logs. Most common cause: `TEXTAI_JWT_SECRET` shorter than 32 bytes in production mode. |
| Domain returns 502 | Backend down, or the `.env` port differs from the Nginx `upstream`. Test `curl http://127.0.0.1:8090/api/v1/health`. |
| Chat spins / messages stuck | Websocket blocked. Verify the `Upgrade` / `Connection` lines are present in the Nginx config. |
| Widget does not appear on a third-party site | That origin is missing from `TEXTAI_ALLOWED_ORIGINS`. |
| Config change has no effect | `.env` edits require a service restart. |
| HTTPS certificate errors | Run `nginx -t`; confirm the security group allows 80/443. |
| Forgot the admin password | Use the password printed at install time, or reinitialise the database (loses history). |

### Version branches

Each released milestone is preserved on its own branch so a specific version can
be checked out and deployed in isolation:

| Branch / tag | Meaning |
| --- | --- |
| `main` | Latest development line (default). |
| `v1.0.0` | First release — single-tenant live chat. |
| `milestone-2.0.0` | Milestone 2. |
| `milestone3.0.0` | Milestone 3. |
| `stable-1.0.0` | Current stable release. |

```bash
git clone https://github.com/LiQingMuBai/text.ai.git
cd text.ai
git checkout stable-1.0.0        # or v1.0.0 / milestone-2.0.0 / milestone3.0.0
```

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

## License

TextAI is released under the **Apache License, Version 2.0**. You are free to
use, modify and redistribute it, including for commercial purposes, provided you
keep the copyright and license notices and state any changes you make.

* Full license text: [LICENSE](LICENSE)
* Copyright and third-party attributions: [NOTICE](NOTICE)

```
Copyright 2026 TextAI

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
```
