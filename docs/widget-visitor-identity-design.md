# TextAI — 第三方访客名称带参接入设计（免签名 · 方案 A）

> 状态：设计稿（待评审 · 已选定方案 A）
> 目标读者：接入方（第三方站点）集成负责人 / 架构评审
> 相关代码：[web/widget.js](../web/widget.js)、[internal/api/api.go](../internal/api/api.go)、[internal/service/service.go](../internal/service/service.go)、[internal/model/model.go](../internal/model/model.go)、[web/admin/admin.js](../web/admin/admin.js)
> 关联文档：[api.md](./api.md)、[architecture.md](./architecture.md)
> 说明：本期**选定方案 A（免签名展示名）**，详见 §1–§13；带签名断言的**方案 B 完整设计**见 §14，作为防伪造 / 稳定身份场景的备选与升级路径。

---

## 1. 背景与目标

### 1.1 背景

第三方站点在自己的页面里嵌入 TextAI widget。该站点已经知道「当前登录用户是谁」，希望把这个**名称**带进聊天，让坐席在会话里看到真实访客姓名，而不是匿名的 ID 尾号。

### 1.2 本方案定位（方案 A = 免签名展示名）

- 只解决**展示名**：把第三方传入的名称显示在坐席侧。
- **不做身份验证**：传入的名字视为「自我申报」，不可信、不防伪、不用于任何身份/权限判定。
- **不追求跨设备稳定身份**：访客仍是浏览器 token 维系的匿名访客。

> 一句话：这是一个「给访客起个名字」的便捷入口，不是「登录态接入」。

### 1.3 目标

1. 提供一条**干净、官方**的入口，让宿主页把访客名带进来。
2. 对传入值做**基本的清洗与长度约束**，避免脏数据 / 注入。
3. 坐席端能**区分**「自我申报的名字」与匿名访客，避免被误导。
4. **零破坏兼容**：未接入的站点行为逐字不变。

### 1.4 非目标

- 防伪造、跨设备稳定身份、email/phone 喂线索 —— 均属方案 B，本期不做。
- 改动坐席 / 平台账号鉴权体系。

---

## 2. 现状分析

好消息是服务端几乎不用动，缺口集中在「前端入口」。

