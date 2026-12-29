# Issue 生命周期

1. 用 WBS 编号查找 Issue。一个末级包对应一个主要 Issue，复杂工作按子项拆分并关联父项。缺陷也关联受影响的包。
2. 每个 Issue 开工前先用 [familyup-clarify-issue](../skills/familyup-clarify-issue/SKILL.md) 澄清，再进入 [标准开发](development.md)、[缺陷修复](bugfix.md) 或 [需求变更](change.md)。只有已澄清的范围才进入实施。Issue 正文维护目标与验收，评论记录决策、验证和交付。WBS 维护范围、依赖和关联入口。
3. 建议状态为 task-plan → task-todo → task-doing → task-verify → task-reviewing → Closed。阶段标签对应当前工作，一个 Issue 最多一个状态标签。阻塞时记录原因、恢复条件和返回阶段，有 `task-blocked` 时可使用。可选分类标签包括 type、area、priority。
4. 用 [familyup-close-issue](../skills/familyup-close-issue/SKILL.md) 核对复核结果、待验收项及关闭原因。取消、重复关闭另行记录。

## 通过验证后交付

1. 当前要求的验收项须有对应交付内容的 Subagent PASS 证据。失败、阻塞或未执行的必需项应先修复或补验证。已明确批准延后的场景继续如实记录，说明何时补验。
2. 核对待提交差异与受验内容，并确认推送范围只包含已授权提交。按 [工具规则](../rules/tools-rule.md) 暂存本 Issue 改动、提交并推送到目标分支（默认 `main`）。若暂存内容与受验快照的差异会影响结果，先重新派发相关验证。推送失败时记录状态，待推送成功后再进入待审。
3. 回读远端确认提交可达。主 Agent 根据验证 Subagent 的结论，在对应 Issue 发布 [结构化验证评论](../templates/acceptance.md#issue-验证结论评论)。首行写 `VERIFIER_RESULT: PASS`，紧随 Issue 编号和完整交付 SHA。确认评论头和版本后添加 `task-reviewing`，移除已有的其他流程状态标签并保留分类标签。回读确认评论、标签和开放状态。
4. 交付阶段留下 `REJECT` 或 `BLOCKED` 时，按同一模板记录结果及下一步，保持在实施或阻塞阶段。只有当前受验版本的最新有效结论可用于交付状态。重试同步前先检查对应 Issue 对该 SHA 的最新有效评论；证据和结论仍相同则复用。没有对应 Issue 编号时保留本地报告，待明确后再同步。
