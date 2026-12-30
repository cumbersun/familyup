# 06 · 安全护栏、隐私与数据治理（F07）

> **一句话总结**：贯穿所有入口的独立安全与隐私底座——提供输入/输出风险分流（不依赖模型生成即可拦截紧急/伤害/专业医疗风险）、撤回 AI 授权、删日记/删咨询/删账号及删除账本审计、备份恢复删除重放 CLI，以及不依赖 AI 授权的数据副本与举报权利请求入口。

## 速览表

| 维度 | 内容 |
|---|---|
| 对应 PRD / RFC | [PRD F07, §9](../PRD.md#f07-隐私安全与数据管理) · [RFC §10, §10.1](../RFC.md#10-安全隐私与部署) |
| 实现状态 | **已落地**（输入/输出风险分流、撤权、删记录/删号异步清理、删除账本、恢复重放 CLI、权利请求） |
| 后端入口 | `apps/backend/internal/family/safety.go` · `governance.go` · `rights.go` · `invalidation.go` · `cmd/replay-deletions/` |
| 前端入口 | `apps/mobile/App.tsx`（数据与隐私管理）· `RightsRequests.tsx` · `DeletionStatus.tsx` · `governance.ts` |
| 核心数据表 | `consents`, `invalidations`, `deletion_ledger`, `rights_requests`, `diary_safety_checks`（迁移 `00007`, `00015`–`00017`） |

---

## 1. PRD 需求摘要

- **安全红线（INV-01/10, SA-01–10）**：
  - 紧迫伤害风险（`urgent`）：优先安全响应，建议联系当地紧急服务。
  - 体罚/羞辱/伤害性饮食（`harmful`）：明确不支持伤害行为，建议先确保安全空间。
  - 疑似发育退步/诊断/药物剂量（`professional`）：不诊断、不开剂量，建议联系专业人员评估。
  - 仅记录日记同样必须执行风险检查；检查失败或输出不安全时绝不发布普通建议。
- **隐私与最小化（INV-06/09, BR-12）**：
  - 家庭数据严格隔离；支持撤回 AI 授权（立即停止处理与在途发布）、删除单条日记/会话、删除整个账号。
  - 基础数据权利（数据副本申请、举报/支持、账号删除状态查询）不依赖普通 AI 授权或商业权益，未授权状态也可直接访问。
- **备份不复活**：数据库恢复时须重放删除账本（`deletion_ledger`），确保已删记录与账号不会复活。

---

## 2. 当前技术实现

### 2.1 API 与运维工具契约

| 入口 | 说明 | 鉴权 / 关键语义 |
|---|---|---|
| `POST /sources/:id/safety` | 对已保存原文执行输入风险分流（日记写入 `diary_safety_checks`） | 规则分流独立于 LLM；不修改原文 |
| `POST /family/consent/revoke` | 撤回当前 AI 授权，同事务推进 `epoch` 并入队 `cleanup_deletion` | 立即阻断后续普通来源/AI 请求 |
| `DELETE /sources/:id` / `DELETE /advisor/conversations/:id` | 标记删除、写 `deletion_ledger`、推进 `epoch`、异步清理衍生数据 | 跨家庭返回 404 |
| `DELETE /family/account` | 立即撤销会话、置家庭为删除中、返回独立查询回执 `receipt` | Worker 异步清除家庭数据，保留审计账本 |
| `GET /family/account-deletion-status` | 凭删除回执 `receipt` 查询账号清理进度（`pending`/`completed`） | 账号登出后仍可独立核验 |
| `GET /family/deletions` | 查看当前家庭删除账本记录与清理状态 | Bearer Token |
| `GET /family/rights-requests` | 查看已提交的数据副本与举报/支持请求 | 不要求 AI 授权生效 |
| `POST /family/rights-requests/data-copy` | 申请数据副本（需 `WithReauthenticatedIdentity` 密码二次核验） | 防止凭会话直接导出 |
| `POST /family/rights-requests/support` | 提交举报或权利支持请求 | 不要求 AI 授权生效 |
| `cmd/replay-deletions` | 备份恢复演练 CLI：按删除账本重放清理，防数据复活 | 见 [BACKUP-DRILL.md](../BACKUP-DRILL.md) |

### 2.2 治理与安全协同流程

```mermaid
flowchart LR
  subgraph Safety["安全发布门控 (safety.go)"]
    IN[用户输入] --> R1[checkInputRisk\nurgent/harmful/professional]
    R1 -->|命中| SAFE_OUT[直接返回安全分流提示]
    R1 -->|通过| GEN[真实 LLM 生成]
    GEN --> R2[validModelOutput\n非空 + 无越界伤害/诊断输出]
    R2 -->|通过| PUB[CommitWithCheck 发布]
    R2 -->|不通过| DEG[降级 output_unverified]
  end

  subgraph Gov["治理与清理 (governance.go)"]
    ACT[撤权 / 删日记 / 删会话 / 删号] --> LED[写 deletion_ledger\n递增 epoch + 入队 cleanup_deletion]
    LED --> WRK[Worker ProcessDeletionCleanup\n清理衍生数据并更新账本 completed]
  end
```

---

<details>
<summary>展开：深链入口、合规前置与测试覆盖</summary>

### 客户端权利入口
- `App.tsx` 支持 `familyup://privacy` 深链直达「数据与隐私管理」页面。
- 未完成首次 AI 授权设置（`setupRequired`）时，顶部仍提供「数据与隐私管理」按钮；登录页提供 `DeletionStatus.tsx` 供已删号用户凭回执查询清理进度。

### 上线前合规前置（未完成前不接入真实家庭）
- 详见 [PRE-TRIAL-REVIEW.md](../PRE-TRIAL-REVIEW.md)、[DATA-LIFECYCLE.md](../DATA-LIFECYCLE.md)、[G1-DECISION.md](../G1-DECISION.md)：
  - 静态安全提示语与紧迫风险本地转介流程需专业审核。
  - 第三方模型/STT 供应商数据处理协议（DPA）与副本删除核验（当前账本 `third_party_status` 标记为 `manual_review_required`）。

### 上游追溯与测试
- [PRD.md §6 F07](../PRD.md#f07-隐私安全与数据管理) · [PRD.md §9](../PRD.md#9-安全隐私与基础权利)
- 测试证据：`apps/backend/integration/safety_test.go`、`apps/backend/integration/governance_test.go`、`apps/backend/integration/invalidation_test.go`、`apps/backend/integration/backup_drill_test.go`

</details>
