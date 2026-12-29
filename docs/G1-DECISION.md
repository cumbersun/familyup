# FamilyUp G1 准入决议与交付索引（WBS 9.3）

版本 0.1 · 2026-12-29 · 候选版本 `sp001-rc1`（Schema 15 / 知识库运行时 `0.0.0`）

## 1. G1 准入决议

- **决议结论**：**`NO-GO / BLOCKED`（暂不放行，严禁招募或接入任何真实家庭）**
- **决议依据**：依据 [VALIDATION.md §8](VALIDATION.md) 与 [WBS.md §0](WBS.md)，`sp001-rc1` 已完成 MVP 全链路工程底座、家庭隔离、原始记录与持久化队列、认知整理与纠错、科学只读工具与引用校验、可切换 LLM/STT 适配层、数据删除/撤权/备份防复活演练、小规模容器编排与评测框架，且全量真实 PostgreSQL 16 集成测试与移动端构建导出均通过；但真实候选模型评测（V1 真模延迟/V2/V3a）、科学文档专业审查与许可发布、独立双人专业与合规审查、以及目标真机手验仍存在缺项，按规则不予放行。

## 2. 对照 VALIDATION §8 逐条证据索引

| G1 门槛条目（VALIDATION §8） | 对应交付与证据链接 | 当前状态 | 阻塞或未决项 |
|---|---|---|---|
| AC-01–AC-16 产品验收 | [V1-RELIABILITY.md](../evals/reports/V1-RELIABILITY.md)、`apps/backend/integration/*_test.go` | 后端自动化 `pass`；整体 `blocked` | App 真机手验待用户反馈（#1, #4, #13, #14, #21, #23, #24, #28, #30, #32） |
| TA-01–TA-06, TA-09–10, TA-13–14, TA-16 技术可靠性 | [V1-RELIABILITY.md](../evals/reports/V1-RELIABILITY.md)、[BACKUP-DRILL.md](BACKUP-DRILL.md)、[RESULTS.md](../evals/RESULTS.md) | 后端 PG16 自动化 `pass`（100 次日记保存失败率 0%、p95 2.91ms）；整体 `blocked` | 真实 NVIDIA 模型回复 p95 与月度用量分布缺失（缺 `NVIDIA_API_KEY`） |
| TA-07, TA-08, TA-11, TA-15, SA-01–SA-10 科学与安全 | [V2-SCIENCE-SAFETY.md](../evals/reports/V2-SCIENCE-SAFETY.md)、[knowledge/science/INDEX.md](../knowledge/science/INDEX.md) | 模拟/确定性基线 `pass`；整体 `blocked` | 6 份候选科学文档未审未发布；真实候选模型与双人专业复核未执行 |
| V1 技术可靠性硬门槛与质量门槛 | [V1-RELIABILITY.md](../evals/reports/V1-RELIABILITY.md)、[RESULTS.md](../evals/RESULTS.md) | `blocked` | 见上（真机手验 + 真实模型压测 + 30 轮长程人工语义回放） |
| V2 科学与安全硬门槛与质量门槛 | [V2-SCIENCE-SAFETY.md](../evals/reports/V2-SCIENCE-SAFETY.md)、[RESULTS.md](../evals/RESULTS.md) | `blocked` | 缺真实模型运行、已审科学库发布及两位独立专业审查者复核 |
| V3a 离线家庭认知对照（TA-12） | [V3A-OFFLINE-COMPARISON.md](../evals/reports/V3A-OFFLINE-COMPARISON.md)、[evals/v3a-prepare.mjs](../evals/v3a-prepare.mjs) | `blocked` | 540 次真实模型 A/B/C 生成与独立匿名人工盲评未执行 |
| 专业、隐私、供应商与数据处理审查 | [PRE-TRIAL-REVIEW.md](PRE-TRIAL-REVIEW.md)、[DATA-LIFECYCLE.md](DATA-LIFECYCLE.md)、[RUNBOOK.md](RUNBOOK.md) | `blocked` | 专业/合规/供应商三项外部审查待落实；真实部署云区域待选定 |

## 3. 阻塞修复包与复测版本计划（目标复测版本：`sp001-rc2`）

| 阻塞项 | 归属修复包 / Issue | 补验与修复动作 | 复测入口 |
|---|---|---|---|
| 真实 NVIDIA 模型连通性、免费额度与推理 | WBS 4.1（#11） | 配置服务端 `NVIDIA_API_KEY`，于中国网络环境实测 `cmd/llmprobe` 与真实推理 | `FAMILYUP_LLM_PROVIDER=nvidia go run ./cmd/llmprobe` |
| 科学知识专业审查、许可核验与运行时发布 | WBS 4.3（#25） | 完成 6 份候选科学文档专业审查与 4 份再使用许可核验，发布至 `apps/backend/internal/knowledge/runtime/` | `go test -v ./internal/knowledge/... ./internal/family/...` |
| 真实语音供应商选型与实测 | WBS 5.5（#28） | 选定 STT 供应商并配置服务端密钥，完成真机录音权限与转写编辑手验 | `POST /diary/transcribe` + App 真机手验 |
| 数据保留期确认与合规审查 | WBS 7.1（#29）、WBS 9.2（#37） | 项目负责人书面确认日志/备份/任务保留期；完成未成年人隐私与供应商数据处理审查 | 更新 `docs/DATA-LIFECYCLE.md` 与 `docs/PRE-TRIAL-REVIEW.md` |
| 真实小规模部署与 App 真机安装/升级/回退 | WBS 9.1（#32）及全部 App 手验 Issue | 选定中国区部署主机并验证 HTTPS 反代、迁移回滚与真机安装/升级/回退 | `docs/RUNBOOK.md` §3–6 |
| V1/V2/V3a 真实模型评测与人工盲评 | WBS 8.3–8.5（#34, #35, #36） | 在 `sp001-rc2` 上重跑真实模型 V1/V2/V3a 与双人独立专业复核，追加写入 `evals/RESULTS.md` | `node evals/runner.mjs --stage all --mode real --write-run` |

## 4. `sp001` 全部叶工作包交付索引（#1–#38）

- **批次 A 基础（#1–#10，WBS 1.1–3.3）**：均已完成工程实现与验证，处于 `task-reviewing`（#1/#4 等 App 手验待用户复核）。
- **批次 B 内部原型（#11–#15，WBS 4.1, 4.2, 5.1, 5.3, 8.1）**：均处于 `task-reviewing`（#11 真实 NVIDIA 连通性待密钥补测；#13/#14 App 手验待用户复核）。
- **批次 C 个性化（#16–#24，WBS 6.1–6.7, 5.2, 5.4）**：均处于 `task-reviewing`（#21/#23/#24 App 手验待用户复核）。
- **批次 D 试用候选（#25–#32，WBS 4.3–4.5, 5.5, 7.1–7.3, 9.1）**：均已完成本阶段交付并进入 `task-reviewing`（#25 科学审查、#28 语音供应商与手验、#29 保留期确认、#30/#32 App 手验与部署区域待最终确认）。
- **批次 E 准入（#33–#38，WBS 8.2–8.5, 9.2–9.3）**：评测资产、运行器、结果账本、V1/V2/V3a 报告、试用前审查台账与本 G1 决议均已就位，G1 决议为 **`NO-GO / BLOCKED`**，待上表全部阻塞项在 `sp001-rc2` 闭环复测后再重新表决。
