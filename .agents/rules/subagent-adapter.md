# Subagent 契约与平台适配（仅限本地交互面）

> **执行面硬边界**：本文件仅用于**本地交互会话**派发同会话原生 Subagent（如 `familyup-verify`）。在 MultiCA 无人值守流水线中，Worker（Antigravity）与 Verifier（Codex）已通过独立进程、独立 worktree 与异构模型实现更强物理隔离，**MultiCA Worker 与 Verifier 均禁止加载本文件或嵌套派发 Subagent**。

本文件是 FamilyUp 全部本地直接、间接及 pstack 派发 Subagent 的唯一委派契约与平台适配规范。在 FamilyUp 中，本契约 **覆盖** `pstack-mode/references/runtime.md` 与 `pstack-mode/worker.md`。

## 1. 统一委派契约

每次委派按以下结构组装任务简报，不默认引入固定角色目录：

```text
Base Worker Contract
  + Project Context
  + Stage Context
  + Task Brief
  → Platform Adapter
  → Native Subagent
```

### 必需上下文（所有 Subagent 必须收到，含 pstack-swarm / pstack-arena / pstack-interrogate 派发的子 Agent）

1. **Base Worker Contract**：
   - 严格在授权目标、路径和只读/可写边界内工作，保护用户已有未提交改动。
   - **禁止**读取或启用 `pstack-mode/SKILL.md` 与 `pstack-mode/worker.md`；禁止擅自提交、推送、开 PR、合并、改 Issue 状态、删除数据或开启定时任务。
   - **递归约束**：默认禁止子 Agent 再派发下级 Subagent，除非父 Agent 显式授权且宿主支持。
   - 证据诚实：未执行的检查标 `NOT RUN`，条件不足标 `BLOCKED`，禁止伪造 `PASS` 或静默弱化断言。
2. **Project Context**：根 `AGENTS.md` 核心约束（虚构家庭数据、家庭隔离、原文独立保存、纠错即时生效、AI 输出非独立事实、不泄露密钥）及本次任务适用的 `.agents/rules/*`。
3. **Stage Context**：当前 Issue 编号、WBS、所处阶段、验收条款/场景编号、执行版本（基线 SHA 或受验快照/路径）及工作区隔离方式。
4. **Task Brief**：具体任务目标、输入文件、预期产出格式、验证命令或证据标准、允许与禁止操作。

### 按任务性质区分权限与产出

| 任务性质 | 写入权限 | 隔离要求 | 必需产出 |
| --- | --- | --- | --- |
| **验证（Verify）** | 只读仓库；临时输出仅写任务专用目录 | 共用端口/PG/构建产物时使用独立资源或串行 | 逐场景版本、命令、工作目录、环境、退出码/行为、脱敏证据及 `PASS/FAIL/BLOCKED/NOT RUN` |
| **审查（Review）** | 严格只读主工作区（复现探针仅限隔离 worktree/临时目录） | 独立上下文，不共享实现者偏见 | 按 P0–P3 排序的实证发现、位置、触发条件、影响、最小修复与验证缺口 |
| **调查（Investigate）** | 默认只读；禁止擅自改业务代码 | 只读共享工作区即可 | 受影响版本、最小复现/对照结果、证据支持的根因与回归风险 |
| **实现（Implement）** | 仅允许修改简报指定的路径或独占工作区 | 多写者必须分隔离工作区或互不重叠文件，先分离共享状态再串行 | 变更文件清单、受验快照、工程自验结果与未决风险 |

## 2. 平台适配层（Platform Adapter）

Adapter 仅负责原生 Agent 生命周期、工具映射、工作区隔离、能力检测与合法降级，不承担业务规则、验收判定或生命周期决策。不实现独立 Agent Runtime。

### 通用原则

- **原生工具优先**：运行时按宿主实际暴露的工具和 Schema 调用，不编造工具名、参数或 slash 命令，不向 shell 发送 `/skill` 或 `$skill`。
- **禁止硬编码模型**：不写死任何模型名、厂商、推理档位或预算；始终继承宿主默认配置（省略模型参数或使用宿主继承项），除非用户显式指定且宿主支持。
- **行为约束声明**：Markdown 契约属于行为约束而非操作系统级沙箱；只读要求、路径范围和禁止远端写入仍需由父 Agent 复核实际 diff 与命令输出。

### 宿主映射（语义规范；具体参数以当前宿主版本 Schema 为准）

| 能力 | Antigravity | Codex | 无原生 Subagent 宿主 |
| --- | --- | --- | --- |
| **创建与等待** | 原生子 Agent 工具（如 `invoke_subagent`），采用系统事件唤醒，不轮询 | 宿主暴露的原生子 Agent 委派工具（如 `spawn_agent` / `wait`），按宿主生命周期等待 | 无可用子 Agent；不得伪造独立执行 |
| **模型配置** | 省略或使用继承项（`inherit`） | 省略或继承宿主默认模型 | — |
| **工作区隔离** | 只读或互不重叠任务用共享工作区（如 `inherit`）；并发写者用隔离模式（如 `branch`/`share`）或独立目录 | 只读共享当前检出；并发写者用独立 git worktree 或互不重叠输出目录 | 串行执行本地任务 |
| **Skill 加载** | 通过 `.agents/skills/<name>/SKILL.md` 直接读取或宿主发现列表 | 通过 `.agents/skills/<name>/SKILL.md` 直接读取或宿主发现列表 | 直接读取 `SKILL.md` |

### 能力检测与合法降级

1. **正式验收门禁（`familyup-verify`）**：若原生 Subagent 不可启动或不可恢复，受影响验收场景必须标记 `BLOCKED`，记录恢复条件并保持门禁关闭；**严禁**用主 Agent 自测伪造独立验证 `PASS`。设备或真实数据库不可用时，对应场景同样标 `BLOCKED`，其余可测项独立报告。
2. **独立对抗审查 / 多方案对比（`pstack-interrogate` / `pstack-arena` / 独立 Review）**：缺少独立 Subagent 时，须显式标注 `self-review（独立审查不可用）` 或 `comparison unavailable`，不得宣称独立多 Agent 评审通过。
3. **非门禁局部工程辅助（如只读调研、多文件读取）**：允许在主线程串行降级并如实披露。
