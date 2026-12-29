# 缺陷修复

开工前先用 [familyup-clarify-issue](../skills/familyup-clarify-issue/SKILL.md) 形成澄清记录，再进入以下步骤。

1. 用 [familyup-debug](../skills/familyup-debug/SKILL.md) 确定受影响版本、预期、实际和最小复现。执行复现和对照检查时调用 [familyup-verify](../skills/familyup-verify/SKILL.md)，由 Subagent 取证。未复现时保留尝试和仍缺的信息。
2. 已授权修复时，把坏版本的复现结果和相邻风险交给 [familyup-implement-issue](../skills/familyup-implement-issue/SKILL.md)。区分用户数据修复与代码修复，涉及隐私或伤害风险时按 [验证文档](../../docs/VALIDATION.md) 的准入门槛处理。
3. 回到 [标准开发的验证、审查和收尾](development.md)。优先复跑原复现，再覆盖调用方、相邻边界及适用的回归检查。
