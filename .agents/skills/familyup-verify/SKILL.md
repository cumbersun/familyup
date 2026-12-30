---
name: familyup-verify
description: 为 FamilyUp 的基线、复现、测试、构建和验收派发独立 Subagent 任务，汇总可复核证据。纯叶子验证能力，不接管生命周期。
---

# 独立验证与正式证据归集

在 [familyup-issue](../familyup-issue/SKILL.md) 的澄清预检、基线、正式验收或复测阶段调用，也可由 [familyup-debug](../familyup-debug/SKILL.md)、[familyup-review](../familyup-review/SKILL.md) 或用户单独请求调用。本 Skill 是纯叶子能力，返回验证结果与证据，不直接调用其他业务 Skill 或推进收尾。

## 工程自验与正式验收的区分

- **工程自验**：实施者本地运行的 TDD、Lint、类型检查或快速单测，仅作开发即时反馈，**不得**写入正式 [验收报告](../../templates/acceptance.md) 或替代独立验收。
- **正式验收**：必须通过独立验证 Subagent 按 [Subagent 契约与平台适配](../../rules/subagent-adapter.md) 执行，覆盖真实数据库、目标设备/模拟器与虚构家庭夹具等项目硬要求。

## 1. 验证规划（主 Agent）

1. 从计划、变更或故障报告选出待执行场景，逐项明确：Issue/需求、场景编号、预期、命令或操作步骤、工作目录、执行版本（基线 SHA 或受验快照/文件路径，含新增文件）、真实或模拟依赖边界。
2. 遵循 [Subagent 契约与平台适配](../../rules/subagent-adapter.md) 规划资源隔离：独立检查可并行，共用端口、可写 PostgreSQL 或构建产物时必须独立资源或串行执行。使用共享工作区时保持受验文件稳定，或提供独立快照。
3. 涉及性能指标时，按 [工程规则](../../rules/engineering-rule.md) 读取并套用 `pstack-benchmark-checklist`；验证真实 CLI/构建产物时可复用 `principle-prove-it-works` 与 `pstack-control-cli`。

## 2. 验证执行（Subagent 派发与运行）

1. **主 Agent 派发**：按 [Subagent 契约与平台适配](../../rules/subagent-adapter.md) 的 Verify 角色组装简报（含 Project Context、Stage Context 与 Task Brief）并派发至少一个独立验证 Subagent。宿主不支持原生 Subagent 或无法恢复时，受影响场景必须记 `BLOCKED` 并记录恢复条件，严禁主 Agent 自测代签 `PASS`。
2. **验证 Subagent 执行**：
   - 直接在指定版本上运行获派命令，使用虚构家庭夹具与隔离资源；临时输出写入任务专用目录。
   - 遇到版本不符、依赖不可用或命令可能越权时立即报告 `BLOCKED`。提交、推送和 Issue 状态更新由主 Agent 负责。
   - 逐场景回传：执行版本、实际命令与工作目录、运行环境、退出码或可观察结果、脱敏证据及结论；预期负例按预期行为判定，环境错误与功能失败分别报告。对比基线与交付时记录最早可观察差异与复现命令。

## 3. 证据判定与输出

1. 使用 [验收报告](../../templates/acceptance.md) 汇总结果：
   - `PASS`：有满足预期的实测结果；`FAIL`：偏离预期；`BLOCKED`：执行条件不足；`NOT RUN`：未执行并附原因。静态审查与历史绿灯仅作辅助。
   - 按 [Mobile 规则](../../rules/mobile-rule.md) 派发设备或模拟器场景；设备不可用时该场景记 `BLOCKED`，导出、构建和非 UI 检查独立报告。已约定的用户手验按原计划记录步骤、预期和待反馈状态。
2. **证据有效性检查**：核对每条证据绑定的是否为当前交付版本/快照。代码或暂存差异变化后，受影响场景的旧证据自动失效，必须重新派发复测。
3. **总体结论**：交付验证给出 `PASS`（当前必需项均通过且无阻断）、`REJECT`（必需项实测失败）或 `BLOCKED`（必需证据缺失或不完整），与逐场景状态分别记录；已批准延后的场景保持原状态。
4. 将报告交回调用方（完整流程返回 [familyup-issue](../familyup-issue/SKILL.md) 进入 Review / Delivery Gate，或由主 Agent 按 [Issue 评论模板](../../templates/acceptance.md#issue-验证结论评论) 同步）。
