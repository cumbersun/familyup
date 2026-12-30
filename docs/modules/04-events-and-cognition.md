# 04 · 结构化成长事件与家庭认知（F04 / F05）

> **一句话总结**：从顾问与日记原文即时提取结构化成长事件（带原文字节锚点与重复候选标记），并通过每日增量整理维护「单 Markdown + 段落来源清单（manifest）」家庭认知文档；支持家长查看来源、补充观察与即时生效的事实/解释纠错，纠错与发布共享家庭行锁避免旧任务覆盖。

## 速览表

| 维度 | 内容 |
|---|---|
| 对应 PRD / RFC | [PRD F04/F05](../PRD.md#f04-结构化成长事件pd-017018) · [RFC §5–6](../RFC.md#6-家庭认知单文档与即时一致性) · [TD-003](../RFC.md#1-技术决策) |
| 实现状态 | **已落地**（事件提取与去重、单文档认知定时调度与发布、补充观察、事实/解释纠错即时生效） |
| 后端入口 | `apps/backend/internal/family/events.go` · `cognition.go` · `cognition_publish.go` · `corrections.go` |
| 前端入口 | `apps/mobile/CognitionScreen.tsx` · `apps/mobile/cognition.ts` |
| 核心数据表 | `growth_events`, `event_sources`, `cognition_versions`, `corrections`, `invalidations`（迁移 `00009`–`00012`） |

---

## 1. PRD 需求摘要

- **F04 结构化成长事件（BR-03/04/05）**：
  - 顾问与日记共享同一事件提取管线；保存原文后立即异步提取，不等待每日整理。
  - 只提取具有成长意义的观察、实践、反馈与明确时间信息；普通闲聊、未执行建议、纯推测不提取；未知发生时间不以记录时间冒充。
  - 跨来源明确为同一事件时关联多个来源；疑似重复保留 `possible_duplicate_of` 标记，不强行合并或重复累计。
  - 首版不设独立事件管理页面。
- **F05 家庭认知（BR-06/07, TD-003）**：
  - 单一 Markdown 文档 + 段落来源清单（`manifest`），覆盖儿童成长（C01–C08）、家长成长（P01–P06）、家庭成长（F01–F04）及辅助章节，动态生成主题，无信息保持未知，不打分、不贴人格标签。
  - 家长可查看有效认知、追溯来源原文、提交**补充观察**（生成新来源，不覆盖旧原文）或提交**纠错**（区分事实更正 `fact` 与解释更正 `interpretation`）。
  - 事实更正立即停用错误段落；解释更正保留原始观察并附加家长解释；任何后台重建或重叠拆分不得复活已纠正内容。

---

## 2. 当前技术实现

### 2.1 API 与 Worker 入口

| 入口 | 类型 | 说明 |
|---|---|---|
| `GET /family/cognition` | HTTP API | 返回当前有效认知投影（`version`, `markdown`, `manifest`），自动过滤失效来源与已纠正段落 |
| `POST /family/cognition/corrections` | HTTP API | 提交事实更正（`kind=fact`）或解释更正（`kind=interpretation`），同事务推进 `epoch` 与 `input_seq` 即时生效 |
| `POST /family/cognition/observations` | HTTP API | 针对认知段落提交补充观察，幂等创建新 `source` 并入队提取，不覆写旧原文 |
| `extract_message` / `extract_diary` | Worker Job | `ExtractEvents`：基于原文提取观察/实践事件，记录 `start_byte`/`end_byte` 原文锚点与去重候选 |
| `ScheduleCognition` | Worker 定时 | 每分钟按家庭时区检查新增 `input_seq`，为有增量的活跃家庭入队 `organize_cognition` |
| `organize_cognition` | Worker Job | `OrganizeCognition`：读一致性快照 → 生成新 Markdown + manifest → 家庭行锁校验后原子发布并推进 `processed_input_seq` |

### 2.2 即时纠错与并发发布一致性

```mermaid
flowchart LR
  S[新增/编辑原文] -->|同事务| E[ExtractEvents\n带字节锚点与去重]
  E --> W[推进 input_seq]
  W --> O[OrganizeCognition\n读快照并生成候选版本]
  C[家长事实/解释纠错] -->|家庭行锁| I[递增 invalidation_epoch\n即时过滤失效段落]
  O --> L{发布前校验\nstatus=active & epoch未变\n& base_id/processed_seq一致}
  I -.-> L
  L -->|通过| P[原子发布 cognition_versions\n推进 processed_input_seq]
  L -->|冲突| D[丢弃旧候选 等待下一轮]
```

---

<details>
<summary>展开：段落 Manifest 规则、纠错持久性与测试覆盖</summary>

### 关键不变量实现
- **证据锚定**：`event_sources` 记录 `(source_id, source_revision, start_byte, end_byte)`，确保每个提取片段严格对应原文子串，不编造频次或未知日期。
- **跨重组纠错保留**：即使后续产生与被纠正证据字节重叠的新事件拆分，`OrganizeCognition` 仍通过锚定范围与 `corrections` 约束过滤已停用命题，防止旧观察复活。
- **前端展示（`CognitionScreen.tsx`）**：展示当前有效认知文档与段落来源按钮，支持查看对应原文版本、提交补充观察、提交事实/解释更正，并处理冲突刷新。

### 上游追溯与测试
- [PRD.md §6 F04/F05](../PRD.md#f04-结构化成长事件pd-017018) · [PRD.md §8.5](../PRD.md#85-家庭认知f05) · [RFC.md §6.1](../RFC.md#61-认知更新契约全局评审-p0-0103p1-020405)
- 测试证据：`apps/backend/integration/events_test.go`、`apps/backend/integration/cognition_test.go`、`apps/backend/integration/corrections_test.go`

</details>
