# Git 与 GitHub

先用 `git status -sb`、`git remote -v` 核实工作区和目标仓库，保护已有修改。本仓为**公开仓**，统一采用 **PR-First + 独立分支/worktree** 开发（禁止直接推送 `main`；MultiCA 自动化强制隔离 worktree）。提交遵循 Conventional Commits（示例：`feat(wbs-2.1): implement session login`），推送前核对 `git log origin/main..HEAD` 不混入无关脏提交。

PR 指向 `main`，正文必须写 `Refs #<N>`，**严禁写 `Closes` / `Fixes` / `Resolves`**（防止合并提前关单绕过 Tier 2 真机 UAT）；推送后核对 `headRefOid == 本地 HEAD SHA`。MultiCA Worker 交接 `in_review` 前须通过 `multica-pr-link ensure --config docs/automation/autopilot.json`。

仅按已授权范围提交、推送、评论或改标签，写后回读。**任何 Agent 均不得自行合并 PR、关闭 GitHub Issue、修改仓库 Ruleset 或暴露任何令牌/敏感数据。**
