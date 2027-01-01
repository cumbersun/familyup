# FamilyUp 自动化工作流总览

本文汇总 FamilyUp 在 `instabox-dev-child` 上的端到端自动化链路：**GitHub Issue → `familyup-plan-issue` 只读澄清 → MultiCA 自动开发与零切分支审验 → 分级自动/人工合并 → 真机 Expo Go 批量 UAT 收单**。

真源索引：
- 执行面分区与红线：[AGENTS.md](../../AGENTS.md)
- 状态与标签协议：[issue-lifecycle.md](../../.agents/workflows/issue-lifecycle.md)
- 声明式自动化配置：[autopilot.json](autopilot.json)
- 角色与 Workflow 目标指令：[multica-instructions/](multica-instructions/)
- 共享 0-Token 控制面引擎：`/data/home/codes/instabox_sys_ops/multica_kit/`（CLI 软链位于 `~/.local/bin/multica-*` 与 `~/.local/bin/familyup-uat`）

## 1. 端到端阶段

1. **提单与只读规划**：按 `.github/ISSUE_TEMPLATE/{bug,feature,task}.yml` 创建 Issue（默认不贴 `task-todo`），运行 `.agents/skills/familyup-plan-issue/SKILL.md` 发布 3+1 行极简机读头 `PLAN_SPEC`（`PLAN_SPEC_VERSION`、`DEPENDS_ON`、`SHARED_LOCKS`、可选 `DEPENDENCY_GATE`）。维护者确认后手动贴 `task-todo`。
2. **派单（`multica-dispatch`）**：仅采纳维护者（`cumbersun`）发布的 `PLAN_SPEC`，强制 36 位 `FAMILYUP_MULTICA_WORKSPACE_ID` UUID 与宿主机 `daemon_id` 校验，持有路径前缀包含型 `SHARED_LOCKS` 直至 PR 合入，三步幂等落库触发 `FamilyUp Worker`（Antigravity，并发 `≤ 1`）。
3. **开发与 PR 交接（`FamilyUp Worker`）**：隔离 worktree（MultiCA 绑定 `github_repo`，与本地开发仓物理隔离），用 `scripts/automation/setup-worktree-node.sh` 只读硬链缓存与 `scripts/automation/with-heavy-lock.sh` 心跳锁自检，开 `Refs #<N>` PR 并通过 `multica-pr-link ensure` 后移至 `in_review`。
4. **PR CI 与独立审验（`FamilyUp Verifier`）**：GitHub Actions `.github/workflows/pr-checks.yml` 最终汇总为单一必过门禁 **`pr-gate`**；`FamilyUp Verifier`（Codex，零切分支）先跑 `multica-pr-link verify`，加载 `familyup-review` 审阅 diff、跨端契约兼容性与 `pr-gate`，双边发布 4 行机读头决策卡片（最大 3 次打回）。
5. **分级合并（`multica-automerge`）**：9 步 Fail-Closed 门禁——校验 GitHub 白名单 + MultiCA 私有 Verifier UUID 双重 PASS、先检 `DIRTY`/过时迁移自动退回、`pr-gate` 全绿、分页全量敏感路径（`human_approval_paths`）拦截转维护者在 GitHub UI 亲点 Merge、Mobile UI 未验债上限 `≤ 2` 截流，最后 `--match-head-commit` 合并并解锁下游依赖。
6. **真机批量 UAT 与收单（`familyup-uat`）**：`familyup-uat list` / `guide`（含后端/迁移改动 Step 0 重启提示）→ 手机 Expo Go 实测 → `familyup-uat close-merged`（`wbs-done` + 关单）或 `familyup-uat reject <N> "<现象>"`（已合入 PR 退回必开新修复 PR）。

## 2. 常用只读与运维命令

```bash
# 调度预检与执行
multica-dispatch plan --config docs/automation/autopilot.json --json
multica-dispatch apply --config docs/automation/autopilot.json --dry-run

# 自动合并预检
multica-automerge plan --config docs/automation/autopilot.json --json

# 指令一致性检查与同步
multica-instructions check --config docs/automation/autopilot.json
multica-instructions apply --config docs/automation/autopilot.json

# 真机批量 UAT 与历史单单条收尾
familyup-uat list
familyup-uat guide
familyup-uat close-merged
familyup-uat reject <N> "<现象>"
familyup-uat close-legacy <N>

# 5h 配额恢复只读检查与 Lark 测试
multica-quota-recover --config docs/automation/autopilot.json --dry-run
multica-lark-notify --config docs/automation/autopilot.json --test-message
```
