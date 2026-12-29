# Issue 生命周期

1. 用 WBS 编号检索已有 Issue。一个末级包对应一个主要 Issue，复杂工作按子项拆分并关联父项。缺陷关联受影响的包。未建单时可准备本地草稿。
2. 用户请求推进 Issue 时，按普通开发、缺陷或需求变更进入 [标准开发](development.md)、[缺陷修复](bugfix.md) 或 [需求变更](change.md)。Issue 正文维护目标与验收，评论记录决策、验证和审查。WBS 维护范围、依赖和关联入口。
3. 建议状态为 task-plan → task-todo → task-doing → task-verify → task-reviewing → Closed。阶段标签对应当前工作，一个 Issue 最多一个状态标签。使用已有仓库标签，配置缺失时在草稿注明。阻塞使用 task-blocked，记录原因、恢复条件及返回阶段。
4. 实施前核实直接依赖。用户明确允许延后某项验收时，记录授权、阶段与剩余验收条件。阶段推进和各场景的验收结论分别记录。
5. 可选分类标签包括 type:feature/bug/refactor/docs/infra/test、area:mobile/backend/agent/database/infra/docs 和 priority:P0–P3。
6. 用 [familyup-close-issue](../skills/familyup-close-issue/SKILL.md) 核对证据、待验收项及关闭原因。取消、重复关闭另行记录。按 [工具规则](../rules/tools-rule.md) 执行获授权的远端操作并回读。
