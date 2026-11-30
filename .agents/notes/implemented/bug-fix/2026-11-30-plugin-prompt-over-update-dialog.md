# Agent 笔记：更新重启时要先回答终端关闭问题

状态：已实现

## 先说结论

点“重启并更新”后，如果工作区里有运行中的终端，弹出来的“关闭终端？”问题必须盖在更新对话框上，否则更新对话框会挡住按钮，用户既看不到也点不到。绘制顺序决定谁在上面：Viva 后画的 Modal 在上面，所以插件问题队列要在更新对话框之后声明。写新的覆盖层时，先想清楚它是否要盖住更新对话框。

## 问题

用户打开终端后执行更新，点击“重启并更新”。更新安装前会关闭工作区，Core 判断终端忙时把“关闭终端？”放进插件问题队列。但 `overlays` 里 `pluginPromptView` 画在 `updateDialog` 之前，更新对话框后画，盖住了那个问题。结果用户只能看到更新对话框，终端问题无法回答，安装流程卡住。

## 决策

在 `root.go` 的 `overlays` 中把 `pluginPromptView` 移到 `updateDialog` 之后、`gitAuthDialog` 之前。插件问题仍然先于 Git 认证问题：Git 认证的问题要盖住所有对话框。

## 考虑过的备选方案

- 点“重启并更新”时立刻关闭更新对话框：会让安装进度消失，而且其他来源的插件问题仍会被更新对话框挡住，没有解决通用问题。
- 给插件问题单独打开原生窗口：改动大，和现有单窗口 Page 架构不一致。

## 后果

收益：更新关闭终端时的问答可见且可点击。代价：插件问题现在也盖住分支、Git 同步、运行配置等对话框；这些对话框和操作同时出现时，先回答插件问题符合“它拦住当前操作”的语义。

## 验证

- `./scripts/desktop/desktop-go.sh test -count=1 -run '^TestPluginPromptShowsOverTheUpdateDialog$' ./internal/workbench`：修复前点击 Yes 不回答问题并在 8 秒超时，修复后通过。
- `./scripts/agent-notes/verify-agent-notes.sh`：校验本篇笔记。

## 适用范围

- `desktop/internal/workbench/root.go`：`overlays` 的绘制顺序。
- `desktop/internal/workbench/overlay_test.go`：覆盖层顺序回归。
