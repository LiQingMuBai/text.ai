# TextAI 重设计 · 设计 spec（三方向共用输入）

三份初稿说同样的话、装同样的内容，**只有设计不同**。任何一版擅自改文案/数字，横向对比就失效。

## 1 · 项目是什么
TextAI = 一个可嵌入的实时文本客服平台（Go 单二进制 + WebSocket + 访客 widget）。本身是数据密集型产品：每一句对话都在产生可度量的信号。

## 2 · 受众与场景
- **客服后台（主）**：专业分析人员 / 值班主管。整天盯数据的人。他们要的是**读得快的指标、可比的时间序列、能下钻的行**，不是装饰。屏幕 1440×900 常驻，也可能 1280 笔记本。
- **官网（次）**：技术型买家 / 开发者，评估这个 stack 值不值得嵌。他们想立刻看到"这东西长什么样、能度量什么"。

## 3 · 核心信息（一句话）
**每一句对话，都变成可度量的运营指标。** 首响、解决时长、自助解决率、满意度、坐席负载 —— 在同一个实时界面里。

## 4 · 情感基调
冷、准、仪器级、可信。不要温暖、不要俏皮、不要渐变发光。像一块校准过的测量设备。

## 5 · 输出格式与尺寸（三版必须统一）
每个方向产出两个文件，文件名固定：
- `design-demos/dir-N/console.html` —— 客服后台（分析师工作台）。桌面 1440×900 满视口应用外壳；响应式到 375 可用。
- `design-demos/dir-N/site.html` —— 官网落地页。1440 宽，纵向滚动。

**两页都是单文件 HTML**：CSS 与 JS 内联，图片/logo 内联（SVG data-uri 或 inline SVG）。可直接 `file://` 打开。

## 6 · 硬约束
- **红色禁用**。危险/警示 = 琥珀 `#f5a524`；删除 = 洋红 `#d946ef`。金色只能在深底或做填充/圆点/发丝线，浅底上禁止当文字色。
- 正文 ≥14px、标签 ≥12px；正文对比度 ≥4.5:1；所有数字 `tabular-nums`。
- 交互要真能点：主导航切换视图、时间范围 tab、主题切换、行 hover/选中态。控制台零报错。
- 不编造外部数据/评价/logo 墙。产品自身的演示数字可以出现，但**必须标注为演示数据**（如 "sample data"）。

## 7 · console.html 内容（逐项，不得增删主体）
**外壳**：左侧固定导航栏；顶部命令栏；主区；底部状态条。
- 导航项（7）：Overview · Inbox · Conversations · Agents · Knowledge · Reports · Settings。品牌 mark 顶部，账户头像底部。
- 顶部命令栏：视图标题「Overview」；站点范围「et42x.xyz · all sites」；时间范围分段控件 `24h / 7d / 30d / 90d`（7d 选中）；「vs previous period」对比开关；LIVE 指示（`128 connected`）；搜索框（placeholder `Search conversations, agents, tickets…`）；当前坐席 `masion · 管理员`；主题切换；`⌘K` 提示。
- KPI 条（6 个，每个含：标签、大数字、单位、环比增量、迷你 sparkline）：
  1. Active conversations · 128 · live · +12 vs prev
  2. Median first response · 42s · −11%
  3. Median resolution · 6m 12s · −8%
  4. Containment · 63.4% · +4.1pp
  5. CSAT · 4.72/5 · n=1,204
  6. Queue depth · 3 · longest wait 1m 40s
- 主图「Conversation volume · last 7 days, hourly」：两条序列 —— Total（实/粗）与 Handled by agent（浅/细）。X 轴 00:00→23:00，Y 轴 0→180。
- 「First response distribution」：P50 42s · P90 1m58s · P99 4m33s，配直方图（分桶 0–15s / 15–30s / 30–60s / 1–2m / 2–5m / >5m）。
- 「Containment funnel」：Sessions 4,820 → Self-served by FAQ 3,056 → Escalated 1,764 → Resolved by agent 1,701。
- 「Agent load」横向条：林悦 18/24 open（82%）· Marco R. 12/24（71%）· 佐藤健 9/20（64%）· Dana P. 6/20（48%）· Alex Wu（offline）。
- 「Agent performance」表格：Agent | Status | Open | Resolved | 1st response | CSAT | Occupancy。5 行用上面的坐席 + 合理数值。
- 右侧上下文列：「Live queue」3 条等待（访客匿名 id、等待时长、话题）；「SLA watch」0 breaching / 2 at risk；「Sites」et42x.xyz 78% · chat.et42x.xyz 22%。
- 底部状态条：`hub ok · sqlite ok · ws 128 · uptime 41d 6h · build 20261213`。

**第二个视图 Inbox（点击导航可切换，真实可交互）**：
- 会话列表行：访客名/匿名 id、最后一句预览、SLA 倒计时、未读角标、渠道标签、在线圆点。
- 对话区：访客与坐席气泡、系统事件（`Assigned to 林悦`、`FAQ answered: pricing`）、日期分隔。
- 访客档案（右）：`v_9f3c…`、首次访问、sessions 4、pages 12、referrer、device、locale zh-CN、prior conversations 2、CSAT given 5。

## 8 · site.html 内容
- 顶部导航：mark + Products / Platform / Pricing / Docs + 语言切换「中文」+ `Log in` + `Get started`。
- Hero：H1 **Every conversation, measured.**；副标 "TextAI turns live chat into the operating metrics your team runs on — first response, resolution, containment, CSAT — on one live surface."；按钮 [Get started] [Open the console]；meta：single Go binary · white-label · 7 languages, light & dark。
- 实时指标条：4–6 个 KPI（**标注 "sample data"**）。
- 区块「The console your analysts live in」：用 HTML 画出的后台界面缩略（不是灰块占位）。
- 区块「What you can measure」：三张机制图 —— first-response distribution、containment funnel、agent load，每张配 1–2 句解释。
- 区块「Live in one line」：嵌入代码卡片（`<script src="…/widget.js" data-site="demo-site" async>`）。
- 区块「Runs as one binary」：终端片段。
- Pricing：Monthly 30 / Half-year 160 / Yearly 300 **USDT**（每席位）。
- 收尾 CTA + footer（Products / Platform / Pricing / Docs / Status / Log in）。

## 9 · 图片需求
本次以**数据图像 + 程序化材质**为主角（SVG 图表、栅格、几何），不需要摄影图。品牌 mark 用 inline SVG。禁止 emoji 当图标、禁止灰色占位块顶替图表。

## 10 · 素材档位
T0+T1。无生图依赖：全部用 CSS/SVG 画。
