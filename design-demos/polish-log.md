# polish-log · TextAI 重设计三方向初稿

工具说明：本机未装 Python 版 playwright，`polish.py shot` / `design_lint.py` 均跳过。改用 headless Chrome 逐屏截图并**亲眼查看**（Read 打开 png），人工替代脚本体检。官方建议补装：`pip install playwright pillow && playwright install chromium`。

每个方向：构建者先出稿 → 截图看 → 写下最伤三处 → 改 → 再看。以下为第一轮看后改掉的问题。

## Dir 1 · 仪器面板（深色 + 霓虹青）
第一轮看后最伤的三处：
1. Agent load 的 `18 / 24 · 82%` 在 74px 列里折成两行 → 加宽数值列 + `nowrap`，五行恢复单行对齐。
2. 折线图末位轴标 `23:00` 居中锚点被右边缘裁掉 → 首/末刻度改 start/end 锚点（console 与 site 一并修）。
3. Inbox 访客档案键值塌成两行 → kv 栅格 `1fr auto` 改为 `auto 1fr` 并加宽列。
附带：轴标 11px 违反「标签 ≥12px」→ 提到 12px 并加左内边距（直方图 `2000/1000` 不再被裁）。

## Dir 2 · 数据年报（浅底印刷）
1. 漏斗条/负载条的彩色填充是 inline `<span>`，宽高不生效 → 图表退化成灰槽。加 `display:block` 修复。
2. Inbox 视图切换失效（`.view{display:block}` 覆盖 `hidden`）→ 改 `.view{display:none}` + `.active` 类。
3. 窄屏整页横向溢出（`.rail` 作网格项缺 `min-width:0`，撑到 979px）→ 补 `min-width:0` / `overflow-x:hidden`，回归 `scrollWidth == clientWidth`。

## Dir 3 · 精密控制台（深色 + 去饱和靛）
1. Agent-load 横向条填充不渲染（同样是 inline span 宽高被忽略）→ 补 `display:block`。
2. 375px 横向溢出（命令条/导航不收窄）→ 搜索文字 ellipsis、`⌘K` 组 `margin-left:auto`、`@560px` 隐藏次要标签；回归 400–1440 全 `scrollWidth == innerWidth`。
3. 多处标签 9–11px 低于硬约束 → 批量提到 12px（含 SVG 内文本）。

## 我的复核（主设计者）
三张深/浅对比成立，骨架互不相同：Dir 1 是密集仪器栅格 + 脉冲轴；Dir 2 是报头 + 巨号数字行 + 规则线分栏；Dir 3 是宽阔文字 Rail + 命令面板 + 扁平面板网格。信号色分别为青 / 蓝 / 靛，不挤在同一外观家族。均无红色；数值统一等宽 + tabular-nums；演示数据均已标注 `sample data`。

## 认得出测试（与真实参照并排）
- Dir 3 vs `refs/linear.png`：只借了「键盘优先 + 扁平发丝面板」机制；表达层（靛紫发光、圆角卡片）已被替换为石墨 + 平涂，不构成翻版。
- Dir 1 vs `refs/te_small.png`：只借了「功能刻字 + 同功能分组」机制；机身米白塑料质感未借。
- Dir 2 vs `refs/ref-annual-report.png`：只借了「数字三段式层级（巨号 / 单位贴基线 / 规则线）」机制；原作的赤橙与地铁色未借。

## 未解决 / 待确认
- Dir 2 左侧导航用了 01–07 编号，属「模板装饰」黄灯边缘；判定为报告式章节编号，暂留，待方向选定后按用户意见处理。
- Dir 1 主题切换提供了浅色变体，但视觉未针对浅色单独打磨（浅底 signal 换深青以保对比度）。

## 落地 · 把 Dir 2「数据年报」搬进生产控制台

范围（只动三个文件，admin.js 未改）：
- `web/assets/theme.css`：重写 token。radius 收敛到 2px、阴影压平，新增 `--rule` / `--rule-strong` / `--mono`；原有变量名全部保留（`demo.html` 依赖）。
- `web/admin/admin.css`：完整重写（661 行）。浅色 rail + 发丝右分隔、报头 2px ink 底线、统计度量带（无边框单元 + 发丝左分隔 + 等宽巨号 + ink 下划）、方形按钮/tab/输入框、agent 气泡由靛蓝改 ink 填充、消息区纸底、表格规则线头 + 极浅 ink 斑马、所有数值面等宽 tabular-nums。id/class 契约（`[data-active]`、`[data-who]`、`[data-online]`、`[data-status]` 等）全部保留。
- `web/admin/index.html`：仅更新两个 `<link>` 的 `?v=` 缓存戳。

截图（headless Chrome，1440 与 900 两档）：
- `/Users/masion/TextAI/design-demos/dir-2/console-impl.png`（1440 宽；含 login / inbox / settings / marketplace 四屏）
- `/Users/masion/TextAI/design-demos/dir-2/console-impl-900.png`（900 宽）

