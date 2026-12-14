# TextAI — 消息外部存储设计（客户自有数据库）

> 状态：待评审
> 目标读者：本项目维护者
> 相关代码：[internal/store/store.go](../internal/store/store.go)、[internal/store/reports.go](../internal/store/reports.go)、[internal/store/profile.go](../internal/store/profile.go)、[internal/tenant/tenant.go](../internal/tenant/tenant.go)

---

## 1. 背景与目标

企业客户希望**访客与坐席之间的聊天消息落到自己公司的数据库**里，其余数据（坐席、站点、访客、会话、评分、审计）继续留在 TextAI 内建库。公司客户可在自己的后台配置这个数据库。

### 已确认的产品决策

| 决策项 | 选择 | 含义 |
| --- | --- | --- |
| 存储模式 | **真拆分** | 消息只写客户库，TextAI 内建库**不再保存新消息** |
| 未配置时 | **存 TextAI 内建库** | 客户没配数据库时，消息默认落 TextAI 自己的库（等同现状） |
| 客户库类型 | **PostgreSQL + MySQL** | 客户可任选其一 |
| 写入失败语义 | **拒绝发送，保证不丢** | 已配置但客户库写不进时**不确认发送**，**绝不静默回落写本库** |
| 历史消息 | **不回填** | 配置生效后只存新消息 |
| 历史读取 | **只读客户库** | 切换前已存在会话的旧消息不再展示 |

> **「未配置」与「已配置但故障」是两回事**，行为刻意不同：
> - **未配置**任何客户库 → 消息正常存入 TextAI 内建库（默认路径，行为与现状逐字一致）。
> - **已配置**但客户库连不上/写失败 → **拒绝发送**，不会退回写 TextAI 内建库，以免客户以为「数据在自己库里」实则没有。

### 非目标（本期不做）

- 不做消息历史回填 / 数据迁移。
- 不改动 messages 之外的任何表归属。
- 不引入分布式事务或 CDC。
- 不支持 MySQL 之外的第三类引擎（Oracle/SQL Server 等）。

---

## 2. 现状与耦合分析

`internal/store` 是唯一写 SQL 的包，换库的缝本身很干净。但 `messages` 表被**跨表绑死**在 `conversations` 上，共四类耦合，这是本设计真正的工作量所在。

