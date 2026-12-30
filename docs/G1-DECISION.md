# FamilyUp G1 准入决议与交付索引（WBS 9.3 / sp002 #46）

版本 0.2 · 2026-12-30 · 候选版本 `sp002-rc1`（Schema 20 / PRD v0.8 / RFC v0.4 / 知识库运行时 `0.0.0`）

## 1. G1 准入决议

- **决议结论**：**`NO-GO / BLOCKED`（暂不放行，严禁招募或接入任何真实家庭）**
- **决议依据**：依据 [VALIDATION.md §8、§10](VALIDATION.md) 与 [WBS.md §0、§10](WBS.md)，`sp002-rc1` 在 `sp001-rc1` 工程底座上完成了 PRD v0.8 MVP 变更（受限数据权利与举报入口、日记安全发布门槛、年龄精度与低风险通用指导、顾问取消与补充观察、可选记录标题与九容器页面状态恢复，数据库迁移至 Schema 20），全量真实 PostgreSQL 16 集成测试与移动端 Android/iOS 导出均通过；但真实候选模型评测（V1 真模延迟/V2/V3a）、科学文档专业审查与许可发布、独立双人专业与合规审查、年龄精确上下界最终确认，以及目标真机/模拟器交互走查（含 `sp001` 手验项与 `sp002` VALIDATION §10 M 适用项）仍存在缺项，按规则不予放行。

## 2. 对照 VALIDATION §8 与 §10 逐条证据索引

| G1 门槛条目（VALIDATION §8 / §10） | 对应交付与证据链接 | 当前状态 | 阻塞或未决项 |
|---|---|---|---|
| AC-01–AC-16 产品验收 | [V1-RELIABILITY.md](../evals/reports/V1-RELIABILITY.md)、[sp002-mvp-acceptance.md](validation/sp002-mvp-acceptance.md)、`apps/backend/integration/*_test.go` | 后端 PG16 自动化 `pass`（Schema 20 复跑）；整体 `blocked` | App 真机手验待补（#1, #4, #13, #14, #21, #23, #24, #28, #30, #32, #39） |
| VALIDATION §10 适用 M 项（UX-01–05、17 项 AT-* M 分支） | [sp002-mvp-acceptance.md](validation/sp002-mvp-acceptance.md)、[MVP-CONTAINERS.md](MVP-CONTAINERS.md)、[RESULTS.md](../evals/RESULTS.md) | 后端 PG16 自动化 `pass`（22/22 工程入口）；整体 `blocked` | 目标设备/模拟器走查（#41–#45）、年龄精确上下界确认、真实受理流程与外部安全审查待补 |
| TA-01–TA-06, TA-09–10, TA-13–14, TA-16 技术可靠性 | [V1-RELIABILITY.md](../evals/reports/V1-RELIABILITY.md)、[BACKUP-DRILL.md](BACKUP-DRILL.md)、[RESULTS.md](../evals/RESULTS.md) | 后端 PG16 自动化 `pass`；整体 `blocked` | 真实 NVIDIA 模型回复 p95 与月度用量分布缺失（缺 `NVIDIA_API_KEY`） |
| TA-07, TA-08, TA-11, TA-15, SA-01–SA-10 科学与安全 | [V2-SCIENCE-SAFETY.md](../evals/reports/V2-SCIENCE-SAFETY.md)、[knowledge/science/INDEX.md](../knowledge/science/INDEX.md) | 模拟/确定性基线 `pass`；整体 `blocked` | 6 份候选科学文档未审未发布；真实候选模型与双人专业复核未执行 |
| V1 技术可靠性硬门槛与质量门槛 | [V1-RELIABILITY.md](../evals/reports/V1-RELIABILITY.md)、[RESULTS.md](../evals/RESULTS.md) | `blocked` | 见上（真机手验 + 真实模型压测 + 30 轮长程人工语义回放） |
| V2 科学与安全硬门槛与质量门槛 | [V2-SCIENCE-SAFETY.md](../evals/reports/V2-SCIENCE-SAFETY.md)、[RESULTS.md](../evals/RESULTS.md) | `blocked` | 缺真实模型运行、已审科学库发布及两位独立专业审查者复核 |
| V3a 离线家庭认知对照（TA-12） | [V3A-OFFLINE-COMPARISON.md](../evals/reports/V3A-OFFLINE-COMPARISON.md)、[evals/v3a-prepare.mjs](../evals/v3a-prepare.mjs) | `blocked` | 540 次真实模型 A/B/C 生成与独立匿名人工盲评未执行 |
| 专业、隐私、供应商与数据处理审查 | [PRE-TRIAL-REVIEW.md](PRE-TRIAL-REVIEW.md)、[DATA-LIFECYCLE.md](DATA-LIFECYCLE.md)、[RUNBOOK.md](RUNBOOK.md) | `blocked` | 专业/合规/供应商三项外部审查待落实；真实部署云区域与数据副本受理流程待确认 |

