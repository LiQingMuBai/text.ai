/*!
 * TextAI visitor SDK - a dependency-free embeddable live-chat widget.
 *
 * Usage (one line on any website):
 *   <script src="https://YOUR_HOST/widget.js?v=20261119" data-site="demo-site" async></script>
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
      online: '客服在线', offline: '客服离线', you: '我',
      queue: '正在为你接入客服，前方还有 {n} 人', queueWait: '正在为你接入客服…',
      joined: '{name} 已接入会话', transferred: '{name} 为你服务',
      closed: '会话已结束', agentOffline: '客服已离线，我们会尽快回复你',
      queueTimeout: '排队超时，本次会话已自动结束',
      queued: '已进入排队，请稍候', newSession: '开始新会话', retry: '重连中…',
      quickTitle: '常见问题', talkToHuman: '转人工客服', restartFAQ: '重新开始', humanRequestMessage: '我想转人工客服。'
    },
    'zh-TW': {
      title: '線上客服', subtitle: '通常幾分鐘內回覆',
      welcomeTitle: '歡迎回來！', welcomePrompt: '需要繼續之前的諮詢嗎？', welcomeStart: '開始聊天', assistant: '線上客服',
      greeting: '你好，有什麼可以幫您？',
      launcher: '線上客服', send: '傳送', placeholder: '請輸入訊息…', connecting: '連線中…',
      online: '客服在線', offline: '客服離線', you: '我',
      queue: '正在為你接入客服，前方還有 {n} 人', queueWait: '正在為你接入客服…',
      joined: '{name} 已接入會話', transferred: '由 {name} 為你服務',
      closed: '會話已結束', agentOffline: '客服已離線，我們會盡快回覆你',
      queueTimeout: '排隊逾時，本次會話已自動結束',
      queued: '已進入排隊，請稍候', newSession: '開始新會話', retry: '重新連線中…',
      quickTitle: '常見問題', talkToHuman: '轉人工客服', restartFAQ: '重新開始', humanRequestMessage: '我想轉真人客服。'
    },
    en: {
      title: '在线客服', subtitle: '通常几分钟内回复',
      welcomeTitle: '欢迎回来！', welcomePrompt: '需要继续之前的咨询吗？', welcomeStart: '开始聊天', assistant: '在线客服',
      greeting: '你好，有什么可以帮您？',
      launcher: '在线客服', send: '发送', placeholder: '请输入消息…', connecting: '连接中…',
      online: '客服在线', offline: '客服离线', you: '我',
      queue: '正在为你接入客服，前方还有 {n} 人', queueWait: '正在为你接入客服…',
      joined: '{name} 已接入会话', transferred: '{name} 为你服务',
      closed: '会话已结束', agentOffline: '客服已离线，我们会尽快回复你',
      queueTimeout: '排队超时，本次会话已自动结束',
      queued: '已进入排队，请稍候', newSession: '开始新会话', retry: '重连中…',
      quickTitle: '常见问题', talkToHuman: '转人工客服', restartFAQ: '重新开始', humanRequestMessage: '我想转人工客服。'
    },
    ja: {
      title: 'サポート', subtitle: '通常数分以内に返信します',
      welcomeTitle: 'おかえりなさい！', welcomePrompt: '前回の続きからお手伝いしましょうか？', welcomeStart: 'チャットを始める', assistant: 'サポート',
      greeting: 'こんにちは。ご用件をお聞かせください。',
      launcher: 'チャット', send: '送信', placeholder: 'メッセージを入力…', connecting: '接続中…',
      online: '担当者オンライン', offline: '担当者オフライン', you: 'あなた',
      queue: '担当者に接続しています（先に {n} 名）', queueWait: '担当者に接続しています…',
      joined: '{name} が参加しました', transferred: '{name} が対応します',
      closed: 'このチャットは終了しました', agentOffline: '担当者がオフラインです。後ほど返信します',
      queueTimeout: '待機が長すぎたため、このチャットは自動的に終了しました',
      queued: '順番待ちです', newSession: '新しいチャット', retry: '再接続中…',
      quickTitle: 'よくある質問', talkToHuman: '担当者につなぐ', restartFAQ: '最初から', humanRequestMessage: '担当者と話したいです。'
    },
    ko: {
      title: '고객 지원', subtitle: '보통 몇 분 안에 답변드립니다',
      welcomeTitle: '다시 오신 것을 환영합니다!', welcomePrompt: '이전 상담을 이어서 도와드릴까요?', welcomeStart: '채팅하기', assistant: '상담 채팅',
      greeting: '안녕하세요! 무엇을 도와드릴까요?',
      launcher: '상담 채팅', send: '보내기', placeholder: '메시지를 입력하세요…', connecting: '연결 중…',
      online: '상담원 온라인', offline: '상담원 오프라인', you: '나',
      queue: '상담원 연결 중 (앞에 {n}명)', queueWait: '상담원에게 연결 중…',
      joined: '{name} 님이 참여했습니다', transferred: '{name} 님이 응대합니다',
      closed: '상담이 종료되었습니다', agentOffline: '상담원이 오프라인입니다. 곧 답변드립니다',
      queueTimeout: '대기 시간이 길어 이 상담이 자동으로 종료되었습니다',
      queued: '대기 중입니다', newSession: '새 상담 시작', retry: '다시 연결 중…',
      quickTitle: '자주 묻는 질문', talkToHuman: '상담원 연결', restartFAQ: '처음부터', humanRequestMessage: '상담원과 직접 이야기하고 싶어요.'
    },
    fr: {
      title: 'Assistance', subtitle: 'Nous répondons en quelques minutes',
      welcomeTitle: 'Bon retour !', welcomePrompt: 'Besoin de reprendre là où vous en étiez ?', welcomeStart: 'Discutons', assistant: 'Assistance',
      greeting: 'Bonjour ! Comment puis-je vous aider ?',
      launcher: 'Chat', send: 'Envoyer', placeholder: 'Écrivez un message…', connecting: 'Connexion…',
      online: 'Agent en ligne', offline: 'Agent hors ligne', you: 'Vous',
      queue: 'Mise en relation — {n} devant vous', queueWait: 'Mise en relation avec un agent…',
      joined: '{name} a rejoint la discussion', transferred: '{name} vous répond',
      closed: 'Cette conversation est terminée', agentOffline: "L'agent est hors ligne, nous répondrons bientôt",
      queueTimeout: "Cette conversation s'est terminée automatiquement après une attente trop longue",
      queued: 'Vous êtes dans la file', newSession: 'Nouvelle discussion', retry: 'Reconnexion…',
      quickTitle: 'Questions fréquentes', talkToHuman: 'Parler à un agent', restartFAQ: 'Recommencer', humanRequestMessage: 'Je souhaite parler à un agent humain.'
    },
    es: {
      title: 'Soporte', subtitle: 'Normalmente respondemos en minutos',
      welcomeTitle: '¡Te damos la bienvenida!', welcomePrompt: '¿Quieres continuar donde lo dejaste?', welcomeStart: 'Hablemos', assistant: 'Soporte',
      greeting: '¡Hola! ¿En qué puedo ayudarte?',
      launcher: 'Chat', send: 'Enviar', placeholder: 'Escribe un mensaje…', connecting: 'Conectando…',
      online: 'Agente en línea', offline: 'Agente desconectado', you: 'Tú',
      queue: 'Conectándote con un agente — {n} delante', queueWait: 'Conectándote con un agente…',
      joined: '{name} se ha unido al chat', transferred: '{name} te atiende ahora',
      closed: 'Esta conversación ha finalizado', agentOffline: 'El agente se desconectó, responderemos pronto',
      queueTimeout: 'Esta conversación finalizó automáticamente tras esperar demasiado',
      queued: 'Estás en la cola', newSession: 'Nueva conversación', retry: 'Reconectando…',
      quickTitle: 'Preguntas frecuentes', talkToHuman: 'Hablar con una persona', restartFAQ: 'Empezar de nuevo', humanRequestMessage: 'Quiero hablar con un agente humano.'
    }
  };

  var STYLE = `
    :host { all: initial; }
    * { box-sizing: border-box; }
    .root {
      --primary: #0b0b0c;
      --accent: #d4af37;
      --bg: #ffffff;
      --fg: #0f172a;
      --muted: #64748b;
      --line: #e2e8f0;
      --bubble-in: #f1f5f9;
      --bubble-out: var(--primary);
      --shadow: 0 18px 40px rgba(15, 23, 42, .18);
      position: fixed;
      right: 20px;
      bottom: 20px;
      z-index: 2147483000;
      font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", "PingFang SC", "Hiragino Sans", "Microsoft YaHei", sans-serif;
      font-size: 14px;
      line-height: 1.5;
      color: var(--fg);
    }
    .root[data-theme="dark"] {
      --bg: #0f172a;
      --fg: #e2e8f0;
      --muted: #94a3b8;
      --line: #1e293b;
      --bubble-in: #1e293b;
      --accent: #e8c766;
      --shadow: 0 18px 40px rgba(0, 0, 0, .5);
    }
    .root[data-position="left"] { left: max(12px, env(safe-area-inset-left)); right: auto; }
    /* Two launcher skins are offered to embedding sites. "bar" (the default)
       shows the full-width input bar together with the round button, while
       "bubble" hides the bar and keeps only the round button, so the widget
       takes minimal screen space on mobile apps and in-app webviews. */
    .root[data-style="bubble"] .launcher-shell { display: none; }
    .launcher-wrap {
      display: flex; align-items: center; gap: 8px;
      transition: opacity .18s ease, transform .18s ease;
    }
    .root[data-open="1"] .launcher-wrap {
      opacity: 0; transform: translateY(8px); pointer-events: none;
    }
    .launcher-shell {
      width: 280px; height: 68px; border-radius: 24px;
      background: linear-gradient(90deg, rgba(25, 25, 27, .98), rgba(37, 37, 39, .98));
      color: rgba(255, 255, 255, .72); border: none; cursor: pointer;
      display: flex; align-items: center; justify-content: space-between;
      padding: 0 12px 0 20px; box-shadow: inset 0 0 0 1px rgba(255, 255, 255, .05);
      text-align: left;
    }
    .launcher-shell:hover { transform: translateY(-1px); }
    .launcher-text {
      display: block; font-size: 16px; line-height: 1; letter-spacing: -.02em;
      white-space: nowrap; overflow: hidden; text-overflow: ellipsis;
      max-width: 176px;
    }
    .launcher-send {
      width: 44px; height: 44px; border-radius: 50%;
      flex: 0 0 auto; display: inline-flex; align-items: center; justify-content: center;
      background: rgba(255, 255, 255, .05); color: rgba(255, 255, 255, .8);
      box-shadow: inset 0 1px 0 rgba(255, 255, 255, .04);
    }
    .launcher-send svg { width: 22px; height: 22px; }
    .launcher {
      width: 68px; height: 68px; border-radius: 50%;
      background: linear-gradient(180deg, #2c2d37, #24252d);
      color: #fff; border: none; cursor: pointer;
      display: flex; align-items: center; justify-content: center;
      box-shadow: var(--shadow); transition: transform .18s ease;
      position: relative; flex: 0 0 auto;
    }
    .launcher:hover { transform: scale(1.04); }
    .launcher svg { width: 30px; height: 30px; }
    .badge {
      position: absolute; top: 6px; right: 6px; min-width: 22px; height: 22px;
      border-radius: 9px; background: #d946ef; color: #fff; font-size: 11px;
      display: none; align-items: center; justify-content: center; padding: 0 5px;
      font-weight: 600;
    }
    .badge[data-show="1"] { display: flex; }
    .panel {
      position: absolute; bottom: 72px; right: 0; width: 400px; height: 560px;
      background: var(--bg); border-radius: 16px; box-shadow: var(--shadow);
      display: none; flex-direction: column; overflow: hidden;
      border: 1px solid var(--line);
    }
    .root[data-position="left"] .panel { left: 0; right: auto; }
    .panel[data-open="1"] { display: flex; animation: pop .18s ease; }
    @keyframes pop { from { opacity: 0; transform: translateY(8px); } to { opacity: 1; transform: none; } }
    .welcome-head { display: none; }
    .welcome-view { display: none; }
    .panel[data-view="welcome"] {
      background: #111114;
      border-color: #29292d;
    }
    .panel[data-view="welcome"] .head,
    .panel[data-view="welcome"] .body,
    .panel[data-view="welcome"] .typing,
    .panel[data-view="welcome"] .quick { display: none; }
    .panel[data-view="welcome"] .welcome-view { display: flex; }
    .panel[data-view="welcome"] .welcome-head {
      display: flex; align-items: center; justify-content: space-between;
      min-height: 48px; padding: 10px 12px 8px; color: #fff;
    }
    .welcome-brand {
      display: inline-flex; align-items: center; gap: 6px;
      padding: 4px 9px 4px 5px; border-radius: 999px;
      background: #29292c; color: rgba(255, 255, 255, .84);
      font-size: 11px; line-height: 1.2;
    }
    .welcome-star {
      width: 17px; height: 17px; display: grid; place-items: center;
      border-radius: 50%; color: #111114; background: #f3d900; font-size: 12px;
    }
    .welcome-head .close {
      width: 26px; height: 26px; border-radius: 50%;
      display: grid; place-items: center; padding: 0;
      color: #161619; background: #d7d7d8; opacity: 1; font-size: 19px;
    }
    .welcome-view {
      flex: 1 1 auto; min-height: 0; display: none; flex-direction: column;
      padding: 0 12px; gap: 8px; color: #fff;
    }
    .welcome-hero {
      min-height: 188px; flex: 1 1 auto; display: grid; place-items: center;
      padding: 24px; border: 3px solid #262528; border-radius: 22px;
      background:
        radial-gradient(ellipse at 83% 7%, rgba(205, 188, 117, .5), transparent 38%),
        linear-gradient(145deg, #efebe6 0%, #f7f4ef 52%, #fff 100%);
      color: #0b0b0c; text-align: center;
    }
    .welcome-title {
      max-width: 9ch; margin: 0; font-size: clamp(27px, 8vw, 34px);
      line-height: .98; letter-spacing: -.055em; font-weight: 750;
    }
    .welcome-prompt {
      min-height: 48px; padding: 10px 12px; border-radius: 10px;
      background: #29292c; color: rgba(255, 255, 255, .62);
      font-size: 13px; line-height: 1.35;
    }
    .welcome-start {
      min-height: 42px; flex: 0 0 auto; border: 0; border-radius: 12px;
      background: #29292c; color: rgba(255, 255, 255, .86);
      font: inherit; font-size: 12px; font-weight: 650; cursor: pointer;
    }
    .welcome-start:hover { background: #353539; }
    .head {
      background: var(--primary); color: #fff; padding: 16px; display: flex; gap: 12px;
      align-items: center; padding-top: max(16px, env(safe-area-inset-top));
    }
    .head .title { font-weight: 600; font-size: 15px; }
    .head .sub { font-size: 12px; opacity: .85; display: flex; align-items: center; gap: 6px; }
    .dot { width: 7px; height: 7px; border-radius: 50%; background: #22c55e; display: inline-block; }
    .dot[data-online="0"] { background: #f59e0b; }
    .head .grow { flex: 1; min-width: 0; }
    .close {
      width: 32px; height: 32px; border-radius: 50%;
      display: grid; place-items: center; padding: 0;
      border: none; color: #161619; background: #fff;
      cursor: pointer; opacity: .95; font-size: 22px; line-height: 1;
      flex: 0 0 auto;
    }
    .close:hover { background: #f0f0f2; }
    .body { flex: 1; overflow-y: auto; padding: 16px; display: flex; flex-direction: column; gap: 10px; background: var(--bg); }
    .sys { align-self: center; font-size: 12px; color: var(--muted); background: var(--bubble-in); padding: 4px 10px; border-radius: 999px; text-align: center; max-width: 90%; }
    .row { display: flex; }
    .row[data-who="visitor"] { justify-content: flex-end; }
    .row > div { width: fit-content; max-width: 82%; }
    .bubble {
      max-width: 100%; padding: 11px 14px; font-size: 14.5px; border-radius: 14px; white-space: pre-wrap;
      overflow-wrap: anywhere; background: var(--bubble-in); color: var(--fg);
      border-bottom-left-radius: 4px;
    }
    .row[data-who="visitor"] .bubble { background: var(--bubble-out); color: #fff; border-bottom-left-radius: 14px; border-bottom-right-radius: 4px; }
    .meta { font-size: 11px; color: var(--muted); margin-top: 4px; display: flex; gap: 6px; align-items: center; }
    .row[data-who="visitor"] .meta { justify-content: flex-end; }
    .meta .tick[data-status="read"] { color: var(--accent); }
    .typing { font-size: 12px; color: var(--muted); padding: 0 4px; height: 16px; }
    .quick {
      padding: 0 12px 10px;
      display: none;
      flex-direction: column;
      gap: 8px;
    }
    .quick[data-show="1"] { display: flex; }
    .quick-title {
      font-size: 12px;
      color: var(--muted);
      padding: 0 4px;
      text-align: right;
    }
    .quick-list {
      display: flex;
      flex-wrap: wrap;
      justify-content: flex-end;
      gap: 8px;
      /* Eight siblings can wrap into a tall stack; scroll them instead of
         letting the list push the composer out of the fixed-height panel. */
      max-height: 148px;
      overflow-y: auto;
    }
    .quick-btn {
      border: 1px solid var(--line);
      background: var(--bg);
      color: var(--fg);
      border-radius: 999px;
      padding: 8px 12px;
      font-size: 12px;
      line-height: 1.3;
      cursor: pointer;
      text-align: left;
      max-width: 100%;
    }
    .quick-btn:hover { border-color: var(--accent); }
    .quick-btn[data-kind="restart"] {
      color: var(--muted);
      border-style: dashed;
    }
    .quick-btn[data-kind="human"] {
      border-color: var(--accent);
      color: var(--accent);
    }
    .foot {
      /* Single source of truth for the emoji toggle, the field and the send
         button so they always share the exact same height. */
      --field-h: 40px;
      padding: 10px; border-top: 1px solid var(--line); display: flex; gap: 8px; align-items: flex-end; padding-bottom: max(10px, env(safe-area-inset-bottom));
    }
    .emoji-toggle {
      width: var(--field-h); height: var(--field-h); border-radius: 12px;
      border: 1px solid var(--line); background: var(--bg); color: var(--muted);
      cursor: pointer; font-size: 19px; line-height: 1; flex: 0 0 auto;
    }
    .emoji-toggle[data-open="1"] { border-color: var(--accent); color: var(--accent); }
    .emoji-toggle:disabled { opacity: .5; cursor: not-allowed; }
    .composer {
      position: relative; flex: 1 1 auto; min-width: 0;
      /* Flex + bottom alignment keeps the emoji toggle, the field and the send
         button flush on all sides; a block level textarea drops the inline
         baseline gap that used to lift the field a few pixels. */
      display: flex; align-items: flex-end;
    }
    textarea {
      display: block; width: 100%; resize: none; border: 1px solid var(--line); border-radius: 10px; padding: 9px 11px;
      /* 20 + 18 padding + 2 border = 40px, exactly the emoji/send height. */
      line-height: 20px;
      font: inherit; color: var(--fg); background: var(--bg); max-height: 96px; min-height: var(--field-h); outline: none;
      /* Keep the composer wide enough for 20+ characters on every screen. */
      min-width: 20ch;
    }
    textarea:focus { border-color: var(--accent); }
    textarea:disabled { opacity: .6; cursor: not-allowed; }
    .emoji-picker {
      position: absolute; left: 0; bottom: calc(100% + 8px);
      width: 220px; padding: 10px; border-radius: 16px; background: var(--bg);
      border: 1px solid var(--line); box-shadow: var(--shadow);
      display: none; grid-template-columns: repeat(6, minmax(0, 1fr)); gap: 6px;
    }
    .emoji-picker[data-open="1"] { display: grid; }
    .emoji-item {
      height: 34px; border: none; border-radius: 10px; background: transparent;
      cursor: pointer; font-size: 19px; line-height: 1;
    }
    .emoji-item:hover { background: var(--bubble-in); }
    .send {
      background: var(--accent); color: var(--primary); border: none; border-radius: 10px; height: var(--field-h);
      padding: 0 14px; cursor: pointer; font-weight: 600; white-space: nowrap;
    }
    .send:disabled { opacity: .5; cursor: not-allowed; }
    .send svg { display: none; }
    .panel[data-view="welcome"] .foot {
      min-height: 56px; border-top: 0; padding: 6px 12px 10px;
      align-items: center; gap: 8px;
    }
    .panel[data-view="welcome"] .emoji-toggle { display: none; }
    .panel[data-view="welcome"] .composer { min-width: 0; }
    .panel[data-view="welcome"] textarea {
      min-width: 0; min-height: 34px; max-height: 34px; padding: 7px 2px;
      border: 0; border-radius: 0; background: transparent; color: #fff;
      font-size: 11px;
    }
    .panel[data-view="welcome"] textarea::placeholder { color: rgba(255, 255, 255, .62); }
    .panel[data-view="welcome"] textarea:focus { border: 0; }
    .panel[data-view="welcome"] .send {
      width: 34px; height: 34px; padding: 0; border-radius: 50%;
      display: grid; place-items: center; background: #29292c; color: #c8c8ca;
    }
    .panel[data-view="welcome"] .send .send-label { display: none; }
    .panel[data-view="welcome"] .send svg { display: block; width: 18px; height: 18px; }
    @media (max-width: 768px) {
      .root {
        right: max(10px, env(safe-area-inset-right));
        bottom: max(10px, env(safe-area-inset-bottom));
      }
      .root[data-position="left"] { left: max(10px, env(safe-area-inset-left)); }
      .launcher-wrap { gap: 6px; }
      .launcher-shell {
        width: calc(100vw - 92px - env(safe-area-inset-left) - env(safe-area-inset-right));
        max-width: 250px; height: 58px; padding: 0 10px 0 16px; border-radius: 20px;
      }
      .launcher-text { font-size: 14px; max-width: 156px; }
      .launcher-send { width: 38px; height: 38px; }
      .launcher-send svg { width: 18px; height: 18px; }
      .launcher { width: 58px; height: 58px; }
      .launcher svg { width: 24px; height: 24px; }
      .badge {
        top: 3px; right: 3px; min-width: 18px; height: 18px;
        font-size: 10px; padding: 0 4px;
      }
      .panel {
        width: calc(100vw - 20px - env(safe-area-inset-left) - env(safe-area-inset-right));
        height: min(84vh, 620px); bottom: 64px; border-radius: 18px;
      }
      .head { padding: 14px; padding-top: max(14px, env(safe-area-inset-top)); }
      .body { padding: 14px; }
      .quick { padding: 0 10px 8px; }
      .foot {
        --field-h: 38px;
        padding: 8px;
        padding-bottom: max(8px, env(safe-area-inset-bottom));
      }
      textarea { padding: 8px 11px; }
      .send { padding: 0 12px; }
      .emoji-picker { width: min(220px, calc(100vw - 44px)); }
    }
    @media (max-width: 480px) {
      .root { right: max(4px, env(safe-area-inset-right)); }
      .root[data-position="left"] { left: max(4px, env(safe-area-inset-left)); }
      .launcher-shell {
        width: calc(100vw - 82px - env(safe-area-inset-left) - env(safe-area-inset-right));
        max-width: 220px; height: 52px; padding: 0 8px 0 14px; border-radius: 18px;
      }
      .launcher-text { font-size: 13px; max-width: 132px; }
      .launcher-send { width: 34px; height: 34px; }
      .launcher-send svg { width: 16px; height: 16px; }
      .launcher { width: 52px; height: 52px; }
      .launcher svg { width: 22px; height: 22px; }
      .panel {
        width: calc(84vw - env(safe-area-inset-left) - env(safe-area-inset-right));
        right: calc(8vw - 4px);
        height: min(86vh, 620px); bottom: 58px; border-radius: 18px;
      }
      .foot { --field-h: 36px; gap: 6px; padding: 6px; padding-bottom: max(6px, env(safe-area-inset-bottom)); }
      textarea { padding: 7px 10px; }
      .emoji-toggle { font-size: 16px; border-radius: 10px; }
      .send { padding: 0 9px; font-size: 13px; }
      .emoji-picker { width: min(200px, calc(100vw - 36px)); }
      .welcome-head { min-height: 43px; padding: 8px 10px 6px; }
      .welcome-view { padding: 0 10px; gap: 7px; }
      .welcome-hero { min-height: 160px; border-radius: 19px; }
      .welcome-prompt { min-height: 46px; padding: 9px 10px; }
      .welcome-start { min-height: 40px; }
      .panel[data-view="welcome"] .foot { min-height: 50px; padding: 4px 12px 8px; }
    }
  `;

  var EMOJIS = ['😀', '😂', '😍', '😎', '🤝', '👍', '🔥', '🎉', '❤️', '🙏', '👀', '😊'];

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

  function loadScriptConfig() {
    var script = document.currentScript || document.querySelector('script[src*="widget.js"]');
    var attrs = {};
    if (script) {
      attrs.api = script.getAttribute('data-api') || '';
      attrs.site = script.getAttribute('data-site') || '';
      attrs.locale = script.getAttribute('data-locale') || '';
      attrs.theme = script.getAttribute('data-theme') || '';
      attrs.style = script.getAttribute('data-style') || '';
      attrs.auto = script.getAttribute('data-auto');
      attrs.demoQueueStart = script.getAttribute('data-demo-queue') || '';
      attrs.demoQueueMin = script.getAttribute('data-demo-queue-min') || '';
      attrs.demoQueueMax = script.getAttribute('data-demo-queue-max') || '';
      attrs.demoQueueStep = script.getAttribute('data-demo-queue-step') || '';
      attrs.demoQueueInterval = script.getAttribute('data-demo-queue-interval') || '';
      attrs.demoQueueMinWait = script.getAttribute('data-demo-queue-min-wait') || '';
      attrs.demoQueueMaxWait = script.getAttribute('data-demo-queue-max-wait') || '';
      // The staged queue countdown is an opt-in showcase: it runs only when the
      // embed carries a data-demo-queue* attribute, so a real site connects the
      // visitor to a human without any artificial wait.
      attrs.demoQueue = Array.prototype.some.call(script.attributes, function (attr) {
        return attr.name.indexOf('data-demo-queue') === 0;
      });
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
      demoQueueActive: false,
      demoQueueAhead: 0,
      demoQueueDone: false,
      demoQueueWaitTimer: null,
      attempts: 0,
      faqPath: [],
      started: false,
      closed: false
    };
    this.storageKey = 'textai.visitor.' + (options.site || 'default');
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
      '    <span class="welcome-brand"><span class="welcome-star" aria-hidden="true">✦</span><span class="welcome-assistant"></span></span>',
      '    <button class="close welcome-close" type="button" aria-label="close">&#215;</button>',
      '  </div>',
      '  <div class="welcome-view">',
      '    <div class="welcome-hero"><h1 class="welcome-title"></h1></div>',
      '    <div class="welcome-prompt"></div>',
      '    <button class="welcome-start" type="button"></button>',
      '  </div>',
      '  <header class="head">',
      '    <div class="grow"><div class="title"></div><div class="sub"><span class="dot"></span><span class="status"></span></div></div>',
      '    <button class="close" type="button" aria-label="close">&#215;</button>',
      '  </header>',
      '  <div class="body"></div>',
      '  <div class="typing"></div>',
      '  <div class="quick" data-show="0">',
      '    <div class="quick-title"></div>',
      '    <div class="quick-list"></div>',
      '  </div>',
      '  <footer class="foot">',
      '    <button class="emoji-toggle" type="button" aria-label="Insert emoji">☺</button>',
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
      title: root.querySelector('.title'),
      sub: root.querySelector('.sub'),
      dot: root.querySelector('.dot'),
      status: root.querySelector('.status'),
      close: root.querySelector('.head .close'),
      body: root.querySelector('.body'),
      typing: root.querySelector('.typing'),
      quick: root.querySelector('.quick'),
      quickTitle: root.querySelector('.quick-title'),
      quickList: root.querySelector('.quick-list'),
      emojiToggle: root.querySelector('.emoji-toggle'),
      emojiPicker: root.querySelector('.emoji-picker'),
      input: root.querySelector('textarea'),
      send: root.querySelector('.send')
    };

    document.body.appendChild(host);
    this.bind();
  };

  Widget.prototype.bind = function () {
    var self = this;
    this.el.launcherShell.addEventListener('click', function () { self.toggle(); });
    this.el.launcher.addEventListener('click', function () { self.toggle(); });
    this.el.close.addEventListener('click', function () { self.toggle(false); });
    this.shadow.querySelector('.welcome-close').addEventListener('click', function () { self.toggle(false); });
    this.el.welcomeStart.addEventListener('click', function () { self.startChat(); });
    this.el.emojiToggle.addEventListener('click', function () { self.toggleEmojiPicker(); });
    this.el.emojiPicker.addEventListener('click', function (event) {
      var btn = event.target.closest('.emoji-item');
      if (!btn) return;
      self.insertEmoji(btn.getAttribute('data-emoji') || '');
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
    this.shadow.addEventListener('click', function (event) {
      if (self.el.emojiPicker.contains(event.target) || self.el.emojiToggle.contains(event.target)) return;
      self.closeEmojiPicker();
    });
  };

  Widget.prototype.setComposerEnabled = function (enabled) {
    this.el.input.disabled = !enabled;
    this.el.send.disabled = !enabled;
    this.el.emojiToggle.disabled = !enabled;
    if (!enabled) this.closeEmojiPicker();
  };

  Widget.prototype.applyConfig = function (config) {
    this.config = config;
    this.locale = detectLocale(this.options.locale || config.locale);
    this.t = LOCALES[this.locale] || LOCALES.en;
    this.el.title.textContent = config.title || this.t.title;
    this.el.sub.title = config.subtitle || this.t.subtitle;
    this.el.input.placeholder = config.placeholder || this.t.placeholder;
    this.el.send.querySelector('.send-label').textContent = this.t.send;
    this.el.welcomeAssistant.textContent = this.t.assistant || LOCALES.en.assistant;
    this.el.welcomeTitle.textContent = this.t.welcomeTitle || LOCALES.en.welcomeTitle;
    this.el.welcomePrompt.textContent = this.t.welcomePrompt || LOCALES.en.welcomePrompt;
    this.el.welcomeStart.textContent = this.t.welcomeStart || LOCALES.en.welcomeStart;
    this.el.launcherText.textContent = this.t.placeholder || LOCALES.en.placeholder;
    this.el.launcher.setAttribute('aria-label', this.t.launcher);
    this.el.launcherShell.setAttribute('aria-label', this.t.placeholder || LOCALES.en.placeholder);
    this.el.panel.setAttribute('aria-label', this.t.launcher);
    if (config.primaryColor) this.el.root.style.setProperty('--primary', config.primaryColor);
    this.el.root.setAttribute('data-position', config.position === 'left' ? 'left' : 'right');
    // "bar" keeps the input bar + round button; "bubble" keeps the round button
    // only. The default is "bubble"; anything else falls back to the bar skin.
    var style = this.options.style || config.style || 'bubble';
    this.el.root.setAttribute('data-style', style === 'bubble' ? 'bubble' : 'bar');
    this.el.emojiPicker.innerHTML = EMOJIS.map(function (emoji) {
      return '<button class="emoji-item" type="button" data-emoji="' + emoji + '" aria-label="Insert ' + emoji + '">' + emoji + '</button>';
    }).join('');

    var theme = this.options.theme || config.theme || 'time';
    this.applyTheme(theme);
    this.startThemeTimer(theme);
    this.setView(this.state.started ? 'chat' : 'welcome');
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
    var canShow = !this.state.closed && !this.state.demoQueueActive && faqs.length > 0;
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
    this.setView(this.state.started ? 'chat' : 'welcome');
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
  };

  Widget.prototype.startChat = function () {
    this.state.started = true;
    this.setView('chat');
    this.renderQuickReplies();
    this.scrollToEnd();
    if (!this.el.input.disabled) this.el.input.focus();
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
        return self.openSession().then(function () { self.connect(); });
      });
  };

  // Queue simulation for the demo sites. It is started by "talk to human",
  // never on open: the visitor browses the questions first, and only a transfer
  // request makes the widget sit through a random wait and then report a queue
  // of a hundred-odd people that counts down until an agent picks it up.
  Widget.prototype.startDemoQueue = function () {
    var self = this;
    if (this.state.demoQueueDone || this.state.demoQueueActive) return;

    var minQueue = parseInt(this.options.demoQueueMin, 10);
    var maxQueue = parseInt(this.options.demoQueueMax, 10);
    if (!(minQueue > 100)) minQueue = 120;
    if (!(maxQueue >= minQueue)) maxQueue = Math.max(minQueue, 199);
    var start = parseInt(this.options.demoQueueStart, 10);
    if (!(start > 100)) {
      start = Math.floor(Math.random() * (maxQueue - minQueue + 1)) + minQueue;
    }

    var interval = parseInt(this.options.demoQueueInterval, 10);
    if (!(interval > 0)) interval = 1000;
    var minWait = parseInt(this.options.demoQueueMinWait, 10);
    if (!(minWait > 0)) minWait = 3000;
    var maxWait = parseInt(this.options.demoQueueMaxWait, 10);
    if (!(maxWait > minWait)) maxWait = 9000;
    var totalWait = Math.floor(Math.random() * (maxWait - minWait + 1)) + minWait;
    if (totalWait >= 10000) totalWait = 9999;
    var ticks = Math.max(1, Math.ceil(totalWait / interval));
    var step = parseInt(this.options.demoQueueStep, 10);
    if (!(step > 0)) step = Math.ceil(start / ticks);

    this.state.demoQueueActive = true;
    // Before the queue is known the panel stays in the "connecting" state, so
    // demoQueueAhead is deliberately left at zero for this first phase.
    this.state.demoQueueAhead = 0;
    this.state.agentOnline = false;
    this.state.agentName = '';
    this.state.closed = false;
    this.setComposerEnabled(false);
    this.refreshStatus();
    this.renderQuickReplies();

    clearTimeout(this.state.demoQueueWaitTimer);
    this.state.demoQueueWaitTimer = setTimeout(function () {
      self.state.demoQueueWaitTimer = null;
      self.state.demoQueueAhead = start;
      self.refreshStatus();

      clearInterval(self.state.demoQueueTimer);
      self.state.demoQueueTimer = setInterval(function () {
        self.state.demoQueueAhead = Math.max(0, self.state.demoQueueAhead - step);
        if (self.state.demoQueueAhead === 0) {
          clearInterval(self.state.demoQueueTimer);
          self.state.demoQueueTimer = null;
          self.state.demoQueueActive = false;
          self.state.demoQueueDone = true;
          self.state.queueAhead = 0;
          self.state.agentOnline = true;
          self.setComposerEnabled(true);
          self.refreshStatus();
          self.renderQuickReplies();
          return;
        }
        self.refreshStatus();
      }, interval);
    }, totalWait);
  };

  Widget.prototype.api = function (path) {
    return (this.options.api || '').replace(/\/$/, '') + path;
  };

  Widget.prototype.wsURL = function (token) {
    var base = (this.options.api || '').replace(/\/$/, '').replace(/^http/, 'ws');
    return base + '/ws?role=visitor&token=' + encodeURIComponent(token);
  };

  Widget.prototype.syncIdentity = function () {
    var stored = null;
    try { stored = JSON.parse(localStorage.getItem(this.storageKey) || 'null'); } catch (err) { stored = null; }
    if (!stored || !stored.visitorId) stored = { visitorId: uid('vis') };
    this.identity = stored;
    this.persistIdentity();
  };

  Widget.prototype.persistIdentity = function () {
    try { localStorage.setItem(this.storageKey, JSON.stringify(this.identity)); } catch (err) { /* storage disabled */ }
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
        visitorId: this.identity.visitorId,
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
        self.identity.visitorId = session.visitor.id;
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
    var ws = new WebSocket(this.wsURL(this.state.session.token));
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
        if (this.state.demoQueueActive) break;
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
      case 'message.read':
        this.applyReadReceipt(frame.data);
        break;
      case 'typing.state':
        this.showTyping(frame.data);
        break;
      case 'conversation.assigned':
        if (this.state.demoQueueActive) break;
        this.state.agentName = (frame.data.agent && frame.data.agent.name) || '';
        this.state.agentOnline = true;
        this.refreshStatus();
        break;
      case 'conversation.queued':
        if (this.state.demoQueueActive) break;
        this.state.closed = false;
        this.refreshStatus();
        break;
      case 'conversation.closed':
        this.state.closed = true;
        this.setStatus(this.t.closed, false);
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
    if (this.state.demoQueueActive) {
      // Zero ahead means the random wait is still running and the queue size is
      // not known yet, so the visitor sees the transfer notice instead of "0".
      this.setStatus(this.state.demoQueueAhead > 0
        ? interpolate(this.t.queue, { n: this.state.demoQueueAhead })
        : (this.t.queueWait || LOCALES.en.queueWait), false);
      return;
    }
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
    this.el.typing.textContent = data.isTyping ? '···' : '';
    if (data.isTyping) {
      clearTimeout(this.state.typingTimer);
      this.state.typingTimer = setTimeout(function () { self.el.typing.textContent = ''; }, 4000);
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
    this.sendText(this.t.humanRequestMessage || LOCALES.en.humanRequestMessage);
    if (this.options.demoQueue) this.startDemoQueue();
    this.renderQuickReplies();
  };

  Widget.prototype.frame = function (message) {
    var row = document.createElement('div');
    row.className = 'row';
    row.setAttribute('data-who', message.senderType);

    var wrap = document.createElement('div');
    var bubble = document.createElement('div');
    bubble.className = 'bubble';
    // textContent keeps visitor and agent input inert, which removes any XSS
    // vector coming from the message body.
    bubble.textContent = message.content;
    wrap.appendChild(bubble);

    var meta = document.createElement('div');
    meta.className = 'meta';
    var clock = document.createElement('span');
    clock.textContent = new Date(message.createdAt || Date.now()).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
    meta.appendChild(clock);
    wrap.appendChild(meta);

    row.appendChild(wrap);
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

    if (live && message.senderType === 'agent' && !this.state.open) {
      this.state.unread += 1;
      this.renderBadge();
    }
  };

  Widget.prototype.findRow = function (key) {
    return this.el.body.querySelector('[data-id="' + key + '"], [data-client-msg-id="' + key + '"]');
  };

  Widget.prototype.setStatusIcon = function (meta, status) {
    var existing = meta.querySelector('.tick');
    if (existing) existing.remove();
    if (!status) return;
    var tick = document.createElement('span');
    tick.className = 'tick';
    tick.setAttribute('data-status', status);
    tick.textContent = status === 'sending' ? '⏱' : status === 'sent' ? '✓' : status === 'delivered' ? '✓✓' : '✓✓';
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

  Widget.prototype.applyReadReceipt = function (receipt) {
    if (receipt.by !== 'agent') return;
    var rows = this.el.body.querySelectorAll('.row[data-who="visitor"]');
    Array.prototype.forEach.call(rows, function (row) {
      var meta = row.querySelector('.meta');
      if (meta) {
        var tick = meta.querySelector('.tick');
        if (tick) {
          tick.setAttribute('data-status', 'read');
          tick.textContent = '✓✓';
        }
      }
    });
  };

  Widget.prototype.scrollToEnd = function () {
    var body = this.el.body;
    body.scrollTop = body.scrollHeight;
  };

  Widget.prototype.destroy = function () {
    this.stopHeartbeat();
    this.state.closed = true;
    clearTimeout(this.state.demoQueueWaitTimer);
    clearInterval(this.state.demoQueueTimer);
    if (this.themeTimer) clearInterval(this.themeTimer);
    if (this.state.ws) this.state.ws.close();
    if (this.shadow && this.shadow.host && this.shadow.host.parentNode) {
      this.shadow.host.parentNode.removeChild(this.shadow.host);
    }
  };

  var api = {
    __ready: true,
    instance: null,
    init: function (options) {
      var scriptConfig = loadScriptConfig();
      var merged = Object.assign({}, scriptConfig, options || {});
      if (!merged.api) merged.api = window.location.origin;
      if (!merged.site) merged.site = 'demo-site';
      var widget = new Widget(merged);
      widget.boot();
      api.instance = widget;
      return widget;
    },
    open: function () { if (api.instance) api.instance.toggle(true); },
    close: function () { if (api.instance) api.instance.toggle(false); },
    destroy: function () { if (api.instance) api.instance.destroy(); }
  };

  window.TextAI = api;

  var scriptConfig = loadScriptConfig();
  if (scriptConfig.auto !== 'false' && scriptConfig.site) {
    if (document.readyState === 'loading') {
      document.addEventListener('DOMContentLoaded', function () { api.init(); });
    } else {
      api.init();
    }
  }
})();
