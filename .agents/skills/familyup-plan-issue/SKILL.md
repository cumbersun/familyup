---
name: familyup-plan-issue
description: FamilyUp 唯一只读 Issue 澄清与规划入口（本地交互与 MultiCA 自动化共用）。在贴 `task-todo` 派单或开工前，只读分析源码与基线、向维护者澄清高影响歧义、并在 GitHub Issue 发布带极简机读头的 `PLAN_SPEC` 评论。
---

# FamilyUp Issue 澄清与规划（严格只读）

在为 GitHub Issue 贴 `task-todo` 触发 MultiCA Worker（或本地调用 `familyup-issue` 实施）之前，通过**只读源码分析 + 最新 `origin/main` 基线预检 + 必要澄清**，明确边界、依赖、共享锁与验收场景，发布 `PLAN_SPEC` 评论。

## 硬约束

1. **严格只读代码库**：禁止修改仓库源码/文档或留下未提交文件。只读命令（`go build -o /dev/null`、`GOMAXPROCS=2 go test -p 1 -count=1` 等）执行前后均须核对 `git status --short`。
2. **不擅自贴 `task-todo`**：除非用户在本次对话中明确授权，否则只发 `PLAN_SPEC` 评论并等维护者确认后再贴 `task-todo`。
3. **小卡与 Expand-Contract 拆卡**：
   - 跨端或无法在单次 Worker Run（≤ 45 分钟）内闭环的任务，优先建议拆卡。
   - **后端全量启用 `DisallowUnknownFields()` 且 Mobile `auth.ts` 含严格运行时字段校验**：拆分「后端卡 → 移动端卡」时，后端卡必须 100% 向后兼容旧版 Mobile（仅新增可选字段）；破坏性契约变更禁止拆卡，必须走单一原子跨端 PR（贴 `priority-human-merge` 提醒）或 3 步 Expand → Mobile → Contract。
4. **安全与数据边界**：G1 前仅限虚构家庭数据；严禁把空壳 `evals/runner.mjs` 当作 AI 安全或真实模型评测通过证据；`release-gate` / `epic` 标签单不可派单自动实施。

## 执行步骤

### 1. 读取 Issue 与上游约束
- 运行 `gh -R cumbersun/familyup issue view <N> --comments`，提取背景、目标、WBS、历史 `PLAN_SPEC_VERSION` 或 `PLAN_REVIEW_FEEDBACK`。
- 按改动域读取对应规则（`backend-rule.md`、`mobile-rule.md`、`agent-rule.md`）与关联 PRD / RFC / SCIENCE / VALIDATION 条款。

### 2. 只读代码定位、基线预检与歧义澄清
1. 定位真实源码入口、调用链、测试与迁移最大版本号（`apps/backend/cmd/migrate/migrations/`）。
2. 对照最新 `origin/main` 执行最小必要只读基线预检（受影响 Go 包单测或 `npm run typecheck`），记录已知预存失败；范围外阻塞须拆前置卡并将精确 `#<M>` 写入 `DEPENDS_ON`。
3. **面向维护者的 4 段式澄清提问**：凡涉及安全边界、数据迁移、破坏性接口变更、付费/外部服务或需求矛盾，立刻集中提出 1–3 个问题，每题必含：
   - **说明**：大白话讲清当前哪里不确定；
   - **影响**：选错对运行、数据或验收的后果；
   - **场景**：什么实际操作会走到这个分支；
   - **建议选项**：给 2–3 个选项并标推荐项，方便直接回复 A/B/C。
4. **前置依赖与高竞争共享锁推导**：
   - `DEPENDS_ON` 仅填精确 `#<编号>` 列表（无则显式填 `NONE`），确保无环 DAG；前置若为 `legacy-direct-main` 历史单，`merged` 门控支持按已合入 `main` 的 `VERIFIER_SHA` 放行。
   - 若下游依赖共享 Mobile 底座（`apps/mobile/App.tsx`、`apps/mobile/appearance.tsx`）或必须等真机确认，显式声明 `DEPENDENCY_GATE: accepted`。
   - `SHARED_LOCKS` 须按 `docs/automation/autopilot.json` 的高竞争清单填写仓库根相对路径（无则填 `NONE`）；**凡新增或修改 SQL 迁移必须声明 `apps/backend/cmd/migrate/migrations`**（目录级排他锁）。

### 3. 编制并发布 `PLAN_SPEC` 评论
按 [plan-templates.md](references/plan-templates.md) 选择分级模板（`bugfix`/`chore` 极简版、`feature` 标准版、`architecture` 完整版）。

**极简机读头（3 必填 + 1 可选，置于首个 `#` 标题之前，严禁包在代码块或引用块内；修订递增版本号并完整重申）**：

```text
PLAN_SPEC_VERSION: 1
DEPENDS_ON: NONE
SHARED_LOCKS: NONE
DEPENDENCY_GATE: merged
```

> 安全分级（是否需维护者人工合入）、CI Job 路由与 Mobile UI WIP 债上限由 PR 实际 `git diff` 确定性推导，不在机读头重复声明；如需强制人工合入非敏感 PR，可额外贴 `require-human-merge` 标签。

使用临时文件发布并回读核验：
```bash
gh -R cumbersun/familyup issue comment <N> --body-file /tmp/plan-spec-issue-<N>.md
rm -f /tmp/plan-spec-issue-<N>.md
gh -R cumbersun/familyup issue view <N> --comments
```
确认 `git status --short` 洁净后，提示维护者复核并决定是否贴 `task-todo`（或本地启动 `familyup-issue` 实施）。
