# TextAI — API Reference

Base URL: `TEXTAI_PUBLIC_URL` (default `http://localhost:8080`).

* **REST** — JSON over HTTPS. Bodies are limited (`8 KiB` for a session, `4 KiB`
  for auth/admin, `2 KiB` for a transfer, `1 KiB` for a status change).
* **Realtime** — a single websocket endpoint, `GET /ws`, carrying JSON frames.

Every error response uses one shape:

```json
{ "code": "invalid_token", "message": "agent authentication required" }
```

Authenticated endpoints expect `Authorization: Bearer <jwt>`. A short-lived
visitor token may alternatively be passed as `?token=` on `/ws`.

---

## 1. REST endpoints

### Public

| Method | Path | Description |
| --- | --- | --- |
| `GET` | `/api/v1/health` | Liveness probe. |
| `GET` | `/api/v1/widget/config` | Appearance contract for the embeddable widget. |
| `POST` | `/api/v1/visitor/session` | Open or resume a visitor conversation. |
| `POST` | `/api/v1/auth/login` | Exchange credentials for an agent JWT. |

#### `GET /api/v1/health`

```json
{ "status": "ok", "time": "2026-11-04T09:12:33.481Z" }
```

#### `GET /api/v1/widget/config`

Query: `siteKey` (optional, defaults to `TEXTAI_DEFAULT_SITE_KEY`).

Text fields (`title`, `subtitle`, `placeholder`, `offlineMessage`) are empty
unless a site overrides them: the widget ships its own translations for all
seven locales and falls back to those when a field is blank. `greeting` is the
exception — it ships with a default English welcome message so every site has
one out of the box, and a site may override or clear it through its config.

```json
{
  "site": "demo-site",
  "title": "",
  "subtitle": "",
  "greeting": "Hi! Welcome to our support desk — we're here 24/7 to help protect your assets. We'll never ask for your password or recovery phrase.",
  "placeholder": "",
  "primaryColor": "#0b0b0c",
  "position": "right",
  "theme": "light",
  "locale": "en",
  "offlineMessage": "",
  "poweredBy": "",
  "showBranding": false,
  "widgetUrl": "http://localhost:8080/widget.js",
  "websocketUrl": "ws://localhost:8080/ws",
  "historyPageSize": 50
}
```

#### `POST /api/v1/visitor/session`

Creates the visitor (idempotent on `visitorId`), opens a conversation if none is
active and returns the transcript. `visitorId` is the browser fingerprint kept
in `localStorage`, which is what makes a page refresh resume the same thread.

```json
{
  "siteKey": "demo-site",
  "visitorId": "vis_9f1c24a7b3d0",
  "name": "Bob",
  "meta": { "page": "/pricing" }
}
```

Response `200`:

```json
{
  "visitor": { "id": "vis_9f1c24a7b3d0", "siteKey": "demo-site", "name": "Bob" },
  "conversation": {
    "id": "conv_4a91c7e0f2b3",
    "siteKey": "demo-site",
    "visitorId": "vis_9f1c24a7b3d0",
    "agentId": "agt_a12b...",
    "status": "open",
    "createdAt": "2026-11-04T09:12:33Z",
    "updatedAt": "2026-11-04T09:12:33Z"
  },
  "history": [],
  "agentOnline": true,
  "queuePosition": 0,
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "expiresAt": "2026-11-04T21:12:33Z"
}
```

`status` is `queued` when no agent is available; `queuePosition` is then the
1-based place in line. Errors: `400 bad_request`, `500 session_failed`.

#### `POST /api/v1/auth/login`

```json
{ "username": "admin", "password": "admin123" }
```

Response `200`:

```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "expiresAt": "2026-11-04T21:12:33Z",
  "agent": {
    "id": "agt_a12b...",
    "username": "admin",
    "displayName": "Administrator",
    "role": "admin",
    "status": "offline",
    "maxConcurrent": 100,
    "createdAt": "2026-11-01T08:00:00Z"
  }
}
```

Errors: `401 invalid_credentials`.

---

### Agent (JWT required)

| Method | Path | Description |
| --- | --- | --- |
| `GET` | `/api/v1/auth/me` | Current agent profile. |
| `GET` | `/api/v1/agent/conversations` | List conversations. |
| `GET` | `/api/v1/agent/conversations/{id}/messages` | Paged transcript. |
| `POST` | `/api/v1/agent/conversations/{id}/claim` | Take over a conversation. |
| `POST` | `/api/v1/agent/conversations/{id}/transfer` | Hand over to another agent. |
| `POST` | `/api/v1/agent/conversations/{id}/close` | Close the conversation. |
| `POST` | `/api/v1/agent/conversations/{id}/read` | Mark the visitor side read. |
| `GET` | `/api/v1/agent/agents` | Agents with live-connection flags. |
| `GET` | `/api/v1/agent/stats` | Dashboard counters. |
| `GET` | `/api/v1/agent/search` | Full-text message search. |
| `POST` | `/api/v1/agent/status` | Set own presence. |

#### `GET /api/v1/agent/conversations`

