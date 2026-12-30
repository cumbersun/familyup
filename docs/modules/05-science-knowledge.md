# 05 · 科学知识检索与引用校验（F06 / TD-001）

> **一句话总结**：遵循 TD-001 不引入向量数据库，由后端内置只读科学文档工具供模型在预算内自主搜索与阅读适龄精简 Markdown 资料，并对模型输出的引用做严格 ID/版本/年龄核验；无匹配、错龄、伪造引用或知识库为空时安全降级，不编造科学结论。

## 速览表

| 维度 | 内容 |
|---|---|
| 对应 PRD / RFC | [PRD F06](../PRD.md#f06-科学知识与建议pd-019030) · [RFC §8](../RFC.md#8-科学知识td-001) · [TD-001 / TD-005](../RFC.md#1-技术决策) |
| 实现状态 | **检索引擎与引用校验已落地**；`knowledge/science/drafts/` 含 6 篇候选草稿，生产运行时发布集 `runtime/index.json` 当前为空（等待专业审查批准后发布） |
| 后端入口 | `apps/backend/internal/knowledge/library.go` · `tools.go` · `apps/backend/internal/family/science.go` |
| 知识资产路径 | `knowledge/science/INDEX.md` · `knowledge/science/manifest.json` · `apps/backend/internal/knowledge/runtime/index.json` |
| 家长端入口 | 无独立配置页；通过顾问回复 / 日记分析中的 `scienceCitations` 与 `knowledgeVersion` 按需展示 |

---

## 1. PRD 需求摘要

- **宽松循证（BR-11）**：通用模型 + 经审查的精简权威 Markdown 文档（候选来源 WHO、UNICEF、AAP、CDC 等），由 Agent 自主搜索阅读，不建向量数据库或独立 RAG 服务。
- **必检触发条件（RFC §8.1）**：涉及发展里程碑、适龄性判断、具体策略效果或科学依据/引用的问题必须触发检索；普通日常记录或纯家庭事实不必检索。
- **严格核验与降级**：
  - 仅发布 `review=approved` 且 `license=approved` 的文档供运行时检索。
  - 所有对外引用必须属于本轮实际读取（`Consulted`）且年龄适用的文档；发现伪造 ID、版本不匹配、超龄、无匹配或检索预算耗尽时，必须清空未核验引用并给出降级说明。

---

## 2. 当前技术实现

### 2.1 只读工具契约（`internal/knowledge/tools.go`）

| 工具名 | 参数 | 返回与安全约束 |
|---|---|---|
| `list_knowledge` | 可选分类/年龄 | 返回受限数量的已批准文档元数据列表 |
| `search_knowledge` | `query`（中文子串/关键词/标题） | 按当前儿童年龄过滤，返回匹配元数据摘要 |
| `read_knowledge` | 白名单文档 `id` | 仅读取嵌入式 FS 中的已批准文档正文，拒绝路径穿越与未批准文档 |

- 每次检索会话（`knowledge.Session`）受工具调用次数与读取文档数预算限制（超限返回 `knowledge.ErrBudget`）。

### 2.2 检索与引用核验流程（`internal/family/science.go`）

```mermaid
flowchart TD
  A[顾问回复 / 日记分析] --> B{精准适龄且命中\nscienceMustSearchPattern?}
  B -->|否| C[跳过检索]
  B -->|是| D[Start Session 绑定儿童年龄]
  D --> E[模型工具循环 search/read\n或确定性关键词检索]
  E --> F[verifyScienceCitations\n校验 Consulted + Version + MinAge..MaxAge]
  F -->|通过| G[附带 verified citations 与 knowledgeVersion]
  F -->|无匹配/超龄| H[降级 code=science_no_match]
  F -->|伪造ID/版本错配| I[降级 code=citation_unverified]
  F -->|库不可用/超预算| J[降级 code=science_unavailable]
```

---

<details>
<summary>展开：候选知识资产现状与待完成审批</summary>

### 当前知识库资产状态
- **研发候选草稿**（`knowledge/science/drafts/`，共 6 篇，尚未进入运行时发布集）：
  - `development.md`、`emotion.md`、`play.md`、`coparenting.md`、`combined-support.md`、`safety.md`
- **运行时嵌入式库**（`apps/backend/internal/knowledge/runtime/index.json`）：
  - 当前为 0 篇已批准文档；因此生产环境下触发必检问题时会按设计干净降级为 `science_no_match` 并附带限制说明，绝不编造引用。
  - 待专业与许可审查通过后，将批准文档写入 `runtime/` 并更新 `releaseVersion` 即可生效。

### 上游追溯与测试
- [SCIENCE.md](../SCIENCE.md) · [EVIDENCE.md](../EVIDENCE.md) · [knowledge/science/INDEX.md](../../knowledge/science/INDEX.md)
- 测试证据：`apps/backend/internal/knowledge/library_test.go`、`apps/backend/internal/family/science_test.go`、`apps/backend/integration/science_test.go`

</details>
