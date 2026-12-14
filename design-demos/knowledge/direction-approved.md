# 方向已定 · Knowledge 知识库页（TextAI 客服后台）

## 三方向门：走豁免条款

本页**没有重跑三方向门**，依据 skill 窄桥第 3 条的豁免项
「**同一项目内已选定方向后的迭代**」。

理由：

- TextAI 客服后台（分析师工作台）的视觉方向已在 `../direction-approved.md` 获批并落地：
  **Dir 2 · 数据年报 Data Annual Report**（Feltron 传统：巨号数字 + 单位贴基线 + 规则线报表）。
- 该语言已经写进生产文件 `web/admin/admin.css` / `web/assets/theme.css` 并在线上运行。
- Knowledge 只是这套已定语言里的**一个新视图**，视觉方向不构成新决策；再出三个「新视觉方向」
  会直接破坏产品一致性。

因此本次只做**同一语言内的版面设计**（知识库工作台的栏目结构、图表、明细表），不重新选风格。

## 沿用（不得偏离）

- 纸白 `--bg:#fbfbfa` / 面板白 `--surface:#fff` / 墨黑 `--fg:#0d0d0e` / 唯一信号蓝 `--primary:#1f6feb`。
- 0 圆角；发丝线切割；卡片 1px 线 + 2px 墨顶线；表头 2px 墨底线 + 极浅墨斑马。
- 数字一律等宽 `--mono` + `font-variant-numeric: tabular-nums`，巨号 + 单位贴基线 + 墨下划线三段式。
- **红色项目内禁用**：正常=success teal、待更新/陈旧=warning 琥珀、草稿=muted。
- 全部图标原创 SVG（1.5px 线）；演示数据标注 `sample data`。

## 本次新增的版面决策（语言之内）

- 三栏之外用**左目录栏（黏性）+ 右报头/图表/明细表**，对应「知识库」的心智模型。
- 主题元素：把「自助解决」这一业务结果搬进页面 —— 分类命中横条 + 知识命中漏斗
  （Sessions → Self-served → Escalated → Resolved），与 `../spec.md` 的 containment 数据对齐。

## 落地目标（真实项目，后续）

- `web/admin/index.html`：新增 `<main class="settings" id="knowledge">` 视图 + 导航项。
- `web/admin/admin.css`：追加 `.kb-*` 一段。
- `web/admin/admin.js`：`BUILTIN_VIEWS` 增 `knowledge`，接入导航与渲染。

## 来源

- 品牌规范：`../brand-spec.md`
- 已定方向：`../direction-approved.md`
- 内容 spec：`spec.md`
- 打磨日志：`polish-log.md`
