# 方向已定 · 平台控制台

## 展示过的版本

三方向完整初稿（各含完整单文件 HTML + 桌面/移动截图）已一并摆出：

| 方向 | 骨架 | 温度 | 桌面截图 | 移动截图 |
|---|---|---|---|---|
| Dir 1 · 台账 Ledger | 单栏纵向报告流 + 行内天数条 | 安静 | `shot-dir-1.png` | `shot-dir-1-mobile.png` |
| Dir 2 · 矩阵 Matrix | 左窄栏 + bento 面板网格 | 中性 | `shot-dir-2.png` | `shot-dir-2-mobile.png` |
| Dir 3 · 寿命盘 Portfolio | 深色全屏甘特时间轴 | 大胆 | `shot-dir-3.png` | `shot-dir-3-mobile.png` |

备选（未做成完整版）：A Plausible 式极简、B 吕敬人书卷式、C 宋刻本档案台账。

## 用户选择

**原话**：「Dir 2 矩阵 Matrix」

选定 **Dir 2 · 矩阵 Matrix**（秒数轮盘 web #17 Functional Brutalism / Are.na 栅格 + 卡 4 Grafana 面板尺寸随重要性）。

## 落地规格

- **视觉语言**：纸色 `#f1f1ef` 底 + 白面板 `#fff` + 墨黑 `#0b0b0c` 字 + 唯一信号蓝 `#1a63d8`；圆角全归零，1px 灰线切割。
- **借的机制**：发丝灰线切割 + 系统字 + 信息密度优先；面板尺寸随重要性（KPI 条 → 双栏面板 → 明细表）。
- **自己长的部分**：不拿 Are.na 纯灰社交气质与默认链接蓝；危险语义用洋红 `#d946ef`、临界用琥珀 `#f5a524`，金色只做圆点/发丝线。
- **数字**：等宽 + `font-variant-numeric: tabular-nums`。
- **form 来自内容的哪里**：多租户 = 一张「公司 × 维度」的矩阵表；到期分布天然是直方图。
- **响应式**：1440×900 主战场；≤1024 窄栏转横向顶栏；≤680 双列 KPI、表格横向滚动、页脚纵排。

## 落地目标文件（真实项目）

- `web/platform.html`（平台控制台主体；登录页保持原有极简登录，不在本次范围）。
- 因 `go:embed` 把 `web/` 编进二进制，改完需重新 `go build` 并重部署 `/opt/textai-mt/`。

## 来源

- spec：`spec.md`
- 方向卡：`directions.md`
- 打磨日志：`polish-log.md`
- 品牌规范：`../brand-spec.md`