| 环节 | 现状 | 引用 |
| --- | --- | --- |
| 会话请求体 | **已包含 `name` 字段**，服务端直接透传给 service | [sessionRequest](../internal/api/api.go#L605-L610)、[handleVisitorSession](../internal/api/api.go#L628) |
| 落库 | `visitor.Name = TrimSpace(name)`，写入 `visitors.name` | [OpenVisitorSession](../internal/service/service.go#L137) |
| 已有访客 | **仅当 `visitor.Name == ""` 时才沿用旧值**，非空则不覆盖 | [service.go#L143-L147](../internal/service/service.go#L143-L147) |
| 前端取值 | `name` 只取自 `localStorage.identity.name`，**宿主页无入口** | [openSession](../web/widget.js#L1798-L1799) |
| 对外 API | 仅 `init / open / close / destroy`，无 `identify` | [window.TextAI](../web/widget.js#L2327-L2345) |
| 坐席展示 | 有 `visitorName` 用名字，无则回落 `visitorId` 尾 4 位 | [visitorBaseName](../web/admin/admin.js#L1172-L1175) |

**结论**：方案 A ≈ 「暴露一个前端入口 + 补清洗 + 坐席标识」，服务端主体逻辑已就绪。

---

## 3. 语义与信任声明（务必写进接入文档）

| 项 | 约定 |
| --- | --- |
| 名字来源 | 宿主页传入，**自我申报（claimed）** |
| 可信度 | 不可信。第三方页面可传任意名字 |
| 用途 | **仅展示**。不得用于身份判定、权限、去重、线索归属 |
| 防伪 | 无 |
| 隐私 | 传真实姓名前，第三方需自行完成对访客的告知与授权 |

---

## 4. 交互设计

### 4.1 运行时 API（推荐）

```js
// 初始化前后均可调用；调用早于 init 时进入 pending 缓冲，init 后自动生效
TextAI.identify({ name: '张三' });
```

- 只接受 `name`（后续如需可扩展 `avatar`，本期不做）。
- 内部写入 `this.identity.name` 并 `persistIdentity()`，随后由 `openSession` 正常携带。

### 4.2 静态属性（可选便捷方式）

```html
<script src="https://HOST/widget.js" data-site="demo-site" data-name="张三" async></script>
```

- 入口优先级：**运行时 `identify()` > `data-name` > 已有 `localStorage`**。
- 适用于「服务端渲染页面时已知名字」的场景；SPA 登录后再识别的场景一律走 4.1。

### 4.3 时序

```
宿主页登录态就绪
   │  4.1 TextAI.identify({name})   或   4.2 data-name
   ▼
widget.openSession()  ──POST /api/v1/visitor/session {siteKey, token, name, meta}──▶ 服务端
                                                                          │
                                                        visitor.name = clean(name)
                                                                          ▼
                                                        返回 session（结构不变）
```

---

## 5. 前端改动清单

| # | 位置 | 改动 |
| --- | --- | --- |
| 1 | [window.TextAI](../web/widget.js#L2327-L2345) | 新增 `identify(payload)`；含 pending 缓冲（init 前调用先存，init 后 flush） |
| 2 | [loadScriptConfig](../web/widget.js#L1021-L1038) | 支持读取 `data-name` |
| 3 | [openSession](../web/widget.js#L1790-L1823) | 无需改协议（已带 `name`）；确保取值为「identify > data-name > 存量」 |
| 4 | 客户端清洗 | `String(name).trim()`，去除控制字符，超长在客户端先截断（与服务端上限一致） |

---

## 6. 服务端改动清单

| # | 位置 | 改动 |
| --- | --- | --- |
| 1 | [handleVisitorSession](../internal/api/api.go#L612-L635) | 对 `req.Name` 调用 `truncateRunes(strings.TrimSpace(...), maxVisitorNameRunes)` 做清洗（`truncateRunes` 已存在，[api.go#L412](../internal/api/api.go#L412)） |
| 2 | 命名上限 | 新增常量 `maxVisitorNameRunes`（建议 64），与 lead 的 `maxLeadName` 保持风格一致 |
| 3 | （可选）来源标记 | 在 `visitor.meta` 写入 `nameSource: "claimed"`，为坐席标识与未来方案 B 的 `verified` 留位 |
| 4 | 采纳策略 | 见 §7 待确认项 —— 是「仅新建采纳」还是「每次提供即覆盖」 |

> 无需改表：`visitors.name` 与 `visitors.meta`（`map[string]string`）[已存在](../internal/model/model.go#L117-L134)。

---

## 7. 名字是否覆盖（已核实：策略二为原生行为）

核查结论：**服务端当前已经是「宿主页传了名字就覆盖」**，无需新增分支：

- [OpenVisitorSession](../internal/service/service.go#L134-L150) 用传入的 `name` 构造 visitor，仅在**新名为空**时才回落到旧名（`if visitor.Name == "" { visitor.Name = existing.Name }`）。
- [UpsertVisitor](../internal/store/store.go#L1088-L1102) 的冲突更新用 `name = CASE WHEN <新名> <> '' THEN <新名> ELSE <旧名> END`。

两者叠加的结果就是：

- **策略二（宿主页权威）＝现状**：只要传了非空名字就覆盖 `visitors.name`；传空名则保留旧名。
- 不存在「只有新访客能命名」的限制——同一访客再传不同名字会实时更新。

约定与边界：

- 只覆盖 `name`，**不得触碰坐席私有 `visitor.note`**（[独立字段](../internal/model/model.go#L131)）。
- 因此 A 方案**服务端零逻辑改动**，只补一层清洗/长度上限（§6）。

> 结论：方案 A 遵循策略二。第三方改昵称、换登录用户时，坐席端会跟着变，符合直觉。

---

## 8. 坐席端标识（可选 · 建议同期做）

让坐席一眼看出「这名字是第三方申报的、未经核实」：

- 会话列表 / 访客档案的名字旁，对 claimed 名字加浅色「未验证」标记；匿名访客维持现状（ID 尾 4 位）。
- 若落地了 §6.3 的 `meta.nameSource`，前端据此判断即可；否则本期可作为纯 UI 约定。

> 依赖 [visitorBaseName](../web/admin/admin.js#L1172-L1175) 与访客档案渲染处（[admin.js profile 区](../web/admin/admin.js#L144-L146)）。

---

## 9. 安全与护栏

- **注入防护**：名字最终进入坐席端 DOM，渲染必须走 `textContent`，禁止 `innerHTML` 拼接。
- **长度与字符**：前后端双重 `trim` + 截断（64 runes），剥离控制字符与换行。
- **限流**：注意 `/api/v1/visitor/session` **目前没有限流**（仅 `login` 与 `lead` 接了 [ratelimit](../internal/ratelimit/ratelimit.go)，见 [api.go#L59-L60](../internal/api/api.go#L59-L60)）。A 方案风险低，可不补；若担心刷接口可另加一个 limiter。
- **认知护栏**：接入文档必须显著声明「名字不可信，仅展示」，避免第三方误当身份用。

---

## 10. 兼容性与数据模型

- **兼容**：未调用 `identify` / 未配 `data-name` 的站点，行为与今天逐字一致；`sessionRequest` 未新增字段。
- **数据模型**：无改动。可选新增 `visitor.meta.nameSource`。

---

## 11. 分期落地建议

| 阶段 | 内容 |
| --- | --- |
| **P0（本期 · 已实现）** | 前端 `TextAI.identify({name})` + `data-name`；服务端清洗 + 64 runes 长度上限；采纳策略遵循 §7（策略二，原生行为） |
| **P1** | 坐席端「未验证」标记 + `meta.nameSource`；接入示例代码（HTML / SPA） |
| **未来（方案 B）** | 若第三方要求防伪造或跨设备稳定身份，升级为签名断言：`identify(assertion)` + `ext:<siteKey>:<sub>` 稳定映射 + 接入密钥 |

> P0 落地明细：`web/widget.js` 新增 `identify()` / `sanitizeName()` / `data-name` 解析与缓冲；`internal/api/api.go` 新增 `maxVisitorNameRunes = 64` 并对 `req.Name` 做 `truncateRunes(strings.TrimSpace(...))`；`widgetVersion` bump 至 `20261219c`；新增集成测试 `TestVisitorNameIsSanitized`。服务端无需改动覆盖逻辑（§7）。

---

## 12. 第三方接入指南（怎么用）

**前置条件**：第三方只需从自己的控制台拿到 **siteKey** 和嵌入脚本地址，**无需后端、无需密钥、无需签名**——所有事情都在前端完成。

### 12.1 关键时序（决定了两种用法）

widget 默认自动初始化：[boot()](../web/widget.js#L1722-L1732) 在页面加载时就会 `syncIdentity → openSession`。所以「名字什么时候能拿到」决定了用哪种接入方式：

- 名字**页面渲染时就有**（服务端渲染 / 静态页）→ 用 **12.2 一行属性**。
- 名字**登录后异步才有**（SPA）→ 用 **12.3 运行时 API**，并关掉自动初始化。

### 12.2 用法一：静态页 / 服务端渲染（零 JS）

```html
<script src="https://YOUR_HOST/widget.js" data-site="SITEKEY" data-name="张三" async></script>
```

页面渲染时宿主页已知道登录用户，直接把名字写进 `data-name`。无需任何额外脚本。

### 12.3 用法二：SPA / 登录后才知道名字（推荐运行时 API）

关闭自动初始化，等登录态就绪后再 `identify` + `init`：

```html
<script src="https://YOUR_HOST/widget.js" data-site="SITEKEY" data-auto="false" async></script>
<script>
window.addEventListener('textai:ready', async function () {
  var me = await fetch('/api/me').then(function (r) { return r.json(); }); // 你自己的登录态
  window.TextAI.identify({ name: me.displayName }); // 名字就绪
  window.TextAI.init();                             // 手动初始化，名字随会话带出
});
</script>
```

> `identify()` 在 `init()` 之前调用会进入 **pending 缓冲**，`init` 时自动生效；因此顺序不会踩空。

### 12.4 用法三：名字晚到 / 用户切换（登录、登出、换人）

若会话已建立后名字才变化，调用 `identify()` 需**重开会话**把新名字推给服务端（实现要求：`identify` 检测到会话已开且名字变更时，重新 `openSession`）。

```js
// 登录 / 切号后
window.TextAI.identify({ name: user.displayName });

// 登出后清空，避免下一个用户被贴错名字
window.TextAI.identify({ name: '' });
```

### 12.5 名字最终显示在哪

坐席端会话列表 / 访客档案里显示该名字（有名字用名字，无名字回落 `visitorId` 尾 4 位，见 [visitorBaseName](../web/admin/admin.js#L1172-L1175)）。

- 名字**仅展示**，不参与身份判定（见 §3）。
- 具体是「仅新访客生效」还是「宿主页权威覆盖」取决于 §7 的策略选择，直接影响 §12.4 的效果。

---

## 13. 决策记录与待确认问题（方案 A）

**已决（P0 落地）**：

1. **采纳策略** → **策略二（宿主页权威覆盖）**，且经核查为服务端原生行为，无需改动（§7）。
2. **名字长度上限** → **64 runes**（`maxVisitorNameRunes`），前端 `MAX_NAME_CHARS` 同期对齐。

**待确认（P1 及以后）**：

3. **是否做坐席「未验证」标识**（`meta.nameSource`），还是纯 UI 约定？
4. **是否需要 `avatar` / `email`**：本期只做 `name`，是否预留（不做验签，仅展示）？

---

## 14. 方案 B：签名身份断言（详细设计 · 备选）

> 状态：**备选设计（未选定）**。当第三方要求**防伪造**、**跨设备稳定身份**或**用身份喂线索**时，升级到本方案。安全强度比方案 A 高一个量级（见 §14.8）。

### 14.1 信任模型（三层）

| 层级 | 来源 | 可信度 | 用途 | 需签名 |
| --- | --- | --- | --- | --- |
| 匿名 | 浏览器 token | —— | 默认访客 | 否 |
| **claimed** | 宿主页明文（方案 A） | 不可信 | 仅展示 | 否 |
| **verified** | 第三方后端签名断言 | 可信 | 稳定身份 / 线索 / 信任决策 | **是** |

**铁律**：只有验签通过的身份，才可被当成「同一个用户」处理（跨设备续聊、线索归属、去重）。明文本地传入的只能当展示标签。

### 14.2 握手时序

```
第三方后端                     第三方前端                    TextAI 服务端
   │ 1. 用站点接入密钥签发 assertion ──┐
   │                                  ▼
   │                    2. 页面就绪后注入
   │                       TextAI.identify({assertion})
   │                                  │
   │                 3. openSession 携带 assertion ──▶ 4. 验签 + 校验 TTL
   │                                                       │ 成功：派生稳定 visitorID
   │                                                       │ 写入 name/meta(verified)
   │                                                       ▼
   │                 5. 返回 session（同现有结构） ◀─────────
```

### 14.3 断言格式

推荐 **HMAC-SHA256 裸串**（无外部依赖，第三方任意语言易实现）：

```
base64url(payloadJSON) + "." + base64url(HMAC_SHA256(secret, base64url(payloadJSON)))
```

也等价支持 **JWT HS256**（本项目已用 `golang-jwt/v5` 的 HS256，见 [auth.go#L1-L11](../internal/auth/auth.go#L1-L11)）。注意：**不要复用** `auth.Manager`（它承载的是我方签发/校验），第三方断言使用独立的站点密钥与独立校验路径。

payload 建议：

```json
{
  "sub": "user_12345",          // 外部稳定用户 ID（必填）—— 用于派生稳定 visitorID
  "name": "张三",                // 展示名（可选）
  "email": "z@example.com",     // 可选，用于线索
  "avatar": "https://...",      // 可选
  "iat": 1734500000,            // 签发时间
  "exp": 1734500300             // 过期时间（建议 ≤ 5 分钟）
}
```

### 14.4 稳定身份映射

验签通过后，**不再信任 `localStorage` 指纹**，改为确定性派生：

```
visitorID = "ext:" + siteKey + ":" + sub
```

同一外部用户在任意设备/浏览器 → 同一 `visitorID` → 同一会话可续。带 assertion 的请求走 `ext:` 分支；未带则走现有匿名分支，两者互不干扰。

### 14.5 密钥管理

- **粒度**：每站点（siteKey）一份独立接入密钥（integration secret）。
- **落库**：控制台生成，用 [tenant/secret.go 的 `encryptSecret`](../internal/tenant/secret.go#L23-L33)（AES-256-GCM）加密后写入该站点配置，**严禁明文落库**（与项目既有「凭证加密存储」约束一致）。
- **API 回显**：只回 `hasSecret: true/false` 与掩码，绝不回明文（复用 [channel.go 的脱敏模式](../internal/service/channel.go#L110-L114)）。
- **轮换**：支持「重置密钥」，重置后旧签名**立即失效**（fail-closed）。
- **不下发**：密钥不进入 `widgetConfig`，绝不暴露给前端。

### 14.6 widget 对外 API

```js
// 推荐：运行时注入。与 init 前后调用皆可（pending 缓冲）
TextAI.identify({ assertion: 'xxx.yyy' });
```

- **不用静态 `data-identity`**：签名串会随静态 HTML 进入 CDN / 页面缓存 / 抓取器；运行时注入避免留痕，且天然支持 SPA 登录后动态识别。
- `openSession` 在 body 中新增可选 `identity` 字段（与现有 `token` 并列）：

```js
{ siteKey, token, name, identity: <assertion>, meta: { url, referrer, ua } }
```

- **与 A 统一入口**：`identify()` 同时接受 `{ name }`（claimed）与 `{ assertion }`（verified），携带 `assertion` 时优先。

### 14.7 服务端改动清单

| # | 位置 | 改动 |
| --- | --- | --- |
| 1 | [sessionRequest](../internal/api/api.go#L605-L610) | 新增 `Identity string` 字段 |
| 2 | [handleVisitorSession](../internal/api/api.go#L612-L635) | 解析并验签 assertion；成功则以 `ext:<siteKey>:<sub>` 覆盖 `visitorID`，把 verified 字段透传给 service |
| 3 | 新增身份校验器（如 `internal/identity`） | HMAC-SHA256 / JWT HS256 校验 + TTL + 常量时间比较 |
| 4 | [service.OpenVisitorSession](../internal/service/service.go#L122-L153) | 增加 verified 入参，写入 `visitor.name` 与 `meta{externalId,email,avatar,verified}` |
| 5 | 站点配置读写（[widgetConfigForSite](../internal/api/api.go#L498) 一带） | 接入密钥的生成 / 重置 / 脱敏读取；密钥不进入 widget 下发配置 |
| 6 | 线索创建（[internal/api/lead.go](../internal/api/lead.go)） | verified 身份可优先填充 email/phone，标记来源为 verified |
| 7 | 路由（[api.go#L76](../internal/api/api.go#L76)） | 给 `/api/v1/visitor/session` 增加限流（当前无，见 §14.8） |

### 14.8 验签实现要求（安全关键）

> ⚠️ B 的安全性**完全依赖实现质量**；任一条做错就退化为「比 A 更危险的假安全」。

- **算法固定**：只接受 HS256 / HMAC-SHA256，**拒绝 `alg=none` 与算法混淆攻击**。
- **必校验 TTL**：校验 `exp`（建议 ≤ 5 分钟），允许小量时钟偏移。
- **常量时间比较**：用 `crypto/subtle.ConstantTimeCompare`，禁止 `==`。
- **静默降级**：验签失败 / 过期 / 缺密钥 → 一律按匿名访客处理，**不报错、不阻塞**，保持「刷一下还能聊」。
- **防重放**：短 TTL；如第三方能维护状态，可选一次性 `jti`。
- **限流**：`/api/v1/visitor/session` 当前**无限流**，启用 B 前应补一个 limiter（复用 [ratelimit](../internal/ratelimit/ratelimit.go)），避免签名爆破。
- **不信任明文**：assertion 之外的一切身份字段视为 claimed，不得用于身份判定。

### 14.9 控制台 UI

站点设置页新增「第三方身份接入」分组：

- 接入密钥：`显示（掩码）/ 复制 / 重置`。
- 使用说明 + 各语言签发示例（curl / Node / PHP / Java）。
- 会话列表 / 访客档案：对 verified 访客加「已验证」标记，未签名显示「未验证」，避免坐席被误导。

### 14.10 第三方接入指南

第三方**需要自己的后端**（持有站点密钥）完成签发：

```js
// 第三方后端（Node 示例）：为当前登录用户签发断言
const crypto = require('crypto');

function signIdentity(user, secret, ttl = 300) {
  const now = Math.floor(Date.now() / 1000);
  const payload = { sub: user.id, name: user.displayName, email: user.email, iat: now, exp: now + ttl };
  const body = Buffer.from(JSON.stringify(payload)).toString('base64url');
  const sig = crypto.createHmac('sha256', secret).update(body).digest('base64url');
  return body + '.' + sig;   // 交给前端注入
}
```

```html
<!-- 第三方前端：登录态就绪后注入 -->
<script src="https://YOUR_HOST/widget.js" data-site="SITEKEY" data-auto="false" async></script>
<script>
window.addEventListener('textai:ready', async function () {
  const res = await fetch('/api/chat-identity');       // 你自己的后端，返回上面签好的断言
  const { assertion } = await res.json();
  window.TextAI.identify({ assertion });
  window.TextAI.init();
});
</script>
```

### 14.11 数据模型影响

- `visitors.meta`（`map[string]string`，[model.go#L125](../internal/model/model.go#L125)）扩展：`externalId / email / avatar / verified`。**无需改表**即可落地。
- 若需按外部 ID 反查 / 去重（如「同一 email 合并线索」），后续在 `visitors` 增列 `external_id`（加索引），属 P2，非阻塞。

### 14.12 兼容性

- 默认**不启用**：未配置接入密钥的站点，`identity` 被忽略，行为与今天逐字一致（符合「后台开关默认关闭」约束）。
- 新字段可选，旧 widget 不发 → 服务端走匿名分支；存量匿名访客不受影响。

### 14.13 与方案 A 的关系（演进路径）

- **A 是 B 的降级形态**：B 落地后，A 自动成为「无密钥 / 未配置站点」的回落路径。
- 二者**共用同一个 `identify()` 入口**：内部按「有无 assertion / 有无密钥」分流 —— 有则验签走 verified，无则明文走 claimed。
- **进阶顺序建议**：先上 A（低风险、快），需要防伪造/稳定身份时再叠加 B，无需重构前端接入方式。

### 14.14 分期（方案 B）

| 阶段 | 内容 |
| --- | --- |
| **P0** | 站点接入密钥（生成/重置/脱敏）+ assertion 验签 + `ext:` 稳定映射 + session 路由限流 |
| **P1** | 控制台「第三方身份接入」分组 + 多语言示例 + verified 坐席标记 |
| **P2** | `external_id` 列 + 线索去重/合并 + 可选 `jti` 一次性防重放 |
