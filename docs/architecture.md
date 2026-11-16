# TextAI — System Architecture

TextAI is a lightweight, high-availability web live-chat service. The visitor
widget, the agent console and the backend all ship in **one Go binary** with the
front-end embedded through `go:embed`, so a deployment is a single file plus a
SQLite database.

---

## 1. High-level overview

```mermaid
graph TB
    subgraph ThirdParty["Third-party website"]
        W["Visitor widget<br/>(widget.js · Shadow DOM)"]
    end

    subgraph Console["Agent console"]
        A["/admin/<br/>(vanilla JS SPA)"]
    end

    subgraph Server["TextAI server (single binary)"]
        SRV["server.Server<br/>routing + security headers"]
        API["api.API<br/>REST + CORS"]
        WS["api.handleWS<br/>websocket upgrade"]
        SVC["service.Service<br/>business rules"]
        HUB["hub.Hub<br/>live connection registry"]
        RTR["routing.Router<br/>least-load + round-robin"]
        STORE["store.Store<br/>all SQL"]
        AUTH["auth.Manager<br/>bcrypt + JWT"]
    end

    DB[("SQLite<br/>textai.db")]

    W -- "REST: session / config" --> API
    W <-- "WSS: realtime frames" --> WS
    A -- "REST: auth / history / admin" --> API
    A <-- "WSS: realtime frames" --> WS

    SRV --> API
    SRV --> WS
    API --> SVC
    WS --> SVC
    WS --> HUB
    SVC --> HUB
    SVC --> RTR
    SVC --> STORE
    API --> AUTH
    RTR --> STORE
    RTR --> HUB
    STORE --> DB
```

### Layering

| Layer | Package | Responsibility |
| --- | --- | --- |
| Transport | `internal/server` | Composes the API handler with the embedded assets, sets security headers. |
| HTTP / WS | `internal/api` | REST endpoints, CORS, JWT middleware, websocket upgrade, frame dispatch. |
| Domain | `internal/service` | Sessions, message fan-out, routing, presence, system messages. |
| Realtime | `internal/hub` | Registry of live connections indexed by conversation and by agent. |
| Routing | `internal/routing` | Conversation-to-agent assignment strategy. |
| Persistence | `internal/store` | The only package that speaks SQL. |
| Security | `internal/auth` | bcrypt hashing and HS256 JWT issue/parse. |
| Config | `internal/config` | `.env` loading, validation, masked startup banner. |

The dependency direction is strictly one-way (`api → service → store`).
`service` never imports `api`, and the router depends on abstractions
(`store`, `hub`) rather than on HTTP, so a CRM connector or another backend
can be added by implementing the same service calls.

---

## 2. Realtime communication

Two kinds of peers share one endpoint, `GET /ws`:

* **visitor** — a browser tab bound to exactly one conversation (`token` is a
  short-lived visitor JWT issued by `POST /api/v1/visitor/session`);
* **agent** — a back-office console identified by an agent JWT
  (`POST /api/v1/auth/login`).

The hub keeps three indexes under one `RWMutex`:

```
clients  : clientID  -> *Client          (every live socket)
byConv   : convID    -> {clientID -> *Client}   (room membership)
byAgent  : agentID   -> {clientID -> *Client}   (one agent, many tabs)
```

Every socket runs two goroutines:

* `readPump` — imposes a read limit and a `pongWait` deadline, then hands raw
  frames to the API layer;
* `writePump` — serialises writes (gorilla/websocket forbids concurrent
  writers) and sends a `ping` every 25 s.

A `send` channel of 64 frames decouples producers from a slow browser: when the
buffer is full the socket is closed rather than letting one stalled tab
back-pressure the whole hub.

### Wire format

Every frame is a JSON envelope:

```json
{ "type": "message.send", "data": { "...": "..." } }
```

The event catalogue is documented in [api.md](./api.md).

---

## 3. Message flow (visitor → agent)

```mermaid
sequenceDiagram
    participant V as Visitor widget
    participant API as api.API
    participant S as service.Service
    participant DB as SQLite
    participant H as hub.Hub
    participant AG as Agent console

    V->>API: POST /api/v1/visitor/session
    API->>S: OpenVisitorSession()
    S->>DB: upsert visitor + create/queued conversation
    S->>S: assignIfQueued() -> router.Assign()
    S-->>API: session{token, conversation, history}
    API-->>V: 200 OK

    V->>H: WSS /ws?role=visitor&token=...
    H-->>V: ready{conversationId}

    AG->>H: WSS /ws?role=agent&token=...
    H-->>AG: ready{agentId}

    V->>H: message.send{tempId, content}
    H->>S: SendVisitorMessage()
    S->>DB: INSERT message
    S->>H: BroadcastConversation(message.new)
    H-->>AG: message.new
    S-->>V: message.ack{tempId, message}
```

