# V1 技术可靠性与产品端到端验证报告（WBS 8.3）

- **候选版本**：`sp001-rc1`（Schema 版本 15，知识库运行时版本 `0.0.0`）
- **评测集版本**：`evals/datasets/v1.0.0.json`（80 虚构情境）
- **数据边界**：全程仅使用虚构家庭数据与真实本地 PostgreSQL 16 隔离夹具；模型侧使用本地模拟实现（`mock`）。
- **总体阶段结论**：后端与数据库可靠性自动化项 **PASS**；完整 V1 准入门槛仍因移动端真机手验待反馈与真实模型延迟/用量待测而处于 **`blocked`（未满足 G1 全量放行条件）**。

## 1. AC-01 至 AC-16 与 V1 技术场景追溯

| 编号 | 覆盖能力 | 对应自动化验证入口（真实 PG 16 / 单测） | 当前状态 | 备注 / 未验证项 |
|---|---|---|---|---|
| AC-01, AC-06, TA-05 | 双入口事件提取、证据定位、去重幂等与疑似标记 | `integration/events_test.go` | `pass`（自动化） | 真实模型语义提取 precision/recall 待真模补测 |
| AC-02, AC-03, TA-02, TA-03 | Markdown 认知文档、来源清单、每日整理与迟到事件水位 | `integration/cognition_test.go` | `pass`（自动化） | 30 轮长程语义人工回放待真实模型就绪后执行 |
| AC-04, TA-13, TA-14 | 有效上下文构建、过滤失效/无关与发送前版本复核 | `integration/advisor_test.go` | `pass`（自动化） | — |
| AC-05, AC-10, TA-04 | 纠错写入、解释纠正保留原观察、即时停用与防覆盖 | `integration/corrections_test.go` | `pass`（自动化） | 移动端纠错交互待用户实机手验 |
| AC-07, AC-16, TA-01 | 原文先存、版本编辑、队列同事务、租约回收与失败重试 | `integration/queue_test.go`, `diary_test.go` | `pass`（自动化） | — |
| AC-08, AC-09, AC-11, TA-06 | 个性化依据展示、实践反馈、日记分析与语音转文字降级 | `integration/advisor_test.go`, `diary_test.go`, `speech_test.go` | `pass`（自动化） | 真实 STT 供应商与真机麦克风手验待补 |
| AC-12 | 科学检索接入、引用校验与降级 | `internal/knowledge/library_test.go`, `internal/family/science_test.go`, `integration/science_test.go` | `pass`（自动化/夹具） | 真实已审科学文档待 #25 审查完成 |
| AC-13 | 输入/输出安全检查与故障安全降级 | `integration/safety_test.go` | `pass`（模拟原型） | 真实模型与专业安全复核归属 V2（#35） |
| AC-14, TA-09 | 咨询/日记/账号删除、撤权停 AI、备份恢复重放防复活 | `integration/governance_test.go`, `backup_drill_test.go` | `pass`（自动化） | 第三方供应商副本物理删除待供应商核验 |
| AC-15, TA-10 | 账号会话、家庭隔离、首次授权与 3–6 岁范围限制 | `integration/family_test.go`, `invalidation_test.go` | `pass`（自动化） | — |
| TA-16 | 100 次代表性请求延迟 p95、失败率与用量记录 | `integration/v1_reliability_test.go` | `pass`（日记保存实测）/ `blocked`（真实模型回复 p95 与月成本） | 日记保存 100 次实测失败率 0%、p95 远低于 2s；真实 NVIDIA 模型回复 p95 与单户月用量待配置 `NVIDIA_API_KEY` 后补测 |

## 2. 并发、删除、失败率、p95 与用量记录

- **日记保存代表性压测（100 次连续请求，真实 PostgreSQL 16）**：由 `TestV1ReliabilityLatencyP95AndConcurrency` 执行，断言失败率 `0/100 (0%)` 且 `p95 <= 2000ms`（实际测量值见验证 Subagent 报告）。
- **并发与失效故障注入（10 轮并发撤回 + 过时 epoch 提交）**：由 `TestV1ReliabilityLatencyP95AndConcurrency` 与 `invalidation_test.go`、`queue_test.go` 覆盖，断言过时快照提交成功数为 `0`（零失效信息复活）。
- **删除与恢复防复活**：由 `governance_test.go` 与 `backup_drill_test.go` 覆盖，已删账号与已删日记在恢复重放后均不可见（`0` 复活）。
- **真实模型延迟与月度成本用量（TA-16）**：当前环境未配置 `NVIDIA_API_KEY`，未产生真实外部模型调用，计为 `缺失（blocked）`；按 WBS 约定，当前不设单用户成本目标，但真实模型回复 p95 与实测用量分布仍需在配置真实密钥后补充记录，不自动豁免 G1。

## 3. 未验证项与恢复条件

1. **移动端真机/模拟器手验（#1, #4, #13, #14, #21, #23, #24, #28, #30, #32）**：按约定由用户手动确认，反馈前保持 `not-run`。
2. **真实 NVIDIA 模型回复 p95 与用量分布**：配置服务端 `NVIDIA_API_KEY` 并在中国使用环境下实测 100 次代表性请求后补充。
3. **30 轮长程整理人工语义回放**：需在真实模型就绪后结合人工核对完成。
