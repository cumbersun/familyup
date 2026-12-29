---
name: familyup-plan-issue
description: 为 FamilyUp Issue 或变更定义范围、前置、交付物及可派发的验收场景。
---

# 从 Issue 到可验证的计划

1. 读取 [澄清记录](../../templates/clarification.md) 和最新 Issue。缺少有效澄清时先调用 [familyup-clarify-issue](../familyup-clarify-issue/SKILL.md)。把每项前置映射到实际需要的能力和证据。开放状态、已交付代码和已通过验收应分别记录。验收延后时注明授权、仍可开展的工作和后续验收条件。
2. 沿正常入口写出交付路径。逐项说明调用方、接口或数据变更、已有数据是否需迁移、相关依赖和范围边界。仅拆分可独立交付或验证的子项。
3. 按 [计划模板](../../templates/plan.md) 将验收条件映射为场景编号、预期、运行入口、前置数据、真实或模拟依赖及责任人。考虑基线对照和有意义的失败场景，例如迁移回退、异步失效或家庭隔离。设备界面场景由验证 Subagent 在可用的目标设备或模拟器复现，已有的用户手验安排单独记录。
4. 只规划时交付方案草稿。开始实施时，把版本、依赖结论和场景清单交给 [familyup-implement-issue](../familyup-implement-issue/SKILL.md)，沿 [标准开发](../../workflows/development.md) 继续。
