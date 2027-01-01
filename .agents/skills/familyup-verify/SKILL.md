---
name: familyup-verify
description: 仅限本地交互模式：为 FamilyUp 基线、复现、测试、构建和验收派发独立 Subagent 任务并汇总可复核证据。MultiCA 无人值守 Worker/Verifier 严禁加载本 Skill。
---

# 独立验证与正式证据归集（仅限本地交互模式）

> **执行面硬边界**：本 Skill **仅用于本地交互会话**（由 `familyup-issue` / `familyup-debug` 或用户直接调用）。在 MultiCA 无人值守流水线中，独立验证由异构跨 Agent `FamilyUp Verifier`（Codex 零切分支审验 PR）+ GitHub Actions `pr-gate` 承担，**MultiCA Worker 与 Verifier 均严禁加载本 Skill**。

本 Skill 为纯叶子能力，只返回验证结果与证据，不直接调用其他业务 Skill 或推进收尾。

## 工程自验与正式验收的区分

- **工程自验**：实施者本地运行的 TDD、Lint、类型检查或快速单测，仅作开发即时反馈，**不得**写入正式 [验收报告](../../templates/acceptance.md) 或替代独立验收。
- **正式验收（本地模式）**：通过独立验证 Subagent 按 [Subagent 契约与平台适配](../../rules/subagent-adapter.md) 执行，覆盖真实 PostgreSQL、客户端逻辑单测、导出构建及可用设备/模拟器。

## 1. 验证规划（主 Agent）

1. 明确待执行场景：Issue、场景编号、预期、命令或操作步骤、工作目录、执行版本（基线 SHA 或受验快照）、真实或模拟依赖边界。
2. 规划资源隔离：独立检查可并行；共用端口、可写 PostgreSQL 或构建产物必须独立资源（如 `compose.test.yaml` 动态端口）或串行执行。
3. 涉及性能指标时套用 `pstack-benchmark-checklist`；验证真实 CLI/构建产物可复用 `principle-prove-it-works` 与 `pstack-control-cli`。

## 2. 验证执行（Subagent 派发与运行）

1. **主 Agent 派发**：按 [subagent-adapter.md](../../rules/subagent-adapter.md) 组装 Verify 简报并派发独立验证 Subagent。宿主不支持原生 Subagent 或无法恢复时，受影响场景必须记 `BLOCKED`，严禁主 Agent 自测代签 `PASS`。
2. **验证 Subagent 执行**：
   - 在指定版本上运行获派命令，使用虚构家庭夹具与隔离资源；临时输出写入任务专用目录。
   - 遇版本不符、依赖不可用或命令越权立即报告 `BLOCKED`。不负责提交、推送或改 Issue 状态。
   - 逐场景回传：执行版本、命令、工作目录、环境、退出码/实际行为、脱敏证据及结论；严禁把 `evals/runner.mjs` 标为 AI 安全或真实模型评测通过证据。

## 3. 分层判定与输出

1. 使用 [acceptance.md](../../templates/acceptance.md) 汇总结果：
   - `PASS`：实测满足预期；`FAIL`：偏离预期；`BLOCKED`：执行条件不足；`NOT RUN` / `PENDING_HUMAN_DEVICE`：未执行并附原因。
   - **真机/模拟器分层口径**：
     - **单包代码改动**：无真机/模拟器时，将移动端真机交互与视觉项如实记为 `PENDING_HUMAN_DEVICE`（转交合入后人类 Expo Go UAT），构建/类型/Lint/客户端逻辑单测与后端检查独立判定，不阻塞 PR 交付待审，但阻塞最终 `wbs-done` 关单；
     - **G1 / `release-gate` / 准入结论验证**：缺真机、真实模型或外部专业审查证据时，综合结论依然强制保持 `BLOCKED`。
2. **证据有效性**：代码或暂存差异变更后，受影响场景的旧证据自动失效，必须复测。
3. 将报告交回调用方（`familyup-issue` 或用户）。
