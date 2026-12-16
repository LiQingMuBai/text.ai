# 打磨记录

每一轮：逐屏看原尺寸截图，写下最伤的三处，改，再截。

## dir-1.html · 第 1 轮 · 2026-12-15

截图：`polish/dir-1/round-1/`

    桌面 1440x900：全页 900px，共 1 屏
      桌面-01.png  图形 0  文字 1045 字  底色占 40%

最伤的三处（写到哪一屏、哪个元素）：
1. 导航/次要文字灰度太浅：`#8a8a86` 在白底只有 3.47:1，达不到 4.5:1 —— 读起来发飘。
2. 标签字号偏小：`11.5px` 与标注 13px 低于下限，收起态文案「Agent online · replies in a few minutes」也太长。
3. 关闭按钮 ✕ 用的 `#a9a79f` 比发丝线还浅，像个没做完的占位。

这一轮改了什么：
- 次要灰 `#8a8a86` → `#6b6b6b`（对比度 5.3:1）。
- `11.5px` → `12px`；标注 `.tag` 13px → 14px（过正文下限）。
- 关闭按钮色改 `var(--muted)`；状态文案收成大写短句 `AGENT ONLINE · ~2 MIN`。

## dir-2.html · 第 1 轮 · 2026-12-15

截图：`polish/dir-2/round-1/`

    桌面 1440x900：全页 900px，共 1 屏
      桌面-01.png  图形 1  文字 974 字  底色占 42%

最伤的三处（写到哪一屏、哪个元素）：
1. 暖灰家族整体偏浅：导航 `#9a8f80` 仅 3.01:1，lede、卡片说明、时间戳、图注全都发灰。
2. 时间戳 11px 低于标签下限；标注 `.tag` 13px 低于正文下限。
3. 头部状态行「Usually replies in a few minutes」太长（>28 字被判正文），12px 撑不住。

这一轮改了什么：
- 暖灰统一提到 `#7a6f61`（在暖纸 `#faf9f5` 上 4.66:1、白底 4.91:1），保留暖调不降温。
- 时间戳 11px → 12px；`.tag` 13px → 14px。
- 状态行收短为 `Usually replies in minutes` / `Agent online · replies fast`。

## dir-3.html · 第 1 轮 · 2026-12-15

截图：`polish/dir-3/round-1/`

    桌面 1440x900：全页 900px，共 1 屏
      桌面-01.png  图形 0  文字 1020 字  底色占 52%

最伤的三处（写到哪一屏、哪个元素）：
1. 导航/lede/卡片说明的 `#8a8a86` 只有 3.47:1，在这个高对比的墨黑版式里反而最弱。
2. 一批 11–11.5px 小字（状态行、时间戳、typing、右下标签）低于 12px 下限。
3. 聊天态快捷项三枚在 400 宽里换行成两行，把底部挤歪。

这一轮改了什么：
- `#8a8a86` → `#6b6b6b`（5.3:1）；`--muted` `#7a7a76` → `#6f6c64`。
- 11/11.5px → 12px；`.tag` 13px → 14px。
- 快捷项收短为 `Order status / Returns / Talk to a human` 并加 `white-space:nowrap`，不再换行。

### 追加 · 第 2 轮（compare 之后）· 2026-12-15

`design_lint compare` 报 dir-1↔dir-3 同族（浅·中性白 + `-apple-system` 标题、骨架相关 0.74）——
skins 三版挤在一个家族。按「撞了的那版换骨架或换来源」，把 dir-3 从浅底改切成**深墨底**：
- 底 `#0e0e10` / 面板 `#15151a` / 凹陷 `#1c1c22`；字转浅 `#f2f1ec`，灰 `#a9a49a`（面板上 7.3:1）。
- 条纹错位改用「浅字 + 金」，在深底上套印感更足；主按钮与发送键改金填充（深字 9.2:1）。
- 访客气泡反相（浅底深字），客服气泡用凹陷底 + 浅边，浮在深底上是两块可分的卡。
- 结果：dir-3 与 dir-1/dir-2 色板距离 0.57/0.58，彻底离开浅色家族；三版各占一族（记录纸 / 暖陶土 / 深墨金）。

## widget.js · 手机横竖屏适配 · 第 1 轮 · 2026-12-15

截图：`/tmp/review/land-*.png`（844×390 横屏 / 390×844 竖屏 × default·azure·warm）

逐屏看原尺寸截图，最伤的三处：
1. **横屏面板只剩半截高**：既有断点都是宽度查询（`max-width:768px` / `480px`），手机横屏宽度 > 768px 时全部失效，面板回落成桌面态的 `height:560px`＋`max-height:calc(100dvh - 104px)`，实测 body 区只剩 ~286px，两条气泡就撑满。
2. **横屏没有专属规则**：横屏缺 safe-area 收边，刘海一侧的面板会顶到圆角/挖孔；底部发送键贴着 home 指示条。
3. **误伤风险**：默认 transcript 皮肤是「裸输入框 + 大写 SEND 文字按钮」，若横屏统一把 `.send` 改成 40×40 圆钮会把它压变形。

这一轮改了什么（`web/widget.js` STYLE 末尾新增一段）：
- 加 `@media (orientation: landscape) and (max-height: 520px)`：面板改为**按高度铺满** `height: calc(100dvh - 16px - top - bottom)`、宽 `min(600px, 100vw - 16px …)`、贴右下角，并全套 `env(safe-area-inset-*)` 收边。
- 收紧 chrome：`.head` 内边距、`.foot` 底部 `max(8px, safe-area-bottom)`、`.welcome-view` / `.welcome-start` 压薄，emoji 选择器按视口收窄。
- 发送键/输入框的尺寸覆盖**只写 `.root[data-skin]`**：`textarea {min-height:40px}`、`.send {40×40}`、`.send svg {17×17}`，让四套皮肤变圆钮胶囊、默认 SEND 文字键不受影响；`font-size:16px` 防 iOS 聚焦缩放。
- 复核：横屏 body 高度 286→374px（844×390）、289→359px（667×375）；default/azure/warm 三皮肤 chat 与 welcome 截图正常，默认 SEND 标签保持。