亲眼看图后修掉的问题：
1. `.presence-dot` 的绝对定位规则误写成通用选择器，连带把顶栏自己的状态点也绝对定位出屏（顶栏「● 名字」绿点消失）→ 收窄为 `.avatar .presence-dot`，顶栏点恢复内联。
2. 列表头像的在线点：原 CSS 只有 8px 居中灰点、`[data-online]` 无任何样式（在线永远不变绿）→ 改为头像右下角标（12px + 2px paper 描边），并补齐 `[data-online='1']` 绿点，恢复 admin.js 的本意。
3. 静态预览里 login 卡因 `.login{min-height:100vh}` 被裁到框外不可见 → 预览内加 `.preview-frame .login{min-height:0;height:100%}`，登录卡可看，视觉确认干净（2px ink 顶线、ink+gold 标、方形输入与主按钮）。

复检结论：rail 浅色可读、统计带读作度量带、agent 气泡为 ink、全站无红色、切角锐利、1440 与 900 宽均无横向溢出。

未解决 / 待确认：
- 元信息字号仍沿用 11px（`.conv .time`、`.msg-meta`、`.detail-count` 等），与产品现状一致；若要按 Dir 2 的「标签 ≥12px」收紧，需另行确认。
- `web/admin/index.html` 的脚本 `?v=` 未动（admin.js 未改）。

---

## 落地 · Dir 2「数据年报」搬进正式营销站（web/index.html + site.css + site.js）

把已选定的 Dir 2「数据年报」视觉语言写进真实站点，保留全部产品文案与既有 i18n 系统。

改动文件（仅这三个）：
- `/web/index.html`：整页重写为年报结构——报头导航（内联 SVG 标 + Build/Distribute/Products/Company 大菜单，沿用 `.nav-trigger`/`.nav-panel` 悬停机制）、Hero（左 01–06 编号 rail + 右标题）、**新增「实时指标」带**（6 个巨号数字）、**新增「控制台预览」区**（命令条 + 侧栏 + 报头 + 3 巨号 + 手绘内联 SVG 折线 + 右列队列/SLA/站点）、产品（`Fig. NN` plates）、更新（cards）、嵌入（code-card + 三步）、定价（3 套餐 + Telegram 链接）、合作、CTA、页脚。保留全部 `<meta>`、`<link rel=stylesheet ?v=20261213>`、`<script src=/assets/site.js?v=20261213a>`、widget 嵌入片段、`<html lang=en data-theme=light>` 与 `#themeBtn` 内联切换脚本。
- `/web/assets/site.css`：整表重写为 Feltron 年报语言——纸底 `#fbfbfa`/墨 `#0d0d0e`/信号蓝 `#1f6feb`，深色同构；0 圆角、发丝分隔线、数字一律等宽 + `tabular-nums` 的三段式（巨号 + 基线单位 + 1px 墨线）；报头、编号章节头（蓝号 + 粗 h2 + 右对齐等宽 aside + 粗底线）、`Fig. NN` 脚注。危险色用洋红 `#d946ef`，警示用琥珀；金色仅作填充/点/发丝，绝不作浅底文字。断点 1000px / 560px，所有栅格子项 `min-width:0`。
- `/web/assets/site.js`：仅在 `en` 与 `zh-CN` 两表**追加**新键（未删改任何在用键）。新增键：`live.title`、`live.scope`、`live.{active,first,resolve,cont,csat,queue}.{label,num,unit,delta}`（resolve 无 unit）、`console.title/aside/lede`、`console.cmd.{title,scope,live}`、`console.rail.{overview,inbox,conversations,agents,knowledge,reports,settings}`、`console.mast.{title,issue}`、`console.m{1,2,3}.{label,num}`、`console.side.{queue,sla,sites}`、`console.sla.{breaching,risk}`、`console.fig`、`pricing.aside`。

截图：`design-demos/dir-2/site-impl-1440.png`（1440 直出）、`site-impl-390.png`（真 390：headless 在 macOS 会把 ≲500px 窗口夹宽导致右侧裁切，改用 390px iframe 真实排版后截取）。

看后改掉的三处：
1. 窄屏控制台命令条横向滚动把最右「● 128 connected」实时指示裁掉 → ≤560px 改为 `flex-wrap:wrap`，指示全部可见。
2. 控制台三巨号在标签折行时基线不齐 → `.pv-metrics` 加 `align-items:end`，数字与 1px 墨线齐平。
3. Hero 元信息分隔点换行时行首出现孤点 → 分隔符由 `:not(:first-child)::before` 改为 `:not(:last-child)::after`（尾随点）。

核验：无红色；数字全部等宽 + tabular-nums；Hero 不裁切；指标带与控制台预览均正常渲染（含折线/面积/虚线对照/蓝点峰值）；1440 与真 390 均 `scrollWidth == clientWidth`（无横向溢出，命令条/代码块为受控滚动区）；浅/深两套均正常（深色经 iframe 注入 `data-theme=dark` 验证）；大菜单面板打开正常；`≤1000px` 正确隐藏 `.nav-menu`。

未解决 / 刻意留白：
- `.nav-menu` 在 ≤1000px 隐藏后无汉堡入口（沿用既有结构，未新增移动端菜单，超出本次范围）。
- 产品 mock 里的英文人名/站点等为演示占位，不参与 i18n（与原实现一致）。
- 控制台预览为静态 HTML 复刻，不可交互（按需求 non-interactive）。
