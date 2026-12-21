# 打磨记录 · 公司控制台全局视觉语言统一升级

每一轮：逐屏看原尺寸截图，写下最伤的三处，改，再截。

## 三方向初稿 · 第 1 轮 · 2026-12-21

截图：`shot-dir-1-full.png` / `shot-dir-1-s1.png` / `shot-dir-1-s2.png`（dir-2、dir-3 同构），1440×900 桌面。

- 三版都是完整 HTML＋截图，骨架互不相同：钢制硬件（Dir 1）／暗场 bento（Dir 2）／密排版面（Dir 3）。
- Dir 3（日式密排）的红黄灯最重：标签字号低于 12px 的下限共 74 处、`.loopback` 正文仅 12px、`等待 1:24` 对比度 1.94（远低于 4.5）；另有全大写 8 处、`·` 中点 20 处、等宽小字 62 处等模板装饰。
- 这一轮修了什么（Dir 3）：
  - 标签统一提到 12px；`.loopback` 12→14px。
  - 低对比的金字改用 `--amber-ink:#8a5a12`，`等待 1:24` 对比度回到合格线。
  - 去全大写 / 去 `·` 中点（换全角空格）/ 去等宽小字与多余字距。

## 三方向 · 第 2 轮 · 2026-12-21

截图：`shot-dir-1.png` / `shot-dir-2.png` / `shot-dir-3.png`（修复后重截）。

- `design_lint.py check`：三版均「✓ 没有红灯，也没有模板装饰」。
- `design_lint.py compare`：确认三版拉开（未撞版）。

## Dir 2（选定方向）· 落地 · 第 1 轮 · 2026-12-21

全站 token 落地后，本地起后端（`go run . :8095`）＋ Playwright 逐屏截图验证：

截图：`/tmp/txtai-shots/c-dark-inbox.png`、`c-dark-settings-access.png`、`c-dark-dashboard.png`、`c-light-inbox.png`、`c-light-settings-access.png`、`s-landing-light.png`、`s-landing-dark.png`、`s-widget-open-light.png`。

- 控制台默认深色生效，视觉为 Dir 2 语言：近黑底、面板台阶、金色实心主按钮、金只做唯一信号；浅色同步升级为近白纸 + 两级金。
- marketing 站信号色由蓝改金；挂件基础中性色对齐。
- 未发现红灯或模板装饰类回归；唯一 404 为 `/api/v1/admin/database`（本部署未启用 BYODB 自助配置，既有行为，与本次无关）。
