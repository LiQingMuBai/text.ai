# 方向选定 · TextAI 客服对话框

## 展示了哪几版

| 上屏 | 名字 | 逻辑 | 家族 | 截图 |
|---|---|---|---|---|
| Dir 1 | 电传线报 Wire Transcript | 最佳设计师（Experimental Jetset） | 浅纸 + 等宽，无气泡 | `shot-dir-1.png` |
| Dir 2 | 值班台 Front Desk | 现实参照（Intercom messenger） | 浅骨白产品面 + 气泡 | `shot-dir-2.png` |
| Dir 3 | 终端会话 Live Terminal | 秒数轮盘 #16（terminal-core） | 深炭黑 + 等宽 | `shot-dir-3.png` |

初稿 HTML：`dir-1.html`、`dir-2.html`、`dir-3.html`；方向卡：`directions.md`；打磨记录：`polish-log.md`。

## 用户选择（原话）

> Dir 1 · 电传线报 Wire Transcript

## 定稿落点

`web/widget.js` 的 `STYLE` 与面板模板/欢迎态渲染（`//go:embed all:web` 编入二进制，改后需重新 `go build` 部署）。
保留全部既有功能：WebSocket 实时收发、i18n（8 语言）、图片消息、已读/送达、排队/离线、快捷问题、转人工、会话评价、收起入口。
