# TextAI — 每租户独立数据库实例设计（Dedicated Database per Tenant）

> 状态：设计稿（待评审）
> 目标读者：平台负责人 / 架构评审
> 相关代码：[internal/tenant/tenant.go](../internal/tenant/tenant.go)、[internal/store/store.go](../internal/store/store.go)、[internal/tenant/platform.go](../internal/tenant/platform.go)、[main.go](../main.go)、[internal/config/config.go](../internal/config/config.go)
> 关联文档：[message-store-design.md](./message-store-design.md)（仅消息外置，本方案的子集）、[architecture.md](./architecture.md)

---

## 1. 背景与目标

现状是「每公司一个 SQLite 文件」的 silo 模型：一家公司 = 一个 `Service + SQLite + hub + router + JWT`，靠子域隔离（见 [tenant.go](../internal/tenant/tenant.go#L1-L9)）。数据库文件放在 `TEXTAI_TENANTS_DIR` 下，名为 `<label>.db`。

企业客户与合规场景要求**更进一步**：

> 每家公司拥有自己的**独立数据库实例/库**（PostgreSQL 或 MySQL），承载**全部业务表**，而不是与其它公司共用同一台机器上的 SQLite 文件。**公司在自己的控制台自助完成数据库配置（BYODB）**，平台侧通过主机白名单与只读总览进行管控。

### 本方案要解决什么

1. 让**单个租户的全部数据**（`agents / sites / visitors / conversations / messages / ratings / audit_log / settings`）落到一个**独立数据库**，而不是本机 SQLite 文件。
2. 由**公司控制台（租户自助，BYODB）**为自身配置/测试/切换/清除其独立库；公司可见自身库的连通状态。
3. **未配置的租户零变化**：继续用本机 SQLite 文件，行为与现状逐字一致。
4. **隔离不退化**：一租户一库，物理隔离，沿用现有 silo 哲学，不引入 `tenant_id` 列。
5. **平台可控**：公司能连哪些库主机由**平台白名单**约束（fail-closed），平台控制台保留只读总览。

### 与 message-store-design.md 的关系

| 维度 | message-store-design（已实现的消息外置） | 本方案（整租户独立库） |
| --- | --- | --- |
| 承载范围 | 仅 `messages` 表 | 全部表 |
| 配置存放 | 租户库自己的 `settings` 表 | **平台 registry（加密 DSN）** |
| 适用租户 | 主库仍在本机（SQLite/PG） | 主库整体外置 |
| 优先级 | 可共存：整租户外置时消息自然也在外部库；未外置时消息外置仍可用 |

> 关键差异：**配置存放位置不同**。消息外置时，主库还在本机（`settings` 表可读），所以 DSN 存在主库没问题；但整租户外置时，容器的「主库」就是目标库本身——**不能在目标库里存目标库的 DSN（鸡生蛋问题）**，因此 DSN 必须存在**租户库之外**的平台侧（registry）。

---

## 2. 现状与耦合分析

### 2.1 装配链

单租户（[main.go](../main.go#L115)）与多租户（[tenant.Manager.build](../internal/tenant/tenant.go#L551-L590)）都调用：

```go
store.Open(ctx, store.Options{Driver: store.DriverSQLite, DSN: <path>})
```

`store.Open` 已支持 `DriverSQLite` / `DriverPostgres`（[store.go](../internal/store/store.go#L163-L172)），`OpenMessages` 额外支持 `DriverMySQL`（[store.go](../internal/store/store.go#L177-L202)）。也就是说 **PostgreSQL 作为整库后端已就绪**，MySQL 作为整库后端**尚缺**。

### 2.2 需要改动的耦合点

| # | 位置 | 现状 | 影响 |
| --- | --- | --- | --- |
| 1 | [Manager.build](../internal/tenant/tenant.go#L551-L590) | 硬编码 `DriverSQLite` + `filepath.Join(dir, label+".db")` | 需按租户读取 registry 里的库配置 |
| 2 | [registryRecord](../internal/tenant/tenant.go#L203-L217) | 只有 label/name/expiry/seat/admin 凭据 | 需增加 `dbDriver` / `dbDSN`（加密）等字段 |
| 3 | `Instance.Store *store.Store`（[tenant.go](../internal/tenant/tenant.go#L104)） | 单一普通指针，Service/Router/API 各自持引用 | 切换库要么重建实例，要么把 store 改成可原子替换 |
| 4 | [api.go](../internal/api/api.go) + [platform.go](../internal/tenant/platform.go#L45-L57) | 无任何库配置接口 | 公司侧新增「测试/设置/清除」接口 + 公司控制台页（§8）；平台侧新增只读总览 |
| 5 | `schemaStatements` / `columnsAddedLater`（[store.go](../internal/store/store.go#L347-L431)） | 只对 SQLite/PG 生效，`ON CONFLICT` 等为两者通用写法 | MySQL 整库需方言化的全量 schema 与迁移 |
| 6 | [config.go](../internal/config/config.go#L60-L64) | `TenantsDir` 只管 SQLite 文件 | 需新增独立库默认项与连接池上限等配置 |

---

## 3. 产品决策

| 决策项 | 选择 | 含义 |
| --- | --- | --- |
| 隔离粒度 | **一租户一库** | 一家公司一个独立 database；同实例内不同 database，或不同实例均可 |
| 承载范围 | **全部表** | 不只 messages，含 agents/sites/visitors/conversations/ratings/audit_log/settings |
| 引擎 | **PostgreSQL 优先，MySQL 二期** | PG 复用现有整库路径几乎免费；MySQL 需补方言 |
| **配置入口** | **公司控制台自助（BYODB）** | 公司在自己的 `/admin` 配置/测试/切换自身库；平台控制台只读总览 |
| 配置存储 | **平台 registry（加密 DSN）** | 持久化仍在平台侧；写入由公司控制台发起（§8.6） |
| **自助前置条件** | **平台主机白名单（fail-closed）** | 白名单为空 → 自助功能整体关闭；公司仅能连白名单内主机 |
| 未配置 | **保持本机 SQLite 文件** | 行为与现状逐字一致 |
| 已配置但不可用 | **进程照常启动，该租户不可用** | 保证控制台可登录去修复；不静默回落本地文件 |
| 切换数据 | **显式迁移，不静默搬迁** | 换库时是否搬历史数据必须由公司管理员显式选择 |
| 切换生效 | **重建租户实例（热切换），失败即回滚** | registry 落库成功与内存生效一致；失败不改现状 |

### 非目标（本期不做）

- 不引入 `tenant_id` 列（继续 silo，非 pool 模型）。
- 不做多写/双跑/CDC 同步。
- 不做跨库分布式事务。
- 不做自动后端选型（容量感知调度等）。

---

## 4. 架构总览

给 `Manager` 增加「按租户装配不同 store 后端」的能力；后端驱动与 DSN 来自 registry。

```mermaid
graph TB
    subgraph Platform["平台域（root domain）"]
        PC["平台控制台<br/>只读总览 + 主机白名单"]
        REG[("tenants.json<br/>registry（含加密 DSN）")]
    end

    subgraph A["公司 A · a.root"]
        CA["公司控制台 A<br/>/api/v1/admin/database"]
        SA["Service/API A"]
    end
    subgraph C["公司 C · c.root"]
        CC["公司控制台 C<br/>/api/v1/admin/database"]
        SC["Service/API C"]
    end

    DB0[("本机 SQLite<br/>a.db（未外置）")]
    DB1[("独立 PostgreSQL<br/>公司 C 专属库")]

    CA -. "写入自身配置" .-> REG
    CC -. "写入自身配置" .-> REG
    PC -. "只读状态 + 白名单" .-> REG
    REG -. "启动读取 DSN" .-> SA
    REG -. "启动读取 DSN" .-> SC
    SA --> DB0
    SC --> DB1
```

**要点**：隔离边界仍然是 `Instance`（一租户一套 `Store + hub + router + JWT`），本方案只是把 `Instance` 里的 `Store` 从「本机 SQLite 文件」换成「独立 PG/MySQL」。**配置由公司在自己的子域发起**，写入平台 registry；平台只控白名单与看状态。业务代码（`service`/`api`）无需感知库来源。

---

## 5. 配置存储（registry 扩展）

### 5.1 registry 记录新增字段

[registryRecord](../internal/tenant/tenant.go#L203-L217) 增加：

```go
type registryRecord struct {
    // ... 现有字段（label/name/createdAt/expiresAt/seatLimit/adminUser/adminPass）...

    // DBDriver 为空表示内建 SQLite 文件；否则为 "postgres" / "mysql"。
    DBDriver string `json:"dbDriver,omitempty"`
    // DBDSN 是独立库的连接串，用平台密钥 AES-256-GCM 密封后 base64 存储。
    DBDSN string `json:"dbDSN,omitempty"`
}
```

- 复用现有 [internal/secret](../internal/secret/secret.go)（`Seal` / `Open` / `DeriveKey`），与 `adminPass` 同一套密钥派生（`credentialSecret(cfg)` / `deriveCredentialKey`，见 [tenant/secret.go](../internal/tenant/secret.go#L16-L33)）。
- **轮换密钥会使旧 DSN 无法解密**，需在 UI/文档中说明（与现有 `adminPass` 风险一致）。
- registry 文件本就以 `0600` 落盘（[saveRegistry](../internal/tenant/tenant.go#L684-L689)），加密后进一步降低泄露面。

### 5.2 为什么不放租户库的 settings 表

`settings` 表（[settings.go](../internal/store/settings.go)）自身也在这套 schema 内。整租户外置后，「读 settings 拿 DSN」这一步本身就需要先连上目标库——**自举循环**。因此配置必须存放在**租户库之外**——即平台侧 registry（写入由公司控制台发起，见 §8.6）。`settings` 表继续保留（供站点配置等用途），但不承载本租户的 DSN。

### 5.3 读写通道

| 动作 | 发起方 | 落地 |
| --- | --- | --- |
| 读取（装配） | `Manager.build` | registry → `store.Open` |
| 写入（配置/清除） | **公司控制台**（经 §8.6 的 `DBConfigurator`） | 校验 → 加密 → 更新对应 `registryRecord` → `saveRegistry` → 热切换 |
| 只读总览 + 白名单 | 平台控制台 | 读 registry / 读环境配置，**不改**租户 DSN |

> 公司控制台**只能改写自己那条 record 的库字段**（由按 label 绑定的配置器保证），无法读取或修改其它租户。

---

## 6. 数据模型与方言

### 6.1 承载范围与 schema

整租户外置时，目标库需具备**完整 schema**（当前 [schemaStatements](../internal/store/store.go#L347-L417) 的全部语句 + 迁移）。

- **PostgreSQL**：现有 `schemaStatements` 即为 PG 合法写法（`TEXT PRIMARY KEY`、`CREATE INDEX IF NOT EXISTS`、`ON CONFLICT ... excluded.*` 均支持）。**开箱即用**。
- **MySQL**：需要方言化，差异点如下。

### 6.2 MySQL 方言差异清单

| 关注点 | SQLite / PostgreSQL | MySQL |
| --- | --- | --- |
| `messages.id` 主键 | `TEXT PRIMARY KEY` | MySQL 不允许 `TEXT` 做主键 → `VARCHAR(64)`（现有 [messagesStatements](../internal/store/store.go#L324-L342) 已处理 messages） |
| 其余表主键（agents/sites/visitors/conversations/ratings/audit_log/settings） | `TEXT PRIMARY KEY` | 同样需 `VARCHAR(n)` |
| 索引幂等 | `CREATE INDEX IF NOT EXISTS` | MySQL 不支持该子句 → 索引并入 `CREATE TABLE`，或先探测 `information_schema` 再建 |
| 列迁移 | `ALTER TABLE ADD COLUMN IF NOT EXISTS`（PG 原生） | MySQL 不支持 → 查询 `information_schema.columns` 判断后再 `ADD COLUMN` |
| Upsert | `ON CONFLICT(...) DO UPDATE SET c = excluded.c` | `ON DUPLICATE KEY UPDATE c = VALUES(c)` |
| Upsert（忽略） | `ON CONFLICT(...) DO NOTHING` | `INSERT IGNORE` 或 `ON DUPLICATE KEY UPDATE` 空更新 |
| 引擎/字符集 | — | `ENGINE=InnoDB DEFAULT CHARSET=utf8mb4` |
| 占位符 | `?` / PG 重写为 `$N` | `?`（同 SQLite，无需重写） |

Upsert 语句的改造点（共 4 处）：

- [EnsureSite](../internal/store/store.go#L572)（`ON CONFLICT DO NOTHING`）
- [upsertVisitor](../internal/store/store.go#L618)（`ON CONFLICT DO UPDATE ... excluded`）
- [SetSetting](../internal/store/settings.go#L33-L35)
- [ratings upsert](../internal/store/ratings.go#L19)

**建议**：把 upsert 收敛为 `store` 内的小助手（如 `upsertClause(d) string`），避免方言判断散落。

### 6.3 方言层

[dialect](../internal/store/store.go#L44-L52) 已含 `dialectMySQL`；`fixQuery`（[store.go](../internal/store/store.go#L153-L158)）对 MySQL 原样透传 `?`。整库路径只需：

1. `Open` 增加 `case DriverMySQL` 分支（当前仅 `OpenMessages` 接受 MySQL）。
2. `migrate` 与 `schemaStatements` 按方言选取 DDL。

---

## 7. 装配与生命周期

### 7.1 启动装配

`Manager.build` 按 registry 记录决定后端：

```go
func (m *Manager) build(ctx context.Context, rec registryRecord) (*Instance, error) {
    tcfg := *m.cfg
    tcfg.PublicURL = m.companyURL(rec.Label)
    tcfg.CompanyName, tcfg.CompanyLabel = rec.Name, rec.Label

    var (
        st  *store.Store
        err error
    )
    if rec.DBDriver == "" {
        // 未配置：保持现状（本机 SQLite 文件）。
        tcfg.DBPath = filepath.Join(m.dir, rec.Label+".db")
        st, err = store.Open(ctx, store.Options{Driver: store.DriverSQLite, DSN: tcfg.DBPath})
    } else {
        dsn, derr := decryptSecret(m.credKey, rec.DBDSN)
        if derr != nil {
            return nil, derr
        }
        // 注意 SkipPing：客户库宕机时进程仍需启动，便于控制台修复。
        st, err = store.Open(ctx, store.Options{
            Driver:   rec.DBDriver,
            DSN:      dsn,
            SkipPing: true,
        })
        // 记录「已配置但不可用」状态，供控制台显示（不阻断启动）。
        if err != nil {
            return nil, err // 仅当语法/参数错误时失败；网络错误由 SkipPing 兜住
        }
    }
    // ... 其余装配不变（hub / router / tokens / service / api）
}
```

```mermaid
sequenceDiagram
    participant B as Manager.build
    participant R as registry
    participant S as store.Open
    participant I as Instance
    B->>R: 读取 rec（含加密 DSN）
    alt rec 未配置独立库
        B->>S: Open(SQLite, dir/label.db)
    else 已配置
        B->>B: 解密 DSN
        B->>S: Open(driver, dsn, SkipPing=true)
        Note over S: 连不上不阻断启动
    end
    B->>I: 装配 hub/router/service/api
```

### 7.2 失败语义（整库外置）

| 场景 | 行为 |
| --- | --- |
| 未配置独立库 | 走本机 SQLite，行为与现状完全一致 |
| 已配置、启动时不可达 | **进程照常启动**，该租户 API 首次查询报错；公司控制台显示「不可用」并允许修复；平台只读总览同步（**提醒见 §10**） |
| 已配置、运行中不可达 | 该租户请求报错，**其它租户完全不受影响**（已物理隔离） |
| 独立库 DSN 解密失败 | 记错误日志，该租户标记不可用（密钥轮换过的典型情形） |
| 连接池耗尽/慢查询 | 单租户独立池 + 超时（见 §9），不拖垮进程 |

**与消息外置的差别**：消息外置失败只影响「发消息」；整库外置失败影响该租户**全部**读写。因此本方案对「启动不阻断」更依赖 `SkipPing` 与控制台可修复路径。

---

## 8. 配置入口（公司控制台 · 租户自助 / BYODB）

公司在**自己子域的客服控制台**（`/admin`）自助配置独立库。配置的**存储仍在平台 registry**（§5），但**编辑入口在公司侧**——因此公司实例需要一个「本租户作用域」的配置写入通道（§8.6）。

### 8.1 接口（公司子域，`requireAgent` + 管理员角色）

| 方法 | 路径 | 作用 |
| --- | --- | --- |
| `GET` | `/api/v1/admin/database` | 返回本租户当前库配置（driver、host/db、密码脱敏）与连通状态 |
| `POST` | `/api/v1/admin/database/test` | 仅测试连接（校验白名单 + 连通性 + 可选 schema），**不落库、不生效** |
| `PUT` | `/api/v1/admin/database` | 校验白名单 → 测试 → 持久化到 registry → **热切换生效**（含 `migrate` 选项） |
| `DELETE` | `/api/v1/admin/database` | 清除配置，回退本机 SQLite（可选是否搬回数据） |

> 接口挂在**公司子域**下：请求先经 Manager 解析到具体 `Instance`，再调用「本 label 绑定」的配置器，天然无法触达其它租户。

请求体（结构化字段优于裸 DSN，便于服务端校验与 UI 回填）：

```json
{
  "driver": "postgres",
  "host": "db.customer.com",
  "port": 5432,
  "database": "textai_c",
  "user": "textai",
  "password": "******",
  "sslmode": "require",
  "migrate": "none"
}
```

`migrate` ∈ `none`（只用空库）/ `schema`（建表，不搬数据）/ `copy`（建表并复制本机 SQLite 现有数据，见 §11）。

### 8.2 鉴权与授权

- 仅本租户的**管理员角色**可读写；普通客服只读或不可见。
- 是否对公司开放由**平台控制台的「每公司开关」**决定（与公司达成口头承诺即可开通），不再要求全局白名单；主机地址仍受 §8.4 约束。
- 所有写操作记**平台侧审计日志**（写在 registry 同侧，**不写租户库**，以免切换库时丢失）。

### 8.3 控制台页面（公司控制台）

在 `web/admin/*` 新增「数据库」设置页：引擎选择、连接字段、「测试连接」按钮、状态徽标（本机 / 独立库·在线 / 独立库·不可用）与切换确认（含「是否搬历史数据」显式选择）。弹窗沿用项目自定义 Modal 风格（**禁用原生 `confirm`/`prompt`**），文案双语。

### 8.4 安全约束（BYODB 必需）

公司自助等于把「连任意库」的能力开放给租户，必须收敛：

| 约束 | 说明 |
| --- | --- |
| **主机白名单（可选）** | 平台可选配置 `TEXTAI_DB_HOST_ALLOWLIST`（主机名 / CIDR）：配置后公司只能连白名单内主机；未配置时公司可连任意**公网**主机。是否对公司开放由每公司开关决定（口头承诺即可），**非 fail-closed**。 |
| **禁内网 / 元数据地址** | 显式拒绝 `127.0.0.1`、`169.254.169.254`、私有网段（除非显式列入白名单）。 |
| **防跨租户指向** | 若指向**平台托管**的库主机，强制 `database = textai_<label>`、账号为本租户专属，禁止连到他人库。 |
| **测试接口限流** | 每租户 `test` 调用限速（如 5 次/分钟），防止被当作端口扫描器。 |
| **错误脱敏** | 返回给公司的连接错误收敛为通用文案，不回显内网拓扑 / 驱动细节。 |
| **强制 TLS（可选开启）** | 可要求 `sslmode`/`tls` 非 `disable` 才允许保存。 |
| **凭据加密** | DSN 落 registry 前 AES-GCM 加密（§5.1）；接口永久脱敏。 |

### 8.5 平台侧只读总览

平台控制台（root 域）**不提供编辑**，仅在「公司明细」展示每家的 `dbDriver` 与 `dbStatus`（本机 / 独立库·在线 / 独立库·不可用），并提供「紧急清除」（回退本机 SQLite）以免公司自锁。是否保留该紧急入口由平台决定。

### 8.6 写入通道（公司实例 → registry）

`api`/`service` 当前不持有 `Manager`。注入一个**按 label 绑定**的配置器接口，`Manager` 实现：

```go
// tenant package
type DBConfigurator interface {
    Status(ctx context.Context) (DBConfigView, error)             // 脱敏视图 + 连通状态
    Test(ctx context.Context, cand DBConfig) error                // 仅测试（白名单 + 连通 + schema）
    Apply(ctx context.Context, cand DBConfig, mode string) error   // 白名单→测试→持久化→热切换
    Clear(ctx context.Context) error
}
```

- `Manager.build` 用 `m.dbConfigurator(rec.Label)` 构造该租户的 `api`；配置器内部闭包持有 label，**只能改自己那条 record**。
- 单租户模式（无 `Manager`）**不提供**自助入口（独立库仅经环境变量，本期不做，见 §13）。

> 编辑入口在公司侧，但「单一事实源」仍是平台 registry：公司提交 → 校验 → 加密 → 写 registry → 重建 Instance 生效。**公司控制台不直接持有 DSN 明文**，读取接口一律脱敏（只回 host/db/状态，密码为 `******`）。

---

## 9. 安全与运维

- **凭据**：DSN 加密存入 registry（§5.1），接口返回一律脱敏。
- **自助约束**：BYODB 的主机白名单 / SSRF 防护 / 限流 / 错误脱敏见 §8.4。
- **审计**：库配置的新增 / 变更 / 清除写入**平台侧审计日志**（JSONL，与 registry 同侧），含 label、时间、操作用户、脱敏后的目标（host/db），**不含密码**。
- **最小权限**：建议独立库账号仅需目标库的 `CREATE TABLE`（首次）与 `SELECT/INSERT/UPDATE/DELETE`。
- **连接池**：每租户独立池，默认 `MaxOpen=10 / Idle=2 / Lifetime=1h`（与现有 PG 默认一致，见 [openConnection](../internal/store/store.go#L245-L256)）。多租户下 `租户数 × 每池连接` 可能放大，需提供**全局池上限**与**每池上限**配置项。
- **超时**：PG `statement_timeout`；MySQL `readTimeout` / `writeTimeout`，防止单库慢查询拖垮进程。
- **TLS**：PG `sslmode`、MySQL `tls=` 作为配置项透传。
- **健康检查**：`/api/v1/health` 增补各租户库连通摘要（仅上报，不改变进程健康判定）。
- **备份**：外置租户的库备份责任转移到平台/客户；`deploy/backup.sh` 需跳过外置租户，文档明确说明。

---

## 10. 连接失败的通知与告警（DB 不可用提醒）

> 诉求：独立库连不上时**必须及时、明确地提醒到人**；并且**提醒通道本身不能依赖该租户库**（否则库挂了就发不出提醒）。

### 10.1 谁会收到提醒

| 受众 | 优先级 | 目的 |
| --- | --- | --- |
| 该公司的**管理员 / 客服** | 首要 | 知情并修复（检查库 / 配置） |
| **平台运维** | 次要 | 平台只读总览可见，必要时「紧急清除」救场（§8.5） |
| **访客** | 兜底 | 发送失败时给友好文案，不暴露内部细节 |

### 10.2 检测时机（三处信号）

1. **启动时**：`build` 用 `SkipPing`，连不上不阻断启动，立即置该租户库状态为 `unavailable`（§7.2）。
2. **运行中探针**：后台健康探针每 N 秒（默认 30s）对每个**已外置**租户库 `Ping`；**连续 3 次失败**才判定 `down`（去抖，防抖动误报）。
3. **请求失败**：任一 DB 操作返回连接类错误（`connection refused` / `bad connection` / 超时）→ 立即标记 `down` 并触发告警。探针是兜底，**请求是最快的信号源**。

### 10.3 运行中途断开的即时告知（会话进行中）

库在**会话进行中**断开时（后台探针可能还没轮到），必须**立即**告知，而不是等用户下一次操作才静默失败：

1. **失败即感知**：任一读写返回连接类错误（`connection refused` / `bad connection` / 超时）→ 立刻把该租户库置 `down` 并**立即触发提醒**（不等探针周期）。
2. **面向「正在操作的人」的就地反馈**：触发失败的那次操作，前端**就地**弹错误（toast / 行内提示），如 `发送失败：数据库连接异常，正在重试…`，并给「重试」按钮——**不能让消息静默丢掉**。
3. **面向全租户在线用户的广播**：同时向该租户所有在线连接推 `system.db_status{state:"down"}` → 所有已打开控制台的坐席 / 管理员立即看到**常驻警示横幅** + 可选提示音。
4. **短暂抖动 vs 持续断开**：单次错误先按 `degraded` 处理并**快速自动重试**（如 2 次、间隔 500ms）；重试仍失败或连续失败则升级为 `down` 并再广播一次（去抖见 §10.4）。
5. **恢复即时回执**：探针或下次成功请求恢复后，推 `state:"online"` → 横幅自动消失 + toast「数据库连接已恢复」。

> 与「启动时不可达」的区别：启动时用户还没进控制台，只能靠横幅 / 外部渠道；**中途断开**时用户往往正看着界面，因此**就地 toast + 全租户广播**保证第一时间知情。

```mermaid
sequenceDiagram
    participant U as 坐席/管理员（已登录）
    participant FE as 控制台前端
    participant API as 租户 API
    participant DB as 独立库
    participant H as hub
    U->>FE: 发送消息
    FE->>API: POST /messages
    API->>DB: INSERT ...
    DB--xAPI: connection refused
    API->>API: 标记 down（去抖）
    API-->>FE: 503 {code:"DB_UNAVAILABLE"}（附重试建议）
    FE-->>U: 就地 toast「发送失败：数据库连接异常，正在重试…」+ 重试按钮
    API->>H: 广播 system.db_status{down}
    H-->>FE: 全租户在线会话弹常驻横幅 + 提示音
    Note over DB,H: 恢复后探针/成功请求 → 广播 online → 横幅消失 + 「已恢复」toast
```

### 10.4 状态机与去抖

- 状态：`online` / `degraded`（偶发单次错误） / `down`。
- **仅在状态跃迁时告警**（`online→down`、`down→online`），配合失败阈值 + 冷却窗口（默认 5 分钟），**避免刷屏**。
- 恢复时发「已恢复」提示（`down→online`），前端横幅自动消失。

### 10.5 提醒渠道（均不依赖该租户库）

| 渠道 | 依赖租户库？ | 说明 |
| --- | --- | --- |
| **WS 实时事件** `system.db_status` | 否（hub / JWT 在内存） | 状态跃迁时向该租户**已连接**的坐席 / 管理员 hub 广播；前端弹**常驻警示横幅** + 可选提示音（复用现有 Web Audio `playChime`） |
| **API 结构化错误** | 否 | DB 不可用时，该租户 API 统一返回 `503 {code:"DB_UNAVAILABLE"}`；前端据此渲染遮罩 / 横幅 / 就地 toast，覆盖**未连 WS** 或**登录阶段** |
| **登录页提示** | 否 | 若登录需查 agents 表而库不可用，登录失败须提示「数据库连接异常」而非「账号或密码错误」（否则误导） |
| **平台只读总览** | 否（平台库独立） | 平台控制台显示 `dbStatus=unavailable` + 最近错误摘要 |
| **外部渠道（邮件 / Webhook）** | 否 | 状态跃迁时推公司管理员。**强烈建议开启**——库挂时公司控制台往往已无法登录（见 §10.7），外部渠道是**唯一可靠触达** |

### 10.6 前端表现

- **就地 toast（运行中途断开）**：触发失败的那次操作立即弹提示（含「重试」），**并标记未送达的消息**（如消息气泡显示「未发送 · 点击重试」），避免静默丢失（§10.3）。
- 公司控制台顶部**常驻警示横幅**（**琥珀色**，项目禁用红色）：`⚠ 数据库连接异常，消息可能无法收发。请检查数据库配置或联系平台。`
- 库状态徽标三态：`在线` / `不可用` / `本机 SQLite`。
- 恢复后横幅自动消失，并提示一次「已恢复连接」。
- 访客端：发送失败给柔和提示 + 重试，**不暴露**内网 / 驱动细节。

### 10.7 关键约束：库挂时公司控制台可能已不可用

登录本身要查租户库（`agents` 表），因此**库宕机时公司管理员可能无法登录**来「自助修复」。由此：

1. 已登录会话靠 **WS 横幅 / toast** 即时感知；
2. 被锁在外面的管理员靠 **外部渠道**（邮件 / IM / Webhook）获知；
3. 平台侧「**紧急清除**」（§8.5）作为最后兜底，回退本机 SQLite 让其恢复可用。

> 这也是把「外部渠道」从「可选」提升为「**建议默认开启**」的原因。

### 10.8 与配置页联动

- 配置页显示**实时连通状态** + 「重新测试」按钮，复测即刷新状态。
- 连续失败时给出排查建议：主机 / 端口、白名单、账号权限、TLS、库是否放行应用出口 IP。

---

## 11. 切换与数据迁移

切换某租户的库，**是否搬历史数据**必须显式选择：

| 模式 | 行为 | 适用 |
| --- | --- | --- |
| `none` | 只切换后端，目标库需已就绪；旧数据仍在旧库（新库看不到） | 目标库已手工准备好 |
| `schema` | 在目标库建完整 schema，不搬数据 | 接受空库起步 |
| `copy` | 建 schema + 把本机 SQLite 现有数据逐表复制到目标库 | 需要保留历史 |

`copy` 的实现要点：逐表 `SELECT` 本机 → 批量 `INSERT` 目标库；**在与写入并发时需短暂停写**（或接受极小窗口内新消息落旧库后补搬）。本期建议提供**离线迁移**（公司管理员在维护窗口执行），把在线零停机迁移列为后续增强。

### 切换生效策略

推荐：**重建 Instance + 原子替换 map 条目**。

- `Manager.Resolve`（[tenant.go](../internal/tenant/tenant.go#L256-L277)）已按请求实时读取 `m.tenants`，`server.NewHost` 是**每次请求**做 host 解析；因此把 `m.tenants[label]` 换成新 `Instance` 后，**后续请求自动走新后端**。
- 旧 `Instance` 的 `Store` 在**宽限期后**关闭（避免正在处理的请求被打断）。
- 任一步失败（解密/连接/建表/落库）→ **不改变现状**并返回错误，registry 不写。

> 简易兜底：若实现热切换成本偏高，可先做「写 registry + 提示需重启进程（由平台运维执行 PM2 restart）」，把热切换列为后续增强。功能正确性不依赖热切换。

---

## 12. 附件（图片）的存储与隔离

> 结论先行：**附件是磁盘文件，不进数据库**。独立库只承载「消息里的图片 URL 引用」；图片本体仍落平台侧磁盘。为避免与 silo 隔离哲学冲突，附件目录必须**按租户隔离**。

### 12.1 现状：图片不在数据库里

- 上传：[handleUpload](../internal/api/upload.go#L48-L109) 把 PNG/JPEG 写到 **`TEXTAI_UPLOAD_DIR`**（默认 `./data/uploads`），文件名 `img_<24hex>.<png|jpg>`（[config.go](../internal/config/config.go#L42-L46)）。
- 数据库**只存 URL 字符串**：消息 `content` 即 `/api/v1/uploads/<name>`，`contentType=image`；回读由 [handleServeUpload](../internal/api/upload.go#L114-L123) 从磁盘 `ServeFile`。
- **问题**：`UploadDir` 是全局配置，**所有租户共用同一目录**——[tenant.build](../internal/tenant/tenant.go#L551-L556) 里 `tcfg := *m.cfg` 只覆盖了 `DBPath/PublicURL/CompanyName/CompanyLabel`，**没有覆盖 `UploadDir`**。多租户图片混在一个盘，与「一租户一库」的隔离诉求不一致。

### 12.2 决策：每租户独立附件目录

| 维度 | 选择 |
| --- | --- |
| 图片本体 | 平台侧磁盘，**每租户独立目录** |
| 目录 | `TEXTAI_TENANTS_DIR/<label>/uploads`（与 `<label>.db` 同根，便于归档 / 备份） |
| 库里的引用 | 仅 URL 字符串，随消息进该租户的独立库 / 本机库 |
| 回读 | 走该租户自己的 `UploadDir`，天然隔离 |

实现：`build` 里加一行 `tcfg.UploadDir = filepath.Join(m.dir, rec.Label, "uploads")`；目录由 `handleUpload` 已有的 `MkdirAll` 惰性创建。**单租户模式**（无 `RootDomain`）不受影响，仍用 `TEXTAI_UPLOAD_DIR`。

> 附带收益：URL 里文件名对外不可猜；按租户分目录后，即便名字被猜到，在另一租户子域下也会 `404`（原共享目录会命中）。

### 12.3 边界（务必对客户讲清）

- 本方案**不解耦附件与平台**：图片仍落在**平台所在主机**的磁盘上，**不会**进公司的 PostgreSQL/MySQL。
- 若合规要求「**附件二进制也必须存进公司自己的环境**」→ 需要**对象存储外置**（S3 / OSS / MinIO 或客户自带 bucket，库里只存 key）。本方案**不含**，列为后续增强（见 §16 风险表）。
- 若接受「元数据在公司库、附件在平台盘（按租户隔离）」→ §12.2 即可满足。

### 12.4 迁移与既有文件

- 现存 `./data/uploads` 下的历史图片**不自动搬迁**（挪目录 / 改名会破坏已入库的 URL）。可选：对老租户做一次性归属（复制到 `<label>/uploads`），或保留全局目录作兼容回退。
- 切换数据库（§11）**不影响附件目录**：附件始终在本机，不随库搬迁。

---

## 13. 兼容性与迁移

- 现有部署（未配置独立库）**零迁移、零行为变化**。
- 本机 `<label>.db` 文件**保留**：未外置租户继续使用；`copy` 迁移后可作为冷备归档，**不自动删除**。
- 单租户模式（无 `RootDomain`）不受影响：仍读 `TEXTAI_DB_PATH`；如需单租户也支持独立库，可通过环境变量另开入口（可选，本期不做）。
- 与 message-store 的 `AttachMessages` 并存：整租户外置的租户，其 `Store.messages` 保持为空（消息天然落在该租户的独立库里）；未外置租户仍可单独外置 messages。

---

## 14. 分阶段实施计划

| 阶段 | 内容 | 验收 |
| --- | --- | --- |
| **M1 配置与装配（PG）** | registry 加 `dbDriver/dbDSN`；`build` 按记录选后端 + 覆盖 `UploadDir` 为按租户目录（§12.2）；复用 `internal/secret`；`SkipPing` + 状态记录 | 未配置租户零变化；配置 PG 后该租户全表落 PG 且附件落 `<label>/uploads`，其它租户不受影响 |
| **M2 自助入口** | 4 个公司侧接口（§8.1）+ `DBConfigurator` 写入通道（§8.6）+ 白名单/限流/审计（§8.4）+ 公司控制台页 `web/admin/*` + 平台只读总览 + **DB 不可用提醒**（§10：状态探针 + WS 横幅 + `503 DB_UNAVAILABLE`） | 公司在自己的控制台完成「测试→保存→生效→回退」闭环；库连不上时有明确提醒 |
| **M3 MySQL 整库** | `Open` 接受 MySQL；方言化 `schemaStatements`/`migrate`；upsert 助手；DDL 差异 | `TEXTAI_TEST_MYSQL_DSN` 集成测试通过 |
| **M4 切换与迁移** | `none/schema/copy` 三模式；重建实例 + 原子替换；失败回滚 | 切换验收脚本通过；失败不改现状 |
| **M5 运维** | 池上限、超时、TLS、备份跳过、health 摘要、**外部渠道告警（邮件 / Webhook，§10.4）**、文档 | 部署文档更新；`backup.sh` 正确跳过外置租户；库故障可触达管理员 |

---

## 15. 测试计划

- **单元**：方言 `upsertClause` / `fixQuery`；`schemaStatements(d)` 三方言字符串断言。
- **集成（PG）**：扩展 [postgres_test.go](../internal/store/postgres_test.go)（`TEXTAI_TEST_PG_DSN`）覆盖「整库 = 独立 PG」全表读写。
- **集成（MySQL）**：新增 `mysql_full_test.go`（`TEXTAI_TEST_MYSQL_DSN`，未设置则 `t.Skip`）。
- **租户装配**：临时 `Manager` + 伪造 registry，断言配置后 `Instance.Store` 指向独立库、未配置指向 SQLite。
- **附件隔离**：两个租户各自上传 → 断言分别落在各自 `<label>/uploads`；在 A 租户子域访问 B 租户的文件名 → `404`。
- **失败语义**：给不可达 DSN，断言**进程仍启动**、该租户报错、**其它租户正常**。
- **切换**：`copy` 后断言目标库行数与原 SQLite 一致；失败 DSN 断言 registry 未变、内存未变。
- **告警**：模拟库不可达 → 断言状态跃迁触发一次 WS `system.db_status` + API 返回 `503 DB_UNAVAILABLE`，恢复后触发一次「已恢复」，冷却窗口内不重复告警。
- **回归**：未配置任一独立库时 `go test ./...` 与原结果一致。

---

## 16. 风险与未决问题

| # | 风险 / 问题 | 说明 |
| --- | --- | --- |
| 1 | MySQL 整库方言改造量 | `ON CONFLICT`/`ADD COLUMN IF NOT EXISTS`/`TEXT` 主键/索引幂等，需成体系处理，建议 M3 独立交付 |
| 2 | 连接池放大 | `租户数 × 池上限`；需全局上限 + 监控 |
| 3 | 独立库故障即该租户整体不可用 | 隔离的必然代价；控制台需显著暴露实时状态 |
| 4 | `copy` 迁移期间的一致性 | 有写入时需停写窗口或补搬；本期建议离线迁移 |
| 5 | 密钥轮换导致 DSN 不可解 | 与 `adminPass` 同风险；需迁移/重录策略 |
| 6 | 热切换的旧连接排空 | 需宽限期 + 关闭旧 `Store`，避免打断在途请求 |
| 7 | 备份责任边界 | 外置后备份归平台/客户；`backup.sh` 与文档需同步 |
| 8 | **BYODB 放开「连任意库」** | 内网 SSRF / 跨租户指向 / 端口探测；用主机白名单（fail-closed）+ 私网拒绝 + 限流 + 审计收敛（§8.4） |
| 9 | 公司误配导致自锁 | 提供「紧急清除」回退本机 SQLite（§8.5），避免公司把自己锁在不可用状态 |
| 10 | 公司自建库运维能力参差 | 连接失败 / 慢查询责任在客户侧；UI 需明示状态、文档需说明平台仅保证连通与错误可见 |
| 11 | 告警刷屏 / 误报 | 库抖动引发告警风暴；用「连续失败阈值 + 状态跃迁 + 冷却窗口」去抖（§10.4） |
| 12 | 库挂时管理员被锁在门外 | 登录需查租户库，故外部渠道（邮件/Webhook）为可靠触达；平台「紧急清除」兜底（§10.7） |
| 13 | 附件仍在平台磁盘 | 独立库只搬「消息里的图片 URL」，图片本体仍落平台主机；若客户要求附件也进自有环境，需对象存储外置（S3/OSS/MinIO），本方案不含（§12.3） |

---

## 附录 B：受影响文件清单

**修改**
- [internal/tenant/tenant.go](../internal/tenant/tenant.go)：`registryRecord` 加 `dbDriver/dbDSN`；`build` 按记录选后端 + 覆盖 `UploadDir` 为按租户目录（§12.2）；实现**按 label 绑定**的 `DBConfigurator`（§8.6）；新增切换方法（重建 Instance + 原子替换）。
- [internal/tenant/platform.go](../internal/tenant/platform.go)：`companyView` 增 `dbDriver/dbStatus` **只读**字段；「紧急清除」（§8.5）。
- [internal/api/api.go](../internal/api/api.go)：新增 4 个**公司侧**接口 `/api/v1/admin/database*`（§8.1），接入 `DBConfigurator`。
- [internal/tenant/secret.go](../internal/tenant/secret.go)：复用（无需改）。
- [internal/store/store.go](../internal/store/store.go)：`Open` 接受 MySQL；`schemaStatements`/`migrate` 方言化；upsert 助手。
- [internal/store/settings.go](../internal/store/settings.go) / [ratings.go](../internal/store/ratings.go)：upsert 走方言助手。
- [internal/config/config.go](../internal/config/config.go)：新增 `TEXTAI_DB_HOST_ALLOWLIST`（可选，不再是启用自助配置的前置条件）、强制 TLS 开关、池上限 / 超时等配置项。
- [web/admin/*](../web/admin/)：公司控制台「数据库」设置页、**DB 不可用警示横幅**与状态徽标（§10.5）。
- [internal/hub/hub.go](../internal/hub/hub.go)：新增 `system.db_status` 事件广播（状态跃迁时推该租户在线连接，§10.4）。
- [web/platform.html](../web/platform.html)：公司明细只读 `dbStatus` 展示。
- [deploy/backup.sh](../deploy/backup.sh)：跳过外置租户。

**新增**
- `internal/tenant/dbconfig.go`：`DBConfigurator` 实现 + 主机白名单校验（SSRF）/ 测试限流 / 审计日志。
- `internal/tenant/health.go`：外置库健康探针 + 库状态机 + 去抖（§10）。
- `internal/store/mysql_full_test.go`：MySQL 整库集成测试。
- 迁移实现（`internal/tenant/migrate.go` 或 `internal/store/migrate.go`）：`none/schema/copy`。

**依赖新增**
- `github.com/go-sql-driver/mysql`（已在 `go.mod`，纯 Go，`CGO_ENABLED=0` 仍成立）。
