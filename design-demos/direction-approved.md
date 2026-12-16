# 方向已定 · Dir 2 数据年报 Data Annual Report

## 展示过的版本

三方向完整初稿（各含 `console.html` + `site.html` + 截图）已一并摆出：

| 方向 | console 截图 | site 截图 | 温度 |
|---|---|---|---|
| Dir 1 · 仪器面板 Instrument Panel | `dir-1/shot-console.png` `dir-1/shot-inbox.png` | `dir-1/shot-site.png` | 大胆 |
| Dir 2 · 数据年报 Data Annual Report | `dir-2/shot-console.png` | `dir-2/shot-site.png` | 安静 |
| Dir 3 · 精密控制台 Precision Cockpit | `dir-3/shot-console.png` | `dir-3/shot-site.png` | 中性 |

备选（未做成完整版）：A4 企业数据表（IBM Carbon）、A5 Swiss Monochrome（Vercel 谱系）、A6 民国书衣。

## 用户选择

**原话**：「数据年报 Data Annual Report」

选定 **Dir 2 · 数据年报 Data Annual Report**（最佳设计师线 · Nicholas Felton / Feltron 年报传统）。

## 该方向的落地规格

- **视觉语言**：纸白 `#fbfbfa` 底 + 墨黑 `#0d0d0e` 字 + 唯一信号蓝 `#1f6feb`（链接/选中/正向强调）。
- **借的机制**：数字三段式层级（巨号数字 + 单位贴基线小字 + 规则线）；报头先给一行巨号指标，下面才是分栏图表与脚注。
- **自己长的部分**：不拿 Feltron 的赤橙/地铁色；排版本身是主角。
- **品牌资产**：墨黑圆角方 mark + 两条金规则（沿用 `brand-spec.md`）；金色只做填充/圆点/发丝线，浅底不当文字色；红色禁用。
- **数字**：等宽 + `font-variant-numeric: tabular-nums`。
- **form 来自内容的哪里**：客服运营每天每班次本来就要出的那份数报。

## 落地目标文件（真实项目）

- `web/index.html` + `web/assets/site.css`（官网）
- `web/admin/index.html` + `web/admin/admin.css`（分析师工作台）
- `web/assets/theme.css`（共享 tokens）
- 因 `go:embed` 把 `web/` 编进二进制，改完需重新 `go build`。

## 来源

- spec：`spec.md`
- 方向卡：`directions.md`
- 打磨日志：`polish-log.md`
- 品牌规范：`brand-spec.md`

## 第二版 · 版面重排（官网「内容太多」）

**用户原话**：「把订阅计划放在中间位置，页面重新调整，内容太多在官网」。

三张重排初稿见 `site-restructure/dir-1.html` / `dir-2.html` / `dir-3.html`。用户选定：

**原话**：「Dir 2 · 折叠不删」

- **做法**：官网内容一页不丢，但把后三节（What you build / Release / Your data）折进 `<details>`；
  定价从页面底部提到中间位置，紧随 Embed 之后。
- **新顺序**：hero（侧栏 06 项）→ liveband → 01 Product(console) → 02 Embed → 03 Pricing →
  折叠尾 04 What you build（默认展开）/ 05 Release / 06 Your data → CTA → footer。
- **登录折起节的锚点**：跳转前 `el.open = true`，避免 hash 落在关闭的 summary 上。
- **落地文件**：`web/index.html`、`web/assets/site.css`、`web/assets/site.js`（`?v=20261214f`）。

## 第三版 · 语言内优化（公司后台）

**用户原话**：「Use Skill: huashu-design 对于公司后台进行页面进行优化」

在 AskUserQuestion 中选定打法与范围：

**原话**：「Dir 2 语言内优化（推荐）」／「Live overview 补齐」

- **豁免三方向门**：同一项目内、Dir 2 方向已批准后的迭代，不重跑三方向门；沿用既有视觉语言
  （纸白 `#fbfbfa` + 墨黑 `#0d0d0e` + 唯一信号蓝 `#1f6feb`；金色只做发丝/圆点；数字等宽 `tabular-nums`）。
- **落地靶子**：`design-demos/dir-2/console.html`（已批准稿）的报头、巨号指标带、编号分栏与图表语法。
- **范围**：仅 `web/admin/` 公司后台的 Live overview（`#dashboard`）。用**真实接口数据**补齐：
  - 报头（公司 · 数据窗口 · 更新时间）
  - 实时指标带（`/api/v1/agent/stats`）
  - 窗口汇总带（`/api/v1/agent/reports`，默认近 30 天）
  - 每日会话量折线图（`report.daily`）
  - 客服产出表（`report.perAgent`）
  - 保留实时 Agents / Queue 列表
- **诚实原则**：没有分布 / 漏斗 / SLA / 站点明细数据，就不虚构这些面板（已批准稿中的
  Fig.02 首响直方图、Fig.03 漏斗、SLA watch、Sites share 均不落地）。
- **落地文件**：`web/admin/index.html`、`web/admin/admin.css`、`web/admin/admin.js`。

## 第四版 · 语言内重构（平台控制台）

**用户原话**：「Use Skill: huashu-design 对于平台控制台进行UI设计的重构」

在 AskUserQuestion 中选定打法与范围：

**原话**：「Dir 2 语言内重构（推荐）」／「信息架构与导航, 租户总表, 指标与图表」

- **豁免三方向门**：同一项目内、Dir 2 方向已批准后的迭代，不重跑三方向门；沿用既有视觉语言
  （纸白 `#fbfbfa` + 墨黑 `#0d0d0e` + 唯一信号蓝 `#1f6feb`；金色只做发丝/圆点；数字等宽 `tabular-nums`）。
- **落地靶子**：`design-demos/dir-2/console.html`（已批准稿）的报头、巨号度量带、编号分节（`snum` + 标题 + 右侧 tag）、
  发丝线分隔与斑马纹表格语法。
- **范围**：仅 `web/platform.html` 平台控制台，三处——
  - **信息架构与导航**：左栏 `Fleet view`/`Status filter` 分组加等宽编号与状态点；顶栏瘦身为命令栏；新增报头（大标题 + 右对齐数据源行，2px 墨底线）。
  - **指标与图表**：6 格 KPI 由「方框卡片」改为 Dir 2 巨号度量带（巨号数字 + 基线小字 + 墨线 + 脚注）；到期分布改发丝基线直方；坐席排名改 `load` 式长条。
  - **租户总表**：去掉卡片边框，改发丝分节；表头等宽大写；偶数行斑马纹；数字列等宽右对齐；状态用圆点 pill。
- **不动**：登录页、开通/续期/改密/移除等弹层（本轮范围未选「弹层与响应式」）。
- **诚实原则**：只重排既有信息，不新增/虚构指标。
- **落地文件**：`web/platform.html`（`go:embed` 编入二进制，改完需 `go build` 重新部署）。

