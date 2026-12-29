# FamilyUp 开发入口

面向中国 3–6 岁儿童家长的个人开发项目。当前实现程度以仓库、测试和 Issue 证据为准。先读 [README](README.md) 和 [文档索引](docs/README.md)，再按任务选读。目录中的 AGENTS.md 补充模块入口、命令和例外，引用对应规则，避免重复维护。

## 工作路由

- 需求及任务管理读 [Issue 生命周期](.agents/workflows/issue-lifecycle.md)。产品范围查 PRD，技术决策查 RFC，工作包及依赖查 [WBS](docs/WBS.md)，执行状态查 GitHub Issue。发现冲突时说明影响，保留用户已确认决策。
- 按任务选择 [开发](.agents/workflows/development.md)、[修复](.agents/workflows/bugfix.md) 或 [变更](.agents/workflows/change.md)。仅咨询或审查不自动转入实施。
- 通用规则按需查 [项目](.agents/rules/project-rule.md)、[代码](.agents/rules/code-rule.md)、[文档](.agents/rules/doc-rule.md)、[工具](.agents/rules/tools-rule.md)。
- 涉及 App、Go 服务、产品 AI 时分别读 [Mobile](.agents/rules/mobile-rule.md)、[Backend](.agents/rules/backend-rule.md)、[Agent](.agents/rules/agent-rule.md)。跨端同时核对接口和受影响的规则。前期 App UI 仅由用户手动验证，Agent 提供验收清单。

## 专项技能

按需要读取具体步骤，不要求每次加载全部文件。

[规划](.agents/skills/familyup-plan-issue/SKILL.md) · [实施](.agents/skills/familyup-implement-issue/SKILL.md) · [验证](.agents/skills/familyup-verify/SKILL.md) · [审查](.agents/skills/familyup-review/SKILL.md) · [排障](.agents/skills/familyup-debug/SKILL.md) · [收尾](.agents/skills/familyup-close-issue/SKILL.md)

## 共同边界

前期在 main 直接开发。保护已有工作。默认仅用虚构家庭数据，G1 前不接入真实家庭。原文独立保存，家庭隔离，纠错即时生效，AI 输出不能作为独立事实。未执行的验证不得标为通过。交付说明变更、证据、阻塞和未决事项。
