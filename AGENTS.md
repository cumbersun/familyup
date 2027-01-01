# FamilyUp 开发入口

面向中国 3–6 岁儿童家长的个人开发项目。先读 [README](README.md) 与 [文档索引](docs/README.md)，按改动路径选读对应领域规则（不重复维护 `apps/*/AGENTS.md`）。产品范围查 PRD，技术决策查 RFC，工作包及依赖查 [WBS](docs/WBS.md)，执行状态查 GitHub Issue。

## 双执行面硬分区（严禁混用）

| 执行面 | 触发场景 | 唯一编排权威 | 严禁加载 |
|---|---|---|---|
| **MultiCA 无人值守面** | `FamilyUp Worker` / `FamilyUp Verifier` Run | `docs/automation/multica-instructions/{worker,verifier}-agent.md`（总览见 `docs/automation/workflow-overview.md`） | `familyup-issue`、`familyup-verify`、`subagent-adapter.md`、`engineering-rule.md`、`pstack-mode`、`pstack-show-me-your-work`、`pstack-swarm`、`pstack-arena`、`principle-never-block-on-the-human` |
| **本地交互面** | 终端 / IDE 直接开发协作 | [familyup-plan-issue](.agents/skills/familyup-plan-issue/SKILL.md)（只读规划）→ [familyup-issue](.agents/skills/familyup-issue/SKILL.md)（本地实施/验证/审查/PR 交付/收尾） | 禁止无授权直接推送 `main` |

## 共享能力与按路径规则映射

- **双面共享叶子**：只读规划用 [familyup-plan-issue](.agents/skills/familyup-plan-issue/SKILL.md)，静态 diff 审查用 [familyup-review](.agents/skills/familyup-review/SKILL.md)，排障用 [familyup-debug](.agents/skills/familyup-debug/SKILL.md)，视觉/排版/交互 UI 用 [family-growth-ui](.agents/skills/family-growth-ui/SKILL.md)（headless 禁读 PNG）。
- **按路径读领域规则**：通用按需查 [项目](.agents/rules/project-rule.md)、[代码](.agents/rules/code-rule.md)、[文档](.agents/rules/doc-rule.md)、[工具](.agents/rules/tools-rule.md)；`apps/backend/` 读 [Backend](.agents/rules/backend-rule.md)；`apps/mobile/` 读 [Mobile](.agents/rules/mobile-rule.md)；`internal/{llm,knowledge,stt}/`、安全/认知、`knowledge/`、`evals/` 读 [Agent](.agents/rules/agent-rule.md)。
- **仅本地交互**：独立 Subagent 验证用 [familyup-verify](.agents/skills/familyup-verify/SKILL.md)，平台适配见 [subagent-adapter.md](.agents/rules/subagent-adapter.md)，Embedded pstack 触发见 [engineering-rule.md](.agents/rules/engineering-rule.md)。

## 分层验证与共同边界

- **PR-First 与状态协议**：统一在独立分支/worktree 开发并提交指向 `main` 的 PR（正文 `Refs #<N>` 严禁 `Closes/Fixes`），标签与流转见 [Issue 生命周期](.agents/workflows/issue-lifecycle.md)。
- **两层诚实验证**：**Tier 1（PR 合入门禁）**以 GitHub Actions 终态门禁 `pr-gate` 全绿 + 独立审查（MultiCA 异构 Verifier 或本地 Subagent）为准；**Tier 2（人类真机/环境 UAT）**经 `familyup-uat` 实测通过后才贴 `wbs-done` 并关单。单包改动缺真机时如实记 `PENDING_HUMAN_DEVICE`（严禁伪造 `PASS`）；G1/准入专项缺设备或真实模型仍强制 `BLOCKED`。
- **项目红线**：默认仅用虚构家庭数据，G1 前不接入真实家庭。原文独立保存，家庭隔离，纠错即时生效，AI 输出不能作为独立事实。敏感内容与凭据绝不入库（本仓为公开仓）。
