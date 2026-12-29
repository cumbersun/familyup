---
name: familyup-implement-issue
description: 按 FamilyUp 验收计划实施已授权工作包，并将基线和交付版本交给验证 Subagent。
---

# 实施与验证交接

1. 读取开工澄清结论、最新计划、模块规则和未提交改动。没有有效澄清时先回到 [familyup-clarify-issue](../familyup-clarify-issue/SKILL.md)。按 [familyup-verify](../familyup-verify/SKILL.md) 派发受影响入口的基线检查。基线和本次交付分别记录。缺陷修复复用同版本的有效复现证据。
2. 按验收路径实现最小完整变更，覆盖正常入口和已有数据。发现未计划的跨端契约、数据变更或前置条件，且会实质影响范围或验收时，先回到 [familyup-clarify-issue](../familyup-clarify-issue/SKILL.md)。澄清后更新场景和交付边界。需要局部检查时继续通过验证 Skill 派发。
3. 交接时给出交付版本或快照、改动路径、场景和命令、基线结果、需保护的已有工作以及设备验收项。请验证 Subagent 跑适用场景。若失败来自本次变更，修复后重新派发受影响场景。
4. 在 [标准开发](../../workflows/development.md) 进入审查，提供同版本的差异和验收报告。
