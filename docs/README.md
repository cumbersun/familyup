# 项目文档

本目录集中保存 FamilyUp 的产品、技术、科学与验证文档。文档中的相对链接均以本目录为基准。

| 文档 | 内容 | 状态 |
|---|---|---|
| [模块化 PRD 与技术实现总览](modules/README.md) | 按模块拆分的 PRD 摘要、技术架构总模块（00）与当前代码实现（01–07），采用总结 + 渐进式披露结构 | 现行基线 |
| [`PRODUCT-DISCOVERY.md`](PRODUCT-DISCOVERY.md) | 原始需求、方案演进、产品决策与未验证假设 | 基线 |
| [`PRD.md`](PRD.md) | 产品定位、MVP 范围、功能需求、业务规则与验收标准 | 草案 |
| [`RFC.md`](RFC.md) | 技术决策、架构边界、数据模型、AI 工作流与实施顺序 | 草案 |
| [`SCIENCE.md`](SCIENCE.md) | 科学框架、家庭成长认知模型与教育指导规范 | 草案 |
| [`EVIDENCE.md`](EVIDENCE.md) | 研究证据账本、适用边界与产品追溯 | 草案 |
| [科学资料候选集](../knowledge/science/INDEX.md) | 证据摘要、来源许可与运行时发布名单 | 待审查 |
| [`VALIDATION.md`](VALIDATION.md) | 验证路线、评测规则、决策阈值与上线门槛 | 草案 |
| [`DATA-LIFECYCLE.md`](DATA-LIFECYCLE.md) | 原文、音频、日志、备份及第三方副本保留期与清理责任 | 草案 |
| [`BACKUP-DRILL.md`](BACKUP-DRILL.md) | 备份恢复与删除账本重放演练手册 | 草案 |
| [`RUNBOOK.md`](RUNBOOK.md) | 小规模候选环境部署、告警、停用与回滚运行手册 | 草案 |
| [`PRE-TRIAL-REVIEW.md`](PRE-TRIAL-REVIEW.md) | 试用前专业、隐私、供应商、数据处理审查台账与事件应急流程 | 草案 |
| [`G1-DECISION.md`](G1-DECISION.md) | G1 准入决议、VALIDATION §8/§10 证据索引与复测计划 | 草案 |
| [UI-GUIDELINES.md](UI-GUIDELINES.md) | 家长 App 设计变量、组件状态、页面布局与设备验收 | 草案 |
| [MVP-CONTAINERS.md](MVP-CONTAINERS.md) | sp002 MVP 九容器映射、入口返回与设备走查清单 | 草案 |
| [validation/sp002-mvp-acceptance.md](validation/sp002-mvp-acceptance.md) | sp002 VALIDATION §10 M 适用验收追溯与 AC-01–16 复核报告 | 草案 |
| [WBS.md](WBS.md) | 实施方案、工作包与验收追溯 | 草案 |

## 阅读顺序

1. 快速了解全貌：先读 [模块化总览](modules/README.md) 与 [00 · 技术架构总模块](modules/00-tech-architecture.md)，再按需进入具体业务模块（01–07）。
2. 追溯产品决策来源：阅读 [`PRODUCT-DISCOVERY.md`](PRODUCT-DISCOVERY.md)。
3. 核对完整契约与科学边界：阅读 [`PRD.md`](PRD.md) 与 [`SCIENCE.md`](SCIENCE.md)。
4. 实施与验收前：阅读 [`RFC.md`](RFC.md) 与 [`VALIDATION.md`](VALIDATION.md)。
5. 引用科学结论时：回到 [`EVIDENCE.md`](EVIDENCE.md) 核对证据与限制。

> 文档均处于设计或草案阶段，不表示产品已经实现，也不表示已通过科学、安全或合规评审。
- [`DEPLOYMENT.md`](DEPLOYMENT.md) | 小规模候选环境部署记录与运维要点 | 草案 |
