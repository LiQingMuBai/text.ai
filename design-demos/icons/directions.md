# 后台图标 · 三方向初稿（待用户选）

任务：TextAI 控制台图标重做，取向「更面向数据分析人员」。
沿用项目已定方向 Dir 2「数据年报 Data Annual Report」（纸白 `#fbfbfa` / 墨黑 `#0d0d0e` / 唯一信号蓝 `#1f6feb`；红色禁用；品牌金只做填充与发丝线）。

范围：9 枚 —— 会话 inbox、实时大盘 dashboard、报表分析 reports、审计日志 audit、站点配置 settings、应用市场 marketplace、空会话 chat-empty、发送图片 image、外链 link。
（对应现有实现：`web/admin/admin.js` 的 `ICONS`、`CHAT_EMPTY_ICON`，以及 `web/admin/index.html` 的 upload-toggle 内联图标。）

## 三条逻辑各出两个候选 → 取三张做完整版

| # | 方向 | 逻辑 | 外观家族 | 完整版 | 截图 |
|---|---|---|---|---|---|
| A | 数据形状 Glyph-as-Chart | 最佳设计师线（Tufte／Feltron 数据图形传统） | 细线制图：1.5px 方角墨线，每枚恰一处蓝锚点 | ✅ | `shots/dir-a.png` |
| A2 | 折线优先 | 同线 | 同族（更偏时序） | 备选 | — |
| B | 实心剪影 Solid Pictogram | 现实参照线（公共符号／Isotype 实心统计图形） | 实心块面：无发丝线，最小边 2.0px | ✅ | `shots/dir-b.png` |
| B2 | 反相实心 | 同线 | 同族（默认负形，选中才反相） | 备选 | — |
| C | 双色对照 Two-tone Diff | 秒数轮盘线（差异图语法） | 双色并置：墨线稿 ＋ 蓝实心件各约四成 | ✅ | `shots/dir-c.png` |
| C2 | 墨实心／蓝线稿 | 同线 | 同族（主次互换） | 备选 | — |

三张完整版分属细线、实心、双色三个外观家族，互不撞；**B 是三张里「用力过头」的那一张**（块面最重、密度最高）。

## 三张完整版共有的规格

- grid 24×24，safe area 3–21；继承 theme.css 的 `--radius: 2px` 方角气质。
- 蓝色只用一个语义：**当前值**。A 是一处锚点，B 是一件实心件，C 是约四成块面。
- 明暗双色实景均已出（截图内 rail mockup）；暗色蓝走 theme.css 的 dark 步进 `#5a97ff`。
- 全套 9 枚在 48 / 28 / 21 三个尺寸下同屏可读（截图内每枚三尺寸并排）。

## 用户选择

**原话**：「dir-a」

选定 **A · 数据形状 Glyph-as-Chart**。

## 落地记录

- `web/admin/admin.js`：`ICONS`（7 枚）与 `CHAT_EMPTY_ICON` 换成 Dir A 画法；抽出 `SVG_OPEN` 常量统一 1.5px 方角规格。
- `web/admin/admin.css`：新增 `.ic-line` / `.ic-solid` / `.ic-dot` 三个蓝色锚点类，取 `--primary` 以便跟随明暗主题。
- `web/admin/index.html`：composer 的 upload-toggle 内联图标换成 Dir A 的「方框图 + 蓝太阳」。
- 版本戳 `?v=20261213c`。
- 已交叉编译并部署到预览环境 `preview.et42x.xyz`（PM2 id 10，`/opt/textai-preview/`），二进制 SHA256 `2720ab7bb2aaa84bb8bda16f5c0fde196add120b64e7d97e5c7e45e245fbc0f4`，旧版备份 `textai.bak.20261213224439`（`b5465f5f…`）。

