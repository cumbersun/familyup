---
name: familyup-review
description: 对照 FamilyUp 验收计划审查方案或交付差异，定位可触发的缺陷及证据遗漏。
---

# 审查交付与验证证据

1. 读取需求、差异和同版本验收报告，沿实际入口检查语义、既有调用方、失败结果和相关契约。单独审查方案时只评估计划与风险。
2. 按变更选择相关风险。数据与任务检查家庭隔离、提交顺序、幂等和回退。App 检查请求失效、卸载、重试和状态反馈。AI 检查来源、纠错生效与无证据时的降级。
3. 使用 [审查报告](../../templates/review.md) 记录严重度、文件位置、触发条件、影响和最小修复。证据不足时记录为验证缺口；需执行检查时，通过 [familyup-verify](../familyup-verify/SKILL.md) 派发。
4. 独立请求审查时交付发现。开发中发现阻塞则返回实施并复测。具备交付条件时进入 [通过验证后交付](../../workflows/issue-lifecycle.md#通过验证后交付)。Issue 进入待审后，按 [familyup-close-issue](../familyup-close-issue/SKILL.md) 收尾。
