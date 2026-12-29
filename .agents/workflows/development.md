# 标准开发

本流程适用于已定位的工作包。主 Agent 推进阶段、实施并核对验收证据。仅请求澄清、规划、审查或验证时，以请求的阶段为终点。

| 阶段 | 调用 Skill | 进入下一阶段的条件 |
| --- | --- | --- |
| 开工前澄清 | [familyup-clarify-issue](../skills/familyup-clarify-issue/SKILL.md) | 记录目标、可见出口、边界、真实前置及验收标准，解决影响开工的歧义。 |
| 规划 | [familyup-plan-issue](../skills/familyup-plan-issue/SKILL.md) | 从澄清记录拆分交付项，为各验收条款明确执行入口、环境和证据。 |
| 基线与实施 | [familyup-implement-issue](../skills/familyup-implement-issue/SKILL.md) | 取得验证 Subagent 的基线结果。基线阻塞时仅推进可独立工作。交付改动范围、快照和测试入口。 |
| 验证 | [familyup-verify](../skills/familyup-verify/SKILL.md) | Subagent 回传本次交付的逐场景结果，当前必须项均通过。 |
| 交付待审 | [familyup-review](../skills/familyup-review/SKILL.md) · [Issue 生命周期](issue-lifecycle.md#通过验证后交付) | 核对同版本差异与证据。提交并推送后将 Issue 标为 `task-reviewing`，保持开放供复核。 |
| 收尾 | [familyup-close-issue](../skills/familyup-close-issue/SKILL.md) | 复核完成且达到 Issue 全部验收条件后，按授权收尾。 |

- 难以解释的失败交 [familyup-debug](../skills/familyup-debug/SKILL.md)。区分本次回归、基线失败和环境阻塞，修复后将受影响场景重新派给验证 Subagent。
- 仅在用户已明确授权延后指定验收时，按确认后的当前交付门槛推进。延后项保持原状态和期限。
