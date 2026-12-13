# TextAI Logo 重设计 · 三方向初稿（待用户选）

任务：重做 TextAI 品牌标记（mark）。沿用已固化的品牌资产：墨 `#0b0b0c`、金 `#d4af37` 两色，
纸白 `#fbfbfa`，系统字体；红色项目内禁用（危险语义用洋红 `#d946ef`）。
来源：`design-demos/brand-spec.md`＋`brand/svg/*`（现标记 = 墨圆角方块 + 两条金圆头线）。

范围：**标记本体**（tile 内容物的想法重做），交付含明/暗、反相、单色、16→128 尺寸，
横向 lockup（标记 + 字标），以及 favicon 可用性。字标 `TextAI` 沿用系统字体，分隔符换成各方向自己的核心字形。

## 三条逻辑各出两个候选 → 取三张做完整版

| # | 方向 | 逻辑 | 外观家族 | 完整版 | 截图 |
|---|---|---|---|---|---|
| A | 光标 I-beam | 最佳设计师线（Paul Rand 式「一个不可再分的形」的前置思考：先问这个品牌的动作是什么 → 是「打字」） | 细线排印：单件金线，横竖各一 | ✅ `dir-1.html` | `shots/dir-1.png` |
| A2 | 下划线＋光标 | 同线（更弱：一条底划线 + 光标，偏「输入框」） | 同族 | 备选 | — |
| B | 负形 T 气泡 | 现实参照线（Rand 的 IBM／ABC 单字母 + 负空间技法；参照 FedEx 箭头的「一眼看得出、说不出在哪」） | 实心块面：金色气泡面，墨色反刻 | ✅ `dir-2.html` | `shots/dir-2.png` |
| B2 | 引号 | 同线（把「消息」缩成一枚引号，纯标点符号做标记） | 同族 | 备选 | — |
| C | 报流三行 | 秒数轮盘线（抽到 IBM 8-bar 变长横杠的机制；现标记正是「两条横线」——直接长出来的那版） | 横杠堆叠：三行不等长，左对齐 | ✅ `dir-3.html` | `shots/dir-3.png` |
| C2 | 点阵光标块 | 同线（终端块光标 + 点阵，更「机器」） | 同族 | 备选 | — |

三张完整版分属细线、实心、横杠三个家族，互不撞；**B 是三张里「用力过头」的那一张**
（块面最重、最像贴纸）。三个方向共用同一块墨色 tile（rx 17/64），差别全在内容物——
这样 16px favicon、圆角头像、app icon 都能直接换，不动外围系统。

## 三张完整版共有的规格

- 画布 64×64，tile `rx=17`（≈26%），内容安全区 12–52。
- 金只出现在标记内部与字标分隔符；浅底上金（2.1:1）绝不用于正文/标签文字。
- 明／暗／反相／单色四态齐全；16 / 24 / 32 / 64 / 128 五个尺寸同屏可读。
- lockup 横向：tile + `TextAI`（系统字体）+ 该方向的核心字形做分隔符（取代旧的金竖线 `|`）。
- 每个方向都附「借的机制 / 自己长的部分 / form 来自」三行说明。

## 用户选择

**方向 B · 负形 T 气泡**（`dir-2.html`）。用户原话：「B · 负形 T 气泡」。
理由：一个形同时读作「气泡」与品牌首字母 T，16px 下辨识度最高，最像一枚真正的 app icon。

## 落地记录

方向 B 的正式几何已落地到 `brand/` 与 `web/`，源文件与位图全部按新几何重生成
（位图尺寸/格式与替换前逐一对齐，已 PIL 校验）。

选定方向 B 的正式几何（从 `dir-2.html` 提取，画布 64×64，tile `rx=17`）：
- 气泡面：`M17 15H47A6 6 0 0 1 53 21V39A6 6 0 0 1 47 45H27L17 55V45H17A6 6 0 0 1 11 39V21A6 6 0 0 1 17 15Z`
- T 笔画：`M25 26.5h14` + `M32 26.5V41`，`stroke-width 5.6`，圆头。
- 默认：墨 tile + 金气泡面 + 墨 T。反相：金 tile + 墨气泡面 + 金 T。
- 单色墨：气泡面墨、T 纸白（浅底用）；单色纸：气泡面纸白、T 墨（深底用）。

替换清单：
- `brand/svg/*`（15 个）：`textai-mark`、`-inverse`、`-mono-light`、`-outline`、`textai-avatar`、
  `textai-avatar-inverse`、`textai-lockup-horizontal`、`-inverse`、`textai-lockup-stacked`、`-inverse`、
  `og-image-1200x630`、`twitter-card-1200x628`、`facebook-cover-851x315`、`linkedin-banner-1584x396`、
  `x-header-1500x500`、`youtube-banner-2560x1440`。标记类保持 `viewBox="0 0 64 64"` 仅改
  width/height；lockup/横幅用嵌套 `<g transform="scale(k)">`（k=目标尺寸/64）包住 64 单元几何，
  外框尺寸与替换前一致。
- `brand/png/*`（19 个）：favicon-16/32/48/64、textai-mark-32/64/128/256/512/1024、
  android-chrome-192/512、apple-touch-icon-180、maskable-512、lockup-horizontal/-inverse/@1600、
  lockup-stacked-inverse。
- `brand/social/*`（20 个）：6 张横幅 + 14 个 profile icon（discord/slack/telegram/whatsapp/github 等）。
- `brand/favicon.ico`（16/32/48/64 四尺寸）。
- `web/`：`index.html`（favicon data URI、导航 brand、页脚 brand）、`platform.html`（favicon、登录 brand、
  rail brand）、`admin/index.html`（favicon）、`admin/admin.css`（`.brand-mark` 背景 data URI）——
  内联统一为 32 单元版（rect `rx=8.5`，面路径为 64 版减半，T `M12.5 13.25h7M16 13.25V20.5`，
  `stroke-width 2.8`）。
- `web/assets/og-image.png`（1200×630）。

字标 `TextAI` 沿用系统字体与金竖线 `|` 分隔符（方向 B 未改动字标部分）。

