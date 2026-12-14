/* TextAI marketing site localisation. Dependency-free.
   Elements opt in exactly like the console does:
     data-i18n="key"            -> textContent
     data-i18n-html="key"       -> innerHTML (for copy that wraps <code>)
     data-i18n-attr="title:key" -> attribute value
   A button carrying data-lang-switch flips between the available locales. */
(function () {
  'use strict';

  var I18N = {
    en: {
      'meta.title': 'TextAI — Supercharge your business with realtime text.',

      'nav.build': 'Build',
      'nav.build.widget': 'Widget SDK', 'nav.build.widgetDesc': 'One script tag, zero build step',
      'nav.build.platform': 'Platform', 'nav.build.platformDesc': 'Routing, queueing, transfers',
      'nav.build.changelog': 'Changelog', 'nav.build.changelogDesc': 'What shipped this release',
      'nav.distribute': 'Distribute',
      'nav.distribute.partners': 'Partners', 'nav.distribute.partnersDesc': 'Resell and integrate TextAI',
      'nav.distribute.developer': 'Developer Program', 'nav.distribute.developerDesc': 'Early access to new APIs',
      'nav.distribute.marketplace': 'Marketplace', 'nav.distribute.marketplaceDesc': 'Plugins built on TextAI',
      'nav.products': 'Products',
      'nav.products.livechat': 'LiveChat', 'nav.products.livechatDesc': 'Realtime visitor conversations',
      'nav.products.helpdesk': 'HelpDesk', 'nav.products.helpdeskDesc': 'Agent console and history',
      'nav.products.kb': 'KnowledgeBase', 'nav.products.kbDesc': 'Canned answers and FAQs',
      'nav.products.pricing': 'Pricing', 'nav.products.pricingDesc': 'Pro plan, billed in USDT',
      'nav.company': 'Company',
      'nav.company.vision': 'Vision', 'nav.company.visionDesc': 'Text-first customer service',
      'nav.company.demo': 'Live demo', 'nav.company.demoDesc': 'Try the visitor widget',
      'nav.company.status': 'Status', 'nav.company.statusDesc': 'Service health endpoint',
      'nav.login': 'Log in', 'nav.getStarted': 'Get started',

      'rail.products': 'Products', 'rail.platform': 'Platform', 'rail.updates': 'Updates',
      'rail.pricing': 'Pricing', 'rail.embed': 'Embed', 'rail.together': 'Together',

      'hero.kicker': 'Realtime customer service',
      'hero.title': 'Supercharge your business with text intelligence.',
      'hero.titleSub': 'One script tag. A full support desk.',
      'hero.sub': 'TextAI drops a realtime chat widget into any website and connects it to a live agent console — routing, queueing, transfers and history included. No build step, no framework, no per-seat surprises.',
      'hero.ctaFree': 'Get started free', 'hero.ctaDemo': 'Try the live demo',
      'hero.meta.go': 'Go binary, single deploy',
      'hero.meta.white': 'White-label, no watermarks',
      'hero.meta.lang': '7 languages, light and dark',

      'live.title': 'Live metrics',
      'live.scope': 'et42x.xyz · 7d · sample data · 演示数据',
      'live.active.label': 'Active conversations', 'live.active.num': '128', 'live.active.unit': 'live', 'live.active.delta': '↑ +12 vs prev',
      'live.first.label': 'Median first response', 'live.first.num': '42', 'live.first.unit': 's', 'live.first.delta': '↓ −11% vs prev',
      'live.resolve.label': 'Median resolution', 'live.resolve.num': '6m 12s', 'live.resolve.delta': '↓ −8% vs prev',
      'live.cont.label': 'Containment', 'live.cont.num': '63.4', 'live.cont.unit': '%', 'live.cont.delta': '↑ +4.1pp vs prev',
      'live.csat.label': 'CSAT', 'live.csat.num': '4.72', 'live.csat.unit': '/5', 'live.csat.delta': 'n=1,204',
      'live.queue.label': 'Queue depth', 'live.queue.num': '3', 'live.queue.unit': 'waiting', 'live.queue.delta': 'longest wait 1m 40s',

      'console.title': 'The console your analysts live in',
      'console.aside': '1440×900 · dark parity',
      'console.lede': 'One surface, six live figures, one chart of record. Every row drills down; every figure is tabular so columns never jitter.',
      'console.cmd.title': 'Overview', 'console.cmd.scope': 'et42x.xyz · all sites', 'console.cmd.live': '128 connected',
      'console.rail.overview': 'Overview', 'console.rail.inbox': 'Inbox', 'console.rail.conversations': 'Conversations',
      'console.rail.agents': 'Agents', 'console.rail.knowledge': 'Knowledge', 'console.rail.reports': 'Reports', 'console.rail.settings': 'Settings',
      'console.mast.title': 'TextAI · operations board', 'console.mast.issue': 'Issue 128 · sample data',
      'console.m1.label': 'Active conversations', 'console.m1.num': '128',
      'console.m2.label': 'Median first response', 'console.m2.num': '42s',
      'console.m3.label': 'Containment', 'console.m3.num': '63.4%',
      'console.side.queue': 'LIVE QUEUE · 3', 'console.side.sla': 'SLA WATCH', 'console.side.sites': 'SITES',
      'console.sla.breaching': 'breaching', 'console.sla.risk': 'at risk',
      'console.fig': 'Fig. 00 — static preview, built in HTML to the same rules as the live console. Figures rendered tabular-nums.',

      'products.kicker': 'What we build', 'products.title': 'We build text-based products.',
      'products.sub': 'Every screen below is the same widget, wired to a different job.',
      'verb.chat.title': 'Chat',
      'verb.chat.desc': 'Visitors start a conversation in one click. Messages stream both ways over WebSocket with sent, delivered and read states.',
      'mock.chat.b1': 'Hi — do you ship to the EU?',
      'mock.chat.b2': 'Yes, 2–4 days with tracking.',
      'mock.chat.tick': 'Delivered · Read',
      'mock.chat.b3': 'Perfect, ordering now.',
      'mock.bar.livechat': 'LiveChat', 'mock.bar.kb': 'KnowledgeBase',
      'mock.bar.queue': 'Queue', 'mock.bar.context': 'Context',
      'verb.auto.title': 'Automate',
      'verb.auto.desc': 'Canned answers and FAQ chips resolve the common questions before an agent ever gets involved.',
      'mock.auto.chip1': 'Pricing', 'mock.auto.chip2': 'Refunds', 'mock.auto.chip3': 'Shipping', 'mock.auto.chip4': 'Talk to a human',
      'mock.auto.bubble': 'Plans start free, then $29 per seat — cancel anytime.',
      'verb.solve.title': 'Solve',
      'verb.solve.desc': 'When nobody is free the visitor joins a fair queue with a live position, then lands on the least-loaded agent.',
      'verb.edu.title': 'Educate',
      'verb.edu.desc': 'Answers live next to the conversation, so visitors learn without leaving the page or opening a ticket.',
      'mock.edu.b1': 'What is a reasonable portfolio allocation?',
      'mock.edu.b2': 'A common starting point is 60/30/10 across equities, bonds and cash.',
      'verb.engage.title': 'Engage',
      'verb.engage.desc': 'The whole stack is a single Go binary. Drop it on a box, point a domain at it, and you are live.',
      'mock.term.1': 'embedded web assets ready',
      'mock.term.2': 'sqlite ok · hub ok',
      'mock.term.3': 'listening on https://your-domain',

      'updates.kicker': 'Latest updates', 'updates.title': 'Shipped this release.',
      'updates.sub': 'Everything below is already running in the widget on this page.',
      'card.realtime.tag': 'Realtime', 'card.realtime.title': 'Realtime delivery',
      'card.realtime.desc': 'WebSocket push with heartbeat and automatic reconnect, so messages survive flaky networks.',
      'card.routing.tag': 'Routing', 'card.routing.title': 'Smart routing',
      'card.routing.desc': 'Least-loaded assignment with round-robin fallback, plus manual transfers between agents.',
      'card.memory.tag': 'Memory', 'card.memory.title': 'Context memory',
      'card.memory.desc': 'A refresh or a dropped tab restores the same conversation, transcript and agent.',
      'card.brand.tag': 'Brand', 'card.brand.title': 'White-label',
      'card.brand.desc': 'No third-party watermarks. Theme colour, name and locale are all your own.',

      'embed.kicker': 'Get started', 'embed.title': 'Live in one line.',
      'embed.desc': 'Paste this before <code>&lt;/body&gt;</code>. TextAI opens the session, upgrades to WebSocket and renders the widget on its own — you never touch a socket.',
      'embed.step1.title': 'Add the script',
      'embed.step1.desc': 'Point <code>data-site</code> at your site key.',
      'embed.step2.title': 'Whitelist your domain',
      'embed.step2.desc': 'Set <code>TEXTAI_ALLOWED_ORIGINS</code> to allow the origin.',
      'embed.step3.title': 'Answer in the console',
      'embed.step3.desc': 'Agents log in at <code>/admin/</code> and reply in realtime.',
      'embed.opts.style.tag': 'Display style', 'embed.opts.style.title': 'With or without a bubble',
      'embed.opts.style.desc': 'Without <code>data-style</code> the widget shows only the floating bubble; add <code>data-style="bar"</code> to show a full-width input bar alongside the round button.',
      'embed.opt.bubble.tag': 'Default', 'embed.opt.bubble.title': 'Floating bubble only',
      'embed.opt.bubble.desc': 'A bare script tag already gives you the bubble — a single round button in the corner. The smallest footprint, ideal for mobile and in-app webviews.',
      'embed.opt.bar.tag': 'Bar', 'embed.opt.bar.title': 'Input bar + button',
      'embed.opt.bar.desc': 'Add <code>data-style="bar"</code> and the round button is joined by a full-width input bar — the most visible prompt, best for desktop pages.',
      'embed.opts.lang.tag': 'Language', 'embed.opts.lang.title': 'Chinese and English',
      'embed.opts.lang.desc': 'English is the default. Set <code>data-locale</code> to switch the interface language. Supported: zh-CN, zh-TW, en, ja, ko, fr, es.',
      'embed.opt.en.tag': 'Default · en', 'embed.opt.en.title': 'English UI (default)',
      'embed.opt.en.desc': 'With no <code>data-locale</code> the widget renders in English; <code>data-locale="en"</code> makes it explicit.',
      'embed.opt.zh.tag': 'zh-CN', 'embed.opt.zh.title': 'Simplified Chinese UI',
      'embed.opt.zh.desc': 'Add <code>data-locale="zh-CN"</code> to render every label and prompt in 简体中文.',
      'embed.opt.cue': 'Preview',

      'pricing.kicker': 'Pricing', 'pricing.title': 'One plan. Everything included.',
      'pricing.aside': 'per seat · USDT',
      'pricing.sub': 'Pro is a flat per-seat subscription billed in USDT. No tiers, no setup fees, cancel anytime.',
      'pricing.monthly': 'Monthly', 'pricing.halfYearly': 'Half-year', 'pricing.yearly': 'Yearly', 'pricing.pro': 'Pro',
      'pricing.monthUnit': 'USDT / month', 'pricing.halfUnit': 'USDT / 6 months', 'pricing.yearUnit': 'USDT / year',
      'pricing.noteMonthly': 'Per seat, billed monthly',
      'pricing.noteHalfYearly': 'Per seat, save 20 USDT',
      'pricing.noteYearly': 'Per seat, save 60 USDT — two months free',
      'pricing.f1': 'Unlimited conversations', 'pricing.f2': 'Realtime WebSocket delivery',
      'pricing.f3': 'Smart routing and transfers', 'pricing.f4': 'White-label widget, no watermarks',
      'pricing.f5': 'Add 3 extra seats, free',
      'pricing.chooseMonthly': 'Choose monthly', 'pricing.chooseHalfYearly': 'Choose half-year', 'pricing.chooseYearly': 'Choose yearly',
      'pricing.contact': 'To subscribe or ask about volume pricing, message us on Telegram',

      'together.kicker': "Let's build together", 'together.title': "Text is better when it's shared.",
      'together.sub': 'Ship on top of TextAI, resell it, or plug it into the tools your team already runs.',
      'partner.1.title': 'TextAI Partners', 'partner.1.desc': 'Bring realtime support to your clients under your own brand.',
      'partner.2.title': 'Platform', 'partner.2.desc': 'REST and WebSocket APIs for sessions, routing and analytics.',
      'partner.3.title': 'Marketplace', 'partner.3.desc': 'Extensions and integrations built by the community.',
      'partner.4.title': 'Developers', 'partner.4.desc': 'Get early access to new endpoints and the SDK roadmap.',

      'cta.title': 'Ready when your visitors are.',
      'cta.sub': 'Spin up the single binary, drop in one script tag, and start answering in minutes.',
      'cta.open': 'Open the console', 'cta.demo': 'See the widget',

      'footer.products': 'Products', 'footer.platform': 'Platform', 'footer.updates': 'Updates',
      'footer.pricing': 'Pricing', 'footer.getStarted': 'Get started', 'footer.status': 'Status', 'footer.login': 'Log in',
      'footer.contact': 'Telegram @Text2AI_bot',
      'footer.copy': 'TextAI. Realtime text, built in.'
    },

    'zh-CN': {
      'meta.title': 'TextAI — 用实时文字为你的业务提速。',

      'nav.build': '构建',
      'nav.build.widget': '组件 SDK', 'nav.build.widgetDesc': '一行脚本，无需构建',
      'nav.build.platform': '平台', 'nav.build.platformDesc': '路由、排队、转接',
      'nav.build.changelog': '更新日志', 'nav.build.changelogDesc': '本次发布的内容',
      'nav.distribute': '分发',
      'nav.distribute.partners': '合作伙伴', 'nav.distribute.partnersDesc': '转售并集成 TextAI',
      'nav.distribute.developer': '开发者计划', 'nav.distribute.developerDesc': '抢先体验新接口',
      'nav.distribute.marketplace': '应用市场', 'nav.distribute.marketplaceDesc': '基于 TextAI 的插件',
      'nav.products': '产品',
      'nav.products.livechat': 'LiveChat', 'nav.products.livechatDesc': '实时访客会话',
      'nav.products.helpdesk': 'HelpDesk', 'nav.products.helpdeskDesc': '客服工作台与历史记录',
      'nav.products.kb': 'KnowledgeBase', 'nav.products.kbDesc': '预设回答与常见问题',
      'nav.products.pricing': '定价', 'nav.products.pricingDesc': '专业版，USDT 计费',
      'nav.company': '公司',
      'nav.company.vision': '愿景', 'nav.company.visionDesc': '以文字为先的客户服务',
      'nav.company.demo': '在线演示', 'nav.company.demoDesc': '体验访客组件',
      'nav.company.status': '状态', 'nav.company.statusDesc': '服务健康检查接口',
      'nav.login': '登录', 'nav.getStarted': '开始使用',

      'rail.products': '产品', 'rail.platform': '平台', 'rail.updates': '更新',
      'rail.pricing': '定价', 'rail.embed': '嵌入', 'rail.together': '合作',

      'hero.kicker': '实时客户服务',
      'hero.title': '用文字智能为你的业务提速。',
      'hero.titleSub': '一行脚本，一套完整客服系统。',
      'hero.sub': 'TextAI 可将实时聊天组件嵌入任意网站，并对接在线客服工作台——内置路由、排队、转接与历史记录。无需构建、不依赖框架、没有隐藏的按席位收费。',
      'hero.ctaFree': '免费开始', 'hero.ctaDemo': '体验在线演示',
      'hero.meta.go': 'Go 单文件二进制，一次部署',
      'hero.meta.white': '白标，无水印',
      'hero.meta.lang': '7 种语言，浅色与深色主题',

      'live.title': '实时指标',
      'live.scope': 'et42x.xyz · 近 7 天 · sample data · 演示数据',
      'live.active.label': '进行中会话', 'live.active.num': '128', 'live.active.unit': '在线', 'live.active.delta': '↑ 较上期 +12',
      'live.first.label': '首次响应中位数', 'live.first.num': '42', 'live.first.unit': '秒', 'live.first.delta': '↓ 较上期 −11%',
      'live.resolve.label': '解决时长中位数', 'live.resolve.num': '6分12秒', 'live.resolve.delta': '↓ 较上期 −8%',
      'live.cont.label': '自助解决率', 'live.cont.num': '63.4', 'live.cont.unit': '%', 'live.cont.delta': '↑ 较上期 +4.1pp',
      'live.csat.label': '满意度', 'live.csat.num': '4.72', 'live.csat.unit': '/5', 'live.csat.delta': 'n=1,204',
      'live.queue.label': '队列深度', 'live.queue.num': '3', 'live.queue.unit': '等待中', 'live.queue.delta': '最长等待 1分40秒',

      'console.title': '分析师日常工作所在的控制台',
      'console.aside': '1440×900 · 深色同构',
      'console.lede': '一个界面、六个实时数字、一张权威图表。每一行皆可下钻；每个数字都等宽对齐，列永不跳动。',
      'console.cmd.title': '总览', 'console.cmd.scope': 'et42x.xyz · 全部站点', 'console.cmd.live': '128 已连接',
      'console.rail.overview': '总览', 'console.rail.inbox': '收件箱', 'console.rail.conversations': '会话',
      'console.rail.agents': '客服', 'console.rail.knowledge': '知识库', 'console.rail.reports': '报表', 'console.rail.settings': '设置',
      'console.mast.title': 'TextAI · 运营看板', 'console.mast.issue': '第 128 期 · 演示数据',
      'console.m1.label': '进行中会话', 'console.m1.num': '128',
      'console.m2.label': '首次响应中位数', 'console.m2.num': '42s',
      'console.m3.label': '自助解决率', 'console.m3.num': '63.4%',
      'console.side.queue': '实时队列 · 3', 'console.side.sla': 'SLA 监控', 'console.side.sites': '站点',
      'console.sla.breaching': '已违约', 'console.sla.risk': '有风险',
      'console.fig': 'Fig. 00 —— 静态预览，按与在线控制台相同的规则用 HTML 构建，数字均以 tabular-nums 渲染。',

      'products.kicker': '我们打造什么', 'products.title': '我们打造以文字为核心的产品。',
      'products.sub': '下面每个界面都是同一个组件，只是连接了不同的任务。',
      'verb.chat.title': '聊天',
      'verb.chat.desc': '访客一键开启对话。消息通过 WebSocket 双向实时传输，并带有已发送、已送达、已读状态。',
      'mock.chat.b1': '你好——你们发货到欧盟吗？',
      'mock.chat.b2': '是的，2–4 天送达，含物流跟踪。',
      'mock.chat.tick': '已送达 · 已读',
      'mock.chat.b3': '太好了，这就下单。',
      'mock.bar.livechat': 'LiveChat', 'mock.bar.kb': 'KnowledgeBase',
      'mock.bar.queue': '队列', 'mock.bar.context': '上下文',
      'verb.auto.title': '自动化',
      'verb.auto.desc': '预设回答与 FAQ 快捷标签在客服介入前解决常见问题。',
      'mock.auto.chip1': '价格', 'mock.auto.chip2': '退款', 'mock.auto.chip3': '物流', 'mock.auto.chip4': '转人工',
      'mock.auto.bubble': '套餐免费起步，之后按席位 $29 —— 随时可取消。',
      'verb.solve.title': '解决',
      'verb.solve.desc': '无人空闲时，访客进入公平队列并实时显示排队位置，随后分配给负载最低的客服。',
      'verb.edu.title': '教育',
      'verb.edu.desc': '答案就在对话旁边，访客无需离开页面或提交工单即可了解。',
      'mock.edu.b1': '合理的投资组合配置是怎样的？',
      'mock.edu.b2': '常见的起点是股票、债券与现金按 60/30/10 配置。',
      'verb.engage.title': '触达',
      'verb.engage.desc': '整个技术栈就是一个 Go 二进制文件。放到服务器上、把域名指过来，即刻上线。',
      'mock.term.1': '内嵌前端资源就绪',
      'mock.term.2': 'sqlite 就绪 · hub 就绪',
      'mock.term.3': '正在监听 https://your-domain',

      'updates.kicker': '最新更新', 'updates.title': '本次发布已上线。',
      'updates.sub': '下面的一切都已运行在本页的组件中。',
      'card.realtime.tag': '实时', 'card.realtime.title': '实时送达',
      'card.realtime.desc': '基于 WebSocket 推送，带心跳与自动重连，网络抖动也不丢消息。',
      'card.routing.tag': '路由', 'card.routing.title': '智能路由',
      'card.routing.desc': '按最低负载分配，回退为轮询，并支持客服间手动转接。',
      'card.memory.tag': '记忆', 'card.memory.title': '上下文记忆',
      'card.memory.desc': '刷新或关闭标签页后，仍能恢复同一会话、聊天记录与客服。',
      'card.brand.tag': '品牌', 'card.brand.title': '白标',
      'card.brand.desc': '无第三方水印。主题色、名称与语言完全自定义。',

      'embed.kicker': '开始使用', 'embed.title': '一行代码即可上线。',
      'embed.desc': '把它粘贴到 <code>&lt;/body&gt;</code> 之前。TextAI 会自行建立会话、升级为 WebSocket 并渲染组件——你无需接触任何 socket。',
      'embed.step1.title': '添加脚本',
      'embed.step1.desc': '将 <code>data-site</code> 指向你的站点 key。',
      'embed.step2.title': '加入域名白名单',
      'embed.step2.desc': '设置 <code>TEXTAI_ALLOWED_ORIGINS</code> 以允许该来源。',
      'embed.step3.title': '在工作台回复',
      'embed.step3.desc': '客服登录 <code>/admin/</code> 即可实时回复。',
      'embed.opts.style.tag': '展示形态', 'embed.opts.style.title': '要不要悬浮气泡',
      'embed.opts.style.desc': '不加 <code>data-style</code> 时，组件默认只显示圆形悬浮气泡；加上 <code>data-style="bar"</code> 才会显示一条输入条加圆形按钮。',
      'embed.opt.bubble.tag': '默认', 'embed.opt.bubble.title': '仅圆形悬浮气泡',
      'embed.opt.bubble.desc': '什么都不写就已经是气泡：角落一个圆形按钮，占用屏幕最小，适合移动端与 App 内嵌 WebView。',
      'embed.opt.bar.tag': '输入条', 'embed.opt.bar.title': '输入条 + 圆形按钮',
      'embed.opt.bar.desc': '加上 <code>data-style="bar"</code> 后，圆形按钮旁会显示一条输入条，引导最明显，适合桌面网页。',
      'embed.opts.lang.tag': '界面语言', 'embed.opts.lang.title': '中英文引用',
      'embed.opts.lang.desc': '默认英文；用 <code>data-locale</code> 指定界面语言。支持：zh-CN、zh-TW、en、ja、ko、fr、es。',
      'embed.opt.en.tag': '默认 · en', 'embed.opt.en.title': '英文界面（默认）',
      'embed.opt.en.desc': '不写 <code>data-locale</code> 即为英文；也可显式写 <code>data-locale="en"</code>。',
      'embed.opt.zh.tag': 'zh-CN', 'embed.opt.zh.title': '简体中文界面',
      'embed.opt.zh.desc': '加上 <code>data-locale="zh-CN"</code>，所有标签与提示均以简体中文呈现。',
      'embed.opt.cue': '预览',

      'pricing.kicker': '定价', 'pricing.title': '一个套餐，全部功能。',
      'pricing.aside': '按席位 · USDT',
      'pricing.sub': '专业版为按席位计费的固定订阅，以 USDT 结算。没有分级、没有开通费，随时可取消。',
      'pricing.monthly': '包月', 'pricing.halfYearly': '半年', 'pricing.yearly': '包年', 'pricing.pro': '专业版',
      'pricing.monthUnit': 'USDT / 月', 'pricing.halfUnit': 'USDT / 半年', 'pricing.yearUnit': 'USDT / 年',
      'pricing.noteMonthly': '按席位，按月计费',
      'pricing.noteHalfYearly': '按席位，省 20 USDT',
      'pricing.noteYearly': '按席位，省 60 USDT —— 相当于免两个月',
      'pricing.f1': '不限会话数量', 'pricing.f2': 'WebSocket 实时送达',
      'pricing.f3': '智能路由与转接', 'pricing.f4': '白标组件，无水印',
      'pricing.f5': '免费新增 3 个席位',
      'pricing.chooseMonthly': '选择包月', 'pricing.chooseHalfYearly': '选择半年', 'pricing.chooseYearly': '选择包年',
      'pricing.contact': '如需订阅或咨询批量价格，请通过 Telegram 联系我们',

      'together.kicker': '携手共建', 'together.title': '文字因共享而更好。',
      'together.sub': '在 TextAI 之上构建、转售，或接入团队现有工具。',
      'partner.1.title': 'TextAI 合作伙伴', 'partner.1.desc': '以自有品牌为你的客户提供实时客服。',
      'partner.2.title': '平台', 'partner.2.desc': '用于会话、路由与分析的 REST 与 WebSocket API。',
      'partner.3.title': '应用市场', 'partner.3.desc': '由社区构建的扩展与集成。',
      'partner.4.title': '开发者', 'partner.4.desc': '抢先获取新接口与 SDK 路线图。',

      'cta.title': '访客准备好时，我们已就绪。',
      'cta.sub': '启动单个二进制文件，放入一行脚本，几分钟内即可开始应答。',
      'cta.open': '打开工作台', 'cta.demo': '查看组件',

      'footer.products': '产品', 'footer.platform': '平台', 'footer.updates': '更新',
      'footer.pricing': '定价', 'footer.getStarted': '开始使用', 'footer.status': '状态', 'footer.login': '登录',
      'footer.contact': 'Telegram @Text2AI_bot',
      'footer.copy': 'TextAI。实时文字，内置于其中。'
    }
  };

  var STORE_KEY = 'textai.site.locale';
  var locale = 'en';

  function detectLocale() {
    var stored = null;
    try { stored = localStorage.getItem(STORE_KEY); } catch (e) { /* storage blocked */ }
    if (stored && I18N[stored]) return stored;
    var lang = (navigator.language || 'en').replace('_', '-');
    if (I18N[lang]) return lang;
    var short = lang.split('-')[0];
    var match = Object.keys(I18N).find(function (k) { return k.split('-')[0] === short; });
    return match || 'en';
  }

  function t(key) {
    var table = I18N[locale] || I18N.en;
    var text = table[key] != null ? table[key] : I18N.en[key];
    return text != null ? text : key;
  }

  function apply(loc) {
    locale = loc;
    document.documentElement.lang = loc;
    document.querySelectorAll('[data-i18n]').forEach(function (node) {
      node.textContent = t(node.getAttribute('data-i18n'));
    });
    document.querySelectorAll('[data-i18n-html]').forEach(function (node) {
      node.innerHTML = t(node.getAttribute('data-i18n-html'));
    });
    document.querySelectorAll('[data-i18n-attr]').forEach(function (node) {
      var parts = node.getAttribute('data-i18n-attr').split(':');
      node.setAttribute(parts[0], t(parts[1]));
    });
    document.title = t('meta.title');
    document.querySelectorAll('[data-lang-switch]').forEach(function (btn) {
      btn.textContent = loc === 'zh-CN' ? 'EN' : '中文';
      btn.setAttribute('aria-label', loc === 'zh-CN' ? 'Switch to English' : '切换到中文');
    });
    // Announce the change so the live widget preview can follow the site language.
    document.dispatchEvent(new CustomEvent('textai:site-locale', { detail: { locale: loc } }));
  }

  function wire() {
    document.querySelectorAll('[data-lang-switch]').forEach(function (btn) {
      btn.addEventListener('click', function () {
        var next = locale === 'zh-CN' ? 'en' : 'zh-CN';
        try { localStorage.setItem(STORE_KEY, next); } catch (e) { /* storage blocked */ }
        apply(next);
      });
    });
    apply(detectLocale());
  }

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', wire);
  } else {
    wire();
  }
})();

