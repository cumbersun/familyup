进入零切分支独立审验阶段，请严格遵循 `FamilyUp Verifier` 角色指令：先跑 `multica-pr-link verify`，再完成阶段 0/A/B 审验，双边发布 4 行机读头决策卡片。
PASS 保持 {{status:in_review}} 并同步 GitHub `task-reviewing`；REJECT（N≤3）退回 {{status:in_progress}}；N>3 或安全阻断置 {{status:blocked}} 并同步 `task-blocked`。
