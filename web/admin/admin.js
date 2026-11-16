/* TextAI agent console. Dependency-free ES module. */

const I18N = {
  'zh-CN': {
    'login.subtitle': '实时客服工作台', 'login.username': '账号', 'login.password': '密码', 'login.submit': '登录',
    'login.captcha': '验证码', 'login.captchaPlaceholder': '计算结果', 'login.captchaRefresh': '点击刷新',
    'actions.logout': '退出', 'actions.claim': '接入', 'actions.close': '结束', 'actions.send': '发送', 'actions.transfer': '转接',
    'chat.empty': '请选择会话', 'chat.placeholder': '输入消息…', 'chat.unassigned': '等待分配',
    'chat.assigned': '由 {name} 处理', 'chat.waiting': '排队中 · 前方 {n} 人', 'chat.closed': '会话已结束',
    'chat.noConversations': '暂无会话', 'chat.visitor': '访客', 'chat.online': '在线', 'chat.offline': '离线',
    'chat.selectAgent': '选择客服', 'empty.messages': '暂无消息',
    'nav.agents': '客服', 'nav.queue': '排队', 'search.placeholder': '搜索访客',
    'tabs.mine': '我的', 'tabs.active': '进行中', 'tabs.queued': '排队', 'tabs.closed': '已结束',
    'conv.open': '进行中', 'conv.queued': '排队中', 'conv.closed': '已结束',
    'detail.visitorId': '访客 ID', 'detail.status': '状态', 'detail.agent': '接待客服', 'detail.opened': '开始时间', 'detail.lastActive': '最近活动',
    'status.online': '在线', 'status.busy': '忙碌', 'status.offline': '离线',
    'stats.queued': '排队', 'stats.open': '进行中', 'stats.online': '在线客服', 'stats.busy': '忙碌',
    'stats.offline': '离线', 'stats.visitors': '在线访客',
    'agent.load': '{n} 个会话', 'queue.empty': '无人排队',
    'notice.newMessage': '来自 {name} 的新消息', 'notice.transferred': '已转接给 {name}',
    'notice.closed': '会话已结束', 'notice.claimed': '已接入 {name}', 'notice.failed': '操作失败：{msg}',
    'notice.saved': '配置已保存',
    'sys.queued': '访客已进入排队', 'sys.assigned': '客服已接入', 'sys.transferred': '会话已转接',
    'sys.closed': '会话已结束', 'sys.agent_offline': '客服已离线，会话重新排队',
    'nav.faq': '访客快捷问答', 'faq.hint': '最多 24 组。「上级问题」留空为顶级；选某一行，则该问题只在其上级被回答后出现。',
    'faq.question': '问题', 'faq.answer': '回答', 'faq.parent': '上级问题', 'faq.parentRoot': '— 顶级',
    'faq.flowTitle': '访客流程', 'faq.flowHint': '访客一次只看到一个提问，顺序如下。', 'faq.flowEmpty': '还没有问题，先在下面添加一条。',
    'faq.save': '保存配置', 'faq.add': '新增问题',
    'settings.title': '站点配置', 'settings.hint': '集中管理访客端快捷问答与后台导航，保存后立即生效。',
    'nav.title': '后台导航', 'nav.hint': '最多 8 条，用于顶部导航；会话与站点配置为内置视图，始终保留。',
    'nav.label': '名称', 'nav.target': '目标', 'nav.add': '新增导航',
    'nav.inbox': '会话', 'nav.settings': '站点配置',
    'action.up': '上移', 'action.down': '下移', 'action.remove': '删除'
  },
  'zh-TW': {
    'login.subtitle': '即時客服工作台', 'login.username': '帳號', 'login.password': '密碼', 'login.submit': '登入',
    'login.captcha': '驗證碼', 'login.captchaPlaceholder': '計算結果', 'login.captchaRefresh': '點擊刷新',
    'actions.logout': '登出', 'actions.claim': '接入', 'actions.close': '結束', 'actions.send': '傳送', 'actions.transfer': '轉接',
    'chat.empty': '請選擇會話', 'chat.placeholder': '輸入訊息…', 'chat.unassigned': '等待分配',
    'chat.assigned': '由 {name} 處理', 'chat.waiting': '排隊中 · 前方 {n} 人', 'chat.closed': '會話已結束',
    'chat.noConversations': '暫無會話', 'chat.visitor': '訪客', 'chat.online': '在線', 'chat.offline': '離線',
    'chat.selectAgent': '選擇客服', 'empty.messages': '暫無訊息',
    'nav.agents': '客服', 'nav.queue': '排隊', 'search.placeholder': '搜尋訪客',
    'tabs.mine': '我的', 'tabs.active': '進行中', 'tabs.queued': '排隊', 'tabs.closed': '已結束',
    'conv.open': '進行中', 'conv.queued': '排隊中', 'conv.closed': '已結束',
    'detail.visitorId': '訪客 ID', 'detail.status': '狀態', 'detail.agent': '接待客服', 'detail.opened': '開始時間', 'detail.lastActive': '最近活動',
    'status.online': '在線', 'status.busy': '忙碌', 'status.offline': '離線',
    'stats.queued': '排隊', 'stats.open': '進行中', 'stats.online': '在線客服', 'stats.busy': '忙碌',
    'stats.offline': '離線', 'stats.visitors': '在線訪客',
    'agent.load': '{n} 個會話', 'queue.empty': '無人排隊',
    'notice.newMessage': '來自 {name} 的新訊息', 'notice.transferred': '已轉接給 {name}',
    'notice.closed': '會話已結束', 'notice.claimed': '已接入 {name}', 'notice.failed': '操作失敗：{msg}',
    'notice.saved': '設定已儲存',
    'sys.queued': '訪客已進入排隊', 'sys.assigned': '客服已接入', 'sys.transferred': '會話已轉接',
    'sys.closed': '會話已結束', 'sys.agent_offline': '客服已離線，會話重新排隊',
    'nav.faq': '訪客快捷問答', 'faq.hint': '最多 24 組。「上級問題」留空為頂級；選某一行，則該問題只在其上級被回答後出現。',
    'faq.question': '問題', 'faq.answer': '回答', 'faq.parent': '上級問題', 'faq.parentRoot': '— 頂級',
    'faq.flowTitle': '訪客流程', 'faq.flowHint': '訪客一次只看到一個提問，順序如下。', 'faq.flowEmpty': '還沒有問題，先在下面新增一條。',
    'faq.save': '儲存設定', 'faq.add': '新增問題',
    'settings.title': '站點設定', 'settings.hint': '集中管理訪客端快捷問答與後台導覽，儲存後立即生效。',
    'nav.title': '後台導覽', 'nav.hint': '最多 8 條，用於頂部導覽；會話與站點設定為內建檢視，固定保留。',
    'nav.label': '名稱', 'nav.target': '目標', 'nav.add': '新增導覽',
    'nav.inbox': '會話', 'nav.settings': '站點設定',
    'action.up': '上移', 'action.down': '下移', 'action.remove': '刪除'
  },
  en: {
    'login.subtitle': 'Realtime support console', 'login.username': 'Username', 'login.password': 'Password', 'login.submit': 'Sign in',
    'login.captcha': 'Verification', 'login.captchaPlaceholder': 'Answer', 'login.captchaRefresh': 'Click to refresh',
    'actions.logout': 'Sign out', 'actions.claim': 'Claim', 'actions.close': 'Close', 'actions.send': 'Send', 'actions.transfer': 'Transfer',
    'chat.empty': 'Select a conversation', 'chat.placeholder': 'Write a message…', 'chat.unassigned': 'Waiting for an agent',
    'chat.assigned': 'Handled by {name}', 'chat.waiting': 'Queued · {n} ahead', 'chat.closed': 'Conversation closed',
    'chat.noConversations': 'No conversations yet', 'chat.visitor': 'Visitor', 'chat.online': 'online', 'chat.offline': 'offline',
    'chat.selectAgent': 'Transfer to…', 'empty.messages': 'No messages',
    'nav.agents': 'Agents', 'nav.queue': 'Queue', 'search.placeholder': 'Search visitors',
    'tabs.mine': 'Mine', 'tabs.active': 'Active', 'tabs.queued': 'Queued', 'tabs.closed': 'Closed',
    'conv.open': 'Open', 'conv.queued': 'Queued', 'conv.closed': 'Closed',
    'detail.visitorId': 'Visitor ID', 'detail.status': 'Status', 'detail.agent': 'Agent', 'detail.opened': 'Opened', 'detail.lastActive': 'Last active',
    'status.online': 'Online', 'status.busy': 'Busy', 'status.offline': 'Offline',
    'stats.queued': 'Queued', 'stats.open': 'Active', 'stats.online': 'Online', 'stats.busy': 'Busy',
    'stats.offline': 'Offline', 'stats.visitors': 'Visitors',
    'agent.load': '{n} chats', 'queue.empty': 'Nobody waiting',
    'notice.newMessage': 'New message from {name}', 'notice.transferred': 'Transferred to {name}',
    'notice.closed': 'Conversation closed', 'notice.claimed': 'Claimed {name}', 'notice.failed': 'Action failed: {msg}',
    'notice.saved': 'Settings saved',
    'sys.queued': 'Visitor joined the queue', 'sys.assigned': 'An agent joined', 'sys.transferred': 'Conversation transferred',
    'sys.closed': 'Conversation closed', 'sys.agent_offline': 'Agent went offline, back to queue',
    'nav.faq': 'Visitor quick answers', 'faq.hint': 'Up to 24 entries. Leave "Follows" empty for a top-level question; point it at another row and this one is only offered after that answer.',
    'faq.question': 'Question', 'faq.answer': 'Answer', 'faq.parent': 'Follows', 'faq.parentRoot': '— Top level',
    'faq.flowTitle': 'Visitor flow', 'faq.flowHint': 'Visitors see one question at a time, in this order.', 'faq.flowEmpty': 'No questions yet — add one below.',
    'faq.save': 'Save configuration', 'faq.add': 'Add question',
    'settings.title': 'Site configuration', 'settings.hint': 'Manage visitor quick answers and the console navigation in one place.',
    'nav.title': 'Console navigation', 'nav.hint': 'Up to 8 entries for the top bar. Inbox and site config are built-in views and are always kept.',
    'nav.label': 'Label', 'nav.target': 'Target', 'nav.add': 'Add entry',
    'nav.inbox': 'Inbox', 'nav.settings': 'Site config',
    'action.up': 'Move up', 'action.down': 'Move down', 'action.remove': 'Remove'
  },
  ja: {
    'login.subtitle': 'リアルタイムサポートコンソール', 'login.username': 'ユーザー名', 'login.password': 'パスワード', 'login.submit': 'ログイン',
    'login.captcha': '認証コード', 'login.captchaPlaceholder': '解答', 'login.captchaRefresh': 'クリックで更新',
    'actions.logout': 'ログアウト', 'actions.claim': '応答する', 'actions.close': '終了', 'actions.send': '送信', 'actions.transfer': '転送',
    'chat.empty': '会話を選択してください', 'chat.placeholder': 'メッセージを入力…', 'chat.unassigned': '担当者待ち',
    'chat.assigned': '{name} が対応中', 'chat.waiting': '待機中 · 先に {n} 名', 'chat.closed': '会話は終了しました',
    'chat.noConversations': '会話はありません', 'chat.visitor': '訪問者', 'chat.online': 'オンライン', 'chat.offline': 'オフライン',
    'chat.selectAgent': '転送先を選択', 'empty.messages': 'メッセージなし',
    'nav.agents': '担当者', 'nav.queue': '待機', 'search.placeholder': '訪問者を検索',
    'tabs.mine': '自分', 'tabs.active': '対応中', 'tabs.queued': '待機中', 'tabs.closed': '終了',
    'conv.open': '対応中', 'conv.queued': '待機中', 'conv.closed': '終了',
    'detail.visitorId': '訪問者 ID', 'detail.status': 'ステータス', 'detail.agent': '担当者', 'detail.opened': '開始', 'detail.lastActive': '最終活動',
    'status.online': 'オンライン', 'status.busy': '対応中', 'status.offline': 'オフライン',
    'stats.queued': '待機', 'stats.open': '対応中', 'stats.online': 'オンライン', 'stats.busy': '多忙',
    'stats.offline': 'オフライン', 'stats.visitors': '訪問者',
    'agent.load': '{n} 件', 'queue.empty': '待機なし',
    'notice.newMessage': '{name} から新着メッセージ', 'notice.transferred': '{name} に転送しました',
    'notice.closed': '会話を終了しました', 'notice.claimed': '{name} を引き受けました', 'notice.failed': '失敗：{msg}',
    'sys.queued': '訪問者が待機列に追加されました', 'sys.assigned': '担当者が参加しました', 'sys.transferred': '転送されました',
    'sys.closed': '会話が終了しました', 'sys.agent_offline': '担当者がオフラインになり再待機',
    'nav.faq': 'よくある質問', 'faq.hint': '最大 24 件。「親質問」を空にすると最上位、他の行を指定するとその回答後にのみ表示されます。',
    'faq.question': '質問', 'faq.answer': '回答', 'faq.parent': '親質問', 'faq.parentRoot': '— 最上位',
    'faq.flowTitle': '訪問者の流れ', 'faq.flowHint': '訪問者には一度に 1 つの質問だけが、この順で表示されます。', 'faq.flowEmpty': 'まだ質問がありません。下で追加してください。',
    'faq.save': '設定を保存', 'faq.add': '質問を追加',
    'settings.title': 'サイト設定', 'settings.hint': '訪問者向けのクイック回答とコンソールのナビゲーションをまとめて管理します。',
    'nav.title': 'コンソールナビ', 'nav.hint': '上部バーに最大 8 件まで設定できます。受信トレイとサイト設定は常に保持されます。',
    'nav.label': '表示名', 'nav.target': 'リンク先', 'nav.add': '項目を追加',
    'nav.inbox': '受信トレイ', 'nav.settings': 'サイト設定',
    'action.up': '上へ', 'action.down': '下へ', 'action.remove': '削除'
  },
  ko: {
    'login.subtitle': '실시간 상담 콘솔', 'login.username': '아이디', 'login.password': '비밀번호', 'login.submit': '로그인',
    'login.captcha': '인증번호', 'login.captchaPlaceholder': '정답', 'login.captchaRefresh': '클릭하여 새로고침',
    'actions.logout': '로그아웃', 'actions.claim': '응대하기', 'actions.close': '종료', 'actions.send': '보내기', 'actions.transfer': '이관',
    'chat.empty': '상담을 선택하세요', 'chat.placeholder': '메시지를 입력하세요…', 'chat.unassigned': '상담원 대기 중',
    'chat.assigned': '{name} 님이 응대 중', 'chat.waiting': '대기 중 · 앞에 {n}명', 'chat.closed': '상담이 종료되었습니다',
    'chat.noConversations': '상담이 없습니다', 'chat.visitor': '방문자', 'chat.online': '온라인', 'chat.offline': '오프라인',
    'chat.selectAgent': '이관할 상담원 선택', 'empty.messages': '메시지 없음',
    'nav.agents': '상담원', 'nav.queue': '대기열', 'search.placeholder': '방문자 검색',
    'tabs.mine': '내 상담', 'tabs.active': '진행 중', 'tabs.queued': '대기', 'tabs.closed': '종료',
    'conv.open': '진행 중', 'conv.queued': '대기', 'conv.closed': '종료',
    'detail.visitorId': '방문자 ID', 'detail.status': '상태', 'detail.agent': '상담원', 'detail.opened': '시작', 'detail.lastActive': '최근 활동',
    'status.online': '온라인', 'status.busy': '통화 중', 'status.offline': '오프라인',
    'stats.queued': '대기', 'stats.open': '진행', 'stats.online': '온라인', 'stats.busy': '통화 중',
    'stats.offline': '오프라인', 'stats.visitors': '방문자',
    'agent.load': '{n} 건', 'queue.empty': '대기 없음',
    'notice.newMessage': '{name} 님의 새 메시지', 'notice.transferred': '{name} 님에게 이관했습니다',
    'notice.closed': '상담이 종료되었습니다', 'notice.claimed': '{name} 님을 응대합니다', 'notice.failed': '실패: {msg}',
    'sys.queued': '방문자가 대기열에 추가되었습니다', 'sys.assigned': '상담원이 참여했습니다', 'sys.transferred': '상담이 이관되었습니다',
    'sys.closed': '상담이 종료되었습니다', 'sys.agent_offline': '상담원 오프라인, 대기열로 복귀',
    'nav.faq': '방문자 빠른 답변', 'faq.hint': '최대 24개. "상위 질문"을 비우면 최상위, 다른 행을 지정하면 해당 답변 후에만 표시됩니다.',
    'faq.question': '질문', 'faq.answer': '답변', 'faq.parent': '상위 질문', 'faq.parentRoot': '— 최상위',
    'faq.flowTitle': '방문자 흐름', 'faq.flowHint': '방문자는 한 번에 하나의 질문만 이 순서대로 봅니다.', 'faq.flowEmpty': '아직 질문이 없습니다. 아래에서 추가하세요.',
    'faq.save': '설정 저장', 'faq.add': '질문 추가',
    'settings.title': '사이트 설정', 'settings.hint': '방문자 빠른 답변과 콘솔 내비게이션을 한곳에서 관리합니다.',
    'nav.title': '콘솔 내비게이션', 'nav.hint': '상단 바에 최대 8개까지 설정할 수 있습니다. 대화와 사이트 설정은 항상 유지됩니다.',
    'nav.label': '이름', 'nav.target': '대상', 'nav.add': '항목 추가',
    'nav.inbox': '대화', 'nav.settings': '사이트 설정',
    'action.up': '위로', 'action.down': '아래로', 'action.remove': '삭제'
  },
  fr: {
    'login.subtitle': 'Console de support en direct', 'login.username': "Nom d'utilisateur", 'login.password': 'Mot de passe', 'login.submit': 'Connexion',
    'login.captcha': 'Vérification', 'login.captchaPlaceholder': 'Réponse', 'login.captchaRefresh': 'Cliquez pour actualiser',
    'actions.logout': 'Déconnexion', 'actions.claim': 'Prendre', 'actions.close': 'Fermer', 'actions.send': 'Envoyer', 'actions.transfer': 'Transférer',
    'chat.empty': 'Sélectionnez une conversation', 'chat.placeholder': 'Écrivez un message…', 'chat.unassigned': 'En attente d’un agent',
    'chat.assigned': 'Pris en charge par {name}', 'chat.waiting': 'En file · {n} devant', 'chat.closed': 'Conversation terminée',
    'chat.noConversations': 'Aucune conversation', 'chat.visitor': 'Visiteur', 'chat.online': 'en ligne', 'chat.offline': 'hors ligne',
    'chat.selectAgent': 'Transférer à…', 'empty.messages': 'Aucun message',
    'nav.agents': 'Agents', 'nav.queue': 'File', 'search.placeholder': 'Rechercher un visiteur',
    'tabs.mine': 'Mes', 'tabs.active': 'Actives', 'tabs.queued': 'En file', 'tabs.closed': 'Terminées',
    'conv.open': 'Ouverte', 'conv.queued': 'En file', 'conv.closed': 'Fermée',
    'detail.visitorId': 'ID visiteur', 'detail.status': 'Statut', 'detail.agent': 'Agent', 'detail.opened': 'Ouvert', 'detail.lastActive': 'Dernière activité',
    'status.online': 'En ligne', 'status.busy': 'Occupé', 'status.offline': 'Hors ligne',
    'stats.queued': 'File', 'stats.open': 'Actives', 'stats.online': 'En ligne', 'stats.busy': 'Occupés',
    'stats.offline': 'Hors ligne', 'stats.visitors': 'Visiteurs',
    'agent.load': '{n} conversations', 'queue.empty': 'Personne en attente',
    'notice.newMessage': 'Nouveau message de {name}', 'notice.transferred': 'Transféré à {name}',
    'notice.closed': 'Conversation terminée', 'notice.claimed': '{name} pris en charge', 'notice.failed': 'Échec : {msg}',
    'sys.queued': 'Le visiteur a rejoint la file', 'sys.assigned': 'Un agent a rejoint', 'sys.transferred': 'Conversation transférée',
    'sys.closed': 'Conversation terminée', 'sys.agent_offline': 'Agent hors ligne, retour en file',
    'nav.faq': 'Réponses rapides', 'faq.hint': 'Jusqu’à 24 entrées. Laissez « Suite de » vide pour une question de premier niveau ; en la pointant vers une autre ligne, elle n’apparaît qu’après cette réponse.',
    'faq.question': 'Question', 'faq.answer': 'Réponse', 'faq.parent': 'Suite de', 'faq.parentRoot': '— Premier niveau',
    'faq.flowTitle': 'Parcours du visiteur', 'faq.flowHint': 'Le visiteur ne voit qu’une question à la fois, dans cet ordre.', 'faq.flowEmpty': 'Aucune question pour l’instant — ajoutez-en une ci-dessous.',
    'faq.save': 'Enregistrer la configuration', 'faq.add': 'Ajouter une question',
    'settings.title': 'Configuration du site', 'settings.hint': 'Gérez les réponses rapides des visiteurs et la navigation du console au même endroit.',
    'nav.title': 'Navigation du console', 'nav.hint': 'Jusqu’à 8 entrées dans la barre supérieure. Les vues intégrées sont toujours conservées.',
    'nav.label': 'Libellé', 'nav.target': 'Cible', 'nav.add': 'Ajouter une entrée',
    'nav.inbox': 'Boîte de réception', 'nav.settings': 'Configuration',
    'action.up': 'Monter', 'action.down': 'Descendre', 'action.remove': 'Supprimer'
  },
  es: {
    'login.subtitle': 'Consola de soporte en vivo', 'login.username': 'Usuario', 'login.password': 'Contraseña', 'login.submit': 'Entrar',
    'login.captcha': 'Verificación', 'login.captchaPlaceholder': 'Respuesta', 'login.captchaRefresh': 'Clic para actualizar',
    'actions.logout': 'Salir', 'actions.claim': 'Atender', 'actions.close': 'Cerrar', 'actions.send': 'Enviar', 'actions.transfer': 'Transferir',
    'chat.empty': 'Selecciona una conversación', 'chat.placeholder': 'Escribe un mensaje…', 'chat.unassigned': 'Esperando agente',
    'chat.assigned': 'Atendida por {name}', 'chat.waiting': 'En cola · {n} delante', 'chat.closed': 'Conversación cerrada',
    'chat.noConversations': 'Sin conversaciones', 'chat.visitor': 'Visitante', 'chat.online': 'en línea', 'chat.offline': 'desconectado',
    'chat.selectAgent': 'Transferir a…', 'empty.messages': 'Sin mensajes',
    'nav.agents': 'Agentes', 'nav.queue': 'Cola', 'search.placeholder': 'Buscar visitantes',
    'tabs.mine': 'Mías', 'tabs.active': 'Activas', 'tabs.queued': 'En cola', 'tabs.closed': 'Cerradas',
    'conv.open': 'Abierta', 'conv.queued': 'En cola', 'conv.closed': 'Cerrada',
    'detail.visitorId': 'ID visitante', 'detail.status': 'Estado', 'detail.agent': 'Agente', 'detail.opened': 'Abierta', 'detail.lastActive': 'Última actividad',
    'status.online': 'En línea', 'status.busy': 'Ocupado', 'status.offline': 'Desconectado',
    'stats.queued': 'Cola', 'stats.open': 'Activas', 'stats.online': 'En línea', 'stats.busy': 'Ocupados',
    'stats.offline': 'Desconectados', 'stats.visitors': 'Visitantes',
    'agent.load': '{n} chats', 'queue.empty': 'Nadie esperando',
    'notice.newMessage': 'Nuevo mensaje de {name}', 'notice.transferred': 'Transferido a {name}',
    'notice.closed': 'Conversación cerrada', 'notice.claimed': '{name} atendido', 'notice.failed': 'Error: {msg}',
    'sys.queued': 'El visitante entró en la cola', 'sys.assigned': 'Un agente se unió', 'sys.transferred': 'Conversación transferida',
    'sys.closed': 'Conversación cerrada', 'sys.agent_offline': 'Agente desconectado, vuelve a la cola',
    'nav.faq': 'Respuestas rápidas', 'faq.hint': 'Hasta 24 entradas. Deja «Responde a» vacío para una pregunta de nivel superior; si apuntas a otra fila, solo aparecerá tras esa respuesta.',
    'faq.question': 'Pregunta', 'faq.answer': 'Respuesta', 'faq.parent': 'Responde a', 'faq.parentRoot': '— Nivel superior',
    'faq.flowTitle': 'Recorrido del visitante', 'faq.flowHint': 'El visitante ve una sola pregunta a la vez, en este orden.', 'faq.flowEmpty': 'Aún no hay preguntas: añade una abajo.',
    'faq.save': 'Guardar configuración', 'faq.add': 'Añadir pregunta',
    'settings.title': 'Configuración del sitio', 'settings.hint': 'Gestiona las respuestas rápidas y la navegación del panel en un solo lugar.',
    'nav.title': 'Navegación del panel', 'nav.hint': 'Hasta 8 entradas en la barra superior. Las vistas integradas se conservan siempre.',
    'nav.label': 'Etiqueta', 'nav.target': 'Destino', 'nav.add': 'Añadir entrada',
    'nav.inbox': 'Bandeja', 'nav.settings': 'Configuración',
    'action.up': 'Subir', 'action.down': 'Bajar', 'action.remove': 'Eliminar'
  }
};

