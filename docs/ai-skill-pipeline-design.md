# TextAI AI 助手 · 积木式 Skill/Plugin 编排 —— 设计方案

> 目标读者：产品负责人 / 架构评审。
> 状态：**设计稿（待评审）**，尚未进入开发。
> 前提假设：平台已具备 DeepSeek 大模型接入能力（由平台统一持有 API Key，提供给各租户使用）。

---

## 0. 一句话概括

在现有「访客 → 持久化 → 广播 → 人工回复」的消息链路上，插入一个**按租户可配置的 AI 编排引擎**：
每个「技能 / 插件 / 连接器」都是一块**积木（Block）**，租户像搭乐高一样把它们串成一条**回复流水线（Pipeline）**，
由 DeepSeek 驱动对外自动生成并发送回复，人可随时接管。

---

## 1. 现状与约束（基于当前代码的真实情况）

| 事实 | 依据 |
| --- | --- |
| 单体 Go 二进制，前端 `go:embed` 打包，改前端必须重新编译 | `main.go`、`internal/server/pages.go` |
| 多租户 = 每个公司一套独立 `Service + SQLite + hub + router + JWT`，靠子域隔离 | [internal/tenant/tenant.go](file:///Users/masion/TextAI/internal/tenant/tenant.go#L550-L590) |
| 消息流：访客发消息 → 落库 → `BroadcastConversation` 推给客服台 | [internal/service/service.go](file:///Users/masion/TextAI/internal/service/service.go#L221-L257) |
| 已有非 Web 渠道进出雏形（入站 `InboundChannelMessage`、出站 `notifyChannel` webhook） | [internal/service/channels.go](file:///Users/masion/TextAI/internal/service/channels.go#L49-L168) |
| Marketplace 目前**只是静态预览**，安装按钮只弹“即将开放” | [admin.js](file:///Users/masion/TextAI/web/admin/admin.js#L1331-L1335) |
| 代码中**不存在**任何 LLM / AI 配置实现（`ai-config` 在 SaaS 重构后已不在） | `internal/api/api.go` 路由表无 AI 路由 |
| 消息发送者目前只有 `visitor / agent / system` 三种 | [internal/model/model.go](file:///Users/masion/TextAI/internal/model/model.go#L34-L39) |
| 依赖极其克制（仅 websocket / jwt / sqlite / pgx / crypto） | [go.mod](file:///Users/masion/TextAI/go.mod) |

**关键约束**：前端资源改一次就要重编译；游客消息必须继续走「持久化优先」；DeepSeek 的 Key 绝不能下发给租户前端。

---

## 2. 核心概念：把一切抽象成「积木（Block）」

一块积木 = 一个**有输入输出的最小能力单元**。按职责分五类：

| 类型 | 说明 | 是否需要模型/外部调用 | 例子 |
| --- | --- | --- | --- |
| **① 人格/提示积木** Persona | 只改写系统提示或对文本做风格化 | 否（或轻量改写） | 萝莉语气、专业客服、品牌口径、中英翻译（后处理） |
| **② 分析积木** Analyze | 一次结构化子调用，产出 JSON 写入黑板 | 是（1 次 DeepSeek） | 意图识别、情绪识别、语言检测、会话摘要、敏感词 |
| **③ 连接器积木** Connector / MCP | 暴露成模型的 function，按需调用外部系统 | 是（工具调用） | 知识库检索、订单查询、工单系统、物流、支付退款、Customer 360 |
| **④ 渠道插件** Channel Plugin | 不参与回复编排，负责消息进出 | 否 | 微信、企业微信、钉钉、飞书、WhatsApp、Telegram、Slack |
| **⑤ 护栏积木** Guardrail | 兜底与合规 | 部分 | 敏感词拦截、PII 脱敏、金额阈值、置信度不足转人工、夜间模式 |

> 这正是现有 Marketplace 的三类目（Plugins / Skills / MCP）的“可执行化”：Plugins = ④，Skills = ①②⑤，MCP = ③。

### Pipeline（流水线）与 Blackboard（黑板）

- **Pipeline**：一段有序的积木链 + 触发条件（渠道 / 时段 / 意图）。一个租户可有多条，例如「售前咨询」「售后工单」「夜间自动回复」，按规则路由。
- **Blackboard（上下文黑板）**：一次回复生成过程中所有积木共享的状态对象，积木从中读、往里写：

```
Context {
  tenant, conversation, visitor(profile/meta/history)
  chat   []Message          // 最终送给 DeepSeek 的消息数组
  vars   map[string]any     // intent / emotion / lang / summary / docs / order ...
  trace  []Step             // 每步耗时与输入输出摘要（可观测、可审计）
}
```

---

## 3. 运行时执行模型（推荐：确定性 + 工具循环 的混合）

纯工具循环（让模型自由决定一切）灵活但不可控、难计费、易跑偏；
纯固定流水线（写死阶段）可控但不够“乐高”。
**推荐混合**：把可控的部分固定成阶段，把需要自主决策的部分交给 DeepSeek 的 function calling。

```
访客消息
  │
  ▼
[0 准入闸门]   租户已启用？配额未耗尽？当前会话允许 AI 作答（未被人工接管）？
  │
  ▼
[1 上下文装配] 取访客档案 + 近 N 轮历史 + 命中 Pipeline
  │
  ▼
[2 前置分析]   ② 类分析积木：意图 / 情绪 / 语言（可并行），结果写入黑板
  │
  ▼
[3 主生成+工具循环]  ① 合成系统提示  →  DeepSeek Chat(tools = ③连接器 + ②分析型工具)
  │                  loop ≤ N 次：模型 → 调用工具 → 平台执行 → 结果回喂 → … → 最终文本
  ▼
[4 后置处理]   ① 类改写积木：翻译 / 语气润色 / 品牌化  ⑤ 护栏：脱敏 / 拦截
  │
  ▼
[5 输出护栏]   置信度不足 / 命中规则 → 转人工（保持排队并提醒客服）
  │
  ▼
[6 交付 + 计量] 落库(assistant) → 广播给访客与客服台 → 记 tokens
```

工具循环（第 3 步）伪代码：

```go
req := ChatRequest{System: personaSystemPrompt, Messages: history, Tools: collectTools(pipeline)}
for i := 0; i < maxIters; i++ {
    resp := provider.Chat(ctx, req)
    if len(resp.ToolCalls) == 0 {
        return resp.Content // 终稿
    }
    for _, tc := range resp.ToolCalls {
        out := executor.Run(ctx, tc)   // 连接器/分析积木执行
        req.Messages = append(req.Messages, toolResult(tc.ID, out))
    }
}
return fallback // 超过轮次上限 → 兜底话术 / 转人工
```

---

## 4. DeepSeek 接入方式（平台统一 Key + 计量）

- **协议**：DeepSeek 提供 OpenAI 兼容的 `/chat/completions`，支持 `tools`（function calling）。
  - 主生成用 `deepseek-chat`；分析类子调用也用 `deepseek-chat`（低 temperature）。
  - `deepseek-reasoner`（推理模型）延迟高、对工具循环不友好，**首版不用于工具循环**。
- **实现**：`net/http + encoding/json` 自写薄客户端，**不引入第三方 SDK**，延续项目“依赖极简”风格。
- **Key 归属（推荐）**：平台统一持有

```
TEXTAI_LLM_PROVIDER = deepseek
TEXTAI_LLM_BASE_URL = https://api.deepseek.com
TEXTAI_LLM_API_KEY  = sk-****          # 只存在于服务端环境变量，绝不下发
TEXTAI_LLM_MODEL    = deepseek-chat
```

- 租户侧只配置「用哪个模型 / 温度 / 提示词 / 哪条流水线 / 每日额度」，**看不见也改不了 Key**。
- 因此「平台出 Key 给客户用」必然要求**计量 + 配额层**（见第 9 节）。

---

## 5. 数据模型（每租户库新增表）

配置落在结构化的新表（比通用 `settings` key/value 更适合可视化编排）。

```sql
-- AI 总开关与模型参数（单行）
ai_settings(id, enabled, model, temperature, top_p, max_tokens,
            system_prompt, reply_mode,          -- auto | draft
            handoff_policy,                     -- JSON：转人工规则
            daily_token_quota, updated_at)

-- 流水线（一租户多条）
ai_pipelines(id, name, description, priority, schedule, channel,
             is_default, enabled, created_at)

-- 流水线里的积木（有序）
ai_blocks(id, pipeline_id, kind, block_key, sort, config, enabled)
             -- kind: persona | analyze | connector | guardrail

-- 已安装/可用的技能目录（Marketplace 与编排共用）
ai_skills(block_key, kind, name, name_zh, description, vendor,
          params_schema, output_schema, system_template,
          source, installed)                  -- source: builtin | mcp | custom

-- MCP / 连接器的外部端点
ai_mcp_servers(id, name, transport, endpoint, auth, enabled)  -- auth 加密存储

-- 用量（日聚合，用于配额与计费）
ai_usage(day, tokens_in, tokens_out, calls, cost_micro,
         PRIMARY KEY(day))

-- 运行轨迹（可选，按 TTL 清理，用于可观测与审计）
ai_runs(id, conv_id, pipeline_id, input, steps, output,
        tokens, latency_ms, status, created_at)
```

> 复用现有 `internal/secret` 做凭证加密（`ai_mcp_servers.auth`、BYO Key 场景）。

---

## 6. 后端改动点

### 新包

```
internal/ai/
  provider.go      # DeepSeek 客户端（Chat / ChatWithTools）
  orchestrator.go  # 主编排：准入 → 装配 → 前置 → 生成循环 → 后置 → 交付
  blocks.go        # 积木注册表 + 内置积木实现
  tools.go         # function-calling 执行器
  mcp.go           # MCP / HTTP 连接器客户端（出站白名单 + 超时）
  guard.go         # 护栏规则
  meter.go         # tokens 计量与配额
```

### 与现有代码的挂载

- 新增发送者类型：`model.SenderAssistant = "assistant"`，并加一个系统内置机器人身份用于显示。
- `service` 新增桥接方法：

```go
func (s *Service) SendAssistantMessage(ctx, convID, content, contentType string) (model.Message, error)
```

  内部复用现有持久化 + `BroadcastConversation`，与人工客服消息同一条路径。

- **触发点**：在 [service.go `SendVisitorMessage`](file:///Users/masion/TextAI/internal/service/service.go#L221-L257) 落库并广播之后，
  若该会话处于 AI 模式，则**异步**触发编排器（goroutine + 超时 + **单会话串行锁**，避免多轮并发乱序）。
- 租户装配：在 [tenant.build()](file:///Users/masion/TextAI/internal/tenant/tenant.go#L550-L590) 里为每个租户构造一份 AI 编排器
  （与 `hub/router` 同构，每租户一份；DeepSeek HTTP 客户端可跨租户共享一个带连接池的实例）。
- 路由（`internal/api/api.go` 追加，均 `requireAdmin`）：

```
GET  /api/v1/admin/ai/config          读写 AI 总配置
POST /api/v1/admin/ai/config
GET  /api/v1/admin/ai/skills          技能/积木目录（Marketplace 数据源）
POST /api/v1/admin/ai/skills/{key}/install|uninstall
GET/POST /api/v1/admin/ai/pipelines   流水线 + 积木 CRUD、排序
POST /api/v1/admin/ai/test            试聊/沙箱（不落库、不计费或标记为测试）
GET  /api/v1/admin/ai/usage           用量与配额
```

---

## 7. 后台前端改动点（原生 JS，延续现有风格）

1. **Marketplace 可安装化**：把 [MARKET_ITEMS](file:///Users/masion/TextAI/web/admin/admin.js#L1163-L1230) 卡片接上 `/admin/ai/skills`；
   「安装」= 写 `ai_skills.installed=true`，下架反之；图标表 `MARKET_ICONS` 复用。
2. **新增「AI 助手」页**：总开关、模型与温度、系统提示词、回复模式（自动 / 草拟）、转人工规则、**试聊沙箱**、用量环形图。
3. **新增「编排」页（乐高画布）**：左=积木库（按类型分组、可搜索、拖入），中=有序链（拖拽排序），右=选中积木参数面板。
   - 技术上用 HTML5 Drag & Drop + 有序列表即可，**不引入前端框架**，与 `admin.js` 现状一致。
   - 语言：全部文案走现有 `I18N` / `t()`，新增 key 覆盖 7 种语言。

---

## 8. 访客端与多渠道交付

- 访客侧：新增 `senderType='assistant'`，widget 增加 AI 标识/头像（可复用 agent 样式 + 小标记），
  i18n 增加 `aiAssistant`、`aiHandoff` 等词条。当前 widget 用 `data-who="agent|visitor"` 渲染，需扩展。
- 客服台：AI 消息与人工消息视觉区分；提供醒目「接管」按钮，接管后该会话 AI 立即停答。
- 非 Web 渠道：出站沿用已有 `notifyChannel` 的 webhook 机制即可，无需重写。

---

## 9. 计量与配额（因“平台出 Key”而生，必做）

- 每次 DeepSeek 调用累计 `tokens_in/out`，按 **租户 × 日** 聚合到 `ai_usage`。
- 软阈值（如 80%）告警；硬阈值触发降级：切模板回复 / 转人工 / 暂停 AI。
- 可演进为套餐制（含 N 万 tokens）或 BYO Key（租户自带、免计量）。

---

## 10. 安全、合规与风控

| 风险 | 对策 |
| --- | --- |
| 提示注入（访客诱导模型越权） | 访客内容恒为 `user` 角色；系统提示与工具输出隔离；工具结果当**不可信数据**回喂；敏感动作走确定性规则 |
| Key 泄露 | Key 仅存服务端环境变量；租户配置不含 Key |
| 连接器越权 / SSRF | MCP 出站域名白名单 + 超时 + 每租户凭证加密存储 |
| 数据出境合规 | 可开关「是否将消息送模型」；PII 脱敏；审计留存 |
| 越权访问他租户数据 | AI 只在**本租户 `Service` 上下文**内执行工具，天然隔离 |
| 幻觉 / 错误承诺 | 输出护栏 + 置信度阈值 + 金额/退款等硬规则 + 一键转人工 |

---

## 11. 分期实施计划

| 阶段 | 内容 | 产出（可验收） |
| --- | --- | --- |
| **Phase 0（MVP 闭环）** | DeepSeek 客户端 + 单一人格自动回复 + `assistant` 发送者 + 后台开关 + 试聊 + 计量 | 访客能被 AI 自动应答，后台可开关与限额 |
| **Phase 1（乐高编排）** | 编排器 + 内置积木（翻译/粤语/英语/萝莉/意图/摘要/情绪）+ 编排页 + 沙箱 | 租户可自建流水线并预览效果 |
| **Phase 2（连接器）** | function calling 工具循环 + 知识库 MCP 起步 + 转人工策略 + 用量面板 | 能查知识库/订单并自动作答，必要时转人工 |
| **Phase 3（规模化）** | 多渠道插件、BYO Key、Marketplace 安装闭环、风控与分析 | 完整“积木市场 + 计费”商业化 |

---

## 12. 关键决策点

> 评审结论（已定，2026-12-14）：以下 A/B/C 三项已拍板，D 保持“暂不开发、先评审”。

### A. 执行范式 —— ✅ 已定：混合式
固定阶段（准入 → 装配 → 前置分析 → 主生成 → 后处理 → 交付）+ 主生成阶段用 DeepSeek function calling 按需调用连接器。

### B. 回复模式 —— ✅ 已定：按意图/置信度混合
低风险问题 AI 自动答；高风险（退款/投诉/低置信度）转草拟或转人工。

### C. Key 归属 —— ✅ 已定：平台统一 Key + 计量配额
平台持有 DeepSeek Key，按「租户 × 日」token 计量与限额，超限降级。契合“把我的 DeepSeek 提供给客户”。

### D. MVP 范围 —— ⏸ 暂不开发
保持设计稿状态，仅评审；待评估后再决定是否进入 Phase 0。

### 附加约束（由已定选项推导，评审时需一并确认）
- 计量与配额层为**必做项**（因平台出 Key），Phase 0 即需落地最小版。
- 转人工策略需要**确定性规则 + 置信度阈值**双通道，不能只靠模型自评。
- 数据送模型需提供**租户级开关**，以满足合规地区要求。

---

## 13. 风险与取舍

- **成本不可控** → 必须有配额与降级，否则一次刷爆平台账单。
- **海外/中文模型能力** → 粤语、萝莉等语气类积木效果依赖提示词质量，需要内置模板 + 可调。
- **合规地区** → 数据送模型需可关闭；建议按租户开关。
- **首版体验** → 推荐先做“可控”的草拟/低风险自动答，用数据再放开全自动。
