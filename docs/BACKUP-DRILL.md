# FamilyUp 备份恢复与删除账本重放演练手册（WBS 7.3）

版本 0.1 · 2026-12-29 · 演练手册（限虚构测试数据）

本手册依据 [RFC §10](RFC.md) 与 [DATA-LIFECYCLE.md](DATA-LIFECYCLE.md) 编写，用于验证 PostgreSQL 恢复后重放 `deletion_ledger` 防止已删数据复活，并记录第三方副本清理及失败重试状态。

## 1. 备份与账本独立归档

1. 数据库定时执行加密逻辑备份（例如 `pg_dump --format=custom` 配合 KMS/AGE 加密），保留期遵循 `DATA-LIFECYCLE.md`（草案 14 天滚动过期，待负责人确认）。
2. 在独立于数据库备份周期的隔离位置，定时导出脱敏 `deletion_ledger`（仅含 UUID、目标类型、状态、重试次数与时间戳，不含原文/PII）：
   ```sh
   cd apps/backend
   go run ./cmd/replay-deletions -export /secure/archive/deletion-ledger.json
   ```

## 2. 恢复与防复活重放步骤（开放流量前必做）

1. 保持 API 与 Worker 处于停止或维护模式，禁止外部访问。
2. 从目标时间点备份恢复 PostgreSQL 数据库，并执行 `go run ./cmd/migrate up` 确保 schema 处于最新版本。
3. 导入隔离归档的 `deletion_ledger` 快照并重放全部删除约束：
   ```sh
   cd apps/backend
   go run ./cmd/replay-deletions -import /secure/archive/deletion-ledger.json
   ```
   预期输出 `replayed_entries=<N>`，所有已删除账号、会话、日记、咨询及撤权约束被幂等重新应用。
4. 核对已删账号在 `familyup.families` 中为 0 条，已删日记/咨询不可通过 API 访问，未删家庭数据完整可读后，再恢复 API 与 Worker 流量。

## 3. 第三方副本清理与失败重试跟踪

- `deletion_ledger.third_party_status` 记录第三方清理状态：`not_applicable`、`manual_review_required`、`cleaned`、`failed`。
- 发生供应商超时或限流时，调用 `RecordThirdPartyCleanupAttempt` 递增 `attempts` 并记录脱敏错误码（如 `vendor_timeout`），重试成功后更新为 `cleaned` 并清空 `last_error`。
- 自动化演练用例见 `apps/backend/integration/backup_drill_test.go`（`TestBackupRestoreReplayPreventsResurrectionAndTracksThirdPartyRetry`）。