const STORE_KEYS = { token: 'textai.token', theme: 'textai.theme', locale: 'textai.locale' };
const MAX_FAQS = 24;
const MAX_NAV = 8;
const BUILTIN_VIEWS = ['inbox', 'settings'];

// Rows are identified by a client-side key while editing so a parent link
// survives adding, removing and reordering rows. Ids are only assigned on save.
let faqKeySeq = 0;
const TABS = [
  { id: 'open', key: 'tabs.active' },
  { id: 'mine', key: 'tabs.mine' },
  { id: 'queued', key: 'tabs.queued' },
  { id: 'closed', key: 'tabs.closed' }
];

// Line icons for the left rail, mirroring the iconography of mainstream desks.
const ICONS = {
  inbox: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M22 12h-6l-2 3h-4l-2-3H2"/><path d="M5.45 5.11 2 12v6a2 2 0 0 0 2 2h16a2 2 0 0 0 2-2v-6l-3.45-6.89A2 2 0 0 0 16.76 4H7.24a2 2 0 0 0-1.79 1.11z"/></svg>',
  settings: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 1 1-4 0v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 1 1 0-4h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 1 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 1 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1z"/></svg>',
  link: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71"/><path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71"/></svg>'
};

const CHAT_EMPTY_ICON = '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="M21 11.5a8.38 8.38 0 0 1-.9 3.8 8.5 8.5 0 0 1-7.6 4.7 8.38 8.38 0 0 1-3.8-.9L3 21l1.9-5.7a8.38 8.38 0 0 1-.9-3.8 8.5 8.5 0 0 1 4.7-7.6 8.38 8.38 0 0 1 3.8-.9h.5a8.48 8.48 0 0 1 8 8v.5z"/></svg>';

