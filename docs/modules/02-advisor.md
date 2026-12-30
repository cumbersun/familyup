# 02 · AI 教育顾问（F02）

> **一句话总结**：App 默认首页入口，支持新建/继续/删除咨询、保存家长原文、装配有效家庭上下文与科学检索、调用真实 LLM 生成可追溯建议，并支持取消、失败重试与实践反馈闭环；未配置 LLM 时明确展示「即将开放」。

## 速览表

| 维度 | 内容 |
|---|---|
| 对应 PRD / RFC | [PRD F02](../PRD.md#f02-ai-教育顾问pd-003004005010015023035) · [RFC §5, §7](../RFC.md#5-原文咨询日记与事件) |
| 实现状态 | **已落地**（会话/消息/回复/取消/反馈/上下文依据/真实 NVIDIA LLM 接入/未配置即将开放） |
| 后端入口 | `apps/backend/internal/family/advisor.go` · `advisor_context.go` · `safety.go` · `science.go` |
| 前端入口 | `apps/mobile/AdvisorScreen.tsx` · `apps/mobile/advisor.ts` |
| 核心数据表 | `conversations`, `advisor_messages`, `advisor_attempts`, `sources`, `source_revisions`（迁移 `00008`, `00013`, `00019`, `00020`） |

---

## 1. PRD 需求摘要

- **核心能力**：新建（标题选填）、继续、倒序分页查看历史及删除咨询会话。
- **原文优先（INV-05）**：用户消息先幂等落库再触发回复生成；生成失败或取消时原文完整保留，可基于同一原文重试，不重复创建来源。
- **上下文与可追溯（BR-09）**：结合当前有效家庭认知、相关当天/近期来源及历史对话生成建议，仅在相关时引用，并支持家长点击查看本轮所依据的原文版本。
- **实践反馈**：家长可针对某条已完成建议记录自然语言实践反馈（`feedbackFor`），不强制打分，不设独立任务。
- **失效语义**：来源被编辑、撤回或家庭发生纠错后，依赖旧版本的历史回复标记为 `invalidated`，不继续暴露旧内容，允许基于当前有效来源重新生成。

---

## 2. 当前技术实现

### 2.1 API 契约

| 方法与路径 | 说明 | 关键语义 |
|---|---|---|
| `GET /advisor/conversations` | 游标分页（`before`，每页 30 条）列出家庭咨询 | 自动回退首条有效消息摘要或「新咨询」 |
| `POST /advisor/conversations` | 幂等创建咨询（`Idempotency-Key` + 可选 `title` ≤120 字） | 同键异标题返回 409 |
| `DELETE /advisor/conversations/:id` | 删除咨询并写入删除账本、推进 `epoch`、异步清理 | 见模块 06 |
| `GET /advisor/conversations/:id/messages` | 游标分页读取消息及最新有效 `result` | 自动识别 `invalidated` / 超时 `failed` |
| `POST /advisor/conversations/:id/messages` | 幂等保存用户消息（可选 `feedbackFor`）并入队 `extract_message` | 校验 `feedbackFor` 指向本会话已完成回复 |
| `POST /advisor/messages/:id/reply` | 幂等生成或重试回复（`Idempotency-Key`） | 外部 LLM 调用在事务外，发布前校验 `CommitWithCheck` |
| `POST /advisor/messages/:id/reply/cancel` | 取消生成中或待生成的回复 | 持久化 `cancelled`，保留原文 |

### 2.2 回复生成与发布流程

```mermaid
flowchart TD
  A[POST /advisor/messages/:id/reply] --> B[读有效原文、资料资格、历史与上下文]
  B --> C[插入 advisor_attempts 记录并提交事务]
  C --> D[CommitWithCheck 复核家庭/授权/epoch]
  D --> E{输入风险分流?}
  E -->|urgent/harmful/professional| F[返回安全分流提示 不调用 LLM]
  E -->|正常| G{LLM Provider 已配置?}
  G -->|否| H[返回 failed + code=feature_coming_soon + 即将开放]
  G -->|是| I[调用真实 LLM Generate]
  I --> J[输出安全校验 + 按需科学检索校验]
  J --> K[CommitWithCheck 原子回写 advisor_attempts]
  F --> K
  H --> K
```

### 2.3 上下文装配与降级规则
- **装配逻辑（`advisor_context.go`）**：仅当 `eligible == true`（3–6 岁精准年龄）且 `provider != nil` 时，读取同会话最近有效历史（上限 8 条 / 3600 字）以及相关有效家庭认知/近期原文块，过滤已撤回、已失效及超长内容。
- **未配置 LLM**：返回 `state: "failed", code: "feature_coming_soon", notice: "即将开放"`，前端在消息卡片中直接显示「即将开放」并隐藏无效重试按钮。
- **超龄或年龄精度不足**：不注入家庭历史上下文，使用低风险通用系统提示词生成，并附加 `code: "age_scope"` 提示。

---

<details>
<summary>展开：状态机、前端交互细节与测试覆盖</summary>

### 回复状态机（`advisor_attempts`）
- `pending`（刚保存消息）→ `generating`（请求中）→ `completed` / `failed` / `cancelled`
- 租约过期（`expires_at <= now()` 且 `result IS NULL`）查询时自动呈现 `failed`（`generation_unavailable`），允许重试。
- 家庭 `invalidation_epoch` 或原文 `revision` 变化后，历史已完成回复在列表中呈现 `invalidated`，前端提示「此前的回复已失效。可基于当前有效来源重新生成。」

### 前端交互细节（`AdvisorScreen.tsx`）
- 未发送草稿/标题离开时触发 `confirmDiscard` 二次确认；处理 Android 硬件返回键与软键盘遮挡（`KeyboardAvoidingView`）。
- 列表滚动位置在进入/退出详情时保存并恢复；点击「查看本轮依据」时核对最新原文 `revision`，若已修改则即时将回复置为 `invalidated`。
- 完整缓冲输出后再展示，不流式透出未经安全检查的文本。

### 上游追溯与测试
- [PRD.md §6 F02](../PRD.md#f02-ai-教育顾问pd-003004005010015023035) · [PRD.md §8.3](../PRD.md#83-ai-教育顾问f02f06)
- 测试证据：`apps/backend/integration/advisor_test.go`（含真实 `NvidiaProvider` 端到端测试、取消/失效/反馈/未配置即将开放）

</details>