Reading is promoted separately: the receiving side emits `read`, the service
stamps messages up to that instant and broadcasts `message.read`, which lets
bubbles move `sent → delivered → read`.

---

## 4. Conversation routing

`routing.Router` implements **least load with a round-robin tie-break**:

1. `Available()` lists agents that are simultaneously
   * `status = online` in the database,
   * backed by at least one live socket in the hub (`IsAgentOnline`),
   * below their `MaxConcurrent` open-conversation limit,
   and sorts them by ascending load, then by id for a stable order.
2. `Assign()` keeps the prefix of candidates sharing the minimal load and picks
   the next one using a monotonically increasing `rrIndex` (guarded by a mutex).

```
load:   A=1  B=1        load:   A=2  B=1
pool:  [A, B]           pool:  [B]          # only the lightest agent
pick:   pool[rr % 2]    pick:   pool[0]
```

When nobody is available the conversation stays `queued`. Two triggers drain
the queue:

* an agent connects (`onAgentOnline` and `bootstrapAgent` call `ReassignWork`),
* an agent disconnects — `onAgentOffline` pushes that agent's open
  conversations back to `queued` and re-runs `DrainQueue` so another agent can
  pick them up.

`bootstrapAgent` deliberately flushes the queue **before** sending `ready`, so
the console never observes a partially bootstrapped state.

---

## 5. Data model

```mermaid
erDiagram
    sites ||--o{ conversations : "scopes"
    visitors ||--o{ conversations : "opens"
    agents ||--o{ conversations : "serves"
    conversations ||--o{ messages : "contains"

    agents {
        text id PK
        text username UK
        text password_hash
        text display_name
        text role "agent|admin"
        text status "online|busy|offline"
        int  max_concurrent
        text created_at
    }
    visitors {
        text id PK
        text site_key
        text name
        text meta "JSON"
        text first_seen
        text last_seen
    }
    conversations {
        text id PK
        text site_key
        text visitor_id FK
        text agent_id FK
        text status "queued|open|closed"
        text last_message
        int  unread_agent
        int  unread_visitor
        text created_at
        text updated_at
    }
    messages {
        text id PK
        text conversation_id FK
        text sender_type "visitor|agent|system"
        text sender_id
        text content_type "text|system"
        text content
        text status "sent|delivered|read"
        text client_msg_id
        text created_at
    }
```

Free-text `content` is written with parameterised statements and rendered with
`textContent` on the client, which closes the XSS vector for both store and
display. System rows (`sender_type = system`, `content_type = system`) store a
message **code** (`queued`, `assigned`, `transferred`, `closed`,
`agent_offline`) that each client translates locally, keeping the transcript
language-neutral.

---

## 6. Security

| Concern | Measure |
| --- | --- |
| Transport | HTTPS/WSS termination at the edge; `Strict-Transport-Security` header in production. |
| Authentication | bcrypt password hashes; HS256 JWTs with a configurable TTL (`TEXTAI_JWT_TTL`). |
| Authorization | `requireAgent` / `requireAdmin` middleware; visitor tokens are scoped to one conversation. |
| CORS | Origin allow-list (`TEXTAI_ALLOWED_ORIGINS`), applied to REST and to the websocket `CheckOrigin`. |
| XSS | Client renders with `textContent`; no `innerHTML` for user content. |
| Clickjacking | `X-Frame-Options: SAMEORIGIN`, `Referrer-Policy`, `Permissions-Policy`. |
| Secrets | `.env` only; the startup banner masks the admin password and JWT secret. |
| Body limits | `http.MaxBytesReader` on every JSON body; 16 KiB websocket read limit. |

---

## 7. Performance & scaling

* **Latency** — a frame is broadcast straight from the hub to in-memory
  sockets; no polling and no database read on the hot path, so end-to-end
  delivery is bounded by the network round trip.
* **Connections** — the hub is a set of maps behind an `RWMutex`, and goroutines
  are cheap; a single node serves thousands of concurrent websockets. Slow
  consumers are evicted instead of stalling the broadcast loop.
* **Resilience** — clients reconnect with exponential backoff; the visitor
  fingerprint in `localStorage` restores the same conversation, and message
  history is replayed from SQLite.
* **Horizontal scale-out** — the current design keeps presence in process
  memory. To run multiple replicas, move the hub indexes to Redis pub/sub and
  replace the SQLite file with PostgreSQL; the `store` and `hub` packages are
  the only seams that must change.
