---
name: familyup-debug
description: 用可复现证据定位 FamilyUp 故障，区分既有缺陷、本次回归及环境问题。仅调查时严格只读，获修复授权后返回 familyup-issue。
---

# 独立故障调查与复现

可独立调用，也可在 [familyup-issue](../familyup-issue/SKILL.md) 的缺陷修复或验证失败排障时调用。**仅请求调查时严格只读，不得擅自修改业务代码。**

1. **界定故障事实**：明确受影响版本/SHA、入口、输入、预期与实际行为及最早错误。保留脱敏错误、日志或数据库状态，使用虚构家庭数据构造最小复现，必要时保留同条件的正常对照。
2. **正式复现与假设验证**：将复现、日志采集与对照命令交给 [familyup-verify](../familyup-verify/SKILL.md) 派发验证 Subagent 取证。每次对照尽量只改变一个变量，定位最早出现分歧的边界。无法复现时如实记录已试组合与仍缺条件。
3. **复用 pstack 根因调查方法**：按 [工程规则](../../rules/engineering-rule.md) 套用 `principle-fix-root-causes`（追踪首次出错点，拒绝表面修补）与 `pstack-why`（追溯回归引入提交）；若同一假设下连续失败 ≥2 次，**强制**套用 `principle-attack-the-premise` 检验隐含前提。
4. **定性与输出**：明确区分**既有缺陷**、**本次回归**与**环境问题**，输出可重放的失败场景、证据支持的根因、影响范围（含是否涉及用户数据修复或隐私/伤害准入风险）及相邻回归风险。
5. **交接**：仅调查请求到此结束；已获修复授权时，将复现证据与根因交回 [familyup-issue](../familyup-issue/SKILL.md)（Implement 阶段），修复后再经 [familyup-verify](../familyup-verify/SKILL.md) 复跑原复现及回归场景。