function navIcon(target) {
  if (target === 'inbox') return ICONS.inbox;
  if (target === 'settings') return ICONS.settings;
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
  current: null,
  messages: [],
  ws: null,
  reconnect: 0,
  unreadTotal: 0,
  titleTimer: null,
  captchaEnabled: false,
  captchaId: ''
};

const el = {};
let refreshTimer = null;

/* ------------------------------------------------------------------ utils */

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
  return window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light';
}

function uid(prefix) {
  return prefix + '_' + Date.now().toString(36) + Math.random().toString(36).slice(2, 8);
}

function initials(name) {
  const clean = (name || '').trim();
  return clean ? clean.slice(0, 1).toUpperCase() : 'V';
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
    if (!res.ok) throw new Error(body.message || res.statusText);
    return body;
  });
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
  buildStatusSelect();
  buildTabs();
  state.locale = I18N[state.locale] ? state.locale : 'en';
  el.localeSelect.value = state.locale;
  applyI18n();
  bindEvents();

  if (state.token) {
    api('/api/v1/auth/me')
      .then((agent) => { state.agent = agent; showApp(); })
      .catch(() => { state.token = ''; localStorage.removeItem(STORE_KEYS.token); showLogin(); });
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
    app: id('app'), meName: id('me-name'), mePresence: id('me-presence'), railAvatar: id('rail-avatar'),
    viewTitle: id('view-title'), stats: id('stats'), topnav: id('topnav'),
    statusSelect: id('status-select'), localeSelect: id('locale-select'),
    themeToggle: id('theme-toggle'), logout: id('logout'),
    layout: id('layout'), settings: id('settings'),
    tabs: id('tabs'), search: id('search'), list: id('list'),
    chatTitle: id('chat-title'), chatSub: id('chat-sub'), chatAvatar: id('chat-avatar'), back: id('back'),
    claim: id('claim'),
    transferSelect: id('transfer-select'), close: id('close'),
    messages: id('messages'), typing: id('typing'), composer: id('composer'), send: id('send'),
    agentList: id('agent-list'), queueList: id('queue-list'), agentCount: id('agent-count'), queueCount: id('queue-count'),
    detailAvatar: id('detail-avatar'), detailName: id('detail-name'), detailSub: id('detail-sub'), detailFields: id('detail-fields'),
    faqRows: id('faq-rows'), navRows: id('nav-rows'), faqAdd: id('faq-add'), navAdd: id('nav-add'),
    faqFlow: id('faq-flow'),
    configSave: id('config-save'),
    toast: id('toast'), listPane: document.querySelector('.list-pane'), chatPane: document.querySelector('.chat-pane')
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

function buildStatusSelect() {
  el.statusSelect.innerHTML = '';
  ['online', 'busy'].forEach((value) => {
    const option = document.createElement('option');
    option.value = value;
    el.statusSelect.appendChild(option);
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

  el.logout.addEventListener('click', () => {
    if (state.ws) state.ws.close();
    state.token = '';
    state.agent = null;
    localStorage.removeItem(STORE_KEYS.token);
    showLogin();
  });

  el.themeToggle.addEventListener('click', () => {
    state.theme = state.theme === 'dark' ? 'light' : 'dark';
    applyTheme();
  });

  el.localeSelect.addEventListener('change', () => {
    state.locale = el.localeSelect.value;
    localStorage.setItem(STORE_KEYS.locale, state.locale);
    applyI18n();
    renderList();
    renderAgents();
    renderChatHead();
  });

  el.statusSelect.addEventListener('change', () => {
    api('/api/v1/agent/status', { method: 'POST', body: JSON.stringify({ status: el.statusSelect.value }) })
      .then((agent) => { state.agent = agent; setPresence(agent.status); })
      .catch((err) => toast(t('notice.failed', { msg: err.message })));
  });

  el.back.addEventListener('click', showListPane);

  el.search.addEventListener('input', debounce(() => {
    state.search = el.search.value.trim();
    loadConversations();
  }, 250));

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

  el.claim.addEventListener('click', () => {
    if (!state.current) return;
    api('/api/v1/agent/conversations/' + state.current.id + '/claim', { method: 'POST' })
      .then((conv) => {
        state.current = conv;
        toast(t('notice.claimed', { name: state.current.visitorName || state.current.visitorId }));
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
  el.configSave.addEventListener('click', saveSiteConfig);
  el.faqRows.addEventListener('click', onRowAction);
  // The flow map is a live preview, so it follows every edit that reshapes it.
  el.faqRows.addEventListener('input', renderFAQFlow);
  el.faqRows.addEventListener('change', (event) => {
    if (event.target.hasAttribute('data-faq-parent')) renderFAQFlow();
  });
  el.navRows.addEventListener('click', onRowAction);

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
  return item.target;
}

// The rail shows operator-configured entries for administrators; a regular
// agent only ever gets the built-in inbox because settings needs the admin API.
function renderTopnav() {
  if (!el.topnav) return;
  el.topnav.innerHTML = '';
  if (!state.agent) return;
  const items = state.agent.role === 'admin' ? navItems() : [{ target: 'inbox' }];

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

function renderViewTitle() {
  if (!el.viewTitle) return;
  el.viewTitle.textContent = state.view === 'settings' ? t('nav.settings') : t('nav.inbox');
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
  el.layout.hidden = view !== 'inbox';
  el.settings.hidden = view !== 'settings';
  renderViewTitle();
  renderTopnav();
  if (view === 'settings') loadSiteConfig();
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
    })
    .catch((err) => toast(t('notice.failed', { msg: err.message })));
}

function saveSiteConfig() {
  api('/api/v1/admin/site-config', {
    method: 'POST',
    body: JSON.stringify({ faqs: collectFAQs(), navigation: collectNav() })
  })
    .then((cfg) => {
      state.siteConfig = cfg;
      fillConfigTables(cfg);
      renderTopnav();
      toast(t('notice.saved'));
    })
    .catch((err) => toast(t('notice.failed', { msg: err.message })));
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

// loadCaptcha refreshes the challenge shown next to the login form. When the
// server reports the captcha as disabled the whole field is hidden.
function loadCaptcha() {
  el.captchaInput.value = '';
  fetch('/api/v1/auth/captcha')
    .then((res) => res.json())
    .then((body) => {
      state.captchaEnabled = !!body.enabled;
      state.captchaId = body.id || '';
      el.captchaField.hidden = !state.captchaEnabled;
      el.captchaInput.required = state.captchaEnabled;
      el.captchaImage.innerHTML = body.image || '';
    })
    .catch(() => {
      state.captchaEnabled = false;
      state.captchaId = '';
      el.captchaField.hidden = true;
    });
}

function login(username, password) {
  el.loginError.hidden = true;
  fetch('/api/v1/auth/login', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({
      username,
      password,
      captchaId: state.captchaId,
      captchaAnswer: el.captchaInput.value.trim()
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
  el.statusSelect.value = state.agent.status === 'busy' ? 'busy' : 'online';
  setPresence(el.statusSelect.value);
  renderViewTitle();
  renderTopnav();
  if (window.innerWidth <= 900) showListPane();
  requestNotificationPermission();
  connect();
  refreshAll();
  if (state.agent.role === 'admin') loadSiteConfig();
  clearInterval(state.pollTimer);
  state.pollTimer = setInterval(refreshAll, 15000);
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
  const ws = new WebSocket(proto + '//' + location.host + '/ws?role=agent&token=' + encodeURIComponent(state.token));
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
    default:
      break;
  }
}

function scheduleRefresh() {
  clearTimeout(refreshTimer);
  refreshTimer = setTimeout(refreshAll, 300);
}

/* -------------------------------------------------------------- data load */

function refreshAll() {
  return Promise.all([loadConversations(), loadAgents(), loadStats(), loadQueue()]).catch(() => {});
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
    item.setAttribute('data-active', state.current && state.current.id === conv.id ? '1' : '0');

    const avatar = document.createElement('div');
    avatar.className = 'avatar';
    avatar.textContent = initials(conv.visitorName || conv.visitorId);

    const grow = document.createElement('div');
    grow.className = 'grow';

    const row1 = document.createElement('div');
    row1.className = 'row1';
    const name = document.createElement('span');
    name.className = 'name';
    name.textContent = conv.visitorName || (t('chat.visitor') + ' ' + String(conv.visitorId).slice(-4));
    const time = document.createElement('span');
    time.className = 'time';
    time.textContent = timeText(conv.lastMessageAt || conv.createdAt);
    row1.append(name, time);

    const preview = document.createElement('div');
    preview.className = 'preview';
    preview.textContent = conv.lastMessage || (conv.agentName ? t('chat.assigned', { name: conv.agentName }) : t('chat.unassigned'));

    grow.append(row1, preview);
    item.append(avatar, grow);

    if (conv.unreadAgent > 0) {
      const badge = document.createElement('span');
      badge.className = 'unread';
      badge.textContent = conv.unreadAgent > 99 ? '99+' : String(conv.unreadAgent);
      item.appendChild(badge);
    }

    item.addEventListener('click', () => selectConversation(conv.id));
    el.list.appendChild(item);
  });
}

function renderAgents() {
  el.agentList.innerHTML = '';
  if (el.agentCount) el.agentCount.textContent = String(state.agents.length);
  state.agents.forEach((agent) => {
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
    el.agentList.appendChild(item);
  });
}

function renderQueue() {
  el.queueList.innerHTML = '';
  if (el.queueCount) el.queueCount.textContent = String(state.queue.length);
  if (!state.queue.length) {
    const empty = document.createElement('div');
    empty.className = 'empty';
    empty.textContent = t('queue.empty');
    el.queueList.appendChild(empty);
    return;
  }
  state.queue.forEach((conv, index) => {
    const item = document.createElement('div');
    item.className = 'queue-item';
    const position = document.createElement('span');
    position.className = 'badge-pill status-queued';
    position.textContent = '#' + (index + 1);
    const name = document.createElement('span');
    name.className = 'qname';
    name.textContent = conv.visitorName || (t('chat.visitor') + ' ' + String(conv.visitorId).slice(-4));
    item.append(position, name);
    item.addEventListener('click', () => selectConversation(conv.id));
    el.queueList.appendChild(item);
  });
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
  el.composer.disabled = true;
  el.send.disabled = true;

  if (!conv) {
    el.chatTitle.textContent = t('chat.empty');
    el.chatSub.textContent = '';
    el.chatAvatar.textContent = 'V';
    renderChatEmpty();
    renderDetail();
    return;
  }

  el.chatAvatar.textContent = initials(conv.visitorName || conv.visitorId);
  el.chatTitle.textContent = conv.visitorName || (t('chat.visitor') + ' ' + String(conv.visitorId).slice(-4));

  const bits = [];
  if (conv.status === 'closed') {
    bits.push(t('chat.closed'));
  } else if (conv.agentName) {
    bits.push(t('chat.assigned', { name: conv.agentName }));
  } else {
    const position = state.queue.findIndex((item) => item.id === conv.id);
    bits.push(position >= 0 ? t('chat.waiting', { n: position }) : t('chat.unassigned'));
  }
  bits.push('ID ' + conv.id.slice(-6));
  el.chatSub.textContent = bits.join(' · ');

  renderDetail();
  if (conv.status === 'closed') return;

  el.composer.disabled = false;
  el.send.disabled = false;
  if (!conv.agentId) el.claim.hidden = false;
  el.close.hidden = false;
  el.transferSelect.hidden = false;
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
    return;
  }

  el.detailAvatar.textContent = initials(conv.visitorName || conv.visitorId);
  el.detailName.textContent = conv.visitorName || (t('chat.visitor') + ' ' + String(conv.visitorId).slice(-4));
  el.detailSub.textContent = t('chat.visitor') + ' · ' + String(conv.visitorId).slice(-8);

  const rows = [
    [t('detail.visitorId'), conv.visitorId],
    [t('detail.status'), t('conv.' + conv.status)],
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
  bubble.textContent = message.content;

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
  row.appendChild(wrap);
  el.messages.appendChild(row);
  if (live) scrollToEnd();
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

/* ---------------------------------------------------------------- actions */

function selectConversation(id) {
  api('/api/v1/agent/conversations/' + id + '/messages?limit=80')
    .then((body) => {
      state.current = state.conversations.find((c) => c.id === id) || { id, status: 'open', visitorId: id };
      state.messages = body.messages || [];
      renderMessages();
      renderChatHead();
      markRead();
      if (window.innerWidth <= 900) {
        showChatPane();
      }
    })
    .catch((err) => toast(t('notice.failed', { msg: err.message })));
}

function markRead() {
  if (!state.current) return;
  api('/api/v1/agent/conversations/' + state.current.id + '/read', { method: 'POST' }).catch(() => {});
  if (state.current.unreadAgent) {
    state.current.unreadAgent = 0;
    renderList();
    loadStats();
  }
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
    content: text,
    contentType: 'text',
    status: 'sending',
    senderName: state.agent.displayName,
    createdAt: new Date().toISOString()
  }, true);

  send('message.send', { tempId: tempId, conversationId: state.current.id, content: text, contentType: 'text' });
}

function confirmMessage(ack) {
  const row = findRow(ack.tempId);
  if (!row || !ack.message) return;
  row.dataset.id = ack.message.id;
  row.removeAttribute('data-client-msg-id');
  setTick(row.querySelector('.msg-meta'), ack.message.status);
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
    appendMessage(message, true);
    if (!document.hidden) markRead();
  } else if (message.senderType === 'visitor') {
    notify(message);
  }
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
  const name = (conv && conv.visitorName) || t('chat.visitor');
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

boot();
