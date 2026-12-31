---
name: familyup-review
description: 双面通用的纯只读静态审查叶子：对照 FamilyUp 需求、PLAN_SPEC、代码差异（本地 git diff 或 MultiCA gh pr diff）与同版本验证证据定位实证缺陷及验证缺口。不改代码、不嵌套派发验证、不接管收尾。
---

# 独立方案与交付静态审查

可在本地 [familyup-issue](../familyup-issue/SKILL.md) 的 Review 阶段、MultiCA `FamilyUp Verifier` 阶段 A 或用户单独审查请求中调用。本 Skill 严格只读（支持本地 `git diff` 与零切分支 `gh pr diff`），输出 [审查报告](../../templates/review.md) 后返回调用方，**不修改代码、不切分支、不自行触发复测或收尾**。

1. **确认审查对象与版本**：核对 Issue、最新 `PLAN_SPEC`（仅认 OWNER 发布）、代码差异和同版本验证证据（本地验收报告或 PR CI `pr-gate` + Worker 本地证据）。确认证据绑定当前交付 SHA，无过期证据。
2. **对照权威领域规则核查风险**（按改动路径直接读取命中规则，不重复维护细则）：
   - 通用代码与边界：[code-rule.md](../../rules/code-rule.md)、[project-rule.md](../../rules/project-rule.md)
   - Go 服务、家庭隔离、事务、`CommitWithCheck` 与迁移：[backend-rule.md](../../rules/backend-rule.md)
   - 家长 App 交互与 React 性能门禁：[mobile-rule.md](../../rules/mobile-rule.md)（仅视觉/排版/交互改动对照 [family-growth-ui](../family-growth-ui/SKILL.md)，headless 环境严禁打开 `references/*.png`）
   - 产品 AI 顾问、安全分流与真实回归边界：[agent-rule.md](../../rules/agent-rule.md)
3. **专项强检项**：
   - **跨端契约兼容性**：凡改动 Go HTTP 路由、JSON struct tag、错误码或 `apps/mobile/*.ts` 校验器，必须核对 `DisallowUnknownFields()` 与 `auth.ts` 运行时校验，显式判定 `Backward-Compatible`、`Atomic Cross-End` 或 `BREAKING (P0/P1)`。
   - **授权范围与卫生**：无越界修改、无真实密钥/`.env`/软链/非虚构家庭数据、无混入无关脏提交、小白版人类验收步骤清晰可照做。
   - **证据诚实性**：严禁放行把空壳 `evals/runner.mjs` 充当 AI 安全/真实模型评测通过，或把未测真机项标为 `PASS` 的交付。
4. **高风险扩展审查（仅限本地交互模式）**：仅在**本地交互模式**下，高风险或争议变更可按 [engineering-rule.md](../../rules/engineering-rule.md) 与 [subagent-adapter.md](../../rules/subagent-adapter.md) 可选派发独立只读审查（`pstack-blast-radius` / `pstack-interrogate`）。**在 MultiCA Verifier 中严禁加载上述两文件或嵌套派发 Subagent。**
5. **输出审查结论并返回**：按 [review.md](../../templates/review.md) 以 `P0 / P1 / P2 / P3` 排序记录每条实证发现（文件行号、触发条件、影响、最小修复建议）与验证缺口；**本 Skill 不直接调用 `familyup-verify`**，而是将缺口与阻塞项交回调用方（本地交互交由 `familyup-issue` 调 `familyup-verify` 或回流 Implement；MultiCA Verifier 据此判定 `REJECT` 回流 Worker 或安全红线 `BLOCKED`）。
