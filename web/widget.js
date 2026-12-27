/*!
 * TextAI visitor SDK - a dependency-free embeddable live-chat widget.
 *
 * Usage (one line on any website):
 *   <script src="https://YOUR_HOST/widget.js?v=20261219a" data-site="demo-site" async></script>
 *
 * The widget renders inside a Shadow DOM so the host page styles can never
 * leak in or out. Everything (markup, styles, translations) ships in this file.
 */
(function () {
  'use strict';

  if (window.TextAI && window.TextAI.__ready) return;

  var LOCALES = {
    'zh-CN': {
      title: '在线客服', subtitle: '通常几分钟内回复',
      welcomeTitle: '欢迎回来！', welcomePrompt: '需要继续之前的咨询吗？', welcomeStart: '开始聊天', assistant: '在线客服',
      greeting: '你好，有什么可以帮您？',
      launcher: '在线客服', send: '发送', placeholder: '请输入消息…', connecting: '连接中…',
      online: '客服在线', offline: '客服离线', you: '我', agent: '客服',
      queue: '正在为你接入客服，前方还有 {n} 人',
      joined: '{name} 已接入会话', transferred: '{name} 为你服务',
      closed: '会话已结束', agentOffline: '客服已离线，我们会尽快回复你',
      queueTimeout: '排队超时，本次会话已自动结束',
      idleTimeout: '会话长时间无响应，已自动结束',
      queued: '已进入排队，请稍候', paused: '当前暂停接待，请稍后再试', newSession: '开始新会话', retry: '重连中…',
      quickTitle: '常见问题', talkToHuman: '转人工客服', restartFAQ: '重新开始', humanRequestMessage: '我想转人工客服。', recall: '撤回',
      attach: '发送图片', image: '[图片]', errImageType: '仅支持 PNG / JPG 图片', errImageSize: '图片需小于 10MB', errImageSend: '图片发送失败，请重试',
      rateTitle: '本次服务满意吗？', rateHint: '您的评价能帮助我们做得更好', rateComment: '补充说明（选填）', rateSubmit: '提交评价', rateThanks: '感谢您的评价！',
      leadTitle: '开始咨询', leadIntro: '留下联系方式，顾问会尽快与您联系', leadSubmit: '提交并开始咨询', leadSkip: '跳过', leadRequired: '请填写必填项，并至少留下邮箱或手机号', leadError: '提交失败，请稍后重试'
    },
    'zh-TW': {
      title: '線上客服', subtitle: '通常幾分鐘內回覆',
      welcomeTitle: '歡迎回來！', welcomePrompt: '需要繼續之前的諮詢嗎？', welcomeStart: '開始聊天', assistant: '線上客服',
      greeting: '你好，有什麼可以幫您？',
      launcher: '線上客服', send: '傳送', placeholder: '請輸入訊息…', connecting: '連線中…',
      online: '客服在線', offline: '客服離線', you: '我', agent: '客服',
      queue: '正在為你接入客服，前方還有 {n} 人',
      joined: '{name} 已接入會話', transferred: '由 {name} 為你服務',
      closed: '會話已結束', agentOffline: '客服已離線，我們會盡快回覆你',
      queueTimeout: '排隊逾時，本次會話已自動結束',
      idleTimeout: '會話長時間無回應，已自動結束',
      queued: '已進入排隊，請稍候', paused: '目前暫停接待，請稍後再試', newSession: '開始新會話', retry: '重新連線中…',
      quickTitle: '常見問題', talkToHuman: '轉人工客服', restartFAQ: '重新開始', humanRequestMessage: '我想轉真人客服。', recall: '收回',
      attach: '傳送圖片', image: '[圖片]', errImageType: '僅支援 PNG / JPG 圖片', errImageSize: '圖片需小於 10MB', errImageSend: '圖片傳送失敗，請重試',
      rateTitle: '本次服務滿意嗎？', rateHint: '您的評價能幫助我們做得更好', rateComment: '補充說明（選填）', rateSubmit: '提交評價', rateThanks: '感謝您的評價！',
      leadTitle: '開始諮詢', leadIntro: '留下聯絡方式，顧問會盡快與您聯繫', leadSubmit: '提交並開始諮詢', leadSkip: '略過', leadRequired: '請填寫必填欄位，並至少留下信箱或手機號碼', leadError: '提交失敗，請稍後重試'
    },
    en: {
      title: 'Live support', subtitle: 'Usually replies in a few minutes',
      welcomeTitle: 'Welcome back!', welcomePrompt: 'Continue your previous conversation?', welcomeStart: 'Start chatting', assistant: 'Live support',
      greeting: 'Hi! How can we help you?',
      launcher: 'Live chat', send: 'Send', placeholder: 'Type a message…', connecting: 'Connecting…',
      online: 'Agent online', offline: 'Agent offline', you: 'You', agent: 'Agent',
      queue: 'Connecting you to an agent — {n} ahead',
      joined: '{name} joined the conversation', transferred: '{name} is helping you',
      closed: 'Conversation ended', agentOffline: 'The agent went offline — we will reply soon',
      queueTimeout: 'This conversation ended automatically after a long wait',
      idleTimeout: 'This conversation ended automatically after being idle',
      queued: 'You are in the queue, please wait', paused: 'New chats are paused — please try again later', newSession: 'Start a new conversation', retry: 'Reconnecting…',
      quickTitle: 'FAQ', talkToHuman: 'Talk to a human', restartFAQ: 'Start over', humanRequestMessage: 'I would like to talk to a human agent.', recall: 'Recall',
      attach: 'Send an image', image: '[Image]', errImageType: 'Only PNG / JPG images are supported', errImageSize: 'The image must be under 10MB', errImageSend: 'Could not send the image, please try again',
      rateTitle: 'How was this conversation?', rateHint: 'Your feedback helps us improve', rateComment: 'Add a comment (optional)', rateSubmit: 'Submit', rateThanks: 'Thanks for your feedback!',
      leadTitle: 'Get started', leadIntro: 'Leave your details and an advisor will reach out', leadSubmit: 'Submit and start', leadSkip: 'Skip', leadRequired: 'Please fill the required fields and leave an email or phone number', leadError: 'Submission failed, please try again later'
    },
    ja: {
      title: 'サポート', subtitle: '通常数分以内に返信します',
      welcomeTitle: 'おかえりなさい！', welcomePrompt: '前回の続きからお手伝いしましょうか？', welcomeStart: 'チャットを始める', assistant: 'サポート',
      greeting: 'こんにちは。ご用件をお聞かせください。',
      launcher: 'チャット', send: '送信', placeholder: 'メッセージを入力…', connecting: '接続中…',
      online: '担当者オンライン', offline: '担当者オフライン', you: 'あなた', agent: '担当',
      queue: '担当者に接続しています（先に {n} 名）',
      joined: '{name} が参加しました', transferred: '{name} が対応します',
      closed: 'このチャットは終了しました', agentOffline: '担当者がオフラインです。後ほど返信します',
      queueTimeout: '待機が長すぎたため、このチャットは自動的に終了しました',
      idleTimeout: '応答が一定時間なかったため、このチャットは自動的に終了しました',
      queued: '順番待ちです', paused: '現在新規の受付を停止しています。しばらくしてからお試しください', newSession: '新しいチャット', retry: '再接続中…',
      quickTitle: 'よくある質問', talkToHuman: '担当者につなぐ', restartFAQ: '最初から', humanRequestMessage: '担当者と話したいです。', recall: '取り消し',
      attach: '画像を送信', image: '[画像]', errImageType: 'PNG / JPG のみ対応しています', errImageSize: '画像は 10MB 未満にしてください', errImageSend: '画像の送信に失敗しました。もう一度お試しください',
      rateTitle: '今回の対応はいかがでしたか？', rateHint: 'ご意見はサービス向上に役立ちます', rateComment: 'ご意見（任意）', rateSubmit: '送信', rateThanks: 'ご評価ありがとうございます！',
      leadTitle: 'ご相談を開始', leadIntro: 'ご連絡先をご記入いただければ、担当者よりご連絡します', leadSubmit: '送信して開始', leadSkip: 'スキップ', leadRequired: '必須項目とメールまたは電話番号をご記入ください', leadError: '送信に失敗しました。後でもう一度お試しください'
    },
    ko: {
      title: '고객 지원', subtitle: '보통 몇 분 안에 답변드립니다',
      welcomeTitle: '다시 오신 것을 환영합니다!', welcomePrompt: '이전 상담을 이어서 도와드릴까요?', welcomeStart: '채팅하기', assistant: '상담 채팅',
      greeting: '안녕하세요! 무엇을 도와드릴까요?',
      launcher: '상담 채팅', send: '보내기', placeholder: '메시지를 입력하세요…', connecting: '연결 중…',
      online: '상담원 온라인', offline: '상담원 오프라인', you: '나', agent: '상담원',
      queue: '상담원 연결 중 (앞에 {n}명)',
      joined: '{name} 님이 참여했습니다', transferred: '{name} 님이 응대합니다',
      closed: '상담이 종료되었습니다', agentOffline: '상담원이 오프라인입니다. 곧 답변드립니다',
      queueTimeout: '대기 시간이 길어 이 상담이 자동으로 종료되었습니다',
      idleTimeout: '일정 시간 응답이 없어 이 상담이 자동으로 종료되었습니다',
      queued: '대기 중입니다', paused: '현재 신규 상담을 일시 중지했습니다. 잠시 후 다시 시도해 주세요', newSession: '새 상담 시작', retry: '다시 연결 중…',
      quickTitle: '자주 묻는 질문', talkToHuman: '상담원 연결', restartFAQ: '처음부터', humanRequestMessage: '상담원과 직접 이야기하고 싶어요.', recall: '회수',
      attach: '이미지 보내기', image: '[이미지]', errImageType: 'PNG / JPG 이미지만 지원합니다', errImageSize: '이미지는 10MB 미만이어야 합니다', errImageSend: '이미지 전송에 실패했습니다. 다시 시도해 주세요',
      rateTitle: '이번 상담은 어떠셨나요?', rateHint: '의견은 서비스 개선에 도움이 됩니다', rateComment: '의견 (선택)', rateSubmit: '제출', rateThanks: '평가해 주셔서 감사합니다!',
      leadTitle: '상담 시작', leadIntro: '연락처를 남겨주시면 담당자가 곧 연락드립니다', leadSubmit: '제출하고 시작', leadSkip: '건너뛰기', leadRequired: '필수 항목과 이메일 또는 전화번호를 입력해 주세요', leadError: '제출에 실패했습니다. 잠시 후 다시 시도해 주세요'
    },
    fr: {
      title: 'Assistance', subtitle: 'Nous répondons en quelques minutes',
      welcomeTitle: 'Bon retour !', welcomePrompt: 'Besoin de reprendre là où vous en étiez ?', welcomeStart: 'Discutons', assistant: 'Assistance',
      greeting: 'Bonjour ! Comment puis-je vous aider ?',
      launcher: 'Chat', send: 'Envoyer', placeholder: 'Écrivez un message…', connecting: 'Connexion…',
      online: 'Agent en ligne', offline: 'Agent hors ligne', you: 'Vous', agent: 'Agent',
      queue: 'Mise en relation — {n} devant vous',
      joined: '{name} a rejoint la discussion', transferred: '{name} vous répond',
      closed: 'Cette conversation est terminée', agentOffline: "L'agent est hors ligne, nous répondrons bientôt",
      queueTimeout: "Cette conversation s'est terminée automatiquement après une attente trop longue",
      idleTimeout: "Cette conversation s'est terminée automatiquement après une inactivité prolongée",
      queued: 'Vous êtes dans la file', paused: 'La réception des nouvelles discussions est en pause — réessayez plus tard', newSession: 'Nouvelle discussion', retry: 'Reconnexion…',
      quickTitle: 'Questions fréquentes', talkToHuman: 'Parler à un agent', restartFAQ: 'Recommencer', humanRequestMessage: 'Je souhaite parler à un agent humain.', recall: 'Retirer',
      attach: 'Envoyer une image', image: '[Image]', errImageType: 'Seules les images PNG / JPG sont acceptées', errImageSize: "L'image doit faire moins de 10 Mo", errImageSend: "L'envoi de l'image a échoué, veuillez réessayer",
      rateTitle: 'Comment s\u2019est passé cet échange ?', rateHint: 'Votre avis nous aide à progresser', rateComment: 'Un commentaire (facultatif)', rateSubmit: 'Envoyer', rateThanks: 'Merci pour votre retour !',
      leadTitle: 'Commençons', leadIntro: 'Laissez vos coordonnées et un conseiller vous recontactera', leadSubmit: 'Envoyer et démarrer', leadSkip: 'Ignorer', leadRequired: 'Veuillez remplir les champs obligatoires et laisser un e-mail ou un téléphone', leadError: "L'envoi a échoué, veuillez réessayer plus tard"
    },
    es: {
      title: 'Soporte', subtitle: 'Normalmente respondemos en minutos',
      welcomeTitle: '¡Te damos la bienvenida!', welcomePrompt: '¿Quieres continuar donde lo dejaste?', welcomeStart: 'Hablemos', assistant: 'Soporte',
      greeting: '¡Hola! ¿En qué puedo ayudarte?',
      launcher: 'Chat', send: 'Enviar', placeholder: 'Escribe un mensaje…', connecting: 'Conectando…',
      online: 'Agente en línea', offline: 'Agente desconectado', you: 'Tú', agent: 'Agente',
      queue: 'Conectándote con un agente — {n} delante',
      joined: '{name} se ha unido al chat', transferred: '{name} te atiende ahora',
      closed: 'Esta conversación ha finalizado', agentOffline: 'El agente se desconectó, responderemos pronto',
      queueTimeout: 'Esta conversación finalizó automáticamente tras esperar demasiado',
      idleTimeout: 'Esta conversación finalizó automáticamente tras un periodo de inactividad',
      queued: 'Estás en la cola', paused: 'La recepción de nuevos chats está en pausa: inténtalo más tarde', newSession: 'Nueva conversación', retry: 'Reconectando…',
      quickTitle: 'Preguntas frecuentes', talkToHuman: 'Hablar con una persona', restartFAQ: 'Empezar de nuevo', humanRequestMessage: 'Quiero hablar con un agente humano.', recall: 'Retirar',
      attach: 'Enviar una imagen', image: '[Imagen]', errImageType: 'Solo se admiten imágenes PNG / JPG', errImageSize: 'La imagen debe pesar menos de 10 MB', errImageSend: 'No se pudo enviar la imagen, inténtalo de nuevo',
      rateTitle: '¿Cómo fue esta conversación?', rateHint: 'Tu opinión nos ayuda a mejorar', rateComment: 'Añade un comentario (opcional)', rateSubmit: 'Enviar', rateThanks: '¡Gracias por tu valoración!',
      leadTitle: 'Empecemos', leadIntro: 'Déjanos tus datos y un asesor te contactará', leadSubmit: 'Enviar y empezar', leadSkip: 'Omitir', leadRequired: 'Completa los campos obligatorios y deja un correo o teléfono', leadError: 'No se pudo enviar, inténtalo más tarde'
    }
  };

  var STYLE = `
    :host { all: initial; }
    * { box-sizing: border-box; }
    /* Wire Transcript: the panel reads as a teletype transcript on ruled paper.
       Brand ink + gold only; gold never carries body text (2.1:1 on light). */
    .root {
      --ink: #0b0b0c;
      --gold: #d4af37;
      --paper: #f7f7f5;
      --rule: #e6e6e2;
      --muted: #6f6f72;
      --bone: #f0f0ee;
      --warn: #f5a524;
      --alert: #d946ef;
      --bg: var(--paper);
      --fg: var(--ink);
      --line: var(--rule);
      --bubble-in: var(--bone);
      --bubble-out: var(--ink);
      --primary: var(--ink);
      --accent: var(--gold);
      --shadow: 10px 12px 0 rgba(11, 11, 12, .06);
      --mono: ui-monospace, SFMono-Regular, "SF Mono", Menlo, Consolas, monospace;
      --sans: -apple-system, BlinkMacSystemFont, "Segoe UI", "PingFang SC", "Hiragino Sans", "Microsoft YaHei", sans-serif;
      position: fixed;
      right: 20px;
      bottom: 20px;
      z-index: 2147483000;
      font-family: var(--sans);
      font-size: 14px;
      line-height: 1.5;
      color: var(--fg);
      /* Stop iOS from inflating type (and thus the sheet) on orientation change. */
      -webkit-text-size-adjust: 100%;
      text-size-adjust: 100%;
    }
    /* Dark is the same transcript inverted: warm white type on charcoal. */
    .root[data-theme="dark"] {
      --ink: #e8e9ea;
      --paper: #0b0c0e;
      --rule: #1c1f24;
      --muted: #8b8f96;
      --bone: #171a1e;
      --shadow: 0 18px 40px rgba(0, 0, 0, .5);
    }
    .root[data-position="left"] { left: max(12px, env(safe-area-inset-left)); right: auto; }
    /* Two launcher skins are offered to embedding sites. "bubble" (the default)
       keeps only the square button so the widget takes minimal screen space on
       mobile apps and in-app webviews; "bar" adds the full-width entry bar. */
    .root[data-style="bubble"] .launcher-shell { display: none; }
    .launcher-wrap {
      display: flex; align-items: center; gap: 8px;
      transition: opacity .18s ease, transform .18s ease;
    }
    .root[data-open="1"] .launcher-wrap {
      opacity: 0; transform: translateY(8px); pointer-events: none;
    }
    .launcher-shell {
      width: 280px; height: 56px; border-radius: 3px;
      background: var(--ink); color: var(--paper);
      border: none; cursor: pointer;
      display: flex; align-items: center; justify-content: space-between;
      padding: 0 10px 0 16px;
      text-align: left;
    }
    .launcher-shell:hover { transform: translateY(-1px); }
    .launcher-text {
      display: block;
      font-family: var(--mono); font-size: 12px; line-height: 1;
      letter-spacing: .18em; text-transform: uppercase;
      white-space: nowrap; overflow: hidden; text-overflow: ellipsis;
      max-width: 190px; opacity: .78;
    }
    .launcher-send {
      width: 32px; height: 32px; border-radius: 2px;
      flex: 0 0 auto; display: inline-flex; align-items: center; justify-content: center;
      border: 1px solid rgba(127, 127, 127, .45); color: inherit;
    }
    .launcher-send svg { width: 18px; height: 18px; }
    .launcher {
      width: 56px; height: 56px; border-radius: 3px;
      background: var(--ink);
      color: var(--paper); border: none; cursor: pointer;
      display: flex; align-items: center; justify-content: center;
      box-shadow: var(--shadow), inset 0 -3px 0 var(--gold);
      transition: transform .18s ease;
      position: relative; flex: 0 0 auto;
    }
    .launcher:hover { transform: translateY(-2px); }
    .launcher svg { width: 24px; height: 24px; }
    /* The unread count floats clear of the glyph corner, ringed by the paper so
       it reads on top of the ink entry. */
    .badge {
      position: absolute; top: -7px; right: -7px; min-width: 20px; height: 20px;
      border-radius: 2px; background: var(--alert); color: #fff; font-size: 12px;
      display: none; align-items: center; justify-content: center; padding: 0 4px;
      font-weight: 600; font-variant-numeric: tabular-nums;
      box-shadow: 0 0 0 2px var(--paper);
    }
    .badge[data-show="1"] { display: flex; }
    .panel {
      position: absolute; bottom: 72px; right: 0; width: 400px; height: 560px;
      /* Never let the sheet grow past the top of a short/landscape viewport:
         the launcher sits 20px from the bottom and this panel 72px above it, so
         reserve that plus a 12px breathing gap. 100dvh keeps mobile browsers'
         dynamic toolbars from clipping the header. The plain 100vh line is the
         fallback for engines without dvh support. */
      max-height: calc(100vh - 104px);
      max-height: calc(100dvh - 104px);
      background: var(--paper); border-radius: 3px;
      border: 1px solid var(--ink); box-shadow: var(--shadow);
      display: none; flex-direction: column; overflow: hidden;
    }
    .root[data-position="left"] .panel { left: 0; right: auto; }
    .panel[data-open="1"] { display: flex; animation: pop .18s ease; }
    @keyframes pop { from { opacity: 0; transform: translateY(8px); } to { opacity: 1; transform: none; } }

    /* ---- welcome state ---- */
    .welcome-head { display: none; }
    .welcome-view { display: none; }
    .panel[data-view="welcome"] { background: var(--paper); border-color: var(--ink); }
    .panel[data-view="welcome"] .head,
    .panel[data-view="welcome"] .body,
    .panel[data-view="welcome"] .typing,
    .panel[data-view="welcome"] .rating { display: none; }
    .panel[data-view="welcome"] .welcome-view { display: flex; }
    /* ---- lead capture (pre-chat form) ---- */
    .lead-view { display: none; }
    .panel[data-view="lead"] { background: var(--paper); border-color: var(--ink); }
    .panel[data-view="lead"] .body,
    .panel[data-view="lead"] .typing,
    .panel[data-view="lead"] .quick,
    .panel[data-view="lead"] .rating,
    .panel[data-view="lead"] .foot,
    .panel[data-view="lead"] .welcome-view { display: none; }
    .panel[data-view="lead"] .lead-view { display: flex; }
    .lead-view {
      flex: 1 1 auto; min-height: 0; overflow-y: auto;
      flex-direction: column; gap: 12px;
      padding: 24px 22px; color: var(--ink); background: var(--paper);
    }
    .lead-title { font-family: var(--mono); font-size: 15px; letter-spacing: .04em; font-weight: 600; }
    .lead-intro { font-size: 13px; color: var(--muted); }
    .lead-fields { display: flex; flex-direction: column; gap: 10px; }
    .lead-field { display: flex; flex-direction: column; gap: 4px; }
    .lead-label { font-family: var(--mono); font-size: 11px; letter-spacing: .12em; text-transform: uppercase; color: var(--muted); }
    .lead-req { color: var(--alert); margin-left: 3px; }
    .lead-input {
      width: 100%; padding: 9px 11px; border: 1px solid var(--rule); border-radius: 3px;
      background: var(--bg); color: var(--fg); font: inherit; outline: none;
    }
    .lead-input:focus { border-color: var(--ink); }
    .lead-error { display: none; font-size: 12px; color: var(--alert); }
    .lead-error[data-show="1"] { display: block; }
    .lead-actions { display: flex; align-items: center; gap: 12px; margin-top: auto; }
    .lead-submit {
      flex: 1 1 auto; height: 42px; border: none; border-radius: 3px;
      background: var(--ink); color: var(--paper); font: inherit; cursor: pointer;
    }
    .lead-submit:disabled { opacity: .6; cursor: default; }
    .lead-skip { background: none; border: none; color: var(--muted); font: inherit; cursor: pointer; text-decoration: underline; }
    .panel[data-view="welcome"] .welcome-head {
      display: flex; align-items: center; gap: 10px;
      min-height: 46px; padding: 0 14px;
      border-bottom: 1px solid var(--ink); color: var(--ink);
    }
    .welcome-brand {
      font-family: var(--mono); font-size: 12px; letter-spacing: .2em;
      font-weight: 600; text-transform: uppercase; color: var(--ink);
      min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap;
    }
    .welcome-head .close { margin-left: auto; }
    .welcome-view {
      flex: 1 1 auto; min-height: 0; display: none; flex-direction: column;
      padding: 34px 22px 0; color: var(--ink); background: var(--paper);
    }
    /* The headline sits on the one gold rule in this block; the prompt follows as
       a plain mono line so it never reads as an input. */
    .welcome-hero {
      display: block; padding: 0 0 14px;
      border: 0; border-bottom: 3px solid var(--gold); background: none;
    }
    .welcome-title {
      max-width: 16ch; margin: 0; font-size: 34px;
      line-height: 1.04; letter-spacing: -.035em; font-weight: 650; color: var(--ink);
    }
    .welcome-prompt {
      margin-top: 16px; padding: 0;
      font-family: var(--mono); font-size: 14px; line-height: 1.5;
      letter-spacing: .01em; color: var(--muted);
    }
    .welcome-start {
      margin: auto 0 22px; min-height: 48px; flex: 0 0 auto;
      border: 1px solid var(--ink); border-radius: 2px;
      background: var(--ink); color: var(--paper);
      font-family: var(--mono); font-size: 12px; font-weight: 600;
      letter-spacing: .18em; text-transform: uppercase;
      text-align: left; padding: 15px 18px; cursor: pointer;
    }
    .welcome-start:hover { background: var(--paper); color: var(--ink); }

    /* ---- ruled masthead (chat state) ---- */
    .head {
      display: flex; align-items: center; gap: 10px;
      min-height: 46px; padding: 0 14px;
      border-bottom: 1px solid var(--ink);
      background: var(--paper); color: var(--ink);
      padding-top: max(0px, env(safe-area-inset-top));
    }
    .mk { width: 11px; height: 11px; background: var(--ink); position: relative; flex: 0 0 auto; }
    .mk::before, .mk::after { content: ""; position: absolute; left: 2px; right: 2px; height: 1.5px; background: var(--gold); }
    .mk::before { top: 3px; }
    .mk::after { top: 6px; }
    .head .grow { flex: 1; min-width: 0; display: flex; align-items: center; gap: 10px; }
    .head .title {
      font-family: var(--mono); font-size: 12px; font-weight: 600;
      letter-spacing: .2em; text-transform: uppercase; white-space: nowrap;
      min-width: 0; overflow: hidden; text-overflow: ellipsis;
    }
    .head .sub {
      margin-left: auto; min-width: 0; display: flex; align-items: center; gap: 7px;
      font-family: var(--mono); font-size: 12px; letter-spacing: .16em;
      text-transform: uppercase; color: var(--muted);
    }
    .head .status { white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
    .dot { width: 6px; height: 6px; border-radius: 50%; background: var(--gold); display: inline-block; flex: 0 0 auto; }
    .dot[data-online="0"] { background: var(--warn); }
    .close {
      width: 36px; height: 36px; border-radius: 9999px;
      display: grid; place-items: center; padding: 0;
      border: 0; color: var(--ink); background: var(--rule);
      cursor: pointer; font-size: 20px; line-height: 1; flex: 0 0 auto;
      transition: background .15s ease;
    }
    .close:hover { background: var(--ink); color: var(--paper); }

    /* ---- transcript thread ---- */
    .body { flex: 1; overflow-y: auto; padding: 0; display: flex; flex-direction: column; gap: 0; background: var(--paper); }
    .sys {
      align-self: stretch; display: flex; align-items: center; gap: 10px;
      padding: 14px 16px 8px; font-family: var(--mono); font-size: 12px;
      letter-spacing: .2em; text-transform: uppercase; color: var(--muted);
      background: none; border-radius: 0; text-align: center; max-width: none;
    }
    .sys::before, .sys::after { content: ""; height: 1px; background: var(--rule); flex: 1; }
    /* Each message is a bubble pinned to one side of the thread: the agent
       writes on the left, the visitor answers on the right, so the two voices
       stay apart on a phone as clearly as on a desktop. The sender label and
       clock ride beneath the bubble as a quiet caption. */
    .row {
      display: flex; flex-direction: column; gap: 3px;
      padding: 6px 16px; position: relative;
    }
    .row[data-who="agent"] { align-items: flex-start; }
    .row[data-who="visitor"] { align-items: flex-end; }
    .row .txt {
      position: relative; order: 1; max-width: min(78%, 320px); min-width: 0;
      display: flex; flex-direction: column;
      color: var(--ink); overflow-wrap: anywhere; text-align: left;
    }
    .row[data-who="agent"] .txt { align-items: flex-start; }
    .row[data-who="visitor"] .txt { align-items: flex-end; }
    .bubble {
      max-width: 100%; padding: 8px 12px; border-radius: 6px;
      font-size: 14px; line-height: 1.5; letter-spacing: -.005em;
      color: var(--ink); background: var(--bone);
      border: 1px solid var(--rule); border-left: 2px solid var(--gold);
      white-space: pre-wrap; overflow-wrap: anywhere;
    }
    /* The agent writes in ink-on-bone; the visitor answers reversed, so the two
       sides read apart at a glance. */
    .row[data-who="visitor"] .bubble {
      color: var(--paper); background: var(--bubble-out);
      border-color: var(--bubble-out); border-left: 1px solid var(--bubble-out);
      border-right: 2px solid var(--gold);
    }
    .bubble.is-image { padding: 4px; }
    .bubble.is-image img {
      display: block; max-width: 240px; width: 100%; height: auto;
      border-radius: 4px; background: var(--bone);
    }
    .row .txt .id { font-family: var(--mono); font-variant-numeric: tabular-nums; }
    .row .gut {
      order: 2; display: flex; gap: 6px; align-items: baseline;
      font-family: var(--mono); font-size: 11px; line-height: 1.4; color: var(--muted);
    }
    .row .gut .who { font-weight: 600; letter-spacing: .06em; text-transform: uppercase; color: var(--muted); }
    .row .gut .clock { font-variant-numeric: tabular-nums; }
    .meta {
      font-family: var(--mono); font-size: 11px; color: var(--muted);
      margin-top: 3px; display: flex; gap: 6px; align-items: center; justify-content: flex-start;
      font-variant-numeric: tabular-nums;
    }
    .row[data-who="visitor"] .meta { justify-content: flex-end; }
    /* The recall control floats just outside the bubble, on its inner edge, and
       stays hidden until the row is hovered or the control is focused so the
       thread keeps its calm, uncluttered feel. */
    .msg-recall {
      position: absolute; top: 10px; right: 100%; margin-right: 6px;
      padding: 3px 7px; border-radius: 2px; border: 1px solid var(--rule);
      background: var(--paper); color: var(--muted); font-family: var(--mono); font-size: 11px; white-space: nowrap;
      cursor: pointer; opacity: 0; transition: opacity .12s ease, color .12s ease, border-color .12s ease;
    }
    .row:hover .msg-recall, .msg-recall:focus-visible { opacity: 1; }
    .msg-recall:hover { color: var(--ink); border-color: var(--ink); }
    @media (hover: none) { .msg-recall { opacity: 1; } }
    /* The agent's "typing" line is the agent's bubble waiting to be filled: a
       soft bubble on the left with the gold cursor that runs through this
       design. */
    .typing { display: none; }
    .typing[data-show="1"] {
      display: flex; flex-direction: column; gap: 3px; align-items: flex-start;
      padding: 6px 16px;
    }
    .typing .typing-gut {
      order: 2;
      font-family: var(--mono); font-size: 11px; font-weight: 600; line-height: 1.4;
      letter-spacing: .06em; text-transform: uppercase; color: var(--muted);
    }
    .typing .typing-line {
      order: 1; padding: 8px 12px; border-radius: 6px;
      background: var(--bone); border: 1px solid var(--rule); border-left: 2px solid var(--gold);
      font-family: var(--mono); font-size: 12px; line-height: 1.5;
      letter-spacing: .2em; color: var(--muted);
    }
    .typing .typing-line::after {
      content: ""; display: inline-block; width: 7px; height: 13px; margin-left: 7px;
      vertical-align: -2px; background: var(--gold); animation: blink 1.05s steps(1) infinite;
    }
    @keyframes blink { 0%, 50% { opacity: 1; } 50.01%, 100% { opacity: 0; } }

    /* ---- quick answers read as further transcript rows ---- */
    .quick {
      padding: 0; display: none; flex-direction: column; gap: 0;
      border-top: 1px solid var(--rule);
    }
    .quick[data-show="1"] { display: flex; }
    .quick-title {
      font-family: var(--mono); font-size: 12px; letter-spacing: .2em; text-transform: uppercase;
      color: var(--muted); padding: 12px 16px 2px; text-align: left;
    }
    .quick-list {
      display: flex; flex-direction: column; flex-wrap: nowrap; justify-content: flex-start;
      gap: 0; padding: 0 16px 8px; max-height: 168px; overflow-y: auto;
    }
    .quick-btn {
      border: 0; border-top: 1px solid var(--rule); border-radius: 0;
      background: transparent; color: var(--ink);
      padding: 11px 0; font-size: 14px; line-height: 1.3; cursor: pointer;
      text-align: left; max-width: 100%;
    }
    .quick-btn:hover { color: var(--ink); text-decoration: underline; text-decoration-color: var(--gold); text-underline-offset: 3px; }
    .quick-btn[data-kind="restart"] { color: var(--muted); }
    .quick-btn[data-kind="human"] {
      text-decoration: underline; text-decoration-color: var(--gold);
      text-decoration-thickness: 2px; text-underline-offset: 3px;
    }

    /* ---- satisfaction (CSAT) ---- */
    .rating {
      padding: 14px 16px 16px; border-top: 1px solid var(--ink);
      background: var(--bone); display: none; flex-direction: column; gap: 8px;
    }
    .rating[data-show="1"] { display: flex; }
    .rating-title { font-family: var(--mono); font-size: 12px; font-weight: 600; letter-spacing: .1em; text-transform: uppercase; color: var(--ink); }
    .rating-hint { font-size: 12px; color: var(--muted); }
    .rating-stars { display: flex; gap: 6px; }
    .rating-stars button {
      border: none; background: none; cursor: pointer;
      font-size: 26px; line-height: 1; padding: 0 2px; color: var(--rule);
      transition: color .12s ease, transform .12s ease;
    }
    .rating-stars button[data-active="1"] { color: var(--gold); }
    .rating-stars button:hover { transform: translateY(-2px); }
    .rating-comment {
      width: 100%; resize: vertical; min-height: 54px;
      border: 1px solid var(--rule); border-radius: 2px; padding: 8px 10px;
      font: inherit; font-size: 14px; color: var(--ink); background: var(--paper);
    }
    .rating-comment:focus { outline: none; border-color: var(--ink); }
    .rating-submit {
      align-self: flex-end; border: 1px solid var(--ink); border-radius: 2px;
      background: var(--ink); color: var(--paper); padding: 9px 16px;
      font-family: var(--mono); font-size: 12px; letter-spacing: .14em; text-transform: uppercase;
      font-weight: 600; cursor: pointer;
    }
    .rating-submit:disabled { opacity: .45; cursor: default; }
    .rating-thanks { font-family: var(--mono); font-size: 12px; color: var(--ink); font-weight: 600; }

    /* ---- composer: a ruled input line with a plain mono send ---- */
    .foot {
      padding: 12px 16px 14px; border-top: 1px solid var(--ink);
      background: var(--paper); display: flex; gap: 12px; align-items: flex-end;
      padding-bottom: max(14px, env(safe-area-inset-bottom));
    }
    .emoji-toggle {
      width: 28px; height: 28px; padding: 0; border: 0; background: transparent;
      color: var(--muted); cursor: pointer; font-size: 17px; line-height: 1;
      flex: 0 0 auto; display: grid; place-items: center; border-radius: 2px;
    }
    .emoji-toggle[data-open="1"] { color: var(--ink); }
    .emoji-toggle:disabled { opacity: .5; cursor: not-allowed; }
    .upload-toggle {
      width: 28px; height: 28px; padding: 0; border: 0; background: transparent;
      color: var(--muted); cursor: pointer; flex: 0 0 auto; display: grid; place-items: center;
      border-radius: 2px;
    }
    .upload-toggle:hover, .emoji-toggle:hover { color: var(--ink); }
    .upload-toggle:disabled { opacity: .5; cursor: not-allowed; }
    .upload-toggle svg { width: 16px; height: 16px; }
    .composer { position: relative; flex: 1 1 auto; min-width: 0; display: flex; align-items: flex-end; }
    textarea {
      display: block; width: 100%; resize: none;
      border: 0; border-bottom: 1px solid var(--rule); border-radius: 0;
      padding: 4px 0 7px; line-height: 20px;
      font: inherit; font-size: 14px; color: var(--ink); background: transparent;
      max-height: 96px; min-height: 32px; outline: none; min-width: 0;
    }
    textarea::placeholder { color: var(--muted); }
    textarea:focus { border-bottom-color: var(--ink); }
    textarea:disabled { opacity: .6; cursor: not-allowed; }
    .send {
      background: transparent; border: 0; border-radius: 0; color: var(--ink);
      padding: 0 0 7px; cursor: pointer;
      font-family: var(--mono); font-size: 12px; font-weight: 600;
      letter-spacing: .16em; text-transform: uppercase; white-space: nowrap;
    }
    .send:hover { text-decoration: underline; text-decoration-color: var(--gold); text-underline-offset: 3px; }
    .send:disabled { opacity: .45; cursor: not-allowed; }
    .send svg { display: none; }
    .emoji-picker {
      position: absolute; left: 0; bottom: calc(100% + 10px);
      width: 220px; padding: 10px; border-radius: 3px; background: var(--paper);
      border: 1px solid var(--ink); box-shadow: var(--shadow);
      display: none; grid-template-columns: repeat(6, minmax(0, 1fr)); gap: 6px;
    }
    .emoji-picker[data-open="1"] { display: grid; }
    .emoji-item {
      height: 34px; border: none; border-radius: 2px; background: transparent;
      cursor: pointer; font-size: 18px; line-height: 1;
    }
    .emoji-item:hover { background: var(--bone); }

    /* In the welcome state the two pickers are hidden; the input keeps the same
       ruled line so the panel reads as one continuous sheet. */
    .panel[data-view="welcome"] .emoji-toggle,
    .panel[data-view="welcome"] .upload-toggle { display: none; }
    .panel[data-view="welcome"] .foot { align-items: center; }

    /* ============ Optional skins (data-skin) ============
       Four alternative skins ship alongside the default Wire Transcript. Each
       restyles the exact same markup, so behaviour never changes; they are
       orthogonal to data-style (bubble / bar) and data-theme (light / dark). */
    .skin-deco { display: none; }

    /* ---- Skin: thought · a machined disc on a quiet sheet ---- */
    .root[data-skin="thought"] {
      --paper: #fafaf8; --rule: #e8e6e0; --muted: #6f6c64; --bone: #f4f3ef;
      --shadow: 0 26px 60px rgba(11, 11, 12, .13), 0 2px 6px rgba(11, 11, 12, .05);
    }
    .root[data-skin="thought"][data-theme="dark"] {
      --ink: #f2f0ea; --paper: #101012; --rule: #2a2a2c; --muted: #9a978f;
      --bone: #1a1a1d; --shadow: 0 26px 60px rgba(0, 0, 0, .5);
    }
    .root[data-skin="thought"] .launcher {
      border-radius: 50%;
      background: radial-gradient(circle at 50% 28%, #454545, #1d1d1d 74%);
      box-shadow: 0 14px 28px rgba(11, 11, 12, .30), 0 2px 4px rgba(11, 11, 12, .22),
        inset 0 2px 2px rgba(255, 255, 255, .20), inset 0 -5px 9px rgba(0, 0, 0, .55);
    }
    .root[data-skin="thought"] .launcher::after {
      content: ""; position: absolute; inset: 6px; border-radius: 50%;
      border: 1px solid rgba(212, 175, 55, .5); pointer-events: none;
    }
    .root[data-skin="thought"] .launcher svg { position: relative; }
    .root[data-skin="thought"] .launcher-shell { border-radius: 999px; background: #141414; }
    .root[data-skin="thought"] .badge {
      top: auto; bottom: -4px; right: -4px; border-radius: 50%;
      min-width: 17px; height: 17px; padding: 0 3px;
      background: var(--gold); color: #0b0b0c; box-shadow: 0 0 0 3px var(--paper);
    }
    .root[data-skin="thought"] .panel { border-radius: 14px; border-color: var(--rule); }
    .root[data-skin="thought"] .head,
    .root[data-skin="thought"] .welcome-head { border-bottom: 1px solid var(--rule); }
    .root[data-skin="thought"] .mk {
      width: 28px; height: 28px; border-radius: 50%;
      background: radial-gradient(circle at 50% 30%, #3a3a3a, #202020);
    }
    .root[data-skin="thought"] .mk::before,
    .root[data-skin="thought"] .mk::after { display: none; }
    .root[data-skin="thought"] .head .title,
    .root[data-skin="thought"] .welcome-brand {
      font-family: var(--sans); font-size: 14px; font-weight: 600;
      letter-spacing: -.01em; text-transform: none;
    }
    .root[data-skin="thought"] .head .sub {
      font-family: var(--sans); font-size: 12px; letter-spacing: 0; text-transform: none;
    }
    /* messages read as transcript rows, not bubbles */
    .root[data-skin="thought"] .body { gap: 0; }
    .root[data-skin="thought"] .row {
      align-items: stretch; padding: 13px 18px; gap: 6px;
      border-bottom: 1px solid var(--rule);
    }
    .root[data-skin="thought"] .row[data-who="agent"] { background: var(--bone); }
    .root[data-skin="thought"] .row .gut { order: 0; width: 100%; justify-content: space-between; }
    .root[data-skin="thought"] .row .txt,
    .root[data-skin="thought"] .row[data-who="visitor"] .txt { align-items: flex-start; max-width: 100%; }
    /* The visitor's own lines answer from the right edge so the two voices read
       apart at a glance, while the skin keeps its bubble-less, caption-and-rule
       look. */
    .root[data-skin="thought"] .row[data-who="visitor"] { align-items: flex-end; }
    .root[data-skin="thought"] .row[data-who="visitor"] .txt { align-items: flex-end; max-width: min(78%, 320px); }
    .root[data-skin="thought"] .row[data-who="visitor"] .gut { width: auto; justify-content: flex-end; }
    .root[data-skin="thought"] .bubble {
      padding: 0; background: none; border: 0; border-radius: 0;
      color: var(--ink); max-width: 100%;
    }
    .root[data-skin="thought"] .row[data-who="visitor"] .bubble { color: var(--ink); }
    .root[data-skin="thought"] .row[data-who="agent"] .bubble { border-left: 2px solid var(--gold); padding-left: 11px; }
    .root[data-skin="thought"] .typing .typing-line { border-radius: 0; }
    .root[data-skin="thought"] .foot { border-top: 0; }
    .root[data-skin="thought"] .composer textarea {
      border: 1px solid var(--rule); border-radius: 22px; background: var(--paper);
      padding: 11px 16px; min-height: 44px;
    }
    /* Match the pill's height so the emoji / attach glyphs stay on the input's
       centre line instead of sinking to the bottom of the taller composer. */
    .root[data-skin="thought"] .emoji-toggle,
    .root[data-skin="thought"] .upload-toggle { height: 44px; }
    .root[data-skin="thought"] .send {
      width: 44px; height: 44px; border-radius: 50%; background: var(--ink);
      color: var(--paper); padding: 0; flex: 0 0 auto;
      display: grid; place-items: center;
    }
    .root[data-skin="thought"] .send .send-label { display: none; }
    .root[data-skin="thought"] .send svg { display: block; width: 18px; height: 18px; }
    .root[data-skin="thought"] .welcome-start {
      border-radius: 24px; font-family: var(--sans); font-size: 14px; font-weight: 600;
      text-transform: none; letter-spacing: 0; text-align: center;
    }

    /* ---- Skin: warm · warm paper, one gold knot, a serif voice ---- */
    .root[data-skin="warm"] {
      --ink: #1a1613; --paper: #faf9f5; --rule: #e8ddcd; --muted: #7a6f61;
      --bone: #ffffff; --bubble-in: #ffffff; --bubble-out: #9c4f2e;
      --shadow: 0 28px 60px rgba(60, 40, 25, .14), 0 2px 6px rgba(60, 40, 25, .06);
      --serif: Georgia, "Times New Roman", "Songti SC", "Noto Serif SC", serif;
    }
    .root[data-skin="warm"][data-theme="dark"] {
      --ink: #f3ece3; --paper: #17130f; --rule: #3a3128; --muted: #b8a892;
      --bone: #221c16; --bubble-in: #221c16; --bubble-out: #b56a45;
      --shadow: 0 28px 60px rgba(0, 0, 0, .55);
    }
    .root[data-skin="warm"] .launcher {
      border-radius: 16px; background: #9c4f2e;
      box-shadow: 0 14px 26px rgba(120, 60, 30, .30), inset 0 -3px 6px rgba(0, 0, 0, .18);
    }
    .root[data-skin="warm"] .launcher svg { color: #fbeee4; }
    .root[data-skin="warm"] .launcher-shell { border-radius: 999px; background: #9c4f2e; }
    .root[data-skin="warm"] .badge {
      top: -4px; right: -4px; border-radius: 50%; background: #dac2af; color: #1a1613;
      box-shadow: 0 0 0 3px var(--paper);
    }
    .root[data-skin="warm"] .panel { border-radius: 12px; border-color: var(--rule); }
    .root[data-skin="warm"] .head,
    .root[data-skin="warm"] .welcome-head { border-bottom: 1px solid var(--rule); min-height: 60px; }
    .root[data-skin="warm"] .mk { width: 32px; height: 32px; border-radius: 50%; background: #9c4f2e; }
    .root[data-skin="warm"] .mk::before,
    .root[data-skin="warm"] .mk::after { display: none; }
    .root[data-skin="warm"] .head .title,
    .root[data-skin="warm"] .welcome-brand {
      font-family: var(--serif); font-size: 17px; font-weight: 400;
      letter-spacing: .01em; text-transform: none;
    }
    .root[data-skin="warm"] .head .sub {
      font-family: var(--sans); font-size: 12px; letter-spacing: 0; text-transform: none;
    }
    .root[data-skin="warm"] .body { padding: 14px 18px; gap: 9px; }
    .root[data-skin="warm"] .row { padding: 0; }
    .root[data-skin="warm"] .row .gut { order: 2; margin-top: 5px; }
    .root[data-skin="warm"] .row[data-who="visitor"] .gut { justify-content: flex-end; }
    .root[data-skin="warm"] .bubble {
      border-radius: 14px; border: 1px solid var(--rule); background: var(--bubble-in);
      color: var(--ink); border-bottom-left-radius: 4px;
    }
    .root[data-skin="warm"] .row[data-who="visitor"] .bubble {
      background: var(--bubble-out); color: #fdf5ef; border-color: var(--bubble-out);
      border-left-width: 0; border-right-width: 0;
      border-bottom-left-radius: 14px; border-bottom-right-radius: 4px;
    }
    .root[data-skin="warm"] .typing .typing-line {
      border-radius: 14px; border-bottom-left-radius: 4px; background: var(--bubble-in);
    }
    .root[data-skin="warm"] .quick { border-top: 0; }
    .root[data-skin="warm"] .quick-list {
      flex-direction: row; flex-wrap: wrap; gap: 8px; padding: 0 18px 12px; max-height: none;
    }
    .root[data-skin="warm"] .quick-btn {
      border: 1px solid var(--rule); border-radius: 999px; background: var(--paper);
      padding: 7px 13px; font-size: 13px;
    }
    .root[data-skin="warm"] .quick-btn[data-kind="human"] {
      border-color: var(--bubble-out); color: var(--bubble-out); text-decoration: none;
    }
    .root[data-skin="warm"] .foot { border-top: 1px solid var(--rule); }
    .root[data-skin="warm"] .composer textarea {
      border: 1px solid var(--rule); border-radius: 23px; background: var(--paper);
      padding: 12px 18px; min-height: 46px;
    }
    /* Match the pill's height so the emoji / attach glyphs stay on the input's
       centre line instead of sinking to the bottom of the taller composer. */
    .root[data-skin="warm"] .emoji-toggle,
    .root[data-skin="warm"] .upload-toggle { height: 46px; }
    .root[data-skin="warm"] .send {
      width: 46px; height: 46px; border-radius: 50%; background: var(--bubble-out);
      color: #fdf5ef; padding: 0; flex: 0 0 auto; display: grid; place-items: center;
    }
    .root[data-skin="warm"] .send .send-label { display: none; }
    .root[data-skin="warm"] .send svg { display: block; width: 19px; height: 19px; }
    .root[data-skin="warm"] .skin-knot { display: block; width: 150px; height: 150px; margin: 6px auto 0; }
    .root[data-skin="warm"] .skin-knot svg { width: 100%; height: 100%; }
    .root[data-skin="warm"] .welcome-hero { border-bottom: 0; padding-bottom: 0; }
    .root[data-skin="warm"] .welcome-title {
      font-family: var(--serif); font-size: 31px; font-weight: 400;
      letter-spacing: -.01em; text-align: center;
    }
    .root[data-skin="warm"] .welcome-prompt { text-align: center; }
    .root[data-skin="warm"] .welcome-start {
      border-radius: 12px; background: var(--bubble-out); color: #fdf5ef; border-color: var(--bubble-out);
    }

    /* ---- Skin: offset · misregistered stripes on deep ink ---- */
    .root[data-skin="offset"] {
      --ink: #f2f1ec; --paper: #0e0e10; --rule: rgba(242, 241, 236, .16); --muted: #a9a49a;
      --bone: #1c1c22; --bubble-in: #1c1c22; --bubble-out: #f2f1ec;
      --shadow: 10px 12px 0 rgba(242, 241, 236, .05);
    }
    .root[data-skin="offset"] .launcher {
      border-radius: 0; border: 2px solid var(--ink); color: #0e0e10;
      background: repeating-linear-gradient(117deg, #f2f1ec 0 6px, #d4af37 6px 12px);
      box-shadow: 6px 7px 0 rgba(242, 241, 236, .07);
    }
    .root[data-skin="offset"] .launcher::before {
      content: ""; position: absolute; left: -8px; top: -8px; width: 16px; height: 16px;
      background: var(--gold); transform: rotate(15deg); pointer-events: none;
    }
    .root[data-skin="offset"] .launcher svg { position: relative; color: #0e0e10; }
    .root[data-skin="offset"] .launcher-shell { border-radius: 0; }
    .root[data-skin="offset"] .badge { border-radius: 0; background: var(--gold); color: #0e0e10; }
    .root[data-skin="offset"] .panel { border-radius: 0; border: 2px solid var(--ink); }
    .root[data-skin="offset"] .head,
    .root[data-skin="offset"] .welcome-head { border-bottom: 2px solid var(--ink); }
    .root[data-skin="offset"] .mk {
      width: 16px; height: 16px; border-radius: 0;
      background-image: repeating-linear-gradient(117deg, #f2f1ec 0 4px, #d4af37 4px 8px);
    }
    .root[data-skin="offset"] .mk::before,
    .root[data-skin="offset"] .mk::after { display: none; }
    .root[data-skin="offset"] .head .title,
    .root[data-skin="offset"] .welcome-brand {
      font-family: var(--sans); font-size: 15px; font-weight: 800;
      letter-spacing: -.01em; text-transform: none;
    }
    .root[data-skin="offset"] .head .sub { font-family: var(--mono); letter-spacing: .06em; }
    .root[data-skin="offset"] .bubble { border-radius: 0; border: 2px solid var(--ink); }
    .root[data-skin="offset"] .row[data-who="agent"] .bubble { background: var(--bone); border-color: var(--ink); }
    .root[data-skin="offset"] .row[data-who="visitor"] .bubble {
      background: var(--ink); color: #0e0e10; border-color: var(--ink);
    }
    .root[data-skin="offset"] .typing .typing-line { border-radius: 0; border: 2px solid var(--ink); }
    .root[data-skin="offset"] .quick { border-top: 2px solid var(--ink); }
    .root[data-skin="offset"] .quick-btn { border-top: 0; border-bottom: 2px solid var(--rule); font-weight: 600; }
    .root[data-skin="offset"] .foot { border-top: 2px solid var(--ink); }
    .root[data-skin="offset"] .composer textarea {
      border: 2px solid var(--ink); border-radius: 0; background: var(--paper); padding: 9px 12px;
    }
    /* Match the boxed composer's height so the emoji / attach glyphs stay on the
       input's centre line instead of sinking to the bottom of the taller box. */
    .root[data-skin="offset"] .emoji-toggle,
    .root[data-skin="offset"] .upload-toggle { height: 42px; }
    .root[data-skin="offset"] .send {
      background: var(--gold); color: #0e0e10; border-radius: 0;
      padding: 9px 12px; display: grid; place-items: center;
    }
    .root[data-skin="offset"] .send .send-label { display: none; }
    .root[data-skin="offset"] .send svg { display: block; width: 19px; height: 19px; }
    .root[data-skin="offset"] .welcome-hero { border-bottom: 0; }
    .root[data-skin="offset"] .welcome-title {
      font-size: 44px; font-weight: 900; letter-spacing: -.035em; text-transform: uppercase;
      color: transparent; -webkit-background-clip: text; background-clip: text;
      background-image: repeating-linear-gradient(117deg, #f2f1ec 0 6px, #d4af37 6px 12px);
    }
    .root[data-skin="offset"] .skin-wave { display: block; width: 96px; height: 12px; margin: 4px 0 0; color: var(--ink); }
    .root[data-skin="offset"] .skin-wave svg { width: 100%; height: 100%; }
    .root[data-skin="offset"] .welcome-start {
      border-radius: 0; background: var(--gold); color: #0e0e10; border-color: var(--gold);
    }

    /* ---- Skin: azure · a cool blue signal on a clean sheet ---- */
    .root[data-skin="azure"] {
      --ink: #101a2e; --paper: #f7f9fc; --rule: #dbe4f1; --muted: #566a88;
      --bone: #eef3fb; --bubble-in: #eef3fb; --bubble-out: #2563eb;
      --azure: #2563eb; --azure-bright: #4f8bff; --azure-deep: #1d4ed8;
      --shadow: 0 26px 60px rgba(23, 43, 77, .16), 0 2px 6px rgba(23, 43, 77, .06);
    }
    .root[data-skin="azure"][data-theme="dark"] {
      --ink: #e9f0fb; --paper: #0d1424; --rule: #22304a; --muted: #93a3bd;
      --bone: #16203a; --bubble-in: #16203a; --bubble-out: #3b82f6;
      --azure: #3b82f6; --azure-bright: #60a5fa; --azure-deep: #2563eb;
      --shadow: 0 26px 60px rgba(0, 0, 0, .55);
    }
    .root[data-skin="azure"] .launcher {
      border-radius: 50%;
      background: radial-gradient(circle at 50% 28%, var(--azure-bright), var(--azure-deep) 78%);
      box-shadow: 0 14px 28px rgba(37, 99, 235, .34), 0 2px 4px rgba(23, 43, 77, .22),
        inset 0 2px 2px rgba(255, 255, 255, .35), inset 0 -5px 9px rgba(0, 0, 0, .28);
    }
    .root[data-skin="azure"] .launcher::after {
      content: ""; position: absolute; inset: 6px; border-radius: 50%;
      border: 1px solid rgba(255, 255, 255, .45); pointer-events: none;
    }
    .root[data-skin="azure"] .launcher svg { position: relative; color: #ffffff; }
    .root[data-skin="azure"] .launcher-shell { border-radius: 999px; background: var(--azure-deep); }
    .root[data-skin="azure"] .badge {
      top: -4px; right: -4px; border-radius: 999px; min-width: 18px; height: 18px; padding: 0 4px;
      background: var(--azure); color: #ffffff; box-shadow: 0 0 0 3px var(--paper);
    }
    .root[data-skin="azure"] .panel { border-radius: 16px; border-color: var(--rule); }
    .root[data-skin="azure"] .head,
    .root[data-skin="azure"] .welcome-head { border-bottom: 1px solid var(--rule); min-height: 60px; }
    .root[data-skin="azure"] .mk {
      width: 30px; height: 30px; border-radius: 9px;
      background: radial-gradient(circle at 50% 26%, var(--azure-bright), var(--azure-deep) 80%);
    }
    .root[data-skin="azure"] .mk::before,
    .root[data-skin="azure"] .mk::after { display: none; }
    .root[data-skin="azure"] .head .title,
    .root[data-skin="azure"] .welcome-brand {
      font-family: var(--sans); font-size: 15px; font-weight: 600;
      letter-spacing: -.01em; text-transform: none;
    }
    .root[data-skin="azure"] .head .sub {
      font-family: var(--sans); font-size: 12px; letter-spacing: 0; text-transform: none;
    }
    .root[data-skin="azure"] .body { padding: 14px 18px; gap: 9px; }
    .root[data-skin="azure"] .row { padding: 0; }
    .root[data-skin="azure"] .bubble {
      border-radius: 15px; border: 1px solid var(--rule); background: var(--bubble-in);
      color: var(--ink); border-bottom-left-radius: 5px;
    }
    .root[data-skin="azure"] .row[data-who="visitor"] .bubble {
      background: var(--bubble-out); color: #f5f9ff; border-color: var(--bubble-out);
      border-left-width: 0; border-right-width: 0;
      border-bottom-left-radius: 15px; border-bottom-right-radius: 5px;
    }
    .root[data-skin="azure"] .typing .typing-line {
      border-radius: 15px; border-bottom-left-radius: 5px; background: var(--bubble-in);
    }
    .root[data-skin="azure"] .quick { border-top: 0; }
    .root[data-skin="azure"] .quick-btn {
      border: 1px solid var(--rule); border-radius: 999px; background: var(--paper);
      padding: 7px 13px; font-size: 13px;
    }
    .root[data-skin="azure"] .quick-btn[data-kind="human"] {
      border-color: var(--bubble-out); color: var(--bubble-out); text-decoration: none;
    }
    .root[data-skin="azure"] .foot { border-top: 1px solid var(--rule); }
    .root[data-skin="azure"] .composer textarea {
      border: 1px solid var(--rule); border-radius: 23px; background: var(--paper);
      padding: 12px 18px; min-height: 46px;
    }
    /* Match the pill's height so the emoji / attach glyphs stay on the input's
       centre line instead of sinking to the bottom of the taller composer. */
    .root[data-skin="azure"] .emoji-toggle,
    .root[data-skin="azure"] .upload-toggle { height: 46px; }
    .root[data-skin="azure"] .send {
      width: 46px; height: 46px; border-radius: 50%; background: var(--bubble-out);
      color: #f5f9ff; padding: 0; flex: 0 0 auto; display: grid; place-items: center;
    }
    .root[data-skin="azure"] .send .send-label { display: none; }
    .root[data-skin="azure"] .send svg { display: block; width: 19px; height: 19px; }
    .root[data-skin="azure"] .welcome-hero { border-bottom: 0; padding-bottom: 0; }
    .root[data-skin="azure"] .welcome-title {
      font-family: var(--sans); font-size: 30px; font-weight: 700;
      letter-spacing: -.02em; text-align: center; margin: 0 auto;
    }
    .root[data-skin="azure"] .welcome-prompt { text-align: center; }
    /* the blue wave under the headline is this skin's one signal motif */
    .root[data-skin="azure"] .skin-wave {
      display: block; width: 96px; height: 12px; margin: 8px auto 0; color: var(--bubble-out);
    }
    .root[data-skin="azure"] .skin-wave svg { width: 100%; height: 100%; }
    .root[data-skin="azure"] .welcome-start {
      border-radius: 12px; background: var(--bubble-out); color: #f5f9ff; border-color: var(--bubble-out);
    }

    @media (max-width: 768px) {
      .root {
        right: max(10px, env(safe-area-inset-right));
        bottom: max(10px, env(safe-area-inset-bottom));
      }
      .root[data-position="left"] { left: max(10px, env(safe-area-inset-left)); }
      .launcher-wrap { gap: 6px; }
      .launcher-shell {
        width: calc(100vw - 84px - env(safe-area-inset-left) - env(safe-area-inset-right));
        max-width: 250px; height: 50px; padding: 0 10px 0 14px;
      }
      .launcher-text { max-width: 160px; }
      .launcher-send { width: 30px; height: 30px; }
      .launcher-send svg { width: 16px; height: 16px; }
      .launcher { width: 50px; height: 50px; }
      .launcher svg { width: 22px; height: 22px; }
      .badge { top: -6px; right: -6px; min-width: 18px; height: 18px; font-size: 11px; padding: 0 4px; }
      .panel {
        width: calc(100vw - 20px - env(safe-area-inset-left) - env(safe-area-inset-right));
        height: min(84vh, 620px); bottom: 64px;
        max-height: calc(100dvh - 86px);
      }
      .head { padding: 0 12px; }
      .welcome-view { padding: 26px 16px 0; }
      .foot { padding: 10px 12px 12px; padding-bottom: max(12px, env(safe-area-inset-bottom)); }
      /* iOS Safari force-zooms the whole page when a focused field is under 16px,
         which would blow up the fixed sheet; keep the editable fields at 16px. */
      .composer textarea, .rating-comment { font-size: 16px; }
      .emoji-picker { width: min(220px, calc(100vw - 44px)); }
    }
    @media (max-width: 480px) {
      .root { right: max(4px, env(safe-area-inset-right)); }
      .root[data-position="left"] { left: max(4px, env(safe-area-inset-left)); }
      .launcher-shell {
        width: calc(100vw - 74px - env(safe-area-inset-left) - env(safe-area-inset-right));
        max-width: 220px; height: 46px; padding: 0 8px 0 12px;
      }
      .launcher-text { max-width: 132px; }
      .launcher-send { width: 28px; height: 28px; }
      .launcher-send svg { width: 15px; height: 15px; }
      .launcher { width: 46px; height: 46px; }
      .launcher svg { width: 20px; height: 20px; }
      .panel {
        width: calc(84vw - env(safe-area-inset-left) - env(safe-area-inset-right));
        right: calc(8vw - 4px);
        height: min(86vh, 620px); bottom: 58px;
        max-height: calc(100dvh - 80px);
      }
      .foot { padding: 8px 12px 10px; padding-bottom: max(10px, env(safe-area-inset-bottom)); }
      .emoji-picker { width: min(200px, calc(100vw - 36px)); }
      .welcome-view { padding: 22px 14px 0; }
      .welcome-title { font-size: 27px; }
      .welcome-start { min-height: 44px; padding: 13px 14px; }
      .row { padding: 5px 12px; }
      .sys { padding: 12px 12px 6px; }
    }
    /* Phone held sideways: the viewport is wide but very short, so the
       width-first breakpoints above never fire and the sheet would stay narrow
       and barely tall enough for two bubbles. Let it fill the height instead,
       widen it a little, and trim the chrome. The launcher fades out while the
       sheet is open, so the sheet can use the space right down to the corner. */
    @media (orientation: landscape) and (max-height: 520px) {
      .root {
        right: max(8px, env(safe-area-inset-right));
        bottom: max(8px, env(safe-area-inset-bottom));
      }
      .root[data-position="left"] { left: max(8px, env(safe-area-inset-left)); }
      .panel {
        width: min(600px, calc(100vw - 16px - env(safe-area-inset-left) - env(safe-area-inset-right)));
        height: calc(100vh - 16px - env(safe-area-inset-top) - env(safe-area-inset-bottom));
        height: calc(100dvh - 16px - env(safe-area-inset-top) - env(safe-area-inset-bottom));
        max-height: none;
        bottom: 0;
        right: 0;
      }
      .root[data-position="left"] .panel { left: 0; right: auto; }
      .head { padding: 0 12px; }
      .foot { padding: 8px 10px; padding-bottom: max(8px, env(safe-area-inset-bottom)); }
      .welcome-view { padding: 16px 16px 0; }
      .welcome-start { min-height: 42px; padding: 12px 16px; }
      /* Skins render a round icon button + a padded pill input; the default
         transcript skin uses a bare text input and an uppercase text button,
         so only the skins may be reshaped here. */
      .root[data-skin] .composer textarea { min-height: 40px; padding: 9px 16px; }
      .root[data-skin] .send { width: 40px; height: 40px; }
      .root[data-skin] .send svg { width: 17px; height: 17px; }
      .emoji-picker { width: min(220px, calc(100vw - 44px)); }
      /* keep iOS from zooming the sheet on focus, same as the portrait rule */
      .composer textarea, .rating-comment { font-size: 16px; }
    }
  `;

  var EMOJIS = ['😀', '😂', '😍', '😎', '🤝', '👍', '🔥', '🎉', '❤️', '🙏', '👀', '😊'];

  // MAX_IMAGE_BYTES mirrors the server-side cap so an oversized file is
  // rejected instantly instead of being uploaded only to be refused.
  var MAX_IMAGE_BYTES = 10 * 1024 * 1024;

  function interpolate(text, vars) {
    return Object.keys(vars || {}).reduce(function (acc, key) {
      return acc.replace(new RegExp('\\{' + key + '\\}', 'g'), vars[key]);
    }, text || '');
  }

  function detectLocale(preferred) {
    if (preferred && LOCALES[preferred]) return preferred;
    var lang = (navigator.language || 'en').replace('_', '-');
    if (LOCALES[lang]) return lang;
    var short = lang.split('-')[0];
    var match = Object.keys(LOCALES).filter(function (k) { return k.split('-')[0] === short; })[0];
    return match || 'en';
  }

  function uid(prefix) {
    return prefix + '_' + Date.now().toString(36) + Math.random().toString(36).slice(2, 8);
  }

  // MAX_NAME_CHARS caps a host-supplied visitor name. The name is only a
  // display label claimed by the embedding page; it is never used for identity
  // or authorisation, so it is just trimmed, stripped of control characters
  // and length-capped.
  var MAX_NAME_CHARS = 64;

  function sanitizeName(value) {
    if (typeof value !== 'string') return '';
    var clean = value.replace(/[\u0000-\u001f\u007f]/g, ' ').trim();
    var chars = Array.from(clean);
    return chars.length > MAX_NAME_CHARS ? chars.slice(0, MAX_NAME_CHARS).join('') : clean;
  }

  function loadScriptConfig() {
    var script = document.currentScript || document.querySelector('script[src*="widget.js"]');
    var attrs = {};
    if (script) {
      attrs.api = script.getAttribute('data-api') || '';
      attrs.site = script.getAttribute('data-site') || '';
      attrs.locale = script.getAttribute('data-locale') || '';
      attrs.theme = script.getAttribute('data-theme') || '';
      attrs.style = script.getAttribute('data-style') || '';
      attrs.skin = script.getAttribute('data-skin') || '';
      attrs.auto = script.getAttribute('data-auto');
      // data-name lets a server-rendered page hand over the logged-in user's
      // display name without any script; it is a claim, not a proof.
      attrs.name = script.getAttribute('data-name') || '';
    }
    if (!attrs.api) {
      if (window.TEXTAI_API_BASE) attrs.api = window.TEXTAI_API_BASE;
      else if (script && script.src) attrs.api = new URL(script.src).origin;
    }
    return attrs;
  }

  function Widget(options) {
    this.options = options;
    this.locale = 'en';
    this.t = LOCALES.en;
    this.state = {
      open: false,
      ws: null,
      session: null,
      messages: [],
      pending: {},
      unread: 0,
      agentOnline: false,
      agentName: '',
      queueAhead: 0,
      attempts: 0,
      faqPath: [],
      started: false,
      closed: false,
      paused: false,
      rated: false,
      ratingScore: 0
    };
    this.storageKey = 'textai.visitor.' + (options.site || 'default');
    this.audioCtx = null;
    this.build();
  }

  Widget.prototype.build = function () {
    var host = document.createElement('div');
    host.setAttribute('data-textai-host', '');
    this.shadow = host.attachShadow({ mode: 'open' });

    var style = document.createElement('style');
    style.textContent = STYLE;
    this.shadow.appendChild(style);

    var root = document.createElement('div');
    root.className = 'root';
    root.innerHTML = [
      '<div class="launcher-wrap">',
      '  <button class="launcher-shell" type="button" aria-label="open live chat">',
      '    <span class="launcher-text">请输入消息…</span>',
      '    <span class="launcher-send" aria-hidden="true">',
      '      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 18V6"/><path d="m6 12 6-6 6 6"/></svg>',
      '    </span>',
      '  </button>',
      '  <button class="launcher" type="button" aria-label="chat">',
      '    <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 11.5a8.38 8.38 0 0 1-.9 3.8 8.5 8.5 0 0 1-7.6 4.7 8.38 8.38 0 0 1-3.8-.9L3 21l1.9-5.7a8.38 8.38 0 0 1-.9-3.8 8.5 8.5 0 0 1 4.7-7.6 8.38 8.38 0 0 1 3.8-.9h.5a8.48 8.48 0 0 1 8 8v.5z"/></svg>',
      '    <span class="badge">0</span>',
      '  </button>',
      '</div>',
      '<section class="panel" role="dialog" aria-label="live chat">',
      '  <div class="welcome-head">',
      '    <span class="mk" aria-hidden="true"></span>',
      '    <span class="welcome-brand welcome-assistant"></span>',
      '    <button class="close welcome-close" type="button" aria-label="close">&#215;</button>',
      '  </div>',
      '  <div class="welcome-view">',
      '    <span class="skin-deco skin-knot" aria-hidden="true"><svg viewBox="0 0 200 200"><path d="M100 30c38 0 68 29 68 64 0 33-27 60-64 60-33 0-60-24-60-55 0-28 23-50 52-50 26 0 47 20 47 44 0 22-18 40-40 40-20 0-36-15-36-34 0-17 13-30 30-30 14 0 26 10 26 23" fill="none" stroke="#d4af37" stroke-width="2" stroke-linecap="round"/></svg></span>',
      '    <div class="welcome-hero"><h1 class="welcome-title"></h1></div>',
      '    <span class="skin-deco skin-wave" aria-hidden="true"><svg viewBox="0 0 120 12"><path d="M2 6c8-8 16 8 24 0s16-8 24 0 16 8 24 0 16-8 24 0" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round"/></svg></span>',
      '    <div class="welcome-prompt"></div>',
      '    <button class="welcome-start" type="button"></button>',
      '  </div>',
      '  <div class="lead-view">',
      '    <div class="lead-title"></div>',
      '    <div class="lead-intro"></div>',
      '    <div class="lead-fields"></div>',
      '    <div class="lead-error" data-show="0"></div>',
      '    <div class="lead-actions">',
      '      <button class="lead-submit" type="button"></button>',
      '      <button class="lead-skip" type="button"></button>',
      '    </div>',
      '  </div>',
      '  <header class="head">',
      '    <span class="mk" aria-hidden="true"></span>',
      '    <div class="grow"><div class="title"></div><div class="sub"><span class="dot"></span><span class="status"></span></div></div>',
      '    <button class="close" type="button" aria-label="close">&#215;</button>',
      '  </header>',
      '  <div class="body"></div>',
      '  <div class="typing" data-show="0"><span class="typing-gut"></span><span class="typing-line"></span></div>',
      '  <div class="quick" data-show="0">',
      '    <div class="quick-title"></div>',
      '    <div class="quick-list"></div>',
      '  </div>',
      '  <div class="rating" data-show="0">',
      '    <div class="rating-title"></div>',
      '    <div class="rating-hint"></div>',
      '    <div class="rating-stars">',
      '      <button type="button" data-score="1">★</button>',
      '      <button type="button" data-score="2">★</button>',
      '      <button type="button" data-score="3">★</button>',
      '      <button type="button" data-score="4">★</button>',
      '      <button type="button" data-score="5">★</button>',
      '    </div>',
      '    <textarea class="rating-comment" rows="2" maxlength="500"></textarea>',
      '    <button class="rating-submit" type="button" disabled></button>',
      '    <div class="rating-thanks" hidden></div>',
      '  </div>',
      '  <footer class="foot">',
      '    <button class="emoji-toggle" type="button" aria-label="Insert emoji">☺</button>',
      '    <button class="upload-toggle" type="button" aria-label="Send image"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="3" y="3" width="18" height="18" rx="2"/><circle cx="8.5" cy="8.5" r="1.5"/><path d="m21 15-5-5L5 21"/></svg></button>',
      '    <input class="upload-input" type="file" accept="image/png,image/jpeg" hidden>',
      '    <div class="composer">',
      '      <div class="emoji-picker" data-open="0"></div>',
      '      <textarea rows="1" maxlength="4000"></textarea>',
      '    </div>',
      '    <button class="send" type="button"><span class="send-label"></span><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M12 19V5"/><path d="m6 11 6-6 6 6"/></svg></button>',
      '  </footer>',
      '</section>'
    ].join('');

    this.shadow.appendChild(root);
    this.el = {
      root: root,
      launcherShell: root.querySelector('.launcher-shell'),
      launcherText: root.querySelector('.launcher-text'),
      launcher: root.querySelector('.launcher'),
      badge: root.querySelector('.badge'),
      panel: root.querySelector('.panel'),
      welcomeAssistant: root.querySelector('.welcome-assistant'),
      welcomeTitle: root.querySelector('.welcome-title'),
      welcomePrompt: root.querySelector('.welcome-prompt'),
      welcomeStart: root.querySelector('.welcome-start'),
      leadView: root.querySelector('.lead-view'),
      leadTitle: root.querySelector('.lead-title'),
      leadIntro: root.querySelector('.lead-intro'),
      leadFields: root.querySelector('.lead-fields'),
      leadError: root.querySelector('.lead-error'),
      leadSubmit: root.querySelector('.lead-submit'),
      leadSkip: root.querySelector('.lead-skip'),
      title: root.querySelector('.title'),
      sub: root.querySelector('.sub'),
      dot: root.querySelector('.dot'),
      status: root.querySelector('.status'),
      close: root.querySelector('.head .close'),
      body: root.querySelector('.body'),
      typing: root.querySelector('.typing'),
      typingGut: root.querySelector('.typing-gut'),
      typingLine: root.querySelector('.typing-line'),
      quick: root.querySelector('.quick'),
      quickTitle: root.querySelector('.quick-title'),
      quickList: root.querySelector('.quick-list'),
      rating: root.querySelector('.rating'),
      ratingTitle: root.querySelector('.rating-title'),
      ratingHint: root.querySelector('.rating-hint'),
      ratingStars: root.querySelector('.rating-stars'),
      ratingComment: root.querySelector('.rating-comment'),
      ratingSubmit: root.querySelector('.rating-submit'),
      ratingThanks: root.querySelector('.rating-thanks'),
      emojiToggle: root.querySelector('.emoji-toggle'),
      emojiPicker: root.querySelector('.emoji-picker'),
      upload: root.querySelector('.upload-toggle'),
      uploadInput: root.querySelector('.upload-input'),
      input: root.querySelector('.composer textarea'),
      send: root.querySelector('.send')
    };

    document.body.appendChild(host);
    this.bind();
    // Paint the default locale + style synchronously so the widget never shows
    // its raw template (the Chinese "请输入消息…" bar launcher, which is visible
    // until data-style is set) before boot()'s async config fetch resolves.
    this.applyConfig({});
  };

  Widget.prototype.bind = function () {
    var self = this;
    this.el.launcherShell.addEventListener('click', function () { self.toggle(); });
    this.el.launcher.addEventListener('click', function () { self.toggle(); });
    this.el.close.addEventListener('click', function () { self.toggle(false); });
    this.shadow.querySelector('.welcome-close').addEventListener('click', function () { self.toggle(false); });
    this.el.welcomeStart.addEventListener('click', function () { self.startChat(); });
    this.el.leadSubmit.addEventListener('click', function () { self.submitLeadForm(); });
    this.el.leadSkip.addEventListener('click', function () { self.skipLeadForm(); });
    this.el.emojiToggle.addEventListener('click', function () { self.toggleEmojiPicker(); });
    this.el.emojiPicker.addEventListener('click', function (event) {
      var btn = event.target.closest('.emoji-item');
      if (!btn) return;
      self.insertEmoji(btn.getAttribute('data-emoji') || '');
    });
    // The upload control is a styled button that proxies clicks to a hidden
    // file input; the input is cleared on every pick so the same file can be
    // chosen twice in a row.
    this.el.upload.addEventListener('click', function () { self.el.uploadInput.click(); });
    this.el.uploadInput.addEventListener('change', function (event) {
      var file = event.target.files && event.target.files[0];
      event.target.value = '';
      if (file) self.handleImageFile(file);
    });
    this.el.send.addEventListener('click', function () { self.submit(); });
    this.el.input.addEventListener('keydown', function (event) {
      if (event.key === 'Enter' && !event.shiftKey) {
        event.preventDefault();
        self.submit();
      } else if (event.key === 'Escape') {
        self.closeEmojiPicker();
      }
    });
    this.el.input.addEventListener('input', function () {
      self.resizeInput();
      self.sendTyping(true);
    });
    // A soft keyboard shrinks the visual viewport without changing vh/dvh, so
    // the sheet would keep hugging the bottom of the screen and hide the newest
    // messages behind the keyboard. re-sync whenever the visible area moves.
    this.el.input.addEventListener('focus', function () { self.syncViewport(); });
    // Blur fires when the keyboard is dismissed, giving a deterministic reset
    // instead of relying on a final resize event arriving.
    this.el.input.addEventListener('blur', function () { self.syncViewport(); });
    this.onViewport = function () { self.syncViewport(); };
    // Some in-app webviews expose visualViewport yet never fire its resize when
    // the keyboard opens, so always watch the window/layout viewport as well.
    window.addEventListener('resize', this.onViewport);
    if (window.visualViewport) {
      window.visualViewport.addEventListener('resize', this.onViewport);
      window.visualViewport.addEventListener('scroll', this.onViewport);
    }
    this.el.ratingStars.addEventListener('click', function (event) {
      var btn = event.target.closest('button[data-score]');
      if (!btn) return;
      self.setRating(parseInt(btn.getAttribute('data-score'), 10) || 0);
    });
    this.el.ratingSubmit.addEventListener('click', function () { self.submitRating(); });
    this.shadow.addEventListener('click', function (event) {
      if (self.el.emojiPicker.contains(event.target) || self.el.emojiToggle.contains(event.target)) return;
      self.closeEmojiPicker();
    });
  };

  // ------------------------------------------------------ satisfaction (CSAT)
  // The rating block is shown once a conversation is closed. The visitor picks
  // a star score and may add a comment; the widget posts it to the server with
  // the session token, which is what proves they own the conversation.
  Widget.prototype.showRating = function () {
    if (this.state.rated) return;
    this.el.ratingTitle.textContent = this.t.rateTitle || LOCALES.en.rateTitle;
    this.el.ratingHint.textContent = this.t.rateHint || LOCALES.en.rateHint;
    this.el.ratingComment.placeholder = this.t.rateComment || LOCALES.en.rateComment;
    this.el.ratingSubmit.textContent = this.t.rateSubmit || LOCALES.en.rateSubmit;
    this.el.ratingThanks.textContent = this.t.rateThanks || LOCALES.en.rateThanks;
    this.el.rating.setAttribute('data-show', '1');
    this.el.quick.setAttribute('data-show', '0');
    this.setComposerEnabled(false);
  };

  Widget.prototype.setRating = function (score) {
    this.state.ratingScore = score;
    var buttons = this.el.ratingStars.querySelectorAll('button[data-score]');
    Array.prototype.forEach.call(buttons, function (btn) {
      var value = parseInt(btn.getAttribute('data-score'), 10) || 0;
      btn.setAttribute('data-active', value <= score ? '1' : '0');
    });
    this.el.ratingSubmit.disabled = score < 1;
  };

  Widget.prototype.submitRating = function () {
    var self = this;
    var score = this.state.ratingScore || 0;
    if (score < 1) return;
    var session = this.state.session;
    var token = session && session.token;
    if (!token) return;
    var convID = session && session.conversation && session.conversation.id;
    this.el.ratingSubmit.disabled = true;
    fetch(this.api('/api/v1/visitor/rating'), {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Authorization: 'Bearer ' + token },
      body: JSON.stringify({ conversationId: convID, score: score, comment: this.el.ratingComment.value || '' })
    })
      .then(function (res) {
        if (!res.ok) throw new Error('rating failed');
        self.state.rated = true;
        self.el.ratingStars.hidden = true;
        self.el.ratingComment.hidden = true;
        self.el.ratingSubmit.hidden = true;
        self.el.ratingHint.hidden = true;
        self.el.ratingThanks.hidden = false;
      })
      .catch(function () {
        self.el.ratingSubmit.disabled = false;
      });
  };

  Widget.prototype.setComposerEnabled = function (enabled) {
    this.el.input.disabled = !enabled;
    this.el.send.disabled = !enabled;
    this.el.emojiToggle.disabled = !enabled;
    this.el.upload.disabled = !enabled;
    if (!enabled) this.closeEmojiPicker();
  };

  Widget.prototype.applyConfig = function (config) {
    this.config = config;
    this.locale = detectLocale(this.options.locale || config.locale);
    this.t = LOCALES[this.locale] || LOCALES.en;
    this.el.title.textContent = config.title || config.companyName || this.t.title;
    this.el.sub.title = config.subtitle || this.t.subtitle;
    this.el.input.placeholder = config.placeholder || this.t.placeholder;
    this.el.send.querySelector('.send-label').textContent = this.t.send;
    this.el.welcomeAssistant.textContent = config.companyName || this.t.assistant || LOCALES.en.assistant;
    this.el.welcomeTitle.textContent = this.t.welcomeTitle || LOCALES.en.welcomeTitle;
    this.el.welcomePrompt.textContent = this.t.welcomePrompt || LOCALES.en.welcomePrompt;
    this.el.welcomeStart.textContent = this.t.welcomeStart || LOCALES.en.welcomeStart;
    this.el.launcherText.textContent = this.t.placeholder || LOCALES.en.placeholder;
    this.el.launcher.setAttribute('aria-label', this.t.launcher);
    this.el.launcherShell.setAttribute('aria-label', this.t.placeholder || LOCALES.en.placeholder);
    this.el.panel.setAttribute('aria-label', this.t.launcher);
    this.el.upload.setAttribute('aria-label', this.t.attach || LOCALES.en.attach);
    this.el.upload.title = this.t.attach || LOCALES.en.attach;
    if (config.primaryColor) this.el.root.style.setProperty('--primary', config.primaryColor);
    this.el.root.setAttribute('data-position', config.position === 'left' ? 'left' : 'right');
    // "bar" keeps the input bar + round button; "bubble" keeps the round button
    // only. The default is "bubble"; anything else falls back to the bar skin.
    var style = this.options.style || config.style || 'bubble';
    this.el.root.setAttribute('data-style', style === 'bubble' ? 'bubble' : 'bar');
    // Named skins ship with the SDK and restyle the same markup; an unknown or
    // missing value falls back to the default Wire Transcript look.
    var skin = this.options.skin || config.skin || '';
    if (skin === 'thought' || skin === 'warm' || skin === 'offset' || skin === 'azure') {
      this.el.root.setAttribute('data-skin', skin);
    } else {
      this.el.root.removeAttribute('data-skin');
    }
    this.el.emojiPicker.innerHTML = EMOJIS.map(function (emoji) {
      return '<button class="emoji-item" type="button" data-emoji="' + emoji + '" aria-label="Insert ' + emoji + '">' + emoji + '</button>';
    }).join('');

    var theme = this.options.theme || config.theme || 'time';
    this.applyTheme(theme);
    this.startThemeTimer(theme);
    this.setView(this.baseView());
    this.setComposerEnabled(true);
    this.setStatus(this.t.connecting, false);
    this.renderQuickReplies();
  };

  Widget.prototype.setStatus = function (text, online) {
    this.el.status.textContent = text;
    this.el.dot.setAttribute('data-online', online ? '1' : '0');
  };

  // resolveTheme converts a theme preference into the concrete "light" or
  // "dark" value that gets applied to the root element.
  //   - "light" / "dark"  → used as-is
  //   - "auto"            → follow the OS/system preference
  //   - "time"            → dark between 18:00 and 06:00, light otherwise
  Widget.prototype.resolveTheme = function (preference) {
    if (preference === 'dark' || preference === 'light') return preference;
    if (preference === 'auto') {
      return window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light';
    }
    // default / "time": adapt to the local clock
    var hour = new Date().getHours();
    return (hour >= 18 || hour < 6) ? 'dark' : 'light';
  };

  Widget.prototype.applyTheme = function (preference) {
    this.themePreference = preference;
    this.el.root.setAttribute('data-theme', this.resolveTheme(preference));
  };

  // startThemeTimer periodically re-resolves the theme so a "time" or "auto"
  // preference updates while the widget stays open (e.g. crossing 18:00).
  Widget.prototype.startThemeTimer = function (preference) {
    var self = this;
    if (this.themeTimer) clearInterval(this.themeTimer);
    if (preference !== 'time' && preference !== 'auto') return;
    this.themeTimer = setInterval(function () {
      self.el.root.setAttribute('data-theme', self.resolveTheme(preference));
    }, 60 * 1000);
  };

  // Quick answers are a tree: the visitor always sees the entries sitting at
  // the current level, and answering one moves them down to its follow-ups.
  // Every level caps at eight siblings so the panel keeps a predictable height
  // and the list scrolls instead of growing without bound.
  var QUICK_LIMIT = 8;

  Widget.prototype.faqAt = function (id) {
    var faqs = this.config && this.config.faqs || [];
    for (var i = 0; i < faqs.length; i += 1) {
      if (faqs[i] && faqs[i].id === id) return faqs[i];
    }
    return null;
  };

  Widget.prototype.faqLevel = function () {
    var faqs = this.config && this.config.faqs || [];
    var path = this.state.faqPath;
    var parentID = path.length ? path[path.length - 1] : '';
    var level = [];
    for (var i = 0; i < faqs.length; i += 1) {
      var item = faqs[i];
      if (!item || !item.question || !item.answer) continue;
      if ((item.parent || '') === parentID) level.push(item);
    }
    return level.slice(0, QUICK_LIMIT);
  };

  Widget.prototype.renderQuickReplies = function () {
    var faqs = this.config && this.config.faqs || [];
    // The questions are the visitor's self-service entry point, so they show up
    // as soon as the panel opens instead of waiting for an agent to be online.
    var canShow = !this.state.closed && faqs.length > 0;
    this.el.quick.setAttribute('data-show', canShow ? '1' : '0');
    this.el.quickTitle.textContent = this.t.quickTitle || LOCALES.en.quickTitle;
    this.el.quickList.innerHTML = '';
    if (!canShow) return;

    var self = this;
    this.faqLevel().forEach(function (item) {
      var btn = document.createElement('button');
      btn.className = 'quick-btn';
      btn.type = 'button';
      btn.textContent = item.question;
      btn.addEventListener('click', function () { self.runFAQ(item.id); });
      self.el.quickList.appendChild(btn);
    });

    if (this.state.faqPath.length) {
      var restart = document.createElement('button');
      restart.className = 'quick-btn';
      restart.type = 'button';
      restart.setAttribute('data-kind', 'restart');
      restart.textContent = this.t.restartFAQ || LOCALES.en.restartFAQ;
      restart.addEventListener('click', function () { self.restartFAQ(); });
      this.el.quickList.appendChild(restart);
    }

    var human = document.createElement('button');
    human.className = 'quick-btn';
    human.type = 'button';
    human.setAttribute('data-kind', 'human');
    human.textContent = this.t.talkToHuman || LOCALES.en.talkToHuman;
    human.addEventListener('click', function () { self.requestHuman(); });
    this.el.quickList.appendChild(human);
  };

  Widget.prototype.toggle = function (force) {
    var open = force === undefined ? !this.state.open : force;
    this.state.open = open;
    this.el.root.setAttribute('data-open', open ? '1' : '0');
    this.el.panel.setAttribute('data-open', open ? '1' : '0');
    this.setView(this.baseView());
    if (!open) this.closeEmojiPicker();
    if (open) {
      this.state.unread = 0;
      this.renderBadge();
      this.scrollToEnd();
      this.markRead();
      this.renderQuickReplies();
      if (this.state.started && !this.el.input.disabled) this.el.input.focus();
    }
  };

  Widget.prototype.setView = function (view) {
    this.el.panel.setAttribute('data-view', view);
    if (view === 'lead') this.renderLeadForm();
  };

  // baseView decides what the panel shows when it opens: the live chat once the
  // visitor has started, the pre-chat capture form while a lead has not been
  // collected yet, and the welcome screen otherwise.
  Widget.prototype.baseView = function () {
    if (this.state.started) return 'chat';
    if (this.shouldCollectLead()) return 'lead';
    return 'welcome';
  };

  Widget.prototype.startChat = function () {
    this.state.started = true;
    this.setView('chat');
    this.renderQuickReplies();
    this.scrollToEnd();
    if (!this.el.input.disabled) this.el.input.focus();
  };

  // ------------------------------------------------------- lead capture
  // The pre-chat form collects contact details before the conversation starts.
  // Its fields come from the site's lead configuration; the form is shown once
  // per browser (a submitted or skipped visit is remembered in localStorage so
  // a returning visitor is never nagged).
  Widget.prototype.leadKey = function () {
    return 'textai.lead.' + (this.options.site || 'default');
  };

  Widget.prototype.leadDone = function () {
    try { return localStorage.getItem(this.leadKey()) === '1'; } catch (err) { return false; }
  };

  Widget.prototype.markLeadDone = function () {
    try { localStorage.setItem(this.leadKey(), '1'); } catch (err) { /* storage disabled */ }
  };

  Widget.prototype.shouldCollectLead = function () {
    var lead = this.config && this.config.lead;
    if (!lead || !lead.enabled) return false;
    if (!lead.fields || !lead.fields.length) return false;
    // A visitor whose resumed conversation already has history is mid-chat and
    // must not be interrupted by the capture form.
    var session = this.state.session;
    if (session && session.history && session.history.length) return false;
    return !this.leadDone();
  };

  // attribution assembles the marketing source recorded with the lead: where
  // the visitor came from plus any UTM parameters on the landing URL.
  Widget.prototype.attribution = function () {
    var source = {
      channel: 'web',
      referrer: document.referrer || '',
      landingPage: location.href
    };
    try {
      var params = new URLSearchParams(location.search);
      var mapping = { utm_source: 'utmSource', utm_medium: 'utmMedium', utm_campaign: 'utmCampaign', utm_term: 'utmTerm', utm_content: 'utmContent' };
      Object.keys(mapping).forEach(function (key) {
        var value = params.get(key);
        if (value) source[mapping[key]] = value;
      });
    } catch (err) { /* URLSearchParams unavailable */ }
    return source;
  };

  Widget.prototype.renderLeadForm = function () {
    var lead = this.config && this.config.lead;
    if (!lead) return;
    this.el.leadTitle.textContent = lead.title || this.t.leadTitle || LOCALES.en.leadTitle;
    this.el.leadIntro.textContent = lead.intro || this.t.leadIntro || LOCALES.en.leadIntro;
    this.el.leadIntro.style.display = this.el.leadIntro.textContent ? '' : 'none';
    this.el.leadSubmit.textContent = this.t.leadSubmit || LOCALES.en.leadSubmit;
    this.el.leadSkip.textContent = this.t.leadSkip || LOCALES.en.leadSkip;
    this.el.leadError.setAttribute('data-show', '0');

    var container = this.el.leadFields;
    container.innerHTML = '';
    (lead.fields || []).forEach(function (field) {
      var wrap = document.createElement('label');
      wrap.className = 'lead-field';
      var label = document.createElement('span');
      label.className = 'lead-label';
      label.textContent = field.label || field.key;
      if (field.required) {
        var req = document.createElement('b');
        req.className = 'lead-req';
        req.textContent = '*';
        label.appendChild(req);
      }
      wrap.appendChild(label);

      var input;
      if (field.type === 'textarea') {
        input = document.createElement('textarea');
        input.rows = 3;
      } else if (field.type === 'select') {
        input = document.createElement('select');
        (field.options || []).forEach(function (option) {
          var opt = document.createElement('option');
          opt.value = option;
          opt.textContent = option;
          input.appendChild(opt);
        });
      } else {
        input = document.createElement('input');
        input.type = field.type === 'email' ? 'email' : (field.type === 'phone' ? 'tel' : 'text');
        input.placeholder = field.label || field.key;
      }
      input.className = 'lead-input';
      input.setAttribute('data-key', field.key);
      input.setAttribute('data-required', field.required ? '1' : '0');
      wrap.appendChild(input);
      container.appendChild(wrap);
    });
  };

  Widget.prototype.submitLeadForm = function () {
    var self = this;
    var known = ['name', 'email', 'phone', 'company', 'message'];
    var top = { name: '', email: '', phone: '', company: '', message: '' };
    var extra = {};
    var valid = true;

    var inputs = this.el.leadFields.querySelectorAll('[data-key]');
    Array.prototype.forEach.call(inputs, function (input) {
      var key = input.getAttribute('data-key');
      var value = (input.value || '').trim();
      if (input.getAttribute('data-required') === '1' && !value) valid = false;
      if (known.indexOf(key) >= 0) top[key] = value;
      else if (value) extra[key] = value;
    });

    // The server needs at least one way to follow up; the form must supply an
    // email or a phone number.
    if (!top.email && !top.phone) valid = false;
    this.el.leadError.textContent = this.t.leadRequired || LOCALES.en.leadRequired;
    this.el.leadError.setAttribute('data-show', valid ? '0' : '1');
    if (!valid) return;

    this.el.leadSubmit.disabled = true;
    var session = this.state.session || {};
    var identity = this.identity || {};
    var conversationId = session.conversation && session.conversation.id;
    fetch(this.api('/api/v1/visitor/lead'), {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        siteKey: this.options.site,
        token: identity.token || '',
        visitorId: identity.visitorId || '',
        conversationId: conversationId || '',
        name: top.name,
        email: top.email,
        phone: top.phone,
        company: top.company,
        message: top.message,
        fields: extra,
        source: this.attribution()
      })
    })
      .then(function (res) {
        if (!res.ok) throw new Error('capture failed');
        return res.json();
      })
      .then(function () {
        self.markLeadDone();
        self.startChat();
      })
      .catch(function () {
        self.el.leadSubmit.disabled = false;
        self.el.leadError.textContent = self.t.leadError || LOCALES.en.leadError;
        self.el.leadError.setAttribute('data-show', '1');
      });
  };

  Widget.prototype.skipLeadForm = function () {
    this.markLeadDone();
    this.startChat();
  };

  Widget.prototype.resizeInput = function () {
    this.el.input.style.height = 'auto';
    this.el.input.style.height = Math.min(this.el.input.scrollHeight, 96) + 'px';
  };

  Widget.prototype.toggleEmojiPicker = function () {
    var next = this.el.emojiPicker.getAttribute('data-open') !== '1';
    this.el.emojiPicker.setAttribute('data-open', next ? '1' : '0');
    this.el.emojiToggle.setAttribute('data-open', next ? '1' : '0');
    if (next) this.el.input.focus();
  };

  Widget.prototype.closeEmojiPicker = function () {
    this.el.emojiPicker.setAttribute('data-open', '0');
    this.el.emojiToggle.setAttribute('data-open', '0');
  };

  Widget.prototype.insertEmoji = function (emoji) {
    if (!emoji) return;
    var input = this.el.input;
    var start = input.selectionStart || 0;
    var end = input.selectionEnd || 0;
    var value = input.value;
    input.value = value.slice(0, start) + emoji + value.slice(end);
    input.selectionStart = input.selectionEnd = start + emoji.length;
    this.resizeInput();
    this.closeEmojiPicker();
    input.focus();
    this.sendTyping(true);
  };

  Widget.prototype.renderBadge = function () {
    this.el.badge.setAttribute('data-show', this.state.unread > 0 ? '1' : '0');
    this.el.badge.textContent = this.state.unread > 99 ? '99+' : String(this.state.unread);
  };

  Widget.prototype.send = function (type, data) {
    var ws = this.state.ws;
    if (!ws || ws.readyState !== 1) return false;
    ws.send(JSON.stringify({ type: type, data: data || {} }));
    return true;
  };

  Widget.prototype.boot = function () {
    var self = this;
    this.syncIdentity();
    return fetch(this.api('/api/v1/widget/config?siteKey=' + encodeURIComponent(this.options.site)), { credentials: 'omit' })
      .then(function (res) { return res.ok ? res.json() : {}; })
      .catch(function () { return {}; })
      .then(function (config) {
        self.applyConfig(config);
        return self.openSession().then(function () {
          // When intake is paused there is no conversation to join, so the
          // socket stays closed until the desk resumes; a light poll reopens
          // the session and connects as soon as it does.
          if (self.state.paused) { self.startPauseWatch(); return; }
          self.connect();
        });
      });
  };

  // startPauseWatch re-checks the session while intake is paused, so a visitor
  // who arrives during the pause is let in automatically once the desk reopens
  // without having to reload the page.
  Widget.prototype.startPauseWatch = function () {
    var self = this;
    if (this.state.pauseTimer) return;
    this.state.pauseTimer = setInterval(function () {
      self.openSession().then(function () {
        if (!self.state.paused) {
          clearInterval(self.state.pauseTimer);
          self.state.pauseTimer = null;
          self.connect();
        }
      }).catch(function () { /* keep polling */ });
    }, 30000);
  };

  Widget.prototype.api = function (path) {
    return (this.options.api || '').replace(/\/$/, '') + path;
  };

  Widget.prototype.wsURL = function () {
    var base = (this.options.api || '').replace(/\/$/, '').replace(/^http/, 'ws');
    return base + '/ws?role=visitor';
  };

  // The visitor identity (token included) is remembered per site and per
  // calendar day in localStorage: a visitor who comes back within the same day
  // resumes the same conversation, while a new day starts a fresh thread. The
  // date is part of the key, so yesterday's record is never read as today's.
  Widget.prototype.identityKey = function () {
    var d = new Date();
    var pad = function (n) { return (n < 10 ? '0' : '') + n; };
    return this.storageKey + '.' + d.getFullYear() + pad(d.getMonth() + 1) + pad(d.getDate());
  };

  Widget.prototype.syncIdentity = function () {
    var stored = null;
    try { stored = JSON.parse(localStorage.getItem(this.identityKey()) || 'null'); } catch (err) { stored = null; }
    if (!stored) stored = {};
    // A name set via identify() (or data-name) before the first session opens
    // must survive the reload of the stored identity.
    if (this.identity && this.identity.name) stored.name = this.identity.name;
    this.identity = stored;
    this.persistIdentity();
  };

  Widget.prototype.persistIdentity = function () {
    try { localStorage.setItem(this.identityKey(), JSON.stringify(this.identity)); } catch (err) { /* storage disabled */ }
  };

  // identify records the display name an embedding site wants the operator to
  // see. It is a claim, not a proof: the name is never used for identity or
  // authorisation. The value is remembered with the rest of the visitor
  // identity so a reload keeps showing the same name; when a session is
  // already open the session is re-opened so the console picks up the change
  // (login, rename, logout).
  Widget.prototype.identify = function (payload) {
    if (!payload) return;
    var name = sanitizeName(payload.name);
    var current = (this.identity && this.identity.name) || '';
    if (name === current) return;
    this.identity = this.identity || {};
    this.identity.name = name;
    // Before boot() there is nothing stored yet; syncIdentity() folds the name
    // in and persists it when the session opens.
    if (this.identity.token || this.identity.visitorId) this.persistIdentity();
    if (this.state.session) this.openSession();
  };

  // greetingText returns the operator-configured welcome message, falling back
  // to the visitor's own language default so the chat is never empty.
  Widget.prototype.greetingText = function () {
    var text = this.config && this.config.greeting;
    if (text) return text;
    return this.t.greeting || LOCALES.en.greeting || '';
  };

  // ensureGreeting shows the welcome message as the first agent bubble of a
  // brand-new conversation. It is a local-only bubble: the visitor's history
  // already carries any earlier exchange, so an empty thread is the only case
  // that gets one.
  Widget.prototype.ensureGreeting = function () {
    if (this.state.messages.length) return;
    var text = this.greetingText();
    if (!text) return;
    this.appendMessage({
      id: uid('greet'),
      senderType: 'agent',
      content: text,
      contentType: 'text',
      createdAt: new Date().toISOString()
    }, false);
  };

  Widget.prototype.openSession = function () {
    var self = this;
    this.setStatus(this.t.connecting, false);
    return fetch(this.api('/api/v1/visitor/session'), {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        siteKey: this.options.site,
        token: this.identity.token || '',
        name: this.identity.name || '',
        locale: this.locale,
        meta: { url: location.href, referrer: document.referrer, ua: navigator.userAgent }
      })
    })
      .then(function (res) {
        if (!res.ok) throw new Error('session failed');
        return res.json();
      })
      .then(function (session) {
        self.state.session = session;
        self.state.agentOnline = !!session.agentOnline;
        self.state.queueAhead = Math.max(0, (session.queuePosition || 1) - 1);
        // A paused session carries no conversation: the desk has stopped
        // intake, so the widget shows its unavailable notice and waits.
        self.state.paused = !!session.paused;
        self.state.closed = false;
        self.identity.visitorId = session.visitor.id;
        // The token is the only proof of this visitor's identity, so it is kept
        // to resume the same conversation on the next page load.
        self.identity.token = session.token;
        self.persistIdentity();
        self.state.messages = [];
        self.el.body.innerHTML = '';
        (session.history || []).forEach(function (message) { self.appendMessage(message, false); });
        self.ensureGreeting();
        self.refreshStatus();
      });
  };

  Widget.prototype.connect = function () {
    var self = this;
    // The token travels as a WebSocket subprotocol entry rather than a query
    // parameter so it never lands in server logs or browser history.
    var ws = new WebSocket(this.wsURL(), ['textai', this.state.session.token]);
    this.state.ws = ws;

    ws.onopen = function () {
      self.state.attempts = 0;
      self.startHeartbeat();
    };
    ws.onmessage = function (event) {
      var frame;
      try { frame = JSON.parse(event.data); } catch (err) { return; }
      self.handleFrame(frame);
    };
    ws.onclose = function () {
      self.stopHeartbeat();
      self.scheduleReconnect();
    };
    ws.onerror = function () { /* onclose always follows */ };
  };

  Widget.prototype.scheduleReconnect = function () {
    var self = this;
    if (this.state.closed) return;
    this.state.attempts += 1;
    var delay = Math.min(30000, 1000 * Math.pow(1.7, this.state.attempts));
    this.setStatus(this.t.retry, false);
    setTimeout(function () {
      self.openSession().then(function () { self.connect(); }).catch(function () { self.scheduleReconnect(); });
    }, delay);
  };

  Widget.prototype.startHeartbeat = function () {
    var self = this;
    this.stopHeartbeat();
    this.state.heartbeat = setInterval(function () { self.send('ping', {}); }, 25000);
  };

  Widget.prototype.stopHeartbeat = function () {
    if (this.state.heartbeat) clearInterval(this.state.heartbeat);
    this.state.heartbeat = null;
  };

  Widget.prototype.handleFrame = function (frame) {
    var self = this;
    switch (frame.type) {
      case 'ready':
        // ready 帧里已经带了当前客服在线状态，直接采用；否则会先显示「连接中…」，
        // 而老访客（会话已分配）不会再收到 presence 推送，状态会一直卡住。
        this.state.agentOnline = !!(frame.data && frame.data.agentOnline);
        this.refreshStatus();
        break;
      case 'presence':
        this.state.agentOnline = !!frame.data.agentOnline;
        this.state.queueAhead = frame.data.queuedAhead || 0;
        this.refreshStatus();
        break;
      case 'message.new':
        this.appendMessage(frame.data, true);
        break;
      case 'message.ack':
        this.confirmMessage(frame.data);
        break;
      case 'message.recalled':
        this.removeMessage(frame.data);
        break;
      case 'typing.state':
        this.showTyping(frame.data);
        break;
      case 'conversation.assigned':
        this.state.agentName = (frame.data.agent && frame.data.agent.name) || '';
        this.state.agentOnline = true;
        this.refreshStatus();
        break;
      case 'conversation.queued':
        this.state.closed = false;
        this.refreshStatus();
        break;
      case 'conversation.closed':
        this.state.closed = true;
        this.setStatus(this.t.closed, false);
        this.showRating();
        break;
      case 'error':
        this.appendSystem((frame.data && frame.data.message) || 'error');
        break;
      default:
        break;
    }
  };

  Widget.prototype.refreshStatus = function () {
    if (this.state.closed) {
      this.setStatus(this.t.closed, false);
      return;
    }
    // Intake paused: no agent can take the conversation, so the composer is
    // disabled and the visitor is told to come back later.
    if (this.state.paused) {
      this.setStatus(this.t.paused || LOCALES.en.paused, false);
      this.setComposerEnabled(false);
      this.renderQuickReplies();
      return;
    }
    this.setComposerEnabled(true);
    if (!this.state.agentOnline) {
      var text = this.state.queueAhead > 0
        ? interpolate(this.t.queue, { n: this.state.queueAhead })
        : this.t.offline;
      this.setStatus(text, false);
      this.renderQuickReplies();
      return;
    }
    this.setStatus(this.state.agentName ? interpolate(this.t.transferred, { name: this.state.agentName }) : this.t.online, true);
    this.renderQuickReplies();
  };

  Widget.prototype.showTyping = function (data) {
    var self = this;
    if (data.from !== 'agent') return;
    var on = !!data.isTyping;
    this.el.typing.setAttribute('data-show', on ? '1' : '0');
    this.el.typingGut.textContent = this.state.agentName || this.t.agent || LOCALES.en.agent;
    this.el.typingLine.textContent = on ? '···' : '';
    if (on) {
      clearTimeout(this.state.typingTimer);
      this.state.typingTimer = setTimeout(function () { self.el.typing.setAttribute('data-show', '0'); }, 4000);
    }
  };

  Widget.prototype.sendTyping = function (isTyping) {
    var self = this;
    clearTimeout(this.state.localTypingTimer);
    this.send('typing', { isTyping: isTyping });
    this.state.localTypingTimer = setTimeout(function () { self.send('typing', { isTyping: false }); }, 3000);
  };

  Widget.prototype.markRead = function () {
    this.send('read', {});
  };

  Widget.prototype.sendText = function (text) {
    var tempId = uid('tmp');
    this.appendMessage({
      id: tempId,
      clientMsgId: tempId,
      senderType: 'visitor',
      content: text,
      contentType: 'text',
      status: 'sending',
      createdAt: new Date().toISOString()
    }, true);

    if (!this.send('message.send', { tempId: tempId, content: text, contentType: 'text' })) {
      this.scheduleReconnect();
    }
  };

  // handleImageFile validates a picked file, shows a local preview bubble, then
  // uploads it and sends the resulting attachment URL as an image message. The
  // checks mirror the server so a bad file fails fast without a round trip.
  Widget.prototype.handleImageFile = function (file) {
    var self = this;
    if (!file) return;
    if (file.type !== 'image/png' && file.type !== 'image/jpeg') {
      this.appendSystem(this.t.errImageType || LOCALES.en.errImageType);
      return;
    }
    if (file.size > MAX_IMAGE_BYTES) {
      this.appendSystem(this.t.errImageSize || LOCALES.en.errImageSize);
      return;
    }

    this.startChat();
    var tempId = uid('tmp');
    var previewURL = URL.createObjectURL(file);
    this.appendMessage({
      id: tempId,
      clientMsgId: tempId,
      senderType: 'visitor',
      content: previewURL,
      contentType: 'image',
      status: 'sending',
      createdAt: new Date().toISOString()
    }, true);

    this.uploadImage(file).then(function (url) {
      if (!self.send('message.send', { tempId: tempId, content: url, contentType: 'image' })) {
        self.scheduleReconnect();
      }
    }).catch(function () {
      self.appendSystem(self.t.errImageSend || LOCALES.en.errImageSend);
      self.removeMessage({ messageId: tempId });
    });
  };

  // uploadImage posts one file to the upload endpoint and resolves with the
  // stored URL. It needs the visitor's session token, which every open widget
  // already holds by the time the composer is usable.
  Widget.prototype.uploadImage = function (file) {
    var token = this.state.session && this.state.session.token;
    var form = new FormData();
    form.append('file', file);
    return fetch(this.api('/api/v1/upload'), {
      method: 'POST',
      headers: token ? { Authorization: 'Bearer ' + token } : {},
      body: form
    }).then(function (res) {
      if (!res.ok) throw new Error('upload_failed');
      return res.json();
    }).then(function (data) {
      if (!data || !data.url) throw new Error('upload_failed');
      return data.url;
    });
  };

  Widget.prototype.submit = function () {
    var text = this.el.input.value.trim();
    if (!text) return;
    this.startChat();
    this.el.input.value = '';
    this.resizeInput();
    this.closeEmojiPicker();
    this.sendTyping(false);
    this.sendText(text);
    // Free text leaves the guided flow, so the quick answers go back to the top.
    this.restartFAQ();
  };

  Widget.prototype.runFAQ = function (id) {
    var item = this.faqAt(id);
    if (!item || !item.question || !item.answer) return;
    // The questions are answerable straight from the welcome sheet, so asking one
    // opens the transcript before the reply lands.
    this.startChat();
    this.sendText(item.question);
    this.appendMessage({
      id: uid('faqa'),
      senderType: 'agent',
      content: item.answer,
      contentType: 'text',
      createdAt: new Date().toISOString()
    }, true);
    this.state.faqPath.push(item.id);
    this.renderQuickReplies();
  };

  Widget.prototype.restartFAQ = function () {
    this.state.faqPath = [];
    this.renderQuickReplies();
  };

  Widget.prototype.requestHuman = function () {
    this.startChat();
    this.sendText(this.t.humanRequestMessage || LOCALES.en.humanRequestMessage);
    this.renderQuickReplies();
  };

  Widget.prototype.frame = function (message) {
    var row = document.createElement('div');
    row.className = 'row';
    row.setAttribute('data-who', message.senderType);

    // The left gutter carries the sender code and the timestamp so the message
    // body owns its own column, the way a printed transcript reads.
    var gut = document.createElement('div');
    gut.className = 'gut';
    var who = document.createElement('b');
    who.className = 'who';
    who.textContent = message.senderType === 'visitor'
      ? (this.t.you || LOCALES.en.you)
      : (this.state.agentName || this.t.agent || LOCALES.en.agent);
    var clock = document.createElement('span');
    clock.className = 'clock';
    clock.textContent = new Date(message.createdAt || Date.now()).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
    gut.appendChild(who);
    gut.appendChild(clock);

    var text = document.createElement('div');
    text.className = 'txt';
    var bubble = document.createElement('div');
    bubble.className = 'bubble';
    if (message.contentType === 'image') {
      bubble.classList.add('is-image');
      var img = document.createElement('img');
      // Stored attachments are served as root-relative paths, which would
      // resolve against the embedding site rather than the chat server, so the
      // API origin is prepended. A local blob preview is left untouched.
      var src = message.content || '';
      if (src.charAt(0) === '/') src = this.api(src);
      img.src = src;
      img.alt = this.t.image || LOCALES.en.image;
      img.loading = 'lazy';
      bubble.appendChild(img);
    } else {
      // textContent keeps visitor and agent input inert, which removes any XSS
      // vector coming from the message body.
      bubble.textContent = message.content;
    }
    text.appendChild(bubble);

    // meta now carries only the delivery tick: the clock moved to the gutter,
    // and the read receipt still targets this node.
    var meta = document.createElement('div');
    meta.className = 'meta';
    text.appendChild(meta);

    row.appendChild(gut);
    row.appendChild(text);

    // A visitor may withdraw their own message. The control is bound to visitor
    // rows only and stays hidden until the row is hovered so the thread keeps
    // its calm, uncluttered feel. It lives inside the text column so it can sit
    // just outside the bubble on the inner edge of the visitor's right-aligned
    // row.
    if (message.senderType === 'visitor') {
      var recall = document.createElement('button');
      recall.type = 'button';
      recall.className = 'msg-recall';
      recall.textContent = this.t.recall || LOCALES.en.recall;
      recall.addEventListener('click', (function (self) {
        return function (event) {
          event.stopPropagation();
          self.recallMessage(message.id || message.clientMsgId);
        };
      })(this));
      text.appendChild(recall);
    }

    row.dataset.id = message.id || '';
    if (message.clientMsgId) row.dataset.clientMsgId = message.clientMsgId;
    return { row: row, meta: meta };
  };

  Widget.prototype.appendSystem = function (text) {
    var el = document.createElement('div');
    el.className = 'sys';
    el.textContent = text;
    this.el.body.appendChild(el);
    this.scrollToEnd();
  };

  Widget.prototype.systemText = function (code, name) {
    switch (code) {
      case 'queued': return this.t.queued;
      case 'assigned': return interpolate(this.t.joined, { name: name || this.t.online });
      case 'transferred': return interpolate(this.t.transferred, { name: name || this.t.online });
      case 'closed': return this.t.closed;
      case 'agent_offline': return this.t.agentOffline;
      case 'queue_timeout': return this.t.queueTimeout;
      case 'idle_timeout': return this.t.idleTimeout;
      default: return code;
    }
  };

  Widget.prototype.appendMessage = function (message, live) {
    if (message.contentType === 'system') {
      var title = this.state.agentName || this.config && this.config.title || '';
      this.appendSystem(this.systemText(message.content, title));
      return;
    }
    if (message.id && this.findRow(message.id)) return;
    if (message.clientMsgId && this.findRow(message.clientMsgId)) {
      this.confirmMessage({ tempId: message.clientMsgId, message: message });
      return;
    }

    var built = this.frame(message);
    this.setStatusIcon(built.meta, message.status);
    this.el.body.appendChild(built.row);
    this.state.messages.push(message);
    this.scrollToEnd();

    if (live && message.senderType === 'agent') {
      this.playChime();
      if (!this.state.open) {
        this.state.unread += 1;
        this.renderBadge();
      }
    }
  };

  // A short descending two-note chime played when an agent replies to the
  // visitor, synthesised on the fly so the SDK stays a single dependency-free
  // file. It is a soft 990 -> 660 Hz fall, deliberately distinct from the
  // agent console's bright 880 -> 1174.7 Hz rise so the two sides never sound
  // alike. The context is created lazily and resumed on demand because browsers
  // keep it suspended until the page has been interacted with; any failure is
  // swallowed so audio can never break the chat.
  Widget.prototype.playChime = function () {
    try {
      var Ctx = window.AudioContext || window.webkitAudioContext;
      if (!Ctx) return;
      if (!this.audioCtx) this.audioCtx = new Ctx();
      if (this.audioCtx.state === 'suspended') this.audioCtx.resume();
      var ctx = this.audioCtx;
      var start = ctx.currentTime;
      var notes = [{ freq: 990, at: 0 }, { freq: 660, at: 0.15 }];
      for (var i = 0; i < notes.length; i++) {
        var osc = ctx.createOscillator();
        var gain = ctx.createGain();
        osc.type = 'sine';
        osc.frequency.value = notes[i].freq;
        gain.gain.setValueAtTime(0.0001, start + notes[i].at);
        gain.gain.exponentialRampToValueAtTime(0.18, start + notes[i].at + 0.02);
        gain.gain.exponentialRampToValueAtTime(0.0001, start + notes[i].at + 0.24);
        osc.connect(gain).connect(ctx.destination);
        osc.start(start + notes[i].at);
        osc.stop(start + notes[i].at + 0.26);
      }
    } catch (err) { /* audio unavailable */ }
  };

  Widget.prototype.findRow = function (key) {
    return this.el.body.querySelector('[data-id="' + key + '"], [data-client-msg-id="' + key + '"]');
  };

  Widget.prototype.setStatusIcon = function (meta, status) {
    var existing = meta.querySelector('.tick');
    if (existing) existing.remove();
    if (!status) return;
    // The visitor never sees a delivered/read double-check. Those states collapse
    // to the plain "sent" mark, so the receipt stops once the message is sent.
    var shown = (status === 'delivered' || status === 'read') ? 'sent' : status;
    var tick = document.createElement('span');
    tick.className = 'tick';
    tick.setAttribute('data-status', shown);
    tick.textContent = shown === 'sending' ? '⏱' : '✓';
    meta.appendChild(tick);
  };

  Widget.prototype.confirmMessage = function (ack) {
    var row = this.findRow(ack.tempId);
    if (!row || !ack.message) return;
    row.dataset.id = ack.message.id;
    row.removeAttribute('data-client-msg-id');
    var meta = row.querySelector('.meta');
    this.setStatusIcon(meta, ack.message.status);
  };

  Widget.prototype.recallMessage = function (key) {
    if (!key) return;
    // The bubble holds a temp id until the server acknowledges the send; the ack
    // rewrites it on the row, so a half-sent message can never be recalled.
    var row = this.findRow(key);
    var id = row ? row.dataset.id : key;
    if (!id || id.indexOf('tmp') === 0) return;
    this.send('message.recall', { messageId: id });
  };

  Widget.prototype.removeMessage = function (data) {
    if (!data || !data.messageId) return;
    var id = data.messageId;
    this.state.messages = this.state.messages.filter(function (m) { return m.id !== id; });
    var row = this.findRow(id);
    if (row && row.parentNode) row.parentNode.removeChild(row);
  };

  Widget.prototype.scrollToEnd = function () {
    var body = this.el.body;
    body.scrollTop = body.scrollHeight;
  };

  // Keep the sheet inside the visible area and pinned to the newest message when
  // a soft keyboard appears: the keyboard shrinks the visual viewport but leaves
  // the layout viewport (and therefore vh/dvh) untouched, so without this the
  // bottom of the panel — the composer and the latest bubbles — sits under it.
  Widget.prototype.syncViewport = function () {
    var panel = this.el.panel;
    var root = this.el.root;
    if (!panel || !root) return;
    var vv = window.visualViewport;
    // A zero-height visual viewport is a transient webview frame; treat it as no
    // keyboard so the sheet is never lifted off-screen for a frame.
    var hasVv = !!(vv && vv.height > 0);
    var vvTop = hasVv ? vv.offsetTop : 0;
    var vvHeight = hasVv ? vv.height : window.innerHeight;
    // How much of the layout viewport the soft keyboard currently covers.
    var kb = hasVv ? Math.max(0, window.innerHeight - (vvHeight + vvTop)) : 0;
    var margin = 10;
    var rootGap = Math.max(0, window.innerHeight - root.getBoundingClientRect().bottom);

    // The panel is anchored to the root, whose own bottom gap already lifts it
    // off the viewport edge; add the keyboard height so its bottom edge clears
    // the keyboard by the same breathing room the anchor used.
    panel.style.maxHeight = '';
    panel.style.bottom = kb > 0 ? Math.max(0, kb + margin - rootGap) + 'px' : '';

    // The sheet is bottom-anchored, so it can only ever be *too tall* for the
    // visible area (soft keyboard, shrunken webview, dynamic toolbar). Left
    // alone that pushed the header — and its close button — off the top of the
    // screen. Cap the height to the room above the sheet's own bottom edge so
    // the header always stays inside the visible viewport.
    var rect = panel.getBoundingClientRect();
    var room = Math.floor(rect.bottom - (vvTop + margin));
    if (room > 0 && rect.height > room) {
      panel.style.maxHeight = Math.max(120, room) + 'px';
    }
    var self = this;
    requestAnimationFrame(function () { self.scrollToEnd(); });
  };

  Widget.prototype.destroy = function () {
    this.stopHeartbeat();
    this.state.closed = true;
    if (this.themeTimer) clearInterval(this.themeTimer);
    if (this.onViewport) {
      window.removeEventListener('resize', this.onViewport);
      if (window.visualViewport) {
        window.visualViewport.removeEventListener('resize', this.onViewport);
        window.visualViewport.removeEventListener('scroll', this.onViewport);
      }
      this.onViewport = null;
    }
    if (this.state.ws) this.state.ws.close();
    if (this.shadow && this.shadow.host && this.shadow.host.parentNode) {
      this.shadow.host.parentNode.removeChild(this.shadow.host);
    }
  };

  var api = {
    __ready: true,
    instance: null,
    _pendingIdentify: null,
    init: function (options) {
      var scriptConfig = loadScriptConfig();
      var merged = Object.assign({}, scriptConfig, options || {});
      if (!merged.api) merged.api = window.location.origin;
      if (!merged.site) merged.site = 'demo-site';
      var widget = new Widget(merged);
      // Apply the display name before the session opens. An explicit
      // identify() call wins over the data-name attribute.
      var pending = api._pendingIdentify;
      var name = (pending && pending.name) || merged.name || '';
      if (name) widget.identify({ name: name });
      widget.boot();
      api._pendingIdentify = null;
      api.instance = widget;
      return widget;
    },
    // identify hands over the embedding site's display name for the visitor.
    // It is a claim, not a proof of identity, so it is never trusted beyond a
    // console label. Calls made before init() are buffered until the widget
    // mounts.
    identify: function (payload) {
      if (api.instance) { api.instance.identify(payload); return; }
      api._pendingIdentify = payload || {};
    },
    open: function () { if (api.instance) api.instance.toggle(true); },
    close: function () { if (api.instance) api.instance.toggle(false); },
    destroy: function () { if (api.instance) api.instance.destroy(); }
  };

  window.TextAI = api;

  // Announce a ready SDK so a host page can mount the widget itself (the
  // marketing preview pins its locale to the site language this way).
  document.dispatchEvent(new CustomEvent('textai:ready'));

  var scriptConfig = loadScriptConfig();
  if (scriptConfig.auto !== 'false' && scriptConfig.site) {
    if (document.readyState === 'loading') {
      document.addEventListener('DOMContentLoaded', function () { api.init(); });
    } else {
      api.init();
    }
  }
})();
