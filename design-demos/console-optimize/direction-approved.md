# 方向确认 · 公司控制台全局视觉语言统一升级

**用户原话（2026-12-21）**：`Dir 2 · 「Linear 暗场」（中性偏大胆）`

**选定方向**：Dir 2 — B1 Linear 暗场（`dir-2.html`）

- 机制借自 Linear 的深色产品界面：发丝线分隔 + 紧凑负字距字阶 + 悬浮层承载次要信息 + 键盘优先（⌘K 常驻）；区块是低对比的微凸 bento 块，而非描边卡片。
- 只借机制不借外观：不取 Linear 的蓝紫品牌色与发光渐变；底色近黑 `#0b0c0e`、发丝线 `#1c1f24`，强调色为去饱和金 `#c8a94a`，字体 Inter + 等宽数字。金只做唯一信号。
- 展示的初稿：`dir-1.html`（A1 钢制硬件控制台）、`dir-2.html`（B1 Linear 暗场）、`dir-3.html`（C2 日式密排）。截图：`shot-dir-1/2/3.png`、`shot-dir-1/2/3-s1.png`、`-s2.png`、`-full.png`。
- 备选（未做完整版，看中可补）：A1-原案 Vignelli 冷近白网格、A2 Tufte 数据密度、B2 Intercom 三栏、C1 电影感暗场可视化。

**落地范围（用户原话，2026-12-21）**

- 落地范围：**全站统一**——改全局 token，marketing 站、控制台、访客挂件三端一起换。
- 主题模式：**深色为主 + 浅色同步升级（推荐）**。

对应改动文件：

- `web/assets/theme.css`（控制台与 demo 页共享的 token 源：深色为主，浅色同步升级）
- `web/assets/site.css`（marketing 站 token 对齐；信号色由蓝 `#1f6feb` 改为金 `#8a6a12`）
- `web/admin/admin.css`（去掉本地硬编码的 `--primary-ink`，改由 theme.css 提供两级金）
- `web/admin/index.html`（`<html data-theme="dark">`）
- `web/admin/admin.js`（`preferredTheme()` 改为恒定 dark-first）
- `web/widget.js`（挂件 Shadow DOM 基础中性色对齐）
