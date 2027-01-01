# FamilyUp 模块化 PRD 与技术实现总览

> **一句话定位**：面向中国 3–6 岁儿童家长的个性化 AI 教育顾问与成长记录系统，以「持续、可纠正的家庭认知」为核心资产，提供安全、循证、家庭隔离的养育支持。

本文档集按业务与技术边界拆分 [PRD v0.8](../PRD.md) 与 [RFC v0.4](../RFC.md)，并严格对照当前仓库真实代码标明实现状态。每篇文档均遵循 **「总结 + 渐进式披露」** 原则：顶部为 10 秒速览，中段为核心需求与现行实现，底部以折叠块展开完整字段、状态契约与缺口追溯。

---

## 模块地图

| 编号 | 模块 | 对应 PRD / RFC | 阶段 | 当前实现状态 | 核心入口 |
|---|---|---|---|---|---|
| 00 | [技术架构总模块](00-tech-architecture.md) | RFC §1–4, §9–12 / TD-001–005 | M | 已落地（单体 API + Worker + Expo + PG v20） | `cmd/api`, `cmd/worker`, `apps/mobile` |
| 01 | [账号、授权与基础资料](01-auth-and-profile.md) | PRD F01 / RFC §3, §13 | M | 已落地（会话认证、授权版本、适龄精度） | `/auth/*`, `/family/profile`, `SignIn.tsx`, `ProfileForm.tsx` |
| 02 | [AI 教育顾问](02-advisor.md) | PRD F02 / RFC §5, §7 | M | 已落地（真实 LLM 接入，未配置显示即将开放） | `/advisor/*`, `AdvisorScreen.tsx` |
| 03 | [成长日记与语音转写](03-diary-and-speech.md) | PRD F03 / RFC §5, §10 | M | 日记与分析已落地；移动端录音与默认 STT 即将开放 | `/sources`, `/diary/*`, `DiaryScreen.tsx` |
| 04 | [结构化事件与家庭认知](04-events-and-cognition.md) | PRD F04, F05 / RFC §5–6 | M | 已落地（事件提取去重、单文档认知、即时纠错） | `/family/cognition*`, `CognitionScreen.tsx`, `worker` |
| 05 | [科学知识检索与引用校验](05-science-knowledge.md) | PRD F06 / RFC §8 / TD-001 | M | 检索工具与校验已落地；运行时已批准知识库待发布 | `internal/knowledge`, `science.go`, `knowledge/science/` |
| 06 | [安全护栏、隐私与数据治理](06-safety-privacy-governance.md) | PRD F07 / RFC §10 | M | 已落地（风险分流、撤权/删号账本、权利请求） | `/sources/:id/safety`, `/family/consent/revoke`, `RightsRequests.tsx` |
| 07 | [成长档案与实践计划](07-growth-archive-plans.md) | PRD F08（PG-17–24） | L1 | 完整 PRD 设计 + 原型 v2 交互实现；生产代码待 G2 后立项 | `docs/家庭成长原型-v2` 底部「成长」Tab |
| 08 | [儿童 AI 小伙伴](08-child-companion.md) | PRD F09（PG-25–33） | L2 | 完整 PRD 设计 + 原型 v2 交互实现；禁止真实儿童访问，待专项安全评审 | `docs/家庭成长原型-v2` 底部「伙伴」Tab |
| 09 | [家庭多成员与多儿童协作](09-family-collab.md) | PRD F10（PG-35–38） | P | 完整 PRD 设计 + 原型 v2 交互实现；待权限与监护核验评审 | `docs/家庭成长原型-v2`「我的 → 家庭成员/切换儿童」 |
| 10 | [消息提醒、会员商业化与扩展设置](10-reminders-commerce-settings.md) | PRD F11–F13（PG-39–44, 51） | P | 完整 PRD 设计 + 原型 v2 交互实现；待商业与合规评审 | `docs/家庭成长原型-v2`「我的 → 消息/会员/偏好」 |
| — | [后续演进总览（历史索引）](07-future-roadmap.md) | PRD F08–F13 总览 | L1 / L2 / P | 阶段放行总门槛汇总，具体细则见 07–10 | [WBS-DESIGN-PROTOTYPE.md](../WBS-DESIGN-PROTOTYPE.md) |

---

## 模块依赖全景

```mermaid
flowchart TB
  ARCH["00 技术架构总模块\n(Go API + Worker + PostgreSQL + Expo)"]
  AUTH["01 账号、授权与基础资料 (F01)"]
  SAFE["06 安全护栏、隐私与数据治理 (F07)"]
  ADV["02 AI 教育顾问 (F02)"]
  DIARY["03 成长日记与语音转写 (F03)"]
  COG["04 结构化事件与家庭认知 (F04/F05)"]
  SCI["05 科学知识检索与校验 (F06)"]
  FUT["07 后续候选模块 (F08-F13)"]

  ARCH --- AUTH
  ARCH --- SAFE
  AUTH --> ADV
  AUTH --> DIARY
  SAFE --> ADV
  SAFE --> DIARY
  SAFE --> COG
  ADV --> COG
  DIARY --> COG
  COG --> ADV
  SCI --> ADV
  SCI --> DIARY
  COG -.-> FUT
  SAFE -.-> FUT
```

---

## 渐进式阅读建议

- **首次了解项目**：先读本页 → [00 技术架构总模块](00-tech-architecture.md) → 按需打开业务模块 01–06 的顶部速览。
- **开发或排查某个功能**：直接进入对应模块文档的「当前技术实现」与「接口/表/文件映射」章节。
- **评审产品边界、合规红线或验收标准**：展开模块底部的折叠块，并按链接回查 [PRD.md](../PRD.md)、[RFC.md](../RFC.md)、[SCIENCE.md](../SCIENCE.md) 与 [VALIDATION.md](../VALIDATION.md)。