| # | 耦合点 | 位置 | 影响 |
| --- | --- | --- | --- |
| 1 | 会话列表的「最后一条消息」预览靠子查询现算 | [conversationSelect](../internal/store/store.go#L536-L544) | messages 外置后子查询跨库，会话/排队/访客历史/报表导出全断 |
| 2 | 写消息与会话计数在同一事务 | [CreateMessage](../internal/store/store.go#L820-L856)、[MarkReadUpTo](../internal/store/store.go#L947-L977)、[DeleteMessage](../internal/store/store.go#L979-L1009) | 跨库无原子性，须重写为「先写谁、失败怎么补」 |
| 3 | 搜索/画像跨表聚合 | [SearchMessages](../internal/store/store.go#L911-L945)、[CountMessagesOfVisitor](../internal/store/profile.go#L36-L47) | `JOIN conversations` 变跨库，须两步查询 |
| 4 | 报表按消息时间与首响聚合 | [Report](../internal/store/reports.go#L70-L93)、[reportConversations](../internal/store/reports.go#L153-L189) | 消息时间窗口 + `MIN(created_at)` 子查询变跨库 |

服务层调用点共 10 处（[service.go](../internal/service/service.go#L159)、[service.go](../internal/service/service.go#L239)、[service.go](../internal/service/service.go#L279)、[service.go](../internal/service/service.go#L332)、[service.go](../internal/service/service.go#L350)、[service.go](../internal/service/service.go#L636)、[service.go](../internal/service/service.go#L723)、[service/admin.go](../internal/service/admin.go#L228)、[api.go](../internal/api/api.go#L639)、[api.go](../internal/api/api.go#L746)）。

**设计原则**：不把这些复杂度外溢到 `service` / `api`。让 `Store` 自身成为「组合器」，服务层方法签名一个都不改。

---

## 3. 架构总览

给 `*store.Store` 增加一个可选的消息后端指针。为空即现状（消息在本库，行为零变化）；非空即消息走客户库。

```go
type Store struct {
    db       *db
    driver   string
    messages atomic.Pointer[Store] // 非空 = 消息走客户库
}
```

```mermaid
graph TB
    SVC["service.Service"]
    ST["store.Store<br/>(主库: 会话/坐席/访客/评分/审计)"]
    MS["store.Store<br/>(消息后端: 仅 messages 表)"]
    DB1[("TextAI 内建库<br/>SQLite / PG")]
    DB2[("客户自有库<br/>PG / MySQL")]

    SVC --> ST
    ST -- "消息类方法" --> MS
    ST --> DB1
    MS --> DB2
```

**复用策略**：客户消息后端就是再开一个 `store.Store` 实例（同一套 SQL 代码），只是用**「只建 messages 表」**的 schema 模式打开，因此不需要为消息另写一套持久化代码，只需处理三处差异：方言 DDL、占位符、连接参数。

---

## 4. 数据模型变更

### 4.1 TextAI 内建库

**`conversations` 增加两列**，用于切断对 messages 的子查询：

```sql
last_message_preview TEXT NOT NULL DEFAULT ''
last_message_type    TEXT NOT NULL DEFAULT 'text'
```

（`last_message_at` 已存在。）这两列在写消息/删消息时与 `last_message_at`、`unread_*` 一并回写，[conversationSelect](../internal/store/store.go#L536-L544) 的两个子查询与 [reportConversations](../internal/store/reports.go#L153-L189) 的相关子查询随之删除。

> 注意：[columnsAddedLater](../internal/store/store.go#L288-L291) 目前把默认值写死为 `'web'`，需要泛化为「每列自带默认值」，否则新列无法正确迁移。

**`settings` 新增表**（仅存配置，非消息）：

```sql
CREATE TABLE IF NOT EXISTS settings (
    key   TEXT PRIMARY KEY,
    value TEXT NOT NULL
)
```

使用键：`message_db.driver`、`message_db.dsn_enc`、`message_db.enabled`。

### 4.2 客户库（仅 messages）

复用内建 schema 的 messages 定义，但**按方言分别建表**：

**PostgreSQL / SQLite**（现有 DDL 原样）

```sql
CREATE TABLE IF NOT EXISTS messages (
    id              TEXT PRIMARY KEY,
    conversation_id TEXT NOT NULL,
    sender_type     TEXT NOT NULL,
    sender_id       TEXT NOT NULL DEFAULT '',
    sender_name     TEXT NOT NULL DEFAULT '',
    content_type    TEXT NOT NULL DEFAULT 'text',
    content         TEXT NOT NULL,
    status          TEXT NOT NULL DEFAULT 'sent',
    client_msg_id   TEXT NOT NULL DEFAULT '',
    created_at      TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_msg_conv   ON messages(conversation_id, created_at);
CREATE INDEX IF NOT EXISTS idx_msg_client ON messages(conversation_id, client_msg_id);
```

**MySQL**（`TEXT` 不能做主键，须改定长类型并指定引擎）

```sql
CREATE TABLE IF NOT EXISTS messages (
    id              VARCHAR(64) NOT NULL PRIMARY KEY,
    conversation_id VARCHAR(64) NOT NULL,
    sender_type     VARCHAR(16) NOT NULL,
    sender_id       VARCHAR(64) NOT NULL DEFAULT '',
    sender_name     VARCHAR(191) NOT NULL DEFAULT '',
    content_type    VARCHAR(16) NOT NULL DEFAULT 'text',
    content         MEDIUMTEXT NOT NULL,
    status          VARCHAR(16) NOT NULL DEFAULT 'sent',
    client_msg_id   VARCHAR(64) NOT NULL DEFAULT '',
    created_at      VARCHAR(40) NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE INDEX idx_msg_conv   ON messages(conversation_id, created_at);
CREATE INDEX idx_msg_client ON messages(conversation_id, client_msg_id);
```

时间列仍为 `TEXT`/`VARCHAR`（RFC3339Nano 字符串），与内建库一致，暂不引入 `timestamptz`/`datetime`。

**结构校验**：切换前先探测客户库是否已有 `messages` 表；若存在且列集不兼容，**拒绝切换**并在控制台给出明确提示，避免误写他人数据。

---

## 5. 消息后端抽象与装配

### 5.1 取后端的入口

```go
// messageBackend 返回承载 messages 的库；未配置客户库时就是本库。
func (s *Store) messageBackend() *Store {
    if ms := s.messages.Load(); ms != nil {
        return ms
    }
    return s
}
```

### 5.2 在 Store 上新增「纯消息」原语

现有消息方法把「写 messages」和「改 conversations」揉在一个事务里，需拆出只碰 messages 的原语（内部使用，最小暴露）：

```go
insertMessage(ctx, m) error
messageByID(ctx, id) (model.Message, error)
messagesOf(ctx, convID string, before time.Time, limit int) ([]model.Message, error)
searchMessages(ctx, keyword string, convIDs []string, limit int) ([]model.Message, error) // 按会话集过滤
markRead(ctx, convID, senderType string, upTo time.Time) error
deleteMessage(ctx, convID, messageID string) (bool, error)   // 返回是否存在
lastMessageOf(ctx, convID string) (model.Message, bool, error) // 供预览修复
countByConversations(ctx, convIDs []string) (int, error)
messagesInWindow(ctx, from, to time.Time) ([]storedMessageTime, error)      // 报表用
firstBySender(ctx, convIDs []string, senderType string) (map[string]time.Time, error) // 报表首响用
```

### 5.3 打开「仅 messages」的客户库

```go
// OpenMessages 只在客户库建立 messages 表与索引，不建其余表。
func OpenMessages(ctx context.Context, opts Options) (*Store, error)
```

- `Options.Driver` 支持 `DriverSQLite` / `DriverPostgres` / **`DriverMySQL`（新增）**。
- 打开后仅执行 §4.2 的 messages DDL（幂等）。

### 5.4 启动装配顺序

单租户（[main.go](../main.go#L115)）与多租户（[tenant.build](../internal/tenant/tenant.go#L502-L542)）走同一路径：

```mermaid
sequenceDiagram
    participant B as 启动装配
    participant M as 主库 Store
    participant S as settings 表
    participant C as 客户库 Store
    B->>M: store.Open(内建库)
    B->>S: 读取 message_db 配置
    alt 已启用
        B->>B: 解密 DSN
        B->>C: store.OpenMessages(客户库)
        alt 连接/建表成功
            B->>M: M.AttachMessages(C)
        else 失败
            B->>B: 记录错误，标记「已配置但不可用」
        end
    end
```

**关键约定**：配置已启用但客户库不可用时，**进程照常启动**（保证后台可登录去修复配置），但消息发送一律失败——**绝不回落写本库**。用 `atomic.Pointer[Store]` 持有后端以支持运行期热切换。

---

## 6. 核心流程

### 6.1 发送消息（访客 / 坐席）

```
1. 校验会话、生成消息 id
2. backend.insertMessage(msg)          ← 写客户库（真源）
   失败 → 返回错误，本次发送失败（拒绝发送，不丢）
3. 本库 touchConversation(...)          ← 计数/预览/last_message_at
   失败 → 记日志，仍返回成功（消息已安全落客户库，计数可修复）
4. 广播 websocket 帧
```

- `touchConversation` 更新：`last_message_at`、`last_message_preview`、`last_message_type`、对应的 `unread_*`。
- **默认路径零变化**：`s.messages` 为空时沿用原 [CreateMessage](../internal/store/store.go#L820-L856) 单事务实现，保持原子性与行为不变。

### 6.2 读取历史

`Messages(convID, before, limit)` → `backend.messagesOf(...)`。

按决策「只读客户库」：**不做跨库合并**。切换前已存在会话的旧消息不再展示（设置页需明确提示该后果）。

### 6.3 搜索

`SearchMessages(keyword, visitorID, limit)`：

1. `visitorID != ""` → 先在本库取该访客的会话 id 集（[ConversationsByVisitor](../internal/store/profile.go#L14-L34) 或专列 id）。
2. 会话集为空 → 直接返回空。
3. 带 `conversation_id IN (…)` 去 `backend.searchMessages(...)`。

### 6.4 标记已读

`MarkReadUpTo(convID, senderType, upTo)`：

1. `backend.markRead(...)`（**仅**改 messages 状态）。
2. 本库 `ClearUnread`（[已存在](../internal/store/store.go#L804-L814)）。

### 6.5 撤回删除

`DeleteMessage(convID, messageID)`：

1. `backend.deleteMessage(...)` → 若不存在返回 `ErrNotFound`。
2. `backend.lastMessageOf(convID)` → 取删除后最后一条。
3. 本库更新 `conversations` 的 `last_message_at` / `last_message_preview` / `last_message_type`（无剩余消息则置空）。

### 6.6 报表与访客画像

- `CountMessagesOfVisitor`：本库取会话 id 集 → `backend.countByConversations(...)`。
- [Report](../internal/store/reports.go#L70-L93) 消息段：本库取窗口内会话（含 `agent_id`）→ `backend.messagesInWindow(from,to)` → 在 Go 里按 `conversation_id` 拼装，产出总量/每日/每坐席。
- [reportConversations](../internal/store/reports.go#L153-L189) 首响时间：本库取会话集 → `backend.firstBySender(convIDs, visitor|agent)` → 计算 `firstAgent - firstVisitor`。

---

## 7. 方言层（PostgreSQL / MySQL）

`internal/store` 现有 `db` / `tx` 包装层负责占位符改写，扩展为按方言：

```go
type dialect string
const (
    dialectSQLite   dialect = "sqlite"
    dialectPostgres dialect = "postgres"
    dialectMySQL    dialect = "mysql"
)

func fixQuery(d dialect, query string) string {
    if d == dialectPostgres {
        return rebind(query) // ? → $1,$2 …（已实现）
    }
    return query // sqlite / mysql 原生使用 ?
}
```

| 关注点 | SQLite | PostgreSQL | MySQL |
| --- | --- | --- | --- |
| 占位符 | `?` | `?`→`$N`（[rebind.go](../internal/store/rebind.go)） | `?` |
| 驱动 | `modernc.org/sqlite` | `jackc/pgx/v5/stdlib`（`pgx`） | `github.com/go-sql-driver/mysql`（新增，纯 Go） |
| messages 主键 | `TEXT` | `TEXT` | `VARCHAR(64)` |
| 引擎/字符集 | — | — | `ENGINE=InnoDB CHARSET=utf8mb4` |
| `CREATE INDEX` 幂等 | `IF NOT EXISTS` | `IF NOT EXISTS` | 无 `IF NOT EXISTS`，需先探测后建 |

`db` / `tx` 结构体把 `postgres bool` 改为 `dialect string`。

---

## 8. 配置入口（公司后台）

### 8.1 接口（`requireAdmin` 保护）

| 方法 | 路径 | 作用 |
| --- | --- | --- |
| `GET` | `/api/v1/admin/message-db` | 返回当前配置（driver、host/db、密码脱敏）与可用状态 |
| `POST` | `/api/v1/admin/message-db/test` | 仅测试连接 + 校验/建表，不落库 |
| `PUT` | `/api/v1/admin/message-db` | 保存配置、测试、热切换生效 |
| `DELETE` | `/api/v1/admin/message-db` | 关闭并回退到内建库 |

请求体（结构化字段优于裸 DSN，便于 UI 校验）：

```json
{
  "driver": "postgres",
  "host": "db.customer.com",
  "port": 5432,
  "database": "textai_messages",
  "user": "textai",
  "password": "******",
  "sslmode": "require"
}
```

服务端据此拼 DSN，落库前用 AES-GCM 加密。

### 8.2 凭据加密

- 复用现有 AES-256-GCM 方案（[tenant/secret.go](../internal/tenant/secret.go) 的 `encryptSecret` / `deriveCredentialKey`）。
- **需搬迁到共享包** `internal/secret`：因 `tenant` 依赖 `api`，而配置读写发生在 `api`/`service` 层，无法反向 import `tenant`。`tenant/secret.go` 保留为对 `internal/secret` 的薄封装。
- 密钥材料沿用 `PlatformSecret`，为空时回退 `JWTSecret`（与现有凭据同源）。**轮换该密钥会使旧 DSN 无法解密**，需在文档/UI 中说明。

### 8.3 控制台页面

在 `web/admin/`（[index.html](../web/admin/index.html) / [admin.js](../web/admin/admin.js)）新增「消息数据库」设置页：选择引擎、填连接字段、「测试连接」按钮、启用/停用开关，并显式提示两条后果：

1. 启用后新消息**只**写入客户库；
2. 切换前已有会话的历史消息将不再展示（按「只读客户库」决策）。

### 8.4 运行期热切换

`PUT` 流程：拼 DSN → 试连 → 建表/校验 → `OpenMessages` → `messages.Store(newStore)` 原子替换 → 落库（加密 DSN + `enabled=true`）→ `Close` 旧后端。失败任一步则不改变现状并返回错误。

---

## 9. 失败语义与一致性

| 场景 | 行为 |
| --- | --- |
| 未配置客户库 | 消息走内建库，行为与现状完全一致 |
| 已配置、发送时客户库不可达 | **拒绝发送**，返回错误给访客/坐席；不写本库 |
| 客户库写入成功、本库计数更新失败 | 记错误日志，返回成功；计数与预览可由后续操作自愈 |
| 启动时客户库不可达 | 进程照常启动，消息发送失败，控制台可修复配置 |
| 撤回时客户库无该消息 | 返回 `ErrNotFound` |

**一致性边界**：两库之间无分布式事务。以**消息为真源**、会话计数为**可重算的派生态**来界定：宁可计数短暂不准，也不让消息丢失或误写本库。

---

## 10. 安全与运维

- **凭据**：DSN/密码加密存储（§8.2），接口返回一律脱敏。
- **最小权限**：建议客户授予的库账号仅需目标库的 `CREATE TABLE`（首次）与 `SELECT/INSERT/UPDATE/DELETE`。
- **连接池**：每个客户消息后端独立池，默认 `MaxOpen=10 / Idle=2 / Lifetime=1h`（与现有 PG 默认一致），并提供上限覆盖项，避免多租户下池爆炸。
- **超时**：对客户库设置 `statement_timeout`（PG）/ `readTimeout`、`writeTimeout`（MySQL），防止客户库慢查询拖垮本进程。
- **TLS**：PG `sslmode`、MySQL `tls=` 作为配置项透传。
- **健康检查**：`/api/v1/health` 增补消息后端连通性（不影响进程健康判定，仅上报状态）。
- **备份**：客户库备份责任转移到客户；TextAI 的 `deploy/backup.sh` 不再覆盖消息数据，需在部署文档中说明。

---

## 11. 兼容性与迁移

- 现有部署（未配置客户库）**零迁移、零行为变化**。
- 内建库 `messages` 表**保留**（兼容历史与「只读客户库」下不回填的旧数据落点），但启用客户库后不再写入。
- 多租户下每个公司的配置独立存各自内建库的 `settings`，互不影响；平台控制台暂不集中管理，后续可加。

---

## 12. 分阶段实施计划

| 阶段 | 内容 | 验收 |
| --- | --- | --- |
| **M1 存储抽象** | 加 `messages` 字段与 `AttachMessages`；拆出纯消息原语；`conversations` 加预览列并去掉子查询；`columnsAddedLater` 泛化默认值 | `go build/vet/test` 全绿；SQLite 行为零变化；现有 store 测试通过 |
| **M2 方言扩展** | 新增 MySQL 驱动；`dialect` 化 `db`/`tx`；`OpenMessages` 三方言 DDL | 单测覆盖 `fixQuery`；messages-only 建表在 PG/MySQL 可跑 |
| **M3 跨库编排** | 读/写/搜索/已读/删除/报表/画像全部改道后端；两步查询 | store 集成测试（`TEXTAI_TEST_PG_DSN` / `TEXTAI_TEST_MYSQL_DSN`） |
| **M4 配置入口** | `settings` 表；`internal/secret`；4 个接口；控制台页面；启动装配 + 热切换 | API 集成测试；手工在控制台完成配置→发送→落库验证 |
| **M5 验证** | PG/MySQL 端到端；失败语义（断库拒发）；热切换 | 端到端清单通过 |

---

## 13. 测试计划

- **单元**：`fixQuery` 三方言；`rebind` 既有 11 例保持通过；预览列写入/删除修复。
- **集成（PG）**：现有 [postgres_test.go](../internal/store/postgres_test.go)（`TEXTAI_TEST_PG_DSN`）扩展为「主库+外部消息库」组合场景。
- **集成（MySQL）**：新增 `mysql_test.go`（`TEXTAI_TEST_MYSQL_DSN`，未设置则 `t.Skip`）。
- **失败语义**：故意给出不可达 DSN，断言发送返回错误且**本库 messages 无新行**。
- **热切换**：运行中 `PUT` 切换，断言新消息落新库、旧后端已关闭。
- **回归**：未配置客户库时 `go test ./...` 与原结果一致。

---

## 14. 风险与未决问题

| # | 风险 / 问题 | 说明 |
| --- | --- | --- |
| 1 | 「只读客户库」导致旧会话历史断裂 | 已确认为预期行为，但 UI 必须显著提示，避免客户误以为数据丢失 |
| 2 | 客户库故障即聊天不可用 | 「拒绝发送」的必然代价；建议在控制台暴露实时连通状态 |
| 3 | 报表/搜索跨库两步查询的性能 | 会话 id 集可能很大，需分页/分批 `IN`；后续可加本地轻量索引或缓存 |
| 4 | 计数与预览的短暂不一致 | 属可自愈的派生态；是否需要定时对账任务待定 |
| 5 | DSN 加密密钥轮换 | 轮换 `PlatformSecret`/`JWTSecret` 会使旧 DSN 无法解密，需迁移策略 |
| 6 | MySQL 索引与字符集细节 | `utf8mb4` 下联合索引长度需复核，必要时缩短 `client_msg_id` |
| 7 | 撤回与「外部副本」的语义 | 本设计真源唯一（客户库），撤回即真删，无副本分叉问题 |

---

## 附录 A：受影响文件清单

**修改**
- [internal/store/store.go](../internal/store/store.go)：`Store.messages` 字段、纯消息原语、`CreateMessage`/`Messages`/`SearchMessages`/`MarkReadUpTo`/`DeleteMessage` 改道、`conversationSelect` 去子查询、`migrate` 与 `columnsAddedLater` 泛化、方言化 `db`/`tx`。
- [internal/store/reports.go](../internal/store/reports.go)：消息段与首响跨库。
- [internal/store/profile.go](../internal/store/profile.go)：`CountMessagesOfVisitor` 两步查询。
- [internal/tenant/tenant.go](../internal/tenant/tenant.go)：[build](../internal/tenant/tenant.go#L502-L542) 增加装配步骤。
- [main.go](../main.go#L115)：单租户装配步骤。
- [internal/api/api.go](../internal/api/api.go) / [internal/api/admin.go](../internal/api/admin.go)：新增 4 个接口与路由。
- [internal/config/config.go](../internal/config/config.go)：如需启用开关/池上限等配置项。
- [web/admin/admin.js](../web/admin/admin.js) / [index.html](../web/admin/index.html)：设置页。

**新增**
- `internal/store/dialect.go`（或并入 `store.go`）：方言与 messages DDL。
- `internal/secret/secret.go`：AES-GCM 共享封装。
- `internal/store/mysql_test.go`：MySQL 集成测试。
- `SETTINGS` 相关读写方法（`internal/store`）。

**依赖新增**
- `github.com/go-sql-driver/mysql`（纯 Go，`CGO_ENABLED=0` 仍成立）。
