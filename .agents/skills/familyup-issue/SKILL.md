---
name: familyup-issue
description: FamilyUp 本地交互会话的 Issue 生命周期编排。仅用于开发者本地交互执行；MultiCA 无人值守 Worker/Verifier 严禁调用本 Skill。
---

# FamilyUp 本地交互 Issue 生命周期编排

> **执行面硬边界**：本 Skill **仅用于本地交互会话**。在 MultiCA 无人值守运行中，由 `docs/automation/multica-instructions/{worker,verifier}-agent.md` 独占编排，严禁加载本 Skill。

所有阶段流转、回流、阻塞恢复和本地 PR 交付在此管理；专项能力（[familyup-plan-issue](../familyup-plan-issue/SKILL.md)、[familyup-verify](../familyup-verify/SKILL.md)、[familyup-review](../familyup-review/SKILL.md)、[familyup-debug](../familyup-debug/SKILL.md)、[family-growth-ui](../family-growth-ui/SKILL.md) 及 [工程规则](../../rules/engineering-rule.md) 中的 Embedded 能力）完成后返回本编排。

## 入口与终止条件

- **完整本地执行**（开发 / 缺陷修复 / 需求变更）：按 `Plan (Clarify+Plan) → Implement → Verify → Review → Delivery Gate (PR)` 推进，止于创建/更新指向 `main` 的 PR 并标记 `task-reviewing`（Issue 保持开放）。
- **部分工作流**：用户仅请求澄清、规划、调查、验证、审查、PR 交付或收尾时，直接进入对应阶段并在目标完成后停止。
- **收尾（Close）**：独立于 Delivery Gate，仅在真机/环境复核完成且获明确收尾授权后执行，或直接使用 `familyup-uat close-merged`。
- **协议真源**：标签、状态与 PR 交付协议以 [Issue 生命周期](../../workflows/issue-lifecycle.md) 和 [工具规则](../../rules/tools-rule.md) 为准。

---

## 阶段契约

### 1. Clarify & Plan（只读规划 · 委托 `familyup-plan-issue`）

- 直接调用 [familyup-plan-issue](../familyup-plan-issue/SKILL.md) 完成只读源码调研、基线预检、歧义澄清与 `PLAN_SPEC` 发布。
- 复用当前已有效的 `PLAN_SPEC`；缺失或范围实质变化时先回 `familyup-plan-issue` 修订版本号。
- 仅规划请求到此结束；确认走 MultiCA 自动化的任务贴 `task-todo` 交由自动化流水线，本地继续实施则进入 Implement。

### 2. Implement（分支隔离与实施）

- **入口检查**：核对有效 `PLAN_SPEC`、适用领域规则与工作区状态；从最新 `origin/main` 切出独立任务分支（禁止直接提交 `main`）。
- **基线与复现**：通过 [familyup-verify](../familyup-verify/SKILL.md) 获取受影响入口基线；缺陷修复先经 [familyup-debug](../familyup-debug/SKILL.md) 取得同版本复现与根因。
- **最小完整变更**：严格在 `PLAN_SPEC` 授权范围与 Expand-Contract 跨端纪律内实现。发现需扩权或实质改变验收标准时，先回 `familyup-plan-issue` 更新边界。
- **动态复用与自验边界**：按 [工程规则](../../rules/engineering-rule.md) 按需使用 `pstack-tdd`、`pstack-typescript-best-practices`、`pstack-deslop`；同一假设连续失败 ≥ 2 次强制触发 `principle-attack-the-premise`。视觉/交互 UI 改动遵循 [family-growth-ui](../family-growth-ui/SKILL.md)。本地自跑命令仅作工程自验，不得替代正式验收。

### 3. Verify（本地独立 Subagent 验收）

- 调用 [familyup-verify](../familyup-verify/SKILL.md) 由独立验证 Subagent 执行 Tier 1 与适用设备场景，产出 [验收报告](../../templates/acceptance.md)。
- 必需项 `FAIL`/`REJECT` 时回流 Implement 修复并仅复测受影响场景；难解释失败先交 [familyup-debug](../familyup-debug/SKILL.md)。单包代码改动缺真机时允许真机场景记 `PENDING_HUMAN_DEVICE`（不伪造 PASS），G1/准入专项缺设备仍记 `BLOCKED`。

### 4. Review（独立静态审查）

- 调用 [familyup-review](../familyup-review/SKILL.md) 对照 `PLAN_SPEC`、差异与同版本验收证据产出 [审查报告](../../templates/review.md)。
- 存在 P0/P1 或必需验证缺口时回流 Implement 修复并经 Verify 复测。

### 5. Delivery Gate（PR 交付待审 · 止于 `task-reviewing`）

- **门禁核对**：必需 Tier 1 验收项具备最终交付版本 Subagent `PASS` 证据；阻塞审查项已清零；真机/延后项如实标注；远端操作已获授权。
- **执行交付**：按 [通过验证后交付](../../workflows/issue-lifecycle.md#通过验证后交付) 与 [工具规则](../../rules/tools-rule.md) 推送任务分支、创建/更新指向 `main` 的 PR（正文 `Refs #<N>` 严禁 `Closes/Fixes`，附小白版验收步骤）、发布带 4 行机读头（`VERIFIER_RESULT` / `VERIFIER_PR` / `VERIFIER_SHA` / `VERIFIER_ISSUE`）的决策卡片评论，并将 Issue 切为 `task-reviewing`（保持开放）。
- **禁止接管**：严禁让 `pstack-mode` 的 `Shipping` / `Opening a PR` 接管交付决策。

---

## 独立入口：Close（获授权收尾）

仅在 PR 已合入且真机/环境 UAT 完成并获明确授权时调用（或执行 `familyup-uat close-merged`）：
1. 逐项核对最终合入 SHA、Tier 1 证据、全部必需真机/人工手验结果及子 Issue 完成状态；`release-gate` / `epic` 单须单独逐条核验，禁止批量关闭。
2. 缺失任何必需证据时保持开放并写明未完成条款与恢复条件。
3. 证据完整时汇总链接，按授权添加 `wbs-done` 并关闭 Issue（写后回读）。
