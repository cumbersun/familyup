# Issue 生命周期与多系统状态协议

本文件定义 FamilyUp 的 GitHub Issue 标签、MultiCA 状态映射、PR 交付及收尾协议。MultiCA 无人值守执行见 `docs/automation/workflow-overview.md`；本地交互编排见 [familyup-issue](../skills/familyup-issue/SKILL.md)。

## 1. GitHub 标签体系与状态映射

- **互斥执行阶段标签（任一时刻最多 1 个；废弃旧 `task-doing` / `task-verify`）**：`task-todo`、`task-agent-doing`、`task-reviewing`、`task-blocked`、`task-failed`（可选前置草稿 `task-plan`，不触发自动化）。
- **独立里程碑标签**：`wbs-done`（人类 Tier 2 真机/环境 UAT 通过后添加并关闭 Issue）。
- **治理与保护标签**：
  - `release-gate` / `epic`：G1 准入与父迭代保护单，自动化派单、自动合并与批量关单均硬性跳过；
  - `require-human-merge`：人工强制加锁，禁止自动合并；
  - `priority-human-merge`：原子跨端或持高竞争锁的敏感 PR 优先提醒维护者审阅合并；
  - `legacy-direct-main`：历史直推 `main` 存量单（`#1–#64`），默认不进 PR-First 批量收单（支持单条 `familyup-uat close-legacy <N>`），作为下游 `DEPENDENCY_GATE: merged` 前置时按已合入 `main` 的 `VERIFIER_SHA` 判定放行。

| 流水线阶段 | GitHub 标签 | MultiCA 状态 | 说明 |
| --- | --- | --- | --- |
| 待澄清 / 草稿 | 无 或 `task-plan` | 未建单 | 由 `familyup-plan-issue` 只读澄清并发布 `PLAN_SPEC` |
| 待派单 / 排队 | `task-todo` | 未建单 / `todo` | 人工确认后贴标；缺机读头、依赖未满或锁冲突时 Fail-Closed 保留 |
| Worker 开发实现 | `task-agent-doing` | `in_progress` | 隔离 worktree 开发、自检、推分支建 `Refs #N` PR |
| Verifier 独立审验 | `task-agent-doing` | `in_review` | 零切分支审查 diff 与 `pr-gate`，双边发决策卡片 |
| 审验通过待合入 | `task-reviewing` | `in_review`（已有 PASS、0 活跃 Run） | 普通 PR 走 `multica-automerge`；敏感 PR 由维护者在 GitHub UI 人工合并 |
| PR 已合入待 UAT | `task-reviewing` | `done`（代码侧收口） | **合入 `main` 不等于真机验收通过**；维护者用 `familyup-uat guide` 批量手测 |
| 阻塞 / 超 3 次打回 / 安全停机 | `task-blocked` | `blocked` | Lark `[FamilyUp]` 告警，人工介入决策 |
| 不可恢复技术失败 | `task-failed` | `blocked` | 人工决定重试或关闭 |
| 人类 Tier 2 UAT 通过 | `wbs-done` + Issue 关闭 | `done` | `familyup-uat close-merged` 一键收单 |

## 2. 通过验证后交付（PR-First）

1. 核对改动仅在 `PLAN_SPEC` 授权范围内且无无关脏提交，在独立分支 commit 并推送到 `origin`（严禁直接推送 `main`）。
2. 创建/更新指向 `main` 的 PR：正文必须写 `Refs #<N>`，**严禁写 `Closes` / `Fixes` / `Resolves`**，附带小白可直接照做的真机/本地验收步骤；核对 PR `headRefOid == 本地 HEAD SHA`。
3. MultiCA Worker 在交接 `in_review` 前必须运行 `multica-pr-link ensure --config docs/automation/autopilot.json ...` 返回 `ok`。
4. Verifier（或本地交互独立验收）在 PR 与 MultiCA 双边发布 [4 行机读头决策卡片](../templates/acceptance.md#统一验证结论决策卡片pr-与-multica-双边发布)，PASS 后将 GitHub 标签切为 `task-reviewing`（保持开放）并回读确认。

## 3. 合并后 UAT 打回与收尾协议

- **合并后 `familyup-uat reject <N> "<现象>"`**：GitHub 禁止向已 `MERGED` PR 追加提交。若原 PR 仍 `OPEN`，Worker 在同分支同 PR 追加提交；若原 PR 已 `MERGED`，Worker **必须基于最新 `origin/main` 切新分支开新修复 PR**（写 `Refs #<N>` 与 `Follow-Up-Fix-For: PR #<old_pr>`）。
- **收尾（Close）**：仅在无 `OPEN` 关联 PR、无晚于最新合并时间的 OWNER `HUMAN_UAT_REJECT` 评论、且人类真机/环境 UAT 全部通过后，经 `familyup-uat close-merged` 或获授权手动执行 `wbs-done` + 关单。已关闭单发现新缺陷一律新开 Issue，不重开旧单。
