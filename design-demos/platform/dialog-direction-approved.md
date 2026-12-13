# direction-approved · 平台控制台弹窗

- 任务：把 `web/platform.html` 里「续期 / 上限 / 改密 / 移除」的原生 `prompt()/confirm()`
  换成居中、可换皮的台账式弹层，并让「开通公司」归到同一套壳。
- 展示的三版：`dialog-dir-1.html`（续期台账）、`dialog-dir-2.html`（变更单）、`dialog-dir-3.html`（指令台），
  方向卡见 `dialog-directions.md`。
- **用户选择（原话）**：「方向 1 · 续期台账（安静）」——由 AskUserQuestion 选出。
- 定稿决定：采用方向 1 的骨架（抬头 mono 租户号 + 标题 / 账目行 / 分段选时长 / 金色发丝线结果条 / 右下双按钮），
  「开通公司」改为同一 `.dlgcard` 壳（`.dh/.db/.df`）。
