# 工程方法与 pstack 融合规则（仅限本地交互面）

> **执行面硬边界**：本文件面向**本地交互会话**的动态工程触发。MultiCA 无人值守 Worker / Verifier **禁止加载本文件**（高频触发已内联进 `docs/automation/multica-instructions/worker-agent.md`），且无人值守面严禁自动触发 `pstack-swarm`、`pstack-arena`、`pstack-show-me-your-work`、`pstack-mode`、`pstack-figure-it-out`、`principle-never-block-on-the-human`。

FamilyUp 以 **Embedded 模式** 复用仓库已安装的 `pstack-*` 与 `principle-*` 能力（位于 `.agents/skills/`）。项目治理、业务不变量和生命周期由 FamilyUp 独占，通用工程方法按事件和风险动态触发。

## 1. 权威来源与优先级

| 知识类型 | 权威来源 |
| --- | --- |
| 业务不变量与项目工程约束 | `AGENTS.md`、`.agents/rules/*`、已确认 PRD/RFC/SCIENCE/VALIDATION |
| 生命周期、门禁与交付决策 | [familyup-issue](../skills/familyup-issue/SKILL.md) 与 [Issue 生命周期](../workflows/issue-lifecycle.md) |
| 正式验收与独立审查 | [familyup-verify](../skills/familyup-verify/SKILL.md)、[familyup-review](../skills/familyup-review/SKILL.md) |
| 项目 UI/UX 设计语言 | [family-growth-ui](../skills/family-growth-ui/SKILL.md)（方案 A「自然疗愈」） |
| 通用工程原则与专项方法 | `.agents/skills/principle-*` 与 `.agents/skills/pstack-*`（Embedded） |
| Subagent 委派与平台适配 | [Subagent 契约与平台适配](subagent-adapter.md) |

**Project Constraints First**：通用工程原则不得覆盖项目约束。例如：
- `principle-make-operations-idempotent` 不替代 [backend-rule.md](backend-rule.md) 的同事务入队、租约、幂等键与 `invalidation_epoch` 校验。
- `principle-laziness-protocol` / `principle-subtract-before-you-add` 不覆盖 Issue 范围边界和用户已有工作保护。
- `principle-prove-it-works` 与 `pstack-tdd` 不替代 [familyup-verify](../skills/familyup-verify/SKILL.md) 的独立 Subagent、真实 PostgreSQL、目标设备及约定的用户手验。
- 通用安全或架构建议不覆盖家庭隔离、虚构数据、AI 来源追溯、纠错即时传播及已确认 PRD/RFC 决策。

## 2. Embedded 调用契约与禁用清单

- **禁止作为顶层生命周期运行**：`pstack-mode`（含 `playbooks/opening-a-pr.md`、`shipping.md`、`babysit.md`、`autopilot-*`、`autonomous-run.md`、`multi-phase-plan.md`、`bug-fix.md`、`feature.md`）、`pstack-figure-it-out`、`principle-never-block-on-the-human`。
- **调用边界**：每次调用 Embedded 能力必须明确当前阶段、目标、授权范围、预期产出和禁止行为。Embedded 能力不得启动新生命周期、扩大 Issue 范围、修改已确认需求或验收标准、跳过 FamilyUp 门禁，或接管 Git 提交、推送、PR 与 Issue 收尾。
- **回流规则**：Embedded 能力完成后返回调用阶段；若发现需要实质改变需求、范围、数据兼容或验收标准，交由 [familyup-issue](../skills/familyup-issue/SKILL.md) 回到 Clarify。
- **反多 Agent 膨胀**：`pstack-swarm`、`pstack-arena`、`pstack-interrogate` 仅限显式请求或高风险/争议场景；Embedded 叶子 Skill 不得未经当前阶段批准自动升级为多 Agent 扇出。
- **加载方式**：仓库内 `pstack-*` 与 `principle-*` 均设置了 `disable-model-invocation: true`，宿主可能不将其列入自动发现列表。必须按表中精确路径直接读取目标 `SKILL.md` 后再应用，禁止凭记忆假设规则或向 shell 发送 `/skill` 命令。
- **Subagent 覆盖**：调用会派发 Subagent 的 pstack 能力时，[Subagent 契约与平台适配](subagent-adapter.md) **覆盖** `pstack-mode/references/runtime.md` 与 `pstack-mode/worker.md`，禁止指示子 Agent 读取 `pstack-mode/SKILL.md` 或 `pstack-mode/worker.md`。

