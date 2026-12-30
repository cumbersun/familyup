---
name: familyup-issue
description: FamilyUp 唯一权威 Issue 生命周期编排。适用于标准开发、缺陷修复、需求变更，以及仅澄清(clarify)、仅规划(plan)、仅实施(implement)、仅交付待审(delivery)或仅收尾(close)的部分工作流。
---

# FamilyUp Issue 生命周期编排

本 Skill 是 FamilyUp 唯一的 Issue 生命周期编排入口。所有阶段流转、回流、阻塞恢复和交付决策均在此集中管理；专项能力（[familyup-verify](../familyup-verify/SKILL.md)、[familyup-review](../familyup-review/SKILL.md)、[familyup-debug](../familyup-debug/SKILL.md)、[family-growth-ui](../family-growth-ui/SKILL.md) 及 [工程规则](../../rules/engineering-rule.md) 中的 pstack Embedded 能力）完成后必须返回本编排。

## 入口与终止条件

- **完整 Issue 执行**（开发 / 缺陷修复 / 需求变更）：按 `Clarify → Plan → Implement → Verify → Review → Delivery Gate` 推进，止于 `task-reviewing`（Issue 保持开放）。
- **部分工作流**：用户仅请求咨询、澄清、规划、调查、验证、审查、本地交付或收尾时，直接进入对应阶段并在目标完成后停止，不强迫走完其余阶段。
- **收尾（Close）**：独立于 Delivery Gate，仅在复核完成且获得明确收尾授权后执行，严禁在 Delivery Gate 后自动关闭 Issue。
- **状态与同步协议**：GitHub Issue 标签、WBS 归属与推送评论协议以 [Issue 生命周期](../../workflows/issue-lifecycle.md) 和 [工具规则](../../rules/tools-rule.md) 为准。

## 统一阶段交接契约

阶段间优先从现有 GitHub Issue、澄清/计划/验收/审查文档和 Git 状态读取上下文，不新增独立状态文件。交接内容至少包含：
- 当前 Issue 编号、WBS、任务类型（开发 / 缺陷修复 / 需求变更）与适用规则（`.agents/rules/*`）
- 已确认范围、排除项、前置依赖及门槛
- 当前交付版本或快照（基线 SHA、受验 SHA 或未提交文件路径）
- 已有交付物引用（`clarification.md` / `plan.md` / `acceptance.md` / `review.md`）与验收场景编号
- 阻塞事项、恢复条件及回流目标阶段

每份验收/审查证据绑定其实际执行版本；代码变化后必须复核证据有效性，不将整个生命周期绑定为单一不变 SHA。

---

## 阶段契约

### 1. Clarify（开工前澄清 · 只读）

- **职责**：读取最新 Issue 正文与评论，核对 WBS、直接前置、相关 PRD/RFC/SCIENCE 决策及根/模块 `AGENTS.md`。区分主分支事实、工作区未提交改动、用户已确认决策和待验证假设。
- **范围与前置**：沿正常入口列出允许修改路径、排除项与共享契约消费者（App/API、PG 迁移、锁文件、CI）。核实前置 Issue 实际提供的能力、证据及门槛（代码已合入或特定验收通过）。
  - *缺陷修复*：同时记录受影响版本、最小复现、预期/实际差异，区分用户数据修复与代码修复；涉及隐私或伤害风险时核对 [VALIDATION](../../../docs/VALIDATION.md) 准入门槛。
  - *需求变更*：对照原决策、AC/TA/SA 与 WBS，核对新增/移除项、兼容性、父子归属与旧证据适用性。
- **歧义与门禁**：缺失信息会改变交付、验收、数据兼容或权限边界时，集中向用户提问（写明现状、影响、选项与推荐）；依赖回答的实施保持等待。可逆细节直接记录。
- **动态复用**：前提存疑时按 [工程规则](../../rules/engineering-rule.md) 调用 `principle-foundational-thinking` 或 `pstack-why`；需预检或复现时调用 [familyup-verify](../familyup-verify/SKILL.md)。
- **输出与流转**：按 [澄清模板](../../templates/clarification.md) 输出结论（`可进入规划` 或 `待确认/阻塞`）。澄清阶段对仓库保持只读。仅澄清请求到此结束；否则进入 Plan。

### 2. Plan（规划与验收设计）

