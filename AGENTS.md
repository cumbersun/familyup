# FamilyUp 开发入口

面向中国 3–6 岁儿童家长的个人开发项目。当前实现程度以仓库、测试和 Issue 证据为准。先读 [README](README.md) 和 [文档索引](docs/README.md)，再按任务选读。目录中的 AGENTS.md 补充模块入口、命令和例外，引用对应规则，避免重复维护。

## 工作路由

- 需求及任务管理读 [Issue 生命周期](.agents/workflows/issue-lifecycle.md)。产品范围查 PRD，技术决策查 RFC，工作包及依赖查 [WBS](docs/WBS.md)，执行状态查 GitHub Issue。发现冲突时说明影响，保留用户已确认决策。
- 按任务选择 [开发](.agents/workflows/development.md)、[修复](.agents/workflows/bugfix.md) 或 [变更](.agents/workflows/change.md)。每个 Issue 实施前先用 [需求澄清](.agents/skills/familyup-clarify-issue/SKILL.md) 核对范围和验收。仅咨询或审查时以请求阶段为终点。
- 通用规则按需查 [项目](.agents/rules/project-rule.md)、[代码](.agents/rules/code-rule.md)、[文档](.agents/rules/doc-rule.md)、[工具](.agents/rules/tools-rule.md)。
- 涉及 App、Go 服务、产品 AI 时分别读 [Mobile](.agents/rules/mobile-rule.md)、[Backend](.agents/rules/backend-rule.md)、[Agent](.agents/rules/agent-rule.md)。跨端同时核对接口和受影响的规则。App 界面和交互按 [Mobile](.agents/rules/mobile-rule.md) 取证。

## 阶段交接与验证

从对应工作流进入，由工作流选择阶段 Skill。直接调用 Skill 时，按该 Skill 的交接条件结束或回到工作流。阶段之间沿用同一 Issue、验收编号和交付版本。

所有测试和验证执行由 Subagent 负责，包括基线、复现、lint、类型检查、构建、单测、集成或端到端测试、运行验收及复测。主 Agent 按 [familyup-verify](.agents/skills/familyup-verify/SKILL.md) 下发任务、等待结果并核对证据。Subagent 不可用时记录阻塞。当前必需验证通过后，按 [交付流程](.agents/workflows/issue-lifecycle.md#通过验证后交付) 提交、推送并标记 `task-reviewing`。用户已约定的 sp001 手验安排另行保留。

## 共同边界

前期在 main 直接开发。保护已有工作。默认仅用虚构家庭数据，G1 前不接入真实家庭。原文独立保存，家庭隔离，纠错即时生效，AI 输出不能作为独立事实。未执行的验证不得标为通过。交付说明变更、证据、阻塞和未决事项。