## 3. 动态工程触发矩阵

**简单任务保持简单**：范围清晰、局部且低风险的改动跳过可选 pstack 能力，直接按阶段推进（但不得跳过 `familyup-issue` 的必要澄清检查或 `familyup-verify` 正式验收门禁）。

| 工程事件 | 触发级别 | 目标能力与精确路径 | 适用阶段与执行边界 |
| --- | --- | --- | --- |
| 前提或核心数据结构存疑 | 按需 | `.agents/skills/principle-foundational-thinking/SKILL.md` | Clarify / Plan；仅分析，不扩大范围 |
| 复杂状态流转或分散分支逻辑 | 按需 | `.agents/skills/principle-model-the-domain/SKILL.md` | Plan / Implement；服从 RFC 架构边界 |
| 跨模块/跨端契约设计 | 推荐 | `.agents/skills/pstack-architect/SKILL.md` | Plan；仅出 2 套候选形状，不自动升级 `pstack-arena` |
| 多个高价值候选方案需对比 | 仅高风险/显式 | `.agents/skills/pstack-arena/SKILL.md` | Plan；需隔离输出目录，由父阶段决策 |
| 高风险或有争议的设计/交付 | 仅高风险/显式 | `.agents/skills/pstack-interrogate/SKILL.md` | Plan / Review；严格只读主工作区，仅报告实测发现 |
| 同一假设下连续修复失败（≥2 次） | **强制** | `.agents/skills/principle-attack-the-premise/SKILL.md` | Debug / Implement；写出并验证隐含前提，禁止重复盲试 |
| 复杂缺陷或表面修补无效 | **强制** | `.agents/skills/principle-fix-root-causes/SKILL.md` | Debug / Implement；追踪首次出错点，不靠防御性掩盖 |
| 追溯历史动机或回归引入点 | 按需 | `.agents/skills/pstack-why/SKILL.md` | Clarify / Debug；只读 Git 历史 |
| 有低成本本地测试路径的缺陷/回归 | 按需 | `.agents/skills/pstack-tdd/SKILL.md` | Implement；仅作工程自验，不替代 `familyup-verify` |
| TypeScript 类型与边界约束设计 | 按需 | `.agents/skills/pstack-typescript-best-practices/SKILL.md`<br>`.agents/skills/principle-type-system-discipline/SKILL.md` | Implement（移动端/TS）；服从 `mobile-rule.md` |
| 变更影响面超出直接 grep 范围 | 按需 | `.agents/skills/pstack-blast-radius/SKILL.md` | Implement / Review；指向本地 diff，Review 中主工作区只读 |
| 交付前清理 AI 冗余代码或注释 | 按需 | `.agents/skills/pstack-deslop/SKILL.md`<br>`.agents/skills/pstack-no-comments/SKILL.md` | **仅限 Implement（Verify 前）**；保留必要中文/规范引用注释，若派发子 Agent 须经 `subagent-adapter.md` |
| 可独立并行且资源隔离的子任务 | 仅显式/多切片 | `.agents/skills/pstack-swarm/SKILL.md` | Implement / Verify；必须通过 `subagent-adapter.md` 隔离共享资源 |
| 验证真实 CLI 或可执行构建产物 | 按需 | `.agents/skills/principle-prove-it-works/SKILL.md`<br>`.agents/skills/pstack-control-cli/SKILL.md` | Verify；验证真实产物行为，不替代 `familyup-verify` 独立 Subagent 门禁 |
| 任何性能声明或前后对比数据 | **强制** | `.agents/skills/pstack-benchmark-checklist/SKILL.md` | Verify / Review；未满足检查项不得宣称提速或回归 |
| 重复出现可预防的同类错误 | 按需 | `.agents/skills/principle-encode-lessons-in-structure/SKILL.md` | Implement；在授权范围内优先落为类型/Lint/单测 |
| 长时多阶段任务需可审计决策轨迹 | 按需 | `.agents/skills/pstack-show-me-your-work/SKILL.md` | 跨阶段；默认保留本地 TSV，不擅自提交 |

> 仅在明确授权改造仓库规则或流程时，才可调用 `pstack-correct`、`pstack-no-prose`、`pstack-automate-me`、`pstack-reflect`。
