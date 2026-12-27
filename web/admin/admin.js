/* TextAI agent console. Dependency-free ES module. */

const I18N = {
  'zh-CN': {
    'login.subtitle': '实时客服工作台', 'login.company': '公司名', 'login.username': '账号', 'login.password': '密码', 'login.submit': '登录',
    'login.captcha': '验证码', 'login.captchaPlaceholder': '计算结果', 'login.captchaRefresh': '点击刷新', 'login.superseded': '此账号已在其他地方登录',
    'login.totp': 'Google 验证码', 'login.totpPlaceholder': '6 位动态码',
    'actions.logout': '退出', 'actions.claim': '接入', 'actions.close': '结束', 'actions.send': '发送', 'actions.transfer': '转接', 'actions.assign': '分配', 'actions.recall': '撤回',
    'install.action': '安装到桌面', 'install.hintIos': '点底部「分享」→「添加到主屏幕」',
    'actions.attach': '发送图片', 'chat.image': '[图片]',
    'notice.imageType': '仅支持 PNG / JPG 图片', 'notice.imageSize': '图片需小于 10MB', 'notice.imageFailed': '图片发送失败，请重试',
    'chat.empty': '请选择会话', 'chat.placeholder': '输入消息…', 'chat.unassigned': '等待分配',
    'chat.searchPlaceholder': '在会话中搜索消息', 'chat.searchNoMatch': '无匹配',
    'chat.assigned': '由 {name} 处理', 'chat.waiting': '排队中 · 前方 {n} 人', 'chat.closed': '会话已结束',
    'chat.noConversations': '暂无会话', 'chat.visitor': '访客', 'chat.online': '在线', 'chat.offline': '离线',
    'chat.visitorOnline': '访客在线', 'chat.visitorOffline': '访客已离线',
    'chat.selectAgent': '选择客服', 'empty.messages': '暂无消息',
    'nav.agents': '客服', 'nav.queue': '排队', 'search.placeholder': '搜索访客',
    'tabs.mine': '我的', 'tabs.active': '进行中', 'tabs.queued': '排队', 'tabs.closed': '已结束',
    'conv.open': '进行中', 'conv.queued': '排队中', 'conv.closed': '已结束',
    'detail.visitorId': '访客 ID', 'detail.status': '状态', 'detail.agent': '接待客服', 'detail.opened': '开始时间', 'detail.lastActive': '最近活动', 'detail.visitorStatus': '访客状态', 'detail.ip': 'IP 地址', 'visitorIp.title': '访客 IP', 'visitorIp.toggle': '显示 IP', 'visitorIp.hint': '关闭后，后台的会话详情与访客档案将不再显示访客的 IP 地址。',
    'upload.title': '文件上传', 'upload.toggle': '允许上传图片', 'upload.hint': '关闭后，访客在对话中将无法发送图片：服务端会拒绝上传，而前台仍保留上传入口。',
    'settings.sec.tickets': '工单系统', 'settings.sec.ticketsHint': '控制工单模块是否在后台开启，默认关闭。',
    'ticket.moduleTitle': '客服工单', 'ticket.toggle': '启用工单系统',
    'settings.sec.emergency': '接待应急', 'settings.sec.emergencyHint': '客服工作台的应急接待控制。',
    'settings.sec.access': '访问控制', 'settings.sec.accessHint': '限制哪些网络地址可以打开公司控制台。',
    'acl.title': '控制台 IP 白名单', 'acl.toggle': '按 IP 限制控制台访问',
    'acl.hint': '开启后，仅下方列出的地址可以访问公司控制台（登录、坐席与管理接口、控制台页面）；访客聊天不受影响。',
    'acl.listLabel': '允许的地址', 'acl.listPh': '每行一条，支持单个 IP 或网段，如 203.0.113.7 或 203.0.113.0/24',
    'acl.loopbackNote': '本机回环地址（127.0.0.1 / ::1）始终放行，便于在服务器上登录恢复。',
    'acl.errEmpty': '请先填写至少一个允许的地址',
    'emerg.moduleTitle': '一键结束所有访客沟通 + 暂停接待', 'emerg.toggle': '启用该功能',
    'emerg.hint': '开启后，顶栏状态区旁会出现「一键结束全部会话」按钮：一键结束所有进行中与排队中的会话，并暂停接待新访客。关闭后按钮隐藏；若当前处于暂停接待状态，关闭时会自动恢复接待。',
    'ticket.hint': '关闭后，后台隐藏「工单」入口，聊天页也不再提供「建工单」操作。',
    'status.online': '在线', 'status.busy': '忙碌', 'status.offline': '离线',
    'stats.queued': '排队', 'stats.open': '进行中', 'stats.online': '在线客服', 'stats.busy': '忙碌',
    'stats.offline': '离线', 'stats.visitors': '在线访客',
    'agent.load': '{n} 个会话', 'queue.empty': '无人排队',
    'notice.newMessage': '来自 {name} 的新消息', 'notice.transferred': '已转接给 {name}',
    'notice.closed': '会话已结束', 'notice.claimed': '已接入 {name}', 'notice.assigned': '已分配给 {name}', 'notice.failed': '操作失败：{msg}',
    'notice.saved': '配置已保存',
    'sys.queued': '访客已进入排队', 'sys.assigned': '客服已接入', 'sys.transferred': '会话已转接',
    'sys.closed': '会话已结束', 'sys.agent_offline': '客服已离线，会话重新排队',
    'sys.queue_timeout': '排队超时，会话已自动结束',
    'sys.idle_timeout': '会话长时间无响应，已自动结束',
    'nav.faq': '访客快捷问答', 'faq.hint': '最多 24 组。「上级问题」留空为顶级；选某一行，则该问题只在其上级被回答后出现。',
    'faq.question': '问题', 'faq.answer': '回答', 'faq.parent': '上级问题', 'faq.parentRoot': '— 顶级',
    'faq.flowTitle': '访客流程', 'faq.flowHint': '访客一次只看到一个提问，顺序如下。', 'faq.flowEmpty': '还没有问题，先在下面添加一条。',
    'faq.save': '保存配置', 'faq.add': '新增问题',
    'canned.title': '预设回复', 'canned.hint': '坐席可在对话输入框一键插入的常用回复模板。',
    'canned.add': '新增回复', 'canned.titleCol': '标题', 'canned.contentCol': '内容',
    'canned.save': '保存', 'canned.delete': '删除', 'canned.empty': '还没有预设回复，点击右上角添加。',
    'canned.pickerEmpty': '暂无预设回复', 'canned.toggle': '插入预设回复',
    'canned.autoReply': '关键词自动回复', 'canned.keywordsCol': '关键词', 'canned.keywordsPh': '多个关键词用逗号分隔',
    'tk.title': '工单', 'tk.new': '新建工单', 'tk.newSubject': '未命名工单', 'tk.mine': '指派给我',
    'tk.searchPh': '搜索工单', 'tk.selectOne': '选择左侧工单查看详情。', 'tk.empty': '暂无工单。', 'tk.noActivity': '暂无动态。',
    'tk.thread': '动态', 'tk.subjectPh': '工单标题', 'tk.status': '状态', 'tk.priority': '优先级',
    'tk.assignee': '负责人', 'tk.category': '分类', 'tk.categoryPh': '如：退款、技术故障',
    'tk.replyPh': '输入回复或内部备注…', 'tk.internal': '内部备注', 'tk.internalTag': '内部', 'tk.send': '添加', 'tk.delete': '删除',
    'tk.fromChat': '转工单', 'tk.createdFromChat': '已创建工单', 'tk.filterAll': '全部', 'tk.unassigned': '未指派', 'tk.system': '系统',
    'tk.created': '创建', 'tk.updated': '更新', 'tk.visitor': '访客', 'tk.creator': '创建人', 'tk.conversation': '来源对话', 'tk.resolved': '解决于',
    'tk.status.new': '新建', 'tk.status.open': '处理中', 'tk.status.pending': '待回复', 'tk.status.resolved': '已解决', 'tk.status.closed': '已关闭',
    'tk.priority.low': '低', 'tk.priority.normal': '普通', 'tk.priority.high': '高', 'tk.priority.urgent': '紧急',
    'ld.title': '线索', 'ld.mine': '指派给我', 'ld.searchPh': '搜索线索',
    'ld.selectOne': '选择左侧线索查看详情。', 'ld.empty': '暂无线索。', 'ld.noActivity': '暂无动态。', 'ld.delete': '删除',
    'ld.status': '状态', 'ld.grade': '等级', 'ld.owner': '负责人', 'ld.unassigned': '未指派', 'ld.timeline': '动态',
    'ld.score': '评分', 'ld.channel': '来源渠道', 'ld.email': '邮箱', 'ld.phone': '电话', 'ld.company': '公司',
    'ld.message': '需求描述', 'ld.source': '来源归因', 'ld.fields': '其他信息', 'ld.created': '创建', 'ld.updated': '更新',
    'ld.visitor': '访客', 'ld.conversation': '来源对话', 'ld.filterAll': '全部',
    'ld.status.new': '新线索', 'ld.status.contacted': '已联系', 'ld.status.qualified': '已确认', 'ld.status.won': '已成交', 'ld.status.lost': '已流失',
    'ld.grade.A': 'A 级', 'ld.grade.B': 'B 级', 'ld.grade.C': 'C 级', 'ld.grade.D': 'D 级',
    'ld.event.captured': '已捕获', 'ld.event.merged': '重复合并', 'ld.event.status': '状态变更', 'ld.event.grade': '等级变更', 'ld.event.owner': '指派变更', 'ld.event.ticket': '已建工单',
    'settings.sec.leads': '线索管理', 'settings.sec.leadsHint': '配置访客预聊表单与线索评分规则，保存后立即生效。',
    'lead.captureTitle': '预聊天表单', 'lead.captureHint': '访客打开会话时先填写表单，留下的联系方式会自动成为线索。',
    'lead.enabled': '启用线索捕获', 'lead.formTitle': '表单标题', 'lead.formIntro': '表单说明',
    'lead.fieldsTitle': '表单字段', 'lead.fieldsAdd': '新增字段', 'lead.col.label': '标签', 'lead.col.key': '字段键', 'lead.col.type': '类型', 'lead.col.required': '必填', 'lead.col.enabled': '启用', 'lead.col.options': '选项（逗号分隔）',
    'lead.type.text': '文本', 'lead.type.email': '邮箱', 'lead.type.phone': '电话', 'lead.type.company': '公司', 'lead.type.textarea': '多行文本', 'lead.type.select': '下拉选择',
    'lead.rulesTitle': '评分规则', 'lead.rulesHint': '满足条件的规则累加分值，总分决定线索等级。', 'lead.rulesAdd': '新增规则',
    'lead.col.ruleLabel': '规则名称', 'lead.col.field': '字段', 'lead.col.operator': '条件', 'lead.col.value': '匹配值', 'lead.col.points': '分值',
    'lead.op.contains': '包含', 'lead.op.equals': '等于', 'lead.op.not_empty': '非空',
    'lead.thresholdTitle': '等级阈值', 'lead.thresholdHint': '总分 ≥ 阈值即达到对应等级，需满足 A ≥ B ≥ C。', 'lead.thresholdA': 'A 级阈值', 'lead.thresholdB': 'B 级阈值', 'lead.thresholdC': 'C 级阈值',
    'lead.autoTicketTitle': '自动开工单', 'lead.autoTicketEnable': '达到设定等级的线索自动创建工单', 'lead.autoTicketGrade': '触发等级', 'lead.autoTicketNone': '不启用',
    'lead.save': '保存配置',
    'settings.title': '站点配置', 'settings.hint': '集中管理访客端快捷问答与后台导航，保存后立即生效。',
    'settings.navTitle': '配置分组',
    'settings.sec.visitor': '访客体验', 'settings.sec.visitorHint': '访客打开会话时看到与听到的一切：欢迎词、界面语言与快捷问答链路。',
    'settings.sec.agents': '坐席效率', 'settings.sec.agentsHint': '坐席接待时会用到的效率工具：预设回复与后台导航入口。',
    'settings.sec.team': '团队与权限', 'settings.sec.teamHint': '为团队开通席位并分配角色。',
    'settings.sec.channels': '渠道', 'settings.sec.channelsHint': '接入邮件与短信，让访客在更多渠道联系你。',
    'ch.emailTitle': '邮件通道', 'ch.emailEnable': '启用邮件通道',
    'ch.emailHint': '开启后，客服的回复会直接通过这里配置的邮箱发送给访客。',
    'ch.fromName': '发件人名称', 'ch.fromAddress': '发件邮箱',
    'ch.smtpHost': 'SMTP 服务器', 'ch.smtpPort': 'SMTP 端口', 'ch.smtpUser': 'SMTP 账号', 'ch.smtpPassword': 'SMTP 密码',
    'ch.smtpMode': '加密方式', 'ch.mode.starttls': 'STARTTLS', 'ch.mode.tls': 'TLS', 'ch.mode.plain': '不加密',
    'ch.imapEnable': '接收访客来信（IMAP 轮询）', 'ch.imapHost': 'IMAP 服务器', 'ch.imapPort': 'IMAP 端口', 'ch.imapUser': 'IMAP 账号', 'ch.imapPassword': 'IMAP 密码',
    'ch.smsTitle': '短信通道', 'ch.smsEnable': '启用短信通道',
    'ch.smsHint': '开启后，客服的回复会通过所选服务商以短信发送给访客。',
    'ch.provider': '服务商', 'ch.webhookSecret': '回调校验密钥',
    'ch.accountSid': 'Account SID', 'ch.authToken': 'Auth Token', 'ch.fromNumber': '发送号码',
    'ch.accessKeyId': 'AccessKey ID', 'ch.accessKeySecret': 'AccessKey Secret', 'ch.signName': '短信签名', 'ch.templateCode': '模板 Code',
    'ch.inboundUrl': '上行短信回调地址', 'ch.secretSaved': '已保存，留空表示不修改',
    'ch.state.off': '已关闭', 'ch.state.unset': '待完善', 'ch.state.ok': '正常', 'ch.state.error': '异常', 'ch.save': '保存渠道配置',
    'db.title': '独立数据库', 'db.hint': '把本公司指向自有的 PostgreSQL 或 MySQL 数据库。未配置前使用内建 SQLite 文件。',
    'db.statusTitle': '连接状态', 'db.retest': '重新测试',
    'db.formTitle': '您的数据库', 'db.formHint': '平台只会连接白名单内的主机。密码加密存储，保存后不再回显。',
    'db.disabled': '独立数据库自助配置已由平台关闭，页面为只读。如需为公司开启该能力，请联系 TextAI 平台方开通权限。',
    'db.driver': '引擎', 'db.host': '主机', 'db.port': '端口', 'db.name': '数据库名', 'db.user': '账号', 'db.password': '密码', 'db.sslmode': 'SSL 模式', 'db.migrate': '已有数据',
    'db.migrateNone': '仅切换（目标库需已就绪）', 'db.migrateSchema': '仅建表，不搬数据', 'db.migrateCopy': '建表并复制本机数据',
    'db.test': '测试连接', 'db.save': '保存并切换', 'db.clear': '回退本机库',
    'db.state.sqlite': '本机文件', 'db.state.online': '独立库 · 在线', 'db.state.degraded': '独立库 · 异常', 'db.state.down': '独立库 · 不可用',
    'db.banner': '数据库连接异常，消息可能无法收发，请检查数据库配置或联系平台。',
    'db.viewSettings': '数据库设置',
    'db.testOk': '连接成功', 'db.saved': '已保存并切换', 'db.cleared': '已回退本机数据库',
    'db.copyWarnTitle': '复制本机数据？', 'db.copyWarn': '将把本机现有数据复制到目标库，目标库需为空，复制期间请勿写入。',
    'db.clearTitle': '回退本机文件？', 'db.clearWarn': '本公司将切回内建 SQLite 文件。已写入独立库的数据保留在原库，不会回搬。',
    'greeting.title': '欢迎词', 'greeting.hint': '访客首次打开会话时，客服主动发送的第一条问候。留空则使用访客语言的默认问候。',
    'greeting.placeholder': '例如：你好，有什么可以帮您？',
    'locale.title': '访客端语言', 'locale.hint': '访客看到的界面语言。「自动」跟随每位访客的浏览器语言。',
    'locale.auto': '自动（跟随浏览器）',
    'seats.title': '客服席位', 'seats.hint': '为团队开通多个席位，访客会自动分配给在线客服。',
    'seats.name': '显示名称', 'seats.username': '登录账号', 'seats.password': '登录密码', 'seats.role': '角色',
    'seats.status': '状态', 'seats.max': '并发上限', 'seats.create': '新增席位', 'seats.online': '在线',
    'seats.created': '席位已创建', 'seats.errUsername': '账号至少 3 个字符', 'seats.errPassword': '密码至少 8 个字符',
    'nav.title': '后台导航', 'nav.hint': '最多 8 条，用于顶部导航；会话与站点配置为内置视图，始终保留。',
    'nav.label': '名称', 'nav.target': '目标', 'nav.add': '新增导航',
    'nav.inbox': '会话', 'nav.settings': '站点配置', 'nav.marketplace': '应用市场',
    'market.title': '应用市场',
    'market.hint': '浏览 Plugins、Skills 与 MCP 扩展。当前为预览版本，安装与配置功能暂未开放。',
    'market.tab.plugins': '插件', 'market.tab.skills': '技能', 'market.tab.mcp': 'MCP',
    'market.install': '安装', 'market.soon': '即将开放',
    'nav.dashboard': '实时大盘', 'nav.reports': '报表分析', 'nav.audit': '审计日志', 'nav.knowledge': '知识库',
    'ms.nav': '消息检索', 'ms.title': '消息检索', 'ms.hint': '在访客与客服的往来消息中按关键词模糊检索，点击结果可跳转到对应会话。',
    'ms.placeholder': '输入关键词检索消息', 'ms.empty': '没有匹配的消息', 'ms.noQuery': '输入关键词开始检索。',
    'ms.count': '共 {n} 条结果', 'ms.visitor': '访客', 'ms.agent': '客服',
    'dash.title': '实时大盘', 'dash.hint': '实时呈现排队、会话与客服状态，每 15 秒自动刷新。',
    'dash.active': '进行中', 'dash.waiting': '排队中', 'dash.online': '在线', 'dash.busy': '忙碌',
    'dash.offline': '离线', 'dash.visitors': '在线访客', 'dash.empty': '暂无数据', 'dash.noqueue': '无人排队',
    'dash.window': '近 30 天汇总', 'dash.volume': '每日会话量', 'dash.perf': '客服产出', 'dash.peak': '峰值', 'dash.updated': '更新',
    'rep.title': '报表分析', 'rep.hint': '按时间窗口统计会话、消息、响应时长与满意度。',
    'rep.from': '开始日期', 'rep.to': '结束日期', 'rep.apply': '查询', 'rep.export': '导出 CSV',
    'rep.conversations': '会话总数', 'rep.closed': '已结束', 'rep.messages': '消息总数',
    'rep.ratings': '评价数', 'rep.avgRating': '平均满意度', 'rep.avgFirst': '平均首响', 'rep.avgResolution': '平均时长',
    'rep.perAgent': '客服明细', 'rep.agent': '客服', 'rep.convs': '会话', 'rep.msgs': '消息', 'rep.avgResp': '平均首响', 'rep.rating': '满意度',
    'rep.daily': '每日趋势', 'rep.none': '该时间段暂无数据',
    'audit.title': '审计日志', 'audit.hint': '记录后台的关键操作，仅管理员可见。',
    'audit.time': '时间', 'audit.actor': '操作人', 'audit.action': '操作', 'audit.target': '对象', 'audit.detail': '详情', 'audit.empty': '暂无记录',
    'kb.title': '知识库', 'kb.new': '新建条目', 'kb.search': '搜索条目', 'kb.entries': '条目', 'kb.allEntries': '全部条目', 'kb.categories': '分类',
    'kb.published': '已发布', 'kb.draft': '草稿', 'kb.stale': '陈旧',
    'kb.staleOver90': '陈旧 90 天+', 'kb.needsReview': '待复核', 'kb.zeroHits': '零命中 · 7 天',
    'kb.articles': '条目', 'kb.hits7d': '7 天命中', 'kb.selfServeMetric': '自助解决', 'kb.stale90': '陈旧 90 天+',
    'kb.sessions': '会话', 'kb.selfServed': '自助解决', 'kb.escalated': '升级转接', 'kb.resolvedByAgent': '坐席解决',
    'kb.byCategory': '按分类的自助解决', 'kb.byCategoryNote': '命中数，近 7 天 · sample data',
    'kb.all': '全部', 'kb.colTitle': '标题', 'kb.colCategory': '分类', 'kb.colStatus': '状态', 'kb.colHits': '7 天命中', 'kb.colSelf': '自助解决', 'kb.colCsat': '满意度', 'kb.colUpdated': '更新',
    'kb.empty': '没有符合条件的条目。',
    'kb.lede': '在需要坐席之前先回答问题。近 7 天有 <b>3,056</b> 次会话自助解决——占进入队列总量的 <b>63.4%</b>。',
    'profile.title': '访客档案', 'profile.channel': '渠道', 'profile.firstSeen': '首次访问', 'profile.lastSeen': '最近访问',
    'profile.convs': '历史会话', 'profile.msgs': '消息数', 'profile.rating': '最近评价', 'profile.none': '暂无',
    'profile.note': '备注', 'profile.notePlaceholder': '内部备注，访客不可见', 'profile.noteSave': '保存',
    'profile.noteSaved': '备注已保存', 'profile.noteUpdated': '更新于 {by} · {time}',
    'channel.web': '网页', 'channel.email': '邮件', 'channel.whatsapp': 'WhatsApp', 'channel.wechat': '微信', 'channel.app': 'App',
    'rating.none': '未评价',
    'seats.edit': '编辑', 'seats.changepw': '重置密码', 'seats.delete': '删除', 'seats.save': '保存', 'seats.cancel': '取消',
    'seats.updated': '席位已更新', 'seats.deleted': '席位已删除', 'seats.pwUpdated': '密码已重置',
    'seats.confirmDelete': '确定删除该客服？', 'seats.newPassword': '输入新密码（至少 8 位）',
    'sec.kicker': '账号安全', 'sec.open': '账号安全', 'sec.title': '绑定 Google 验证码',
    'sec.scanHint': '用 Google Authenticator 等验证器 App 扫描下方二维码，再输入 App 显示的 6 位动态码完成绑定。',
    'sec.secret': '密钥', 'sec.code': '动态码', 'sec.enable': '确认绑定', 'sec.errCode': '请输入 6 位动态码',
    'sec.enabled': '已绑定 Google 验证码，下次登录将校验动态码', 'sec.disableTitle': '解绑 Google 验证码',
    'sec.disableHint': '解绑后将恢复使用算术验证码登录。请输入当前密码确认。', 'sec.disable': '解绑',
    'sec.disabled': '已解绑 Google 验证码', 'sec.bound': '已绑定', 'sec.boundHint': '该账号已绑定 Google 验证码',
    'sec.reset': '重置验证码', 'sec.resetTitle': '重置 Google 验证码',
    'sec.resetHint': '重置后该客服将恢复使用算术验证码登录，其验证器绑定会被清除。', 'sec.resetDone': '已重置该账号的 Google 验证码',
    'seats.delTitle': '删除席位', 'seats.removeAfter': '删除后', 'seats.removeNoLogin': '该客服将无法登录', 'seats.removeKeep': '历史会话与消息保留',
    'stop.button': '一键结束全部会话', 'stop.resume': '恢复接待', 'stop.pausedBadge': '已暂停接待',
    'stop.confirmTitle': '一键结束全部会话', 'stop.confirmBody': '将立即结束所有进行中与排队中的会话，并暂停接待新访客，访客端会看到会话已结束。此操作不可撤销。', 'stop.confirmOk': '确认结束',
    'stop.done': '已暂停接待，并结束 {n} 个会话', 'stop.resumed': '已恢复接待', 'stop.failed': '操作失败：{msg}',
    'dlg.close': '关闭', 'dlg.cancel': '取消',
    'action.up': '上移', 'action.down': '下移', 'action.remove': '删除'
  },
  'zh-TW': {
    'login.subtitle': '即時客服工作台', 'login.company': '公司名', 'login.username': '帳號', 'login.password': '密碼', 'login.submit': '登入',
    'login.captcha': '驗證碼', 'login.captchaPlaceholder': '計算結果', 'login.captchaRefresh': '點擊刷新', 'login.superseded': '此帳號已在其他地方登入',
    'login.totp': 'Google 驗證碼', 'login.totpPlaceholder': '6 位動態碼',
    'actions.logout': '登出', 'actions.claim': '接入', 'actions.close': '結束', 'actions.send': '傳送', 'actions.transfer': '轉接', 'actions.assign': '分配', 'actions.recall': '撤回',
    'install.action': '安裝到桌面', 'install.hintIos': '點底部「分享」→「加入主畫面」',
    'actions.attach': '傳送圖片', 'chat.image': '[圖片]',
    'notice.imageType': '僅支援 PNG / JPG 圖片', 'notice.imageSize': '圖片需小於 10MB', 'notice.imageFailed': '圖片傳送失敗，請重試',
    'chat.empty': '請選擇會話', 'chat.placeholder': '輸入訊息…', 'chat.unassigned': '等待分配',
    'chat.searchPlaceholder': '在會話中搜尋訊息', 'chat.searchNoMatch': '無相符',
    'chat.assigned': '由 {name} 處理', 'chat.waiting': '排隊中 · 前方 {n} 人', 'chat.closed': '會話已結束',
    'chat.noConversations': '暫無會話', 'chat.visitor': '訪客', 'chat.online': '在線', 'chat.offline': '離線',
    'chat.visitorOnline': '訪客在線', 'chat.visitorOffline': '訪客已離線',
    'chat.selectAgent': '選擇客服', 'empty.messages': '暫無訊息',
    'nav.agents': '客服', 'nav.queue': '排隊', 'search.placeholder': '搜尋訪客',
    'tabs.mine': '我的', 'tabs.active': '進行中', 'tabs.queued': '排隊', 'tabs.closed': '已結束',
    'conv.open': '進行中', 'conv.queued': '排隊中', 'conv.closed': '已結束',
    'detail.visitorId': '訪客 ID', 'detail.status': '狀態', 'detail.agent': '接待客服', 'detail.opened': '開始時間', 'detail.lastActive': '最近活動', 'detail.visitorStatus': '訪客狀態', 'detail.ip': 'IP 位址', 'visitorIp.title': '訪客 IP', 'visitorIp.toggle': '顯示 IP', 'visitorIp.hint': '關閉後，後台的會話詳情與訪客檔案將不再顯示訪客的 IP 位址。',
    'upload.title': '檔案上傳', 'upload.toggle': '允許上傳圖片', 'upload.hint': '關閉後，訪客在對話中將無法傳送圖片：伺服器會拒絕上傳，而前台仍保留上傳入口。',
    'settings.sec.tickets': '工單系統', 'settings.sec.ticketsHint': '控制工單模組是否在後台開啟，預設關閉。',
    'ticket.moduleTitle': '客服工單', 'ticket.toggle': '啟用工單系統',
    'settings.sec.emergency': '接待應急', 'settings.sec.emergencyHint': '客服工作台的應急接待控制。',
    'settings.sec.access': '訪問控制', 'settings.sec.accessHint': '限制哪些網路位址可以開啟公司控制台。',
    'acl.title': '控制台 IP 白名單', 'acl.toggle': '依 IP 限制控制台存取',
    'acl.hint': '開啟後，僅下方列出的位址可以存取公司控制台（登入、座席與管理介面、主控台頁面）；訪客聊天不受影響。',
    'acl.listLabel': '允許的位址', 'acl.listPh': '每行一條，支援單一 IP 或網段，例如 203.0.113.7 或 203.0.113.0/24',
    'acl.loopbackNote': '本機回環位址（127.0.0.1 / ::1）一律放行，方便在伺服器上登入恢復。',
    'acl.errEmpty': '請先填寫至少一個允許的位址',
    'emerg.moduleTitle': '一鍵結束所有訪客溝通 + 暫停接待', 'emerg.toggle': '啟用該功能',
    'emerg.hint': '開啟後，頂欄狀態區旁會出現「一鍵結束全部會話」按鈕：一鍵結束所有進行中與排隊中的會話，並暫停接待新訪客。關閉後按鈕隱藏；若目前處於暫停接待狀態，關閉時會自動恢復接待。',
    'ticket.hint': '關閉後，後台隱藏「工單」入口，聊天頁也不再提供「建工單」操作。',
    'status.online': '在線', 'status.busy': '忙碌', 'status.offline': '離線',
    'stats.queued': '排隊', 'stats.open': '進行中', 'stats.online': '在線客服', 'stats.busy': '忙碌',
    'stats.offline': '離線', 'stats.visitors': '在線訪客',
    'agent.load': '{n} 個會話', 'queue.empty': '無人排隊',
    'notice.newMessage': '來自 {name} 的新訊息', 'notice.transferred': '已轉接給 {name}',
    'notice.closed': '會話已結束', 'notice.claimed': '已接入 {name}', 'notice.assigned': '已分配給 {name}', 'notice.failed': '操作失敗：{msg}',
    'notice.saved': '設定已儲存',
    'sys.queued': '訪客已進入排隊', 'sys.assigned': '客服已接入', 'sys.transferred': '會話已轉接',
    'sys.closed': '會話已結束', 'sys.agent_offline': '客服已離線，會話重新排隊',
    'sys.queue_timeout': '排隊逾時，會話已自動結束',
    'sys.idle_timeout': '會話長時間無回應，已自動結束',
    'nav.faq': '訪客快捷問答', 'faq.hint': '最多 24 組。「上級問題」留空為頂級；選某一行，則該問題只在其上級被回答後出現。',
    'faq.question': '問題', 'faq.answer': '回答', 'faq.parent': '上級問題', 'faq.parentRoot': '— 頂級',
    'faq.flowTitle': '訪客流程', 'faq.flowHint': '訪客一次只看到一個提問，順序如下。', 'faq.flowEmpty': '還沒有問題，先在下面新增一條。',
    'faq.save': '儲存設定', 'faq.add': '新增問題',
    'canned.title': '預設回覆', 'canned.hint': '客服可在對話輸入框一鍵插入的常用回覆範本。',
    'canned.add': '新增回覆', 'canned.titleCol': '標題', 'canned.contentCol': '內容',
    'canned.save': '儲存', 'canned.delete': '刪除', 'canned.empty': '還沒有預設回覆，點擊右上角新增。',
    'canned.pickerEmpty': '暫無預設回覆', 'canned.toggle': '插入預設回覆',
    'canned.autoReply': '關鍵字自動回覆', 'canned.keywordsCol': '關鍵字', 'canned.keywordsPh': '多個關鍵字用逗號分隔',
    'tk.title': '工單', 'tk.new': '新增工單', 'tk.newSubject': '未命名工單', 'tk.mine': '指派給我',
    'tk.searchPh': '搜尋工單', 'tk.selectOne': '選擇左側工單查看詳情。', 'tk.empty': '暫無工單。', 'tk.noActivity': '暫無動態。',
    'tk.thread': '動態', 'tk.subjectPh': '工單標題', 'tk.status': '狀態', 'tk.priority': '優先級',
    'tk.assignee': '負責人', 'tk.category': '分類', 'tk.categoryPh': '如：退款、技術故障',
    'tk.replyPh': '輸入回覆或內部備註…', 'tk.internal': '內部備註', 'tk.internalTag': '內部', 'tk.send': '新增', 'tk.delete': '刪除',
    'tk.fromChat': '轉工單', 'tk.createdFromChat': '已建立工單', 'tk.filterAll': '全部', 'tk.unassigned': '未指派', 'tk.system': '系統',
    'tk.created': '建立', 'tk.updated': '更新', 'tk.visitor': '訪客', 'tk.creator': '建立人', 'tk.conversation': '來源對話', 'tk.resolved': '解決於',
    'tk.status.new': '新增', 'tk.status.open': '處理中', 'tk.status.pending': '待回覆', 'tk.status.resolved': '已解決', 'tk.status.closed': '已關閉',
    'tk.priority.low': '低', 'tk.priority.normal': '一般', 'tk.priority.high': '高', 'tk.priority.urgent': '緊急',
    'ld.title': '線索', 'ld.mine': '指派給我', 'ld.searchPh': '搜尋線索',
    'ld.selectOne': '選擇左側線索查看詳情。', 'ld.empty': '暫無線索。', 'ld.noActivity': '暫無動態。', 'ld.delete': '刪除',
    'ld.status': '狀態', 'ld.grade': '等級', 'ld.owner': '負責人', 'ld.unassigned': '未指派', 'ld.timeline': '動態',
    'ld.score': '評分', 'ld.channel': '來源管道', 'ld.email': '信箱', 'ld.phone': '電話', 'ld.company': '公司',
    'ld.message': '需求描述', 'ld.source': '來源歸因', 'ld.fields': '其他資訊', 'ld.created': '建立', 'ld.updated': '更新',
    'ld.visitor': '訪客', 'ld.conversation': '來源對話', 'ld.filterAll': '全部',
    'ld.status.new': '新線索', 'ld.status.contacted': '已聯繫', 'ld.status.qualified': '已確認', 'ld.status.won': '已成交', 'ld.status.lost': '已流失',
    'ld.grade.A': 'A 級', 'ld.grade.B': 'B 級', 'ld.grade.C': 'C 級', 'ld.grade.D': 'D 級',
    'ld.event.captured': '已捕獲', 'ld.event.merged': '重複合併', 'ld.event.status': '狀態變更', 'ld.event.grade': '等級變更', 'ld.event.owner': '指派變更', 'ld.event.ticket': '已建工單',
    'settings.sec.leads': '線索管理', 'settings.sec.leadsHint': '設定訪客預聊表單與線索評分規則，儲存後立即生效。',
    'lead.captureTitle': '預聊天表單', 'lead.captureHint': '訪客開啟會話時先填寫表單，留下的聯絡方式會自動成為線索。',
    'lead.enabled': '啟用線索捕獲', 'lead.formTitle': '表單標題', 'lead.formIntro': '表單說明',
    'lead.fieldsTitle': '表單欄位', 'lead.fieldsAdd': '新增欄位', 'lead.col.label': '標籤', 'lead.col.key': '欄位鍵', 'lead.col.type': '類型', 'lead.col.required': '必填', 'lead.col.enabled': '啟用', 'lead.col.options': '選項（逗號分隔）',
    'lead.type.text': '文字', 'lead.type.email': '信箱', 'lead.type.phone': '電話', 'lead.type.company': '公司', 'lead.type.textarea': '多行文字', 'lead.type.select': '下拉選單',
    'lead.rulesTitle': '評分規則', 'lead.rulesHint': '符合條件的規則累加分值，總分決定線索等級。', 'lead.rulesAdd': '新增規則',
    'lead.col.ruleLabel': '規則名稱', 'lead.col.field': '欄位', 'lead.col.operator': '條件', 'lead.col.value': '匹配值', 'lead.col.points': '分值',
    'lead.op.contains': '包含', 'lead.op.equals': '等於', 'lead.op.not_empty': '非空',
    'lead.thresholdTitle': '等級門檻', 'lead.thresholdHint': '總分 ≥ 門檻即達到對應等級，需滿足 A ≥ B ≥ C。', 'lead.thresholdA': 'A 級門檻', 'lead.thresholdB': 'B 級門檻', 'lead.thresholdC': 'C 級門檻',
    'lead.autoTicketTitle': '自動開工單', 'lead.autoTicketEnable': '達到設定等級的線索自動建立工單', 'lead.autoTicketGrade': '觸發等級', 'lead.autoTicketNone': '不啟用',
    'lead.save': '儲存設定',
    'settings.title': '站點設定', 'settings.hint': '集中管理訪客端快捷問答與後台導覽，儲存後立即生效。',
    'settings.navTitle': '設定分組',
    'settings.sec.visitor': '訪客體驗', 'settings.sec.visitorHint': '訪客開啟會話時看到與聽到的一切：歡迎詞、介面語言與快捷問答流程。',
    'settings.sec.agents': '坐席效率', 'settings.sec.agentsHint': '坐席接待時會用到的效率工具：預設回覆與後台導覽入口。',
    'settings.sec.team': '團隊與權限', 'settings.sec.teamHint': '為團隊開通席位並分配角色。',
    'settings.sec.channels': '通路', 'settings.sec.channelsHint': '接入郵件與簡訊，讓訪客在更多通路聯繫你。',
    'ch.emailTitle': '郵件通道', 'ch.emailEnable': '啟用郵件通道',
    'ch.emailHint': '開啟後，客服的回覆會直接透過這裡設定的信箱寄送給訪客。',
    'ch.fromName': '寄件人名稱', 'ch.fromAddress': '寄件信箱',
    'ch.smtpHost': 'SMTP 伺服器', 'ch.smtpPort': 'SMTP 連接埠', 'ch.smtpUser': 'SMTP 帳號', 'ch.smtpPassword': 'SMTP 密碼',
    'ch.smtpMode': '加密方式', 'ch.mode.starttls': 'STARTTLS', 'ch.mode.tls': 'TLS', 'ch.mode.plain': '不加密',
    'ch.imapEnable': '接收訪客來信（IMAP 輪詢）', 'ch.imapHost': 'IMAP 伺服器', 'ch.imapPort': 'IMAP 連接埠', 'ch.imapUser': 'IMAP 帳號', 'ch.imapPassword': 'IMAP 密碼',
    'ch.smsTitle': '簡訊通道', 'ch.smsEnable': '啟用簡訊通道',
    'ch.smsHint': '開啟後，客服的回覆會透過所選服務商以簡訊發送給訪客。',
    'ch.provider': '服務商', 'ch.webhookSecret': '回呼驗證密鑰',
    'ch.accountSid': 'Account SID', 'ch.authToken': 'Auth Token', 'ch.fromNumber': '發送號碼',
    'ch.accessKeyId': 'AccessKey ID', 'ch.accessKeySecret': 'AccessKey Secret', 'ch.signName': '簡訊簽名', 'ch.templateCode': '模板 Code',
    'ch.inboundUrl': '上行簡訊回呼網址', 'ch.secretSaved': '已儲存，留空表示不修改',
    'ch.state.off': '已關閉', 'ch.state.unset': '待完善', 'ch.state.ok': '正常', 'ch.state.error': '異常', 'ch.save': '儲存通路設定',
    'db.title': '獨立資料庫', 'db.hint': '將本公司指向自有的 PostgreSQL 或 MySQL 資料庫。未設定前使用內建 SQLite 檔案。',
    'db.statusTitle': '連線狀態', 'db.retest': '重新測試',
    'db.formTitle': '您的資料庫', 'db.formHint': '平台只會連線白名單內的主機。密碼加密儲存，儲存後不再回顯。',
    'db.disabled': '獨立資料庫自助設定已由平台關閉，頁面為唯讀。如需為公司開啟該能力，請聯繫 TextAI 平台方開通權限。',
    'db.driver': '引擎', 'db.host': '主機', 'db.port': '連接埠', 'db.name': '資料庫名稱', 'db.user': '帳號', 'db.password': '密碼', 'db.sslmode': 'SSL 模式', 'db.migrate': '既有資料',
    'db.migrateNone': '僅切換（目標庫需已就緒）', 'db.migrateSchema': '僅建表，不搬資料', 'db.migrateCopy': '建表並複製本機資料',
    'db.test': '測試連線', 'db.save': '儲存並切換', 'db.clear': '回復本機庫',
    'db.state.sqlite': '本機檔案', 'db.state.online': '獨立庫 · 上線', 'db.state.degraded': '獨立庫 · 異常', 'db.state.down': '獨立庫 · 無法使用',
    'db.banner': '資料庫連線異常，訊息可能無法收發，請檢查資料庫設定或聯繫平台。',
    'db.viewSettings': '資料庫設定',
    'db.testOk': '連線成功', 'db.saved': '已儲存並切換', 'db.cleared': '已回復本機資料庫',
    'db.copyWarnTitle': '複製本機資料？', 'db.copyWarn': '將把本機現有資料複製到目標庫，目標庫需為空，複製期間請勿寫入。',
    'db.clearTitle': '回復本機檔案？', 'db.clearWarn': '本公司將切回內建 SQLite 檔案。已寫入獨立庫的資料保留在原庫，不會回搬。',
    'greeting.title': '歡迎詞', 'greeting.hint': '訪客首次開啟工作階段時，客服主動送出的第一則問候。留空則使用訪客語言的預設問候。',
    'greeting.placeholder': '例如：你好，有什麼可以幫您？',
    'locale.title': '訪客端語言', 'locale.hint': '訪客看到的介面語言。「自動」跟隨每位訪客的瀏覽器語言。',
    'locale.auto': '自動（跟隨瀏覽器）',
    'seats.title': '客服席位', 'seats.hint': '為團隊開通多個席位，訪客會自動分配給在線客服。',
    'seats.name': '顯示名稱', 'seats.username': '登入帳號', 'seats.password': '登入密碼', 'seats.role': '角色',
    'seats.status': '狀態', 'seats.max': '併發上限', 'seats.create': '新增席位', 'seats.online': '在線',
    'seats.created': '席位已建立', 'seats.errUsername': '帳號至少 3 個字元', 'seats.errPassword': '密碼至少 8 個字元',
    'nav.title': '後台導覽', 'nav.hint': '最多 8 條，用於頂部導覽；會話與站點設定為內建檢視，固定保留。',
    'nav.label': '名稱', 'nav.target': '目標', 'nav.add': '新增導覽',
    'nav.inbox': '會話', 'nav.settings': '站點設定', 'nav.marketplace': '應用市集',
    'market.title': '應用市集',
    'market.hint': '瀏覽 Plugins、Skills 與 MCP 擴充。目前為預覽版本，安裝與設定功能尚未開放。',
    'market.tab.plugins': '外掛', 'market.tab.skills': '技能', 'market.tab.mcp': 'MCP',
    'market.install': '安裝', 'market.soon': '即將開放',
    'nav.dashboard': '即時大盤', 'nav.reports': '報表分析', 'nav.audit': '稽核日誌', 'nav.knowledge': '知識庫',
    'ms.nav': '訊息檢索', 'ms.title': '訊息檢索', 'ms.hint': '在訪客與客服的往來訊息中以關鍵字模糊檢索，點擊結果可跳轉至對應會話。',
    'ms.placeholder': '輸入關鍵字檢索訊息', 'ms.empty': '沒有符合的訊息', 'ms.noQuery': '輸入關鍵字開始檢索。',
    'ms.count': '共 {n} 筆結果', 'ms.visitor': '訪客', 'ms.agent': '客服',
    'dash.title': '即時大盤', 'dash.hint': '即時呈現排隊、會話與客服狀態，每 15 秒自動更新。',
    'dash.active': '進行中', 'dash.waiting': '排隊中', 'dash.online': '在線', 'dash.busy': '忙碌',
    'dash.offline': '離線', 'dash.visitors': '在線訪客', 'dash.empty': '暫無資料', 'dash.noqueue': '無人排隊',
    'dash.window': '近 30 天彙總', 'dash.volume': '每日會話量', 'dash.perf': '客服產出', 'dash.peak': '峰值', 'dash.updated': '更新',
    'rep.title': '報表分析', 'rep.hint': '依時間區間統計會話、訊息、回應時長與滿意度。',
    'rep.from': '開始日期', 'rep.to': '結束日期', 'rep.apply': '查詢', 'rep.export': '匯出 CSV',
    'rep.conversations': '會話總數', 'rep.closed': '已結束', 'rep.messages': '訊息總數',
    'rep.ratings': '評價數', 'rep.avgRating': '平均滿意度', 'rep.avgFirst': '平均首響', 'rep.avgResolution': '平均時長',
    'rep.perAgent': '客服明細', 'rep.agent': '客服', 'rep.convs': '會話', 'rep.msgs': '訊息', 'rep.avgResp': '平均首響', 'rep.rating': '滿意度',
    'rep.daily': '每日趨勢', 'rep.none': '此區間暫無資料',
    'audit.title': '稽核日誌', 'audit.hint': '記錄後台的關鍵操作，僅管理員可見。',
    'audit.time': '時間', 'audit.actor': '操作人', 'audit.action': '操作', 'audit.target': '對象', 'audit.detail': '詳情', 'audit.empty': '暫無記錄',
    'kb.title': '知識庫', 'kb.new': '新增條目', 'kb.search': '搜尋條目', 'kb.entries': '條目', 'kb.allEntries': '全部條目', 'kb.categories': '分類',
    'kb.published': '已發佈', 'kb.draft': '草稿', 'kb.stale': '陳舊',
    'kb.staleOver90': '陳舊 90 天+', 'kb.needsReview': '待複核', 'kb.zeroHits': '零命中 · 7 天',
    'kb.articles': '條目', 'kb.hits7d': '7 天命中', 'kb.selfServeMetric': '自助解決', 'kb.stale90': '陳舊 90 天+',
    'kb.sessions': '工作階段', 'kb.selfServed': '自助解決', 'kb.escalated': '升級轉接', 'kb.resolvedByAgent': '客服解決',
    'kb.byCategory': '依分類的自助解決', 'kb.byCategoryNote': '命中數，近 7 天 · sample data',
    'kb.all': '全部', 'kb.colTitle': '標題', 'kb.colCategory': '分類', 'kb.colStatus': '狀態', 'kb.colHits': '7 天命中', 'kb.colSelf': '自助解決', 'kb.colCsat': '滿意度', 'kb.colUpdated': '更新',
    'kb.empty': '沒有符合條件的條目。',
    'kb.lede': '在需要客服之前先回答問題。近 7 天有 <b>3,056</b> 次工作階段自助解決——佔進入佇列總量的 <b>63.4%</b>。',
    'profile.title': '訪客檔案', 'profile.channel': '渠道', 'profile.firstSeen': '首次造訪', 'profile.lastSeen': '最近造訪',
    'profile.convs': '歷史會話', 'profile.msgs': '訊息數', 'profile.rating': '最近評價', 'profile.none': '暫無',
    'profile.note': '備註', 'profile.notePlaceholder': '內部備註，訪客不可見', 'profile.noteSave': '儲存',
    'profile.noteSaved': '備註已儲存', 'profile.noteUpdated': '更新於 {by} · {time}',
    'channel.web': '網頁', 'channel.email': '郵件', 'channel.whatsapp': 'WhatsApp', 'channel.wechat': '微信', 'channel.app': 'App',
    'rating.none': '未評價',
    'seats.edit': '編輯', 'seats.changepw': '重設密碼', 'seats.delete': '刪除', 'seats.save': '儲存', 'seats.cancel': '取消',
    'seats.updated': '席位已更新', 'seats.deleted': '席位已刪除', 'seats.pwUpdated': '密碼已重設',
    'seats.confirmDelete': '確定刪除此客服？', 'seats.newPassword': '輸入新密碼（至少 8 位）',
    'sec.kicker': '帳號安全', 'sec.open': '帳號安全', 'sec.title': '綁定 Google 驗證碼',
    'sec.scanHint': '用 Google Authenticator 等驗證器 App 掃描下方二維碼，再輸入 App 顯示的 6 位動態碼完成綁定。',
    'sec.secret': '密鑰', 'sec.code': '動態碼', 'sec.enable': '確認綁定', 'sec.errCode': '請輸入 6 位動態碼',
    'sec.enabled': '已綁定 Google 驗證碼，下次登入將校驗動態碼', 'sec.disableTitle': '解綁 Google 驗證碼',
    'sec.disableHint': '解綁後將恢復使用算術驗證碼登入。請輸入目前密碼確認。', 'sec.disable': '解綁',
    'sec.disabled': '已解綁 Google 驗證碼', 'sec.bound': '已綁定', 'sec.boundHint': '此帳號已綁定 Google 驗證碼',
    'sec.reset': '重設驗證碼', 'sec.resetTitle': '重設 Google 驗證碼',
    'sec.resetHint': '重設後該客服將恢復使用算術驗證碼登入，其驗證器綁定會被清除。', 'sec.resetDone': '已重設此帳號的 Google 驗證碼',
    'seats.delTitle': '刪除席位', 'seats.removeAfter': '刪除後', 'seats.removeNoLogin': '該客服將無法登入', 'seats.removeKeep': '歷史會話與訊息保留',
    'stop.button': '一鍵結束全部會話', 'stop.resume': '恢復接待', 'stop.pausedBadge': '已暫停接待',
    'stop.confirmTitle': '一鍵結束全部會話', 'stop.confirmBody': '將立即結束所有進行中與排隊中的會話，並暫停接待新訪客，訪客端會看到會話已結束。此操作不可撤銷。', 'stop.confirmOk': '確認結束',
    'stop.done': '已暫停接待，並結束 {n} 個會話', 'stop.resumed': '已恢復接待', 'stop.failed': '操作失敗：{msg}',
    'dlg.close': '關閉', 'dlg.cancel': '取消',
    'action.up': '上移', 'action.down': '下移', 'action.remove': '刪除'
  },
  en: {
    'login.subtitle': 'Realtime support console', 'login.company': 'Company name', 'login.username': 'Username', 'login.password': 'Password', 'login.submit': 'Sign in',
    'login.captcha': 'Verification', 'login.captchaPlaceholder': 'Answer', 'login.captchaRefresh': 'Click to refresh', 'login.superseded': 'This account signed in somewhere else',
    'login.totp': 'Google Authenticator', 'login.totpPlaceholder': '6-digit code',
    'actions.logout': 'Sign out', 'actions.claim': 'Claim', 'actions.close': 'Close', 'actions.send': 'Send', 'actions.transfer': 'Transfer', 'actions.assign': 'Assign', 'actions.recall': 'Recall',
    'install.action': 'Install app', 'install.hintIos': 'Tap Share, then “Add to Home Screen”.',
    'actions.attach': 'Send image', 'chat.image': '[Image]',
    'notice.imageType': 'Only PNG / JPG images are supported', 'notice.imageSize': 'Image must be under 10 MB', 'notice.imageFailed': 'Image failed to send, please retry',
    'chat.empty': 'Select a conversation', 'chat.placeholder': 'Write a message…', 'chat.unassigned': 'Waiting for an agent',
    'chat.searchPlaceholder': 'Search in this conversation', 'chat.searchNoMatch': 'No matches',
    'chat.assigned': 'Handled by {name}', 'chat.waiting': 'Queued · {n} ahead', 'chat.closed': 'Conversation closed',
    'chat.noConversations': 'No conversations yet', 'chat.visitor': 'Visitor', 'chat.online': 'online', 'chat.offline': 'offline',
    'chat.visitorOnline': 'Visitor online', 'chat.visitorOffline': 'Visitor offline',
    'chat.selectAgent': 'Transfer to…', 'empty.messages': 'No messages',
    'nav.agents': 'Agents', 'nav.queue': 'Queue', 'search.placeholder': 'Search visitors',
    'tabs.mine': 'Mine', 'tabs.active': 'Active', 'tabs.queued': 'Queued', 'tabs.closed': 'Closed',
    'conv.open': 'Open', 'conv.queued': 'Queued', 'conv.closed': 'Closed',
    'detail.visitorId': 'Visitor ID', 'detail.status': 'Status', 'detail.agent': 'Agent', 'detail.opened': 'Opened', 'detail.lastActive': 'Last active', 'detail.visitorStatus': 'Visitor status', 'detail.ip': 'IP address', 'visitorIp.title': 'Visitor IP', 'visitorIp.toggle': 'Show IP', 'visitorIp.hint': 'When off, the console hides the visitor IP in conversation details and profiles.',
    'upload.title': 'File uploads', 'upload.toggle': 'Allow uploads', 'upload.hint': 'When off, visitors cannot send pictures: the server refuses the upload while the widget keeps showing its attach button.',
    'settings.sec.tickets': 'Ticket system', 'settings.sec.ticketsHint': 'Control whether the ticket module is switched on for this site. Off by default.',
    'settings.sec.emergency': 'Desk emergency', 'settings.sec.emergencyHint': 'Emergency intake controls for the agent desk.',
    'settings.sec.access': 'Access control', 'settings.sec.accessHint': 'Restrict which networks can open the company console.',
    'acl.title': 'Console IP allowlist', 'acl.toggle': 'Restrict the console by IP',
    'acl.hint': 'When on, only the addresses below may reach the company console — the login, the agent and admin APIs and the console page. Visitor chats are never affected.',
    'acl.listLabel': 'Allowed addresses', 'acl.listPh': 'One per line: an IP or a network block such as 203.0.113.7 or 203.0.113.0/24',
    'acl.loopbackNote': 'Loopback (127.0.0.1 / ::1) is always allowed, so an operator can sign in from the server to recover.',
    'acl.errEmpty': 'Add at least one allowed address',
    'emerg.moduleTitle': 'One-click end all chats + pause intake', 'emerg.toggle': 'Enable this feature',
    'emerg.hint': 'When on, a “End all chats” button appears next to the top-bar status: one click ends every active and queued conversation and pauses new visitors from starting a chat. When off, the button is hidden; if intake is currently paused, switching it off also resumes intake automatically.',
    'ticket.moduleTitle': 'Helpdesk tickets', 'ticket.toggle': 'Enable tickets',
    'ticket.hint': 'When off, the console hides the Tickets entry and the chat page no longer offers “Create ticket”.',
    'status.online': 'Online', 'status.busy': 'Busy', 'status.offline': 'Offline',
    'stats.queued': 'Queued', 'stats.open': 'Active', 'stats.online': 'Online', 'stats.busy': 'Busy',
    'stats.offline': 'Offline', 'stats.visitors': 'Visitors',
    'agent.load': '{n} chats', 'queue.empty': 'Nobody waiting',
    'notice.newMessage': 'New message from {name}', 'notice.transferred': 'Transferred to {name}',
    'notice.closed': 'Conversation closed', 'notice.claimed': 'Claimed {name}', 'notice.assigned': 'Assigned to {name}', 'notice.failed': 'Action failed: {msg}',
    'notice.saved': 'Settings saved',
    'sys.queued': 'Visitor joined the queue', 'sys.assigned': 'An agent joined', 'sys.transferred': 'Conversation transferred',
    'sys.closed': 'Conversation closed', 'sys.agent_offline': 'Agent went offline, back to queue',
    'sys.queue_timeout': 'Conversation closed automatically after waiting too long',
    'sys.idle_timeout': 'Conversation closed automatically after being idle',
    'nav.faq': 'Visitor quick answers', 'faq.hint': 'Up to 24 entries. Leave "Follows" empty for a top-level question; point it at another row and this one is only offered after that answer.',
    'faq.question': 'Question', 'faq.answer': 'Answer', 'faq.parent': 'Follows', 'faq.parentRoot': '— Top level',
    'faq.flowTitle': 'Visitor flow', 'faq.flowHint': 'Visitors see one question at a time, in this order.', 'faq.flowEmpty': 'No questions yet — add one below.',
    'faq.save': 'Save configuration', 'faq.add': 'Add question',
    'canned.title': 'Canned replies', 'canned.hint': 'Reusable response templates agents can drop into the composer with one click.',
    'canned.add': 'Add reply', 'canned.titleCol': 'Title', 'canned.contentCol': 'Content',
    'canned.save': 'Save', 'canned.delete': 'Delete', 'canned.empty': 'No canned replies yet. Add one from the top-right.',
    'canned.pickerEmpty': 'No canned replies', 'canned.toggle': 'Insert canned reply',
    'canned.autoReply': 'Keyword auto-reply', 'canned.keywordsCol': 'Keywords', 'canned.keywordsPh': 'Comma-separated keywords',
    'tk.title': 'Tickets', 'tk.new': 'New ticket', 'tk.newSubject': 'Untitled ticket', 'tk.mine': 'Assigned to me',
    'tk.searchPh': 'Search tickets', 'tk.selectOne': 'Select a ticket to see its details.', 'tk.empty': 'No tickets yet.', 'tk.noActivity': 'No activity yet.',
    'tk.thread': 'Activity', 'tk.subjectPh': 'Ticket subject', 'tk.status': 'Status', 'tk.priority': 'Priority',
    'tk.assignee': 'Assignee', 'tk.category': 'Category', 'tk.categoryPh': 'e.g. Refund, Bug',
    'tk.replyPh': 'Write a reply or an internal note…', 'tk.internal': 'Internal note', 'tk.internalTag': 'Internal', 'tk.send': 'Add', 'tk.delete': 'Delete',
    'tk.fromChat': 'Create ticket', 'tk.createdFromChat': 'Ticket created', 'tk.filterAll': 'All', 'tk.unassigned': 'Unassigned', 'tk.system': 'System',
    'tk.created': 'Created', 'tk.updated': 'Updated', 'tk.visitor': 'Visitor', 'tk.creator': 'Created by', 'tk.conversation': 'From chat', 'tk.resolved': 'Resolved',
    'tk.status.new': 'New', 'tk.status.open': 'Open', 'tk.status.pending': 'Pending', 'tk.status.resolved': 'Resolved', 'tk.status.closed': 'Closed',
    'tk.priority.low': 'Low', 'tk.priority.normal': 'Normal', 'tk.priority.high': 'High', 'tk.priority.urgent': 'Urgent',
    'ld.title': 'Leads', 'ld.mine': 'Assigned to me', 'ld.searchPh': 'Search leads',
    'ld.selectOne': 'Select a lead to see its details.', 'ld.empty': 'No leads yet.', 'ld.noActivity': 'No activity yet.', 'ld.delete': 'Delete',
    'ld.status': 'Status', 'ld.grade': 'Grade', 'ld.owner': 'Owner', 'ld.unassigned': 'Unassigned', 'ld.timeline': 'Activity',
    'ld.score': 'Score', 'ld.channel': 'Channel', 'ld.email': 'Email', 'ld.phone': 'Phone', 'ld.company': 'Company',
    'ld.message': 'Need', 'ld.source': 'Attribution', 'ld.fields': 'Details', 'ld.created': 'Created', 'ld.updated': 'Updated',
    'ld.visitor': 'Visitor', 'ld.conversation': 'From chat', 'ld.filterAll': 'All',
    'ld.status.new': 'New', 'ld.status.contacted': 'Contacted', 'ld.status.qualified': 'Qualified', 'ld.status.won': 'Won', 'ld.status.lost': 'Lost',
    'ld.grade.A': 'Grade A', 'ld.grade.B': 'Grade B', 'ld.grade.C': 'Grade C', 'ld.grade.D': 'Grade D',
    'ld.event.captured': 'Captured', 'ld.event.merged': 'Merged', 'ld.event.status': 'Status changed', 'ld.event.grade': 'Grade changed', 'ld.event.owner': 'Owner changed', 'ld.event.ticket': 'Ticket opened',
    'settings.sec.leads': 'Lead pipeline', 'settings.sec.leadsHint': 'Configure the visitor capture form and the qualification rules; changes apply immediately.',
    'lead.captureTitle': 'Pre-chat form', 'lead.captureHint': 'Visitors fill in the form before chatting; the contact details they leave become a lead.',
    'lead.enabled': 'Enable lead capture', 'lead.formTitle': 'Form title', 'lead.formIntro': 'Form intro',
    'lead.fieldsTitle': 'Form fields', 'lead.fieldsAdd': 'Add field', 'lead.col.label': 'Label', 'lead.col.key': 'Key', 'lead.col.type': 'Type', 'lead.col.required': 'Required', 'lead.col.enabled': 'Enabled', 'lead.col.options': 'Options (comma separated)',
    'lead.type.text': 'Text', 'lead.type.email': 'Email', 'lead.type.phone': 'Phone', 'lead.type.company': 'Company', 'lead.type.textarea': 'Textarea', 'lead.type.select': 'Select',
    'lead.rulesTitle': 'Qualification rules', 'lead.rulesHint': 'Matching rules add up; the total decides the lead grade.', 'lead.rulesAdd': 'Add rule',
    'lead.col.ruleLabel': 'Rule', 'lead.col.field': 'Field', 'lead.col.operator': 'Match', 'lead.col.value': 'Value', 'lead.col.points': 'Points',
    'lead.op.contains': 'contains', 'lead.op.equals': 'equals', 'lead.op.not_empty': 'is set',
    'lead.thresholdTitle': 'Grade thresholds', 'lead.thresholdHint': 'A total at or above a threshold earns that grade; keep A ≥ B ≥ C.', 'lead.thresholdA': 'Grade A threshold', 'lead.thresholdB': 'Grade B threshold', 'lead.thresholdC': 'Grade C threshold',
    'lead.autoTicketTitle': 'Automatic ticket', 'lead.autoTicketEnable': 'Open a ticket when a lead reaches the configured grade', 'lead.autoTicketGrade': 'Trigger grade', 'lead.autoTicketNone': 'Disabled',
    'lead.save': 'Save configuration',
    'settings.title': 'Site configuration', 'settings.hint': 'Manage visitor quick answers and the console navigation in one place.',
    'settings.navTitle': 'Groups',
    'settings.sec.visitor': 'Visitor experience', 'settings.sec.visitorHint': 'Everything a visitor sees and hears when a chat opens: greeting, interface language, and the quick-answer flow.',
    'settings.sec.agents': 'Agent efficiency', 'settings.sec.agentsHint': 'The tools agents use while replying: canned replies and console navigation entries.',
    'settings.sec.team': 'Team & access', 'settings.sec.teamHint': 'Open seats for your team and assign their roles.',
    'settings.sec.channels': 'Channels', 'settings.sec.channelsHint': 'Connect email and SMS so visitors can reach you on more channels.',
    'ch.emailTitle': 'Email channel', 'ch.emailEnable': 'Enable email channel',
    'ch.emailHint': 'When on, agent replies are sent to visitors straight from the mailbox configured here.',
    'ch.fromName': 'Sender name', 'ch.fromAddress': 'From address',
    'ch.smtpHost': 'SMTP host', 'ch.smtpPort': 'SMTP port', 'ch.smtpUser': 'SMTP user', 'ch.smtpPassword': 'SMTP password',
    'ch.smtpMode': 'Encryption', 'ch.mode.starttls': 'STARTTLS', 'ch.mode.tls': 'TLS', 'ch.mode.plain': 'None',
    'ch.imapEnable': 'Receive visitor mail (IMAP polling)', 'ch.imapHost': 'IMAP host', 'ch.imapPort': 'IMAP port', 'ch.imapUser': 'IMAP user', 'ch.imapPassword': 'IMAP password',
    'ch.smsTitle': 'SMS channel', 'ch.smsEnable': 'Enable SMS channel',
    'ch.smsHint': 'When on, agent replies are sent to visitors by SMS through the provider you pick.',
    'ch.provider': 'Provider', 'ch.webhookSecret': 'Webhook secret',
    'ch.accountSid': 'Account SID', 'ch.authToken': 'Auth token', 'ch.fromNumber': 'From number',
    'ch.accessKeyId': 'AccessKey ID', 'ch.accessKeySecret': 'AccessKey secret', 'ch.signName': 'Sign name', 'ch.templateCode': 'Template code',
    'ch.inboundUrl': 'Inbound SMS webhook URL', 'ch.secretSaved': 'Saved, leave blank to keep unchanged',
    'ch.state.off': 'Off', 'ch.state.unset': 'Incomplete', 'ch.state.ok': 'Healthy', 'ch.state.error': 'Error', 'ch.save': 'Save channel settings',
    'db.title': 'Dedicated database', 'db.hint': 'Point this company at its own PostgreSQL or MySQL database. The built-in SQLite file is used until one is configured.',
    'db.statusTitle': 'Connection status', 'db.retest': 'Re-test',
    'db.formTitle': 'Your database', 'db.formHint': 'The platform only reaches hosts on its allowlist. Passwords are stored encrypted and never shown again.',
    'db.disabled': 'Self-service database configuration is turned off by the platform, so this page is read-only. Ask the TextAI platform operator to grant your company access.',
    'db.driver': 'Engine', 'db.host': 'Host', 'db.port': 'Port', 'db.name': 'Database', 'db.user': 'User', 'db.password': 'Password', 'db.sslmode': 'SSL mode', 'db.migrate': 'Existing data',
    'db.migrateNone': 'Switch only (target must be ready)', 'db.migrateSchema': 'Create schema, no data', 'db.migrateCopy': 'Create schema and copy local data',
    'db.test': 'Test connection', 'db.save': 'Save and switch', 'db.clear': 'Revert to local',
    'db.state.sqlite': 'Local file', 'db.state.online': 'Dedicated · online', 'db.state.degraded': 'Dedicated · degraded', 'db.state.down': 'Dedicated · unavailable',
    'db.banner': 'The database is unreachable; messages may not be sent or received. Check the database settings or contact the platform.',
    'db.viewSettings': 'Database settings',
    'db.testOk': 'Connection succeeded', 'db.saved': 'Saved and switched', 'db.cleared': 'Reverted to the local database',
    'db.copyWarnTitle': 'Copy local data?', 'db.copyWarn': 'The current local data will be copied into the target database. The target must be empty; do not write during the copy.',
    'db.clearTitle': 'Revert to local file?', 'db.clearWarn': 'The company switches back to its built-in SQLite file. Data written to the dedicated database stays there and is not copied back.',
    'greeting.title': 'Welcome message', 'greeting.hint': 'The first message an agent sends when a visitor opens a new chat. Leave empty to use the visitor\u2019s language default.',
    'greeting.placeholder': 'e.g. Hi! How can I help you today?',
    'locale.title': 'Widget language', 'locale.hint': 'Language shown to visitors. "Auto" follows each visitor\'s browser language.',
    'locale.auto': 'Auto (browser)',
    'seats.title': 'Agent seats', 'seats.hint': 'Open extra seats for your team; visitors are routed to whoever is online.',
    'seats.name': 'Display name', 'seats.username': 'Username', 'seats.password': 'Password', 'seats.role': 'Role',
    'seats.status': 'Status', 'seats.max': 'Max concurrent', 'seats.create': 'Create seat', 'seats.online': 'Online',
    'seats.created': 'Seat created', 'seats.errUsername': 'Username needs at least 3 characters', 'seats.errPassword': 'Password needs at least 8 characters',
    'nav.title': 'Console navigation', 'nav.hint': 'Up to 8 entries for the top bar. Inbox and site config are built-in views and are always kept.',
    'nav.label': 'Label', 'nav.target': 'Target', 'nav.add': 'Add entry',
    'nav.inbox': 'Inbox', 'nav.settings': 'Site config', 'nav.marketplace': 'Marketplace',
    'market.title': 'Marketplace',
    'market.hint': 'Browse Plugins, Skills and MCP extensions. Preview only — installing and configuring are not enabled yet.',
    'market.tab.plugins': 'Plugins', 'market.tab.skills': 'Skills', 'market.tab.mcp': 'MCP',
    'market.install': 'Install', 'market.soon': 'Coming soon',
    'nav.dashboard': 'Live overview', 'nav.reports': 'Reports', 'nav.audit': 'Audit log', 'nav.knowledge': 'Knowledge',
    'ms.nav': 'Search', 'ms.title': 'Message search', 'ms.hint': 'Fuzzy-search the messages exchanged between visitors and agents. Click a result to jump to its conversation.',
    'ms.placeholder': 'Search message text', 'ms.empty': 'No matching messages', 'ms.noQuery': 'Type a keyword to start searching.',
    'ms.count': '{n} results', 'ms.visitor': 'Visitor', 'ms.agent': 'Agent',
    'dash.title': 'Live overview', 'dash.hint': 'Live view of the queue, conversations and agents. Refreshes every 15 seconds.',
    'dash.active': 'Active', 'dash.waiting': 'Queued', 'dash.online': 'Online', 'dash.busy': 'Busy',
    'dash.offline': 'Offline', 'dash.visitors': 'Visitors', 'dash.empty': 'No data yet', 'dash.noqueue': 'Nobody waiting',
    'dash.window': 'Last 30 days', 'dash.volume': 'Daily conversations', 'dash.perf': 'Agent performance', 'dash.peak': 'Peak', 'dash.updated': 'updated',
    'rep.title': 'Reports', 'rep.hint': 'Conversations, messages, response time and satisfaction over a date range.',
    'rep.from': 'From', 'rep.to': 'To', 'rep.apply': 'Run report', 'rep.export': 'Export CSV',
    'rep.conversations': 'Conversations', 'rep.closed': 'Closed', 'rep.messages': 'Messages',
    'rep.ratings': 'Ratings', 'rep.avgRating': 'Avg rating', 'rep.avgFirst': 'Avg first reply', 'rep.avgResolution': 'Avg duration',
    'rep.perAgent': 'Per agent', 'rep.agent': 'Agent', 'rep.convs': 'Chats', 'rep.msgs': 'Messages', 'rep.avgResp': 'Avg first reply', 'rep.rating': 'Rating',
    'rep.daily': 'Daily trend', 'rep.none': 'No data in this range',
    'audit.title': 'Audit log', 'audit.hint': 'Privileged back-office actions. Visible to administrators only.',
    'audit.time': 'Time', 'audit.actor': 'Actor', 'audit.action': 'Action', 'audit.target': 'Target', 'audit.detail': 'Detail', 'audit.empty': 'No entries',
    'kb.title': 'Knowledge base', 'kb.new': 'New article', 'kb.search': 'Search articles', 'kb.entries': 'Entries', 'kb.allEntries': 'All entries', 'kb.categories': 'Categories',
    'kb.published': 'Published', 'kb.draft': 'Draft', 'kb.stale': 'Stale',
    'kb.staleOver90': 'Stale 90d+', 'kb.needsReview': 'Needs review', 'kb.zeroHits': 'Zero hits · 7d',
    'kb.articles': 'Articles', 'kb.hits7d': 'Hits 7d', 'kb.selfServeMetric': 'Self-serve', 'kb.stale90': 'Stale 90d+',
    'kb.sessions': 'Sessions', 'kb.selfServed': 'Self-served', 'kb.escalated': 'Escalated', 'kb.resolvedByAgent': 'Resolved by agent',
    'kb.byCategory': 'Self-serve by category', 'kb.byCategoryNote': 'hits, last 7 days · sample data',
    'kb.all': 'All', 'kb.colTitle': 'Title', 'kb.colCategory': 'Category', 'kb.colStatus': 'Status', 'kb.colHits': 'Hits 7d', 'kb.colSelf': 'Self-served', 'kb.colCsat': 'CSAT', 'kb.colUpdated': 'Updated',
    'kb.empty': 'No articles match this filter.',
    'kb.lede': 'Answers that resolve questions before an agent is needed. <b>3,056</b> self-served sessions in the last 7 days — <b>63.4%</b> of everything that reached the queue.',
    'profile.title': 'Visitor profile', 'profile.channel': 'Channel', 'profile.firstSeen': 'First seen', 'profile.lastSeen': 'Last seen',
    'profile.convs': 'Conversations', 'profile.msgs': 'Messages', 'profile.rating': 'Last rating', 'profile.none': 'None',
    'profile.note': 'Note', 'profile.notePlaceholder': 'Internal note, hidden from the visitor', 'profile.noteSave': 'Save',
    'profile.noteSaved': 'Note saved', 'profile.noteUpdated': 'Updated by {by} · {time}',
    'channel.web': 'Web', 'channel.email': 'Email', 'channel.whatsapp': 'WhatsApp', 'channel.wechat': 'WeChat', 'channel.app': 'App',
    'rating.none': 'Not rated',
    'seats.edit': 'Edit', 'seats.changepw': 'Reset password', 'seats.delete': 'Delete', 'seats.save': 'Save', 'seats.cancel': 'Cancel',
    'seats.updated': 'Seat updated', 'seats.deleted': 'Seat deleted', 'seats.pwUpdated': 'Password reset',
    'seats.confirmDelete': 'Delete this agent?', 'seats.newPassword': 'New password (min 8 characters)',
    'sec.kicker': 'Account security', 'sec.open': 'Account security', 'sec.title': 'Bind Google Authenticator',
    'sec.scanHint': 'Scan the QR code with Google Authenticator or a compatible app, then enter the 6-digit code it shows to finish.',
    'sec.secret': 'Secret key', 'sec.code': 'Verification code', 'sec.enable': 'Confirm', 'sec.errCode': 'Enter the 6-digit code',
    'sec.enabled': 'Google Authenticator bound. The next sign-in will ask for a code.', 'sec.disableTitle': 'Unbind Google Authenticator',
    'sec.disableHint': 'Unbinding returns this account to the arithmetic captcha. Enter your password to confirm.', 'sec.disable': 'Unbind',
    'sec.disabled': 'Google Authenticator unbound', 'sec.bound': 'Bound', 'sec.boundHint': 'This account has bound Google Authenticator',
    'sec.reset': 'Reset code', 'sec.resetTitle': 'Reset Google Authenticator',
    'sec.resetHint': 'Resetting returns this agent to the arithmetic captcha and clears their authenticator binding.', 'sec.resetDone': 'Authenticator reset for this account',
    'seats.delTitle': 'Remove seat', 'seats.removeAfter': 'After removal', 'seats.removeNoLogin': 'Cannot sign in', 'seats.removeKeep': 'history and messages kept',
    'stop.button': 'End all chats', 'stop.resume': 'Resume intake', 'stop.pausedBadge': 'Intake paused',
    'stop.confirmTitle': 'End all conversations', 'stop.confirmBody': 'This immediately ends every open and queued conversation and pauses new arrivals, who will see the conversation has ended. This cannot be undone.', 'stop.confirmOk': 'End all',
    'stop.done': 'Intake paused — ended {n} conversations', 'stop.resumed': 'Intake resumed', 'stop.failed': 'Action failed: {msg}',
    'dlg.close': 'Close', 'dlg.cancel': 'Cancel',
    'action.up': 'Move up', 'action.down': 'Move down', 'action.remove': 'Remove'
  },
  ja: {
    'login.subtitle': 'リアルタイムサポートコンソール', 'login.company': '会社名', 'login.username': 'ユーザー名', 'login.password': 'パスワード', 'login.submit': 'ログイン',
    'login.captcha': '認証コード', 'login.captchaPlaceholder': '解答', 'login.captchaRefresh': 'クリックで更新', 'login.superseded': 'このアカウントは別の場所でログインしました',
    'login.totp': 'Google 認証コード', 'login.totpPlaceholder': '6桁のコード',
    'actions.logout': 'ログアウト', 'actions.claim': '応答する', 'actions.close': '終了', 'actions.send': '送信', 'actions.transfer': '転送', 'actions.assign': '割り当て', 'actions.recall': '取り消し',
    'install.action': 'アプリをインストール', 'install.hintIos': '共有 →「ホーム画面に追加」を選びます。',
    'actions.attach': '画像を送信', 'chat.image': '[画像]',
    'notice.imageType': 'PNG / JPG のみ対応しています', 'notice.imageSize': '画像は 10MB 未満にしてください', 'notice.imageFailed': '画像の送信に失敗しました。もう一度お試しください',
    'chat.empty': '会話を選択してください', 'chat.placeholder': 'メッセージを入力…', 'chat.unassigned': '担当者待ち',
    'chat.searchPlaceholder': 'この会話内を検索', 'chat.searchNoMatch': '一致なし',
    'chat.assigned': '{name} が対応中', 'chat.waiting': '待機中 · 先に {n} 名', 'chat.closed': '会話は終了しました',
    'chat.noConversations': '会話はありません', 'chat.visitor': '訪問者', 'chat.online': 'オンライン', 'chat.offline': 'オフライン',
    'chat.visitorOnline': '訪問者オンライン', 'chat.visitorOffline': '訪問者オフライン',
    'chat.selectAgent': '転送先を選択', 'empty.messages': 'メッセージなし',
    'nav.agents': '担当者', 'nav.queue': '待機', 'search.placeholder': '訪問者を検索',
    'tabs.mine': '自分', 'tabs.active': '対応中', 'tabs.queued': '待機中', 'tabs.closed': '終了',
    'conv.open': '対応中', 'conv.queued': '待機中', 'conv.closed': '終了',
    'detail.visitorId': '訪問者 ID', 'detail.status': 'ステータス', 'detail.agent': '担当者', 'detail.opened': '開始', 'detail.lastActive': '最終活動', 'detail.visitorStatus': '訪問者ステータス', 'detail.ip': 'IP アドレス', 'visitorIp.title': '訪問者 IP', 'visitorIp.toggle': 'IP を表示', 'visitorIp.hint': 'オフにすると、管理画面の会話詳細と訪問者プロフィールに IP アドレスを表示しません。',
    'upload.title': 'ファイルアップロード', 'upload.toggle': 'アップロードを許可', 'upload.hint': 'オフにすると、訪問者は画像を送信できません。サーバーがアップロードを拒否し、ウィジェットには添付ボタンが残ります。',
    'settings.sec.tickets': 'チケットシステム', 'settings.sec.ticketsHint': 'このサイトでチケットモジュールを有効にするかを設定します。既定はオフです。',
    'settings.sec.emergency': '応急対応', 'settings.sec.emergencyHint': 'オペレーターデスクの応急対応制御。',
    'settings.sec.access': 'アクセス制御', 'settings.sec.accessHint': 'どのネットワークから会社コンソールを開けるかを制限します。',
    'acl.title': 'コンソール IP 許可リスト', 'acl.toggle': 'IP でコンソールを制限',
    'acl.hint': 'オンにすると、以下に列挙したアドレスのみが会社コンソール（ログイン、オペレーター／管理 API、コンソール画面）にアクセスできます。訪問者とのチャットには影響しません。',
    'acl.listLabel': '許可するアドレス', 'acl.listPh': '1 行に 1 件。単一 IP または 203.0.113.0/24 のようなネットワーク',
    'acl.loopbackNote': 'ループバック (127.0.0.1 / ::1) は常に許可されるため、サーバーからサインインして復旧できます。',
    'acl.errEmpty': '許可するアドレスを 1 件以上入力してください',
    'emerg.moduleTitle': 'すべてのチャットを一括終了 + 受付停止', 'emerg.toggle': 'この機能を有効化',
    'emerg.hint': 'オンにすると、上部バーに「すべてのチャットを終了」ボタンが表示されます。ワンクリックで対応中・待機中のすべての会話を終了し、新規受付を停止します。オフにするとボタンは非表示になり、受付停止中の場合は自動的に受付を再開します。',
    'ticket.moduleTitle': 'サポートチケット', 'ticket.toggle': 'チケットを有効化',
    'ticket.hint': 'オフにすると、管理画面の「チケット」入口とチャットの「チケット作成」を非表示にします。',
    'status.online': 'オンライン', 'status.busy': '対応中', 'status.offline': 'オフライン',
    'stats.queued': '待機', 'stats.open': '対応中', 'stats.online': 'オンライン', 'stats.busy': '多忙',
    'stats.offline': 'オフライン', 'stats.visitors': '訪問者',
    'agent.load': '{n} 件', 'queue.empty': '待機なし',
    'notice.newMessage': '{name} から新着メッセージ', 'notice.transferred': '{name} に転送しました',
    'notice.closed': '会話を終了しました', 'notice.claimed': '{name} を引き受けました', 'notice.assigned': '{name} に割り当てました', 'notice.failed': '失敗：{msg}',
    'sys.queued': '訪問者が待機列に追加されました', 'sys.assigned': '担当者が参加しました', 'sys.transferred': '転送されました',
    'sys.closed': '会話が終了しました', 'sys.agent_offline': '担当者がオフラインになり再待機',
    'sys.queue_timeout': '待機が長すぎたため、会話は自動的に終了しました',
    'sys.idle_timeout': '応答が一定時間なかったため、会話は自動的に終了しました',
    'nav.faq': 'よくある質問', 'faq.hint': '最大 24 件。「親質問」を空にすると最上位、他の行を指定するとその回答後にのみ表示されます。',
    'faq.question': '質問', 'faq.answer': '回答', 'faq.parent': '親質問', 'faq.parentRoot': '— 最上位',
    'faq.flowTitle': '訪問者の流れ', 'faq.flowHint': '訪問者には一度に 1 つの質問だけが、この順で表示されます。', 'faq.flowEmpty': 'まだ質問がありません。下で追加してください。',
    'faq.save': '設定を保存', 'faq.add': '質問を追加',
    'canned.title': '定型文', 'canned.hint': 'オペレーターがメッセージ欄にワンクリックで挿入できる定型テンプレートです。',
    'canned.add': '定型文を追加', 'canned.titleCol': 'タイトル', 'canned.contentCol': '内容',
    'canned.save': '保存', 'canned.delete': '削除', 'canned.empty': '定型文がありません。右上から追加してください。',
    'canned.pickerEmpty': '定型文がありません', 'canned.toggle': '定型文を挿入',
    'canned.autoReply': 'キーワード自動応答', 'canned.keywordsCol': 'キーワード', 'canned.keywordsPh': 'カンマ区切りで複数指定',
    'tk.title': 'チケット', 'tk.new': '新規チケット', 'tk.newSubject': '無題のチケット', 'tk.mine': '自分に割り当て',
    'tk.searchPh': 'チケットを検索', 'tk.selectOne': '左のチケットを選択すると詳細が表示されます。', 'tk.empty': 'チケットはまだありません。', 'tk.noActivity': 'まだ動きはありません。',
    'tk.thread': '履歴', 'tk.subjectPh': 'チケット件名', 'tk.status': 'ステータス', 'tk.priority': '優先度',
    'tk.assignee': '担当者', 'tk.category': 'カテゴリ', 'tk.categoryPh': '例：返金、不具合',
    'tk.replyPh': '返信または内部メモを入力…', 'tk.internal': '内部メモ', 'tk.internalTag': '内部', 'tk.send': '追加', 'tk.delete': '削除',
    'tk.fromChat': 'チケット化', 'tk.createdFromChat': 'チケットを作成しました', 'tk.filterAll': 'すべて', 'tk.unassigned': '未割り当て', 'tk.system': 'システム',
    'tk.created': '作成', 'tk.updated': '更新', 'tk.visitor': '訪問者', 'tk.creator': '作成者', 'tk.conversation': '元の会話', 'tk.resolved': '解決',
    'tk.status.new': '新規', 'tk.status.open': '対応中', 'tk.status.pending': '保留', 'tk.status.resolved': '解決済み', 'tk.status.closed': 'クローズ',
    'tk.priority.low': '低', 'tk.priority.normal': '通常', 'tk.priority.high': '高', 'tk.priority.urgent': '緊急',
    'ld.title': 'リード', 'ld.mine': '自分に割り当て', 'ld.searchPh': 'リードを検索',
    'ld.selectOne': '左側のリードを選択すると詳細が表示されます。', 'ld.empty': 'リードはまだありません。', 'ld.noActivity': 'まだ動きはありません。', 'ld.delete': '削除',
    'ld.status': 'ステータス', 'ld.grade': 'ランク', 'ld.owner': '担当者', 'ld.unassigned': '未割り当て', 'ld.timeline': '動き',
    'ld.score': 'スコア', 'ld.channel': '流入元', 'ld.email': 'メール', 'ld.phone': '電話', 'ld.company': '会社',
    'ld.message': '要望', 'ld.source': 'アトリビューション', 'ld.fields': 'その他', 'ld.created': '作成', 'ld.updated': '更新',
    'ld.visitor': '訪問者', 'ld.conversation': '元の会話', 'ld.filterAll': 'すべて',
    'ld.status.new': '新規', 'ld.status.contacted': '連絡済み', 'ld.status.qualified': '有望', 'ld.status.won': '成約', 'ld.status.lost': '失注',
    'ld.grade.A': 'A ランク', 'ld.grade.B': 'B ランク', 'ld.grade.C': 'C ランク', 'ld.grade.D': 'D ランク',
    'ld.event.captured': '獲得', 'ld.event.merged': '重複統合', 'ld.event.status': 'ステータス変更', 'ld.event.grade': 'ランク変更', 'ld.event.owner': '担当変更', 'ld.event.ticket': 'チケット作成',
    'settings.sec.leads': 'リード管理', 'settings.sec.leadsHint': '訪問者の事前入力フォームとリードの評価ルールを設定します。保存するとすぐに反映されます。',
    'lead.captureTitle': '事前入力フォーム', 'lead.captureHint': '訪問者はチャット前にフォームへ記入します。入力された連絡先がリードになります。',
    'lead.enabled': 'リード獲得を有効化', 'lead.formTitle': 'フォームのタイトル', 'lead.formIntro': 'フォームの説明',
    'lead.fieldsTitle': 'フォーム項目', 'lead.fieldsAdd': '項目を追加', 'lead.col.label': 'ラベル', 'lead.col.key': 'キー', 'lead.col.type': '種類', 'lead.col.required': '必須', 'lead.col.enabled': '有効', 'lead.col.options': '選択肢（カンマ区切り）',
    'lead.type.text': 'テキスト', 'lead.type.email': 'メール', 'lead.type.phone': '電話', 'lead.type.company': '会社', 'lead.type.textarea': '複数行', 'lead.type.select': 'プルダウン',
    'lead.rulesTitle': '評価ルール', 'lead.rulesHint': '条件に一致したルールの得点を合計し、その合計でランクを決めます。', 'lead.rulesAdd': 'ルールを追加',
    'lead.col.ruleLabel': 'ルール名', 'lead.col.field': '項目', 'lead.col.operator': '条件', 'lead.col.value': '値', 'lead.col.points': '得点',
    'lead.op.contains': '含む', 'lead.op.equals': '等しい', 'lead.op.not_empty': '入力あり',
    'lead.thresholdTitle': 'ランクのしきい値', 'lead.thresholdHint': '合計がしきい値以上でそのランクになります。A ≥ B ≥ C を保ってください。', 'lead.thresholdA': 'A ランクのしきい値', 'lead.thresholdB': 'B ランクのしきい値', 'lead.thresholdC': 'C ランクのしきい値',
    'lead.autoTicketTitle': 'チケット自動発行', 'lead.autoTicketEnable': '設定したランクに達したリードでチケットを自動作成します', 'lead.autoTicketGrade': '発行ランク', 'lead.autoTicketNone': '無効',
    'lead.save': '設定を保存',
    'settings.title': 'サイト設定', 'settings.hint': '訪問者向けのクイック回答とコンソールのナビゲーションをまとめて管理します。',
    'settings.navTitle': '設定グループ',
    'settings.sec.visitor': '訪問者体験', 'settings.sec.visitorHint': '訪問者がチャットを開いたときに見聞きするすべて：挨拶、表示言語、クイック回答の流れ。',
    'settings.sec.agents': '担当者の効率化', 'settings.sec.agentsHint': '担当者が応対時に使うツール：定型文とコンソールのナビゲーション項目。',
    'settings.sec.team': 'チームと権限', 'settings.sec.teamHint': 'チームの席を追加し、役割を割り当てます。',
    'settings.sec.channels': 'チャネル', 'settings.sec.channelsHint': 'メールと SMS を接続し、より多くのチャネルで訪問者からの連絡を受けられます。',
    'ch.emailTitle': 'メールチャネル', 'ch.emailEnable': 'メールチャネルを有効化',
    'ch.emailHint': 'オンにすると、オペレーターの返信はここで設定したメールボックスから直接訪問者へ送信されます。',
    'ch.fromName': '差出人名', 'ch.fromAddress': '差出人アドレス',
    'ch.smtpHost': 'SMTP ホスト', 'ch.smtpPort': 'SMTP ポート', 'ch.smtpUser': 'SMTP ユーザー', 'ch.smtpPassword': 'SMTP パスワード',
    'ch.smtpMode': '暗号化', 'ch.mode.starttls': 'STARTTLS', 'ch.mode.tls': 'TLS', 'ch.mode.plain': 'なし',
    'ch.imapEnable': '訪問者のメールを受信（IMAP ポーリング）', 'ch.imapHost': 'IMAP ホスト', 'ch.imapPort': 'IMAP ポート', 'ch.imapUser': 'IMAP ユーザー', 'ch.imapPassword': 'IMAP パスワード',
    'ch.smsTitle': 'SMS チャネル', 'ch.smsEnable': 'SMS チャネルを有効化',
    'ch.smsHint': 'オンにすると、オペレーターの返信は選択したプロバイダー経由で SMS として送信されます。',
    'ch.provider': 'プロバイダー', 'ch.webhookSecret': 'Webhook シークレット',
    'ch.accountSid': 'Account SID', 'ch.authToken': 'Auth Token', 'ch.fromNumber': '送信元番号',
    'ch.accessKeyId': 'AccessKey ID', 'ch.accessKeySecret': 'AccessKey Secret', 'ch.signName': 'SMS 署名', 'ch.templateCode': 'テンプレートコード',
    'ch.inboundUrl': '受信 SMS の Webhook URL', 'ch.secretSaved': '保存済み — 空欄は変更なし',
    'ch.state.off': '停止中', 'ch.state.unset': '未設定', 'ch.state.ok': '正常', 'ch.state.error': 'エラー', 'ch.save': 'チャネル設定を保存',
    'greeting.title': '挨拶メッセージ', 'greeting.hint': '訪問者が初めてチャットを開いたとき、担当者から最初に送信されるメッセージです。空欄の場合は訪問者の言語の既定値を使用します。',
    'greeting.placeholder': '例：こんにちは。ご用件をお聞かせください。',
    'locale.title': 'ウィジェットの言語', 'locale.hint': '訪問者に表示される言語です。「自動」は各訪問者のブラウザ言語に従います。',
    'locale.auto': '自動（ブラウザ）',
    'seats.title': '担当席', 'seats.hint': 'チーム用に複数の席を追加できます。訪問者はオンラインの担当者へ自動で割り当てられます。',
    'seats.name': '表示名', 'seats.username': 'ログインID', 'seats.password': 'パスワード', 'seats.role': 'ロール',
    'seats.status': '状態', 'seats.max': '同時対応上限', 'seats.create': '席を追加', 'seats.online': 'オンライン',
    'seats.created': '席を作成しました', 'seats.errUsername': 'ログインIDは3文字以上必要です', 'seats.errPassword': 'パスワードは8文字以上必要です',
    'nav.title': 'コンソールナビ', 'nav.hint': '上部バーに最大 8 件まで設定できます。受信トレイとサイト設定は常に保持されます。',
    'nav.label': '表示名', 'nav.target': 'リンク先', 'nav.add': '項目を追加',
    'nav.inbox': '受信トレイ', 'nav.settings': 'サイト設定', 'nav.marketplace': 'マーケットプレイス',
    'market.title': 'マーケットプレイス',
    'market.hint': 'Plugins、Skills、MCP 拡張を閲覧できます。現在はプレビュー版で、インストールと設定は未対応です。',
    'market.tab.plugins': 'プラグイン', 'market.tab.skills': 'スキル', 'market.tab.mcp': 'MCP',
    'market.install': 'インストール', 'market.soon': '近日公開',
    'nav.dashboard': 'リアルタイム概況', 'nav.reports': 'レポート', 'nav.audit': '監査ログ', 'nav.knowledge': 'ナレッジ',
    'ms.nav': 'メッセージ検索', 'ms.title': 'メッセージ検索', 'ms.hint': '訪問者と担当者のやり取りをキーワードで曖昧検索します。結果をクリックすると該当の会話を開きます。',
    'ms.placeholder': 'キーワードでメッセージを検索', 'ms.empty': '一致するメッセージはありません', 'ms.noQuery': 'キーワードを入力して検索を開始してください。',
    'ms.count': '{n} 件の結果', 'ms.visitor': '訪問者', 'ms.agent': '担当者',
    'dash.title': 'リアルタイム概況', 'dash.hint': '待機・会話・担当者の状況をリアルタイム表示します。15 秒ごとに更新。',
    'dash.active': '対応中', 'dash.waiting': '待機中', 'dash.online': 'オンライン', 'dash.busy': '多忙',
    'dash.offline': 'オフライン', 'dash.visitors': '訪問者', 'dash.empty': 'データなし', 'dash.noqueue': '待機なし',
    'dash.window': '直近 30 日', 'dash.volume': '日別会話数', 'dash.perf': '担当者別実績', 'dash.peak': 'ピーク', 'dash.updated': '更新',
    'rep.title': 'レポート', 'rep.hint': '期間ごとの会話・メッセージ・応答時間・満足度を集計します。',
    'rep.from': '開始日', 'rep.to': '終了日', 'rep.apply': '集計', 'rep.export': 'CSV 出力',
    'rep.conversations': '会話数', 'rep.closed': '終了', 'rep.messages': 'メッセージ数',
    'rep.ratings': '評価数', 'rep.avgRating': '平均満足度', 'rep.avgFirst': '平均初回応答', 'rep.avgResolution': '平均対応時間',
    'rep.perAgent': '担当者別', 'rep.agent': '担当者', 'rep.convs': '会話', 'rep.msgs': 'メッセージ', 'rep.avgResp': '平均初回応答', 'rep.rating': '満足度',
    'rep.daily': '日別推移', 'rep.none': 'この期間のデータはありません',
    'audit.title': '監査ログ', 'audit.hint': '管理画面の重要な操作を記録します。管理者のみ閲覧できます。',
    'audit.time': '時刻', 'audit.actor': '実行者', 'audit.action': '操作', 'audit.target': '対象', 'audit.detail': '詳細', 'audit.empty': '記録なし',
    'kb.title': 'ナレッジベース', 'kb.new': '新規記事', 'kb.search': '記事を検索', 'kb.entries': '記事', 'kb.allEntries': 'すべての記事', 'kb.categories': 'カテゴリ',
    'kb.published': '公開', 'kb.draft': '下書き', 'kb.stale': '陳腐化',
    'kb.staleOver90': '陳腐化 90 日+', 'kb.needsReview': '要レビュー', 'kb.zeroHits': 'ヒットなし · 7 日',
    'kb.articles': '記事', 'kb.hits7d': 'ヒット 7 日', 'kb.selfServeMetric': '自己解決', 'kb.stale90': '陳腐化 90 日+',
    'kb.sessions': 'セッション', 'kb.selfServed': '自己解決', 'kb.escalated': 'エスカレーション', 'kb.resolvedByAgent': '担当者が解決',
    'kb.byCategory': 'カテゴリ別の自己解決', 'kb.byCategoryNote': 'ヒット数、直近 7 日 · sample data',
    'kb.all': 'すべて', 'kb.colTitle': 'タイトル', 'kb.colCategory': 'カテゴリ', 'kb.colStatus': 'ステータス', 'kb.colHits': 'ヒット 7 日', 'kb.colSelf': '自己解決', 'kb.colCsat': '満足度', 'kb.colUpdated': '更新',
    'kb.empty': '条件に合う記事がありません。',
    'kb.lede': '担当者の前に疑問を解決する回答。直近 7 日で <b>3,056</b> 件のセッションを自己解決——キューに到達した全体の <b>63.4%</b> です。',
    'profile.title': '訪問者プロフィール', 'profile.channel': 'チャネル', 'profile.firstSeen': '初回訪問', 'profile.lastSeen': '最終訪問',
    'profile.convs': '会話数', 'profile.msgs': 'メッセージ数', 'profile.rating': '最新評価', 'profile.none': 'なし',
    'profile.note': 'メモ', 'profile.notePlaceholder': '内部メモ（訪問者には表示されません）', 'profile.noteSave': '保存',
    'profile.noteSaved': 'メモを保存しました', 'profile.noteUpdated': '{by} が {time} に更新',
    'channel.web': 'Web', 'channel.email': 'メール', 'channel.whatsapp': 'WhatsApp', 'channel.wechat': 'WeChat', 'channel.app': 'App',
    'rating.none': '未評価',
    'seats.edit': '編集', 'seats.changepw': 'パスワード再設定', 'seats.delete': '削除', 'seats.save': '保存', 'seats.cancel': 'キャンセル',
    'seats.updated': '席を更新しました', 'seats.deleted': '席を削除しました', 'seats.pwUpdated': 'パスワードを再設定しました',
    'seats.confirmDelete': 'この担当者を削除しますか？', 'seats.newPassword': '新しいパスワード（8 文字以上）',
    'sec.kicker': 'アカウントセキュリティ', 'sec.open': 'アカウントセキュリティ', 'sec.title': 'Google 認証コードを登録',
    'sec.scanHint': 'Google Authenticator などのアプリで下の QR コードを読み取り、表示される 6 桁のコードを入力してください。',
    'sec.secret': 'シークレット', 'sec.code': '認証コード', 'sec.enable': '登録する', 'sec.errCode': '6 桁のコードを入力してください',
    'sec.enabled': 'Google 認証コードを登録しました。次回ログインでコードを求めます。', 'sec.disableTitle': 'Google 認証コードを解除',
    'sec.disableHint': '解除すると算術キャプチャに戻ります。現在のパスワードを入力してください。', 'sec.disable': '解除',
    'sec.disabled': 'Google 認証コードを解除しました', 'sec.bound': '登録済み', 'sec.boundHint': 'このアカウントは Google 認証コードを登録済みです',
    'sec.reset': 'コードをリセット', 'sec.resetTitle': 'Google 認証コードをリセット',
    'sec.resetHint': 'リセットするとこの担当者は算術キャプチャに戻り、認証アプリの登録が消去されます。', 'sec.resetDone': 'このアカウントの認証コードをリセットしました',
    'seats.delTitle': '席を削除', 'seats.removeAfter': '削除後', 'seats.removeNoLogin': 'ログインできません', 'seats.removeKeep': '履歴とメッセージは保持',
    'stop.button': '全件終了', 'stop.resume': '受付を再開', 'stop.pausedBadge': '受付停止中',
    'stop.confirmTitle': 'すべての会話を終了', 'stop.confirmBody': '進行中と待機中のすべての会話を直ちに終了し、新規受付を停止します。訪問者には会話終了と表示されます。この操作は取り消せません。', 'stop.confirmOk': 'すべて終了',
    'stop.done': '受付を停止し、{n} 件の会話を終了しました', 'stop.resumed': '受付を再開しました', 'stop.failed': '操作に失敗しました：{msg}',
    'dlg.close': '閉じる', 'dlg.cancel': 'キャンセル',
    'action.up': '上へ', 'action.down': '下へ', 'action.remove': '削除'
  },
  ko: {
    'login.subtitle': '실시간 상담 콘솔', 'login.company': '회사명', 'login.username': '아이디', 'login.password': '비밀번호', 'login.submit': '로그인',
    'login.captcha': '인증번호', 'login.captchaPlaceholder': '정답', 'login.captchaRefresh': '클릭하여 새로고침', 'login.superseded': '이 계정은 다른 곳에서 로그인했습니다',
    'login.totp': 'Google 인증 코드', 'login.totpPlaceholder': '6자리 코드',
    'actions.logout': '로그아웃', 'actions.claim': '응대하기', 'actions.close': '종료', 'actions.send': '보내기', 'actions.transfer': '이관', 'actions.assign': '배정', 'actions.recall': '회수',
    'install.action': '앱 설치', 'install.hintIos': '공유 → “홈 화면에 추가”를 선택하세요.',
    'actions.attach': '이미지 보내기', 'chat.image': '[이미지]',
    'notice.imageType': 'PNG / JPG 이미지만 지원합니다', 'notice.imageSize': '이미지는 10MB 미만이어야 합니다', 'notice.imageFailed': '이미지 전송에 실패했습니다. 다시 시도해 주세요',
    'chat.empty': '상담을 선택하세요', 'chat.placeholder': '메시지를 입력하세요…', 'chat.unassigned': '상담원 대기 중',
    'chat.searchPlaceholder': '이 대화에서 검색', 'chat.searchNoMatch': '일치 없음',
    'chat.assigned': '{name} 님이 응대 중', 'chat.waiting': '대기 중 · 앞에 {n}명', 'chat.closed': '상담이 종료되었습니다',
    'chat.noConversations': '상담이 없습니다', 'chat.visitor': '방문자', 'chat.online': '온라인', 'chat.offline': '오프라인',
    'chat.visitorOnline': '방문자 온라인', 'chat.visitorOffline': '방문자 오프라인',
    'chat.selectAgent': '이관할 상담원 선택', 'empty.messages': '메시지 없음',
    'nav.agents': '상담원', 'nav.queue': '대기열', 'search.placeholder': '방문자 검색',
    'tabs.mine': '내 상담', 'tabs.active': '진행 중', 'tabs.queued': '대기', 'tabs.closed': '종료',
    'conv.open': '진행 중', 'conv.queued': '대기', 'conv.closed': '종료',
    'detail.visitorId': '방문자 ID', 'detail.status': '상태', 'detail.agent': '상담원', 'detail.opened': '시작', 'detail.lastActive': '최근 활동', 'detail.visitorStatus': '방문자 상태', 'detail.ip': 'IP 주소', 'visitorIp.title': '방문자 IP', 'visitorIp.toggle': 'IP 표시', 'visitorIp.hint': '끄면 관리자 콘솔의 대화 상세와 방문자 프로필에 IP 주소를 표시하지 않습니다.',
    'upload.title': '파일 업로드', 'upload.toggle': '업로드 허용', 'upload.hint': '끄면 방문자가 이미지를 보낼 수 없습니다. 서버가 업로드를 거부하고 위젯에는 첨부 버튼이 그대로 남습니다.',
    'settings.sec.tickets': '티켓 시스템', 'settings.sec.ticketsHint': '이 사이트에서 티켓 모듈을 켤지 설정합니다. 기본값은 꺼짐입니다.',
    'settings.sec.emergency': '응대 비상', 'settings.sec.emergencyHint': '상담원 데스크의 비상 응대 제어.',
    'settings.sec.access': '접속 제어', 'settings.sec.accessHint': '어떤 네트워크에서 회사 콘솔을 열 수 있는지 제한합니다.',
    'acl.title': '콘솔 IP 허용 목록', 'acl.toggle': 'IP로 콘솔 접속 제한',
    'acl.hint': '켜면 아래에 나열된 주소만 회사 콘솔(로그인, 상담원·관리자 API, 콘솔 페이지)에 접속할 수 있습니다. 방문자 채팅은 영향을 받지 않습니다.',
    'acl.listLabel': '허용할 주소', 'acl.listPh': '한 줄에 하나씩. 단일 IP 또는 203.0.113.0/24 같은 네트워크',
    'acl.loopbackNote': '루프백(127.0.0.1 / ::1)은 항상 허용되어 서버에서 로그인해 복구할 수 있습니다.',
    'acl.errEmpty': '허용할 주소를 하나 이상 입력하세요',
    'emerg.moduleTitle': '모든 채팅 일괄 종료 + 응대 일시중지', 'emerg.toggle': '이 기능 사용',
    'emerg.hint': '켜면 상단 상태 영역 옆에 「모든 대화 종료」 버튼이 나타납니다. 한 번의 클릭으로 진행 중·대기 중인 모든 대화를 종료하고 신규 방문자 응대를 일시중지합니다. 끄면 버튼이 숨겨지고, 응대 일시중지 상태였다면 자동으로 응대를 재개합니다.',
    'ticket.moduleTitle': '지원 티켓', 'ticket.toggle': '티켓 사용',
    'ticket.hint': '끄면 콘솔에서 「티켓」 입구와 채팅의 「티켓 생성」을 숨깁니다.',
    'status.online': '온라인', 'status.busy': '통화 중', 'status.offline': '오프라인',
    'stats.queued': '대기', 'stats.open': '진행', 'stats.online': '온라인', 'stats.busy': '통화 중',
    'stats.offline': '오프라인', 'stats.visitors': '방문자',
    'agent.load': '{n} 건', 'queue.empty': '대기 없음',
    'notice.newMessage': '{name} 님의 새 메시지', 'notice.transferred': '{name} 님에게 이관했습니다',
    'notice.closed': '상담이 종료되었습니다', 'notice.claimed': '{name} 님을 응대합니다', 'notice.assigned': '{name} 님에게 배정했습니다', 'notice.failed': '실패: {msg}',
    'sys.queued': '방문자가 대기열에 추가되었습니다', 'sys.assigned': '상담원이 참여했습니다', 'sys.transferred': '상담이 이관되었습니다',
    'sys.closed': '상담이 종료되었습니다', 'sys.agent_offline': '상담원 오프라인, 대기열로 복귀',
    'sys.queue_timeout': '대기 시간이 길어 상담이 자동으로 종료되었습니다',
    'sys.idle_timeout': '일정 시간 응답이 없어 상담이 자동으로 종료되었습니다',
    'nav.faq': '방문자 빠른 답변', 'faq.hint': '최대 24개. "상위 질문"을 비우면 최상위, 다른 행을 지정하면 해당 답변 후에만 표시됩니다.',
    'faq.question': '질문', 'faq.answer': '답변', 'faq.parent': '상위 질문', 'faq.parentRoot': '— 최상위',
    'faq.flowTitle': '방문자 흐름', 'faq.flowHint': '방문자는 한 번에 하나의 질문만 이 순서대로 봅니다.', 'faq.flowEmpty': '아직 질문이 없습니다. 아래에서 추가하세요.',
    'faq.save': '설정 저장', 'faq.add': '질문 추가',
    'canned.title': '자주 쓰는 답변', 'canned.hint': '상담사가 메시지 입력창에 한 번에 삽입할 수 있는 재사용 답변 템플릿입니다.',
    'canned.add': '답변 추가', 'canned.titleCol': '제목', 'canned.contentCol': '내용',
    'canned.save': '저장', 'canned.delete': '삭제', 'canned.empty': '자주 쓰는 답변이 없습니다. 오른쪽 위에서 추가하세요.',
    'canned.pickerEmpty': '자주 쓰는 답변 없음', 'canned.toggle': '자주 쓰는 답변 삽입',
    'canned.autoReply': '키워드 자동 답변', 'canned.keywordsCol': '키워드', 'canned.keywordsPh': '쉼표로 구분하여 여러 개 입력',
    'tk.title': '티켓', 'tk.new': '새 티켓', 'tk.newSubject': '제목 없는 티켓', 'tk.mine': '나에게 배정됨',
    'tk.searchPh': '티켓 검색', 'tk.selectOne': '왼쪽에서 티켓을 선택하면 세부 정보가 표시됩니다.', 'tk.empty': '아직 티켓이 없습니다.', 'tk.noActivity': '아직 활동이 없습니다.',
    'tk.thread': '활동', 'tk.subjectPh': '티켓 제목', 'tk.status': '상태', 'tk.priority': '우선순위',
    'tk.assignee': '담당자', 'tk.category': '분류', 'tk.categoryPh': '예: 환불, 버그',
    'tk.replyPh': '답변 또는 내부 메모를 입력하세요…', 'tk.internal': '내부 메모', 'tk.internalTag': '내부', 'tk.send': '추가', 'tk.delete': '삭제',
    'tk.fromChat': '티켓 생성', 'tk.createdFromChat': '티켓이 생성되었습니다', 'tk.filterAll': '전체', 'tk.unassigned': '미배정', 'tk.system': '시스템',
    'tk.created': '생성', 'tk.updated': '업데이트', 'tk.visitor': '방문자', 'tk.creator': '생성자', 'tk.conversation': '원본 대화', 'tk.resolved': '해결됨',
    'tk.status.new': '신규', 'tk.status.open': '처리 중', 'tk.status.pending': '대기', 'tk.status.resolved': '해결됨', 'tk.status.closed': '종료됨',
    'tk.priority.low': '낮음', 'tk.priority.normal': '보통', 'tk.priority.high': '높음', 'tk.priority.urgent': '긴급',
    'ld.title': '리드', 'ld.mine': '나에게 배정됨', 'ld.searchPh': '리드 검색',
    'ld.selectOne': '왼쪽에서 리드를 선택하면 상세 정보가 표시됩니다.', 'ld.empty': '아직 리드가 없습니다.', 'ld.noActivity': '아직 활동이 없습니다.', 'ld.delete': '삭제',
    'ld.status': '상태', 'ld.grade': '등급', 'ld.owner': '담당자', 'ld.unassigned': '미배정', 'ld.timeline': '활동',
    'ld.score': '점수', 'ld.channel': '유입 채널', 'ld.email': '이메일', 'ld.phone': '전화', 'ld.company': '회사',
    'ld.message': '요구사항', 'ld.source': '기여 분석', 'ld.fields': '추가 정보', 'ld.created': '생성', 'ld.updated': '업데이트',
    'ld.visitor': '방문자', 'ld.conversation': '원본 대화', 'ld.filterAll': '전체',
    'ld.status.new': '신규', 'ld.status.contacted': '연락됨', 'ld.status.qualified': '검증됨', 'ld.status.won': '성사', 'ld.status.lost': '실주',
    'ld.grade.A': 'A 등급', 'ld.grade.B': 'B 등급', 'ld.grade.C': 'C 등급', 'ld.grade.D': 'D 등급',
    'ld.event.captured': '획득', 'ld.event.merged': '중복 병합', 'ld.event.status': '상태 변경', 'ld.event.grade': '등급 변경', 'ld.event.owner': '담당 변경', 'ld.event.ticket': '티켓 생성',
    'settings.sec.leads': '리드 관리', 'settings.sec.leadsHint': '방문자 사전 입력 폼과 리드 평가 규칙을 설정합니다. 저장하면 즉시 적용됩니다.',
    'lead.captureTitle': '사전 입력 폼', 'lead.captureHint': '방문자는 상담 전에 폼을 작성하며, 남긴 연락처가 리드가 됩니다.',
    'lead.enabled': '리드 수집 활성화', 'lead.formTitle': '폼 제목', 'lead.formIntro': '폼 설명',
    'lead.fieldsTitle': '폼 항목', 'lead.fieldsAdd': '항목 추가', 'lead.col.label': '라벨', 'lead.col.key': '키', 'lead.col.type': '유형', 'lead.col.required': '필수', 'lead.col.enabled': '사용', 'lead.col.options': '선택지(쉼표 구분)',
    'lead.type.text': '텍스트', 'lead.type.email': '이메일', 'lead.type.phone': '전화', 'lead.type.company': '회사', 'lead.type.textarea': '여러 줄', 'lead.type.select': '드롭다운',
    'lead.rulesTitle': '평가 규칙', 'lead.rulesHint': '조건에 맞는 규칙의 점수를 합산해 리드 등급을 정합니다.', 'lead.rulesAdd': '규칙 추가',
    'lead.col.ruleLabel': '규칙 이름', 'lead.col.field': '항목', 'lead.col.operator': '조건', 'lead.col.value': '값', 'lead.col.points': '점수',
    'lead.op.contains': '포함', 'lead.op.equals': '같음', 'lead.op.not_empty': '입력됨',
    'lead.thresholdTitle': '등급 기준', 'lead.thresholdHint': '합계가 기준 이상이면 해당 등급이 됩니다. A ≥ B ≥ C를 유지하세요.', 'lead.thresholdA': 'A 등급 기준', 'lead.thresholdB': 'B 등급 기준', 'lead.thresholdC': 'C 등급 기준',
    'lead.autoTicketTitle': '티켓 자동 생성', 'lead.autoTicketEnable': '설정한 등급에 도달한 리드에 대해 티켓을 자동 생성합니다', 'lead.autoTicketGrade': '생성 등급', 'lead.autoTicketNone': '사용 안 함',
    'lead.save': '설정 저장',
    'settings.title': '사이트 설정', 'settings.hint': '방문자 빠른 답변과 콘솔 내비게이션을 한곳에서 관리합니다.',
    'settings.navTitle': '설정 그룹',
    'settings.sec.visitor': '방문자 경험', 'settings.sec.visitorHint': '방문자가 채팅을 열 때 보고 듣는 모든 것: 인사말, 인터페이스 언어, 빠른 답변 흐름.',
    'settings.sec.agents': '상담원 효율', 'settings.sec.agentsHint': '상담원이 응대할 때 쓰는 도구: 자주 쓰는 답변과 콘솔 내비게이션 항목.',
    'settings.sec.team': '팀 및 권한', 'settings.sec.teamHint': '팀 좌석을 개설하고 역할을 지정합니다.',
    'settings.sec.channels': '채널', 'settings.sec.channelsHint': '이메일과 SMS를 연결해 방문자가 더 많은 채널로 연락할 수 있게 합니다.',
    'ch.emailTitle': '이메일 채널', 'ch.emailEnable': '이메일 채널 사용',
    'ch.emailHint': '켜면 상담원의 답장이 여기 설정한 메일함에서 방문자에게 바로 발송됩니다.',
    'ch.fromName': '보내는 사람 이름', 'ch.fromAddress': '보내는 주소',
    'ch.smtpHost': 'SMTP 호스트', 'ch.smtpPort': 'SMTP 포트', 'ch.smtpUser': 'SMTP 사용자', 'ch.smtpPassword': 'SMTP 비밀번호',
    'ch.smtpMode': '암호화', 'ch.mode.starttls': 'STARTTLS', 'ch.mode.tls': 'TLS', 'ch.mode.plain': '없음',
    'ch.imapEnable': '방문자 메일 수신(IMAP 폴링)', 'ch.imapHost': 'IMAP 호스트', 'ch.imapPort': 'IMAP 포트', 'ch.imapUser': 'IMAP 사용자', 'ch.imapPassword': 'IMAP 비밀번호',
    'ch.smsTitle': 'SMS 채널', 'ch.smsEnable': 'SMS 채널 사용',
    'ch.smsHint': '켜면 상담원의 답장이 선택한 서비스 제공자를 통해 SMS로 발송됩니다.',
    'ch.provider': '제공자', 'ch.webhookSecret': 'Webhook 비밀 키',
    'ch.accountSid': 'Account SID', 'ch.authToken': 'Auth Token', 'ch.fromNumber': '발신 번호',
    'ch.accessKeyId': 'AccessKey ID', 'ch.accessKeySecret': 'AccessKey Secret', 'ch.signName': 'SMS 서명', 'ch.templateCode': '템플릿 코드',
    'ch.inboundUrl': '수신 SMS Webhook URL', 'ch.secretSaved': '저장됨 — 비워 두면 변경 없음',
    'ch.state.off': '꺼짐', 'ch.state.unset': '미완성', 'ch.state.ok': '정상', 'ch.state.error': '오류', 'ch.save': '채널 설정 저장',
    'greeting.title': '환영 메시지', 'greeting.hint': '방문자가 처음 채팅을 열 때 상담원이 보내는 첫 메시지입니다. 비워 두면 방문자 언어의 기본값을 사용합니다.',
    'greeting.placeholder': '예: 안녕하세요! 무엇을 도와드릴까요?',
    'locale.title': '위젯 언어', 'locale.hint': '방문자에게 표시되는 언어입니다. "자동"은 각 방문자의 브라우저 언어를 따릅니다.',
    'locale.auto': '자동 (브라우저)',
    'seats.title': '상담 좌석', 'seats.hint': '팀을 위해 여러 좌석을 개설할 수 있으며 방문자는 온라인 상담원에게 자동 배정됩니다.',
    'seats.name': '표시 이름', 'seats.username': '로그인 아이디', 'seats.password': '비밀번호', 'seats.role': '역할',
    'seats.status': '상태', 'seats.max': '동시 응대 한도', 'seats.create': '좌석 추가', 'seats.online': '온라인',
    'seats.created': '좌석이 생성되었습니다', 'seats.errUsername': '아이디는 3자 이상이어야 합니다', 'seats.errPassword': '비밀번호는 8자 이상이어야 합니다',
    'nav.title': '콘솔 내비게이션', 'nav.hint': '상단 바에 최대 8개까지 설정할 수 있습니다. 대화와 사이트 설정은 항상 유지됩니다.',
    'nav.label': '이름', 'nav.target': '대상', 'nav.add': '항목 추가',
    'nav.inbox': '대화', 'nav.settings': '사이트 설정', 'nav.marketplace': '마켓플레이스',
    'market.title': '마켓플레이스',
    'market.hint': 'Plugins, Skills, MCP 확장을 둘러보세요. 현재는 미리보기이며 설치와 설정은 아직 지원되지 않습니다.',
    'market.tab.plugins': '플러그인', 'market.tab.skills': '스킬', 'market.tab.mcp': 'MCP',
    'market.install': '설치', 'market.soon': '곧 제공',
    'nav.dashboard': '실시간 현황', 'nav.reports': '리포트', 'nav.audit': '감사 로그', 'nav.knowledge': '지식 베이스',
    'ms.nav': '메시지 검색', 'ms.title': '메시지 검색', 'ms.hint': '방문자와 상담원이 주고받은 메시지를 키워드로 유사 검색합니다. 결과를 클릭하면 해당 대화로 이동합니다.',
    'ms.placeholder': '키워드로 메시지 검색', 'ms.empty': '일치하는 메시지가 없습니다', 'ms.noQuery': '키워드를 입력하여 검색을 시작하세요.',
    'ms.count': '결과 {n}건', 'ms.visitor': '방문자', 'ms.agent': '상담원',
    'dash.title': '실시간 현황', 'dash.hint': '대기·상담·상담원 현황을 실시간으로 보여줍니다. 15초마다 갱신됩니다.',
    'dash.active': '진행 중', 'dash.waiting': '대기 중', 'dash.online': '온라인', 'dash.busy': '응대 중',
    'dash.offline': '오프라인', 'dash.visitors': '방문자', 'dash.empty': '데이터 없음', 'dash.noqueue': '대기 없음',
    'dash.window': '최근 30일', 'dash.volume': '일별 상담 수', 'dash.perf': '상담원 실적', 'dash.peak': '피크', 'dash.updated': '업데이트',
    'rep.title': '리포트', 'rep.hint': '기간별 상담·메시지·응답 시간·만족도를 집계합니다.',
    'rep.from': '시작일', 'rep.to': '종료일', 'rep.apply': '조회', 'rep.export': 'CSV 내보내기',
    'rep.conversations': '총 상담', 'rep.closed': '종료', 'rep.messages': '총 메시지',
    'rep.ratings': '평가 수', 'rep.avgRating': '평균 만족도', 'rep.avgFirst': '평균 첫 응답', 'rep.avgResolution': '평균 처리 시간',
    'rep.perAgent': '상담원별', 'rep.agent': '상담원', 'rep.convs': '상담', 'rep.msgs': '메시지', 'rep.avgResp': '평균 첫 응답', 'rep.rating': '만족도',
    'rep.daily': '일별 추이', 'rep.none': '이 기간에 데이터가 없습니다',
    'audit.title': '감사 로그', 'audit.hint': '관리자 콘솔의 주요 작업을 기록합니다. 관리자만 볼 수 있습니다.',
    'audit.time': '시간', 'audit.actor': '작업자', 'audit.action': '작업', 'audit.target': '대상', 'audit.detail': '상세', 'audit.empty': '기록 없음',
    'kb.title': '지식 베이스', 'kb.new': '새 문서', 'kb.search': '문서 검색', 'kb.entries': '문서', 'kb.allEntries': '전체 문서', 'kb.categories': '카테고리',
    'kb.published': '게시됨', 'kb.draft': '초안', 'kb.stale': '오래됨',
    'kb.staleOver90': '오래됨 90일+', 'kb.needsReview': '검토 필요', 'kb.zeroHits': '조회 없음 · 7일',
    'kb.articles': '문서', 'kb.hits7d': '조회 7일', 'kb.selfServeMetric': '자가 해결', 'kb.stale90': '오래됨 90일+',
    'kb.sessions': '세션', 'kb.selfServed': '자가 해결', 'kb.escalated': '에스컬레이션', 'kb.resolvedByAgent': '상담원 해결',
    'kb.byCategory': '카테고리별 자가 해결', 'kb.byCategoryNote': '조회수, 최근 7일 · sample data',
    'kb.all': '전체', 'kb.colTitle': '제목', 'kb.colCategory': '카테고리', 'kb.colStatus': '상태', 'kb.colHits': '조회 7일', 'kb.colSelf': '자가 해결', 'kb.colCsat': '만족도', 'kb.colUpdated': '업데이트',
    'kb.empty': '조건에 맞는 문서가 없습니다.',
    'kb.lede': '상담원 없이 먼저 답을 주는 해결책. 최근 7일 동안 <b>3,056</b>건의 세션이 자가 해결——대기열에 도달한 전체의 <b>63.4%</b>입니다.',
    'profile.title': '방문자 프로필', 'profile.channel': '채널', 'profile.firstSeen': '최초 방문', 'profile.lastSeen': '최근 방문',
    'profile.convs': '상담 수', 'profile.msgs': '메시지 수', 'profile.rating': '최근 평가', 'profile.none': '없음',
    'profile.note': '메모', 'profile.notePlaceholder': '내부 메모, 방문자에게 표시되지 않음', 'profile.noteSave': '저장',
    'profile.noteSaved': '메모가 저장되었습니다', 'profile.noteUpdated': '{by} · {time} 업데이트',
    'channel.web': '웹', 'channel.email': '이메일', 'channel.whatsapp': 'WhatsApp', 'channel.wechat': 'WeChat', 'channel.app': 'App',
    'rating.none': '미평가',
    'seats.edit': '편집', 'seats.changepw': '비밀번호 재설정', 'seats.delete': '삭제', 'seats.save': '저장', 'seats.cancel': '취소',
    'seats.updated': '좌석을 업데이트했습니다', 'seats.deleted': '좌석을 삭제했습니다', 'seats.pwUpdated': '비밀번호를 재설정했습니다',
    'seats.confirmDelete': '이 상담원을 삭제할까요?', 'seats.newPassword': '새 비밀번호(8자 이상)',
    'sec.kicker': '계정 보안', 'sec.open': '계정 보안', 'sec.title': 'Google 인증 코드 등록',
    'sec.scanHint': 'Google Authenticator 등 앱으로 아래 QR 코드를 스캔한 뒤 표시되는 6자리 코드를 입력하세요.',
    'sec.secret': '비밀 키', 'sec.code': '인증 코드', 'sec.enable': '등록', 'sec.errCode': '6자리 코드를 입력하세요',
    'sec.enabled': 'Google 인증 코드를 등록했습니다. 다음 로그인 시 코드를 요구합니다.', 'sec.disableTitle': 'Google 인증 코드 해제',
    'sec.disableHint': '해제하면 산술 캡차로 돌아갑니다. 현재 비밀번호를 입력하세요.', 'sec.disable': '해제',
    'sec.disabled': 'Google 인증 코드를 해제했습니다', 'sec.bound': '등록됨', 'sec.boundHint': '이 계정은 Google 인증 코드를 등록했습니다',
    'sec.reset': '코드 초기화', 'sec.resetTitle': 'Google 인증 코드 초기화',
    'sec.resetHint': '초기화하면 이 상담원은 산술 캡차로 돌아가고 인증 앱 등록이 삭제됩니다.', 'sec.resetDone': '이 계정의 인증 코드를 초기화했습니다',
    'seats.delTitle': '좌석 삭제', 'seats.removeAfter': '삭제 후', 'seats.removeNoLogin': '로그인할 수 없습니다', 'seats.removeKeep': '기록과 메시지는 보관',
    'stop.button': '전체 종료', 'stop.resume': '상담 재개', 'stop.pausedBadge': '접수 중지됨',
    'stop.confirmTitle': '모든 대화 종료', 'stop.confirmBody': '진행 중이고 대기 중인 모든 대화를 즉시 종료하고 신규 접수를 중지합니다. 방문자에게는 대화 종료로 표시됩니다. 이 작업은 되돌릴 수 없습니다.', 'stop.confirmOk': '모두 종료',
    'stop.done': '접수를 중지하고 {n}건의 대화를 종료했습니다', 'stop.resumed': '접수를 재개했습니다', 'stop.failed': '작업 실패: {msg}',
    'dlg.close': '닫기', 'dlg.cancel': '취소',
    'action.up': '위로', 'action.down': '아래로', 'action.remove': '삭제'
  },
  fr: {
    'login.subtitle': 'Console de support en direct', 'login.company': "Nom de l'entreprise", 'login.username': "Nom d'utilisateur", 'login.password': 'Mot de passe', 'login.submit': 'Connexion',
    'login.captcha': 'Vérification', 'login.captchaPlaceholder': 'Réponse', 'login.captchaRefresh': 'Cliquez pour actualiser', 'login.superseded': 'Ce compte s’est connecté ailleurs',
    'login.totp': 'Google Authenticator', 'login.totpPlaceholder': 'Code à 6 chiffres',
    'actions.logout': 'Déconnexion', 'actions.claim': 'Prendre', 'actions.close': 'Fermer', 'actions.send': 'Envoyer', 'actions.transfer': 'Transférer', 'actions.assign': 'Assigner', 'actions.recall': 'Retirer',
    'install.action': 'Installer l’application', 'install.hintIos': 'Touchez Partager, puis « Sur l’écran d’accueil ».',
    'actions.attach': 'Envoyer une image', 'chat.image': '[Image]',
    'notice.imageType': 'Seules les images PNG / JPG sont acceptées', 'notice.imageSize': "L'image doit faire moins de 10 Mo", 'notice.imageFailed': "L'envoi de l'image a échoué, veuillez réessayer",
    'chat.empty': 'Sélectionnez une conversation', 'chat.placeholder': 'Écrivez un message…', 'chat.unassigned': 'En attente d’un agent',
    'chat.searchPlaceholder': 'Rechercher dans cette conversation', 'chat.searchNoMatch': 'Aucun résultat',
    'chat.assigned': 'Pris en charge par {name}', 'chat.waiting': 'En file · {n} devant', 'chat.closed': 'Conversation terminée',
    'chat.noConversations': 'Aucune conversation', 'chat.visitor': 'Visiteur', 'chat.online': 'en ligne', 'chat.offline': 'hors ligne',
    'chat.visitorOnline': 'Visiteur en ligne', 'chat.visitorOffline': 'Visiteur hors ligne',
    'chat.selectAgent': 'Transférer à…', 'empty.messages': 'Aucun message',
    'nav.agents': 'Agents', 'nav.queue': 'File', 'search.placeholder': 'Rechercher un visiteur',
    'tabs.mine': 'Mes', 'tabs.active': 'Actives', 'tabs.queued': 'En file', 'tabs.closed': 'Terminées',
    'conv.open': 'Ouverte', 'conv.queued': 'En file', 'conv.closed': 'Fermée',
    'detail.visitorId': 'ID visiteur', 'detail.status': 'Statut', 'detail.agent': 'Agent', 'detail.opened': 'Ouvert', 'detail.lastActive': 'Dernière activité', 'detail.visitorStatus': 'Statut du visiteur', 'detail.ip': 'Adresse IP', 'visitorIp.title': 'IP du visiteur', 'visitorIp.toggle': 'Afficher l’IP', 'visitorIp.hint': 'Désactivé, la console masque l’adresse IP dans les détails de conversation et les profils.',
    'upload.title': 'Envoi de fichiers', 'upload.toggle': 'Autoriser l’envoi', 'upload.hint': 'Désactivé, les visiteurs ne peuvent plus envoyer d’images : le serveur refuse l’envoi tandis que le widget garde son bouton de pièce jointe.',
    'settings.sec.tickets': 'Système de tickets', 'settings.sec.ticketsHint': 'Détermine si le module de tickets est activé pour ce site. Désactivé par défaut.',
    'settings.sec.emergency': 'Urgence d’accueil', 'settings.sec.emergencyHint': 'Contrôles d’urgence de l’accueil pour le poste agent.',
    'settings.sec.access': 'Contrôle d’accès', 'settings.sec.accessHint': 'Limitez les réseaux autorisés à ouvrir la console de l’entreprise.',
    'acl.title': 'Liste d’IP autorisées pour la console', 'acl.toggle': 'Restreindre la console par IP',
    'acl.hint': 'Une fois activé, seules les adresses ci-dessous peuvent accéder à la console de l’entreprise — connexion, API agent et admin, page de la console. Les conversations des visiteurs ne sont jamais affectées.',
    'acl.listLabel': 'Adresses autorisées', 'acl.listPh': 'Une par ligne : une IP ou un réseau tel que 203.0.113.7 ou 203.0.113.0/24',
    'acl.loopbackNote': 'La loopback (127.0.0.1 / ::1) est toujours autorisée, pour se connecter depuis le serveur et rétablir l’accès.',
    'acl.errEmpty': 'Ajoutez au moins une adresse autorisée',
    'emerg.moduleTitle': 'Terminer toutes les conversations + suspendre l’accueil', 'emerg.toggle': 'Activer cette fonction',
    'emerg.hint': 'Activé, un bouton « Terminer toutes les conversations » apparaît près de la barre d’état : un clic termine toutes les conversations actives et en attente et suspend l’accueil des nouveaux visiteurs. Désactivé, le bouton est masqué ; si l’accueil est actuellement suspendu, le désactiver le rétablit automatiquement.',
    'ticket.moduleTitle': 'Tickets d’assistance', 'ticket.toggle': 'Activer les tickets',
    'ticket.hint': 'Désactivé, la console masque l’entrée « Tickets » et le bouton « Créer un ticket » du chat.',
    'status.online': 'En ligne', 'status.busy': 'Occupé', 'status.offline': 'Hors ligne',
    'stats.queued': 'File', 'stats.open': 'Actives', 'stats.online': 'En ligne', 'stats.busy': 'Occupés',
    'stats.offline': 'Hors ligne', 'stats.visitors': 'Visiteurs',
    'agent.load': '{n} conversations', 'queue.empty': 'Personne en attente',
    'notice.newMessage': 'Nouveau message de {name}', 'notice.transferred': 'Transféré à {name}',
    'notice.closed': 'Conversation terminée', 'notice.claimed': '{name} pris en charge', 'notice.assigned': 'Assigné à {name}', 'notice.failed': 'Échec : {msg}',
    'sys.queued': 'Le visiteur a rejoint la file', 'sys.assigned': 'Un agent a rejoint', 'sys.transferred': 'Conversation transférée',
    'sys.closed': 'Conversation terminée', 'sys.agent_offline': 'Agent hors ligne, retour en file',
    'sys.queue_timeout': "Conversation fermée automatiquement après une attente trop longue",
    'sys.idle_timeout': "Conversation fermée automatiquement après une inactivité prolongée",
    'nav.faq': 'Réponses rapides', 'faq.hint': 'Jusqu’à 24 entrées. Laissez « Suite de » vide pour une question de premier niveau ; en la pointant vers une autre ligne, elle n’apparaît qu’après cette réponse.',
    'faq.question': 'Question', 'faq.answer': 'Réponse', 'faq.parent': 'Suite de', 'faq.parentRoot': '— Premier niveau',
    'faq.flowTitle': 'Parcours du visiteur', 'faq.flowHint': 'Le visiteur ne voit qu’une question à la fois, dans cet ordre.', 'faq.flowEmpty': 'Aucune question pour l’instant — ajoutez-en une ci-dessous.',
    'faq.save': 'Enregistrer la configuration', 'faq.add': 'Ajouter une question',
    'canned.title': 'Réponses préenregistrées', 'canned.hint': 'Modèles de réponse réutilisables que les agents peuvent insérer en un clic dans la zone de saisie.',
    'canned.add': 'Ajouter une réponse', 'canned.titleCol': 'Titre', 'canned.contentCol': 'Contenu',
    'canned.save': 'Enregistrer', 'canned.delete': 'Supprimer', 'canned.empty': 'Aucune réponse préenregistrée. Ajoutez-en une en haut à droite.',
    'canned.pickerEmpty': 'Aucune réponse préenregistrée', 'canned.toggle': 'Insérer une réponse préenregistrée',
    'canned.autoReply': 'Réponse auto par mot-clé', 'canned.keywordsCol': 'Mots-clés', 'canned.keywordsPh': 'Séparés par des virgules',
    'tk.title': 'Tickets', 'tk.new': 'Nouveau ticket', 'tk.newSubject': 'Ticket sans titre', 'tk.mine': 'Qui me sont assignés',
    'tk.searchPh': 'Rechercher des tickets', 'tk.selectOne': 'Sélectionnez un ticket pour voir ses détails.', 'tk.empty': 'Aucun ticket pour le moment.', 'tk.noActivity': 'Aucune activité pour le moment.',
    'tk.thread': 'Activité', 'tk.subjectPh': 'Objet du ticket', 'tk.status': 'Statut', 'tk.priority': 'Priorité',
    'tk.assignee': 'Assigné à', 'tk.category': 'Catégorie', 'tk.categoryPh': 'ex. Remboursement, Bug',
    'tk.replyPh': 'Rédigez une réponse ou une note interne…', 'tk.internal': 'Note interne', 'tk.internalTag': 'Interne', 'tk.send': 'Ajouter', 'tk.delete': 'Supprimer',
    'tk.fromChat': 'Créer un ticket', 'tk.createdFromChat': 'Ticket créé', 'tk.filterAll': 'Tous', 'tk.unassigned': 'Non assigné', 'tk.system': 'Système',
    'tk.created': 'Créé', 'tk.updated': 'Mis à jour', 'tk.visitor': 'Visiteur', 'tk.creator': 'Créé par', 'tk.conversation': 'Depuis le chat', 'tk.resolved': 'Résolu',
    'tk.status.new': 'Nouveau', 'tk.status.open': 'Ouvert', 'tk.status.pending': 'En attente', 'tk.status.resolved': 'Résolu', 'tk.status.closed': 'Fermé',
    'tk.priority.low': 'Basse', 'tk.priority.normal': 'Normale', 'tk.priority.high': 'Haute', 'tk.priority.urgent': 'Urgente',
    'ld.title': 'Pistes', 'ld.mine': 'Qui me sont assignées', 'ld.searchPh': 'Rechercher une piste',
    'ld.selectOne': 'Sélectionnez une piste pour voir son détail.', 'ld.empty': 'Aucune piste pour le moment.', 'ld.noActivity': 'Aucune activité pour le moment.', 'ld.delete': 'Supprimer',
    'ld.status': 'Statut', 'ld.grade': 'Niveau', 'ld.owner': 'Responsable', 'ld.unassigned': 'Non assignée', 'ld.timeline': 'Activité',
    'ld.score': 'Score', 'ld.channel': 'Canal', 'ld.email': 'E-mail', 'ld.phone': 'Téléphone', 'ld.company': 'Société',
    'ld.message': 'Besoin', 'ld.source': 'Attribution', 'ld.fields': 'Détails', 'ld.created': 'Créée', 'ld.updated': 'Mise à jour',
    'ld.visitor': 'Visiteur', 'ld.conversation': 'Depuis le chat', 'ld.filterAll': 'Toutes',
    'ld.status.new': 'Nouvelle', 'ld.status.contacted': 'Contactée', 'ld.status.qualified': 'Qualifiée', 'ld.status.won': 'Gagnée', 'ld.status.lost': 'Perdue',
    'ld.grade.A': 'Niveau A', 'ld.grade.B': 'Niveau B', 'ld.grade.C': 'Niveau C', 'ld.grade.D': 'Niveau D',
    'ld.event.captured': 'Capturée', 'ld.event.merged': 'Fusionnée', 'ld.event.status': 'Statut modifié', 'ld.event.grade': 'Niveau modifié', 'ld.event.owner': 'Responsable modifié', 'ld.event.ticket': 'Ticket ouvert',
    'settings.sec.leads': 'Pistes', 'settings.sec.leadsHint': 'Configurez le formulaire de capture et les règles de qualification ; les changements s’appliquent immédiatement.',
    'lead.captureTitle': 'Formulaire de pré-chat', 'lead.captureHint': 'Les visiteurs remplissent le formulaire avant de discuter ; les coordonnées laissées deviennent une piste.',
    'lead.enabled': 'Activer la capture', 'lead.formTitle': 'Titre du formulaire', 'lead.formIntro': 'Introduction',
    'lead.fieldsTitle': 'Champs du formulaire', 'lead.fieldsAdd': 'Ajouter un champ', 'lead.col.label': 'Libellé', 'lead.col.key': 'Clé', 'lead.col.type': 'Type', 'lead.col.required': 'Requis', 'lead.col.enabled': 'Actif', 'lead.col.options': 'Options (séparées par des virgules)',
    'lead.type.text': 'Texte', 'lead.type.email': 'E-mail', 'lead.type.phone': 'Téléphone', 'lead.type.company': 'Société', 'lead.type.textarea': 'Zone de texte', 'lead.type.select': 'Liste',
    'lead.rulesTitle': 'Règles de qualification', 'lead.rulesHint': 'Les règles qui correspondent s’additionnent ; le total détermine le niveau.', 'lead.rulesAdd': 'Ajouter une règle',
    'lead.col.ruleLabel': 'Règle', 'lead.col.field': 'Champ', 'lead.col.operator': 'Condition', 'lead.col.value': 'Valeur', 'lead.col.points': 'Points',
    'lead.op.contains': 'contient', 'lead.op.equals': 'égal à', 'lead.op.not_empty': 'renseigné',
    'lead.thresholdTitle': 'Seuils de niveau', 'lead.thresholdHint': 'Un total égal ou supérieur à un seuil donne ce niveau ; gardez A ≥ B ≥ C.', 'lead.thresholdA': 'Seuil niveau A', 'lead.thresholdB': 'Seuil niveau B', 'lead.thresholdC': 'Seuil niveau C',
    'lead.autoTicketTitle': 'Ticket automatique', 'lead.autoTicketEnable': 'Ouvrir un ticket lorsqu’une piste atteint le niveau défini', 'lead.autoTicketGrade': 'Niveau déclencheur', 'lead.autoTicketNone': 'Désactivé',
    'lead.save': 'Enregistrer la configuration',
    'settings.title': 'Configuration du site', 'settings.hint': 'Gérez les réponses rapides des visiteurs et la navigation du console au même endroit.',
    'settings.navTitle': 'Groupes',
    'settings.sec.visitor': 'Expérience visiteur', 'settings.sec.visitorHint': 'Tout ce qu\u2019un visiteur voit et entend à l\u2019ouverture d\u2019un chat : message d\u2019accueil, langue de l\u2019interface et parcours de réponses rapides.',
    'settings.sec.agents': 'Efficacité conseiller', 'settings.sec.agentsHint': 'Les outils utilisés par les conseillers : réponses préenregistrées et entrées de navigation du console.',
    'settings.sec.team': 'Équipe et accès', 'settings.sec.teamHint': 'Ouvrez des postes pour votre équipe et attribuez leurs rôles.',
    'settings.sec.channels': 'Canaux', 'settings.sec.channelsHint': 'Connectez l’e-mail et le SMS pour que les visiteurs vous joignent sur plus de canaux.',
    'ch.emailTitle': 'Canal e-mail', 'ch.emailEnable': 'Activer le canal e-mail',
    'ch.emailHint': 'Une fois activé, les réponses des agents partent directement de la boîte configurée ici.',
    'ch.fromName': 'Nom de l’expéditeur', 'ch.fromAddress': 'Adresse d’envoi',
    'ch.smtpHost': 'Hôte SMTP', 'ch.smtpPort': 'Port SMTP', 'ch.smtpUser': 'Utilisateur SMTP', 'ch.smtpPassword': 'Mot de passe SMTP',
    'ch.smtpMode': 'Chiffrement', 'ch.mode.starttls': 'STARTTLS', 'ch.mode.tls': 'TLS', 'ch.mode.plain': 'Aucun',
    'ch.imapEnable': 'Recevoir les e-mails des visiteurs (polling IMAP)', 'ch.imapHost': 'Hôte IMAP', 'ch.imapPort': 'Port IMAP', 'ch.imapUser': 'Utilisateur IMAP', 'ch.imapPassword': 'Mot de passe IMAP',
    'ch.smsTitle': 'Canal SMS', 'ch.smsEnable': 'Activer le canal SMS',
    'ch.smsHint': 'Une fois activé, les réponses des agents sont envoyées par SMS via le fournisseur choisi.',
    'ch.provider': 'Fournisseur', 'ch.webhookSecret': 'Secret du webhook',
    'ch.accountSid': 'Account SID', 'ch.authToken': 'Auth Token', 'ch.fromNumber': 'Numéro d’envoi',
    'ch.accessKeyId': 'AccessKey ID', 'ch.accessKeySecret': 'AccessKey Secret', 'ch.signName': 'Signature SMS', 'ch.templateCode': 'Code du modèle',
    'ch.inboundUrl': 'URL du webhook SMS entrant', 'ch.secretSaved': 'Enregistré, laisser vide pour ne pas modifier',
    'ch.state.off': 'Désactivé', 'ch.state.unset': 'Incomplet', 'ch.state.ok': 'Normal', 'ch.state.error': 'Erreur', 'ch.save': 'Enregistrer les canaux',
    'greeting.title': 'Message d\u2019accueil', 'greeting.hint': 'Le premier message envoyé par un agent lorsqu\u2019un visiteur ouvre une nouvelle conversation. Laisser vide pour utiliser la valeur par défaut de la langue du visiteur.',
    'greeting.placeholder': 'ex. Bonjour ! Comment puis-je vous aider ?',
    'locale.title': 'Langue du widget', 'locale.hint': 'Langue affichée aux visiteurs. « Auto » suit la langue du navigateur de chaque visiteur.',
    'locale.auto': 'Auto (navigateur)',
    'seats.title': 'Postes conseiller', 'seats.hint': 'Ouvrez plusieurs postes pour votre équipe ; les visiteurs sont attribués aux agents en ligne.',
    'seats.name': 'Nom affiché', 'seats.username': 'Identifiant', 'seats.password': 'Mot de passe', 'seats.role': 'Rôle',
    'seats.status': 'Statut', 'seats.max': 'Conversations simultanées', 'seats.create': 'Créer un poste', 'seats.online': 'En ligne',
    'seats.created': 'Poste créé', 'seats.errUsername': "L'identifiant doit comporter au moins 3 caractères", 'seats.errPassword': 'Le mot de passe doit comporter au moins 8 caractères',
    'nav.title': 'Navigation du console', 'nav.hint': 'Jusqu’à 8 entrées dans la barre supérieure. Les vues intégrées sont toujours conservées.',
    'nav.label': 'Libellé', 'nav.target': 'Cible', 'nav.add': 'Ajouter une entrée',
    'nav.inbox': 'Boîte de réception', 'nav.settings': 'Configuration', 'nav.marketplace': 'Marketplace',
    'market.title': 'Marketplace',
    'market.hint': 'Parcourez les extensions Plugins, Skills et MCP. Aperçu uniquement — l’installation et la configuration ne sont pas encore disponibles.',
    'market.tab.plugins': 'Plugins', 'market.tab.skills': 'Skills', 'market.tab.mcp': 'MCP',
    'market.install': 'Installer', 'market.soon': 'Bientôt disponible',
    'nav.dashboard': 'Vue en direct', 'nav.reports': 'Rapports', 'nav.audit': "Journal d'audit", 'nav.knowledge': 'Base de connaissances',
    'ms.nav': 'Recherche', 'ms.title': 'Recherche de messages', 'ms.hint': 'Recherchez les messages échangés entre visiteurs et agents. Cliquez sur un résultat pour ouvrir la conversation.',
    'ms.placeholder': 'Rechercher dans les messages', 'ms.empty': 'Aucun message correspondant', 'ms.noQuery': 'Saisissez un mot-clé pour lancer la recherche.',
    'ms.count': '{n} résultats', 'ms.visitor': 'Visiteur', 'ms.agent': 'Agent',
    'dash.title': 'Vue en direct', 'dash.hint': 'Vue en direct de la file, des conversations et des agents. Rafraîchie toutes les 15 secondes.',
    'dash.active': 'En cours', 'dash.waiting': 'En attente', 'dash.online': 'En ligne', 'dash.busy': 'Occupé',
    'dash.offline': 'Hors ligne', 'dash.visitors': 'Visiteurs', 'dash.empty': 'Aucune donnée', 'dash.noqueue': 'Personne en attente',
    'dash.window': '30 derniers jours', 'dash.volume': 'Conversations par jour', 'dash.perf': 'Performance par agent', 'dash.peak': 'Pic', 'dash.updated': 'maj',
    'rep.title': 'Rapports', 'rep.hint': 'Conversations, messages, temps de réponse et satisfaction sur une période.',
    'rep.from': 'Du', 'rep.to': 'Au', 'rep.apply': 'Lancer', 'rep.export': 'Exporter CSV',
    'rep.conversations': 'Conversations', 'rep.closed': 'Fermées', 'rep.messages': 'Messages',
    'rep.ratings': 'Évaluations', 'rep.avgRating': 'Note moyenne', 'rep.avgFirst': '1re réponse', 'rep.avgResolution': 'Durée moy.',
    'rep.perAgent': 'Par agent', 'rep.agent': 'Agent', 'rep.convs': 'Conversations', 'rep.msgs': 'Messages', 'rep.avgResp': '1re réponse', 'rep.rating': 'Note',
    'rep.daily': 'Tendance quotidienne', 'rep.none': 'Aucune donnée sur cette période',
    'audit.title': "Journal d'audit", 'audit.hint': 'Actions privilégiées du back-office. Visible par les administrateurs uniquement.',
    'audit.time': 'Heure', 'audit.actor': 'Auteur', 'audit.action': 'Action', 'audit.target': 'Cible', 'audit.detail': 'Détail', 'audit.empty': 'Aucune entrée',
    'kb.title': 'Base de connaissances', 'kb.new': 'Nouvel article', 'kb.search': 'Rechercher des articles', 'kb.entries': 'Articles', 'kb.allEntries': 'Tous les articles', 'kb.categories': 'Catégories',
    'kb.published': 'Publié', 'kb.draft': 'Brouillon', 'kb.stale': 'Obsolète',
    'kb.staleOver90': 'Obsolète 90j+', 'kb.needsReview': 'À réviser', 'kb.zeroHits': 'Aucun accès · 7j',
    'kb.articles': 'Articles', 'kb.hits7d': 'Accès 7j', 'kb.selfServeMetric': 'Auto-résolu', 'kb.stale90': 'Obsolète 90j+',
    'kb.sessions': 'Sessions', 'kb.selfServed': 'Auto-résolu', 'kb.escalated': 'Escaladé', 'kb.resolvedByAgent': 'Résolu par un agent',
    'kb.byCategory': 'Auto-résolution par catégorie', 'kb.byCategoryNote': 'accès, 7 derniers jours · sample data',
    'kb.all': 'Tous', 'kb.colTitle': 'Titre', 'kb.colCategory': 'Catégorie', 'kb.colStatus': 'Statut', 'kb.colHits': 'Accès 7j', 'kb.colSelf': 'Auto-résolu', 'kb.colCsat': 'CSAT', 'kb.colUpdated': 'Mis à jour',
    'kb.empty': 'Aucun article ne correspond à ce filtre.',
    'kb.lede': "Des réponses qui résolvent les questions avant l'intervention d'un agent. <b>3 056</b> sessions auto-résolues ces 7 derniers jours — <b>63,4 %</b> de tout ce qui a atteint la file.",
    'profile.title': 'Profil du visiteur', 'profile.channel': 'Canal', 'profile.firstSeen': 'Première visite', 'profile.lastSeen': 'Dernière visite',
    'profile.convs': 'Conversations', 'profile.msgs': 'Messages', 'profile.rating': 'Dernière note', 'profile.none': 'Aucun',
    'profile.note': 'Note', 'profile.notePlaceholder': 'Note interne, invisible pour le visiteur', 'profile.noteSave': 'Enregistrer',
    'profile.noteSaved': 'Note enregistrée', 'profile.noteUpdated': 'Mis à jour par {by} · {time}',
    'channel.web': 'Web', 'channel.email': 'E-mail', 'channel.whatsapp': 'WhatsApp', 'channel.wechat': 'WeChat', 'channel.app': 'App',
    'rating.none': 'Non évalué',
    'seats.edit': 'Modifier', 'seats.changepw': 'Réinitialiser le mot de passe', 'seats.delete': 'Supprimer', 'seats.save': 'Enregistrer', 'seats.cancel': 'Annuler',
    'seats.updated': 'Poste mis à jour', 'seats.deleted': 'Poste supprimé', 'seats.pwUpdated': 'Mot de passe réinitialisé',
    'seats.confirmDelete': 'Supprimer cet agent ?', 'seats.newPassword': 'Nouveau mot de passe (min. 8 caractères)',
    'sec.kicker': 'Sécurité du compte', 'sec.open': 'Sécurité du compte', 'sec.title': 'Associer Google Authenticator',
    'sec.scanHint': 'Scannez le QR code avec Google Authenticator ou une app compatible, puis saisissez le code à 6 chiffres affiché.',
    'sec.secret': 'Clé secrète', 'sec.code': 'Code de vérification', 'sec.enable': 'Confirmer', 'sec.errCode': 'Saisissez le code à 6 chiffres',
    'sec.enabled': 'Google Authenticator associé. La prochaine connexion demandera un code.', 'sec.disableTitle': 'Dissocier Google Authenticator',
    'sec.disableHint': 'La dissociation rétablit le captcha arithmétique. Saisissez votre mot de passe pour confirmer.', 'sec.disable': 'Dissocier',
    'sec.disabled': 'Google Authenticator dissocié', 'sec.bound': 'Associé', 'sec.boundHint': 'Ce compte a associé Google Authenticator',
    'sec.reset': 'Réinitialiser', 'sec.resetTitle': 'Réinitialiser Google Authenticator',
    'sec.resetHint': 'La réinitialisation rétablit le captcha arithmétique de cet agent et efface son association.', 'sec.resetDone': 'Authenticator réinitialisé pour ce compte',
    'seats.delTitle': 'Supprimer le poste', 'seats.removeAfter': 'Après suppression', 'seats.removeNoLogin': 'Connexion impossible', 'seats.removeKeep': 'historique conservé',
    'stop.button': 'Tout terminer', 'stop.resume': 'Reprendre la réception', 'stop.pausedBadge': 'Réception en pause',
    'stop.confirmTitle': 'Terminer toutes les conversations', 'stop.confirmBody': 'Cette action met immédiatement fin à toutes les conversations en cours et en attente, et suspend la réception des nouveaux visiteurs, qui verront la conversation terminée. Irréversible.', 'stop.confirmOk': 'Tout terminer',
    'stop.done': 'Réception en pause — {n} conversations terminées', 'stop.resumed': 'Réception reprise', 'stop.failed': 'Échec : {msg}',
    'dlg.close': 'Fermer', 'dlg.cancel': 'Annuler',
    'action.up': 'Monter', 'action.down': 'Descendre', 'action.remove': 'Supprimer'
  },
  es: {
    'login.subtitle': 'Consola de soporte en vivo', 'login.company': 'Nombre de la empresa', 'login.username': 'Usuario', 'login.password': 'Contraseña', 'login.submit': 'Entrar',
    'login.captcha': 'Verificación', 'login.captchaPlaceholder': 'Respuesta', 'login.captchaRefresh': 'Clic para actualizar', 'login.superseded': 'Esta cuenta inició sesión en otro lugar',
    'login.totp': 'Google Authenticator', 'login.totpPlaceholder': 'Código de 6 dígitos',
    'actions.logout': 'Salir', 'actions.claim': 'Atender', 'actions.close': 'Cerrar', 'actions.send': 'Enviar', 'actions.transfer': 'Transferir', 'actions.assign': 'Asignar', 'actions.recall': 'Retirar',
    'install.action': 'Instalar la app', 'install.hintIos': 'Toca Compartir y luego «Añadir a pantalla de inicio».',
    'actions.attach': 'Enviar una imagen', 'chat.image': '[Imagen]',
    'notice.imageType': 'Solo se admiten imágenes PNG / JPG', 'notice.imageSize': 'La imagen debe pesar menos de 10 MB', 'notice.imageFailed': 'No se pudo enviar la imagen, inténtalo de nuevo',
    'chat.empty': 'Selecciona una conversación', 'chat.placeholder': 'Escribe un mensaje…', 'chat.unassigned': 'Esperando agente',
    'chat.searchPlaceholder': 'Buscar en esta conversación', 'chat.searchNoMatch': 'Sin coincidencias',
    'chat.assigned': 'Atendida por {name}', 'chat.waiting': 'En cola · {n} delante', 'chat.closed': 'Conversación cerrada',
    'chat.noConversations': 'Sin conversaciones', 'chat.visitor': 'Visitante', 'chat.online': 'en línea', 'chat.offline': 'desconectado',
    'chat.visitorOnline': 'Visitante en línea', 'chat.visitorOffline': 'Visitante desconectado',
    'chat.selectAgent': 'Transferir a…', 'empty.messages': 'Sin mensajes',
    'nav.agents': 'Agentes', 'nav.queue': 'Cola', 'search.placeholder': 'Buscar visitantes',
    'tabs.mine': 'Mías', 'tabs.active': 'Activas', 'tabs.queued': 'En cola', 'tabs.closed': 'Cerradas',
    'conv.open': 'Abierta', 'conv.queued': 'En cola', 'conv.closed': 'Cerrada',
    'detail.visitorId': 'ID visitante', 'detail.status': 'Estado', 'detail.agent': 'Agente', 'detail.opened': 'Abierta', 'detail.lastActive': 'Última actividad', 'detail.visitorStatus': 'Estado del visitante', 'detail.ip': 'Dirección IP', 'visitorIp.title': 'IP del visitante', 'visitorIp.toggle': 'Mostrar IP', 'visitorIp.hint': 'Si se desactiva, la consola oculta la IP en los detalles de conversación y los perfiles.',
    'upload.title': 'Subida de archivos', 'upload.toggle': 'Permitir subidas', 'upload.hint': 'Si se desactiva, los visitantes no pueden enviar imágenes: el servidor rechaza la subida mientras el widget conserva su botón de adjuntar.',
    'settings.sec.tickets': 'Sistema de tickets', 'settings.sec.ticketsHint': 'Controla si el módulo de tickets está activado en este sitio. Desactivado por defecto.',
    'settings.sec.emergency': 'Emergencia de atención', 'settings.sec.emergencyHint': 'Controles de emergencia de atención para el puesto de agente.',
    'settings.sec.access': 'Control de acceso', 'settings.sec.accessHint': 'Limita qué redes pueden abrir la consola de la empresa.',
    'acl.title': 'Lista de IP permitidas de la consola', 'acl.toggle': 'Restringir la consola por IP',
    'acl.hint': 'Al activarlo, solo las direcciones siguientes pueden acceder a la consola de la empresa: el inicio de sesión, las API de agente y administración y la página de la consola. Los chats de visitantes nunca se ven afectados.',
    'acl.listLabel': 'Direcciones permitidas', 'acl.listPh': 'Una por línea; una IP o una red como 203.0.113.7 o 203.0.113.0/24',
    'acl.loopbackNote': 'La loopback (127.0.0.1 / ::1) siempre está permitida, para iniciar sesión desde el servidor y recuperar el acceso.',
    'acl.errEmpty': 'Añade al menos una dirección permitida',
    'emerg.moduleTitle': 'Finalizar todos los chats + pausar la atención', 'emerg.toggle': 'Activar esta función',
    'emerg.hint': 'Al activarlo, aparece un botón «Finalizar todos los chats» junto a la barra de estado superior: un clic termina todas las conversaciones activas y en cola y pausa la atención a nuevos visitantes. Al desactivarlo, el botón se oculta; si la atención está pausada, desactivarlo también la reanuda automáticamente.',
    'ticket.moduleTitle': 'Tickets de soporte', 'ticket.toggle': 'Activar tickets',
    'ticket.hint': 'Si se desactiva, la consola oculta la entrada «Tickets» y el botón «Crear ticket» del chat.',
    'status.online': 'En línea', 'status.busy': 'Ocupado', 'status.offline': 'Desconectado',
    'stats.queued': 'Cola', 'stats.open': 'Activas', 'stats.online': 'En línea', 'stats.busy': 'Ocupados',
    'stats.offline': 'Desconectados', 'stats.visitors': 'Visitantes',
    'agent.load': '{n} chats', 'queue.empty': 'Nadie esperando',
    'notice.newMessage': 'Nuevo mensaje de {name}', 'notice.transferred': 'Transferido a {name}',
    'notice.closed': 'Conversación cerrada', 'notice.claimed': '{name} atendido', 'notice.assigned': 'Asignado a {name}', 'notice.failed': 'Error: {msg}',
    'sys.queued': 'El visitante entró en la cola', 'sys.assigned': 'Un agente se unió', 'sys.transferred': 'Conversación transferida',
    'sys.closed': 'Conversación cerrada', 'sys.agent_offline': 'Agente desconectado, vuelve a la cola',
    'sys.queue_timeout': 'Conversación cerrada automáticamente tras esperar demasiado',
    'sys.idle_timeout': 'Conversación cerrada automáticamente tras un periodo de inactividad',
    'nav.faq': 'Respuestas rápidas', 'faq.hint': 'Hasta 24 entradas. Deja «Responde a» vacío para una pregunta de nivel superior; si apuntas a otra fila, solo aparecerá tras esa respuesta.',
    'faq.question': 'Pregunta', 'faq.answer': 'Respuesta', 'faq.parent': 'Responde a', 'faq.parentRoot': '— Nivel superior',
    'faq.flowTitle': 'Recorrido del visitante', 'faq.flowHint': 'El visitante ve una sola pregunta a la vez, en este orden.', 'faq.flowEmpty': 'Aún no hay preguntas: añade una abajo.',
    'faq.save': 'Guardar configuración', 'faq.add': 'Añadir pregunta',
    'canned.title': 'Respuestas predefinidas', 'canned.hint': 'Plantillas de respuesta reutilizables que los agentes pueden insertar con un clic en el cuadro de mensaje.',
    'canned.add': 'Añadir respuesta', 'canned.titleCol': 'Título', 'canned.contentCol': 'Contenido',
    'canned.save': 'Guardar', 'canned.delete': 'Eliminar', 'canned.empty': 'No hay respuestas predefinidas. Añade una desde la parte superior derecha.',
    'canned.pickerEmpty': 'Sin respuestas predefinidas', 'canned.toggle': 'Insertar respuesta predefinida',
    'canned.autoReply': 'Respuesta automática por palabra clave', 'canned.keywordsCol': 'Palabras clave', 'canned.keywordsPh': 'Separadas por comas',
    'tk.title': 'Tickets', 'tk.new': 'Nuevo ticket', 'tk.newSubject': 'Ticket sin título', 'tk.mine': 'Asignados a mí',
    'tk.searchPh': 'Buscar tickets', 'tk.selectOne': 'Selecciona un ticket para ver sus detalles.', 'tk.empty': 'Aún no hay tickets.', 'tk.noActivity': 'Aún no hay actividad.',
    'tk.thread': 'Actividad', 'tk.subjectPh': 'Asunto del ticket', 'tk.status': 'Estado', 'tk.priority': 'Prioridad',
    'tk.assignee': 'Asignado a', 'tk.category': 'Categoría', 'tk.categoryPh': 'p. ej. Reembolso, Error',
    'tk.replyPh': 'Escribe una respuesta o una nota interna…', 'tk.internal': 'Nota interna', 'tk.internalTag': 'Interno', 'tk.send': 'Añadir', 'tk.delete': 'Eliminar',
    'tk.fromChat': 'Crear ticket', 'tk.createdFromChat': 'Ticket creado', 'tk.filterAll': 'Todos', 'tk.unassigned': 'Sin asignar', 'tk.system': 'Sistema',
    'tk.created': 'Creado', 'tk.updated': 'Actualizado', 'tk.visitor': 'Visitante', 'tk.creator': 'Creado por', 'tk.conversation': 'Desde el chat', 'tk.resolved': 'Resuelto',
    'tk.status.new': 'Nuevo', 'tk.status.open': 'Abierto', 'tk.status.pending': 'Pendiente', 'tk.status.resolved': 'Resuelto', 'tk.status.closed': 'Cerrado',
    'tk.priority.low': 'Baja', 'tk.priority.normal': 'Normal', 'tk.priority.high': 'Alta', 'tk.priority.urgent': 'Urgente',
    'ld.title': 'Prospectos', 'ld.mine': 'Asignados a mí', 'ld.searchPh': 'Buscar prospectos',
    'ld.selectOne': 'Selecciona un prospecto para ver su detalle.', 'ld.empty': 'Aún no hay prospectos.', 'ld.noActivity': 'Aún no hay actividad.', 'ld.delete': 'Eliminar',
    'ld.status': 'Estado', 'ld.grade': 'Nivel', 'ld.owner': 'Responsable', 'ld.unassigned': 'Sin asignar', 'ld.timeline': 'Actividad',
    'ld.score': 'Puntuación', 'ld.channel': 'Canal', 'ld.email': 'Correo', 'ld.phone': 'Teléfono', 'ld.company': 'Empresa',
    'ld.message': 'Necesidad', 'ld.source': 'Atribución', 'ld.fields': 'Detalles', 'ld.created': 'Creado', 'ld.updated': 'Actualizado',
    'ld.visitor': 'Visitante', 'ld.conversation': 'Desde el chat', 'ld.filterAll': 'Todos',
    'ld.status.new': 'Nuevo', 'ld.status.contacted': 'Contactado', 'ld.status.qualified': 'Cualificado', 'ld.status.won': 'Ganado', 'ld.status.lost': 'Perdido',
    'ld.grade.A': 'Nivel A', 'ld.grade.B': 'Nivel B', 'ld.grade.C': 'Nivel C', 'ld.grade.D': 'Nivel D',
    'ld.event.captured': 'Capturado', 'ld.event.merged': 'Fusionado', 'ld.event.status': 'Estado cambiado', 'ld.event.grade': 'Nivel cambiado', 'ld.event.owner': 'Responsable cambiado', 'ld.event.ticket': 'Ticket creado',
    'settings.sec.leads': 'Prospectos', 'settings.sec.leadsHint': 'Configura el formulario de captura y las reglas de cualificación; los cambios se aplican al guardar.',
    'lead.captureTitle': 'Formulario previo al chat', 'lead.captureHint': 'Los visitantes rellenan el formulario antes de chatear; los datos de contacto se convierten en un prospecto.',
    'lead.enabled': 'Activar captura', 'lead.formTitle': 'Título del formulario', 'lead.formIntro': 'Introducción',
    'lead.fieldsTitle': 'Campos del formulario', 'lead.fieldsAdd': 'Añadir campo', 'lead.col.label': 'Etiqueta', 'lead.col.key': 'Clave', 'lead.col.type': 'Tipo', 'lead.col.required': 'Obligatorio', 'lead.col.enabled': 'Activo', 'lead.col.options': 'Opciones (separadas por comas)',
    'lead.type.text': 'Texto', 'lead.type.email': 'Correo', 'lead.type.phone': 'Teléfono', 'lead.type.company': 'Empresa', 'lead.type.textarea': 'Área de texto', 'lead.type.select': 'Desplegable',
    'lead.rulesTitle': 'Reglas de cualificación', 'lead.rulesHint': 'Las reglas que coinciden suman puntos; el total decide el nivel.', 'lead.rulesAdd': 'Añadir regla',
    'lead.col.ruleLabel': 'Regla', 'lead.col.field': 'Campo', 'lead.col.operator': 'Condición', 'lead.col.value': 'Valor', 'lead.col.points': 'Puntos',
    'lead.op.contains': 'contiene', 'lead.op.equals': 'igual a', 'lead.op.not_empty': 'con valor',
    'lead.thresholdTitle': 'Umbrales de nivel', 'lead.thresholdHint': 'Un total igual o superior a un umbral otorga ese nivel; mantén A ≥ B ≥ C.', 'lead.thresholdA': 'Umbral nivel A', 'lead.thresholdB': 'Umbral nivel B', 'lead.thresholdC': 'Umbral nivel C',
    'lead.autoTicketTitle': 'Ticket automático', 'lead.autoTicketEnable': 'Crear un ticket cuando un prospecto alcanza el nivel configurado', 'lead.autoTicketGrade': 'Nivel de activación', 'lead.autoTicketNone': 'Desactivado',
    'lead.save': 'Guardar configuración',
    'settings.title': 'Configuración del sitio', 'settings.hint': 'Gestiona las respuestas rápidas y la navegación del panel en un solo lugar.',
    'settings.navTitle': 'Grupos',
    'settings.sec.visitor': 'Experiencia del visitante', 'settings.sec.visitorHint': 'Todo lo que un visitante ve y oye al abrir un chat: mensaje de bienvenida, idioma de la interfaz y el flujo de respuestas rápidas.',
    'settings.sec.agents': 'Eficiencia del agente', 'settings.sec.agentsHint': 'Las herramientas que usan los agentes al responder: respuestas predefinidas y entradas de navegación del panel.',
    'settings.sec.team': 'Equipo y acceso', 'settings.sec.teamHint': 'Abre puestos para tu equipo y asigna sus roles.',
    'settings.sec.channels': 'Canales', 'settings.sec.channelsHint': 'Conecta el correo y el SMS para que los visitantes te contacten por más canales.',
    'ch.emailTitle': 'Canal de correo', 'ch.emailEnable': 'Activar canal de correo',
    'ch.emailHint': 'Al activarlo, las respuestas de los agentes se envían al visitante directamente desde el buzón configurado aquí.',
    'ch.fromName': 'Nombre del remitente', 'ch.fromAddress': 'Dirección de envío',
    'ch.smtpHost': 'Host SMTP', 'ch.smtpPort': 'Puerto SMTP', 'ch.smtpUser': 'Usuario SMTP', 'ch.smtpPassword': 'Contraseña SMTP',
    'ch.smtpMode': 'Cifrado', 'ch.mode.starttls': 'STARTTLS', 'ch.mode.tls': 'TLS', 'ch.mode.plain': 'Ninguno',
    'ch.imapEnable': 'Recibir correo de los visitantes (sondeo IMAP)', 'ch.imapHost': 'Host IMAP', 'ch.imapPort': 'Puerto IMAP', 'ch.imapUser': 'Usuario IMAP', 'ch.imapPassword': 'Contraseña IMAP',
    'ch.smsTitle': 'Canal de SMS', 'ch.smsEnable': 'Activar canal de SMS',
    'ch.smsHint': 'Al activarlo, las respuestas de los agentes se envían por SMS a través del proveedor elegido.',
    'ch.provider': 'Proveedor', 'ch.webhookSecret': 'Secreto del webhook',
    'ch.accountSid': 'Account SID', 'ch.authToken': 'Auth Token', 'ch.fromNumber': 'Número de envío',
    'ch.accessKeyId': 'AccessKey ID', 'ch.accessKeySecret': 'AccessKey Secret', 'ch.signName': 'Firma del SMS', 'ch.templateCode': 'Código de plantilla',
    'ch.inboundUrl': 'URL del webhook de SMS entrante', 'ch.secretSaved': 'Guardado, deja en blanco para no cambiar',
    'ch.state.off': 'Desactivado', 'ch.state.unset': 'Incompleto', 'ch.state.ok': 'Correcto', 'ch.state.error': 'Error', 'ch.save': 'Guardar canales',
    'greeting.title': 'Mensaje de bienvenida', 'greeting.hint': 'El primer mensaje que envía un agente cuando un visitante abre un chat nuevo. Déjalo vacío para usar el valor predeterminado del idioma del visitante.',
    'greeting.placeholder': 'p. ej. ¡Hola! ¿En qué puedo ayudarte?',
    'locale.title': 'Idioma del widget', 'locale.hint': 'Idioma que ven los visitantes. «Auto» sigue el idioma del navegador de cada visitante.',
    'locale.auto': 'Automático (navegador)',
    'seats.title': 'Puestos de agente', 'seats.hint': 'Abre varios puestos para tu equipo; los visitantes se asignan a los agentes en línea.',
    'seats.name': 'Nombre visible', 'seats.username': 'Usuario', 'seats.password': 'Contraseña', 'seats.role': 'Rol',
    'seats.status': 'Estado', 'seats.max': 'Conversaciones simultáneas', 'seats.create': 'Crear puesto', 'seats.online': 'En línea',
    'seats.created': 'Puesto creado', 'seats.errUsername': 'El usuario debe tener al menos 3 caracteres', 'seats.errPassword': 'La contraseña debe tener al menos 8 caracteres',
    'nav.title': 'Navegación del panel', 'nav.hint': 'Hasta 8 entradas en la barra superior. Las vistas integradas se conservan siempre.',
    'nav.label': 'Etiqueta', 'nav.target': 'Destino', 'nav.add': 'Añadir entrada',
    'nav.inbox': 'Bandeja', 'nav.settings': 'Configuración', 'nav.marketplace': 'Marketplace',
    'market.title': 'Marketplace',
    'market.hint': 'Explora extensiones de Plugins, Skills y MCP. Solo vista previa: la instalación y la configuración aún no están disponibles.',
    'market.tab.plugins': 'Plugins', 'market.tab.skills': 'Skills', 'market.tab.mcp': 'MCP',
    'market.install': 'Instalar', 'market.soon': 'Próximamente',
    'nav.dashboard': 'Vista en vivo', 'nav.reports': 'Informes', 'nav.audit': 'Registro de auditoría', 'nav.knowledge': 'Base de conocimiento',
    'ms.nav': 'Búsqueda', 'ms.title': 'Búsqueda de mensajes', 'ms.hint': 'Busca por palabra clave en los mensajes entre visitantes y agentes. Haz clic en un resultado para abrir la conversación.',
    'ms.placeholder': 'Buscar en los mensajes', 'ms.empty': 'No hay mensajes coincidentes', 'ms.noQuery': 'Escribe una palabra clave para buscar.',
    'ms.count': '{n} resultados', 'ms.visitor': 'Visitante', 'ms.agent': 'Agente',
    'dash.title': 'Vista en vivo', 'dash.hint': 'Vista en vivo de la cola, las conversaciones y los agentes. Se actualiza cada 15 segundos.',
    'dash.active': 'En curso', 'dash.waiting': 'En espera', 'dash.online': 'En línea', 'dash.busy': 'Ocupado',
    'dash.offline': 'Desconectado', 'dash.visitors': 'Visitantes', 'dash.empty': 'Sin datos', 'dash.noqueue': 'Nadie esperando',
    'dash.window': 'Últimos 30 días', 'dash.volume': 'Conversaciones por día', 'dash.perf': 'Rendimiento por agente', 'dash.peak': 'Pico', 'dash.updated': 'act.',
    'rep.title': 'Informes', 'rep.hint': 'Conversaciones, mensajes, tiempo de respuesta y satisfacción en un rango de fechas.',
    'rep.from': 'Desde', 'rep.to': 'Hasta', 'rep.apply': 'Consultar', 'rep.export': 'Exportar CSV',
    'rep.conversations': 'Conversaciones', 'rep.closed': 'Cerradas', 'rep.messages': 'Mensajes',
    'rep.ratings': 'Valoraciones', 'rep.avgRating': 'Nota media', 'rep.avgFirst': '1ª respuesta', 'rep.avgResolution': 'Duración media',
    'rep.perAgent': 'Por agente', 'rep.agent': 'Agente', 'rep.convs': 'Conversaciones', 'rep.msgs': 'Mensajes', 'rep.avgResp': '1ª respuesta', 'rep.rating': 'Nota',
    'rep.daily': 'Tendencia diaria', 'rep.none': 'Sin datos en este rango',
    'audit.title': 'Registro de auditoría', 'audit.hint': 'Acciones privilegiadas del back-office. Visible solo para administradores.',
    'audit.time': 'Hora', 'audit.actor': 'Autor', 'audit.action': 'Acción', 'audit.target': 'Objetivo', 'audit.detail': 'Detalle', 'audit.empty': 'Sin registros',
    'kb.title': 'Base de conocimiento', 'kb.new': 'Nuevo artículo', 'kb.search': 'Buscar artículos', 'kb.entries': 'Artículos', 'kb.allEntries': 'Todos los artículos', 'kb.categories': 'Categorías',
    'kb.published': 'Publicado', 'kb.draft': 'Borrador', 'kb.stale': 'Obsoleto',
    'kb.staleOver90': 'Obsoleto 90d+', 'kb.needsReview': 'Requiere revisión', 'kb.zeroHits': 'Sin accesos · 7d',
    'kb.articles': 'Artículos', 'kb.hits7d': 'Accesos 7d', 'kb.selfServeMetric': 'Auto-resuelto', 'kb.stale90': 'Obsoleto 90d+',
    'kb.sessions': 'Sesiones', 'kb.selfServed': 'Auto-resuelto', 'kb.escalated': 'Escalado', 'kb.resolvedByAgent': 'Resuelto por agente',
    'kb.byCategory': 'Auto-resolución por categoría', 'kb.byCategoryNote': 'accesos, últimos 7 días · sample data',
    'kb.all': 'Todos', 'kb.colTitle': 'Título', 'kb.colCategory': 'Categoría', 'kb.colStatus': 'Estado', 'kb.colHits': 'Accesos 7d', 'kb.colSelf': 'Auto-resuelto', 'kb.colCsat': 'CSAT', 'kb.colUpdated': 'Actualizado',
    'kb.empty': 'Ningún artículo coincide con este filtro.',
    'kb.lede': 'Respuestas que resuelven dudas antes de necesitar un agente. <b>3.056</b> sesiones auto-resueltas en los últimos 7 días — <b>63,4 %</b> de todo lo que llegó a la cola.',
    'profile.title': 'Perfil del visitante', 'profile.channel': 'Canal', 'profile.firstSeen': 'Primera visita', 'profile.lastSeen': 'Última visita',
    'profile.convs': 'Conversaciones', 'profile.msgs': 'Mensajes', 'profile.rating': 'Última nota', 'profile.none': 'Ninguno',
    'profile.note': 'Nota', 'profile.notePlaceholder': 'Nota interna, oculta para el visitante', 'profile.noteSave': 'Guardar',
    'profile.noteSaved': 'Nota guardada', 'profile.noteUpdated': 'Actualizada por {by} · {time}',
    'channel.web': 'Web', 'channel.email': 'Correo', 'channel.whatsapp': 'WhatsApp', 'channel.wechat': 'WeChat', 'channel.app': 'App',
    'rating.none': 'Sin valorar',
    'seats.edit': 'Editar', 'seats.changepw': 'Restablecer contraseña', 'seats.delete': 'Eliminar', 'seats.save': 'Guardar', 'seats.cancel': 'Cancelar',
    'seats.updated': 'Puesto actualizado', 'seats.deleted': 'Puesto eliminado', 'seats.pwUpdated': 'Contraseña restablecida',
    'seats.confirmDelete': '¿Eliminar este agente?', 'seats.newPassword': 'Nueva contraseña (mín. 8 caracteres)',
    'sec.kicker': 'Seguridad de la cuenta', 'sec.open': 'Seguridad de la cuenta', 'sec.title': 'Vincular Google Authenticator',
    'sec.scanHint': 'Escanea el código QR con Google Authenticator o una app compatible y luego introduce el código de 6 dígitos.',
    'sec.secret': 'Clave secreta', 'sec.code': 'Código de verificación', 'sec.enable': 'Confirmar', 'sec.errCode': 'Introduce el código de 6 dígitos',
    'sec.enabled': 'Google Authenticator vinculado. El próximo inicio de sesión pedirá un código.', 'sec.disableTitle': 'Desvincular Google Authenticator',
    'sec.disableHint': 'Al desvincular, la cuenta vuelve al captcha aritmético. Introduce tu contraseña para confirmar.', 'sec.disable': 'Desvincular',
    'sec.disabled': 'Google Authenticator desvinculado', 'sec.bound': 'Vinculado', 'sec.boundHint': 'Esta cuenta ha vinculado Google Authenticator',
    'sec.reset': 'Restablecer código', 'sec.resetTitle': 'Restablecer Google Authenticator',
    'sec.resetHint': 'Al restablecer, este agente vuelve al captcha aritmético y se borra su vinculación.', 'sec.resetDone': 'Authenticator restablecido para esta cuenta',
    'seats.delTitle': 'Eliminar puesto', 'seats.removeAfter': 'Tras eliminar', 'seats.removeNoLogin': 'No podrá acceder', 'seats.removeKeep': 'historial conservado',
    'stop.button': 'Terminar todo', 'stop.resume': 'Reanudar la recepción', 'stop.pausedBadge': 'Recepción en pausa',
    'stop.confirmTitle': 'Terminar todas las conversaciones', 'stop.confirmBody': 'Esto finaliza de inmediato todas las conversaciones abiertas y en cola, y pausa la recepción de nuevos visitantes, que verán la conversación finalizada. No se puede deshacer.', 'stop.confirmOk': 'Terminar todo',
    'stop.done': 'Recepción en pausa — {n} conversaciones finalizadas', 'stop.resumed': 'Recepción reanudada', 'stop.failed': 'Error: {msg}',
    'dlg.close': 'Cerrar', 'dlg.cancel': 'Cancelar',
    'action.up': 'Subir', 'action.down': 'Bajar', 'action.remove': 'Eliminar'
  }
};

const STORE_KEYS = { token: 'textai.token', theme: 'textai.theme', locale: 'textai.locale', view: 'textai.view', section: 'textai.cfgSection' };
const MAX_FAQS = 24;
const MAX_NAV = 8;
const BUILTIN_VIEWS = ['inbox', 'settings', 'marketplace', 'dashboard', 'knowledge', 'reports', 'audit', 'searchview', 'tickets', 'leads', 'database'];

// Rows are identified by a client-side key while editing so a parent link
// survives adding, removing and reordering rows. Ids are only assigned on save.
let faqKeySeq = 0;
const TABS = [
  { id: 'open', key: 'tabs.active' },
  { id: 'mine', key: 'tabs.mine' },
  { id: 'queued', key: 'tabs.queued' },
  { id: 'closed', key: 'tabs.closed' }
];

// Quick-reaction palette offered in the reply box, matching the visitor widget.
const EMOJIS = ['😀', '😂', '😍', '😎', '🤝', '👍', '🔥', '🎉', '❤️', '🙏', '👀', '😊'];

// Mirrors the server-side upload cap so an oversized image is refused before it
// is ever sent.
const MAX_IMAGE_BYTES = 10 * 1024 * 1024;

// Icon set "Glyph-as-Chart" (design-demos/icons/dir-a.html). Each glyph is a
// small measured figure drawn on a 24x24 grid: hairline ink strokes with square
// caps, plus exactly one signal-blue element marking the current value.
// The blue element is styled by .ic-line / .ic-solid / .ic-dot in admin.css so
// it follows --primary across themes.
const SVG_OPEN = '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="square" stroke-linejoin="miter">';
const ICONS = {
  inbox: SVG_OPEN + '<path d="M3.5 6.5h13"/><path class="ic-line" d="M5.5 9.5h9" stroke-width="2"/><path d="M3.5 13.5h17v6h-17z"/><path d="M3.5 13.5h4.3l1.2 2h6l1.2-2h4.3"/></svg>',
  settings: SVG_OPEN + '<path d="M4 7.5h16M4 12h16M4 16.5h16"/><path class="ic-line" d="M16 5.8v3.4" stroke-width="2.4"/><path d="M10 10.3v3.4M7 14.8v3.4"/></svg>',
  link: SVG_OPEN + '<path d="M10 4.5H5.5v14h14V14"/><path d="M13.5 4.5h6.5V11"/><path class="ic-line" d="M20 4.5 12.5 12" stroke-width="2"/></svg>',
  marketplace: SVG_OPEN + '<rect class="ic-solid" x="3.5" y="3.5" width="7" height="7"/><rect x="13.5" y="3.5" width="7" height="7"/><rect x="3.5" y="13.5" width="7" height="7"/><rect x="13.5" y="13.5" width="7" height="7"/></svg>',
  dashboard: SVG_OPEN + '<path d="M3.5 17a8.5 8.5 0 0 1 17 0"/><path d="M3.5 17h3M17.5 17h3M12 8.5v1.6"/><path class="ic-line" d="M12 17l4.6-4.6" stroke-width="2.2"/></svg>',
  reports: SVG_OPEN + '<path d="M4 20h17"/><rect x="4.5" y="15" width="3" height="5"/><rect x="9" y="12" width="3" height="8"/><rect x="13.5" y="9.5" width="3" height="10.5"/><rect class="ic-solid" x="18" y="6" width="3" height="14"/></svg>',
  audit: SVG_OPEN + '<rect class="ic-solid" x="3.5" y="5.5" width="3" height="3"/><path d="M9 7h11.5"/><rect x="3.5" y="11" width="3" height="3"/><path d="M9 12.5h11.5"/><rect x="3.5" y="16.5" width="3" height="3"/><path d="M9 18h8"/></svg>',
  knowledge: SVG_OPEN + '<path d="M4 4.5h6.5a2 2 0 0 1 2 2V20a2 2 0 0 0-2-2H4Z"/><path d="M20 4.5h-5.5a2 2 0 0 0-2 2V20a2 2 0 0 1 2-2H20Z"/><path class="ic-line" d="M7 8.5h2.5M7 11.5h2.5"/></svg>',
  searchview: SVG_OPEN + '<circle cx="10.5" cy="10.5" r="6.5"/><path class="ic-line" d="M15.4 15.4 20.5 20.5" stroke-width="2.2"/></svg>',
  tickets: SVG_OPEN + '<path d="M4 5.5h16v13H4z"/><path class="ic-line" d="M8 5.5v13" stroke-width="2"/><path d="M11 9h6M11 12h6M11 15h3.5"/></svg>',
  leads: SVG_OPEN + '<path d="M4 5.5h16v13H4z"/><circle class="ic-line" cx="9" cy="10.5" r="2.2"/><path d="M5.6 16.2c.9-1.7 2.1-2.6 3.4-2.6s2.5.9 3.4 2.6"/><path d="M15 9.5h4M15 12.5h4M15 15.5h2.5"/></svg>',
  database: SVG_OPEN + '<ellipse cx="12" cy="6" rx="7.5" ry="3"/><path d="M4.5 6v12c0 1.7 3.4 3 7.5 3s7.5-1.3 7.5-3V6"/><path class="ic-line" d="M4.5 12c0 1.7 3.4 3 7.5 3s7.5-1.3 7.5-3" stroke-width="2"/></svg>'
};

const CHAT_EMPTY_ICON = SVG_OPEN + '<path d="M4 5.5h16v10H10L6 19v-3.5H4z"/><circle class="ic-dot" cx="9" cy="10.5" r="1.15"/><circle cx="12" cy="10.5" r="1.15" fill="currentColor" stroke="none"/><circle cx="15" cy="10.5" r="1.15" fill="currentColor" stroke="none"/></svg>';

function navIcon(target) {
  if (target === 'inbox') return ICONS.inbox;
  if (target === 'settings') return ICONS.settings;
  if (target === 'marketplace') return ICONS.marketplace;
  if (target === 'dashboard') return ICONS.dashboard;
  if (target === 'knowledge') return ICONS.knowledge;
  if (target === 'reports') return ICONS.reports;
  if (target === 'audit') return ICONS.audit;
  if (target === 'searchview') return ICONS.searchview;
  if (target === 'tickets') return ICONS.tickets;
  if (target === 'leads') return ICONS.leads;
  if (target === 'database') return ICONS.database;
  return ICONS.link;
}

const state = {
  token: localStorage.getItem(STORE_KEYS.token) || '',
  agent: null,
  locale: localStorage.getItem(STORE_KEYS.locale) || detectLocale(),
  theme: localStorage.getItem(STORE_KEYS.theme) || preferredTheme(),
  view: 'inbox',
  tab: 'open',
  search: '',
  conversations: [],
  agents: [],
  queue: [],
  stats: {},
  siteConfig: null,
  // Feature switches read from the public widget config, so both admins and
  // regular agents can hide a module's entry points when an operator turns it
  // off. Unknown until the first fetch, which reads as "off".
  features: null,
  current: null,
  messages: [],
  // Threads already opened in this session, keyed by conversation id, so
  // switching back to a conversation repaints from memory instead of waiting
  // on another round trip.
  threads: {},
  ws: null,
  reconnect: 0,
  unreadTotal: 0,
  titleTimer: null,
  captchaEnabled: false,
  captchaMethod: 'none',
  captchaId: '',
  companyRequired: false,
  companyName: '',
  report: null,
  dashReport: null,
  audit: [],
  profile: null,
  profileVisitorId: '',
  kbFilter: { status: 'all', cat: 'all', q: '' },
  ms: { keyword: '', results: [] },
  db: null,
  chatSearch: { q: '', matches: [], active: 0 },
  tickets: [],
  ticketCounts: {},
  ticketFilter: { status: '', priority: '', mine: false, q: '' },
  ticketDetail: null,
  leads: [],
  leadGrades: {},
  leadFilter: { grade: '', mine: false, q: '' },
  leadDetail: null,
  leadConfig: null,
  settingsSection: localStorage.getItem(STORE_KEYS.section) || 'visitor'
};

const el = {};
let refreshTimer = null;

/* ------------------------------------------------------------------ utils */

function esc(value) {
  return String(value == null ? '' : value)
    .replace(/[&<>"]/g, (ch) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' }[ch]));
}

function t(key, vars) {
  const table = I18N[state.locale] || I18N.en;
  const text = table[key] || I18N.en[key] || key;
  return Object.keys(vars || {}).reduce((acc, k) => acc.split('{' + k + '}').join(vars[k]), text);
}

function detectLocale() {
  const lang = (navigator.language || 'en').replace('_', '-');
  if (I18N[lang]) return lang;
  const short = lang.split('-')[0];
  return Object.keys(I18N).find((k) => k.split('-')[0] === short) || 'en';
}

function preferredTheme() {
  /* The console is a dark-first instrument panel; the daylight sheet is an
     explicit opt-in through the theme toggle. */
  return 'dark';
}

function uid(prefix) {
  return prefix + '_' + Date.now().toString(36) + Math.random().toString(36).slice(2, 8);
}

function initials(name) {
  const clean = (name || '').trim();
  return clean ? clean.slice(0, 1).toUpperCase() : 'V';
}

// visitorBaseName is the visitor's human-readable name before any note prefix.
// It mirrors the server's visitorName and falls back to the id tail (no
// "Visitor" word, so anonymous visitors read as a bare id such as "ca8f").
function visitorBaseName(conv) {
  if (!conv) return t('chat.visitor');
  return conv.visitorName || String(conv.visitorId || '').slice(-4);
}

// visitorNoteTag is the first four characters of the agent's private remark,
// shown in front of the visitor name so operators can spot flagged visitors at
// a glance. Returns an empty string when the visitor has no note.
function visitorNoteTag(conv) {
  const note = ((conv && conv.visitorNote) || '').trim();
  return note ? [...note].slice(0, 4).join('') : '';
}

// visitorLabel is the full display name: the note tag first, then a dash, then
// the base name (e.g. "JJ-ca8f"); the bare base name when there is no note.
function visitorLabel(conv) {
  const tag = visitorNoteTag(conv);
  const base = visitorBaseName(conv);
  return tag ? tag + '-' + base : base;
}

function timeText(iso) {
  if (!iso) return '';
  return new Date(iso).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
}

// Day key buckets messages for the thread's date separators.
function dayKey(iso) {
  const d = new Date(iso);
  return d.getFullYear() + '-' + d.getMonth() + '-' + d.getDate();
}

function dayLabel(iso) {
  return new Date(iso).toLocaleDateString([], { year: 'numeric', month: 'short', day: 'numeric' });
}

function dateTimeText(iso) {
  if (!iso) return '';
  const d = new Date(iso);
  return d.toLocaleDateString([], { month: 'short', day: 'numeric' }) + ' ' + d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
}

function api(path, options) {
  const opts = Object.assign({ headers: {} }, options || {});
  opts.headers['Content-Type'] = 'application/json';
  if (state.token) opts.headers.Authorization = 'Bearer ' + state.token;
  return fetch(path, opts).then(async (res) => {
    const body = await res.json().catch(() => ({}));
    // A 401 means the token is no longer accepted: it expired, the account was
    // disabled, or — single sign-on — it signed in somewhere else and this
    // console was superseded. Drop the stale session and return to the gate.
    if (res.status === 401 && state.token) {
      endSession(body.code === 'session_superseded' ? t('login.superseded') : '');
    }
    if (!res.ok) throw new Error(body.message || res.statusText);
    return body;
  });
}

// endSession tears the signed-in state down and returns to the login gate. It
// is the shared exit for an explicit sign-out and for a token the server has
// stopped accepting.
function endSession(message) {
  if (state.ws) { state.ws.close(); state.ws = null; }
  clearInterval(state.pollTimer);
  state.token = '';
  state.agent = null;
  localStorage.removeItem(STORE_KEYS.token);
  showLogin();
  if (message) {
    el.loginError.textContent = message;
    el.loginError.hidden = false;
  }
}

function toast(message) {
  el.toast.textContent = message;
  el.toast.hidden = false;
  clearTimeout(el.toast._timer);
  el.toast._timer = setTimeout(() => { el.toast.hidden = true; }, 2600);
}

/* ------------------------------------------------------------- localising */

function applyI18n() {
  document.documentElement.lang = state.locale;
  document.querySelectorAll('[data-i18n]').forEach((node) => {
    node.textContent = t(node.getAttribute('data-i18n'));
  });
  document.querySelectorAll('[data-i18n-attr]').forEach((node) => {
    const [attr, key] = node.getAttribute('data-i18n-attr').split(':');
    node.setAttribute(attr, t(key));
  });
  el.statusSelect.options[0].text = t('status.online');
  el.statusSelect.options[1].text = t('status.busy');
  renderLoginLang();
  if (!state.current) {
    el.chatTitle.textContent = t('chat.empty');
    renderChatEmpty();
  }
  renderViewTitle();
  renderTabs();
  renderTopnav();
  renderRowActions();
  renderFAQParents();
  renderFAQFlow();
  renderDetail();
  if (state.profile) renderProfile(state.profile);
  if (state.view === 'marketplace') renderMarketplace();
  if (state.view === 'dashboard') renderDashboard();
  if (state.view === 'knowledge') renderKnowledge();
  if (state.view === 'reports') renderReports();
  if (state.view === 'audit') renderAudit();
  if (state.view === 'searchview') renderSearchResults();
  if (state.view === 'tickets') { renderTicketTabs(); renderTicketList(); renderTicketDetail(); }
  if (state.view === 'leads') { renderLeadTabs(); renderLeadList(); renderLeadDetail(); }
  if (state.db) renderDBStatus();
}

function renderLoginLang() {
  if (!el.loginLang) return;
  const zh = (state.locale || '').indexOf('zh') === 0;
  el.loginLang.textContent = zh ? 'EN' : '中文';
  el.loginLang.setAttribute('aria-label', zh ? 'Switch to English' : '切换到中文');
}

// setLocale switches the console language, persists the choice and repaints
// every translated node. The in-app select and the login-card toggle share it.
function setLocale(code) {
  if (!I18N[code]) return;
  state.locale = code;
  localStorage.setItem(STORE_KEYS.locale, code);
  el.localeSelect.value = code;
  applyI18n();
  renderList();
  renderAgents();
  renderChatHead();
  // applyI18n resets the shared challenge label/placeholder to the arithmetic
  // wording, so repaint it for the method actually in force.
  if (state.captchaMethod && el.captchaField && !el.login.hidden) applyCaptchaMethod();
  // The channel health badges carry translated labels that applyI18n resets,
  // so repaint them from the last known status.
  if (state.channelStatus) fillChannelStatus(state.channelStatus);
}

function applyTheme() {
  document.documentElement.setAttribute('data-theme', state.theme);
  localStorage.setItem(STORE_KEYS.theme, state.theme);
}

/* ------------------------------------------------------------------- boot */

function boot() {
  cacheElements();
  applyTheme();
  buildLocaleSelect();
  buildWidgetLocaleSelect();
  buildStatusSelect();
  buildEmojiPicker();
  buildTabs();
  state.locale = I18N[state.locale] ? state.locale : 'en';
  el.localeSelect.value = state.locale;
  applyI18n();
  bindEvents();
  registerServiceWorker();
  updateInstallButton();

  if (state.token) {
    api('/api/v1/auth/me')
      .then((body) => { state.agent = body.agent; state.companyName = body.companyName || ''; showApp(); })
      .catch(() => { if (state.token) endSession(''); });
  } else {
    showLogin();
  }
}

function cacheElements() {
  const id = (name) => document.getElementById(name);
  Object.assign(el, {
    login: id('login'), loginForm: id('login-form'), loginUser: id('login-user'),
    loginPass: id('login-pass'), loginError: id('login-error'),
    captchaField: id('captcha-field'), captchaInput: id('login-captcha'), captchaImage: id('captcha-image'),
    captchaLabel: id('captcha-label'),
    companyField: id('company-field'), loginCompany: id('login-company'), loginLang: id('login-lang'),
    app: id('app'), meName: id('me-name'), mePresence: id('me-presence'), railAvatar: id('rail-avatar'),
    companyTag: id('company-tag'),
    viewTitle: id('view-title'), stats: id('stats'), topnav: id('topnav'),
    statusSelect: id('status-select'), localeSelect: id('locale-select'),
    installApp: id('install-app'),
    themeToggle: id('theme-toggle'), logout: id('logout'),
    deskStop: id('desk-stop'), deskPausedBadge: id('desk-paused-badge'),
    layout: id('layout'), settings: id('settings'), marketplace: id('marketplace'),
    marketTabs: id('market-tabs'), marketGrid: id('market-grid'),
    dashboard: id('dashboard'), reports: id('reports'), audit: id('audit'),
    knowledge: id('knowledge'),
    database: id('database'), dbBanner: id('db-banner'), dbBannerText: id('db-banner-text'), dbBannerOpen: id('db-banner-open'),
    dbStateBadge: id('db-state-badge'), dbStatusNote: id('db-status-note'), dbRetest: id('db-retest'),
    dbFormCard: id('db-form-card'), dbDisabledNote: id('db-disabled-note'),
    dbDriver: id('db-driver'), dbHost: id('db-host'), dbPort: id('db-port'), dbName: id('db-name'),
    dbUser: id('db-user'), dbPassword: id('db-password'), dbSSLMode: id('db-sslmode'), dbMigrate: id('db-migrate'),
    dbError: id('db-error'), dbTest: id('db-test'), dbSave: id('db-save'), dbClear: id('db-clear'),
    searchview: id('searchview'), msInput: id('ms-input'), msResults: id('ms-results'), msMeta: id('ms-meta'),
    chatSearch: id('chat-search'), chatSearchInput: id('chat-search-input'),
    chatSearchCount: id('chat-search-count'), chatSearchPrev: id('chat-search-prev'), chatSearchNext: id('chat-search-next'),
    kbSearch: id('kb-search'), kbTree: id('kb-tree'), kbTabs: id('kb-tabs'),
    kbRows: id('kb-rows'), kbEmpty: id('kb-empty'), kbLede: id('kb-lede'),
    dashStats: id('dash-stats'), dashAgents: id('dash-agents'), dashQueue: id('dash-queue'),
    dashIssue: id('dash-issue'), dashWindow: id('dash-window'), dashVolume: id('dash-volume'),
    dashVolumeTag: id('dash-volume-tag'), dashPerf: id('dash-perf'), topbarTitle: id('topbar-title'),
    reportFrom: id('report-from'), reportTo: id('report-to'), reportApply: id('report-apply'),
    reportExport: id('report-export'), reportStats: id('report-stats'), reportAgents: id('report-agents'),
    reportTrend: id('report-trend'), auditRows: id('audit-rows'),
    profileCard: id('profile-card'), profileFields: id('profile-fields'), profileHistory: id('profile-history'),
    profileNote: id('profile-note'), profileNoteMeta: id('profile-note-meta'), profileNoteSave: id('profile-note-save'),
    tabs: id('tabs'), search: id('search'), list: id('list'),
    chatTitle: id('chat-title'), chatSub: id('chat-sub'), chatAvatar: id('chat-avatar'), back: id('back'),
    claim: id('claim'),
    transferSelect: id('transfer-select'), close: id('close'),
    messages: id('messages'), typing: id('typing'), composer: id('composer'), send: id('send'),
    emojiToggle: id('emoji-toggle'), emojiPicker: id('emoji-picker'),
    cannedToggle: id('canned-toggle'), cannedPicker: id('canned-picker'),
    uploadToggle: id('upload-toggle'), uploadInput: id('upload-input'),
    agentList: id('agent-list'), queueList: id('queue-list'), agentCount: id('agent-count'), queueCount: id('queue-count'),
    detailAvatar: id('detail-avatar'), detailName: id('detail-name'), detailSub: id('detail-sub'), detailFields: id('detail-fields'),
    faqRows: id('faq-rows'), navRows: id('nav-rows'), faqAdd: id('faq-add'), navAdd: id('nav-add'),
    faqFlow: id('faq-flow'), greetingInput: id('greeting-input'), widgetLocale: id('widget-locale'),
    configSave: id('config-save'), configSaveAgents: id('config-save-agents'), configSaveTickets: id('config-save-tickets'), configSaveEmergency: id('config-save-emergency'), cfgNav: id('cfg-nav'),
    configSaveAccess: id('config-save-access'), consoleIPRestricted: id('console-ip-restricted'), consoleIPList: id('console-ip-list'),
    cannedCard: id('canned-card'), cannedRows: id('canned-rows'), cannedAdd: id('canned-add'),
    cannedAutoReply: id('canned-autoreply'),
    showVisitorIp: id('show-visitor-ip'), uploadEnabled: id('upload-enabled'), ticketEnabled: id('ticket-enabled'),
    emergencyStop: id('emergency-stop-enabled'),
    tickets: id('tickets'), tkNew: id('tk-new'), tkTabs: id('tk-tabs'), tkMine: id('tk-mine'),
    tkSearch: id('tk-search'), tkList: id('tk-list'), tkEmpty: id('tk-empty'), tkBody: id('tk-body'),
    tkSubject: id('tk-subject'), tkSave: id('tk-save'), tkDelete: id('tk-delete'),
    tkStatus: id('tk-status'), tkPriority: id('tk-priority'), tkAssignee: id('tk-assignee'), tkCategory: id('tk-category'),
    tkFacts: id('tk-facts'), tkThread: id('tk-thread'), tkThreadCount: id('tk-thread-count'),
    tkReply: id('tk-reply'), tkInternal: id('tk-internal'), tkSend: id('tk-send'),
    chatTicket: id('chat-ticket'),
    leads: id('leads'), ldTabs: id('ld-tabs'), ldMine: id('ld-mine'),
    ldSearch: id('ld-search'), ldList: id('ld-list'), ldEmpty: id('ld-empty'), ldBody: id('ld-body'),
    ldTitle: id('ld-title'), ldSave: id('ld-save'), ldDelete: id('ld-delete'),
    ldStatus: id('ld-status'), ldGrade: id('ld-grade'), ldOwner: id('ld-owner'),
    ldFacts: id('ld-facts'), ldMessage: id('ld-message'), ldTimeline: id('ld-timeline'), ldTimelineCount: id('ld-timeline-count'),
    leadCfgEnabled: id('lead-cfg-enabled'), leadCfgTitle: id('lead-cfg-title'), leadCfgIntro: id('lead-cfg-intro'),
    leadFieldRows: id('lead-field-rows'), leadFieldAdd: id('lead-field-add'),
    leadRuleRows: id('lead-rule-rows'), leadRuleAdd: id('lead-rule-add'),
    leadThresholdA: id('lead-threshold-a'), leadThresholdB: id('lead-threshold-b'), leadThresholdC: id('lead-threshold-c'),
    leadAutoTicket: id('lead-auto-ticket'), leadAutoGrade: id('lead-auto-grade'), leadCfgSave: id('lead-cfg-save'),
    chEmailEnabled: id('ch-email-enabled'), chEmailFromName: id('ch-email-from-name'), chEmailFromAddress: id('ch-email-from-address'),
    chEmailSmtpHost: id('ch-email-smtp-host'), chEmailSmtpPort: id('ch-email-smtp-port'), chEmailSmtpUser: id('ch-email-smtp-user'),
    chEmailSmtpPass: id('ch-email-smtp-pass'), chEmailSmtpMode: id('ch-email-smtp-mode'),
    chEmailImapEnabled: id('ch-email-imap-enabled'), chEmailImapHost: id('ch-email-imap-host'), chEmailImapPort: id('ch-email-imap-port'),
    chEmailImapUser: id('ch-email-imap-user'), chEmailImapPass: id('ch-email-imap-pass'),
    chEmailStatus: id('ch-email-status'), chEmailDetail: id('ch-email-detail'),
    chSmsEnabled: id('ch-sms-enabled'), chSmsProvider: id('ch-sms-provider'), chSmsWebhookSecret: id('ch-sms-webhook-secret'),
    chSmsAccountSid: id('ch-sms-account-sid'), chSmsAuthToken: id('ch-sms-auth-token'), chSmsFromNumber: id('ch-sms-from-number'),
    chSmsAkId: id('ch-sms-ak-id'), chSmsAkSecret: id('ch-sms-ak-secret'), chSmsSignName: id('ch-sms-sign-name'), chSmsTemplate: id('ch-sms-template'),
    chSmsTwilio: id('ch-sms-twilio'), chSmsAliyun: id('ch-sms-aliyun'),
    chSmsStatus: id('ch-sms-status'), chSmsDetail: id('ch-sms-detail'), chSmsInbound: id('ch-sms-inbound'), chSave: id('ch-save'),
    seatsCard: id('seats-card'), seatRows: id('seat-rows'), seatForm: id('seat-form'),
    seatName: id('seat-name'), seatUsername: id('seat-username'), seatPassword: id('seat-password'),
    seatRole: id('seat-role'), seatMax: id('seat-max'), seatSubmit: id('seat-submit'),
    toast: id('toast'), listPane: document.querySelector('.list-pane'), chatPane: document.querySelector('.chat-pane'),
    dlg: id('dlg'), dlgK: id('dlg-k'), dlgT: id('dlg-t'), dlgB: id('dlg-b'), dlgF: id('dlg-f')
  });
}

function buildLocaleSelect() {
  el.localeSelect.innerHTML = '';
  Object.keys(I18N).forEach((code) => {
    const option = document.createElement('option');
    option.value = code;
    option.textContent = code;
    el.localeSelect.appendChild(option);
  });
}

function buildWidgetLocaleSelect() {
  const locales = [
    { value: 'auto', i18n: 'locale.auto' },
    { value: 'zh-CN', label: '简体中文' },
    { value: 'zh-TW', label: '繁體中文' },
    { value: 'en', label: 'English' },
    { value: 'ja', label: '日本語' },
    { value: 'ko', label: '한국어' },
    { value: 'fr', label: 'Français' },
    { value: 'es', label: 'Español' }
  ];
  el.widgetLocale.innerHTML = '';
  locales.forEach((item) => {
    const option = document.createElement('option');
    option.value = item.value;
    if (item.i18n) option.dataset.i18n = item.i18n;
    else option.textContent = item.label;
    el.widgetLocale.appendChild(option);
  });
}

function buildStatusSelect() {
  el.statusSelect.innerHTML = '';
  ['online', 'busy'].forEach((value) => {
    const option = document.createElement('option');
    option.value = value;
    el.statusSelect.appendChild(option);
  });
}

function buildEmojiPicker() {
  el.emojiPicker.innerHTML = '';
  EMOJIS.forEach((emoji) => {
    const button = document.createElement('button');
    button.type = 'button';
    button.className = 'emoji-item';
    button.dataset.emoji = emoji;
    button.setAttribute('aria-label', 'Insert ' + emoji);
    button.textContent = emoji;
    el.emojiPicker.appendChild(button);
  });
}

function buildTabs() {
  el.tabs.innerHTML = '';
  TABS.forEach((tab) => {
    const button = document.createElement('button');
    button.type = 'button';
    button.dataset.tab = tab.id;
    button.dataset.i18n = tab.key;
    button.addEventListener('click', () => {
      state.tab = tab.id;
      renderTabs();
      loadConversations();
    });
    el.tabs.appendChild(button);
  });
  renderTabs();
}

function renderTabs() {
  el.tabs.querySelectorAll('button').forEach((button) => {
    const active = button.dataset.tab === state.tab;
    button.setAttribute('data-active', active ? '1' : '0');
    button.textContent = t(TABS.find((tab) => tab.id === button.dataset.tab).key);
  });
}

function bindEvents() {
  el.loginForm.addEventListener('submit', (event) => {
    event.preventDefault();
    login(el.loginUser.value.trim(), el.loginPass.value);
  });

  el.captchaImage.addEventListener('click', loadCaptcha);

  // The challenge depends on the account: typing a username that has bound an
  // authenticator swaps the arithmetic image for a rolling-code prompt, so the
  // form re-checks the method once the operator pauses typing.
  el.loginUser.addEventListener('input', debounce(loadCaptcha, 500));

  el.railAvatar.addEventListener('click', openAccountSecurity);
  el.railAvatar.addEventListener('keydown', (event) => {
    if (event.key === 'Enter' || event.key === ' ') {
      event.preventDefault();
      openAccountSecurity();
    }
  });

  el.logout.addEventListener('click', () => endSession(''));

  if (el.deskStop) el.deskStop.addEventListener('click', () => {
    if (state.features && state.features.paused) deskResume();
    else deskStop();
  });

  if (el.installApp) el.installApp.addEventListener('click', promptInstall);

  el.themeToggle.addEventListener('click', () => {
    state.theme = state.theme === 'dark' ? 'light' : 'dark';
    applyTheme();
  });

  el.localeSelect.addEventListener('change', () => setLocale(el.localeSelect.value));

  // The login card carries its own zh/en toggle so the form can be read before
  // signing in; it shares setLocale with the in-app language select.
  el.loginLang.addEventListener('click', () => {
    setLocale((state.locale || '').indexOf('zh') === 0 ? 'en' : 'zh-CN');
  });

  el.statusSelect.addEventListener('change', () => {
    api('/api/v1/agent/status', { method: 'POST', body: JSON.stringify({ status: el.statusSelect.value }) })
      .then((agent) => { state.agent = agent; setPresence(agent.status); })
      .catch((err) => toast(t('notice.failed', { msg: err.message })));
  });

  el.back.addEventListener('click', showListPane);

  if (el.profileNoteSave) el.profileNoteSave.addEventListener('click', saveVisitorNote);

  el.search.addEventListener('input', debounce(() => {
    state.search = el.search.value.trim();
    loadConversations();
  }, 250));

  if (el.msInput) el.msInput.addEventListener('input', debounce(runSearch, 250));

  if (el.chatSearchInput) {
    el.chatSearchInput.addEventListener('input', () => applyChatSearch(true));
    el.chatSearchInput.addEventListener('keydown', (event) => {
      if (event.key !== 'Enter') return;
      event.preventDefault();
      chatSearchNav(event.shiftKey ? -1 : 1);
    });
    el.chatSearchPrev.addEventListener('click', () => chatSearchNav(-1));
    el.chatSearchNext.addEventListener('click', () => chatSearchNav(1));
  }

  el.send.addEventListener('click', sendMessage);
  el.composer.addEventListener('keydown', (event) => {
    if (event.key === 'Enter' && !event.shiftKey) {
      event.preventDefault();
      sendMessage();
    }
  });
  el.composer.addEventListener('input', () => {
    el.composer.style.height = 'auto';
    el.composer.style.height = Math.min(el.composer.scrollHeight, 120) + 'px';
    send('typing', { isTyping: true });
  });

  el.emojiToggle.addEventListener('click', toggleEmojiPicker);
  el.emojiPicker.addEventListener('click', (event) => {
    const button = event.target.closest('.emoji-item');
    if (!button) return;
    insertEmoji(button.dataset.emoji || '');
  });
  el.cannedToggle.addEventListener('click', toggleCannedPicker);
  el.cannedPicker.addEventListener('click', (event) => {
    const item = event.target.closest('.canned-item');
    if (!item) return;
    insertCannedReply(item.dataset.content || '');
  });
  // The upload button proxies clicks to a hidden file input; the input is reset
  // after each pick so the same file can be sent again.
  el.uploadToggle.addEventListener('click', () => { if (!el.uploadToggle.disabled) el.uploadInput.click(); });
  el.uploadInput.addEventListener('change', (event) => {
    const file = event.target.files && event.target.files[0];
    event.target.value = '';
    if (file) sendImage(file);
  });
  document.addEventListener('click', (event) => {
    if (el.emojiPicker.contains(event.target) || el.emojiToggle.contains(event.target)) return;
    closeEmojiPicker();
    if (el.cannedPicker.contains(event.target) || el.cannedToggle.contains(event.target)) return;
    closeCannedPicker();
  });
  document.addEventListener('keydown', (event) => {
    if (event.key === 'Escape') { closeEmojiPicker(); closeCannedPicker(); }
  });

  el.seatForm.addEventListener('submit', createSeat);
  el.seatRows.addEventListener('click', onSeatAction);

  // Dialog shell: backdrop and the × both dismiss; Escape closes, Enter submits
  // from any field. Mirrors the platform console so every console behaves alike.
  el.dlg.addEventListener('click', (event) => {
    if (event.target.closest('[data-dlg-close]')) closeDialog(null);
  });
  document.addEventListener('keydown', (event) => {
    if (el.dlg.hidden) return;
    if (event.key === 'Escape') { closeDialog(null); return; }
    if (event.key === 'Enter' && event.target.tagName === 'INPUT') {
      const go = el.dlgF.querySelector('button.go');
      if (go) { event.preventDefault(); go.click(); }
    }
  });
  el.reportApply.addEventListener('click', loadReports);
  el.reportExport.addEventListener('click', exportReports);

  // Knowledge view: the tabs, the category tree and the search box all narrow the
  // same table. Picking the published/draft categories also flips the status so
  // the two controls never contradict each other.
  if (el.kbTabs) {
    el.kbTabs.addEventListener('click', (event) => {
      const button = event.target.closest('button');
      if (!button || !button.dataset.tab) return;
      state.kbFilter.status = button.dataset.tab;
      renderKnowledge();
    });
  }
  if (el.kbTree) {
    el.kbTree.addEventListener('click', (event) => {
      const button = event.target.closest('button');
      if (!button || !button.dataset.cat) return;
      state.kbFilter.cat = button.dataset.cat;
      if (state.kbFilter.cat === 'published' || state.kbFilter.cat === 'draft') {
        state.kbFilter.status = state.kbFilter.cat;
      }
      renderKnowledge();
    });
  }
  if (el.kbSearch) {
    el.kbSearch.addEventListener('input', () => {
      state.kbFilter.q = el.kbSearch.value.trim().toLowerCase();
      renderKnowledge();
    });
  }

  el.claim.addEventListener('click', () => {
    if (!state.current) return;
    api('/api/v1/agent/conversations/' + state.current.id + '/claim', { method: 'POST' })
      .then((conv) => {
        state.current = conv;
        toast(t('notice.claimed', { name: visitorLabel(state.current) }));
        refreshAll();
      })
      .catch((err) => toast(t('notice.failed', { msg: err.message })));
  });

  el.transferSelect.addEventListener('change', () => {
    const target = el.transferSelect.value;
    if (!state.current || !target) return;
    api('/api/v1/agent/conversations/' + state.current.id + '/transfer', {
      method: 'POST',
      body: JSON.stringify({ toAgentId: target })
    })
      .then((conv) => {
        const name = (conv.agentName || target);
        toast(t('notice.transferred', { name }));
        el.transferSelect.value = '';
        refreshAll();
      })
      .catch((err) => toast(t('notice.failed', { msg: err.message })));
  });

  el.close.addEventListener('click', () => {
    if (!state.current) return;
    api('/api/v1/agent/conversations/' + state.current.id + '/close', { method: 'POST' })
      .then(() => { toast(t('notice.closed')); refreshAll(); })
      .catch((err) => toast(t('notice.failed', { msg: err.message })));
  });

  el.faqAdd.addEventListener('click', () => { addFAQRow(); refreshFAQTable(); });
  el.navAdd.addEventListener('click', () => { addNavRow({}); renderRowActions(); });
  if (el.cannedAdd) el.cannedAdd.addEventListener('click', () => addCannedRow());

  // Tickets view: the status tabs, the "mine" toggle and the search box all
  // narrow the same list; the detail pane edits one ticket and posts replies.
  if (el.tkNew) el.tkNew.addEventListener('click', () => createTicket());
  if (el.tkTabs) el.tkTabs.addEventListener('click', (event) => {
    const button = event.target.closest('button');
    if (!button || !button.dataset.status) return;
    state.ticketFilter.status = button.dataset.status;
    loadTickets();
  });
  if (el.tkMine) el.tkMine.addEventListener('change', () => {
    state.ticketFilter.mine = el.tkMine.checked;
    loadTickets();
  });
  if (el.tkSearch) el.tkSearch.addEventListener('input', debounce(() => {
    state.ticketFilter.q = el.tkSearch.value.trim();
    loadTickets();
  }, 250));
  if (el.tkSave) el.tkSave.addEventListener('click', saveTicket);
  if (el.tkSend) el.tkSend.addEventListener('click', sendTicketReply);
  if (el.tkDelete) el.tkDelete.addEventListener('click', deleteCurrentTicket);
  if (el.tkSubject) el.tkSubject.addEventListener('keydown', (event) => {
    if (event.key === 'Enter') { event.preventDefault(); saveTicket(); }
  });
  if (el.chatTicket) el.chatTicket.addEventListener('click', createTicketFromChat);

  // Leads view: the grade tabs, the "mine" toggle and the search box all narrow
  // the same pipeline; the detail pane edits one lead and shows its timeline.
  if (el.ldTabs) el.ldTabs.addEventListener('click', (event) => {
    const button = event.target.closest('button');
    if (!button || button.dataset.grade === undefined) return;
    state.leadFilter.grade = button.dataset.grade;
    loadLeads();
  });
  if (el.ldMine) el.ldMine.addEventListener('change', () => {
    state.leadFilter.mine = el.ldMine.checked;
    loadLeads();
  });
  if (el.ldSearch) el.ldSearch.addEventListener('input', debounce(() => {
    state.leadFilter.q = el.ldSearch.value.trim();
    loadLeads();
  }, 250));
  if (el.ldSave) el.ldSave.addEventListener('click', saveLead);
  if (el.ldDelete) el.ldDelete.addEventListener('click', deleteCurrentLead);
  if (el.leadFieldAdd) el.leadFieldAdd.addEventListener('click', () => el.leadFieldRows.appendChild(leadFieldRow({ type: 'text', enabled: true })));
  if (el.leadRuleAdd) el.leadRuleAdd.addEventListener('click', () => el.leadRuleRows.appendChild(leadRuleRow({ operator: 'not_empty', points: 10 })));
  if (el.leadRuleRows) el.leadRuleRows.addEventListener('click', (event) => {
    const button = event.target.closest('[data-lc-remove]');
    if (button) button.closest('tr').remove();
  });
  if (el.leadFieldRows) el.leadFieldRows.addEventListener('click', (event) => {
    const button = event.target.closest('[data-lc-remove]');
    if (button) button.closest('tr').remove();
  });
  if (el.leadFieldRows) el.leadFieldRows.addEventListener('change', refreshRuleFieldOptions);
  if (el.leadCfgSave) el.leadCfgSave.addEventListener('click', saveLeadConfig);
  if (el.chSave) el.chSave.addEventListener('click', saveChannelConfig);
  if (el.chSmsProvider) el.chSmsProvider.addEventListener('change', applySMSProviderFields);
  el.configSave.addEventListener('click', saveSiteConfig);
  if (el.configSaveAgents) el.configSaveAgents.addEventListener('click', saveSiteConfig);
  if (el.configSaveTickets) el.configSaveTickets.addEventListener('click', saveSiteConfig);
  if (el.configSaveEmergency) el.configSaveEmergency.addEventListener('click', saveSiteConfig);
  if (el.configSaveAccess) el.configSaveAccess.addEventListener('click', saveSiteConfig);
  if (el.cfgNav) el.cfgNav.addEventListener('click', (event) => {
    const btn = event.target.closest('button[data-section]');
    if (btn) setSettingsSection(btn.getAttribute('data-section'));
  });
  el.faqRows.addEventListener('click', onRowAction);
  // The flow map is a live preview, so it follows every edit that reshapes it.
  el.faqRows.addEventListener('input', renderFAQFlow);
  el.faqRows.addEventListener('change', (event) => {
    if (event.target.hasAttribute('data-faq-parent')) renderFAQFlow();
  });
  el.navRows.addEventListener('click', onRowAction);

  // Database self-service: test, save/switch and revert to the local file.
  el.dbTest.addEventListener('click', submitDBTest);
  el.dbSave.addEventListener('click', submitDBSave);
  el.dbClear.addEventListener('click', clearDB);
  el.dbRetest.addEventListener('click', loadDBStatus);
  el.dbBannerOpen.addEventListener('click', () => setView('database'));

  document.addEventListener('visibilitychange', () => {
    if (!document.hidden) {
      stopTitleFlash();
      if (state.current) markRead();
    }
  });
}

/* ------------------------------------------------------------ top nav bar */

function navItems() {
  const items = (state.siteConfig && state.siteConfig.navigation) || [];
  return items.filter((item) => item && item.target);
}

function navLabel(item) {
  if (item.label) return item.label;
  if (item.target === 'inbox') return t('nav.inbox');
  if (item.target === 'settings') return t('nav.settings');
  if (item.target === 'marketplace') return t('nav.marketplace');
  if (item.target === 'dashboard') return t('nav.dashboard');
  if (item.target === 'knowledge') return t('nav.knowledge');
  if (item.target === 'reports') return t('nav.reports');
  if (item.target === 'audit') return t('nav.audit');
  if (item.target === 'searchview') return t('ms.nav');
  if (item.target === 'tickets') return t('tk.title');
  if (item.target === 'leads') return t('ld.title');
  if (item.target === 'database') return t('db.title');
  return item.target;
}

// The rail shows operator-configured entries for administrators; a regular
// agent only ever gets the built-in inbox because settings needs the admin API.
// The marketplace is a built-in admin view, so it is appended for admins even
// though it is not part of the stored site configuration.
function renderTopnav() {
  if (!el.topnav) return;
  el.topnav.innerHTML = '';
  if (!state.agent) return;
  let items;
  if (state.agent.role === 'admin') {
    items = navItems().slice();
    // Built-in admin views are always offered even when they are absent from the
    // stored site configuration. The dedicated-database entry is always listed
    // too; when the platform keeps self-service off the page opens read-only
    // instead of disappearing.
    ['tickets', 'leads', 'dashboard', 'knowledge', 'reports', 'audit', 'marketplace', 'searchview', 'database'].forEach((target) => {
      if (!items.some((item) => item.target === target)) items.push({ target: target });
    });
  } else {
    items = [{ target: 'inbox' }, { target: 'tickets' }, { target: 'leads' }, { target: 'searchview' }];
  }

  // The ticket module the operator switched off drops out of the rail
  // entirely, whether it came from the stored navigation or the built-in list
  // above.
  if (!ticketsEnabled()) items = items.filter((item) => item.target !== 'tickets');
  // The dedicated-database page is only mounted on a multi-tenant platform, so
  // a single-tenant install drops the entry rather than opening a page that
  // can never load.
  if (!dbSelfServiceEnabled()) items = items.filter((item) => item.target !== 'database');

  items.forEach((item) => {
    const builtin = BUILTIN_VIEWS.indexOf(item.target) >= 0;
    const label = navLabel(item);
    const button = document.createElement('button');
    button.type = 'button';
    button.className = 'topnav-item';
    button.innerHTML = navIcon(item.target);
    button.title = label;
    button.setAttribute('aria-label', label);
    button.setAttribute('data-active', builtin && state.view === item.target ? '1' : '0');
    button.addEventListener('click', () => activateNav(item));
    el.topnav.appendChild(button);
  });
}

const VIEW_TITLE_KEYS = {
  inbox: 'nav.inbox', settings: 'nav.settings', marketplace: 'nav.marketplace',
  dashboard: 'nav.dashboard', knowledge: 'nav.knowledge', reports: 'nav.reports', audit: 'nav.audit',
  searchview: 'ms.nav', tickets: 'tk.title', leads: 'ld.title', database: 'db.title'
};

function renderViewTitle() {
  if (!el.viewTitle) return;
  el.viewTitle.textContent = t(VIEW_TITLE_KEYS[state.view] || 'nav.inbox');
}

function activateNav(item) {
  if (BUILTIN_VIEWS.indexOf(item.target) >= 0) {
    setView(item.target);
    return;
  }
  window.open(item.target, '_blank', 'noopener');
}

function setView(view) {
  state.view = view;
  localStorage.setItem(STORE_KEYS.view, view);
  el.layout.hidden = view !== 'inbox';
  el.settings.hidden = view !== 'settings';
  if (el.marketplace) el.marketplace.hidden = view !== 'marketplace';
  if (el.dashboard) el.dashboard.hidden = view !== 'dashboard';
  if (el.knowledge) el.knowledge.hidden = view !== 'knowledge';
  if (el.reports) el.reports.hidden = view !== 'reports';
  if (el.audit) el.audit.hidden = view !== 'audit';
  if (el.searchview) el.searchview.hidden = view !== 'searchview';
  if (el.tickets) el.tickets.hidden = view !== 'tickets';
  if (el.leads) el.leads.hidden = view !== 'leads';
  if (el.database) el.database.hidden = view !== 'database';
  // The topbar strip repeats the live figures the dashboard already lays out
  // as its masthead band, and its title repeats the masthead heading. Drop
  // both there so the report page is not read twice.
  if (el.stats) el.stats.hidden = view === 'dashboard';
  if (el.topbarTitle) el.topbarTitle.hidden = view === 'dashboard';
  renderViewTitle();
  renderTopnav();
  if (view === 'settings') { loadSiteConfig(); loadCannedReplies(); loadLeadConfig(); renderCfgNav(); }
  if (view === 'marketplace') renderMarketplace();
  if (view === 'dashboard') { renderDashboard(); refreshAll(); }
  if (view === 'knowledge') renderKnowledge();
  if (view === 'reports') initReports();
  if (view === 'audit') loadAudit();
  if (view === 'tickets') { renderTicketTabs(); if (!state.agents.length) loadAgents(); loadTickets(); }
  if (view === 'leads') { renderLeadTabs(); if (!state.agents.length) loadAgents(); loadLeads(); }
  if (view === 'database' && dbSelfServiceEnabled()) loadDBStatus();
  if (view === 'searchview') {
    // Labels come from the cached conversation list; make sure it is loaded so a
    // hit shows the visitor label (with note tag) rather than a bare id tail.
    if (!state.conversations.length) loadConversations();
    renderSearchResults();
    if (el.msInput) el.msInput.focus();
  }
}

/* -------------------------------------------------------- marketplace view */

// restoreView returns an agent to the page they were last on, so a browser
// refresh lands where they left off instead of always snapping back to the
// inbox. Views a regular agent cannot open, and modules an operator switched
// off, are skipped so the restore never lands on a page that is not there.
function restoreView() {
  const stored = localStorage.getItem(STORE_KEYS.view);
  if (!stored || stored === 'inbox') return;
  if (BUILTIN_VIEWS.indexOf(stored) < 0) return;
  if (state.agent && state.agent.role !== 'admin' && ['inbox', 'tickets', 'leads', 'searchview'].indexOf(stored) < 0) return;
  if (stored === 'tickets' && !ticketsEnabled()) return;
  if (stored === 'database' && !dbSelfServiceEnabled()) return;
  setView(stored);
}

// Catalogue shown in the admin console. It is a visual preview for now: the
// entries are static placeholders and installing is not wired to a backend.
const MARKET_TABS = [
  { id: 'plugins', key: 'market.tab.plugins' },
  { id: 'skills', key: 'market.tab.skills' },
  { id: 'mcp', key: 'market.tab.mcp' }
];

// Customer-support catalogue: message channels, assistant skills and data
// connectors an agent actually uses on the desk. Every entry carries an English
// pair plus a Chinese pair; marketField() picks one from the console locale.
const MARKET_ITEMS = {
  plugins: [
    { name: 'WeChat', nameZh: '微信客服', vendor: 'Tencent', vendorZh: '腾讯',
      desc: 'Bring WeChat official-account and mini-program messages into one shared inbox.',
      descZh: '接入微信公众号与小程序客服消息，统一收进共享收件箱。' },
    { name: 'WeCom', nameZh: '企业微信', vendor: 'Tencent', vendorZh: '腾讯',
      desc: 'Serve customers from WeCom and keep conversations in sync with your workspace.',
      descZh: '从企业微信接待客户，会话与工作台实时同步。' },
    { name: 'DingTalk', nameZh: '钉钉', vendor: 'Alibaba', vendorZh: '阿里',
      desc: 'Route DingTalk group and direct messages into the support desk.',
      descZh: '把钉钉群聊与单聊消息接入客服工作台分流处理。' },
    { name: 'Feishu', nameZh: '飞书', vendor: 'ByteDance', vendorZh: '字节跳动',
      desc: 'Handle Feishu / Lark conversations and interactive cards in one console.',
      descZh: '在控制台内处理飞书 / Lark 会话与交互卡片。' },
    { name: 'WhatsApp', vendor: 'Meta',
      desc: 'Answer WhatsApp Business chats with templates and quick replies.',
      descZh: '通过消息模板与快捷回复响应 WhatsApp Business 会话。' },
    { name: 'Telegram', vendor: 'Telegram',
      desc: 'Connect Telegram bots and channels for instant first-line support.',
      descZh: '接入 Telegram 机器人与频道，提供一线即时客服。' },
    { name: 'Slack', vendor: 'Salesforce',
      desc: 'Pull Slack Connect threads into the customer support queue.',
      descZh: '把 Slack Connect 会话纳入客服工单队列。' }
  ],
  skills: [
    { name: 'Translation', nameZh: '中英翻译', vendor: 'TextAI',
      desc: 'Translate messages between Chinese and English while preserving tone.',
      descZh: '在中英之间互译消息，保持原有语气不失真。' },
    { name: 'Cantonese', nameZh: '粤语', vendor: 'TextAI',
      desc: 'Recognise and reply in Cantonese, including colloquial wording.',
      descZh: '识别并用粤语（含口语化表达）回复客户。' },
    { name: 'English', nameZh: '英语', vendor: 'TextAI',
      desc: 'Answer overseas customers in natural, professional English.',
      descZh: '用自然、专业的英语应答海外客户。' },
    { name: 'Cute Persona', nameZh: '萝莉语气', vendor: 'TextAI',
      desc: 'Switch to a lively, friendly persona for community and gaming audiences.',
      descZh: '切换到活泼可爱的语气，适合社群与游戏类客户。' },
    { name: 'Empathy', nameZh: '情绪安抚', vendor: 'TextAI',
      desc: 'Detect frustration and respond in a calm, reassuring tone.',
      descZh: '识别客户情绪，用克制、安抚的语气回应。' },
    { name: 'Intent', nameZh: '意图识别', vendor: 'TextAI',
      desc: 'Classify each message by intent such as refund, order or complaint.',
      descZh: '识别退款、订单、投诉等意图并自动分流。' },
    { name: 'Summary', nameZh: '会话摘要', vendor: 'TextAI',
      desc: 'Condense a long thread into a short hand-off summary.',
      descZh: '把冗长会话浓缩成简短的交接摘要。' }
  ],
  mcp: [
    { name: 'Knowledge Base', nameZh: '知识库', vendor: 'TextAI',
      desc: 'Search help-centre articles, FAQs and past resolutions.',
      descZh: '检索帮助中心文章、FAQ 与历史解决方案。' },
    { name: 'Customer 360', nameZh: '客户档案', vendor: 'TextAI',
      desc: 'Pull profile, order history and lifetime value for a contact.',
      descZh: '拉取客户资料、订单历史与生命周期价值。' },
    { name: 'Orders', nameZh: '订单系统', vendor: 'TextAI',
      desc: 'Look up order status and trigger fulfilment actions.',
      descZh: '查询订单状态并触发履约操作。' },
    { name: 'Ticketing', nameZh: '工单系统', vendor: 'TextAI',
      desc: 'Create, update and escalate tickets in your helpdesk.',
      descZh: '在工单系统中创建、更新与升级工单。' },
    { name: 'Logistics', nameZh: '物流查询', vendor: 'TextAI',
      desc: 'Track shipments and share live delivery updates with customers.',
      descZh: '追踪运单并向客户同步实时物流进度。' },
    { name: 'Payments', nameZh: '支付退款', vendor: 'TextAI',
      desc: 'Check payments and issue refunds within set guardrails.',
      descZh: '查询支付记录，并在风控约束内发起退款。' }
  ]
};

// Product marks for the marketplace cards. Channel plugins draw each vendor's
// own logo so a listing is recognisable at a glance; the assistant skills and
// data connectors have no brand, so they use the line glyphs below. Any entry
// without a mark falls back to the monogram badge in marketCard().
const MARKET_LINE = (paths) =>
  '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" ' +
  'stroke-linecap="round" stroke-linejoin="round">' + paths + '</svg>';

const MARKET_ICONS = {
  /* plugins — message channels, each drawn with the vendor's own logo */
  WeChat: '<svg viewBox="0 0 24 24"><path fill="#07C160" d="M8.691 2.188C3.891 2.188 0 5.476 0 9.53c0 2.212 1.17 4.203 3.002 5.55a.59.59 0 0 1 .213.665l-.39 1.48c-.019.07-.048.141-.048.213 0 .163.13.295.29.295a.326.326 0 0 0 .167-.054l1.903-1.114a.864.864 0 0 1 .717-.098 10.16 10.16 0 0 0 2.837.403c.276 0 .543-.027.811-.05-.857-2.578.157-4.972 1.932-6.446 1.703-1.415 3.882-1.98 5.853-1.838-.576-3.583-4.196-6.348-8.596-6.348zM5.785 5.991c.642 0 1.162.529 1.162 1.18a1.17 1.17 0 0 1-1.162 1.178A1.17 1.17 0 0 1 4.623 7.17c0-.651.52-1.18 1.162-1.18zm5.813 0c.642 0 1.162.529 1.162 1.18a1.17 1.17 0 0 1-1.162 1.178 1.17 1.17 0 0 1-1.162-1.178c0-.651.52-1.18 1.162-1.18zm5.34 2.867c-1.797-.052-3.746.512-5.28 1.786-1.72 1.428-2.687 3.72-1.78 6.22.942 2.453 3.666 4.229 6.884 4.229.826 0 1.622-.12 2.361-.336a.722.722 0 0 1 .598.082l1.584.926a.272.272 0 0 0 .14.047c.134 0 .24-.111.24-.247 0-.06-.023-.12-.038-.177l-.327-1.233a.582.582 0 0 1-.023-.156.49.49 0 0 1 .201-.398C23.024 18.48 24 16.82 24 14.98c0-3.21-2.931-5.837-6.656-6.088V8.89c-.135-.01-.27-.027-.407-.03zm-2.53 3.274c.535 0 .969.44.969.982a.976.976 0 0 1-.969.983.976.976 0 0 1-.969-.983c0-.542.434-.982.97-.982zm4.844 0c.535 0 .969.44.969.982a.976.976 0 0 1-.969.983.976.976 0 0 1-.969-.983c0-.542.434-.982.969-.982z"/></svg>',
  WeCom: '<svg viewBox="0 0 24 24"><path fill="#2E7BFF" d="m17.326 8.158l-.003-.007a6.6 6.6 0 0 0-1.178-1.674c-1.266-1.307-3.067-2.19-5.102-2.417a9.3 9.3 0 0 0-2.124 0h-.001c-2.061.228-3.882 1.107-5.14 2.405a6.7 6.7 0 0 0-1.194 1.682A5.7 5.7 0 0 0 2 10.657c0 1.106.332 2.218.988 3.201l.006.01c.391.594 1.092 1.39 1.637 1.83l.983.793l-.208.875l.527-.267l.708-.358l.761.225c.467.137.955.227 1.517.29h.005q.515.06 1.026.059c.355 0 .724-.02 1.095-.06a9 9 0 0 0 1.346-.258c.095.7.43 1.337.932 1.81c-.658.208-1.352.358-2.061.436c-.442.048-.883.072-1.312.072q-.627 0-1.253-.072a10.7 10.7 0 0 1-1.861-.36l-2.84 1.438s-.29.131-.44.131c-.418 0-.702-.285-.702-.704c0-.252.067-.598.128-.84l.394-1.653c-.728-.586-1.563-1.544-2.052-2.287A7.76 7.76 0 0 1 0 10.658a7.7 7.7 0 0 1 .787-3.39a8.7 8.7 0 0 1 1.551-2.19c1.61-1.665 3.878-2.73 6.359-3.006a11.3 11.3 0 0 1 2.565 0c2.47.275 4.712 1.353 6.323 3.017a8.6 8.6 0 0 1 1.539 2.192c.466.945.769 1.937.769 2.978a3.06 3.06 0 0 0-2-.005c-.001-.644-.189-1.329-.564-2.09zm4.125 6.977l-.024-.024l-.024-.018l-.024-.018l-.096-.095a4.24 4.24 0 0 1-1.169-2.192q0-.038-.006-.075l-.006-.056l-.035-.144a1.3 1.3 0 0 0-.358-.61a1.386 1.386 0 0 0-1.957 0a1.4 1.4 0 0 0 0 1.963c.191.191.418.311.668.371c.024.012.06.012.084.012q.019 0 .041.006q.023.005.042.006a4.24 4.24 0 0 1 2.231 1.186c.048.048.096.095.131.143a.323.323 0 0 0 .466 0a.35.35 0 0 0 .036-.455m-1.05 4.37l-.025.025c-.119.096-.31.096-.453-.036a.326.326 0 0 1 0-.467c.047-.036.094-.083.141-.13l.002-.002a4.27 4.27 0 0 0 1.187-2.28q.005-.024.006-.043c0-.024 0-.06.012-.084a1.386 1.386 0 0 1 2.326-.67a1.4 1.4 0 0 1 0 1.964c-.167.18-.382.299-.608.359l-.143.036l-.057.005q-.035.006-.075.007a4.2 4.2 0 0 0-2.183 1.173l-.095.096q-.009.01-.018.024t-.018.024m-4.392-1.053l.024.024l.024.018q.015.009.024.018l.096.096a4.25 4.25 0 0 1 1.169 2.19q0 .04.006.076q.005.03.006.057l.035.143c.06.228.18.443.358.611c.537.539 1.42.539 1.957 0a1.4 1.4 0 0 0 0-1.964a1.4 1.4 0 0 0-.668-.371c-.024-.012-.06-.012-.084-.012q-.018 0-.041-.006l-.042-.006a4.25 4.25 0 0 1-2.231-1.185a1.4 1.4 0 0 1-.131-.144a.323.323 0 0 0-.466 0a.325.325 0 0 0-.036.455m1.039-4.358l.024-.024a.32.32 0 0 1 .453.035a.326.326 0 0 1 0 .467c-.047.036-.094.083-.141.13l-.002.002a4.27 4.27 0 0 0-1.187 2.281l-.006.042c0 .024 0 .06-.012.084a1.386 1.386 0 0 1-2.326.67a1.4 1.4 0 0 1 0-1.963c.166-.18.381-.3.608-.36l.143-.035q.026 0 .056-.006q.037-.005.075-.006a4.2 4.2 0 0 0 2.183-1.174l.096-.095l.018-.025z"/></svg>',
  DingTalk: '<svg viewBox="0 0 1024 1024"><path fill="#0089FF" d="M573.7 252.5C422.5 197.4 201.3 96.7 201.3 96.7c-15.7-4.1-17.9 11.1-17.9 11.1c-5 61.1 33.6 160.5 53.6 182.8c19.9 22.3 319.1 113.7 319.1 113.7S326 357.9 270.5 341.9c-55.6-16-37.9 17.8-37.9 17.8c11.4 61.7 64.9 131.8 107.2 138.4c42.2 6.6 220.1 4 220.1 4s-35.5 4.1-93.2 11.9c-42.7 5.8-97 12.5-111.1 17.8c-33.1 12.5 24 62.6 24 62.6c84.7 76.8 129.7 50.5 129.7 50.5c33.3-10.7 61.4-18.5 85.2-24.2L565 743.1h84.6L603 928l205.3-271.9H700.8l22.3-38.7c.3.5.4.8.4.8S799.8 496.1 829 433.8l.6-1h-.1c5-10.8 8.6-19.7 10-25.8c17-71.3-114.5-99.4-265.8-154.5"/></svg>',
  Feishu: '<svg viewBox="0 0 48 48"><g fill="#3370FF" fill-rule="evenodd" clip-rule="evenodd"><path d="M41.0716 5.99409L3.31071 16.5187L12.3856 25.8126L20.7998 25.9594L30.4827 16.5187C30.2266 15.9943 30.0985 15.5552 30.0985 15.2013C30.0985 14.4074 30.4104 13.7786 30.8947 13.333C31.7241 12.57 32.7222 12.4558 33.8889 12.9905L41.0716 5.99409Z"/><path d="M42.1021 6.72842L31.5775 44.4893L22.2836 35.4144L22.1367 27.0002L31.5115 17.4816C32.0195 17.8454 32.5743 18.0105 33.1759 17.9769C34.0784 17.9264 34.6614 17.3813 34.9349 17.0602C35.2083 16.7392 35.5293 16.2051 35.5025 15.4113C35.4847 14.8821 35.3109 14.3941 34.9812 13.9472L42.1021 6.72842Z"/></g></svg>',
  WhatsApp: '<svg viewBox="0 0 24 24"><path fill="#25D366" d="M17.472 14.382c-.297-.149-1.758-.867-2.03-.967-.273-.099-.471-.148-.67.15-.197.297-.767.966-.94 1.164-.173.199-.347.223-.644.075-.297-.15-1.255-.463-2.39-1.475-.883-.788-1.48-1.761-1.653-2.059-.173-.297-.018-.458.13-.606.134-.133.298-.347.446-.52.149-.174.198-.298.298-.497.099-.198.05-.371-.025-.52-.075-.149-.669-1.612-.916-2.207-.242-.579-.487-.5-.669-.51-.173-.008-.371-.01-.57-.01-.198 0-.52.074-.792.372-.272.297-1.04 1.016-1.04 2.479 0 1.462 1.065 2.875 1.213 3.074.149.198 2.096 3.2 5.077 4.487.709.306 1.262.489 1.694.625.712.227 1.36.195 1.871.118.571-.085 1.758-.719 2.006-1.413.248-.694.248-1.289.173-1.413-.074-.124-.272-.198-.57-.347m-5.421 7.403h-.004a9.87 9.87 0 01-5.031-1.378l-.361-.214-3.741.982.998-3.648-.235-.374a9.86 9.86 0 01-1.51-5.26c.001-5.45 4.436-9.884 9.888-9.884 2.64 0 5.122 1.03 6.988 2.898a9.825 9.825 0 012.893 6.994c-.003 5.45-4.437 9.884-9.885 9.884m8.413-18.297A11.815 11.815 0 0012.05 0C5.495 0 .16 5.335.157 11.892c0 2.096.547 4.142 1.588 5.945L.057 24l6.305-1.654a11.882 11.882 0 005.683 1.448h.005c6.554 0 11.89-5.335 11.893-11.893a11.821 11.821 0 00-3.48-8.413Z"/></svg>',
  Telegram: '<svg viewBox="0 0 24 24"><path fill="#26A5E4" d="M11.944 0A12 12 0 0 0 0 12a12 12 0 0 0 12 12 12 12 0 0 0 12-12A12 12 0 0 0 12 0a12 12 0 0 0-.056 0zm4.962 7.224c.1-.002.321.023.465.14a.506.506 0 0 1 .171.325c.016.093.036.306.02.472-.18 1.898-.962 6.502-1.36 8.627-.168.9-.499 1.201-.82 1.23-.696.065-1.225-.46-1.9-.902-1.056-.693-1.653-1.124-2.678-1.8-1.185-.78-.417-1.21.258-1.91.177-.184 3.247-2.977 3.307-3.23.007-.032.014-.15-.056-.212s-.174-.041-.249-.024c-.106.024-1.793 1.14-5.061 3.345-.48.33-.913.49-1.302.48-.428-.008-1.252-.241-1.865-.44-.752-.245-1.349-.374-1.297-.789.027-.216.325-.437.893-.663 3.498-1.524 5.83-2.529 6.998-3.014 3.332-1.386 4.025-1.627 4.476-1.635z"/></svg>',
  Slack: '<svg viewBox="0 0 24 24"><path fill="#4A154B" d="M5.042 15.165a2.528 2.528 0 0 1-2.52 2.523A2.528 2.528 0 0 1 0 15.165a2.527 2.527 0 0 1 2.522-2.52h2.52v2.52zM6.313 15.165a2.527 2.527 0 0 1 2.521-2.52 2.527 2.527 0 0 1 2.521 2.52v6.313A2.528 2.528 0 0 1 8.834 24a2.528 2.528 0 0 1-2.521-2.522v-6.313zM8.834 5.042a2.528 2.528 0 0 1-2.521-2.52A2.528 2.528 0 0 1 8.834 0a2.528 2.528 0 0 1 2.521 2.522v2.52H8.834zM8.834 6.313a2.528 2.528 0 0 1 2.521 2.521 2.528 2.528 0 0 1-2.521 2.521H2.522A2.528 2.528 0 0 1 0 8.834a2.528 2.528 0 0 1 2.522-2.521h6.312zM18.956 8.834a2.528 2.528 0 0 1 2.522-2.521A2.528 2.528 0 0 1 24 8.834a2.528 2.528 0 0 1-2.522 2.521h-2.522V8.834zM17.688 8.834a2.528 2.528 0 0 1-2.523 2.521 2.527 2.527 0 0 1-2.52-2.521V2.522A2.527 2.527 0 0 1 15.165 0a2.528 2.528 0 0 1 2.523 2.522v6.312zM15.165 18.956a2.528 2.528 0 0 1 2.523 2.522A2.528 2.528 0 0 1 15.165 24a2.527 2.527 0 0 1-2.52-2.522v-2.522h2.52zM15.165 17.688a2.527 2.527 0 0 1-2.52-2.523 2.526 2.526 0 0 1 2.52-2.52h6.313A2.527 2.527 0 0 1 24 15.165a2.528 2.528 0 0 1-2.522 2.523h-6.313z"/></svg>',

  /* skills — assistant behaviours, drawn as line glyphs */
  Translation: MARKET_LINE('<path d="M4 5.2h7.4M7.7 5.2v1.7M5.6 12c1.9-.4 3.4-1.5 4.3-3.2M4.2 9.4c2 2 4.3 3.1 6.8 3.6"/><path d="M12.6 20.2l3.4-8 3.4 8M13.9 17.2h4.2"/>'),
  Cantonese: MARKET_LINE('<path d="M3.5 5.5h17v10.5h-9.4L4 20v-4z"/><path d="M8 12.4v-2.2M11 13.6V8.4M14 12.6V9.8M17 11.6v-.6"/>'),
  English: MARKET_LINE('<circle cx="12" cy="12" r="8.4"/><path d="M3.6 12h16.8"/><path d="M12 3.6c2.3 2.5 2.3 14.4 0 16.8M12 3.6c-2.3 2.5-2.3 14.4 0 16.8"/>'),
  'Cute Persona': MARKET_LINE('<circle cx="12" cy="12" r="8.4"/><path d="M9 10h.01M15 10h.01"/><path d="M8.6 13.8c.9 1.4 2.2 2.1 3.4 2.1s2.5-.7 3.4-2.1"/>'),
  Empathy: MARKET_LINE('<path d="M12 20.2C8.9 18.2 4 15 4 10.4a4.5 4.5 0 0 1 8-2.7 4.5 4.5 0 0 1 8 2.7c0 4.6-4.9 7.8-8 9.8z"/>'),
  Intent: MARKET_LINE('<circle cx="12" cy="12" r="8"/><circle cx="12" cy="12" r="3.4"/><path d="M12 1.8v3.4M12 18.8v3.4M1.8 12h3.4M18.8 12h3.4"/>'),
  Summary: MARKET_LINE('<path d="M4.5 6.5h15M4.5 10.5h15M4.5 14.5h9M4.5 18.5h6"/>'),

  /* mcp — data connectors, drawn as line glyphs */
  'Knowledge Base': MARKET_LINE('<path d="M12 6.2v13.4"/><path d="M4.5 4.8h5A2.5 2.5 0 0 1 12 7.3v12.3a2 2 0 0 0-2-1.9H4.5z"/><path d="M19.5 4.8h-5A2.5 2.5 0 0 0 12 7.3v12.3a2 2 0 0 1 2-1.9h5.5z"/>'),
  'Customer 360': MARKET_LINE('<circle cx="12" cy="8.4" r="3.6"/><path d="M4.8 20c0-3.6 3.1-5.7 7.2-5.7s7.2 2.1 7.2 5.7"/>'),
  Orders: MARKET_LINE('<path d="M12 3.2 20 7.4v9.2L12 20.8 4 16.6V7.4z"/><path d="M4 7.4 12 11.6l8-4.2M12 11.6v9.2"/>'),
  Ticketing: MARKET_LINE('<path d="M4 7.6h16v2.9a2.5 2.5 0 0 0 0 5v2.9H4v-2.9a2.5 2.5 0 0 0 0-5z"/><path d="M14.4 7.6v11"/>'),
  Logistics: MARKET_LINE('<path d="M2.6 6.6h10.6v9.2H2.6z"/><path d="M13.2 9.6h3.9l3 3.1v3.1h-6.9z"/><circle cx="6.6" cy="17.6" r="1.7"/><circle cx="16.6" cy="17.6" r="1.7"/>'),
  Payments: MARKET_LINE('<rect x="3" y="6" width="18" height="12" rx="1.6"/><path d="M3 10.2h18M6.6 14.6h4"/>')
};

let marketTab = 'plugins';

function renderMarketplace() {
  if (!el.marketTabs || !el.marketGrid) return;

  el.marketTabs.innerHTML = '';
  MARKET_TABS.forEach((tab) => {
    const button = document.createElement('button');
    button.type = 'button';
    button.className = 'market-tab';
    button.textContent = t(tab.key);
    button.setAttribute('data-active', marketTab === tab.id ? '1' : '0');
    button.addEventListener('click', () => {
      marketTab = tab.id;
      renderMarketplace();
    });
    el.marketTabs.appendChild(button);
  });

  el.marketGrid.innerHTML = '';
  (MARKET_ITEMS[marketTab] || []).forEach((item) => {
    el.marketGrid.appendChild(marketCard(item));
  });
}

// Pick the localised field for a marketplace entry. Chinese consoles read the
// *Zh pair; every other locale falls back to the English copy.
function marketField(item, field) {
  const zh = (state.locale || '').indexOf('zh') === 0;
  return zh && item[field + 'Zh'] ? item[field + 'Zh'] : item[field];
}

function marketCard(item) {
  const card = document.createElement('article');
  card.className = 'market-card';

  const head = document.createElement('div');
  head.className = 'market-card-head';

  const badge = document.createElement('span');
  badge.className = 'market-badge';
  const mark = MARKET_ICONS[item.name];
  if (mark) badge.innerHTML = mark;
  else badge.textContent = initials(item.name);
  head.appendChild(badge);

  const meta = document.createElement('div');
  meta.className = 'market-card-meta';
  const name = document.createElement('div');
  name.className = 'market-card-name';
  name.textContent = marketField(item, 'name');
  const vendor = document.createElement('div');
  vendor.className = 'market-card-vendor';
  vendor.textContent = marketField(item, 'vendor');
  meta.append(name, vendor);
  head.appendChild(meta);

  const desc = document.createElement('p');
  desc.className = 'market-card-desc';
  desc.textContent = marketField(item, 'desc');

  const foot = document.createElement('div');
  foot.className = 'market-card-foot';
  const install = document.createElement('button');
  install.type = 'button';
  install.className = 'btn ghost market-install';
  install.textContent = t('market.install');
  install.addEventListener('click', () => toast(t('market.soon')));
  foot.appendChild(install);

  card.append(head, desc, foot);
  return card;
}

/* ------------------------------------------------------- knowledge view */

// Static sample rows, following the approved Knowledge design. The tree, the
// status tabs and the search box all filter this one list. Like the marketplace
// it is a visual preview: there is no knowledge API yet, so nothing is fetched.
const KB_ARTICLES = [
  { t: 'How do I get started with TextAI?', p: 'kb/getting-started/overview', c: 'Getting started', s: 'published', hits: 341, self: '78%', csat: '4.8', up: '2d ago', d: 2 },
  { t: 'Where do I find my invoices?', p: 'kb/billing/invoices', c: 'Billing & invoices', s: 'published', hits: 268, self: '71%', csat: '4.6', up: '5d ago', d: 5 },
  { t: 'Shipping delays: what to tell customers', p: 'kb/shipping/delays', c: 'Shipping & returns', s: 'published', hits: 244, self: '66%', csat: '4.4', up: '9d ago', d: 9 },
  { t: 'Connect TextAI to your helpdesk', p: 'kb/integrations/helpdesk', c: 'Integrations', s: 'published', hits: 197, self: '58%', csat: '4.3', up: '12d ago', d: 12 },
  { t: "Reset an agent's password", p: 'kb/security/reset-password', c: 'Account & security', s: 'published', hits: 158, self: '81%', csat: '4.9', up: '1d ago', d: 1 },
  { t: 'Widget not loading on my site', p: 'kb/troubleshooting/widget', c: 'Troubleshooting', s: 'draft', hits: 0, self: '—', csat: '—', up: '3d ago', d: 3 },
  { t: 'Refund policy and timelines', p: 'kb/billing/refunds', c: 'Billing & invoices', s: 'published', hits: 143, self: '62%', csat: '4.1', up: '96d ago', d: 96 },
  { t: 'Set up business hours', p: 'kb/getting-started/hours', c: 'Getting started', s: 'published', hits: 121, self: '69%', csat: '4.5', up: '7d ago', d: 7 },
  { t: 'Export conversations as CSV', p: 'kb/reporting/csv-export', c: 'Reporting', s: 'published', hits: 88, self: '54%', csat: '4.0', up: '118d ago', d: 118 },
  { t: 'Two-factor authentication for agents', p: 'kb/security/2fa', c: 'Account & security', s: 'draft', hits: 0, self: '—', csat: '—', up: '6h ago', d: 0 }
];

function kbMatch(a) {
  const f = state.kbFilter;
  if (f.status === 'published' && a.s !== 'published') return false;
  if (f.status === 'draft' && a.s !== 'draft') return false;
  if (f.status === 'stale' && a.d < 90) return false;
  if (f.cat === 'published' && a.s !== 'published') return false;
  if (f.cat === 'draft' && a.s !== 'draft') return false;
  if (f.cat !== 'all' && f.cat !== 'published' && f.cat !== 'draft' && a.c !== f.cat) return false;
  if (f.q) {
    const hay = (a.t + ' ' + a.c + ' ' + a.p).toLowerCase();
    if (hay.indexOf(f.q) < 0) return false;
  }
  return true;
}

// A published row older than 90 days reads as stale; drafts and fresh rows stay
// on their own colour so the three states never share one hue.
function kbPill(a) {
  if (a.d >= 90 && a.s === 'published') return '<span class="pill p-stale">' + t('kb.stale') + '</span>';
  if (a.s === 'published') return '<span class="pill p-pub">' + t('kb.published') + '</span>';
  return '<span class="pill p-draft">' + t('kb.draft') + '</span>';
}

function renderKnowledge() {
  if (!el.kbRows) return;
  const f = state.kbFilter;
  if (el.kbLede) el.kbLede.innerHTML = t('kb.lede');

  // Re-apply the active marks so switching language (which re-renders) keeps the
  // current tab and category highlighted.
  if (el.kbTabs) {
    el.kbTabs.querySelectorAll('button').forEach((button) => {
      if (button.dataset.tab === f.status) button.dataset.active = '1';
      else button.removeAttribute('data-active');
    });
  }
  if (el.kbTree) {
    el.kbTree.querySelectorAll('button').forEach((button) => {
      if (button.dataset.cat === f.cat) button.dataset.active = '1';
      else button.removeAttribute('data-active');
    });
  }

  const rows = KB_ARTICLES.filter(kbMatch);
  el.kbRows.innerHTML = rows.map((a) => {
    const dim = a.hits === 0 ? ' dim' : '';
    return '<tr>' +
      '<td class="cell-title"><span class="t-title">' + a.t + '</span><span class="t-path">' + a.p + '</span></td>' +
      '<td class="t-cat">' + a.c + '</td>' +
      '<td>' + kbPill(a) + '</td>' +
      '<td class="num' + dim + '">' + (a.hits ? a.hits : '—') + '</td>' +
      '<td class="num' + dim + '">' + a.self + '</td>' +
      '<td class="num' + dim + '">' + a.csat + '</td>' +
      '<td class="num dim">' + a.up + '</td>' +
      '</tr>';
  }).join('');
  if (el.kbEmpty) el.kbEmpty.hidden = rows.length > 0;
}

/* ---------------------------------------------------- live dashboard view */

// A metric band: borderless cells split by a hairline, each a large mono figure
// ruled off from its caption. Shared by the topbar strip and the dashboard.
function fillMetricBand(host, boxes) {
  if (!host) return;
  host.innerHTML = '';
  boxes.forEach(([key, value]) => {
    const box = document.createElement('div');
    box.className = 'stat';
    const strong = document.createElement('b');
    strong.textContent = String(value == null ? 0 : value);
    const label = document.createElement('span');
    label.textContent = t(key);
    box.append(strong, label);
    host.appendChild(box);
  });
}

// The dashboard reuses the same live state the inbox polls every 15 seconds, so
// it stays current without its own timer. On top of that live band it lays out
// the report: a window aggregate band, a daily volume chart and the per-agent
// output table, all read from the report endpoint (last 30 days by default).
function renderDashboard() {
  if (!el.dashStats) return;
  const stats = state.stats || {};
  fillMetricBand(el.dashStats, [
    ['dash.active', stats.open],
    ['dash.waiting', stats.queued],
    ['dash.online', stats.onlineAgents],
    ['dash.busy', stats.busyAgents],
    ['dash.offline', stats.offlineAgents],
    ['dash.visitors', stats.visitors]
  ]);

  const r = state.dashReport;
  fillMetricBand(el.dashWindow, [
    ['rep.conversations', r ? r.conversations : 0],
    ['rep.closed', r ? r.closed : 0],
    ['rep.messages', r ? r.messages : 0],
    ['rep.avgRating', r ? formatRating(r.avgRating) : '—'],
    ['rep.avgFirst', formatDuration(r ? r.avgFirstResponseSec : 0)],
    ['rep.avgResolution', formatDuration(r ? r.avgResolutionSec : 0)]
  ]);

  renderDashIssue(r);
  renderDashVolume((r && r.daily) || []);
  renderDashPerf((r && r.perAgent) || []);

  el.dashAgents.innerHTML = '';
  if (!state.agents.length) {
    el.dashAgents.appendChild(emptyNote(t('dash.empty')));
  } else {
    state.agents.forEach((agent) => el.dashAgents.appendChild(agentItem(agent)));
  }

  el.dashQueue.innerHTML = '';
  if (!state.queue.length) {
    el.dashQueue.appendChild(emptyNote(t('dash.noqueue')));
  } else {
    state.queue.forEach((conv, index) => el.dashQueue.appendChild(queueItem(conv, index)));
  }
}

// The issue line under the masthead: company, the window the figures cover, and
// when the page was last drawn — the same line a printed report carries.
function renderDashIssue(report) {
  if (!el.dashIssue) return;
  const parts = [];
  if (state.companyName) parts.push(state.companyName);
  if (report && report.from && report.to) {
    parts.push(isoDate(new Date(report.from)) + ' – ' + isoDate(new Date(report.to)));
  }
  const now = new Date();
  const hhmm = String(now.getHours()).padStart(2, '0') + ':' + String(now.getMinutes()).padStart(2, '0');
  parts.push(t('dash.updated') + ' ' + hhmm);
  el.dashIssue.textContent = parts.join(' · ');
}

// Daily conversation volume, drawn as an area + line chart in the report's
// voice: hairline gridlines, one ink line, and the peak touched in signal blue.
function renderDashVolume(daily) {
  if (!el.dashVolume) return;
  el.dashVolume.innerHTML = '';
  if (el.dashVolumeTag) el.dashVolumeTag.textContent = '';
  if (!daily.length) {
    el.dashVolume.appendChild(emptyNote(t('rep.none')));
    return;
  }

  const W = 640, H = 220, padL = 46, padR = 14, padT = 16, padB = 30;
  const n = daily.length;
  const max = daily.reduce((m, p) => Math.max(m, p.conversations || 0), 0) || 1;
  const plotW = W - padL - padR;
  const plotH = H - padT - padB;
  const base = padT + plotH;
  const X = (i) => (n === 1 ? padL + plotW / 2 : padL + (i * plotW) / (n - 1));
  const Y = (v) => padT + (1 - v / max) * plotH;

  let peak = 0;
  daily.forEach((p, i) => {
    if ((p.conversations || 0) > (daily[peak].conversations || 0)) peak = i;
  });

  const at = (i) => X(i).toFixed(1) + ' ' + Y(daily[i].conversations || 0).toFixed(1);
  const line = daily.map((_, i) => (i ? 'L' : 'M') + at(i)).join(' ');
  const area = line + ' L' + X(n - 1).toFixed(1) + ' ' + base + ' L' + X(0).toFixed(1) + ' ' + base + ' Z';

  // Conversation counts are whole numbers, so fractional gridlines read badly —
  // a max of 1 would label the mid line "1" twice. Use whole-number ticks: one
  // line per unit up to 4, otherwise 0 / mid / max.
  const ticks = [];
  if (max <= 4) {
    for (let v = 0; v <= max; v++) ticks.push(v);
  } else {
    ticks.push(0, Math.round(max / 2), max);
  }
  const grid = ticks.map((v) => {
    const yy = Y(v).toFixed(1);
    const stroke = v === 0 ? 'var(--rule-strong)' : 'var(--rule)';
    return '<line x1="' + padL + '" y1="' + yy + '" x2="' + (W - padR) + '" y2="' + yy + '" stroke="' + stroke + '"/>' +
      '<text x="' + (padL - 6) + '" y="' + (Number(yy) + 3).toFixed(1) + '" text-anchor="end" fill="var(--muted)" font-size="10">' +
      v + '</text>';
  }).join('');

  const idxs = n > 2 ? [0, Math.round((n - 1) / 2), n - 1] : daily.map((_, i) => i);
  const xLabels = idxs.map((i) =>
    '<text x="' + X(i).toFixed(1) + '" y="' + (base + 18) + '" text-anchor="middle" fill="var(--muted)" font-size="10">' +
    esc(daily[i].date.slice(5)) + '</text>').join('');

  el.dashVolume.innerHTML =
    '<svg viewBox="0 0 ' + W + ' ' + H + '" role="img">' +
      grid +
      '<path d="' + area + '" fill="var(--dash-fill)"/>' +
      '<path d="' + line + '" fill="none" stroke="var(--fg)" stroke-width="2"/>' +
      '<circle cx="' + X(peak).toFixed(1) + '" cy="' + Y(daily[peak].conversations || 0).toFixed(1) + '" r="3" fill="var(--primary)"/>' +
      xLabels +
    '</svg>';

  if (el.dashVolumeTag) {
    el.dashVolumeTag.textContent = t('dash.peak') + ' ' + (daily[peak].conversations || 0) + ' · ' + daily[peak].date.slice(5);
  }
}

// Per-agent output over the window. Rows are built with the DOM so agent names
// can never inject markup.
function renderDashPerf(perAgent) {
  if (!el.dashPerf) return;
  el.dashPerf.innerHTML = '';
  if (!perAgent.length) {
    const row = document.createElement('tr');
    const cell = document.createElement('td');
    cell.colSpan = 5;
    cell.className = 'muted';
    cell.textContent = t('rep.none');
    row.appendChild(cell);
    el.dashPerf.appendChild(row);
    return;
  }
  perAgent.forEach((item) => {
    const row = document.createElement('tr');
    [
      { text: item.agentName || item.agentId, cls: '' },
      { text: String(item.conversations || 0), cls: 'num' },
      { text: String(item.messages || 0), cls: 'num' },
      { text: item.avgResponseSec ? formatDuration(item.avgResponseSec) : '—', cls: 'num' },
      { text: item.avgRating ? formatRating(item.avgRating) : '—', cls: 'num' }
    ].forEach(({ text, cls }) => {
      const cell = document.createElement('td');
      if (cls) cell.className = cls;
      cell.textContent = text;
      row.appendChild(cell);
    });
    el.dashPerf.appendChild(row);
  });
}

/* -------------------------------------------------------- reports view */

function isoDate(date) {
  const pad = (n) => String(n).padStart(2, '0');
  return date.getFullYear() + '-' + pad(date.getMonth() + 1) + '-' + pad(date.getDate());
}

function initReports() {
  if (el.reportFrom && !el.reportFrom.value) {
    const to = new Date();
    const from = new Date(to.getTime() - 29 * 86400000);
    el.reportFrom.value = isoDate(from);
    el.reportTo.value = isoDate(to);
  }
  loadReports();
}

function reportParams() {
  const params = new URLSearchParams();
  if (el.reportFrom && el.reportFrom.value) params.set('from', el.reportFrom.value);
  if (el.reportTo && el.reportTo.value) params.set('to', el.reportTo.value);
  return params;
}

function loadReports() {
  return api('/api/v1/agent/reports?' + reportParams().toString())
    .then((report) => {
      state.report = report;
      renderReports();
    })
    .catch((err) => toast(t('notice.failed', { msg: err.message })));
}

function renderReports() {
  if (!el.reportStats) return;
  const r = state.report;
  const boxes = [
    ['rep.conversations', r ? r.conversations : 0],
    ['rep.closed', r ? r.closed : 0],
    ['rep.messages', r ? r.messages : 0],
    ['rep.ratings', r ? r.ratings : 0],
    ['rep.avgRating', r ? formatRating(r.avgRating) : '—'],
    ['rep.avgFirst', formatDuration(r ? r.avgFirstResponseSec : 0)],
    ['rep.avgResolution', formatDuration(r ? r.avgResolutionSec : 0)]
  ];
  fillMetricBand(el.reportStats, boxes);

  el.reportAgents.innerHTML = '';
  const perAgent = (r && r.perAgent) || [];
  if (!perAgent.length) {
    const row = document.createElement('tr');
    const cell = document.createElement('td');
    cell.colSpan = 5;
    cell.className = 'muted';
    cell.textContent = t('rep.none');
    row.appendChild(cell);
    el.reportAgents.appendChild(row);
  } else {
    perAgent.forEach((item) => {
      const row = document.createElement('tr');
      const values = [
        item.agentName || item.agentId,
        String(item.conversations || 0),
        String(item.messages || 0),
        item.avgResponseSec ? formatDuration(item.avgResponseSec) : '—',
        item.avgRating ? formatRating(item.avgRating) : '—'
      ];
      values.forEach((value) => {
        const cell = document.createElement('td');
        cell.textContent = value;
        row.appendChild(cell);
      });
      el.reportAgents.appendChild(row);
    });
  }

  renderReportTrend((r && r.daily) || []);
}

function renderReportTrend(daily) {
  if (!el.reportTrend) return;
  el.reportTrend.innerHTML = '';
  if (!daily.length) {
    el.reportTrend.appendChild(emptyNote(t('rep.none')));
    return;
  }
  const max = daily.reduce((m, point) => Math.max(m, point.conversations || 0), 0) || 1;
  daily.forEach((point) => {
    const col = document.createElement('div');
    col.className = 'trend-col';
    const bar = document.createElement('div');
    bar.className = 'trend-bar';
    bar.style.height = Math.max(3, Math.round(((point.conversations || 0) / max) * 100)) + '%';
    bar.title = point.date + ' · ' + (point.conversations || 0) + ' / ' + (point.messages || 0);
    const label = document.createElement('span');
    label.className = 'trend-label';
    label.textContent = point.date.slice(5);
    col.append(bar, label);
    el.reportTrend.appendChild(col);
  });
}

function formatRating(value) {
  return value ? value.toFixed(1) : '—';
}

// Durations arrive as raw seconds, but a window aggregate can run into the
// hundred-thousands of seconds. Show the value at the scale it is read at,
// carrying its own unit so the caption can stay plain.
function formatDuration(sec) {
  const s = Math.max(0, Math.round(Number(sec) || 0));
  if (s < 60) return s + 's';
  if (s < 3600) return Math.round(s / 60) + 'm';
  if (s < 86400) return ((s / 3600).toFixed(1) + 'h').replace('.0h', 'h');
  return ((s / 86400).toFixed(1) + 'd').replace('.0d', 'd');
}

// The CSV export carries the same window as the report. It streams a file, so it
// uses fetch directly rather than the JSON helper.
function exportReports() {
  fetch('/api/v1/agent/reports.csv?' + reportParams().toString(), {
    headers: { Authorization: 'Bearer ' + state.token }
  }).then(async (res) => {
    if (!res.ok) throw new Error(res.statusText);
    const blob = await res.blob();
    const url = URL.createObjectURL(blob);
    const link = document.createElement('a');
    link.href = url;
    link.download = 'conversations.csv';
    document.body.appendChild(link);
    link.click();
    link.remove();
    URL.revokeObjectURL(url);
  }).catch((err) => toast(t('notice.failed', { msg: err.message })));
}

/* ----------------------------------------------------------- audit view */

function loadAudit() {
  return api('/api/v1/admin/audit?limit=200')
    .then((body) => {
      state.audit = body.entries || [];
      renderAudit();
    })
    .catch((err) => toast(t('notice.failed', { msg: err.message })));
}

function renderAudit() {
  if (!el.auditRows) return;
  el.auditRows.innerHTML = '';
  const entries = state.audit || [];
  if (!entries.length) {
    const row = document.createElement('tr');
    const cell = document.createElement('td');
    cell.colSpan = 5;
    cell.className = 'muted';
    cell.textContent = t('audit.empty');
    row.appendChild(cell);
    el.auditRows.appendChild(row);
    return;
  }
  entries.forEach((entry) => {
    const row = document.createElement('tr');
    const values = [
      dateTimeText(entry.createdAt),
      entry.actorName || entry.actorId || '—',
      entry.action,
      entry.target || '—',
      entry.detail || '—'
    ];
    values.forEach((value) => {
      const cell = document.createElement('td');
      cell.textContent = value;
      row.appendChild(cell);
    });
    el.auditRows.appendChild(row);
  });
}

/* ----------------------------------------------------- message search view */

// Fuzzy-search the messages exchanged between visitors and agents. The backend
// already exposes GET /api/v1/agent/search (LIKE over message bodies); this view
// lets an agent type a keyword and jump straight into the conversation a hit
// came from. Search is scoped to the signed-in tenant by the server.
function runSearch() {
  const keyword = (el.msInput.value || '').trim();
  state.ms.keyword = keyword;
  if (!keyword) {
    state.ms.results = [];
    renderSearchResults();
    return;
  }
  api('/api/v1/agent/search?limit=50&q=' + encodeURIComponent(keyword))
    .then((body) => {
      state.ms.results = body.messages || [];
      renderSearchResults();
    })
    .catch((err) => toast(t('notice.failed', { msg: err.message })));
}

// highlight wraps every literal occurrence of the keyword in <mark> so the hit
// stands out. Both sides are HTML-escaped first, and regex metacharacters in
// the keyword are neutralised, so a user-supplied string can never inject markup.
function highlightMatches(text, keyword) {
  const safe = esc(text || '');
  if (!keyword) return safe;
  const pattern = new RegExp(esc(keyword).replace(/[.*+?^${}()|[\]\\]/g, '\\$&'), 'ig');
  return safe.replace(pattern, (match) => '<mark>' + match + '</mark>');
}

function renderSearchResults() {
  if (!el.msResults) return;
  const keyword = state.ms.keyword;
  const results = state.ms.results || [];
  el.msResults.innerHTML = '';

  if (!keyword) {
    el.msMeta.textContent = t('ms.noQuery');
    return;
  }
  if (!results.length) {
    el.msMeta.textContent = '';
    const empty = document.createElement('p');
    empty.className = 'empty';
    empty.textContent = t('ms.empty');
    el.msResults.appendChild(empty);
    return;
  }

  el.msMeta.textContent = t('ms.count', { n: results.length });
  results.forEach((msg) => {
    // Enrich with the cached conversation when we have it, so the row shows the
    // visitor label (with note tag) instead of a bare id tail.
    const conv = state.conversations.find((c) => c.id === msg.conversationId);
    const isAgent = msg.senderType === 'agent';
    const who = isAgent ? t('ms.agent') : t('ms.visitor');
    const name = conv ? visitorLabel(conv) : t('ms.visitor');

    const row = document.createElement('div');
    row.className = 'ms-result';
    row.setAttribute('role', 'button');
    row.tabIndex = 0;
    if (!isAgent) row.setAttribute('data-side', 'visitor');
    row.addEventListener('click', () => openSearchResult(msg.conversationId));
    row.addEventListener('keydown', (event) => {
      if (event.key === 'Enter' || event.key === ' ') { event.preventDefault(); openSearchResult(msg.conversationId); }
    });

    const head = document.createElement('div');
    head.className = 'ms-result-head';
    const whoEl = document.createElement('span');
    whoEl.className = 'ms-who';
    whoEl.textContent = who + ' · ' + name;
    const timeEl = document.createElement('span');
    timeEl.className = 'ms-time';
    timeEl.textContent = dateTimeText(msg.createdAt);
    head.append(whoEl, timeEl);

    const body = document.createElement('p');
    body.className = 'ms-snippet';
    if (msg.contentType === 'image') body.textContent = t('chat.image');
    else body.innerHTML = highlightMatches(msg.content, keyword);

    row.append(head, body);
    el.msResults.appendChild(row);
  });
}

// openSearchResult jumps back to the inbox and opens the conversation a hit came
// from, reusing the normal thread loader so read state and history stay correct.
function openSearchResult(convId) {
  if (!convId) return;
  setView('inbox');
  loadConversations().finally(() => selectConversation(convId));
}

/* -------------------------------------------------------- site config view */

function addFAQRow() {
  const row = document.createElement('tr');
  faqKeySeq += 1;
  row.dataset.faqKey = 'k' + faqKeySeq;
  row.innerHTML = [
    '<td class="col-idx" data-row-index></td>',
    '<td class="col-parent"><select data-faq-parent></select></td>',
    '<td><textarea rows="2" maxlength="120" data-faq-question></textarea></td>',
    '<td><textarea rows="3" maxlength="400" data-faq-answer></textarea></td>',
    '<td class="col-act">' + rowActionsMarkup() + '</td>'
  ].join('');
  el.faqRows.appendChild(row);
  return row;
}

// Options reference other rows by their visible row number, which is what the
// operator reads in the "#" column, while the value stays the row's key so a
// reorder or a removal cannot silently repoint an existing follow-up.
function renderFAQParents() {
  const rows = Array.from(el.faqRows.querySelectorAll('tr'));
  rows.forEach((row) => {
    const select = row.querySelector('[data-faq-parent]');
    const previous = select.value;
    select.innerHTML = '';
    const root = document.createElement('option');
    root.value = '';
    root.textContent = t('faq.parentRoot');
    select.appendChild(root);
    rows.forEach((other, index) => {
      if (other === row) return;
      const option = document.createElement('option');
      option.value = other.dataset.faqKey;
      option.textContent = '#' + (index + 1);
      select.appendChild(option);
    });
    select.value = previous;
  });
}

function refreshFAQTable() {
  renderRowActions();
  renderFAQParents();
  renderFAQFlow();
}

// Renders the Gantt-like flow map: one row per question in visitor order, with the
// bar stepping one column to the right per level of the chain. A parent link that
// is missing or points at the row itself is shown as top level, matching what the
// server normalises on save.
function renderFAQFlow() {
  if (!el.faqFlow) return;
  el.faqFlow.innerHTML = '';

  const items = Array.from(el.faqRows.querySelectorAll('tr')).map((row, index) => ({
    key: row.dataset.faqKey,
    index: index,
    question: row.querySelector('[data-faq-question]').value.trim(),
    parentKey: row.querySelector('[data-faq-parent]').value
  }));
  const byKey = new Set(items.map((item) => item.key));
  items.forEach((item) => {
    if (item.parentKey === item.key || !byKey.has(item.parentKey)) item.parentKey = '';
  });

  const childrenByKey = new Map();
  items.forEach((item) => {
    if (!childrenByKey.has(item.parentKey)) childrenByKey.set(item.parentKey, []);
    childrenByKey.get(item.parentKey).push(item);
  });

  const flow = [];
  const walk = (parentKey, depth) => {
    (childrenByKey.get(parentKey) || []).forEach((item) => {
      item.depth = depth;
      flow.push(item);
      walk(item.key, depth + 1);
    });
  };
  walk('', 0);
  // Entries that are only reachable through a cycle would never be walked, so show
  // them at the top level as well instead of dropping them from the map.
  items.forEach((item) => {
    if (item.depth === undefined) {
      item.depth = 0;
      flow.push(item);
    }
  });

  el.faqFlow.style.setProperty('--steps', String(flow.reduce((max, item) => Math.max(max, item.depth + 1), 1)));

  if (!flow.length) {
    const empty = document.createElement('p');
    empty.className = 'flow-empty';
    empty.textContent = t('faq.flowEmpty');
    el.faqFlow.appendChild(empty);
    return;
  }

  flow.forEach((item) => {
    const row = document.createElement('div');
    row.className = 'flow-row';
    row.style.setProperty('--depth', String(item.depth));
    row.style.setProperty('--step', String(item.depth + 1));
    row.title = item.question;
    row.addEventListener('click', () => focusFAQRow(item.key));

    const label = document.createElement('div');
    label.className = 'flow-label';
    const step = document.createElement('span');
    step.className = 'flow-step';
    step.textContent = String(item.depth + 1);
    const index = document.createElement('span');
    index.className = 'flow-idx';
    index.textContent = '#' + (item.index + 1);
    const question = document.createElement('span');
    question.className = 'flow-q';
    question.textContent = item.question;
    label.append(step, index, question);

    const track = document.createElement('div');
    track.className = 'flow-track';
    const bar = document.createElement('span');
    bar.className = 'flow-bar';
    track.appendChild(bar);

    row.append(label, track);
    el.faqFlow.appendChild(row);
  });
}

function focusFAQRow(key) {
  const row = el.faqRows.querySelector('tr[data-faq-key="' + key + '"]');
  if (!row) return;
  row.scrollIntoView({ behavior: 'smooth', block: 'nearest' });
  row.classList.add('row-flash');
  window.setTimeout(() => row.classList.remove('row-flash'), 900);
}

function addNavRow(item) {
  const row = document.createElement('tr');
  row.innerHTML = [
    '<td><input type="text" maxlength="24" data-nav-label /></td>',
    '<td><input type="text" maxlength="200" list="nav-targets" data-nav-target /></td>',
    '<td class="col-act">' + rowActionsMarkup() + '</td>'
  ].join('');
  row.querySelector('[data-nav-label]').value = item.label || '';
  row.querySelector('[data-nav-target]').value = item.target || '';
  el.navRows.appendChild(row);
}

function rowActionsMarkup() {
  return [
    '<div class="row-actions">',
    '<button class="icon-btn" type="button" data-move-up></button>',
    '<button class="icon-btn" type="button" data-move-down></button>',
    '<button class="icon-btn" type="button" data-remove></button>',
    '</div>'
  ].join('');
}

function onRowAction(event) {
  const button = event.target.closest('button');
  if (!button) return;
  const row = button.closest('tr');
  if (!row) return;
  const body = row.parentNode;
  if (button.hasAttribute('data-remove')) {
    row.remove();
  } else if (button.hasAttribute('data-move-up') && row.previousElementSibling) {
    body.insertBefore(row, row.previousElementSibling);
  } else if (button.hasAttribute('data-move-down') && row.nextElementSibling) {
    body.insertBefore(row.nextElementSibling, row);
  }
  if (body === el.faqRows) refreshFAQTable();
  else renderRowActions();
}

function renderRowActions() {
  const tables = [
    { body: el.faqRows, index: true },
    { body: el.navRows, index: false }
  ];
  tables.forEach(({ body, index }) => {
    const rows = Array.from(body.querySelectorAll('tr'));
    rows.forEach((row, position) => {
      if (index) row.querySelector('[data-row-index]').textContent = String(position + 1);
      const up = row.querySelector('[data-move-up]');
      const down = row.querySelector('[data-move-down]');
      const remove = row.querySelector('[data-remove]');
      setActionButton(up, '↑', t('action.up'), position === 0);
      setActionButton(down, '↓', t('action.down'), position === rows.length - 1);
      setActionButton(remove, '✕', t('action.remove'), false);
    });
  });
}

function setActionButton(button, glyph, label, disabled) {
  if (!button) return;
  button.textContent = glyph;
  button.title = label;
  button.setAttribute('aria-label', label);
  button.disabled = disabled;
}

function fillConfigTables(cfg) {
  el.greetingInput.value = cfg.greeting || '';
  el.widgetLocale.value = cfg.locale || 'auto';
  const faqs = cfg.faqs || [];
  el.faqRows.innerHTML = '';
  const rowByID = new Map();
  faqs.forEach((item) => {
    const row = addFAQRow();
    rowByID.set(item.id, row);
    row.querySelector('[data-faq-question]').value = item.question || '';
    row.querySelector('[data-faq-answer]').value = item.answer || '';
  });
  renderFAQParents();
  faqs.forEach((item) => {
    const row = rowByID.get(item.id);
    const parent = rowByID.get(item.parent);
    if (row && parent) row.querySelector('[data-faq-parent]').value = parent.dataset.faqKey;
  });

  el.navRows.innerHTML = '';
  (cfg.navigation || []).forEach((item) => addNavRow(item));
  refreshFAQTable();
}

function collectFAQs() {
  const entries = Array.from(el.faqRows.querySelectorAll('tr'))
    .map((row) => ({
      key: row.dataset.faqKey,
      parentKey: row.querySelector('[data-faq-parent]').value,
      question: row.querySelector('[data-faq-question]').value.trim(),
      answer: row.querySelector('[data-faq-answer]').value.trim()
    }))
    .filter((entry) => entry.question && entry.answer)
    .slice(0, MAX_FAQS);

  const indexByKey = new Map();
  entries.forEach((entry, index) => indexByKey.set(entry.key, index));

  return entries.map((entry, index) => {
    const parentIndex = indexByKey.has(entry.parentKey) ? indexByKey.get(entry.parentKey) : -1;
    return {
      id: 'f' + (index + 1),
      question: entry.question,
      answer: entry.answer,
      parent: parentIndex >= 0 ? 'f' + (parentIndex + 1) : ''
    };
  });
}

function collectNav() {
  return Array.from(el.navRows.querySelectorAll('tr')).map((row) => ({
    label: row.querySelector('[data-nav-label]').value.trim(),
    target: row.querySelector('[data-nav-target]').value.trim()
  })).filter((item) => item.target).slice(0, MAX_NAV);
}

function loadSiteConfig() {
  return api('/api/v1/admin/site-config')
    .then((cfg) => {
      state.siteConfig = cfg;
      fillConfigTables(cfg);
      renderTopnav();
      if (el.cannedAutoReply) el.cannedAutoReply.checked = !!cfg.autoReplyEnabled;
      if (el.showVisitorIp) el.showVisitorIp.checked = !!cfg.showVisitorIp;
      if (el.uploadEnabled) el.uploadEnabled.checked = cfg.uploadEnabled !== false;
      if (el.ticketEnabled) el.ticketEnabled.checked = !!cfg.ticketEnabled;
      if (el.emergencyStop) el.emergencyStop.checked = !!cfg.emergencyStopEnabled;
      if (el.consoleIPRestricted) el.consoleIPRestricted.checked = !!cfg.consoleIpRestricted;
      if (el.consoleIPList) el.consoleIPList.value = (cfg.consoleIpAllowlist || []).join('\n');
    })
    .catch((err) => toast(t('notice.failed', { msg: err.message })));
}

// loadFeatureFlags reads the module switches from the public widget config, so
// the console can hide whole entry points for admins and regular agents alike.
// An unfetched flag reads as "off".
function loadFeatureFlags() {
  return fetch('/api/v1/widget/config')
    .then((res) => res.json())
    .then((cfg) => {
      state.features = {
        tickets: !!cfg.ticketEnabled,
        paused: !!cfg.intakePaused,
        emergencyStop: !!cfg.emergencyStopEnabled,
        // db tells whether this deployment mounts the dedicated-database
        // self-service. It is only offered by a multi-tenant platform, so a
        // single-tenant install reports false and never shows the entry.
        db: !!cfg.dbSelfService
      };
      renderTopnav();
      renderDeskStatus();
    })
    .catch(() => {});
}

function ticketsEnabled() {
  return !!(state.features && state.features.tickets);
}

// dbSelfServiceEnabled reports whether the console may offer the dedicated
// database page. An unfetched flag reads as "off", so a single-tenant install
// — where the route is not mounted — never probes it.
function dbSelfServiceEnabled() {
  return !!(state.features && state.features.db);
}

// renderDeskStatus paints the emergency desk controls: a badge every operator
// sees whenever intake is paused, and the administrator's single button that
// flips between "end all conversations" and "resume intake".
function renderDeskStatus() {
  const paused = !!(state.features && state.features.paused);
  if (el.deskPausedBadge) el.deskPausedBadge.hidden = !paused;
  if (!el.deskStop) return;
  // The emergency control is administrator-only and can be switched off for
  // the whole site from the console settings.
  const admin = !!(state.agent && state.agent.role === 'admin');
  const enabled = !!(state.features && state.features.emergencyStop);
  el.deskStop.hidden = !admin || !enabled;
  if (!admin || !enabled) return;
  el.deskStop.textContent = paused ? t('stop.resume') : t('stop.button');
  el.deskStop.className = paused ? 'btn primary' : 'btn warn';
}

// deskStop is the administrator's emergency stop. It confirms first — the
// action is irreversible — then pauses intake and ends every live conversation
// in one request.
function deskStop() {
  openDialog({
    kicker: t('stop.button'),
    title: t('stop.confirmTitle'),
    html: '<p class="hint">' + t('stop.confirmBody') + '</p>',
    actions: [
      { label: t('dlg.cancel'), cancel: true },
      { label: t('stop.confirmOk'), danger: true, pick: () => true }
    ]
  }).then((ok) => {
    if (!ok) return;
    el.deskStop.disabled = true;
    api('/api/v1/admin/desk-stop', { method: 'POST' })
      .then((res) => {
        toast(t('stop.done', { n: res.closedCount || 0 }));
        return loadFeatureFlags();
      })
      .then(() => refreshAll())
      .catch((err) => toast(t('stop.failed', { msg: err.message })))
      .finally(() => { el.deskStop.disabled = false; });
  });
}

// deskResume reopens the desk to new conversations.
function deskResume() {
  el.deskStop.disabled = true;
  api('/api/v1/admin/desk-resume', { method: 'POST' })
    .then(() => { toast(t('stop.resumed')); return loadFeatureFlags(); })
    .catch((err) => toast(t('stop.failed', { msg: err.message })))
    .finally(() => { el.deskStop.disabled = false; });
}

function saveSiteConfig() {
  const autoReplyEnabled = el.cannedAutoReply ? el.cannedAutoReply.checked : false;
  const showVisitorIp = el.showVisitorIp ? el.showVisitorIp.checked : false;
  const uploadEnabled = el.uploadEnabled ? el.uploadEnabled.checked : true;
  const ticketEnabled = el.ticketEnabled ? el.ticketEnabled.checked : false;
  const emergencyStopEnabled = el.emergencyStop ? el.emergencyStop.checked : false;
  const consoleIPRestricted = el.consoleIPRestricted ? el.consoleIPRestricted.checked : false;
  const consoleIPAllowlist = el.consoleIPList
    ? el.consoleIPList.value.split('\n').map((line) => line.trim()).filter(Boolean)
    : [];
  // Switching the gate on with nothing listed would lock the whole desk out,
  // so refuse it here as well as on the server.
  if (consoleIPRestricted && !consoleIPAllowlist.length) {
    toast(t('notice.failed', { msg: t('acl.errEmpty') }));
    return;
  }
  api('/api/v1/admin/site-config', {
    method: 'POST',
    body: JSON.stringify({ greeting: el.greetingInput.value.trim(), locale: el.widgetLocale.value, faqs: collectFAQs(), navigation: collectNav(), autoReplyEnabled, showVisitorIp, uploadEnabled, ticketEnabled, emergencyStopEnabled, consoleIpRestricted: consoleIPRestricted, consoleIpAllowlist: consoleIPAllowlist })
  })
    .then((cfg) => {
      state.siteConfig = cfg;
      fillConfigTables(cfg);
      renderTopnav();
      loadFeatureFlags();
      toast(t('notice.saved'));
    })
    .catch((err) => toast(t('notice.failed', { msg: err.message })));
}

/* ------------------------------------------------- settings sections */

// The settings view is split into focus groups: a hairline section list on the
// left, one group's cards on the right. Switching sections only toggles
// visibility; every save still writes the whole site config in one call.
const CFG_SECTIONS = ['visitor', 'agents', 'leads', 'tickets', 'emergency', 'access', 'channels', 'team'];

function visibleCardCount(section) {
  let n = 0;
  section.querySelectorAll('.config-card').forEach((card) => { if (!card.hidden) n += 1; });
  return n;
}

// renderCfgNav keeps the section list honest: a group whose cards are all
// hidden for the current role drops out of the nav and is never the active one.
function renderCfgNav() {
  if (!el.cfgNav || !el.settings) return;
  const counts = {};
  CFG_SECTIONS.forEach((name) => {
    const section = el.settings.querySelector('.cfg-section[data-section="' + name + '"]');
    if (!section) return;
    const n = visibleCardCount(section);
    counts[name] = n;
    const btn = el.cfgNav.querySelector('button[data-section="' + name + '"]');
    if (btn) {
      btn.hidden = n === 0;
      const badge = btn.querySelector('.n');
      if (badge) badge.textContent = String(n);
    }
  });
  if (!counts[state.settingsSection]) {
    state.settingsSection = CFG_SECTIONS.find((name) => counts[name] > 0) || 'visitor';
  }
  applySettingsSection();
}

function applySettingsSection() {
  if (!el.settings) return;
  el.settings.querySelectorAll('.cfg-section').forEach((section) => {
    section.hidden = section.getAttribute('data-section') !== state.settingsSection;
  });
  if (el.cfgNav) {
    el.cfgNav.querySelectorAll('button[data-section]').forEach((btn) => {
      btn.setAttribute('data-active', btn.getAttribute('data-section') === state.settingsSection ? '1' : '0');
    });
  }
}

function setSettingsSection(name) {
  if (CFG_SECTIONS.indexOf(name) < 0) return;
  state.settingsSection = name;
  localStorage.setItem(STORE_KEYS.section, name);
  applySettingsSection();
}

/* ----------------------------------------------------- canned replies */

// loadCannedReplies fetches every template and renders the settings table.
function loadCannedReplies() {
  if (!el.cannedRows) return;
  api('/api/v1/agent/canned-replies')
    .then((data) => renderCannedRows(data.replies || []))
    .catch(() => renderCannedRows([]));
}

function renderCannedRows(replies) {
  el.cannedRows.innerHTML = '';
  if (!replies.length) {
    const tr = document.createElement('tr');
    const td = document.createElement('td');
    td.colSpan = 4;
    td.className = 'pane-note';
    td.textContent = t('canned.empty');
    tr.appendChild(td);
    el.cannedRows.appendChild(tr);
    return;
  }
  replies.forEach((r) => el.cannedRows.appendChild(cannedRow(r)));
}

function cannedRow(r) {
  const tr = document.createElement('tr');
  tr.dataset.id = r.id;
  tr.innerHTML = [
    '<td><input class="canned-title" maxlength="80" data-i18n-attr="placeholder:canned.titleCol"></td>',
    '<td><textarea class="canned-content" rows="2" maxlength="2000" data-i18n-attr="placeholder:canned.contentCol"></textarea></td>',
    '<td><input class="canned-keywords" maxlength="200" data-i18n-attr="placeholder:canned.keywordsPh"></td>',
    '<td class="col-act">' +
      '<button class="btn ghost" data-canned-save type="button" data-i18n="canned.save">Save</button>' +
      '<button class="btn ghost" data-canned-delete type="button" data-i18n="canned.delete">Delete</button>' +
      '</td>'
  ].join('');
  tr.querySelector('.canned-title').value = r.title;
  tr.querySelector('.canned-content').value = r.content;
  tr.querySelector('.canned-keywords').value = r.keywords || '';
  tr.querySelector('[data-canned-save]').addEventListener('click', () => saveCannedReply(r.id, tr));
  tr.querySelector('[data-canned-delete]').addEventListener('click', () => deleteCannedReply(r.id));
  applyI18n(tr);
  return tr;
}

// addCannedRow appends an empty editable row. It is saved via the create API
// once the agent fills in title and content and clicks Save.
function addCannedRow() {
  if (!el.cannedRows) return;
  // Remove the empty-state row if present.
  const empty = el.cannedRows.querySelector('td[colspan]');
  if (empty) el.cannedRows.innerHTML = '';
  const tr = document.createElement('tr');
  tr.innerHTML = [
    '<td><input class="canned-title" maxlength="80" data-i18n-attr="placeholder:canned.titleCol"></td>',
    '<td><textarea class="canned-content" rows="2" maxlength="2000" data-i18n-attr="placeholder:canned.contentCol"></textarea></td>',
    '<td><input class="canned-keywords" maxlength="200" data-i18n-attr="placeholder:canned.keywordsPh"></td>',
    '<td class="col-act">' +
      '<button class="btn ghost" data-canned-save type="button" data-i18n="canned.save">Save</button>' +
      '<button class="btn ghost" data-canned-delete type="button" data-i18n="canned.delete">Delete</button>' +
      '</td>'
  ].join('');
  tr.querySelector('[data-canned-save]').addEventListener('click', () => saveCannedReply(null, tr));
  tr.querySelector('[data-canned-delete]').addEventListener('click', () => tr.remove());
  applyI18n(tr);
  el.cannedRows.appendChild(tr);
  tr.querySelector('.canned-title').focus();
}

function saveCannedReply(id, tr) {
  const title = tr.querySelector('.canned-title').value.trim();
  const content = tr.querySelector('.canned-content').value.trim();
  const keywords = tr.querySelector('.canned-keywords').value.trim();
  if (!title || !content) {
    toast(t('notice.failed', { msg: t('canned.titleCol') + ' & ' + t('canned.contentCol') }));
    return;
  }
  const body = JSON.stringify({ title, content, keywords });
  const req = id
    ? api('/api/v1/admin/canned-replies/' + id, { method: 'PATCH', body })
    : api('/api/v1/admin/canned-replies', { method: 'POST', body });
  req
    .then(() => { toast(t('notice.saved')); loadCannedReplies(); })
    .catch((err) => toast(t('notice.failed', { msg: err.message })));
}

function deleteCannedReply(id) {
  if (!id) return;
  api('/api/v1/admin/canned-replies/' + id, { method: 'DELETE' })
    .then(() => { toast(t('notice.saved')); loadCannedReplies(); })
    .catch((err) => toast(t('notice.failed', { msg: err.message })));
}

/* ----------------------------------------------------------------- tickets */

// The status tabs at the top of the ticket list, plus the leading "all" entry.
// An empty id means "no filter".
const TICKET_STATUSES = [
  { id: '', key: 'tk.filterAll' },
  { id: 'new', key: 'tk.status.new' },
  { id: 'open', key: 'tk.status.open' },
  { id: 'pending', key: 'tk.status.pending' },
  { id: 'resolved', key: 'tk.status.resolved' },
  { id: 'closed', key: 'tk.status.closed' }
];

const TICKET_PRIORITIES = ['low', 'normal', 'high', 'urgent'];

function ticketStatusLabel(status) {
  return t('tk.status.' + status);
}

function ticketPriorityLabel(priority) {
  return t('tk.priority.' + priority);
}

// renderTicketTabs paints the status filter, tagging each tab with its count
// when the last list response carried them.
function renderTicketTabs() {
  if (!el.tkTabs) return;
  el.tkTabs.innerHTML = '';
  TICKET_STATUSES.forEach((tab) => {
    const button = document.createElement('button');
    button.type = 'button';
    button.dataset.status = tab.id;
    button.setAttribute('data-active', state.ticketFilter.status === tab.id ? '1' : '0');
    const count = tab.id ? (state.ticketCounts[tab.id] || 0) : totalTicketCount();
    button.textContent = t(tab.key) + (count ? ' ' + count : '');
    el.tkTabs.appendChild(button);
  });
}

function totalTicketCount() {
  return Object.keys(state.ticketCounts).reduce((sum, key) => sum + (state.ticketCounts[key] || 0), 0);
}

// loadTickets fetches the list for the current filter and asks for the
// per-status counters so the tabs stay in step.
function loadTickets() {
  const f = state.ticketFilter;
  const params = new URLSearchParams();
  if (f.status) params.set('status', f.status);
  if (f.mine) params.set('mine', 'true');
  if (f.q) params.set('q', f.q);
  params.set('counts', 'true');
  return api('/api/v1/agent/tickets?' + params.toString())
    .then((data) => {
      state.tickets = data.tickets || [];
      if (data.counts) state.ticketCounts = data.counts;
      renderTicketTabs();
      renderTicketList();
    })
    .catch((err) => toast(t('notice.failed', { msg: err.message })));
}

function renderTicketList() {
  if (!el.tkList) return;
  el.tkList.innerHTML = '';
  const tickets = state.tickets || [];
  if (!tickets.length) {
    const empty = document.createElement('p');
    empty.className = 'pane-note tk-list-empty';
    empty.textContent = t('tk.empty');
    el.tkList.appendChild(empty);
    return;
  }
  tickets.forEach((ticket) => el.tkList.appendChild(ticketRow(ticket)));
}

function ticketRow(ticket) {
  const row = document.createElement('button');
  row.type = 'button';
  row.className = 'tk-row';
  row.dataset.id = ticket.id;
  const open = state.ticketDetail && state.ticketDetail.ticket && state.ticketDetail.ticket.id === ticket.id;
  row.setAttribute('data-active', open ? '1' : '0');
  const assignee = ticket.assigneeName ? esc(ticket.assigneeName) : esc(t('tk.unassigned'));
  row.innerHTML =
    '<div class="tk-row-top">' +
      '<span class="tk-row-subject">' + esc(ticket.subject) + '</span>' +
      '<span class="tk-pri" data-pri="' + esc(ticket.priority) + '">' + esc(ticketPriorityLabel(ticket.priority)) + '</span>' +
    '</div>' +
    '<div class="tk-row-meta">' +
      '<span class="tk-badge" data-status="' + esc(ticket.status) + '">' + esc(ticketStatusLabel(ticket.status)) + '</span>' +
      '<span class="tk-row-assignee">' + assignee + '</span>' +
      '<span class="tk-row-time">' + esc(dateTimeText(ticket.updatedAt)) + '</span>' +
    '</div>';
  row.addEventListener('click', () => openTicket(ticket.id));
  return row;
}

function openTicket(id) {
  return api('/api/v1/agent/tickets/' + id)
    .then((detail) => {
      state.ticketDetail = detail;
      renderTicketList();
      renderTicketDetail();
    })
    .catch((err) => toast(t('notice.failed', { msg: err.message })));
}

function renderTicketDetail() {
  if (!el.tkBody) return;
  const detail = state.ticketDetail;
  if (!detail || !detail.ticket) {
    el.tkEmpty.hidden = false;
    el.tkBody.hidden = true;
    return;
  }
  el.tkEmpty.hidden = true;
  el.tkBody.hidden = false;
  const ticket = detail.ticket;

  el.tkSubject.value = ticket.subject || '';
  el.tkCategory.value = ticket.category || '';
  fillTicketSelect(el.tkStatus, TICKET_STATUSES.slice(1).map((s) => ({ id: s.id, label: t(s.key) })), ticket.status);
  fillTicketSelect(el.tkPriority, TICKET_PRIORITIES.map((p) => ({ id: p, label: ticketPriorityLabel(p) })), ticket.priority);
  fillTicketSelect(el.tkAssignee,
    [{ id: '', label: t('tk.unassigned') }].concat(state.agents.map((a) => ({ id: a.id, label: a.displayName || a.username }))),
    ticket.assigneeId || '');
  el.tkDelete.hidden = !(state.agent && state.agent.role === 'admin');

  renderTicketFacts(ticket);
  renderTicketThread(detail.messages || []);
}

function fillTicketSelect(select, options, value) {
  if (!select) return;
  select.innerHTML = '';
  options.forEach((opt) => {
    const option = document.createElement('option');
    option.value = opt.id;
    option.textContent = opt.label;
    select.appendChild(option);
  });
  select.value = value == null ? '' : value;
}

function renderTicketFacts(ticket) {
  const facts = [
    [t('tk.created'), dateTimeText(ticket.createdAt)],
    [t('tk.updated'), dateTimeText(ticket.updatedAt)]
  ];
  if (ticket.visitorId) {
    const name = ticket.visitorName || String(ticket.visitorId).slice(-8);
    facts.push([t('tk.visitor'), name]);
  }
  if (ticket.creatorName) facts.push([t('tk.creator'), ticket.creatorName]);
  if (ticket.conversationId) facts.push([t('tk.conversation'), String(ticket.conversationId).slice(-8)]);
  if (ticket.resolvedAt) facts.push([t('tk.resolved'), dateTimeText(ticket.resolvedAt)]);
  el.tkFacts.innerHTML = facts.map((row) =>
    '<div class="tk-fact"><dt>' + esc(row[0]) + '</dt><dd>' + esc(row[1]) + '</dd></div>').join('');
}

// renderTicketThread shows the ticket's own description first (when present),
// then every reply and internal note in order.
function renderTicketThread(messages) {
  el.tkThread.innerHTML = '';
  el.tkThreadCount.textContent = String(messages.length);
  const ticket = state.ticketDetail.ticket;
  if (ticket.description) {
    el.tkThread.appendChild(ticketEntry({ authorName: ticket.creatorName || t('tk.system'), body: ticket.description, internal: false, createdAt: ticket.createdAt }, true));
  }
  if (!messages.length && !ticket.description) {
    const empty = document.createElement('p');
    empty.className = 'pane-note';
    empty.textContent = t('tk.noActivity');
    el.tkThread.appendChild(empty);
    return;
  }
  messages.forEach((m) => el.tkThread.appendChild(ticketEntry(m, false)));
}

function ticketEntry(entry, origin) {
  const node = document.createElement('article');
  node.className = 'tk-entry' + (entry.internal ? ' internal' : '') + (origin ? ' origin' : '');
  node.innerHTML =
    '<div class="tk-entry-head">' +
      '<span class="tk-entry-author">' + esc(entry.authorName || t('tk.system')) + '</span>' +
      (entry.internal ? '<span class="tk-entry-flag">' + esc(t('tk.internalTag')) + '</span>' : '') +
      '<span class="tk-entry-time">' + esc(dateTimeText(entry.createdAt)) + '</span>' +
    '</div>' +
    '<div class="tk-entry-body">' + esc(entry.body).replace(/\n/g, '<br />') + '</div>';
  return node;
}

// createTicket opens a fresh blank ticket with a placeholder subject so the
// operator lands straight in the editor.
function createTicket() {
  api('/api/v1/agent/tickets', { method: 'POST', body: JSON.stringify({ subject: t('tk.newSubject'), priority: 'normal' }) })
    .then((ticket) => {
      toast(t('notice.saved'));
      state.ticketFilter.status = '';
      return loadTickets().then(() => openTicket(ticket.id));
    })
    .catch((err) => toast(t('notice.failed', { msg: err.message })));
}

function saveTicket() {
  const detail = state.ticketDetail;
  if (!detail || !detail.ticket) return;
  const body = {
    subject: el.tkSubject.value.trim(),
    status: el.tkStatus.value,
    priority: el.tkPriority.value,
    category: el.tkCategory.value.trim(),
    assigneeId: el.tkAssignee.value
  };
  api('/api/v1/agent/tickets/' + detail.ticket.id, { method: 'PATCH', body: JSON.stringify(body) })
    .then(() => { toast(t('notice.saved')); return loadTickets(); })
    .then(() => openTicket(detail.ticket.id))
    .catch((err) => toast(t('notice.failed', { msg: err.message })));
}

function sendTicketReply() {
  const detail = state.ticketDetail;
  if (!detail || !detail.ticket) return;
  const body = el.tkReply.value.trim();
  if (!body) return;
  api('/api/v1/agent/tickets/' + detail.ticket.id + '/messages', {
    method: 'POST',
    body: JSON.stringify({ body, internal: el.tkInternal.checked })
  })
    .then(() => {
      el.tkReply.value = '';
      el.tkInternal.checked = false;
      toast(t('notice.saved'));
      return openTicket(detail.ticket.id);
    })
    .then(() => loadTickets())
    .catch((err) => toast(t('notice.failed', { msg: err.message })));
}

function deleteCurrentTicket() {
  const detail = state.ticketDetail;
  if (!detail || !detail.ticket) return;
  api('/api/v1/admin/tickets/' + detail.ticket.id, { method: 'DELETE' })
    .then(() => {
      toast(t('notice.saved'));
      state.ticketDetail = null;
      renderTicketDetail();
      return loadTickets();
    })
    .catch((err) => toast(t('notice.failed', { msg: err.message })));
}

// createTicketFromChat opens a ticket seeded with the active conversation's
// transcript and links it back to the visitor.
function createTicketFromChat() {
  if (!state.current) return;
  api('/api/v1/agent/conversations/' + state.current.id + '/ticket', { method: 'POST', body: JSON.stringify({}) })
    .then(() => toast(t('tk.createdFromChat')))
    .catch((err) => toast(t('notice.failed', { msg: err.message })));
}

/* ------------------------------------------------------------------- leads */

// The grade tabs at the top of the lead list, plus the leading "all" entry.
// An empty id means "no filter".
const LEAD_GRADES = ['', 'A', 'B', 'C', 'D'];

// Lifecycle values a lead may move through, mirroring the server constants.
const LEAD_STATUSES = ['new', 'contacted', 'qualified', 'won', 'lost'];

function leadStatusLabel(status) {
  return t('ld.status.' + status);
}

function leadGradeLabel(grade) {
  return t('ld.grade.' + grade);
}

// leadTitle is the human-readable name shown in the list and detail head; it
// falls back through company, email, phone and finally the id tail so a record
// with only some fields filled still reads as something.
function leadTitle(lead) {
  return lead.name || lead.company || lead.email || lead.phone || String(lead.id).slice(-6);
}

// renderLeadTabs paints the grade filter, tagging each tab with its count when
// the last list response carried them.
function renderLeadTabs() {
  if (!el.ldTabs) return;
  el.ldTabs.innerHTML = '';
  LEAD_GRADES.forEach((grade) => {
    const button = document.createElement('button');
    button.type = 'button';
    button.dataset.grade = grade;
    button.setAttribute('data-active', state.leadFilter.grade === grade ? '1' : '0');
    const count = grade ? (state.leadGrades[grade] || 0) : totalLeadCount();
    button.textContent = (grade ? leadGradeLabel(grade) : t('ld.filterAll')) + (count ? ' ' + count : '');
    el.ldTabs.appendChild(button);
  });
}

function totalLeadCount() {
  return Object.keys(state.leadGrades).reduce((sum, key) => sum + (state.leadGrades[key] || 0), 0);
}

// loadLeads fetches the list for the current filter and asks for the per-grade
// counters so the tabs stay in step.
function loadLeads() {
  const f = state.leadFilter;
  const params = new URLSearchParams();
  if (f.grade) params.set('grade', f.grade);
  if (f.mine) params.set('mine', 'true');
  if (f.q) params.set('q', f.q);
  params.set('counts', 'true');
  return api('/api/v1/agent/leads?' + params.toString())
    .then((data) => {
      state.leads = data.leads || [];
      if (data.grades) state.leadGrades = data.grades;
      renderLeadTabs();
      renderLeadList();
    })
    .catch((err) => toast(t('notice.failed', { msg: err.message })));
}

function renderLeadList() {
  if (!el.ldList) return;
  el.ldList.innerHTML = '';
  const leads = state.leads || [];
  if (!leads.length) {
    const empty = document.createElement('p');
    empty.className = 'pane-note ld-list-empty';
    empty.textContent = t('ld.empty');
    el.ldList.appendChild(empty);
    return;
  }
  leads.forEach((lead) => el.ldList.appendChild(leadRow(lead)));
}

function leadRow(lead) {
  const row = document.createElement('button');
  row.type = 'button';
  row.className = 'ld-row';
  row.dataset.id = lead.id;
  const open = state.leadDetail && state.leadDetail.lead && state.leadDetail.lead.id === lead.id;
  row.setAttribute('data-active', open ? '1' : '0');
  const owner = lead.ownerName ? esc(lead.ownerName) : esc(t('ld.unassigned'));
  row.innerHTML =
    '<div class="ld-row-top">' +
      '<span class="ld-row-name">' + esc(leadTitle(lead)) + '</span>' +
      '<span class="ld-grade" data-grade="' + esc(lead.grade) + '">' + esc(lead.grade) + '</span>' +
    '</div>' +
    '<div class="ld-row-meta">' +
      '<span class="ld-badge" data-status="' + esc(lead.status) + '">' + esc(leadStatusLabel(lead.status)) + '</span>' +
      '<span class="ld-row-owner">' + owner + '</span>' +
      '<span class="ld-row-time">' + esc(dateTimeText(lead.updatedAt)) + '</span>' +
    '</div>';
  row.addEventListener('click', () => openLead(lead.id));
  return row;
}

function openLead(id) {
  return api('/api/v1/agent/leads/' + id)
    .then((detail) => {
      state.leadDetail = detail;
      renderLeadList();
      renderLeadDetail();
    })
    .catch((err) => toast(t('notice.failed', { msg: err.message })));
}

function renderLeadDetail() {
  if (!el.ldBody) return;
  const detail = state.leadDetail;
  if (!detail || !detail.lead) {
    el.ldEmpty.hidden = false;
    el.ldBody.hidden = true;
    return;
  }
  el.ldEmpty.hidden = true;
  el.ldBody.hidden = false;
  const lead = detail.lead;

  // Only status, grade and owner are editable; the captured contact details are
  // read-only so an operator never rewrites what the visitor actually sent.
  el.ldTitle.textContent = leadTitle(lead);
  fillTicketSelect(el.ldStatus, LEAD_STATUSES.map((s) => ({ id: s, label: leadStatusLabel(s) })), lead.status);
  fillTicketSelect(el.ldGrade, ['A', 'B', 'C', 'D'].map((g) => ({ id: g, label: leadGradeLabel(g) })), lead.grade);
  fillTicketSelect(el.ldOwner,
    [{ id: '', label: t('ld.unassigned') }].concat(state.agents.map((a) => ({ id: a.id, label: a.displayName || a.username }))),
    lead.ownerId || '');
  el.ldDelete.hidden = !(state.agent && state.agent.role === 'admin');

  renderLeadFacts(lead);
  renderLeadExtra(lead);
  renderLeadTimeline(detail.events || []);
}

function renderLeadFacts(lead) {
  const facts = [
    [t('ld.score'), String(lead.score)],
    [t('ld.grade'), leadGradeLabel(lead.grade)]
  ];
  if (lead.channel) facts.push([t('ld.channel'), lead.channel]);
  if (lead.email) facts.push([t('ld.email'), lead.email]);
  if (lead.phone) facts.push([t('ld.phone'), lead.phone]);
  if (lead.company) facts.push([t('ld.company'), lead.company]);
  if (lead.visitorId) facts.push([t('ld.visitor'), String(lead.visitorId).slice(-8)]);
  if (lead.conversationId) facts.push([t('ld.conversation'), String(lead.conversationId).slice(-8)]);
  facts.push([t('ld.created'), dateTimeText(lead.createdAt)]);
  facts.push([t('ld.updated'), dateTimeText(lead.updatedAt)]);
  el.ldFacts.innerHTML = facts.map((row) =>
    '<div class="ld-fact"><dt>' + esc(row[0]) + '</dt><dd>' + esc(row[1]) + '</dd></div>').join('');
}

// renderLeadExtra lays out the free-text need, any custom answers and the
// attribution record underneath the fact grid.
function renderLeadExtra(lead) {
  if (!el.ldMessage) return;
  const blocks = [];
  if (lead.message) {
    blocks.push('<div class="ld-block"><h4>' + esc(t('ld.message')) + '</h4><p>' +
      esc(lead.message).replace(/\n/g, '<br />') + '</p></div>');
  }
  blocks.push(leadFactBlock(t('ld.fields'), lead.fields));
  blocks.push(leadFactBlock(t('ld.source'), lead.source));
  el.ldMessage.innerHTML = blocks.join('');
}

// leadFactBlock renders a key/value map as a labelled fact list, or nothing
// when the map is empty.
function leadFactBlock(label, values) {
  const keys = Object.keys(values || {});
  if (!keys.length) return '';
  const rows = keys.map((k) =>
    '<div class="ld-fact"><dt>' + esc(k) + '</dt><dd>' + esc(values[k]) + '</dd></div>').join('');
  return '<div class="ld-block"><h4>' + esc(label) + '</h4><dl class="ld-facts mini">' + rows + '</dl></div>';
}

// renderLeadTimeline shows the lead's own lifecycle events in order.
function renderLeadTimeline(events) {
  if (!el.ldTimeline) return;
  el.ldTimeline.innerHTML = '';
  el.ldTimelineCount.textContent = String(events.length);
  if (!events.length) {
    const empty = document.createElement('p');
    empty.className = 'pane-note';
    empty.textContent = t('ld.noActivity');
    el.ldTimeline.appendChild(empty);
    return;
  }
  events.forEach((ev) => el.ldTimeline.appendChild(leadEntry(ev)));
}

function leadEntry(ev) {
  const node = document.createElement('article');
  node.className = 'ld-entry';
  node.dataset.type = ev.type;
  const meta = [ev.detail, ev.actorName].filter(Boolean).map(esc).join(' · ');
  node.innerHTML =
    '<div class="ld-entry-head">' +
      '<span class="ld-entry-type">' + esc(t('ld.event.' + ev.type)) + '</span>' +
      '<span class="ld-entry-time">' + esc(dateTimeText(ev.createdAt)) + '</span>' +
    '</div>' +
    (meta ? '<div class="ld-entry-body">' + meta + '</div>' : '');
  return node;
}

function saveLead() {
  const detail = state.leadDetail;
  if (!detail || !detail.lead) return;
  const body = {
    status: el.ldStatus.value,
    grade: el.ldGrade.value,
    ownerId: el.ldOwner.value
  };
  api('/api/v1/agent/leads/' + detail.lead.id, { method: 'PATCH', body: JSON.stringify(body) })
    .then(() => { toast(t('notice.saved')); return loadLeads(); })
    .then(() => openLead(detail.lead.id))
    .catch((err) => toast(t('notice.failed', { msg: err.message })));
}

function deleteCurrentLead() {
  const detail = state.leadDetail;
  if (!detail || !detail.lead) return;
  api('/api/v1/admin/leads/' + detail.lead.id, { method: 'DELETE' })
    .then(() => {
      toast(t('notice.saved'));
      state.leadDetail = null;
      renderLeadDetail();
      return loadLeads();
    })
    .catch((err) => toast(t('notice.failed', { msg: err.message })));
}

/* ----------------------------------------------------- lead configuration */

const LEAD_FIELD_TYPES = ['text', 'email', 'phone', 'company', 'textarea', 'select'];
const LEAD_OPERATORS = ['not_empty', 'contains', 'equals'];

// leadFieldSources is the set of fields a qualification rule may target: the
// built-in columns the scoring engine understands, plus every key the operator
// defined in the capture form.
function leadFieldSources() {
  const keys = ['name', 'email', 'phone', 'company', 'message', 'channel'];
  const rows = el.leadFieldRows ? el.leadFieldRows.querySelectorAll('tr') : [];
  rows.forEach((row) => {
    const key = row.querySelector('.lc-key').value.trim();
    if (key && keys.indexOf(key) < 0) keys.push(key);
  });
  return keys;
}

function loadLeadConfig() {
  if (!el.leadCfgTitle) return;
  return api('/api/v1/agent/lead-config')
    .then((cfg) => { state.leadConfig = cfg; fillLeadConfig(cfg); })
    .catch((err) => toast(t('notice.failed', { msg: err.message })));
}

function fillLeadConfig(cfg) {
  if (!el.leadCfgTitle) return;
  const c = cfg || {};
  el.leadCfgEnabled.checked = !!c.enabled;
  el.leadCfgTitle.value = c.title || '';
  el.leadCfgIntro.value = c.intro || '';
  el.leadThresholdA.value = c.thresholdA == null ? 0 : c.thresholdA;
  el.leadThresholdB.value = c.thresholdB == null ? 0 : c.thresholdB;
  el.leadThresholdC.value = c.thresholdC == null ? 0 : c.thresholdC;
  el.leadAutoTicket.checked = !!c.autoTicket;
  fillTicketSelect(el.leadAutoGrade,
    [{ id: '', label: t('lead.autoTicketNone') }].concat(['A', 'B', 'C', 'D'].map((g) => ({ id: g, label: leadGradeLabel(g) }))),
    c.autoTicketGrade || '');
  renderLeadFieldRows(c.fields || []);
  renderLeadRuleRows(c.rules || []);
}

function renderLeadFieldRows(fields) {
  if (!el.leadFieldRows) return;
  el.leadFieldRows.innerHTML = '';
  fields.forEach((f) => el.leadFieldRows.appendChild(leadFieldRow(f)));
}

// leadFieldRow builds one editable capture-field row. The type options and the
// delete label are translated by the shared applyI18n pass.
function leadFieldRow(field) {
  const f = field || {};
  const tr = document.createElement('tr');
  const options = LEAD_FIELD_TYPES.map((tp) =>
    '<option value="' + tp + '">' + esc(t('lead.type.' + tp)) + '</option>').join('');
  tr.innerHTML =
    '<td><input class="lc-label" maxlength="40" data-i18n-attr="placeholder:lead.col.label" /></td>' +
    '<td><input class="lc-key" maxlength="40" data-i18n-attr="placeholder:lead.col.key" /></td>' +
    '<td><select class="lc-type">' + options + '</select></td>' +
    '<td class="col-chk"><input type="checkbox" class="lc-required" /></td>' +
    '<td class="col-chk"><input type="checkbox" class="lc-enabled" /></td>' +
    '<td><input class="lc-options" maxlength="200" data-i18n-attr="placeholder:lead.col.options" /></td>' +
    '<td class="col-act"><button class="btn ghost" type="button" data-lc-remove data-i18n="ld.delete">Delete</button></td>';
  tr.querySelector('.lc-label').value = f.label || '';
  tr.querySelector('.lc-key').value = f.key || '';
  tr.querySelector('.lc-type').value = f.type || 'text';
  tr.querySelector('.lc-required').checked = !!f.required;
  tr.querySelector('.lc-enabled').checked = f.enabled !== false;
  tr.querySelector('.lc-options').value = (f.options || []).join(', ');
  applyI18n(tr);
  return tr;
}

function renderLeadRuleRows(rules) {
  if (!el.leadRuleRows) return;
  el.leadRuleRows.innerHTML = '';
  rules.forEach((r) => el.leadRuleRows.appendChild(leadRuleRow(r)));
}

// leadRuleRow builds one qualification rule: label, target field, operator,
// match value and points.
function leadRuleRow(rule) {
  const r = rule || {};
  const tr = document.createElement('tr');
  tr.dataset.id = r.id || '';
  const fieldOptions = leadFieldSources().map((k) =>
    '<option value="' + esc(k) + '">' + esc(k) + '</option>').join('');
  const opOptions = LEAD_OPERATORS.map((op) =>
    '<option value="' + op + '">' + esc(t('lead.op.' + op)) + '</option>').join('');
  tr.innerHTML =
    '<td><input class="lc-rule-label" maxlength="60" data-i18n-attr="placeholder:lead.col.ruleLabel" /></td>' +
    '<td><select class="lc-rule-field">' + fieldOptions + '</select></td>' +
    '<td><select class="lc-rule-op">' + opOptions + '</select></td>' +
    '<td><input class="lc-rule-value" maxlength="120" data-i18n-attr="placeholder:lead.col.value" /></td>' +
    '<td><input class="lc-rule-points" type="number" min="0" max="1000" /></td>' +
    '<td class="col-act"><button class="btn ghost" type="button" data-lc-remove data-i18n="ld.delete">Delete</button></td>';
  tr.querySelector('.lc-rule-label').value = r.label || '';
  tr.querySelector('.lc-rule-field').value = r.field || 'email';
  tr.querySelector('.lc-rule-op').value = r.operator || 'not_empty';
  tr.querySelector('.lc-rule-value').value = r.value || '';
  tr.querySelector('.lc-rule-points').value = r.points == null ? 10 : r.points;
  applyI18n(tr);
  return tr;
}

// refreshRuleFieldOptions rebuilds every rule's field dropdown after the
// capture form changes, keeping the current selection when it still exists.
function refreshRuleFieldOptions() {
  if (!el.leadRuleRows) return;
  const sources = leadFieldSources();
  el.leadRuleRows.querySelectorAll('tr').forEach((row) => {
    const select = row.querySelector('.lc-rule-field');
    const current = select.value;
    select.innerHTML = sources.map((k) =>
      '<option value="' + esc(k) + '">' + esc(k) + '</option>').join('');
    if (sources.indexOf(current) >= 0) select.value = current;
  });
}

function collectLeadConfig() {
  const fields = Array.from(el.leadFieldRows.querySelectorAll('tr')).map((row) => ({
    key: row.querySelector('.lc-key').value.trim(),
    label: row.querySelector('.lc-label').value.trim(),
    type: row.querySelector('.lc-type').value,
    required: row.querySelector('.lc-required').checked,
    enabled: row.querySelector('.lc-enabled').checked,
    options: row.querySelector('.lc-options').value.split(',').map((s) => s.trim()).filter(Boolean)
  })).filter((f) => f.key);
  const rules = Array.from(el.leadRuleRows.querySelectorAll('tr')).map((row) => ({
    id: row.dataset.id || '',
    label: row.querySelector('.lc-rule-label').value.trim(),
    field: row.querySelector('.lc-rule-field').value,
    operator: row.querySelector('.lc-rule-op').value,
    value: row.querySelector('.lc-rule-value').value.trim(),
    points: parseInt(row.querySelector('.lc-rule-points').value, 10) || 0
  })).filter((r) => r.field);
  return {
    enabled: el.leadCfgEnabled.checked,
    title: el.leadCfgTitle.value.trim(),
    intro: el.leadCfgIntro.value.trim(),
    fields,
    rules,
    thresholdA: parseInt(el.leadThresholdA.value, 10) || 0,
    thresholdB: parseInt(el.leadThresholdB.value, 10) || 0,
    thresholdC: parseInt(el.leadThresholdC.value, 10) || 0,
    autoTicket: el.leadAutoTicket.checked,
    autoTicketGrade: el.leadAutoGrade.value
  };
}

function saveLeadConfig() {
  api('/api/v1/admin/lead-config', { method: 'PUT', body: JSON.stringify(collectLeadConfig()) })
    .then((cfg) => { state.leadConfig = cfg; fillLeadConfig(cfg); toast(t('notice.saved')); })
    .catch((err) => toast(t('notice.failed', { msg: err.message })));
}

/* ------------------------------------------------------ native channels */

// loadChannelConfig fetches a site's email/SMS configuration and its current
// health. The credentials never come back, so the password fields stay blank
// and their placeholder says a value is already on file.
function loadChannelConfig() {
  if (!el.chEmailStatus) return;
  loadChannelStatus();
  if (el.chSmsInbound) {
    el.chSmsInbound.textContent = t('ch.inboundUrl') + '：' + location.origin + '/api/v1/channels/sms/inbound?site=<siteKey>';
  }
  return api('/api/v1/agent/channel-config')
    .then((cfg) => { state.channelConfig = cfg; fillChannelConfig(cfg); })
    .catch((err) => toast(t('notice.failed', { msg: err.message })));
}

function fillChannelConfig(cfg) {
  if (!el.chEmailStatus) return;
  const c = cfg || {};
  const e = c.email || {};
  el.chEmailEnabled.checked = !!e.enabled;
  el.chEmailFromName.value = e.fromName || '';
  el.chEmailFromAddress.value = e.fromAddress || '';
  el.chEmailSmtpHost.value = e.smtpHost || '';
  el.chEmailSmtpPort.value = e.smtpPort || '';
  el.chEmailSmtpUser.value = e.smtpUser || '';
  el.chEmailSmtpPass.value = '';
  el.chEmailSmtpPass.placeholder = e.hasSmtpPassword ? t('ch.secretSaved') : '';
  el.chEmailSmtpMode.value = e.smtpMode || 'starttls';
  el.chEmailImapEnabled.checked = !!e.imapEnabled;
  el.chEmailImapHost.value = e.imapHost || '';
  el.chEmailImapPort.value = e.imapPort || '';
  el.chEmailImapUser.value = e.imapUser || '';
  el.chEmailImapPass.value = '';
  el.chEmailImapPass.placeholder = e.hasImapPassword ? t('ch.secretSaved') : '';

  const s = c.sms || {};
  el.chSmsEnabled.checked = !!s.enabled;
  el.chSmsProvider.value = s.provider || 'twilio';
  el.chSmsWebhookSecret.value = '';
  el.chSmsWebhookSecret.placeholder = s.hasWebhookSecret ? t('ch.secretSaved') : '';
  el.chSmsAccountSid.value = s.accountSid || '';
  el.chSmsAuthToken.value = '';
  el.chSmsAuthToken.placeholder = s.hasAuthToken ? t('ch.secretSaved') : '';
  el.chSmsFromNumber.value = s.fromNumber || '';
  el.chSmsAkId.value = s.accessKeyId || '';
  el.chSmsAkSecret.value = '';
  el.chSmsAkSecret.placeholder = s.hasAccessKeySecret ? t('ch.secretSaved') : '';
  el.chSmsSignName.value = s.signName || '';
  el.chSmsTemplate.value = s.templateCode || '';
  applySMSProviderFields();
}

// applySMSProviderFields shows only the credential fields of the selected
// provider, so the form never asks for a Twilio token when Aliyun is chosen.
function applySMSProviderFields() {
  if (!el.chSmsProvider) return;
  const provider = el.chSmsProvider.value;
  if (el.chSmsTwilio) el.chSmsTwilio.hidden = provider !== 'twilio';
  if (el.chSmsAliyun) el.chSmsAliyun.hidden = provider !== 'aliyun';
}

function collectChannelConfig() {
  const num = (node) => { const v = parseInt(node.value, 10); return isNaN(v) ? 0 : v; };
  return {
    email: {
      enabled: el.chEmailEnabled.checked,
      fromName: el.chEmailFromName.value.trim(),
      fromAddress: el.chEmailFromAddress.value.trim(),
      smtpHost: el.chEmailSmtpHost.value.trim(),
      smtpPort: num(el.chEmailSmtpPort),
      smtpUser: el.chEmailSmtpUser.value.trim(),
      smtpPassword: el.chEmailSmtpPass.value,
      smtpMode: el.chEmailSmtpMode.value,
      imapEnabled: el.chEmailImapEnabled.checked,
      imapHost: el.chEmailImapHost.value.trim(),
      imapPort: num(el.chEmailImapPort),
      imapUser: el.chEmailImapUser.value.trim(),
      imapPassword: el.chEmailImapPass.value
    },
    sms: {
      enabled: el.chSmsEnabled.checked,
      provider: el.chSmsProvider.value,
      accountSid: el.chSmsAccountSid.value.trim(),
      authToken: el.chSmsAuthToken.value,
      fromNumber: el.chSmsFromNumber.value.trim(),
      accessKeyId: el.chSmsAkId.value.trim(),
      accessKeySecret: el.chSmsAkSecret.value,
      signName: el.chSmsSignName.value.trim(),
      templateCode: el.chSmsTemplate.value.trim(),
      webhookSecret: el.chSmsWebhookSecret.value
    }
  };
}

function saveChannelConfig() {
  api('/api/v1/admin/channel-config', { method: 'PUT', body: JSON.stringify(collectChannelConfig()) })
    .then((cfg) => { state.channelConfig = cfg; fillChannelConfig(cfg); loadChannelStatus(); toast(t('notice.saved')); })
    .catch((err) => toast(t('notice.failed', { msg: err.message })));
}

function loadChannelStatus() {
  if (!el.chEmailStatus) return;
  api('/api/v1/agent/channel-status')
    .then(fillChannelStatus)
    .catch(() => {});
}

function fillChannelStatus(status) {
  const s = status || {};
  state.channelStatus = s;
  setChannelChip(el.chEmailStatus, s.emailState || 'off');
  setChannelChip(el.chSmsStatus, s.smsState || 'off');
  if (el.chEmailDetail) el.chEmailDetail.textContent = s.emailDetail || '';
  if (el.chSmsDetail) el.chSmsDetail.textContent = s.smsDetail || '';
}

// setChannelChip paints a channel's health badge; the label comes from the
// shared ch.state.* translations.
function setChannelChip(node, stateKey) {
  if (!node) return;
  node.dataset.state = stateKey;
  node.textContent = t('ch.state.' + stateKey);
}

function debounce(fn, wait) {
  let timer = null;
  return function () {
    clearTimeout(timer);
    timer = setTimeout(fn, wait);
  };
}

/* ------------------------------------------------------------------- auth */

function showLogin() {
  el.login.hidden = false;
  el.app.hidden = true;
  loadCaptcha();
  el.loginUser.focus();
}

// renderCaptcha draws a server-supplied SVG challenge through an <img> data
// URL. Unlike innerHTML this cannot run markup even if the payload were ever
// influenced, because SVG loaded via <img> is inert.
function renderCaptcha(node, svg) {
  node.textContent = '';
  if (!svg) return;
  const img = document.createElement('img');
  img.alt = 'captcha';
  img.src = 'data:image/svg+xml;charset=utf-8,' + encodeURIComponent(svg);
  node.appendChild(img);
}

// loadCaptcha refreshes the challenge shown next to the login form. The server
// picks the method from the account typed in: an account that has bound an
// authenticator app gets a rolling-code prompt, everyone else the arithmetic
// challenge (unless the captcha is switched off entirely). The same response
// tells us whether the host is a company sub-domain that also wants the company
// name typed in.
function loadCaptcha() {
  el.captchaInput.value = '';
  const username = el.loginUser.value.trim();
  fetch('/api/v1/auth/captcha' + (username ? '?username=' + encodeURIComponent(username) : ''))
    .then((res) => res.json())
    .then((body) => {
      state.captchaMethod = body.method || (body.enabled ? 'arithmetic' : 'none');
      state.captchaEnabled = !!body.enabled;
      state.captchaId = body.id || '';
      el.captchaField.hidden = !state.captchaEnabled;
      el.captchaInput.required = state.captchaEnabled;
      applyCaptchaMethod();
      renderCaptcha(el.captchaImage, state.captchaMethod === 'arithmetic' ? body.image || '' : '');
      state.companyRequired = !!body.companyRequired;
      el.companyField.hidden = !state.companyRequired;
      el.loginCompany.required = state.companyRequired;
      // Pre-fill the name the host already knows so the operator only types it
      // when correcting it; leave any value they have already entered alone.
      if (state.companyRequired && !el.loginCompany.value) {
        el.loginCompany.value = body.companyName || '';
      }
    })
    .catch(() => {
      state.captchaEnabled = false;
      state.captchaMethod = 'none';
      state.captchaId = '';
      el.captchaField.hidden = true;
      state.companyRequired = false;
      el.companyField.hidden = true;
    });
}

// applyCaptchaMethod relabels the shared login challenge field for whichever
// method is in force: the arithmetic captcha shows a refreshable image, the
// authenticator prompt is a bare six-digit code with no image to redraw.
function applyCaptchaMethod() {
  const totp = state.captchaMethod === 'totp';
  if (el.captchaLabel) el.captchaLabel.textContent = t(totp ? 'login.totp' : 'login.captcha');
  el.captchaInput.placeholder = t(totp ? 'login.totpPlaceholder' : 'login.captchaPlaceholder');
  el.captchaInput.autocomplete = totp ? 'one-time-code' : 'off';
  el.captchaInput.maxLength = totp ? 6 : 8;
  el.captchaImage.hidden = totp;
}

function login(username, password) {
  el.loginError.hidden = true;
  const isTOTP = state.captchaMethod === 'totp';
  fetch('/api/v1/auth/login', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({
      username,
      password,
      company: el.loginCompany.value.trim(),
      captchaId: isTOTP ? '' : state.captchaId,
      captchaAnswer: isTOTP ? '' : el.captchaInput.value.trim(),
      totpCode: isTOTP ? el.captchaInput.value.trim() : ''
    })
  })
    .then(async (res) => {
      const body = await res.json().catch(() => ({}));
      if (!res.ok) throw new Error(body.message || 'login failed');
      return body;
    })
    .then((body) => {
      state.token = body.token;
      state.agent = body.agent;
      state.companyName = body.companyName || '';
      localStorage.setItem(STORE_KEYS.token, body.token);
      el.loginPass.value = '';
      el.captchaInput.value = '';
      showApp();
    })
    .catch((err) => {
      el.loginError.textContent = err.message;
      el.loginError.hidden = false;
      if (state.captchaEnabled) loadCaptcha();
    });
}

function showApp() {
  el.login.hidden = true;
  el.app.hidden = false;
  el.meName.textContent = state.agent.displayName + ' · ' + state.agent.username;
  el.railAvatar.textContent = initials(state.agent.displayName);
  renderCompanyTag();
  el.statusSelect.value = state.agent.status === 'busy' ? 'busy' : 'online';
  setPresence(el.statusSelect.value);
  renderViewTitle();
  renderTopnav();
  loadFeatureFlags().then(() => {
    // The dedicated-database probe runs only once the flags have landed, so a
    // single-tenant install never fires it against a route that is not there.
    if (state.agent.role === 'admin' && dbSelfServiceEnabled()) loadDBStatus();
    restoreView();
  });
  if (window.innerWidth <= 900) showListPane();
  requestNotificationPermission();
  connect();
  refreshAll();
  if (state.agent.role === 'admin') loadSiteConfig();
  if (state.agent.role === 'admin') loadLeadConfig();
  if (state.agent.role === 'admin') loadChannelConfig();
  if (el.seatsCard) el.seatsCard.hidden = state.agent.role !== 'admin';
  if (el.cannedCard) el.cannedCard.hidden = state.agent.role !== 'admin';
  // The lead pipeline lives on the admin API for edits, so drop the whole
  // section for a regular agent rather than leaving a read-only husk.
  if (el.settings) {
    el.settings.querySelectorAll('.cfg-section[data-section="leads"] .config-card').forEach((card) => {
      card.hidden = state.agent.role !== 'admin';
    });
    // Channel credentials are administrator-only as well.
    el.settings.querySelectorAll('.cfg-section[data-section="channels"] .config-card').forEach((card) => {
      card.hidden = state.agent.role !== 'admin';
    });
    // The ticket switch writes the site config through the admin API too.
    el.settings.querySelectorAll('.cfg-section[data-section="tickets"] .config-card').forEach((card) => {
      card.hidden = state.agent.role !== 'admin';
    });
    // The emergency desk control is administrator-only as well.
    el.settings.querySelectorAll('.cfg-section[data-section="emergency"] .config-card').forEach((card) => {
      card.hidden = state.agent.role !== 'admin';
    });
  }
  renderCfgNav();
  clearInterval(state.pollTimer);
  state.pollTimer = setInterval(refreshAll, 15000);
}

// renderCompanyTag names the company this console serves. The name comes from
// the authenticated session, so it is only ever shown behind the login gate.
function renderCompanyTag() {
  if (!el.companyTag) return;
  const name = state.companyName || '';
  el.companyTag.textContent = name;
  el.companyTag.hidden = !name;
}

// The presence dot next to the agent name mirrors the availability select.
function setPresence(status) {
  if (el.mePresence) el.mePresence.setAttribute('data-status', status === 'busy' ? 'busy' : 'online');
}

/* Mobile shows one column at a time; these helpers slide between the inbox
   list and the open thread. On wider viewports both are always visible. */
function showListPane() {
  el.listPane.setAttribute('data-show', '1');
  el.chatPane.setAttribute('data-show', '0');
}

function showChatPane() {
  el.listPane.setAttribute('data-show', '0');
  el.chatPane.setAttribute('data-show', '1');
}

/* -------------------------------------------------------------- realtime */

function connect() {
  const proto = location.protocol === 'https:' ? 'wss:' : 'ws:';
  // The token rides in the WebSocket subprotocol list instead of the URL query
  // so it never appears in access logs or browser history.
  const ws = new WebSocket(proto + '//' + location.host + '/ws?role=agent', ['textai', state.token]);
  state.ws = ws;

  ws.onopen = () => { state.reconnect = 0; };
  ws.onmessage = (event) => {
    let frame;
    try { frame = JSON.parse(event.data); } catch (err) { return; }
    handleFrame(frame);
  };
  ws.onclose = () => {
    state.reconnect += 1;
    const delay = Math.min(30000, 1000 * Math.pow(1.7, state.reconnect));
    setTimeout(() => { if (state.token) connect(); }, delay);
  };
}

function send(type, data) {
  if (!state.ws || state.ws.readyState !== 1) return false;
  state.ws.send(JSON.stringify({ type: type, data: data || {} }));
  return true;
}

function handleFrame(frame) {
  switch (frame.type) {
    case 'conversation.updated':
      scheduleRefresh();
      break;
    case 'conversation.assigned':
      scheduleRefresh();
      break;
    case 'conversation.closed':
    case 'conversation.queued':
      scheduleRefresh();
      break;
    case 'message.new':
      onIncoming(frame.data);
      break;
    case 'message.ack':
      confirmMessage(frame.data);
      break;
    case 'message.recalled':
      removeMessage(frame.data);
      break;
    case 'message.read':
      applyReadReceipt();
      break;
    case 'typing.state':
      if (frame.data.from === 'visitor' && frame.data.isTyping) {
        el.typing.textContent = '···';
        clearTimeout(state.typingTimer);
        state.typingTimer = setTimeout(() => { el.typing.textContent = ''; }, 4000);
      }
      break;
    case 'queue.stats':
    case 'agent.status':
      refreshAll();
      break;
    case 'system.db_status':
      onDBStatus(frame.data || {});
      break;
    case 'system.session_revoked':
      // A newer login of this account took over; this console is no longer the
      // active session.
      endSession(t('login.superseded'));
      break;
    default:
      break;
  }
}

function scheduleRefresh() {
  clearTimeout(refreshTimer);
  refreshTimer = setTimeout(refreshAll, 300);
}

/* ------------------------------------------------------ dedicated database */

// loadDBStatus reads the masked configuration and the live reachability of the
// company's dedicated database and paints both the status card and the banner.
function loadDBStatus() {
  return api('/api/v1/admin/database')
    .then((view) => {
      state.db = view;
      renderDBStatus();
    })
    .catch((err) => toast(t('notice.failed', { msg: err.message })));
}

// renderDBStatus fills the settings card from the last known status and toggles
// the persistent banner so a database outage is visible on every view.
function renderDBStatus() {
  const view = state.db;
  if (!view) return;
  const stateName = view.state || (view.configured ? 'online' : 'sqlite');
  if (el.dbStateBadge) {
    el.dbStateBadge.setAttribute('data-state', stateName);
    el.dbStateBadge.textContent = t('db.state.' + stateName);
  }
  if (el.dbStatusNote) {
    el.dbStatusNote.textContent = view.message || t('db.state.' + stateName);
  }

  // Self-service is off unless the platform lists allowed hosts and turns the
  // company's switch on; the whole page is then read-only and tells the company
  // to ask the platform operator for access.
  const enabled = view.enabled !== false;
  if (el.dbDisabledNote) el.dbDisabledNote.hidden = enabled;
  [el.dbDriver, el.dbHost, el.dbPort, el.dbName, el.dbUser, el.dbPassword, el.dbSSLMode, el.dbMigrate, el.dbTest, el.dbSave, el.dbRetest].forEach((node) => {
    if (node) node.disabled = !enabled;
  });
  if (el.dbClear) el.dbClear.hidden = !(enabled && view.configured);
  if (el.database) el.database.setAttribute('data-locked', enabled ? '0' : '1');

  if (el.dbDriver) el.dbDriver.value = view.driver || 'postgres';
  if (el.dbHost) el.dbHost.value = view.host || '';
  if (el.dbPort) el.dbPort.value = view.port || '';
  if (el.dbName) el.dbName.value = view.database || '';
  if (el.dbUser) el.dbUser.value = view.user || '';
  if (el.dbSSLMode) el.dbSSLMode.value = view.sslmode || '';
  if (el.dbPassword) el.dbPassword.value = '';
  if (el.dbPassword) el.dbPassword.placeholder = view.configured ? '••••••' : '';

  renderDBBanner(stateName, view.message || '');
}

// renderDBBanner shows the outage banner only while the state is down.
function renderDBBanner(stateName, message) {
  if (!el.dbBanner) return;
  if (stateName === 'down') {
    el.dbBannerText.textContent = message || t('db.banner');
    el.dbBanner.hidden = false;
  } else {
    el.dbBanner.hidden = true;
  }
}

// onDBStatus handles a live system.db_status event: it repaints the banner,
// and refreshes the settings card when it is on screen.
function onDBStatus(data) {
  const stateName = data.state || '';
  renderDBBanner(stateName, data.message || '');
  if (stateName === 'down') {
    toast(data.message || t('db.banner'));
  }
  if (state.view === 'database') loadDBStatus();
}

function dbFormBody() {
  return {
    driver: el.dbDriver ? el.dbDriver.value : 'postgres',
    host: el.dbHost ? el.dbHost.value.trim() : '',
    port: el.dbPort ? Number(el.dbPort.value) || 0 : 0,
    database: el.dbName ? el.dbName.value.trim() : '',
    user: el.dbUser ? el.dbUser.value.trim() : '',
    password: el.dbPassword ? el.dbPassword.value : '',
    sslmode: el.dbSSLMode ? el.dbSSLMode.value.trim() : '',
    migrate: el.dbMigrate ? el.dbMigrate.value : 'none'
  };
}

function showDBError(message) {
  if (!el.dbError) return;
  if (message) {
    el.dbError.textContent = message;
    el.dbError.hidden = false;
  } else {
    el.dbError.hidden = true;
  }
}

function submitDBTest() {
  showDBError('');
  el.dbTest.disabled = true;
  api('/api/v1/admin/database/test', { method: 'POST', body: JSON.stringify(dbFormBody()) })
    .then((res) => toast(res.message || t('db.testOk')))
    .catch((err) => showDBError(err.message))
    .finally(() => { el.dbTest.disabled = false; });
}

function submitDBSave() {
  showDBError('');
  if (el.dbMigrate && el.dbMigrate.value === 'copy') {
    openDialog({
      kicker: t('db.title'),
      title: t('db.copyWarnTitle'),
      html: '<p class="hint">' + t('db.copyWarn') + '</p>',
      actions: [
        { label: t('dlg.cancel'), cancel: true },
        { label: t('db.save'), primary: true, pick: () => true }
      ]
    }).then((ok) => { if (ok) doDBSave(); });
    return;
  }
  doDBSave();
}

function doDBSave() {
  el.dbSave.disabled = true;
  api('/api/v1/admin/database', { method: 'PUT', body: JSON.stringify(dbFormBody()) })
    .then(() => { toast(t('db.saved')); return loadDBStatus(); })
    .catch((err) => showDBError(err.message))
    .finally(() => { el.dbSave.disabled = false; });
}

function clearDB() {
  openDialog({
    kicker: t('db.title'),
    title: t('db.clearTitle'),
    html: '<p class="hint">' + t('db.clearWarn') + '</p>',
    actions: [
      { label: t('dlg.cancel'), cancel: true },
      { label: t('db.clear'), primary: true, danger: true, pick: () => true }
    ]
  }).then((ok) => {
    if (!ok) return;
    api('/api/v1/admin/database', { method: 'DELETE' })
      .then(() => { toast(t('db.cleared')); return loadDBStatus(); })
      .catch((err) => showDBError(err.message));
  });
}

/* -------------------------------------------------------------- data load */

function refreshAll() {
  const jobs = [loadConversations(), loadAgents(), loadStats(), loadQueue(), loadFeatureFlags()];
  if (state.view === 'dashboard') jobs.push(loadDashReport());
  return Promise.all(jobs)
    .then(() => { if (state.view === 'dashboard') renderDashboard(); })
    .catch(() => {});
}

// The dashboard's window aggregates, chart and per-agent table come from the
// report endpoint over the default 30-day window. It keeps its own state slot
// so the Reports view can hold a different range at the same time.
function loadDashReport() {
  return api('/api/v1/agent/reports')
    .then((report) => { state.dashReport = report; })
    .catch(() => {});
}

function loadConversations() {
  const params = new URLSearchParams({ limit: '80' });
  // "Mine" is the open queue narrowed to the signed-in agent.
  if (state.tab === 'mine') {
    params.set('status', 'open');
    params.set('mine', 'true');
  } else {
    params.set('status', state.tab);
  }
  if (state.search) params.set('q', state.search);
  return api('/api/v1/agent/conversations?' + params.toString())
    .then((body) => {
      state.conversations = body.conversations || [];
      if (state.current) {
        const fresh = state.conversations.find((c) => c.id === state.current.id);
        if (fresh) state.current = fresh;
      }
      renderList();
      renderChatHead();
    });
}

function loadAgents() {
  return api('/api/v1/agent/agents').then((body) => {
    state.agents = body.agents || [];
    renderAgents();
    renderSeats();
    renderTransferOptions();
  });
}

function loadStats() {
  return api('/api/v1/agent/stats').then((stats) => {
    state.stats = stats;
    renderStats();
  });
}

function loadQueue() {
  return api('/api/v1/agent/conversations?status=queued&limit=50').then((body) => {
    state.queue = body.conversations || [];
    renderQueue();
  });
}

/* ---------------------------------------------------------------- render */

function renderStats() {
  const items = [
    ['stats.open', state.stats.open],
    ['stats.queued', state.stats.queued],
    ['stats.online', state.stats.onlineAgents],
    ['stats.busy', state.stats.busyAgents],
    ['stats.visitors', state.stats.visitors]
  ];
  el.stats.innerHTML = '';
  items.forEach(([key, value]) => {
    const box = document.createElement('div');
    box.className = 'stat';
    const strong = document.createElement('b');
    strong.textContent = String(value == null ? 0 : value);
    const label = document.createElement('span');
    label.textContent = t(key);
    box.append(strong, label);
    el.stats.appendChild(box);
  });
}

function renderList() {
  el.list.innerHTML = '';
  if (!state.conversations.length) {
    const empty = document.createElement('div');
    empty.className = 'empty';
    empty.textContent = t('chat.noConversations');
    el.list.appendChild(empty);
    return;
  }
  state.conversations.forEach((conv) => {
    const item = document.createElement('div');
    item.className = 'conv';
    item.dataset.convId = conv.id;
    item.setAttribute('data-active', state.current && state.current.id === conv.id ? '1' : '0');

    const avatar = document.createElement('div');
    avatar.className = 'avatar';
    avatar.textContent = initials(visitorBaseName(conv));
    const dot = document.createElement('span');
    dot.className = 'presence-dot';
    dot.setAttribute('data-online', conv.visitorOnline ? '1' : '0');
    dot.title = conv.visitorOnline ? t('chat.visitorOnline') : t('chat.visitorOffline');
    avatar.appendChild(dot);

    const grow = document.createElement('div');
    grow.className = 'grow';

    const row1 = document.createElement('div');
    row1.className = 'row1';
    const name = document.createElement('span');
    name.className = 'name';
    name.textContent = visitorLabel(conv);
    const time = document.createElement('span');
    time.className = 'time';
    time.textContent = timeText(conv.lastMessageAt || conv.createdAt);
    row1.append(name, time);

    const preview = document.createElement('div');
    preview.className = 'preview';
    // An image-only last message carries a URL, which reads as noise in the
    // list, so it is swapped for a "[Image]" placeholder.
    const previewText = conv.lastMessageType === 'image'
      ? t('chat.image')
      : (conv.lastMessage || (conv.agentName ? t('chat.assigned', { name: conv.agentName }) : t('chat.unassigned')));
    preview.textContent = previewText;

    grow.append(row1, preview);
    item.append(avatar, grow);

    if (conv.unreadAgent > 0) {
      const badge = document.createElement('span');
      badge.className = 'unread';
      badge.textContent = conv.unreadAgent > 99 ? '99+' : String(conv.unreadAgent);
      item.appendChild(badge);
    }

    // Administrators dispatch from the list itself: pick any sub-account, even
    // one who is offline or busy, and the conversation is routed to them.
    if (state.agent && state.agent.role === 'admin' && conv.status !== 'closed') {
      const assign = document.createElement('select');
      assign.className = 'assign-select';
      assign.title = t('actions.assign');
      const placeholder = document.createElement('option');
      placeholder.value = '';
      placeholder.textContent = t('actions.assign');
      assign.appendChild(placeholder);
      state.agents
        .filter((agent) => agent.id !== conv.agentId)
        .forEach((agent) => {
          const option = document.createElement('option');
          option.value = agent.id;
          option.textContent = agent.displayName + ' · ' + t('status.' + (agent.status || 'offline'));
          assign.appendChild(option);
        });
      assign.addEventListener('click', (event) => event.stopPropagation());
      assign.addEventListener('change', (event) => {
        event.stopPropagation();
        const target = assign.value;
        if (!target) return;
        const picked = state.agents.find((agent) => agent.id === target);
        api('/api/v1/agent/conversations/' + conv.id + '/assign', {
          method: 'POST',
          body: JSON.stringify({ agentId: target })
        })
          .then(() => {
            toast(t('notice.assigned', { name: picked ? picked.displayName : '' }));
            refreshAll();
          })
          .catch((err) => {
            toast(t('notice.failed', { msg: err.message }));
            assign.value = '';
          });
      });
      item.appendChild(assign);
    }

    item.addEventListener('click', () => selectConversation(conv.id));
    el.list.appendChild(item);
  });
}

function agentItem(agent) {
  const item = document.createElement('div');
  item.className = 'agent-item';
  const avatar = document.createElement('div');
  avatar.className = 'avatar';
  avatar.textContent = initials(agent.displayName);

  const meta = document.createElement('div');
  meta.className = 'meta';
  const nm = document.createElement('div');
  nm.className = 'nm';
  nm.textContent = agent.displayName;
  const sub = document.createElement('div');
  sub.className = 'sub';
  sub.textContent = t('status.' + (agent.status || 'offline'));
  meta.append(nm, sub);

  const pill = document.createElement('span');
  pill.className = 'badge-pill status-' + (agent.status || 'offline');
  const dot = document.createElement('span');
  dot.className = 'dot';
  pill.append(dot, document.createTextNode(''));
  item.append(avatar, meta, pill);
  return item;
}

function queueItem(conv, index) {
  const item = document.createElement('div');
  item.className = 'queue-item';
  const position = document.createElement('span');
  position.className = 'badge-pill status-queued';
  position.textContent = '#' + (index + 1);
  const name = document.createElement('span');
  name.className = 'qname';
  name.textContent = visitorLabel(conv);
  item.append(position, name);
  item.addEventListener('click', () => selectConversation(conv.id));
  return item;
}

function emptyNote(text) {
  const empty = document.createElement('div');
  empty.className = 'empty';
  empty.textContent = text;
  return empty;
}

function renderAgents() {
  el.agentList.innerHTML = '';
  if (el.agentCount) el.agentCount.textContent = String(state.agents.length);
  state.agents.forEach((agent) => el.agentList.appendChild(agentItem(agent)));
}

// Mirror of the roster for the settings page: the same agents, shown as seats
// an administrator can edit, reset the password of, or remove.
function renderSeats() {
  if (!el.seatRows) return;
  el.seatRows.innerHTML = '';
  state.agents.forEach((agent) => {
    const row = document.createElement('tr');
    row.dataset.agentId = agent.id;
    const cells = [
      ['name', agent.displayName || agent.username],
      ['username', agent.username],
      ['role', agent.role || 'agent'],
      ['status', (agent.connected ? t('seats.online') : t('status.' + (agent.status || 'offline')))],
      ['max', String(agent.maxConcurrent || 0)]
    ];
    cells.forEach(([field, value]) => {
      const cell = document.createElement('td');
      cell.dataset.field = field;
      cell.textContent = value;
      if (field === 'status') cell.dataset.state = agent.connected ? 'online' : 'offline';
      row.appendChild(cell);
    });
    const act = document.createElement('td');
    act.className = 'col-act';
    act.innerHTML = [
      '<div class="seat-actions">',
      agent.totpEnabled ? '<span class="totp-tag" title="' + esc(t('sec.boundHint')) + '">' + t('sec.bound') + '</span>' : '',
      agent.totpEnabled ? '<button class="seat-btn" type="button" data-seat-totp>' + t('sec.reset') + '</button>' : '',
      '<button class="seat-btn" type="button" data-seat-edit>' + t('seats.edit') + '</button>',
      '<button class="seat-btn" type="button" data-seat-pw>' + t('seats.changepw') + '</button>',
      '<button class="seat-btn danger" type="button" data-seat-del>' + t('seats.delete') + '</button>',
      '</div>'
    ].join('');
    row.appendChild(act);
    el.seatRows.appendChild(row);
  });
}

function onSeatAction(event) {
  const button = event.target.closest('button');
  if (!button) return;
  const row = button.closest('tr');
  if (!row) return;
  const agent = state.agents.find((item) => item.id === row.dataset.agentId);
  if (!agent) return;
  if (button.hasAttribute('data-seat-edit')) editSeat(row, agent);
  else if (button.hasAttribute('data-seat-pw')) resetSeatPassword(agent);
  else if (button.hasAttribute('data-seat-totp')) resetSeatTOTP(agent);
  else if (button.hasAttribute('data-seat-del')) deleteSeat(agent);
  else if (button.hasAttribute('data-seat-save')) saveSeat(row, agent);
  else if (button.hasAttribute('data-seat-cancel')) renderSeats();
}

function editSeat(row, agent) {
  if (row.dataset.editing === '1') return;
  row.dataset.editing = '1';
  const nameCell = row.querySelector('[data-field="name"]');
  const roleCell = row.querySelector('[data-field="role"]');
  const maxCell = row.querySelector('[data-field="max"]');

  nameCell.innerHTML = '<input class="seat-inline" data-in="name" maxlength="60" />';
  nameCell.querySelector('input').value = agent.displayName || '';

  roleCell.innerHTML = '<select class="seat-inline" data-in="role"><option value="agent">agent</option><option value="admin">admin</option></select>';
  roleCell.querySelector('select').value = agent.role === 'admin' ? 'admin' : 'agent';

  maxCell.innerHTML = '<input class="seat-inline" type="number" min="1" max="100" data-in="max" />';
  maxCell.querySelector('input').value = String(agent.maxConcurrent || 1);

  row.querySelector('.seat-actions').innerHTML = [
    '<button class="seat-btn primary" type="button" data-seat-save>' + t('seats.save') + '</button>',
    '<button class="seat-btn" type="button" data-seat-cancel>' + t('seats.cancel') + '</button>'
  ].join('');
}

function saveSeat(row, agent) {
  const displayName = (row.querySelector('[data-in="name"]').value || '').trim();
  const role = row.querySelector('[data-in="role"]').value === 'admin' ? 'admin' : 'agent';
  const maxConcurrent = parseInt(row.querySelector('[data-in="max"]').value, 10) || 1;
  api('/api/v1/admin/agents/' + agent.id, {
    method: 'PATCH',
    body: JSON.stringify({ displayName, role, maxConcurrent })
  }).then(() => {
    toast(t('seats.updated'));
    return loadAgents();
  }).catch((err) => toast(err.message));
}

/* The ledger dialog: one shell every console action opens into, so the console
   never drops back to a native prompt. openDialog resolves with the picked
   value, or null when the action is dismissed. */
let dlgDone = null;

function lgRow(label, value) {
  return '<div class="r"><span class="lab">' + label + '</span><span class="val">' + value + '</span></div>';
}

function closeDialog(value) {
  const resolve = dlgDone;
  dlgDone = null;
  el.dlg.hidden = true;
  el.dlgB.innerHTML = '';
  el.dlgF.innerHTML = '';
  if (resolve) resolve(value === undefined ? null : value);
}

function openDialog(opt) {
  return new Promise((resolve) => {
    dlgDone = resolve;
    el.dlgK.textContent = opt.kicker || '';
    el.dlgT.textContent = opt.title;
    el.dlgB.innerHTML = opt.html || '';
    el.dlgF.innerHTML = '<span class="ferr"></span>' +
      opt.actions.map((a, i) => '<button type="button" data-i="' + i + '" class="' +
        (a.primary ? 'go' : 'ghost') + (a.danger ? ' danger' : '') + '">' + esc(a.label) + '</button>').join('');
    el.dlg.hidden = false;
    if (opt.onMount) opt.onMount(el.dlgB);
    const first = el.dlgB.querySelector('input, select, textarea');
    if (first) first.focus();
    el.dlgF.querySelectorAll('button[data-i]').forEach((button) => {
      button.addEventListener('click', () => {
        const action = opt.actions[Number(button.dataset.i)];
        if (action.cancel) { closeDialog(null); return; }
        if (action.validate) {
          const message = action.validate(el.dlgB);
          if (message) { el.dlgF.querySelector('.ferr').textContent = message; return; }
        }
        closeDialog(action.pick ? action.pick(el.dlgB) : true);
      });
    });
  });
}

function seatKicker(agent) {
  return 'SEAT · ' + String(agent.username || '').toUpperCase();
}

async function resetSeatPassword(agent) {
  const password = await openDialog({
    kicker: seatKicker(agent),
    title: t('seats.changepw'),
    html: '<div class="lg">' +
        lgRow(t('seats.name'), esc(agent.displayName || agent.username)) +
        lgRow(t('seats.username'), esc(agent.username)) +
        lgRow(t('seats.role'), esc(agent.role || 'agent')) +
      '</div>' +
      '<label class="fld"><span>' + t('seats.newPassword') + '</span>' +
        '<input id="dlg-pw" type="password" minlength="8" maxlength="100" autocomplete="new-password" /></label>',
    actions: [
      { label: t('dlg.cancel'), cancel: true },
      { label: t('seats.changepw'), primary: true,
        validate: (root) => (root.querySelector('#dlg-pw').value.length < 8 ? t('seats.errPassword') : ''),
        pick: (root) => root.querySelector('#dlg-pw').value }
    ]
  });
  if (password == null) return;
  try {
    await api('/api/v1/admin/agents/' + agent.id + '/password', {
      method: 'POST', body: JSON.stringify({ password })
    });
    toast(t('seats.pwUpdated'));
  } catch (err) { toast(err.message); }
}

// resetSeatTOTP is the administrator's recovery path: clearing an operator's
// authenticator returns them to the arithmetic captcha so a lost device cannot
// lock the account out.
async function resetSeatTOTP(agent) {
  const ok = await openDialog({
    kicker: seatKicker(agent),
    title: t('sec.resetTitle'),
    html: '<p class="hint">' + t('sec.resetHint') + '</p>' +
      '<div class="lg">' +
        lgRow(t('seats.username'), esc(agent.username)) +
        lgRow(t('seats.name'), esc(agent.displayName || agent.username)) +
      '</div>',
    actions: [
      { label: t('dlg.cancel'), cancel: true },
      { label: t('sec.reset'), primary: true, danger: true, pick: () => true }
    ]
  });
  if (!ok) return;
  try {
    await api('/api/v1/admin/agents/' + agent.id + '/totp/reset', { method: 'POST' });
    toast(t('sec.resetDone'));
    await loadAgents();
  } catch (err) { toast(err.message); }
}

// openAccountSecurity is the avatar menu: an operator binds or unbinds an
// authenticator app for their own account. Once bound, the login form asks for
// a rolling code instead of the arithmetic captcha.
async function openAccountSecurity() {
  if (!state.agent) return;
  if (state.agent.totpEnabled) await disableAccountTOTP();
  else await enableAccountTOTP();
}

async function enableAccountTOTP() {
  let data;
  try {
    data = await api('/api/v1/agent/totp/begin', { method: 'POST' });
  } catch (err) { toast(err.message); return; }
  const code = await openDialog({
    kicker: t('sec.kicker'),
    title: t('sec.title'),
    html: '<p class="hint">' + t('sec.scanHint') + '</p>' +
      '<div class="totp-qr"><img alt="QR" src="' + data.qr + '" /></div>' +
      '<div class="lg"><div class="r"><span class="lab">' + t('sec.secret') + '</span>' +
        '<span class="val mono">' + esc(data.secret) + '</span></div></div>' +
      '<label class="fld"><span>' + t('sec.code') + '</span>' +
        '<input id="dlg-totp" inputmode="numeric" maxlength="6" autocomplete="one-time-code" /></label>',
    actions: [
      { label: t('dlg.cancel'), cancel: true },
      { label: t('sec.enable'), primary: true,
        validate: (root) => (digits(root.querySelector('#dlg-totp').value).length !== 6 ? t('sec.errCode') : ''),
        pick: (root) => digits(root.querySelector('#dlg-totp').value) }
    ]
  });
  if (code == null) return;
  try {
    await api('/api/v1/agent/totp/enable', {
      method: 'POST', body: JSON.stringify({ secret: data.secret, code })
    });
    state.agent.totpEnabled = true;
    toast(t('sec.enabled'));
  } catch (err) { toast(err.message); }
}

async function disableAccountTOTP() {
  const password = await openDialog({
    kicker: t('sec.kicker'),
    title: t('sec.disableTitle'),
    html: '<p class="hint">' + t('sec.disableHint') + '</p>' +
      '<label class="fld"><span>' + t('seats.password') + '</span>' +
        '<input id="dlg-totp-pw" type="password" autocomplete="current-password" /></label>',
    actions: [
      { label: t('dlg.cancel'), cancel: true },
      { label: t('sec.disable'), primary: true, danger: true,
        validate: (root) => (root.querySelector('#dlg-totp-pw').value ? '' : t('seats.errPassword')),
        pick: (root) => root.querySelector('#dlg-totp-pw').value }
    ]
  });
  if (password == null) return;
  try {
    await api('/api/v1/agent/totp/disable', { method: 'POST', body: JSON.stringify({ password }) });
    state.agent.totpEnabled = false;
    toast(t('sec.disabled'));
  } catch (err) { toast(err.message); }
}

// digits keeps just the numerals of a typed code, so spaces or dashes an
// authenticator app may include do not fail validation.
function digits(value) {
  return String(value || '').replace(/\D/g, '');
}

async function deleteSeat(agent) {
  const ok = await openDialog({
    kicker: seatKicker(agent),
    title: t('seats.delTitle'),
    html: '<div class="lg">' +
        lgRow(t('seats.username'), esc(agent.username)) +
        lgRow(t('seats.name'), esc(agent.displayName || agent.username)) +
        lgRow(t('seats.status'), agent.connected ? t('seats.online') : t('status.' + (agent.status || 'offline'))) +
      '</div>' +
      '<div class="out dead"><span class="lab">' + t('seats.removeAfter') + '</span>' +
        '<span class="n">' + t('seats.removeNoLogin') + '<span class="u">' + t('seats.removeKeep') + '</span></span></div>' +
      '<p class="hint">' + t('seats.confirmDelete') + '</p>',
    actions: [
      { label: t('dlg.cancel'), cancel: true },
      { label: t('seats.delete'), primary: true, danger: true, pick: () => true }
    ]
  });
  if (!ok) return;
  try {
    await api('/api/v1/admin/agents/' + agent.id, { method: 'DELETE' });
    toast(t('seats.deleted'));
    await loadAgents();
  } catch (err) { toast(err.message); }
}

function createSeat(event) {
  event.preventDefault();
  const username = (el.seatUsername.value || '').trim();
  const password = el.seatPassword.value || '';
  const displayName = (el.seatName.value || '').trim() || username;
  const role = el.seatRole.value === 'admin' ? 'admin' : 'agent';
  const maxConcurrent = parseInt(el.seatMax.value, 10) || 0;
  if (username.length < 3) {
    toast(t('seats.errUsername'));
    return;
  }
  if (password.length < 8) {
    toast(t('seats.errPassword'));
    return;
  }

  el.seatSubmit.disabled = true;
  api('/api/v1/admin/agents', {
    method: 'POST',
    body: JSON.stringify({ username, password, displayName, role, maxConcurrent })
  }).then(() => {
    el.seatForm.reset();
    el.seatMax.value = '5';
    toast(t('seats.created'));
    return loadAgents();
  }).catch((err) => {
    toast(err.message);
  }).finally(() => {
    el.seatSubmit.disabled = false;
  });
}

function renderQueue() {
  el.queueList.innerHTML = '';
  if (el.queueCount) el.queueCount.textContent = String(state.queue.length);
  if (!state.queue.length) {
    el.queueList.appendChild(emptyNote(t('queue.empty')));
    return;
  }
  state.queue.forEach((conv, index) => el.queueList.appendChild(queueItem(conv, index)));
}

function renderTransferOptions() {
  el.transferSelect.innerHTML = '';
  const placeholder = document.createElement('option');
  placeholder.value = '';
  placeholder.textContent = t('chat.selectAgent');
  el.transferSelect.appendChild(placeholder);

  state.agents
    .filter((agent) => agent.status === 'online' && agent.connected && (!state.current || agent.id !== state.current.agentId))
    .forEach((agent) => {
      const option = document.createElement('option');
      option.value = agent.id;
      option.textContent = agent.displayName;
      el.transferSelect.appendChild(option);
    });
}

function renderChatHead() {
  const conv = state.current;
  el.claim.hidden = true;
  el.close.hidden = true;
  el.transferSelect.hidden = true;
  if (el.chatTicket) el.chatTicket.hidden = true;
  el.composer.disabled = true;
  el.send.disabled = true;
  el.emojiToggle.disabled = true;
  el.cannedToggle.disabled = true;
  el.uploadToggle.disabled = true;
  closeEmojiPicker();
  closeCannedPicker();
  if (el.chatSearch) el.chatSearch.hidden = !conv;

  if (!conv) {
    el.chatTitle.textContent = t('chat.empty');
    el.chatSub.textContent = '';
    el.chatAvatar.textContent = 'V';
    renderChatEmpty();
    renderDetail();
    return;
  }

  el.chatAvatar.textContent = initials(visitorBaseName(conv));
  el.chatTitle.textContent = visitorLabel(conv);

  const bits = [];
  if (conv.status === 'closed') {
    bits.push(t('chat.closed'));
  } else if (conv.agentName) {
    bits.push(t('chat.assigned', { name: conv.agentName }));
  } else {
    const position = state.queue.findIndex((item) => item.id === conv.id);
    bits.push(position >= 0 ? t('chat.waiting', { n: position }) : t('chat.unassigned'));
  }
  bits.push(conv.visitorOnline ? t('chat.visitorOnline') : t('chat.visitorOffline'));
  bits.push('ID ' + conv.id.slice(-6));
  el.chatSub.textContent = bits.join(' · ');

  renderDetail();
  if (conv.status === 'closed') return;

  el.composer.disabled = false;
  el.send.disabled = false;
  el.emojiToggle.disabled = false;
  el.cannedToggle.disabled = false;
  el.uploadToggle.disabled = false;
  if (!conv.agentId) el.claim.hidden = false;
  el.close.hidden = false;
  if (el.transferSelect) el.transferSelect.hidden = false;
  if (el.chatTicket) el.chatTicket.hidden = !ticketsEnabled();
}

// The right column summarises who is on the other end of the thread and the
// lifecycle of the conversation itself, the way mainstream desks do.
function renderDetail() {
  const conv = state.current;
  el.detailFields.innerHTML = '';
  if (!conv) {
    el.detailAvatar.textContent = 'V';
    el.detailName.textContent = t('chat.empty');
    el.detailSub.textContent = '';
    state.profile = null;
    state.profileVisitorId = '';
    hideProfile();
    return;
  }

  el.detailAvatar.textContent = initials(visitorBaseName(conv));
  el.detailName.textContent = visitorLabel(conv);
  el.detailSub.textContent = t('chat.visitor') + ' · ' + String(conv.visitorId).slice(-8);

  const rows = [
    [t('detail.visitorId'), conv.visitorId],
    [t('detail.status'), t('conv.' + conv.status)],
    [t('detail.visitorStatus'), conv.visitorOnline ? t('status.online') : t('status.offline')],
    ...(conv.visitorIp ? [[t('detail.ip'), conv.visitorIp]] : []),
    [t('detail.agent'), conv.agentName || t('chat.unassigned')],
    [t('detail.opened'), dateTimeText(conv.createdAt)],
    [t('detail.lastActive'), dateTimeText(conv.lastMessageAt || conv.updatedAt)]
  ];
  rows.forEach(([label, value]) => {
    const row = document.createElement('div');
    row.className = 'row';
    const dt = document.createElement('dt');
    dt.textContent = label;
    const dd = document.createElement('dd');
    dd.textContent = value == null || value === '' ? '—' : String(value);
    dd.title = dd.textContent;
    row.append(dt, dd);
    el.detailFields.appendChild(row);
  });

  loadVisitorProfile(conv.visitorId);
}

// The profile card aggregates everything the back office knows about the
// visitor across their whole history, not just the open thread.
function loadVisitorProfile(visitorId) {
  if (!visitorId) {
    state.profile = null;
    state.profileVisitorId = '';
    hideProfile();
    return;
  }
  if (state.profileVisitorId === visitorId) return;
  state.profileVisitorId = visitorId;
  api('/api/v1/agent/visitors/' + encodeURIComponent(visitorId))
    .then((profile) => {
      if (state.profileVisitorId !== visitorId) return;
      state.profile = profile;
      renderProfile(profile);
    })
    .catch(() => {
      if (state.profileVisitorId === visitorId) hideProfile();
    });
}

function hideProfile() {
  if (!el.profileCard) return;
  el.profileCard.hidden = true;
  el.profileFields.innerHTML = '';
  el.profileHistory.innerHTML = '';
  if (el.profileNote) el.profileNote.value = '';
  if (el.profileNoteMeta) el.profileNoteMeta.textContent = '';
}

// saveVisitorNote persists the private remark an agent keeps about the visitor
// currently shown in the profile card. The refreshed profile comes back in the
// response, so the panel re-renders from server state rather than guessing.
function saveVisitorNote() {
  const visitorId = state.profileVisitorId;
  if (!visitorId || !el.profileNote) return;
  const note = el.profileNote.value;
  if (el.profileNoteSave) el.profileNoteSave.disabled = true;
  api('/api/v1/agent/visitors/' + encodeURIComponent(visitorId) + '/note', {
    method: 'POST',
    body: JSON.stringify({ note })
  })
    .then((profile) => {
      if (state.profileVisitorId !== visitorId) return;
      state.profile = profile;
      renderProfile(profile);
      // Refresh the list so the visitor name picks up (or drops) the note tag.
      loadConversations();
      toast(t('profile.noteSaved'));
    })
    .catch((err) => toast(t('notice.failed', { msg: err.message })))
    .finally(() => { if (el.profileNoteSave) el.profileNoteSave.disabled = false; });
}

function ratingText(score) {
  if (!score) return t('rating.none');
  return '★'.repeat(score) + '☆'.repeat(Math.max(0, 5 - score)) + ' ' + score + '/5';
}

function renderProfile(profile) {
  if (!el.profileCard) return;
  if (!profile || !profile.visitor) {
    hideProfile();
    return;
  }
  const visitor = profile.visitor;
  const rating = profile.lastRating;
  el.profileCard.hidden = false;

  if (el.profileNote) {
    el.profileNote.value = visitor.note || '';
    if (el.profileNoteMeta) {
      el.profileNoteMeta.textContent = visitor.note
        ? t('profile.noteUpdated', { by: visitor.noteUpdatedBy || '—', time: dateTimeText(visitor.noteUpdatedAt) })
        : '';
    }
  }

  const rows = [
    [t('profile.channel'), t('channel.' + (visitor.channel || 'web'))],
    ...(visitor.ipAddress ? [[t('detail.ip'), visitor.ipAddress]] : []),
    [t('profile.firstSeen'), dateTimeText(visitor.firstSeen)],
    [t('profile.lastSeen'), dateTimeText(visitor.lastSeen)],
    [t('profile.convs'), String(profile.conversationCount || 0)],
    [t('profile.msgs'), String(profile.messageCount || 0)],
    [t('profile.rating'), rating ? (ratingText(rating.score) + (rating.comment ? ' · ' + rating.comment : '')) : t('rating.none')]
  ];
  el.profileFields.innerHTML = '';
  rows.forEach(([label, value]) => {
    const row = document.createElement('div');
    row.className = 'row';
    const dt = document.createElement('dt');
    dt.textContent = label;
    const dd = document.createElement('dd');
    dd.textContent = value == null || value === '' ? '—' : String(value);
    dd.title = dd.textContent;
    row.append(dt, dd);
    el.profileFields.appendChild(row);
  });

  el.profileHistory.innerHTML = '';
  (profile.conversations || []).slice(0, 6).forEach((conv) => {
    const item = document.createElement('div');
    item.className = 'history-item';
    const status = document.createElement('span');
    status.className = 'badge-pill status-' + (conv.status || 'closed');
    status.textContent = t('conv.' + conv.status);
    const time = document.createElement('span');
    time.className = 'history-time';
    time.textContent = dateTimeText(conv.createdAt);
    item.append(status, time);
    item.addEventListener('click', () => selectConversation(conv.id));
    el.profileHistory.appendChild(item);
  });
}

function renderChatEmpty() {
  el.messages.innerHTML = '';
  const box = document.createElement('div');
  box.className = 'chat-empty';
  box.innerHTML = CHAT_EMPTY_ICON;
  const line = document.createElement('p');
  line.textContent = t('chat.empty');
  box.appendChild(line);
  el.messages.appendChild(box);
}

function renderMessages() {
  el.messages.innerHTML = '';
  if (!state.messages.length) {
    const empty = document.createElement('div');
    empty.className = 'empty';
    empty.textContent = t('empty.messages');
    el.messages.appendChild(empty);
    return;
  }
  state.messages.forEach((message) => appendMessage(message, false));
  scrollToEnd();
  applyChatSearch(false);
}

// A date pill is inserted whenever the day changes, so long threads stay
// scannable the way professional inboxes present them.
function ensureDaySep(iso) {
  const key = dayKey(iso);
  const seps = el.messages.querySelectorAll('.day-sep');
  const last = seps[seps.length - 1];
  if (last && last.dataset.day === key) return;
  const sep = document.createElement('div');
  sep.className = 'day-sep';
  sep.dataset.day = key;
  sep.textContent = dayLabel(iso);
  el.messages.appendChild(sep);
}

function appendMessage(message, live) {
  ensureDaySep(message.createdAt);

  if (message.contentType === 'system') {
    const sys = document.createElement('div');
    sys.className = 'sys';
    sys.textContent = t('sys.' + message.content) || message.content;
    el.messages.appendChild(sys);
    if (live) scrollToEnd();
    return null;
  }

  const row = document.createElement('div');
  row.className = 'msg-row';
  row.setAttribute('data-who', message.senderType);
  row.dataset.id = message.id || '';
  if (message.clientMsgId) row.dataset.clientMsgId = message.clientMsgId;

  const wrap = document.createElement('div');
  const bubble = document.createElement('div');
  bubble.className = 'msg';
  if (message.contentType === 'image') {
    bubble.classList.add('is-image');
    const img = document.createElement('img');
    // The console runs on the same origin as the chat server, so the stored
    // root-relative path resolves as-is; a local blob preview is left alone.
    img.src = message.content || '';
    img.alt = t('chat.image');
    img.loading = 'lazy';
    bubble.appendChild(img);
  } else {
    bubble.textContent = message.content;
  }

  const meta = document.createElement('div');
  meta.className = 'msg-meta';
  if (message.senderName) {
    const who = document.createElement('span');
    who.textContent = message.senderName;
    meta.appendChild(who);
  }
  const clock = document.createElement('span');
  clock.textContent = timeText(message.createdAt);
  meta.appendChild(clock);
  if (message.senderType === 'agent') setTick(meta, message.status);

  wrap.append(bubble, meta);
  // Whoever is handling the conversation — the assigned agent or an admin — may
  // withdraw the visitor's messages as well as any message written on the agent
  // side, so the button rides on both bubbles.
  const handles = state.agent && (state.agent.role === 'admin' ||
    (state.current && (!state.current.agentId || state.current.agentId === state.agent.id)));
  if (handles) {
    const recall = document.createElement('button');
    recall.type = 'button';
    recall.className = 'msg-recall';
    recall.textContent = t('actions.recall');
    recall.addEventListener('click', (event) => {
      event.stopPropagation();
      recallMessage(row);
    });
    wrap.appendChild(recall);
  }
  row.appendChild(wrap);
  el.messages.appendChild(row);
  if (live) {
    scrollToEnd();
    // Keep an active in-conversation search in sync as messages stream in.
    if (state.chatSearch.q) applyChatSearch(false);
  }
  return row;
}

function setTick(meta, status) {
  const existing = meta.querySelector('.tick');
  if (existing) existing.remove();
  if (!status) return;
  const tick = document.createElement('span');
  tick.className = 'tick';
  tick.setAttribute('data-status', status);
  tick.textContent = status === 'sending' ? '⏱' : status === 'sent' ? '✓' : '✓✓';
  meta.appendChild(tick);
}

function findRow(key) {
  return el.messages.querySelector('[data-id="' + key + '"], [data-client-msg-id="' + key + '"]');
}

function scrollToEnd() {
  el.messages.scrollTop = el.messages.scrollHeight;
}

/* ------------------------------------------------ in-conversation search */

// A search box that rides above the thread and filters the messages of the
// conversation currently on screen. Matching is client-side (the thread is
// already loaded) and case-insensitive; hits are highlighted and the agent can
// step through them without leaving the thread.

// Strip every previously applied highlight, restoring the bubbles to plain text
// so the next pass starts from a clean DOM (idempotent for live re-applies).
function resetChatSearchMarks() {
  el.messages.querySelectorAll('.msg-row.is-match, .msg-row.is-active').forEach((row) => {
    row.classList.remove('is-match', 'is-active');
  });
  el.messages.querySelectorAll('.msg mark').forEach((mark) => {
    const parent = mark.parentNode;
    parent.replaceChild(document.createTextNode(mark.textContent), mark);
    parent.normalize();
  });
}

function applyChatSearch(focus) {
  if (!el.chatSearchInput) return;
  resetChatSearchMarks();
  const q = (el.chatSearchInput.value || '').trim();
  if (q !== state.chatSearch.q) state.chatSearch.active = 0;
  state.chatSearch.q = q;

  const matched = [];
  if (q) {
    const needle = q.toLowerCase();
    el.messages.querySelectorAll('.msg-row').forEach((row) => {
      const bubble = row.querySelector('.msg');
      if (!bubble || bubble.classList.contains('is-image')) return;
      const text = bubble.textContent || '';
      if (text.toLowerCase().indexOf(needle) === -1) return;
      bubble.innerHTML = highlightMatches(text, q);
      row.classList.add('is-match');
      matched.push(row);
    });
  }
  state.chatSearch.matches = matched;
  if (state.chatSearch.active >= matched.length) state.chatSearch.active = 0;
  updateChatSearchCount();
  if (q) focusChatMatch(state.chatSearch.active, focus);
}

function focusChatMatch(index, scroll) {
  const matches = state.chatSearch.matches;
  matches.forEach((row, i) => row.classList.toggle('is-active', i === index));
  updateChatSearchCount();
  if (scroll && matches[index]) matches[index].scrollIntoView({ block: 'center', behavior: 'smooth' });
}

function updateChatSearchCount() {
  if (!el.chatSearchCount) return;
  const { q, matches, active } = state.chatSearch;
  if (!q) { el.chatSearchCount.textContent = ''; return; }
  el.chatSearchCount.textContent = matches.length ? (active + 1) + '/' + matches.length : t('chat.searchNoMatch');
}

function chatSearchNav(dir) {
  const matches = state.chatSearch.matches;
  if (!matches.length) return;
  state.chatSearch.active = (state.chatSearch.active + dir + matches.length) % matches.length;
  focusChatMatch(state.chatSearch.active, true);
}

function resetChatSearch() {
  if (el.chatSearchInput) el.chatSearchInput.value = '';
  state.chatSearch = { q: '', matches: [], active: 0 };
  updateChatSearchCount();
}

/* ---------------------------------------------------------------- actions */

function selectConversation(id) {
  if (state.current && state.current.id === id) {
    if (window.innerWidth <= 900) showChatPane();
    return;
  }
  const conv = state.conversations.find((c) => c.id === id) || { id, status: 'open', visitorId: id };
  // Switch the view at once — highlight, header and, when the thread was opened
  // before, its cached history — so a click never waits on the network to look
  // like it did anything. The fresh history replaces it when it arrives.
  state.current = conv;
  setActiveConv(id);
  resetChatSearch();
  if (state.threads[id]) {
    state.messages = state.threads[id];
    renderMessages();
  } else {
    showThreadLoading();
  }
  renderChatHead();
  markRead();
  if (window.innerWidth <= 900) showChatPane();

  api('/api/v1/agent/conversations/' + id + '/messages?limit=80')
    .then((body) => {
      const messages = body.messages || [];
      cacheThread(id, messages);
      if (!state.current || state.current.id !== id) return;
      state.messages = messages;
      renderMessages();
    })
    .catch((err) => toast(t('notice.failed', { msg: err.message })));
}

// Move the active highlight by flipping the flag on the existing rows rather
// than rebuilding the whole list, which keeps switching conversations snappy.
function setActiveConv(id) {
  el.list.querySelectorAll('.conv').forEach((item) => {
    item.setAttribute('data-active', item.dataset.convId === id ? '1' : '0');
  });
}

// Remember an opened thread so the next switch to it can paint immediately.
// The cache is capped so a long shift cannot grow it without bound.
function cacheThread(id, messages) {
  if (!id) return;
  state.threads[id] = messages;
  const keys = Object.keys(state.threads);
  if (keys.length > 50) delete state.threads[keys[0]];
}

// A neutral placeholder shown while a never-opened thread loads, so the pane
// does not flash the "no messages yet" empty state on every first click.
function showThreadLoading() {
  el.messages.innerHTML = '';
  const box = document.createElement('div');
  box.className = 'empty';
  box.textContent = '···';
  el.messages.appendChild(box);
}

function markRead() {
  if (!state.current) return;
  api('/api/v1/agent/conversations/' + state.current.id + '/read', { method: 'POST' }).catch(() => {});
  if (state.current.unreadAgent) {
    state.current.unreadAgent = 0;
    // Clear just this row's badge instead of re-rendering the whole list.
    const item = el.list.querySelector('.conv[data-conv-id="' + state.current.id + '"]');
    const badge = item && item.querySelector('.unread');
    if (badge) badge.remove();
    loadStats();
  }
}

function toggleEmojiPicker() {
  if (el.emojiToggle.disabled) return;
  const open = el.emojiPicker.getAttribute('data-open') !== '1';
  el.emojiPicker.setAttribute('data-open', open ? '1' : '0');
  el.emojiToggle.setAttribute('data-open', open ? '1' : '0');
  if (open) el.composer.focus();
}

function closeEmojiPicker() {
  el.emojiPicker.setAttribute('data-open', '0');
  el.emojiToggle.setAttribute('data-open', '0');
}

// Canned reply picker: lists every saved template and inserts the chosen one at
// the caret. The list is fetched on open so newly added templates show up
// without a console reload.
function toggleCannedPicker() {
  if (el.cannedToggle.disabled) return;
  const open = el.cannedPicker.getAttribute('data-open') !== '1';
  el.cannedPicker.setAttribute('data-open', open ? '1' : '0');
  el.cannedToggle.setAttribute('data-open', open ? '1' : '0');
  if (open) loadCannedPicker();
}

function closeCannedPicker() {
  el.cannedPicker.setAttribute('data-open', '0');
  el.cannedToggle.setAttribute('data-open', '0');
}

function loadCannedPicker() {
  api('/api/v1/agent/canned-replies')
    .then((data) => renderCannedPicker(data.replies || []))
    .catch(() => renderCannedPicker([]));
}

function renderCannedPicker(replies) {
  el.cannedPicker.innerHTML = '';
  if (!replies.length) {
    const empty = document.createElement('div');
    empty.className = 'canned-empty';
    empty.textContent = t('canned.pickerEmpty');
    el.cannedPicker.appendChild(empty);
    return;
  }
  replies.forEach((r) => {
    const item = document.createElement('button');
    item.type = 'button';
    item.className = 'canned-item';
    item.dataset.content = r.content;
    const title = document.createElement('div');
    title.className = 'canned-item-title';
    title.textContent = r.title;
    const snippet = document.createElement('div');
    snippet.className = 'canned-item-snippet';
    snippet.textContent = r.content;
    item.append(title, snippet);
    el.cannedPicker.appendChild(item);
  });
}

// insertCannedReply drops a template's full content at the caret, replacing any
// current selection, then refocuses the composer so the agent can edit or send.
function insertCannedReply(content) {
  if (!content) return;
  const input = el.composer;
  const start = input.selectionStart || 0;
  const end = input.selectionEnd || 0;
  input.value = input.value.slice(0, start) + content + input.value.slice(end);
  input.selectionStart = input.selectionEnd = start + content.length;
  input.style.height = 'auto';
  input.style.height = Math.min(input.scrollHeight, 120) + 'px';
  input.focus();
  closeCannedPicker();
}

// Drops an emoji at the caret so agents can mix text and reactions freely.
function insertEmoji(emoji) {
  if (!emoji) return;
  const input = el.composer;
  const start = input.selectionStart || 0;
  const end = input.selectionEnd || 0;
  input.value = input.value.slice(0, start) + emoji + input.value.slice(end);
  input.selectionStart = input.selectionEnd = start + emoji.length;
  input.style.height = 'auto';
  input.style.height = Math.min(input.scrollHeight, 120) + 'px';
  input.focus();
  closeEmojiPicker();
}

function sendMessage() {
  if (!state.current) return;
  const text = el.composer.value.trim();
  if (!text) return;
  el.composer.value = '';
  el.composer.style.height = 'auto';
  send('typing', { isTyping: false });

  const tempId = uid('tmp');
  appendMessage({
    id: tempId,
    clientMsgId: tempId,
    senderType: 'agent',
    senderId: state.agent.id,
    content: text,
    contentType: 'text',
    status: 'sending',
    senderName: state.agent.displayName,
    createdAt: new Date().toISOString()
  }, true);

  send('message.send', { tempId: tempId, conversationId: state.current.id, content: text, contentType: 'text' });
}

// sendImage validates a picked image, uploads it, then posts the returned
// attachment URL as an image message. The client checks mirror the server so a
// bad file fails instantly.
function sendImage(file) {
  if (!state.current) return;
  if (file.type !== 'image/png' && file.type !== 'image/jpeg') {
    toast(t('notice.imageType'));
    return;
  }
  if (file.size > MAX_IMAGE_BYTES) {
    toast(t('notice.imageSize'));
    return;
  }

  const tempId = uid('tmp');
  const previewURL = URL.createObjectURL(file);
  appendMessage({
    id: tempId,
    clientMsgId: tempId,
    senderType: 'agent',
    senderId: state.agent.id,
    content: previewURL,
    contentType: 'image',
    status: 'sending',
    senderName: state.agent.displayName,
    createdAt: new Date().toISOString()
  }, true);

  uploadImageFile(file)
    .then((url) => {
      send('message.send', { tempId: tempId, conversationId: state.current.id, content: url, contentType: 'image' });
    })
    .catch(() => {
      toast(t('notice.imageFailed'));
      const row = findRow(tempId);
      if (row) row.remove();
    });
}

// uploadImageFile posts one file to the upload endpoint with the agent token.
// It bypasses the JSON api() helper because FormData must set its own boundary.
function uploadImageFile(file) {
  const form = new FormData();
  form.append('file', file);
  return fetch('/api/v1/upload', {
    method: 'POST',
    headers: state.token ? { Authorization: 'Bearer ' + state.token } : {},
    body: form
  }).then(async (res) => {
    const body = await res.json().catch(() => ({}));
    if (!res.ok) throw new Error(body.message || res.statusText);
    if (!body.url) throw new Error('upload_failed');
    return body.url;
  });
}

function confirmMessage(ack) {
  const row = findRow(ack.tempId);
  if (!row || !ack.message) return;
  row.dataset.id = ack.message.id;
  row.removeAttribute('data-client-msg-id');
  setTick(row.querySelector('.msg-meta'), ack.message.status);
}

// Withdraw a message the agent themself sent. The bubble carries the server id
// once the ack lands; until then it still holds a temp id and the click is
// ignored so a half-sent message cannot be recalled.
function recallMessage(row) {
  if (!state.current) return;
  const id = row && row.dataset.id;
  if (!id || id.indexOf('tmp') === 0) return;
  send('message.recall', { conversationId: state.current.id, messageId: id });
}

// A withdrawn message is dropped from the thread; the conversation list is
// refreshed so its preview and ordering stay in sync.
function removeMessage(data) {
  if (!data || !data.messageId) return;
  state.messages = state.messages.filter((m) => m.id !== data.messageId);
  if (state.current) cacheThread(state.current.id, state.messages);
  const row = findRow(data.messageId);
  if (row) row.remove();
  scheduleRefresh();
}

function applyReadReceipt() {
  el.messages.querySelectorAll('.msg-row[data-who="agent"]').forEach((row) => {
    const tick = row.querySelector('.tick');
    if (tick) {
      tick.setAttribute('data-status', 'read');
      tick.textContent = '✓✓';
    }
  });
}

function onIncoming(message) {
  if (message.contentType === 'system') {
    if (state.current && message.conversationId === state.current.id) appendMessage(message, true);
    scheduleRefresh();
    return;
  }
  if (state.current && message.conversationId === state.current.id) {
    if (message.id && findRow(message.id)) return;
    if (message.clientMsgId && findRow(message.clientMsgId)) {
      confirmMessage({ tempId: message.clientMsgId, message: message });
      return;
    }
    state.messages.push(message);
    cacheThread(state.current.id, state.messages);
    appendMessage(message, true);
    if (!document.hidden) markRead();
  } else if (message.senderType === 'visitor') {
    notify(message);
  }
  if (message.senderType === 'visitor') playChime();
  scheduleRefresh();
}

/* ---------------------------------------------------------- notifications */

function requestNotificationPermission() {
  if ('Notification' in window && Notification.permission === 'default') {
    Notification.requestPermission().catch(() => {});
  }
}

function notify(message) {
  const conv = state.conversations.find((c) => c.id === message.conversationId);
  const name = conv ? visitorLabel(conv) : t('chat.visitor');
  const title = t('notice.newMessage', { name });
  state.unreadTotal += 1;
  startTitleFlash();

  if ('Notification' in window && Notification.permission === 'granted' && document.hidden) {
    try {
      const notification = new Notification(title, { body: message.content, tag: message.conversationId });
      notification.onclick = () => { window.focus(); selectConversation(message.conversationId); };
    } catch (err) { /* notifications unavailable */ }
  }
}

function startTitleFlash() {
  if (state.titleTimer) return;
  const base = 'TextAI Console';
  let on = false;
  state.titleTimer = setInterval(() => {
    on = !on;
    document.title = on ? '● ' + base : base;
  }, 900);
}

function stopTitleFlash() {
  if (state.titleTimer) clearInterval(state.titleTimer);
  state.titleTimer = null;
  state.unreadTotal = 0;
  document.title = 'TextAI Console';
}

/* -------------------------------------------------------------- alert chime */

// A short two-note chime played when a visitor message lands, synthesised on the
// fly so the console ships no audio asset. The context is created lazily and
// resumed on demand: browsers keep it suspended until the page has been
// interacted with (the agent logs in, so it is unlocked well before any message).
let audioCtx = null;

function playChime() {
  try {
    const Ctx = window.AudioContext || window.webkitAudioContext;
    if (!Ctx) return;
    if (!audioCtx) audioCtx = new Ctx();
    if (audioCtx.state === 'suspended') audioCtx.resume();
    const start = audioCtx.currentTime;
    [{ freq: 880, at: 0 }, { freq: 1174.7, at: 0.12 }].forEach(({ freq, at }) => {
      const osc = audioCtx.createOscillator();
      const gain = audioCtx.createGain();
      osc.type = 'sine';
      osc.frequency.value = freq;
      gain.gain.setValueAtTime(0.0001, start + at);
      gain.gain.exponentialRampToValueAtTime(0.22, start + at + 0.015);
      gain.gain.exponentialRampToValueAtTime(0.0001, start + at + 0.2);
      osc.connect(gain).connect(audioCtx.destination);
      osc.start(start + at);
      osc.stop(start + at + 0.22);
    });
  } catch (err) { /* audio unavailable */ }
}

/* --------------------------------------------------------- install as app */

// deferredInstallPrompt holds Chrome/Edge's install event until the operator
// taps the install button. iOS Safari never fires it and needs a manual hint.
let deferredInstallPrompt = null;

function isStandalone() {
  return window.matchMedia('(display-mode: standalone)').matches || window.navigator.standalone === true;
}

function isIosSafari() {
  return /iphone|ipad|ipod/i.test(window.navigator.userAgent);
}

// updateInstallButton reveals the install affordance only when the console is
// not already installed and a way to install it exists: Chrome/Edge expose a
// native prompt, while iOS Safari relies on the share sheet.
function updateInstallButton() {
  if (!el.installApp) return;
  el.installApp.hidden = isStandalone() || (!deferredInstallPrompt && !isIosSafari());
}

async function promptInstall() {
  if (deferredInstallPrompt) {
    deferredInstallPrompt.prompt();
    try { await deferredInstallPrompt.userChoice; } catch (err) { /* dismissed */ }
    deferredInstallPrompt = null;
    updateInstallButton();
    return;
  }
  // iOS Safari offers no programmatic prompt, so point the operator at the
  // share sheet instead.
  toast(t('install.hintIos'));
}

// registerServiceWorker installs the worker that makes the console installable
// as an app. Failures are ignored: the console works fine without it.
function registerServiceWorker() {
  if (!('serviceWorker' in navigator)) return;
  navigator.serviceWorker.register('/admin/sw.js').catch(() => {});
}

window.addEventListener('beforeinstallprompt', (event) => {
  event.preventDefault();
  deferredInstallPrompt = event;
  updateInstallButton();
});

window.addEventListener('appinstalled', () => {
  deferredInstallPrompt = null;
  updateInstallButton();
});

boot();
