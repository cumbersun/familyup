# Issue 生命周期

1. 用 WBS 编号检索已有 Issue。一个末级包对应一个主要 Issue，复杂工作按子项拆分并关联父项。缺陷关联受影响的包。未建单时可准备本地草稿。
2. 按 [计划模板](../templates/plan.md) 明确前置、范围和证据。Issue 正文维护目标与验收，评论记录方案、变更、验证和审查。需要用户决策时列出具体问题。
3. 建议状态为 task-plan → task-todo → task-doing → task-verify → task-review → Closed。待办前明确依赖，实施前核实依赖满足。阻塞使用 task-blocked，记录原因、恢复条件和返回阶段。发现缺陷回到实施并复测。状态标签最多一个，关闭时清除临时状态。
4. 可按需附 type:feature/bug/refactor/docs/infra/test、area:mobile/backend/agent/database/infra/docs 和 priority:P0–P3。标签尚未配置时在草稿注明，不假设已存在。
5. 收尾核对证据、剩余风险与关闭原因。取消、重复关闭不计入验收。写入遵循 [工具规则](../rules/tools-rule.md)。WBS 仅保留范围、依赖和关联入口。
