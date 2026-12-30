# 03 · 成长日记与语音转写（F03）

> **一句话总结**：支持随时记录与编辑成长日记（原文独立保存、可仅记录不分析），提供独立的安全风险检查、Worker 异步 AI 观察分析与「继续对话」转顾问能力；语音转写后端已支持 OpenAI 兼容 STT 适配器，未配置或前端尚未接入原生录音时明确显示「即将开放」。

## 速览表

| 维度 | 内容 |
|---|---|
| 对应 PRD / RFC | [PRD F03](../PRD.md#f03-成长日记pd-009021023033037) · [RFC §5, §10.1](../RFC.md#5-原文咨询日记与事件) |
| 实现状态 | 日记 CRUD、版本编辑、独立安全检查、异步分析、延续对话 **已落地**；移动端原生录音与默认 STT **即将开放** |
| 后端入口 | `apps/backend/internal/family/source.go` · `diary.go` · `diary_analysis.go` · `speech.go` · `internal/stt/stt.go` |
| 前端入口 | `apps/mobile/DiaryScreen.tsx` · `diary.ts` · `speech.ts` |
| 核心数据表 | `sources`, `source_revisions`, `diary_analyses`, `diary_safety_checks`, `conversations`（迁移 `00005`, `00014`, `00017`, `00020`） |

---

## 1. PRD 需求摘要

- **独立保存（INV-05）**：支持文本（及未来语音转文字后可编辑确认）保存日记；可仅记录美好经历，不强制触发 AI 分析或建议。
- **可选字段**：标题选填（≤120 字），发生日期选填（`YYYY-MM-DD`，允许未知，不以记录时间冒充）。
- **版本与失效**：编辑产生新 `revision`，旧版分析与衍生依赖立即失效；删除日记按 BR-07 清理衍生数据，不机械删除关联对话中独立提供的新事实。
- **安全门控（RFC §10.1）**：仅记录日记也需执行输入安全风险检查；普通分析结果只有在「分析完成 + 安全检查完成且 `risk=allowed` + 输出校验通过 + 版本/epoch 一致」时才可展示（`delivery=available`）。
- **语音边界**：录音仅临时转写，不默认长期存储；识别失败保留当前草稿并允许改用文本输入。

---

## 2. 当前技术实现

### 2.1 API 契约

| 方法与路径 | 说明 | 关键语义 |
|---|---|---|
| `GET /diary` | 游标分页（`before`，每页 30 条）倒序列出有效日记 | 按创建顺序稳定排序，编辑不重排 |
| `POST /sources`（`entry=diary`） | 幂等创建日记原文并同事务入队 `extract_diary` | 返回 `id`、`revision=1` |
| `GET /sources/:id` | 读取最新有效原文与元信息 | 跨家庭返回 404 |
| `PATCH /sources/:id` | 乐观锁（`expectedRevision`）编辑日记，生成新 `revision` | 推进 `epoch` 并失效旧分析/旧事件 |
| `DELETE /sources/:id` | 撤回/删除日记并进入删除账本与异步清理 | 见模块 06 |
| `POST /sources/:id/safety` | 对当前日记版本执行输入风险检查并写入 `diary_safety_checks` | 规则分流不依赖 LLM |
| `GET /diary/:id/analysis` | 读取当前版本/epoch 下的分析状态与放行结果（`delivery`） | 严格校验安全门控后才返回 `observation` |
| `POST /diary/:id/analysis` | 幂等入队 `analyze_diary` 异步任务 | `pending`/`running` 时幂等返回 |
| `POST /diary/:id/conversation` | 按 `(family_id, diary_source_id, diary_revision)` 幂等打开或复用延续对话 | 跳转顾问页并注入该日记为上下文 |
| `POST /diary/transcribe` | 临时音频 Base64 语音转写（不落库、不自动创建日记） | 未配置 STT 时返回 HTTP 501 `feature_coming_soon` |

### 2.2 日记保存、安全检查与分析发布门控

```mermaid
flowchart LR
  A[保存/编辑日记] --> B[事务写入 source_revisions + 入队 extract_diary]
  B --> C[详情页触发 POST /sources/:id/safety]
  C --> D[写入 diary_safety_checks\nrisk: allowed / response_required]
  B --> E[用户点击 分析日记\nPOST /diary/:id/analysis]
  E --> F[Worker 执行 AnalyzeDiary\n调用真实 LLM 生成观察]
  D --> G{发布门控\nstate=completed & safety=completed\n& risk=allowed & outputChecked}
  F --> G
  G -->|通过| H[delivery=available 展示观察]
  G -->|未通过| I[delivery=withheld 隐藏普通观察]
```

### 2.3 未配置与未支持功能的「即将开放」处理
- **日记分析**：当 Worker 未配置真实 LLM（`provider == nil`）时，`AnalyzeDiary` 写入 `state: "failed", code: "feature_coming_soon", notice: "即将开放"`，前端在日记分析区直接展示「即将开放」。
- **语音转文字**：后端 `internal/stt/stt.go` 仅保留真实 `openai_compatible` 适配器；未配置时返回 501 `feature_coming_soon`。前端 `speech.ts` 已移除假音频 `PROTOTYPE_AUDIO_BASE64`，`voiceRecordingSupported = false`，编辑页按钮标示「语音转文字（即将开放）」，点击后提示直接使用文本输入。

---

<details>
<summary>展开：前端页面状态、校验规则与待办事项</summary>

### 前端交互细节（`DiaryScreen.tsx`）
- 三个视图状态：`list`（列表）/`detail`（详情）/`edit`（新建与编辑），保留列表滚动偏移与草稿离开确认。
- 详情页自动轮询（1.2s 间隔）`pending`/`running` 状态的分析结果；离开页面或切换 Tab 时自动 `AbortController` 取消请求与定时器。
- 编辑冲突（HTTP 409）保留当前草稿并提示用户复制后刷新详情。

### 待办 / 后续增强
- 接入 Expo 原生音频录制模块（如 `expo-audio` / `expo-av`）并对接已配置好的真实 STT 服务商，验证录音临时处理与权限拒绝降级。

### 上游追溯与测试
- [PRD.md §6 F03](../PRD.md#f03-成长日记pd-009021023033037) · [PRD.md §8.4](../PRD.md#84-成长日记f03f04)
- 测试证据：`apps/backend/integration/diary_test.go`、`apps/backend/integration/speech_test.go`、`apps/backend/internal/stt/stt_test.go`

</details>
