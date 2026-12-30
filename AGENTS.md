# FamilyUp 开发入口

面向中国 3–6 岁儿童家长的个人开发项目。当前实现程度以仓库、测试和 Issue 证据为准。先读 [README](README.md) 和 [文档索引](docs/README.md)，再按任务选读。目录中的 AGENTS.md 补充模块入口、命令和例外，引用对应规则，避免重复维护。

## 工作路由

- **唯一生命周期编排**：开发、缺陷修复、需求变更，以及仅澄清/规划/实施/交付/收尾，均通过 [familyup-issue](.agents/skills/familyup-issue/SKILL.md) 编排，按请求范围进入并终止。Issue 状态、标签与推送评论协议见 [Issue 生命周期](.agents/workflows/issue-lifecycle.md)。产品范围查 PRD，技术决策查 RFC，工作包及依赖查 [WBS](docs/WBS.md)，执行状态查 GitHub Issue。发现冲突时说明影响，保留用户已确认决策。
- **专项能力**：独立验证用 [familyup-verify](.agents/skills/familyup-verify/SKILL.md)，独立审查用 [familyup-review](.agents/skills/familyup-review/SKILL.md)，故障调查用 [familyup-debug](.agents/skills/familyup-debug/SKILL.md)，移动端 UI/UX 设计与评审用 [family-growth-ui](.agents/skills/family-growth-ui/SKILL.md)。
- **工程方法与平台适配**：通用工程原则与 `pstack` Embedded 动态触发见 [工程规则](.agents/rules/engineering-rule.md)；全部 Subagent 委派与 Codex/Antigravity 平台适配见 [Subagent 契约](.agents/rules/subagent-adapter.md)。
- **项目与领域规则**：通用规则按需查 [项目](.agents/rules/project-rule.md)、[代码](.agents/rules/code-rule.md)、[文档](.agents/rules/doc-rule.md)、[工具](.agents/rules/tools-rule.md)；涉及 App、Go 服务、产品 AI 时分别读 [Mobile](.agents/rules/mobile-rule.md)、[Backend](.agents/rules/backend-rule.md)、[Agent](.agents/rules/agent-rule.md)。跨端同时核对接口和受影响的规则。

## 阶段交接与验证

阶段流转、回流和终止条件由 [familyup-issue](.agents/skills/familyup-issue/SKILL.md) 统一管理，沿用同一 Issue、验收编号和实际交付版本。直接调用专项 Skill 时按请求边界完成并返回。

所有正式测试与验收（包括基线、复现、lint、类型检查、构建、单测、集成/端到端测试、设备验收及复测）由独立 Subagent 按 [familyup-verify](.agents/skills/familyup-verify/SKILL.md) 与 [Subagent 契约](.agents/rules/subagent-adapter.md) 执行；实施阶段的本地 TDD、Lint 或快速测试仅作非权威工程自验，不得替代正式验收。Subagent 或目标设备不可用时，受影响场景必须标为 `BLOCKED`。当前必需验证通过并审查无阻塞后，按 [交付流程](.agents/workflows/issue-lifecycle.md#通过验证后交付) 提交、推送并标记 `task-reviewing`（保持开放）。用户已约定的 sp001 手验安排另行保留。

## 共同边界

前期在 main 直接开发。保护已有工作。默认仅用虚构家庭数据，G1 前不接入真实家庭。原文独立保存，家庭隔离，纠错即时生效，AI 输出不能作为独立事实。未执行的验证不得标为通过。交付说明变更、证据、阻塞和未决事项。
