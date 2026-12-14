# 打磨记录

每一轮：逐屏看原尺寸截图，写下最伤的三处，改，再截。

## knowledge.html · 第 1 轮 · 2026-12-14

截图：`polish/knowledge/round-1/`（polish.py 首屏）＋ `polish/*.png`（高视口全页：desktop-light / desktop-dark / mobile-light / zoom-rail）

    桌面 1440x900：全页 900px，共 1 屏
      桌面-01.png  图形 0  文字 1252 字  底色占 20%
    手机 390x844：全页 844px，共 1 屏
      手机-01.png  图形 0  文字 587 字  底色占 20%

最伤的三处（写到哪一屏、哪个元素）：
1. 左 Rail 的 Agents 图标（人形 + 两条弧线）在 1:1 下读成数字「3」，和第 3 个位置的序号撞车。
2. 左栏「New article」整块高饱和蓝，比整页的数据还响——Dir 2 的方向是数据当主角，按钮抢戏。
3. 小字跌破可读性下限：条目路径 11px、占比 11–11.5px、teal「Published」药丸对比度只有约 3.2:1。

另外：手机端分类横条的名称被截断（「Shipping & re…」）。

这一轮改了什么：
- Agents 图标重画：人像 + 一颗信号蓝四角星，去掉那两条会被读成「3」的弧线。
- 「New article」由实心蓝改描边按钮（新增 `.btn.outline`），ink 边框 + 纸白底，动作还在但不抢数据。
- 字号提到下限：路径 11→12、药丸 11.5→12、页脚 11.5→12、侧栏小标题/分组/占比 11→12、导语 13.5→14；`.pill.p-pub` 文字色改用新增的 `--success-ink`（#0a6b62，白底对比度 ≈ 5.6:1），警示色 `--warning` 由 #b06a00 压深到 #8a5200。
- 手机端横条名称列 112→138px。

## knowledge.html · 第 2 轮 · 2026-12-14

截图：`polish/round-2/`

    desktop-light.png / desktop-dark.png   1440x2400（全页）
    mobile-light.png  / mobile-dark.png    390x2900（全页）
    zoom-rail.png / zoom-table.png / zoom-topbar-mobile.png / zoom-side-mobile.png / zoom-bars-mobile.png / zoom-actions.png

控制台外壳是刻意 `height:100vh` + 内部滚动的，所以固定高度的截图只到首屏；
这一轮的复核用高视口（1440×2400 / 390×2900）把整页渲染出来再截。

最伤的三处：
1. 手机端顶栏六项指标横向溢出，「3,056」被切在右边缘——静态稿里看着像坏了。
2. 手机端分类树两列，8 个分类里有 3 个被省略号截掉（「Shipping & re…」「Account & secu…」「Troubleshooti…」）。
3. 主题切换按钮是个文字字形「◐」，1:1 下是一团浑浊的半圆，不是原创图标。

另外：手机端横条轨道只剩约 80px，图表被压扁。

这一轮改了什么：
- ≤900px 把指标带改成 3×2 网格（.stat:nth-child(3n+1) 去掉左边线），六项全部可见，不再横向溢出。
- ≤680px 分类树回到单列，名称完整；横条改成「名称 + 数值一行、轨道占满第二行」的堆叠版式，轨道从约 80px 涨到整行宽。
- 主题切换换成 1.5px 描边的半圆原始 SVG（`.btn.icon-only svg` 18px），和 select / Sign out 的高低一致。
- 复核：桌面浅/深、手机浅/深四张全页 + 六张 1:1 局部，找不出下一轮值得改的三处。

## knowledge.html · 收工体检 · 2026-12-14

截图：`polish/final/`

`design_lint.py check` 第一遍亮了两盏红灯，都是真的，逐条改掉：

1. 🔴 正文字号低于下限 9 处 —— 其中 6 处是明细表里的文章标题（13px、超过 28 字）。
   把 `.kb-table td` 由 13px 提到 14px（表头仍是 12px 标签），密度略降、可读性回到正文下限。
   另外 3 处是真图注/页脚（报头右上角、图卡右侧说明、状态页脚），它们**本该**小于正文，
   所以按语义改成 `<small>` / `<footer>`，不是换符号躲检测。
2. 🔴 对比度不够 12 处 —— 两个根因：
   - `--muted` #6f6f72 压在墨斑马 `--surface-2` 上只有 4.47:1 → 压深到 #66666a（斑马上 ≈ 5.1:1）。
   - 左侧树选中项用信号蓝 `--primary` 文字压在 `--primary-soft` 上只有 4.48:1 →
     新增 `--primary-ink`（浅底 #1a63d8 / 深底 #8ab8ff）专供文字，填充仍用 `--primary`，
     和 `--success` / `--success-ink` 同一套分法。

复检：✅ 红灯清零。剩下的两盏黄灯是 Dir 2 刻意要的——全大写拉字距小标签、等宽小字标签
（沿用线上 `web/admin/admin.css` 的页眉语言），以及系统字体当 display（与线上控制台保持一致）。

    收工四件事：polish ✓  offline（无外部资源，不适用）  design_lint check ✓  ledger add ✓  learn harvest ✓