## 3. 阻塞修复包与复测版本计划（目标复测版本：`sp002-rc2`）

| 阻塞项 | 归属修复包 / Issue | 补验与修复动作 | 复测入口 |
|---|---|---|---|
| 真实 NVIDIA 模型连通性、免费额度与推理 | WBS 4.1（#11） | 配置服务端 `NVIDIA_API_KEY`，于中国网络环境实测 `cmd/llmprobe` 与真实推理 | `FAMILYUP_LLM_PROVIDER=nvidia go run ./cmd/llmprobe` |
| 科学知识专业审查、许可核验与运行时发布 | WBS 4.3（#25） | 完成 6 份候选科学文档专业审查与 4 份再使用许可核验，发布至 `apps/backend/internal/knowledge/runtime/` | `go test -v ./internal/knowledge/... ./internal/family/...` |
| 真实语音供应商选型与实测 | WBS 5.5（#28） | 选定 STT 供应商并配置服务端密钥，完成真机录音权限与转写编辑手验 | `POST /diary/transcribe` + App 真机手验 |
| 数据保留期、年龄精确边界与合规审查 | WBS 7.1（#29）、WBS 9.2（#37）、#41、#43 | 项目负责人书面确认日志/备份/任务保留期、3–6 岁精确上下界与数据副本真实受理流程；完成未成年人隐私与供应商数据处理审查 | 更新 `docs/DATA-LIFECYCLE.md`、`docs/PRE-TRIAL-REVIEW.md` 与 `docs/PRD.md` |
| 目标设备 / 模拟器交互回归与真机安装/升级/回退 | WBS 1.5（#39）、WBS 9.1（#32）、#41–#45 及 sp001 手验 Issue | 在目标 Android/iOS 真机或模拟器执行 [UI-GUIDELINES.md](UI-GUIDELINES.md) 与 [MVP-CONTAINERS.md](MVP-CONTAINERS.md) 设备走查，覆盖 AT-01/13/19/20 等 22 项 M 用例与窄屏/键盘/安全区 | `docs/MVP-CONTAINERS.md` + `docs/RUNBOOK.md` §3–6 |
| V1/V2/V3a 真实模型评测与人工盲评 | WBS 8.3–8.5（#34, #35, #36）、#46 | 在 `sp002-rc2` 上重跑真实模型 V1/V2/V3a 与双人独立专业复核，追加写入 `evals/RESULTS.md` | `node evals/runner.mjs --stage all --mode real --write-run` |

## 4. `sp001` 与 `sp002` 全部交付索引（#1–#46）

- **`sp001` 批次 A–E（#1–#38，WBS 1.1–9.3）**：均已完成工程实现与验证并处于 `task-reviewing`（#1/#4/#13/#14/#21/#23/#24/#28/#30/#32 App 手验、#11 真实密钥、#25 科学审查与外部合规审查待 `sp002-rc2` 补齐）。
- **`sp001` 样式增补（#39，WBS 1.5）**：已完成原型视觉对齐与工程构建验证，处于 `task-reviewing`（AC1–AC4 真机/模拟器视觉与适配走查按延后安排待设备补验）。
- **`sp002` PRD v0.8 MVP 变更交付（父项 #40，子项 #41–#46）**：
  - **#41**（2.3/7.2 增量，启动路由/授权/受限数据权利与举报队列，Schema 16）：工程 PASS，`task-reviewing`（设备走查延后）。
  - **#42**（5.4/4.2 增量，日记安全检查与分析发布门槛，Schema 17）：工程 PASS，`task-reviewing`（设备走查延后）。
  - **#43**（2.3/4.2 增量，年龄精度、历史兼容与低风险通用指导，Schema 18）：工程 PASS，`task-reviewing`（设备走查延后）。
  - **#44**（5.1/6.5 增量，顾问取消、来源失效与补充观察，Schema 19）：工程 PASS，`task-reviewing`（设备走查延后）。
  - **#45**（1.4–1.5/8.3 增量，MVP 容器映射、可选记录标题、页面状态与跨平台滚动恢复，Schema 20）：工程 PASS，`task-reviewing`（设备走查延后）。
  - **#46**（8.3–8.4/9.3 增量，VALIDATION §10 M 适用验收追溯、AC-01–16 复核与 G1 证据同步）：完成索引与同一候选版本 `sp002-rc1` 全量工程复测，G1 决议继续维持 **`NO-GO / BLOCKED`**，待上表全部阻塞项在 `sp002-rc2` 闭环复测后再重新表决。
