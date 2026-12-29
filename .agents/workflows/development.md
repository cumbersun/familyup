# 标准开发

本流程适用于已定位的工作包。主 Agent 负责阶段推进、实现和验收判定。Skill 负责对应阶段的操作及交接。只规划、只审查或只验证时，以请求的阶段为终点。

| 阶段 | 调用 Skill | 进入下一阶段的条件 |
| --- | --- | --- |
| 规划 | [familyup-plan-issue](../skills/familyup-plan-issue/SKILL.md) | 确认范围、直接依赖、验收场景和责任人。约定延后验收时，记录适用范围。 |
| 基线与实施 | [familyup-implement-issue](../skills/familyup-implement-issue/SKILL.md) | 取得验证 Subagent 的基线结果。基线阻塞时，记录原因并仅推进可独立完成的工作。交付改动范围、快照标识、受影响契约和测试入口。 |
| 验证 | [familyup-verify](../skills/familyup-verify/SKILL.md) | Subagent 回传本次交付的逐场景结果。设备手动证据由用户提供。 |
| 审查 | [familyup-review](../skills/familyup-review/SKILL.md) | 用同一交付版本核对差异与验证证据，记录缺陷和剩余风险。 |
| 收尾 | [familyup-close-issue](../skills/familyup-close-issue/SKILL.md) | 按 [Issue 生命周期](issue-lifecycle.md) 核对证据、开放事项和远端授权。 |

- 实施或验证中出现难以解释的失败，调用 [familyup-debug](../skills/familyup-debug/SKILL.md) 定位，再回到实施。测试失败时先区分本次回归、基线失败和环境阻塞。
- 审查发现需要修复时，回到实施并将受影响场景重新派给验证 Subagent。保留仍适用于最新版本的结果，并注明适用依据。
- 设备验证延后时，可按授权推进后续工作。相关场景保持待验收，关闭仍由验收证据决定。
