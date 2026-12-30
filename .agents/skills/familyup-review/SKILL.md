---
name: familyup-review
description: 对照 FamilyUp 需求、方案、代码差异与同版本验收证据进行独立审查，定位有证据支持的缺陷及验证缺口。仅输出审查结论，不接管实施或收尾。
---

# 独立方案与交付审查

可在 [familyup-issue](../familyup-issue/SKILL.md) 的 Review 阶段调用，也可由用户单独请求审查方案或交付差异。本 Skill 对主工作区保持只读，输出 [审查报告](../../templates/review.md) 后返回调用方，不自行修改代码、不接管复测或收尾生命周期。

1. **确认审查对象与版本**：核对 Issue/需求、方案、代码差异和同版本 [验收报告](../../templates/acceptance.md)。仅审查方案时只评估计划、依赖与风险。确认验收证据与当前受验版本一致，无过期证据。
2. **对照权威规则检查风险**：沿实际入口检查业务语义、既有调用方、失败路径与共享契约，按变更领域直接对照对应权威规则，不在本 Skill 重复维护规则细则：
   - 通用代码与边界：[code-rule.md](../../rules/code-rule.md)、[project-rule.md](../../rules/project-rule.md)
   - Go 服务、隔离、事务与迁移：[backend-rule.md](../../rules/backend-rule.md)
   - 家长 App 交互与性能门禁：[mobile-rule.md](../../rules/mobile-rule.md)（UI 设计语言见 [family-growth-ui](../family-growth-ui/SKILL.md)）
   - 产品 AI 顾问与安全回归：[agent-rule.md](../../rules/agent-rule.md)
3. **按需复用 pstack 审查能力**：高风险、跨模块或有争议的变更，按 [工程规则](../../rules/engineering-rule.md) 按需调用 `pstack-blast-radius` 或 `pstack-interrogate`（通过 [Subagent 契约](../../rules/subagent-adapter.md) 派发独立只读审查，主工作区只读，禁止就地改代码）。涉及性能结论时核对 `pstack-benchmark-checklist`。
4. **输出审查结论**：使用 [审查报告](../../templates/review.md) 按 `P0 / P1 / P2 / P3` 排序记录每条有证据支持的发现（文件位置、触发条件、影响、最小修复建议）及验证缺口。需要补充实测证据时，请求 [familyup-verify](../familyup-verify/SKILL.md) 派发 Subagent 验证。
5. **返回调用方**：独立请求审查时直接交付报告并结束；在 [familyup-issue](../familyup-issue/SKILL.md) 流程中，将阻塞发现或通过结论交回编排层决定回流 Implement 还是进入 Delivery Gate。
