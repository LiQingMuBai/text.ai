# spec · TextAI 客服后台 · Knowledge 知识库页

## 是什么

客服后台（分析师工作台）里的一级视图 **Knowledge**：管理支撑「自助解决（containment）」的
帮助条目，并让每条内容的效果可度量。对应产品导航 `Overview · Inbox · Conversations ·
Agents · Knowledge · Reports · Settings` 中的 Knowledge。

## 受众与场景

- 值班主管 / 知识库维护者。关心：**哪些条目在替坐席省活、哪些陈旧了、哪些分类还缺内容**。
- 桌面 1440×900 常驻；响应式下探到 375。
- 气质：冷、准、台账式。与全站 Dir 2「数据年报」一致 —— 数字是主角，装饰为零。

## 情感基调

和整机一致：像一块校准过的测量设备。不营销、不俏皮、无渐变发光。

## 页面结构

外壳沿用现有后台：左侧 68px 图标 Rail（Knowledge 高亮）+ 顶部命令栏（标题 + 指标带 + 动作）。

主体（Rail 右侧滚动区）：

- **左目录栏（236px，黏性）**：新建条目按钮 · 搜索框 · 分类树（含计数）· 状态筛选。
- **右主区**：
  1. 报头：`Knowledge base` + 期号/站点等宽旁注 + 一句导语。
  2. 知识命中漏斗：`Sessions 4,820 → Self-served 3,056 → Escalated 1,764 → Resolved by agent 1,701`。
  3. `Self-serve by category`：7 类横向条（track + 墨色 fill + 等宽值 + 占比）。
  4. `Articles`：明细表 —— Title | Category | Status | Hits 7d | Self-served | Escalated | CSAT | Updated。

## 交互（真实可点，无后端）

- 主题切换（light/dark）。
- 分类树点选 → 过滤明细表。
- 状态 Tab（All / Published / Draft / Stale）→ 过滤。
- 搜索框 → 按标题/分类实时过滤。
- 表头排序（Hits / CSAT）为静态视觉；不做真实排序（原型范围）。

## 硬约束（品牌规范）

- 墨黑 `#0b0b0c` + 金 `#d4af37` 仅作 mark；金色只做填充/圆点/发丝线，浅底不作文字色。
- **红色禁用**：正常 success teal、陈旧/待更新 warning 琥珀、草稿 muted。
- 数字/ID/时间等宽 + `tabular-nums`。
- 图标原创 SVG（1.5px 线、20–24px 网格），无第三方 logo。
- 正文 ≥14px、标签 ≥12px、正文对比度 ≥4.5:1。
- 文案精确平实、句子大小写、单位常驻（`3,056`、`63.4%`、`7d`）。
- 演示数据统一标注 `sample data`。

## 输出格式

- 单文件 HTML（CSS/JS 内联，mark inline SVG），`file://` 可直接打开。
- 桌面主战场 1440×900，响应式下探 375。

## 样例数据（演示，标注 sample data）

顶部指标带（6）：Articles 218 · Published 186 · Draft 32 · Hits 7d 3,056 · Self-serve 63.4% · Stale 90d+ 14

分类（自助命中，近 7 天，合计 3,056）：
Getting started 24 条 · Billing & invoices 31 · Shipping & returns 42 · Account & security 18 ·
Integrations 27 · Troubleshooting 45 · Reporting 12 · Uncategorized 19（合计 218 条）

命中漏斗：Sessions 4,820 → Self-served 3,056 → Escalated 1,764 → Resolved by agent 1,701
（与 `../spec.md` 的 containment 数据一致）

## 图片需求

无外链图片、无摄影图；主角素材为**程序化绘制**（SVG/CSS 横条、漏斗、规则线表）。不编造 logo 墙。
