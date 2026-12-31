---
name: familyup-debug
description: 双面通用的故障调查与根因定位 Skill：用可复现证据区分既有缺陷、本次回归及环境问题。仅调查时严格只读，修复后返回调用方。
---

# 独立故障调查与复现

可独立调用，也可在本地 [familyup-issue](../familyup-issue/SKILL.md) 或 MultiCA `FamilyUp Worker` 的缺陷修复与打回返工时调用。**仅请求调查时严格只读，不得擅自修改业务代码。**

1. **界定故障事实**：明确受影响版本/SHA、入口、输入、预期与实际行为及最早错误。保留脱敏错误、日志或数据库状态，使用虚构家庭数据构造最小复现，必要时保留同条件的正常对照。
2. **可重放复现取证**：
   - **本地交互模式**：将正式复现、日志采集与对照命令交给 [familyup-verify](../familyup-verify/SKILL.md) 派发验证 Subagent 取证。
   - **MultiCA Worker 模式**：直接在隔离 worktree 中运行可重放最小复现命令或单测（无需嵌套派发 Subagent；重型 PG/构建命令须经 `scripts/automation/with-heavy-lock.sh` 套锁），保留完整命令与脱敏输出供 Verifier 复核。
   - 每次对照尽量只改变一个变量，定位最早出现分歧的边界；无法复现时如实记录已试组合与仍缺条件。
3. **根因方法论**：直接读取并套用 [principle-fix-root-causes](../principle-fix-root-causes/SKILL.md)（追踪首次出错点，拒绝表面修补）与 [pstack-why](../pstack-why/SKILL.md)（追溯回归引入提交）；若同一假设下连续失败 ≥ 2 次，**强制**读取并执行 [principle-attack-the-premise](../principle-attack-the-premise/SKILL.md) 检验隐含前提，禁止重复盲试。
4. **定性与输出**：明确区分**既有缺陷**、**本次回归**与**环境问题**，输出可重放失败场景、实证根因、影响范围（含是否涉及用户数据修复或隐私/伤害准入风险）及相邻回归风险。
5. **交接**：仅调查请求到此结束；在本地交互或 MultiCA Worker 实施中，将复现与根因用于最小修复，并在修复后重跑原复现及回归场景验证。