/* Live widget preview on the marketing site.
   The four cards in #embed are selectable: picking one re-mounts the visitor
   widget in the corner with that style / locale, so visitors see the real
   thing before they copy the snippet. The preview also follows the site
   language switch (中文 / EN) so the widget never lags behind the page. */
(function () {
  'use strict';

  var state = { style: 'bubble', locale: 'en' };
  var mounted = false;

  function cards() {
    return Array.prototype.slice.call(
      document.querySelectorAll('[data-widget-style],[data-widget-locale]')
    );
  }

  function sync() {
    cards().forEach(function (card) {
      var on = (card.hasAttribute('data-widget-style') && card.getAttribute('data-widget-style') === state.style) ||
               (card.hasAttribute('data-widget-locale') && card.getAttribute('data-widget-locale') === state.locale);
      card.classList.toggle('sel', on);
      card.setAttribute('aria-pressed', on ? 'true' : 'false');
    });
  }

  // mount rebuilds the widget with the current locale. `open` decides whether
  // the panel is left expanded: a card pick opens it so the change is visible,
  // while a language switch preserves whatever the visitor already had.
  function mount(open) {
    var api = window.TextAI;
    if (!api || typeof api.init !== 'function') return;
    var wasOpen = api.instance && api.instance.state && api.instance.state.open;
    if (api.instance) api.destroy();
    api.init({ style: state.style, locale: state.locale });
    if (open === undefined ? wasOpen : open) api.open();
    mounted = true;
  }

  function pick(card) {
    if (card.hasAttribute('data-widget-style')) state.style = card.getAttribute('data-widget-style');
    if (card.hasAttribute('data-widget-locale')) state.locale = card.getAttribute('data-widget-locale');
    sync();
    mount(true);
  }

  // follow re-languages the widget to match the site. It mounts on first sight
  // and re-mounts whenever the language actually changes.
  function follow(loc) {
    if (!loc) return;
    var changed = state.locale !== loc;
    state.locale = loc;
    if (changed) sync();
    if (changed || !mounted) mount();
  }

  function siteLocale() {
    return document.documentElement.lang || 'en';
  }

  function wire() {
    cards().forEach(function (card) {
      card.addEventListener('click', function () { pick(card); });
      card.addEventListener('keydown', function (e) {
        if (e.key === 'Enter' || e.key === ' ' || e.key === 'Spacebar') {
          e.preventDefault();
          pick(card);
        }
      });
    });
    sync();
    follow(siteLocale());
    document.addEventListener('textai:site-locale', function (e) {
      follow(e.detail && e.detail.locale);
    });
    document.addEventListener('textai:ready', function () { follow(siteLocale()); });
  }

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', wire);
  } else {
    wire();
  }
})();
