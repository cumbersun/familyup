# 验收报告与人类决策卡片

## 本地验收记录字段

- Issue、WBS、PR 编号、执行阶段、受验 SHA 及路径
- 执行主体（本地 Subagent 或 PR CI `pr-gate` + MultiCA Verifier）、环境、真实或模拟依赖
- 预存失败、阻塞恢复条件、复测范围与分层结论（Tier 1 自动化 vs Tier 2 真机/人工 UAT）

## 统一验证结论决策卡片（PR 与 MultiCA 双边发布）

首 4 行为纯文本机器可读头（不得包在代码块或引用块内，保留字段顺序）；PASS 必须绑定已推送 PR 编号与完整 40 位 `headRefOid`，非 PASS 且尚无 PR 时 `VERIFIER_PR` / `VERIFIER_SHA` 可填 `NONE`。

```markdown
VERIFIER_RESULT: <PASS|REJECT|BLOCKED>
VERIFIER_PR: <PR 纯数字编号，或 NONE>
VERIFIER_SHA: <40 位完整十六进制 headRefOid，或 NONE>
VERIFIER_ISSUE: #<GitHub Issue 编号>

> ### 🟢 审验通过 — 符合自动合并条件（合入后待人类真机/本地 UAT）
> （命中敏感路径用：`🟡 审验通过 — 涉及安全/核心后端/迁移/护栏敏感域，请维护者在 GitHub UI 人工确认合并`；打回用：`🔴 未通过 — 暂勿合并（已打回 Worker 修复 N/3）`；阻塞用：`⛔ 阻塞 — 暂勿合并（需人工介入）`）

| 核验项 | 结果 |
| --- | --- |
| **改动概况（大白话）** | 一两句话说明用户/系统发生了什么变化，以及本次风险等级 |
| **PR / 精确 SHA** | `#<pr>` (`<sha前8位>`) → `main` |
| **PR CI (`pr-gate`)** | ✅ 全绿（列出实际执行的检查） / ❌ 失败（列出失败项） |
| **跨端契约兼容性** | 无跨端 / Backward-Compatible / Atomic Cross-End / BREAKING (REJECT) |
| **打回计数 / 已核规则** | `<prior>/3` · `AGENTS.md`, `.agents/rules/...` |

#### 逐条验收场景核验
| # | 验收场景 | 验证方式 | 状态 | 证据 / 原因 |
| --- | --- | --- | --- | --- |
| 1 | <大白话场景> | PR CI / 静态审查 / Worker 实测 | ✅ 通过 / ❌ 不通过 / ⚠️ 待真机 UAT（NOT RUN） | <简明证据或根因行号> |

#### 人类验收步骤（小白可直接照做）
> **前置准备**：<明确是否需先 `git pull && migrate up` 重启 API/Worker，及是否需要手机 Expo Go>
1. **步骤 1（对应场景 1）**：`<可直接复制的命令或精确界面点击路径>` → **预期看到**：`<明确结果>`
```

> 严禁将 `evals/runner.mjs` 标为 AI 安全或真实模型评测通过证据；单包代码 PR 仅允许对真机交互/视觉/真实外部模型项标 `⚠️ 待真机 UAT（NOT RUN）`，G1/`release-gate` 专项缺证据仍须输出 `BLOCKED`。
