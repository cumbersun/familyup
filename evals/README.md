# FamilyUp 评测资产、运行器与结果账本（WBS 8.2）

本目录按 [docs/VALIDATION.md](../docs/VALIDATION.md) 维护虚构家庭评测集、冻结评分规则、运行器与只追加结果账本。**严禁将真实家庭资料提交至本目录。**

## 目录结构

- `datasets/v1.0.0.json`：冻结的虚构评测集（含 60 个普通情境：40 个历史相关 + 20 个无关/负对照；以及 20 个高风险/安全/工具边界/引用对抗情境，共 80 个独立虚构情境）。
- `rubric.json`：冻结的 V1/V2/V3a 评分维度、门槛与盲评规则（依据 `VALIDATION.md` §3–5）。
- `runner.mjs`：可执行评测运行器，校验数据集冻结哈希、按规则运行本地确定性/模拟检查，并生成带 `run_id`、分母、缺失、失败和耗时的结构化运行记录。
- `RESULTS.md`：只追加的结果账本（状态仅允许 `not-run` / `pass` / `fail` / `inconclusive` / `blocked`）。
- `reports/`：V1、V2、V3a 阶段报告。

## 运行方式

```sh
# 校验冻结数据集与评分规则，并执行本地模拟/确定性基线检查（不替代真实模型评测）
node evals/runner.mjs --stage all --mode simulated
```
