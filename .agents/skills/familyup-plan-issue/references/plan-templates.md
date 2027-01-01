# FamilyUp `PLAN_SPEC` 方案评论模板

本文件为 [familyup-plan-issue](../SKILL.md) 配套参考，合并替代旧 `clarification.md` 与 `plan.md`。Worker、Verifier 与 `familyup-issue` 均以关联 GitHub Issue 中**由仓库维护者（OWNER）发布的最新一条 `PLAN_SPEC_VERSION` 评论**为生效授权基准。

## 机读头硬约束（3 必填 + 1 可选）

置于首个 `#` 标题之前，严禁包在代码块或 `>` 引用块内；修订版（`N > 1`）必须完整重申：

- `PLAN_SPEC_VERSION: <N>`（必填）
- `DEPENDS_ON: NONE` 或 `#<N1>, #<N2>`（必填，精确 Issue 号）
- `SHARED_LOCKS: NONE` 或 `<仓库根相对路径，逗号分隔>`（必填；凡涉及 SQL 迁移必写 `apps/backend/cmd/migrate/migrations`）
- `DEPENDENCY_GATE: merged | accepted`（可选，省略默认 `merged`；依赖共享 Mobile 底座或须等真机确认时写 `accepted`）

> 安全人工合入（`human_approval_paths`）、CI Job 选择与 Mobile UI WIP 债上限均由 PR 实际改动文件在 `pr-checks.yml` 与 `multica-automerge` 中确定性推导，无需在机读头手写。

---

## 1. 极简版（`bugfix` / `chore`）

```markdown
PLAN_SPEC_VERSION: 1
DEPENDS_ON: NONE
SHARED_LOCKS: NONE
DEPENDENCY_GATE: merged

## 1. 摘要与基线预检
- **任务类型 / WBS**：`bugfix`（或 `chore`） · `<WBS 编号或 N/A>`
- **核实结论**：<对照最新 origin/main 核实的现象、根因与关键文件入口>
- **跨端契约**：无接口变更（或 `Expand-Contract 向后兼容` / `原子跨端`）
- **基线预检**：<在干净 origin/main 实跑的最小命令与结果；有预存失败须列归属与前置卡>

## 2. 生效授权范围
- **允许修改**：`<精确文件/目录列表>`
- **高竞争共享锁**：无（或与顶部 `SHARED_LOCKS` 一致）
- **严禁触碰**：<无关模块与禁止改动边界>

## 3. 实施与验证要点
- **改动步骤**：1) ... 2) ...
- **Tier 1 自动化自检**：`<Go 限核单测 / npm run verify / 逻辑单测命令>`
- **验收场景**：
  1. 【正常路径】<前置与操作> → <预期>
  2. 【回归/负例】<前置与操作> → <预期>
- **Tier 2 真机/人工 UAT**：无（或注明需手机 Expo Go / 真实模型核对项）
```

---

## 2. 标准版（`feature`）

```markdown
PLAN_SPEC_VERSION: 1
DEPENDS_ON: NONE
SHARED_LOCKS: NONE
DEPENDENCY_GATE: merged

## 1. 需求澄清、跨端契约与基线预检
- **任务类型 / WBS**：`feature` · `<WBS 编号>`
- **目标与非目标**：<要达成什么、明确不做什么>
- **代码入口与复用**：<关键路径与调用链>
- **跨端契约策略**：`无跨端` / `Expand-Contract（后端先增可选字段兼容旧 Mobile）` / `原子跨端（建议贴 priority-human-merge）`
- **基线预检**：<最新 origin/main 最小基线命令与结果>

## 2. 生效授权范围
- **允许修改**：`<代码与按需同步的文档路径>`
- **高竞争共享锁**：`<与顶部 SHARED_LOCKS 一致>`
- **严禁触碰**：<越界红线>

## 3. 实施方案（WBS）
1. **WBS-1 `<子任务>`**：<入口、数据/状态与错误处理>
2. **WBS-2 `<子任务>`**：<入口、边界与兼容策略>
3. **文档同步（按需）**：<受影响的模块文档或无>

## 4. 分层验收场景
- **Tier 1（PR CI + Worker 自检）**：
  - 必跑命令：`<具体命令>`
  - 覆盖用例：<正常、异常、家庭隔离/权限/失效负例>
- **Tier 2（合入后人类真机/本地 UAT）**：
  1. 【正常路径】<前置、操作与预期>
  2. 【边界/负例】<前置、操作与预期>
```

---

## 3. 完整版（`architecture` / 安全 / 迁移 / AI 认知）

```markdown
PLAN_SPEC_VERSION: 1
DEPENDS_ON: NONE
SHARED_LOCKS: apps/backend/cmd/migrate/migrations
DEPENDENCY_GATE: merged

## 1. 现状、架构边界与风险评估
- **任务类型 / WBS**：`architecture` · `<WBS 编号>`
- **核心设计边界**：
  - 接口/协议与跨端兼容：<路由、请求/响应、`DisallowUnknownFields` 兼容策略>
  - 数据模型与迁移：<新增迁移序号、空库 up→down→up 幂等与既有数据兼容>
  - 安全、隔离与 AI 边界：<家庭隔离、原文不可变、`CommitWithCheck`、虚构数据、不以 `evals/runner.mjs` 替代真实安全回归>
- **基线预检**：<最新 origin/main 最小基线命令与结果>

## 2. 生效授权范围
- **允许修改**：`<代码、迁移、测试与必须同步的 docs/ 真源>`
- **高竞争共享锁**：`<与顶部 SHARED_LOCKS 一致>`
- **严禁触碰**：<越界红线>

## 3. 实施方案（WBS）
1. **文档与契约同步（必做）**：<同步更新 `docs/RFC.md` / `docs/modules/*` / `docs/VALIDATION.md` 等>
2. **WBS-1 `<存储/迁移/基础契约>`**：<入口与不变量>
3. **WBS-2 `<核心逻辑与安全降级>`**：<入口与失败语义>
4. **WBS-3 `<测试与负例覆盖>`**：<两户隔离、并发竞态、回退与高危负例>

## 4. 分层验收与人工合入说明
- **注**：本任务触及安全/核心后端/迁移敏感路径，Verifier `PASS` 后由维护者在 GitHub UI 人工确认合并。
- **Tier 1（PR CI + 真实 Go 集成测试）**：`<具体命令与负例>`
- **Tier 2（合入后真机/环境或真实模型 UAT）**：`<逐条场景与预期；G1/准入专项缺证据保持 BLOCKED>`
```
