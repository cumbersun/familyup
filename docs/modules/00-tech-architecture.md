# 00 · 技术架构总模块

> **一句话总结**：FamilyUp 采用「Go 模块化单体 API + 同代码库 Worker + PostgreSQL 单库（含持久化队列）+ React Native/Expo 家长端」的极简架构，不引入 Redis、Kafka 或向量数据库，以家庭隔离、原文独立持久化、epoch 即时失效与安全发布契约为核心技术底座。

## 速览表

| 维度 | 当前实现基线 | 关键决策 / 约束 |
|---|---|---|
| 后端服务 | Go 1.25 + go-zero `rest`（`cmd/api`）+ 同库后台 Worker（`cmd/worker`） | [TD-002](../RFC.md#1-技术决策)：模块化单体 + 同代码库 Worker |
| 数据存储与队列 | PostgreSQL 16（SQL 迁移见 `apps/backend/cmd/migrate/migrations/`，schema `familyup`），`FOR UPDATE SKIP LOCKED` 队列 | [TD-004](../RFC.md#1-技术决策)：事务内入队，无需 Redis/Kafka |
| 客户端 | React Native + Expo SDK 56 + TypeScript + React Compiler（`apps/mobile`） | 3 个主 Tab：顾问、日记、我的；无密钥下发 |
| 模型与语音 | 服务端适配器：`internal/llm`（NVIDIA NIM OpenAI 兼容）、`internal/stt`（OpenAI 兼容） | 已移除 mock/simulated 路径；未配置时返回 `feature_coming_soon` |
| 科学知识 | 只读版本化 Markdown + 内置检索工具（`internal/knowledge`） | [TD-001 / TD-005](../RFC.md#1-技术决策)：无向量库，Agent 自主搜索阅读 |
| 一致性与安全 | 家庭行锁 + `invalidation_epoch` + `input_seq` + 提交前四重校验（`CommitWithCheck`） | 原文与任务同事务；外部模型调用在事务外 |

---

## 1. 系统全景架构

```mermaid
flowchart LR
  subgraph Client["家长端 (Expo / React Native)"]
    UI["顾问 / 日记 / 我的 / 家庭认知 / 隐私权利"]
  end

  subgraph Backend["Go 模块化单体 (apps/backend)"]
    API["cmd/api (HTTP REST)"]
    AUTH["internal/auth\n会话认证"]
    FAM["internal/family\n核心领域与一致性"]
    LLM["internal/llm\nNVIDIA 适配器"]
    STT["internal/stt\nSTT 适配器"]
    KNOW["internal/knowledge\n只读科学文档工具"]
    WRK["cmd/worker\n异步队列消费与调度"]
  end

  subgraph Data["PostgreSQL 16 (familyup schema)"]
    DB[("业务表 + jobs 队列\n+ invalidations + deletion_ledger")]
  end

  EXT_LLM["外部 LLM 服务\n(如 NVIDIA NIM)"]
  EXT_STT["外部 STT 服务\n(OpenAI 兼容)"]

  UI -->|HTTPS + Bearer Token| API
  API --> AUTH
  API --> FAM
  FAM --> DB
  FAM --> LLM --> EXT_LLM
  FAM --> STT --> EXT_STT
  FAM --> KNOW
  WRK --> FAM
  WRK --> DB
```

---

## 2. 工程分层与目录映射

| 层级 | 路径 | 职责 |
|---|---|---|
| API 入口 | `apps/backend/cmd/api/main.go` | 装配路由、PostgreSQL 连接池、环境变量驱动的 LLM/STT Provider |
| Worker 入口 | `apps/backend/cmd/worker/main.go` | 短租约轮询消费 `jobs` 表（事件提取、日记分析、认知整理、删除清理）及分钟级认知调度 |
| 迁移与运维 CLI | `apps/backend/cmd/migrate/`, `cmd/llmprobe/`, `cmd/replay-deletions/` | 数据库迁移（`00001` 起顺序演进）、LLM 脱敏探测、恢复演练删除账本重放 |
| 认证模块 | `apps/backend/internal/auth/auth.go` | 注册/登录/24h 会话/登出/高敏操作二次鉴权（`WithReauthenticatedIdentity`） |
| 家庭领域层 | `apps/backend/internal/family/*.go` | 资料授权、原文版本、顾问、日记、事件、认知、纠错、安全分流、科学检索、治理、队列与失效 |
| 外部适配层 | `apps/backend/internal/llm/`, `internal/stt/`, `internal/knowledge/` | 模型适配器、语音转写适配器、嵌入式只读科学知识库工具 |
| 移动端 App | `apps/mobile/*.tsx`, `apps/mobile/*.ts` | 顾问/日记/资料/认知/隐私权利界面、统一请求封装（`auth.ts`）、自然疗愈视觉变量（`appearance.tsx`） |
| 验证与护栏 | `tooling/check-backend.sh`, `tooling/guardrails.test.cjs` | 临时 PostgreSQL 容器迁移+全量 Go 测试；TypeScript、ESLint、React Compiler 护栏测试 |

---

## 3. 五大核心技术底座

### 3.1 家庭隔离与身份解析
- 服务端严格从 Bearer Token 对应的 `sessions` 推导 `user_id` 与 `family_id`，禁止客户端传入任意家庭 ID。
- 所有业务表均以 `family_id` 作用域隔离，关键关联采用复合外键 `(family_id, id)`，并辅以 `Scope` 校验。

### 3.2 原文优先与事务内入队
- 家长原文（咨询消息、日记、补充观察、纠错）统一落在 `sources` + `source_revisions`，保存原文与 `jobs` 入队在同一数据库事务中完成，确保「原文保存不依赖 AI 成功」（INV-05）。
- 任务 payload 仅保存引用 ID 与版本号，不存原文文本。

### 3.3 并发一致与即时失效（`CommitWithCheck`）
- 任何编辑、撤回、纠错、资料更新、撤权操作均在同一事务内锁定 `families` 行，递增 `invalidation_epoch` 与 `input_seq`，写入 `invalidations`。
- 外部模型调用在数据库事务之外执行；结果发布前必须通过 `CommitWithCheck` 校验：**家庭仍为 `active` + `epoch` 未变化 + 所有依赖 `source` 仍在原 `revision` +（Worker 任务）租约令牌有效**。任一失效即丢弃旧输出。

### 3.4 持久化任务队列（`Queue`）
- 基于 PostgreSQL `jobs` 表，采用 `FOR UPDATE SKIP LOCKED` 领取任务，设置短租约（默认 30s）与随机 `lease_token`。
- 异常退出租约过期自动重领；失败按递增退避重试，达到上限标记 `failed`；过期来源或失效家庭任务标为丢弃。

### 3.5 AI 与 STT 真实供应商接入与降级
- 服务端通过 `FAMILYUP_LLM_PROVIDER`（如 `nvidia` + `NVIDIA_API_KEY`）与 `FAMILYUP_STT_PROVIDER`（如 `openai_compatible`）显式配置真实供应商，密钥仅留服务端。
- 已移除生产路径中的 mock/simulated 实现：未配置或不支持的功能返回 `feature_coming_soon`，前端展示「即将开放」；外部调用失败返回脱敏错误并保留原文允许重试。

---

<details>
<summary>展开：数据库 20 个迁移演进清单与验证命令</summary>

### 数据库迁移清单（`apps/backend/cmd/migrate/migrations/`）

| 迁移 | 内容 | 所属模块 |
|---|---|---|
| `00001` | 创建 `familyup` schema | 00 架构 |
| `00002` | `users`, `sessions` 认证会话 | 01 账号资料 |
| `00003` | `families` 家庭根表与隔离范围 | 00/01 |
| `00004` | `consents`, `profiles` 授权与资料 | 01 账号资料 |
| `00005` | `sources`, `source_revisions` 统一原文版本 | 00/03 |
| `00006` | `jobs` 持久化任务队列与租约 | 00 架构 |
| `00007` | `invalidations` 失效记录与 `invalidation_epoch` | 00/06 |
| `00008` | `conversations`, `advisor_messages`, `advisor_attempts` | 02 教育顾问 |
| `00009`–`00010` | `growth_events`, `event_sources`, 重复候选标记 | 04 事件认知 |
| `00011`–`00012` | `cognition_versions`, `corrections` 单文档认知与纠错 | 04 事件认知 |
| `00013` | `advisor_messages.feedback_for` 实践反馈关联 | 02 教育顾问 |
| `00014` | `diary_analyses` 日记异步分析 | 03 成长日记 |
| `00015`–`00016` | `deletion_ledger`, `rights_requests` 治理与权利请求 | 06 安全隐私 |
| `00017` | `diary_safety_checks` 日记独立安全状态 | 03/06 |
| `00018` | `profiles` 年龄精度字段（周岁/估计/出生年月） | 01 账号资料 |
| `00019` | `advisor_attempts.request_key` 回复幂等与取消 | 02 教育顾问 |
| `00020` | `conversations.title` / `source_revisions.title` 可选标题 | 02/03 |
| `00021` | `profiles` 身份称呼与关系字段（`child_nickname`、`parent_name`、`parent_relation`） | 01 账号资料 |

### 标准验证入口
- 前端与护栏：`npm run verify`（`tsc` + `eslint` + `guardrails.test.cjs` + Android/iOS `expo export`）
- 后端全量：`bash tooling/check-backend.sh`（构建全部 `cmd/...` + 临时 PostgreSQL 容器迁移 + `go test -count=1 ./...`）
- 一键全量：`npm run check:local`

### 已知技术待确认项（来自 RFC §10/§12）
- 生产环境认证方式（当前为本地用户名密码 + 24h 会话，发布前确认托管认证或验证码方案）
- 生产模型/STT 供应商选型、部署地区、数据留存期限与 RPO/RTO 目标
- PostgreSQL RLS 数据库角色加固（当前已完成服务层家庭解析与复合外键约束）

### 上游追溯
- [RFC.md](../RFC.md)（完整技术设计 v0.4）
- [DATA-LIFECYCLE.md](../DATA-LIFECYCLE.md) · [BACKUP-DRILL.md](../BACKUP-DRILL.md) · [RUNBOOK.md](../RUNBOOK.md)

</details>
