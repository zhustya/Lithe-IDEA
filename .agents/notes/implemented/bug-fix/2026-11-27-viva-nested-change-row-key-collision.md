# Agent 笔记：多仓库暂存区同名文件的 Viva 行 Key 冲突

状态：已实现

## 先说结论

工作区里两个子仓库各有同名的改动文件时，打开 Git 暂存区会在绘制阶段 panic，窗口变成空白并退出。修复办法是：嵌套仓库的改动行除了文件路径，还要把仓库 ID 放进 Viva 的 Key。写新的列表行时，凡是一行只拿相对路径做 Key，先确认这些行是不是来自不同仓库。

## 问题

Lithe 0.8.15 打开 `D:/hm/PUS` 工作区并显示暂存区必崩。日志里的 panic 是：

```text
ui: two siblings have the key "compile_commands.json" in one paint; key rows by something unique
```

该工作区的 `PUS_master` 和 `PUS_audio_master` 各有一个未跟踪的 `compile_commands.json`。Viva 要求同一容器里的兄弟元素 Key 唯一，两个改动行只以 `change.Path` 命名，于是同一次绘制里出现两个同名 Key。

## 决策

`drawChangeRow` 现在由调用方传入行的 Key。单仓库的改动列表继续传 `change.Path`；工作区的嵌套仓库传 `"nested-change/" + id + "/" + change.Path`，用仓库 ID 区分不同仓库里的同名文件。前缀和仓库组表头的 `"nested/" + id` 不同，避免和组标题行再次撞名。

## 考虑过的备选方案

- 把改动行改成仓库组的子节点，让 Viva 用父节点作用域隔开：会给暂存区新增一层容器，改变缩进和布局，风险比改 Key 大。
- 让 Core 把嵌套仓库的路径都改成工作区相对路径：路径本身带仓库前缀能避开冲突，但会改变共享契约和所有消费者，超出本次修复范围。

## 后果

收益：工作区可以显示不同仓库的同名改动，暂存区不再因同名文件崩溃。代价：行 Key 变长，但 Key 只在一次绘制内用于标识兄弟节点，不影响显示文案或持久化状态。

## 验证

- `./scripts/desktop/desktop-go.sh test -count=1 -run '^TestWorkspaceCommitRowsOfDifferentRepositoriesWithTheSamePath$' ./internal/workbench`：修复前因同一个 panic 失败，修复后通过。
- `./scripts/agent-notes/verify-agent-notes.sh`：校验本笔记的格式与链接。

## 适用范围

- `desktop/internal/workbench/commit_view.go`：`drawChangeRow` 的 Key 参数。
- `desktop/internal/workbench/nested_repos_view.go`：工作区嵌套仓库的改动行。
- `desktop/internal/workbench/workspace_repositories_test.go`：同名路径回归测试。