Query: `status` (`queued`\|`open`\|`closed`), `q` (substring on visitor name /
last message), `limit` (default 100), `mine=true` (only the caller's).

```json
{
  "conversations": [
    {
      "id": "conv_4a91c7e0f2b3",
      "visitorId": "vis_9f1c24a7b3d0",
      "visitorName": "Bob",
      "agentId": "agt_a12b...",
      "agentName": "Alice",
      "status": "open",
      "lastMessage": "hello there",
      "unreadAgent": 2,
      "unreadVisitor": 0,
      "createdAt": "2026-11-04T09:12:33Z",
      "updatedAt": "2026-11-04T09:15:02Z",
      "lastMessageAt": "2026-11-04T09:15:02Z"
    }
  ]
}
```

#### `GET /api/v1/agent/conversations/{id}/messages`

Query: `limit` (default 50), `before` (RFC3339Nano cursor for pagination).

```json
{
  "messages": [
    {
      "id": "msg_77c1...",
      "conversationId": "conv_4a91c7e0f2b3",
      "senderType": "visitor",
      "senderId": "vis_9f1c24a7b3d0",
      "senderName": "Bob",
      "contentType": "text",
      "content": "hello there",
      "status": "read",
      "clientMsgId": "tmp-1",
      "createdAt": "2026-11-04T09:15:02Z"
    }
  ]
}
```

#### `POST .../transfer`

```json
{ "toAgentId": "agt_b93f..." }
```

Returns the updated conversation. Errors: `409 transfer_failed` (target offline,
unknown or at capacity).

#### `POST /api/v1/agent/status`

```json
{ "status": "busy" }
```

`online` | `busy` | `offline`. Returns the updated agent.

#### `GET /api/v1/agent/stats`

```json
{ "queued": 1, "open": 4, "onlineAgents": 2, "busyAgents": 1, "offlineAgents": 0, "visitors": 5 }
```

#### `GET /api/v1/agent/search`

Query: `q` (required keyword), `visitorId` (optional), `limit` (default 50).

```json
{ "messages": [ { "id": "msg_77c1...", "content": "hello there" } ] }
```

---

### Admin (role `admin`)

#### `POST /api/v1/admin/agents`

```json
{
  "username": "alice",
  "password": "secret123",
  "displayName": "Alice",
  "role": "agent",
  "maxConcurrent": 100
}
```

Constraints: `username` ≥ 3 chars, `password` ≥ 8 chars, `maxConcurrent`
defaults to `TEXTAI_MAX_CONCURRENT`, any `role` other than `admin` becomes
`agent`. Response `201` with the created agent. Errors: `409 create_failed`
(duplicate username), `403 forbidden` (caller is not an admin).

---

## 2. WebSocket protocol

```
ws(s)://HOST/ws?role=visitor&token=<visitor jwt>
ws(s)://HOST/ws?role=agent&token=<agent jwt>
```

The connection is rejected with `401 invalid_token` when the JWT is missing,
expired, or its role does not match the `role` query parameter. Visitors must
have opened a session first (`409 no_session` otherwise).

All frames use the envelope:

```json
{ "type": "<event>", "data": { } }
```

### 2.1 Client → server

| `type` | `data` | Notes |
| --- | --- | --- |
| `message.send` | `{ tempId, conversationId?, content, contentType? }` | `conversationId` is required for agents and ignored for visitors. |
| `typing` | `{ isTyping }` | Relayed to the other side of the room. |
| `read` | — | Marks the peer's messages read up to now. |
| `ping` | — | Application-level keep-alive, answered with `pong`. |

Example:

```json
{ "type": "message.send", "data": { "tempId": "tmp-1", "content": "hello there" } }
```

Constraints: `content` must be non-empty after trimming and ≤ 4000 runes, else
an `error` frame (`empty_message`, `message_too_long`) is returned.

### 2.2 Server → client

| `type` | `data` | Audience |
| --- | --- | --- |
| `ready` | `{ role, conversationId?, agentId?, agentOnline }` | The newly connected peer. |
| `message.new` | `Message` | Everyone in the conversation room. |
| `message.ack` | `{ tempId, message }` | The sender only. |
| `message.read` | `{ by, upTo, conversationId }` | Conversation room. |
| `typing.state` | `{ from, isTyping }` | Conversation room. |
| `presence` | `{ agentOnline, queuePosition, queuedAhead }` | Conversation room. |
| `conversation.assigned` | `{ conversationId, agent: { id, name } }` | Conversation room. |
| `conversation.queued` | `{ conversationId, reason }` | Conversation room. |
| `conversation.closed` | `{ conversationId }` | Conversation room. |
| `conversation.updated` | `Conversation` | All agents. |
| `agent.status` | `Agent` | All agents. |
| `queue.stats` | `QueueStats` | All agents. |
| `error` | `{ code, message }` | The offending peer. |
| `pong` | — | Reply to `ping`. |

### 2.3 Delivery status

Sending is optimistic on the client:

1. the bubble is rendered immediately as `sent` keyed by `tempId`;
2. `message.ack` replaces the placeholder with the persisted `Message`;
3. when the peer reads the thread, `message.read` promotes the bubble to `read`.

---

## 3. End-to-end example

```bash
# 1. sign in
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"admin123"}' | jq -r .token)

# 2. open a visitor session (normally done by widget.js)
curl -s -X POST http://localhost:8080/api/v1/visitor/session \
  -H 'Content-Type: application/json' \
  -d '{"siteKey":"demo-site","visitorId":"vis_demo","name":"Bob"}'

# 3. list the queue with an agent token
curl -s "http://localhost:8080/api/v1/agent/conversations?status=queued" \
  -H "Authorization: Bearer $TOKEN"
```

For a websocket walkthrough, `internal/api/integration_test.go` drives the full
handshake and message round trip with `gorilla/websocket`.