- **入口检查**：复用当前有效的澄清记录；缺失或范围已实质变化时先回 Clarify，不重复执行仍有效的澄清分析。
- **职责**：把前置映射为实际能力与证据（区分开放状态、已交付代码、已通过验收和获批延后项）。沿正常入口设计交付路径、调用方、接口/数据变更、已有数据迁移和可独立验证的子项。
- **验收映射**：按 [计划模板](../../templates/plan.md) 将验收条款映射为场景编号、命令/入口、虚构前置数据、真实或模拟依赖、预期与执行者（验证 Subagent；约定用户手验另记）。覆盖基线对照及关键负例（家庭隔离、迁移回退、异步失效等）。
- **动态复用**：跨模块契约、复杂状态或方案对比按 [工程规则](../../rules/engineering-rule.md) 调用 `pstack-architect`、`principle-model-the-domain` 或（仅高风险/显式）`pstack-arena` / `pstack-interrogate`。
- **输出与流转**：仅规划请求交付方案草稿并结束；已授权实施时进入 Implement。

### 3. Implement（基线与实施）

- **入口检查**：核对有效澄清、最新计划、适用领域规则与工作区未提交改动；无有效澄清先回 Clarify。
- **基线与复现**：通过 [familyup-verify](../familyup-verify/SKILL.md) 派发受影响入口的基线检查（基线与交付分别记录；基线阻塞时仅推进可独立工作）。缺陷修复先通过 [familyup-debug](../familyup-debug/SKILL.md) 获取同版本复现与根因。
- **最小完整变更**：按计划和领域规则实现最小完整变更，保护用户已有工作。发现未计划的跨端契约、数据变更或前置条件且会实质改变范围/验收时，**先回 Clarify** 更新边界与场景。
- **动态复用与自验边界**：按 [工程规则](../../rules/engineering-rule.md) 按需使用 `pstack-tdd`、`pstack-typescript-best-practices`、`pstack-deslop`、`pstack-no-comments`（仅在 Verify 前）、`principle-fix-root-causes`；同一假设连续失败 ≥2 次强制触发 `principle-attack-the-premise`。UI 改动同时遵循 [family-growth-ui](../family-growth-ui/SKILL.md)。实施阶段的本地 TDD/Lint/单测仅作**工程自验**，不得替代正式验收。
- **交接**：整理交付快照/路径、改动范围、基线结果、需保护工作与场景清单，进入 Verify。

### 4. Verify（正式验收）

- 调用 [familyup-verify](../familyup-verify/SKILL.md) 由独立验证 Subagent 执行适用场景并产出 [验收报告](../../templates/acceptance.md)。
- **回流**：必需场景 `FAIL`/`REJECT` 且归因于本次变更时，由本编排回流至 Implement 修复并仅重跑受影响场景；难解释的失败先交 [familyup-debug](../familyup-debug/SKILL.md)。条件不足记 `BLOCKED` 并记录恢复条件。
- 当前必需项均为同版本有效 `PASS` 时进入 Review。

### 5. Review（独立审查）

- 调用 [familyup-review](../familyup-review/SKILL.md) 对照需求、计划、同版本差异与验收报告产出 [审查报告](../../templates/review.md)。
- **回流**：存在阻塞性发现（P0/P1 或必需验证缺口）时，由本编排回流至 Implement 修复并重新经 Verify 复测，确保最终证据对应最新交付版本。无阻塞发现时进入 Delivery Gate。

### 6. Delivery Gate（交付待审门禁 · 止于 `task-reviewing`）

- **门禁核对**：
  1. 必需验收场景均具备对应**最终交付版本**的 Subagent `PASS` 证据（改动后已复测）；
  2. 阻塞性审查发现已解决并复测；
  3. 已获批延后的场景或约定用户手验（如 sp001）如实记录；
  4. 远端操作处于用户授权范围内。
- **执行交付**：满足门禁后，按 [通过验证后交付](../../workflows/issue-lifecycle.md#通过验证后交付) 与 [工具规则](../../rules/tools-rule.md) 提交、推送、回读 SHA、发布 `VERIFIER_RESULT: PASS` 评论并将 Issue 标为 `task-reviewing`（**保持开放**）。
- **禁止接管**：严禁让 `pstack-mode` 的 `Shipping` 或 `Opening a PR` 接管交付决策。未授权远端操作时仅交付本地报告。

---

## 独立入口：Close（获授权收尾）

仅在 Issue 复核完成且获得明确收尾授权时调用：
1. 逐项核对 Issue 全部验收条款：最终交付 SHA、验证 Subagent 报告、全部必需用户手验结果、审查结论及必需子 Issue 完成状态。
2. 缺失任何必需证据时**保持 Issue 开放**，明确写出未完成条款、恢复条件与返回阶段（不强行关闭）。取消或重复按 [Issue 生命周期](../../workflows/issue-lifecycle.md) 记录原因。
3. 证据完整时汇总提交、验证环境与结果、审查结论、遗留风险及链接；在授权范围内执行关闭并回读，否则交付收尾草稿。
