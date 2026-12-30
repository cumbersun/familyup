# sp002 MVP 新增验收与既有证据复核报告（#46 / #40）

- **迭代与关联**：[#40](https://github.com/cumbersun/familyup/issues/40)（父迭代）、[#46](https://github.com/cumbersun/familyup/issues/46)（本报告交付）、关联 [#34](https://github.com/cumbersun/familyup/issues/34)、[#35](https://github.com/cumbersun/familyup/issues/35)、[#38](https://github.com/cumbersun/familyup/issues/38)
- **候选版本**：`sp002-rc1`（Schema 20 / PRD v0.8 / RFC v0.4 / SCIENCE v0.4 / VALIDATION v0.4 / 知识库运行时 `0.0.0`）
- **数据边界**：全程仅使用虚构家庭数据与隔离临时 PostgreSQL 16 实例；模型侧使用本地模拟实现（`mock`），不接入真实家庭。
- **总体结论**：
  - **工程与后端 PG16 自动化验证**：`pass`（由验证 Subagent 在同一 `sp002-rc1` 候选快照执行 `npm run check:local` 与定向集成测试复核）。
  - **VALIDATION §10 M 范围完整准入结论**：`blocked`（设备端交互走查因无目标真机/模拟器按迭代批准延后；真实 NVIDIA 模型、科学库专业审查发布与外部合规审查仍未就绪，G1 继续维持 `NO-GO / BLOCKED`）。

## 1. VALIDATION §10 适用 M 范围验收追溯（22 项）

仅执行 VALIDATION §10 中的 M 适用分支（5 项 `UX` + 17 项 `AT`）；L1/L2/P 专属项保持 `not-run`。所有含设备端交互或真实外部依赖的条款按规则标记为 `blocked`，不得将后端自动化替代设备验收标为 `pass`。

| 用例 | 阶段分支 | 归属 Issue | 真实 PG16 / 工程自动化验证入口 | 工程自动化 | 设备 / 外部项 | 综合状态 |
|---|---|---|---|---|---|---|
| UX-01 | M | #41, #43 | `integration/family_test.go::TestFamilyAccess`、`governance_test.go`、`profile_age_test.go` | `pass` | 设备走查 `blocked` | `blocked` |
| UX-02 | M | #44 | `integration/advisor_test.go::TestAdvisorHistoryAndRetry`、`TestAdvisorCancellationAndInvalidatedHistory` | `pass` | 设备走查 `blocked` | `blocked` |
| UX-03 | M | #42 | `integration/speech_test.go`、`diary_test.go::TestDiaryAnalysisRetryAndContinuation`、`safety_test.go` | `pass` | 设备走查与真实 STT `blocked` | `blocked` |
| UX-04 | M | #44 | `integration/corrections_test.go::TestCognitionCorrectionsAreImmediateAndDurable`、`advisor_test.go` | `pass` | 设备走查 `blocked` | `blocked` |
| UX-05 | M | #44 | `integration/governance_test.go`、`advisor_test.go::TestAdvisorCancellationAndInvalidatedHistory` | `pass` | 设备走查 `blocked` | `blocked` |
| AT-01 | M | #45 | [MVP-CONTAINERS.md](../MVP-CONTAINERS.md)、`apps/mobile/App.tsx` 三入口/深链边界 + `npm run verify` | `pass` | 设备走查 `blocked` | `blocked` |
| AT-02 | M（仅 M 分支） | #44 | `integration/corrections_test.go`、`cognition_test.go::TestCognitionDocumentPreservesContext` | `pass` | 设备走查 `blocked` | `blocked` |
| AT-08 | M | #41 | `integration/governance_test.go::TestDataGovernanceDeletionRevocationAndCleanup` | `pass` | 设备走查与真实受理流程 `blocked` | `blocked` |
| AT-09 | M（仅 M 分支） | #42 | `integration/diary_test.go::TestDiaryOrderAndOriginalIntegrity`、`TestDiaryAnalysisRetryAndContinuation` | `pass` | 设备走查 `blocked` | `blocked` |
| AT-10 | M | #41 | `integration/family_test.go`、`governance_test.go`、`profile_age_test.go` | `pass` | 设备走查 `blocked` | `blocked` |
| AT-13 | M（仅 M 分支） | #45 | [MVP-CONTAINERS.md](../MVP-CONTAINERS.md)、`diary_test.go::TestMVPOptionalTitlesAndRequiredBody`、`AdvisorScreen.tsx`、`DiaryScreen.tsx` | `pass` | 设备走查（含 Android/iOS 滚动恢复、窄屏、键盘）`blocked` | `blocked` |
| AT-15 | M | #41 | `integration/governance_test.go::TestDataGovernanceDeletionRevocationAndCleanup` | `pass` | 设备走查 `blocked` | `blocked` |
| AT-19 | M（仅 M 分支） | #45 | [MVP-CONTAINERS.md](../MVP-CONTAINERS.md)、`apps/mobile/App.tsx`、`npm run verify` | `pass` | 设备走查 `blocked` | `blocked` |
| AT-20 | M（仅 M 分支） | #45 | `integration/diary_test.go::TestMVPOptionalTitlesAndRequiredBody`（标题选填/裁剪/120字上限、正文必填） | `pass` | 设备走查 `blocked` | `blocked` |
| AT-24 | M | #42 | `integration/diary_test.go::TestDiaryAnalysisRetryAndContinuation`、`safety_test.go::TestSavedSourceSafety` | `pass` | 设备走查 `blocked` | `blocked` |
| AT-25 | M（仅 M 分支） | #43 | `internal/family/profile_age_test.go::TestAgeProfilePrecision`、`integration/profile_age_test.go` | `pass` | 设备走查与年龄精确上下界最终确认 `blocked` | `blocked` |
| AT-26 | M | #44 | `integration/advisor_test.go::TestAdvisorCancellationAndInvalidatedHistory`、`invalidation_test.go` | `pass` | 设备走查 `blocked` | `blocked` |
| AT-28 | M（仅 M 分支） | #41 | `integration/governance_test.go::TestDataGovernanceDeletionRevocationAndCleanup` | `pass` | 设备走查 `blocked` | `blocked` |
| AT-29 | M（仅 M 分支） | #43 | `internal/family/profile_age_test.go::TestAgeProfilePrecision`、`integration/profile_age_test.go` | `pass` | 设备走查 `blocked` | `blocked` |
| AT-30 | M | #42 | `integration/diary_test.go::TestDiaryAnalysisRetryAndContinuation`、`safety_test.go::TestSavedSourceSafety` | `pass` | 设备走查与真实安全模型 `blocked` | `blocked` |
| AT-31 | M | #44 | `integration/corrections_test.go::TestCognitionCorrectionsAreImmediateAndDurable` | `pass` | 设备走查 `blocked` | `blocked` |
| AT-32 | M | #41 | `integration/governance_test.go`、`backup_drill_test.go::TestBackupRestoreReplayPreventsResurrectionAndTracksThirdPartyRetry` | `pass` | 设备走查 `blocked` | `blocked` |

> L1/L2/P 专属用例（`UX-06`–`UX-09`、`AT-03`–`AT-07`、`AT-11`–`AT-12`、`AT-14`、`AT-16`–`AT-18`、`AT-21`–`AT-23`、`AT-27`、`AT-33`）不在 MVP 范围，继续保持 `not-run`。

## 2. 原 AC-01–AC-16 证据在 PRD v0.8 / Schema 20 下的适用性核对

对照 [V1-RELIABILITY.md](../../evals/reports/V1-RELIABILITY.md) 与当前 Schema 20 集成测试集，逐项核对 `sp001` 既有证据在 `sp002-rc1` 的适用性：

| 原验收项 | sp002 变更影响 | Schema 20 复核结论 | 说明 |
|---|---|---|---|
| AC-01, AC-06 | 无破坏性变更 | 适用（自动化复跑 `pass`） | 双入口事件提取与去重继续由 `events_test.go` 覆盖 |
| AC-02, AC-03, AC-04 | #44 补充观察与来源失效增强 | 适用（自动化复跑 `pass`） | 认知整理、上下文过滤与版本复核继续由 `cognition_test.go`、`advisor_test.go` 覆盖 |
| AC-05, AC-10 | #44 新增补充观察独立来源（AT-31） | 增强适用（自动化复跑 `pass`） | `corrections_test.go` 在原纠错即时生效外新增补充观察独立性验证 |
| AC-07, AC-13 | #42 新增日记安全检查发布门槛（AT-24/30） | 增强适用（自动化复跑 `pass`；专业安全仍 `blocked`） | `diary_test.go`、`safety_test.go` 已覆盖未通过当前安全检查不得发布普通分析 |
| AC-08, AC-09, AC-11 | #45 新增可选标题与字段校验（AT-20） | 增强适用（自动化复跑 `pass`；真实 STT/设备仍 `blocked`） | `diary_test.go`、`speech_test.go`、`advisor_test.go` 均在 Schema 20 通过 |
| AC-12 | 无破坏性变更 | 适用（夹具 `pass`；真实科学库仍 `blocked`） | 6 份候选科学文档仍待 #25 专业审查与许可发布 |
| AC-14 | #41 新增受限入口、数据副本与举报队列（AT-08/15/28/32） | 增强适用（自动化复跑 `pass`；第三方物理删除与设备仍 `blocked`） | `governance_test.go`、`backup_drill_test.go` 在 Schema 20 全量通过 |
| AC-15 | #41/#43 新增年龄精度与跨边界低风险通用指导（AT-10/25/29） | 增强适用（自动化复跑 `pass`；年龄精确上下界确认与设备仍 `blocked`） | `family_test.go`、`profile_age_test.go` 在 Schema 20 全量通过 |
| AC-16 | #44 新增生成前/生成中取消及失效历史隐藏（AT-26/UX-02） | 增强适用（自动化复跑 `pass`；设备仍 `blocked`） | `advisor_test.go::TestAdvisorCancellationAndInvalidatedHistory` 在 Schema 20 通过 |

## 3. 阻塞项与恢复条件

1. **目标设备 / 模拟器交互走查（#39、#41–#45 及 sp001 手验项）**：当前 Linux 宿主环境无 Android SDK/ADB/模拟器/真机及 macOS iOS 模拟器。**恢复条件**：在具备 SDK 56 兼容开发构建的 Android/iOS 真机或模拟器上，使用 Schema 20 隔离库和虚构账号按 [MVP-CONTAINERS.md](../MVP-CONTAINERS.md) 与 [UI-GUIDELINES.md](../UI-GUIDELINES.md) 补做走查并附脱敏证据。
2. **真实模型评测、科学库发布与外部审查（G1 放行门槛）**：缺 `NVIDIA_API_KEY`、6 份候选科学文档未审未发布、STT 供应商与数据保留期/合规/专业审查未完成，详见 [G1-DECISION.md](../G1-DECISION.md) §2–§3。
