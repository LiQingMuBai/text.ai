# 方向已定 · Dir 2 数据年报 Data Annual Report

## 展示过的版本

三方向完整初稿（各含 `console.html` + `site.html` + 截图）已一并摆出：

| 方向 | console 截图 | site 截图 | 温度 |
|---|---|---|---|
| Dir 1 · 仪器面板 Instrument Panel | `dir-1/shot-console.png` `dir-1/shot-inbox.png` | `dir-1/shot-site.png` | 大胆 |
| Dir 2 · 数据年报 Data Annual Report | `dir-2/shot-console.png` | `dir-2/shot-site.png` | 安静 |
| Dir 3 · 精密控制台 Precision Cockpit | `dir-3/shot-console.png` | `dir-3/shot-site.png` | 中性 |

备选（未做成完整版）：A4 企业数据表（IBM Carbon）、A5 Swiss Monochrome（Vercel 谱系）、A6 民国书衣。

## 用户选择

**原话**：「数据年报 Data Annual Report」

选定 **Dir 2 · 数据年报 Data Annual Report**（最佳设计师线 · Nicholas Felton / Feltron 年报传统）。

## 该方向的落地规格

- **视觉语言**：纸白 `#fbfbfa` 底 + 墨黑 `#0d0d0e` 字 + 唯一信号蓝 `#1f6feb`（链接/选中/正向强调）。
- **借的机制**：数字三段式层级（巨号数字 + 单位贴基线小字 + 规则线）；报头先给一行巨号指标，下面才是分栏图表与脚注。
- **自己长的部分**：不拿 Feltron 的赤橙/地铁色；排版本身是主角。
- **品牌资产**：墨黑圆角方 mark + 两条金规则（沿用 `brand-spec.md`）；金色只做填充/圆点/发丝线，浅底不当文字色；红色禁用。
- **数字**：等宽 + `font-variant-numeric: tabular-nums`。
- **form 来自内容的哪里**：客服运营每天每班次本来就要出的那份数报。

## 落地目标文件（真实项目）

- `web/index.html` + `web/assets/site.css`（官网）
- `web/admin/index.html` + `web/admin/admin.css`（分析师工作台）
- `web/assets/theme.css`（共享 tokens）
- 因 `go:embed` 把 `web/` 编进二进制，改完需重新 `go build`。

## 来源

- spec：`spec.md`
- 方向卡：`directions.md`
- 打磨日志：`polish-log.md`
- 品牌规范：`brand-spec.md`
