# FamilyUp 小规模候选环境与运行手册（WBS 9.1）

版本 0.1 · 2026-12-29 · 候选发布手册（G1 准入前限虚构家庭数据）

## 1. 候选版本记录

| 项目 | 当前候选值 | 说明 |
|---|---|---|
| 候选版本标识 | `sp001-rc1` | 小规模试用候选基线 |
| 数据库 Schema 版本 | `15` | `00001`–`00015`（含 `deletion_ledger`） |
| 科学知识运行时版本 | `0.0.0`（0 篇已发布） | 6 份候选文档待专业审查与许可核验（#25） |
| 部署架构 | 单机容器栈（API + Worker + PostgreSQL 16 + HTTPS 反代） | 见 `deploy/compose.candidate.yaml` |
| 目标部署区域 | **待项目负责人选定**（面向中国用户小规模试用） | 未选定真实云主机前仅验证本地容器配置与构建 |

## 2. 密钥与配置边界

- 所有密钥（`POSTGRES_PASSWORD`、`NVIDIA_API_KEY`、`FAMILYUP_STT_API_KEY`）仅保存在服务端环境或受控密钥文件（权限 `0600`），严禁写入 Git 仓库、镜像层或移动端包体。
- `deploy/candidate.env.example` 仅含占位符。
- API 容器端口默认仅绑定 `127.0.0.1:8080`，生产对外访问必须经由配置 TLS 1.2+ 证书的 HTTPS 反向代理（如 Nginx/Caddy），且移动端发布构建仅允许 `https://`。

## 3. 启动、迁移与验证流程

```sh
# 1. 复制并填写服务端环境变量（仅限服务端本地，勿提交）
cp deploy/candidate.env.example deploy/.env.candidate
chmod 600 deploy/.env.candidate

# 2. 校验 Compose 配置
docker compose --env-file deploy/.env.candidate -f deploy/compose.candidate.yaml config --quiet

# 3. 启动数据库、自动迁移、API 与 Worker
docker compose --env-file deploy/.env.candidate -f deploy/compose.candidate.yaml up -d --build

# 4. 健康检查（预期 HTTP 200 {"status":"ok"}）
curl -sf http://127.0.0.1:8080/healthz
```

## 4. 脱敏日志与监控告警基线

- **日志脱敏硬约束**：严禁输出用户原文、日记内容、语音音频、儿童敏感信息、会话令牌、密码或第三方 API 密钥。仅记录结构化脱敏字段（请求耗时、HTTP 状态码、脱敏错误码、任务类型、重试次数）。
- **最小告警指标（小规模试用阶段）**：
  1. `/healthz` 连续 3 次探测失败（服务不可用）。
  2. `familyup.jobs` 中 `status = 'pending'` 超过 5 分钟积压或 `status = 'failed'` 15 分钟内新增 >= 5 条。
  3. 模型/STT 失败率（5xx/超时/限流）显著升高或 `safety_unavailable` 触发。
  4. `deletion_ledger` 存在超过 1 小时未完成清理的 `status = 'pending'` 或 `'failed'` 记录。

## 5. 紧急停用与回滚流程

### 5.1 紧急停用（发生安全事件或异常时）
1. **单家庭停用**：引导用户在 App「我的 → 数据与隐私管理」撤回授权，或在运维审计下将目标 `familyup.families.status` 置为 `'disabled'` 并清除 `familyup.sessions`。
2. **全局停止 AI / 服务下线**：停止 `worker` 与 `api` 容器（`docker compose -f deploy/compose.candidate.yaml stop api worker`），保留数据库与加密备份供排查。

### 5.2 版本回滚
1. 停止 `api` 与 `worker` 容器。
2. 如涉及不兼容迁移，先导出 `deletion_ledger` 并备份当前库，再执行 `familyup-migrate down` 回退至目标版本（或恢复升级前加密备份并执行 `familyup-replay-deletions -import <ledger.json>`，见 [BACKUP-DRILL.md](BACKUP-DRILL.md)）。
3. 切回上一稳定提交镜像启动 `api` 与 `worker`，复核 `/healthz` 与虚构测试账号冒烟。

### 5.3 数据库迁移命令执行注意事项（PowerShell 环境变量绕过）

PowerShell 会把 `DATABASE_URL` 中的 `&` 当作命令分隔符，导致 `go run ./cmd/migrate up` 因 URL 被截断而报 `invalid DATABASE_URL`。

推荐两种绕过方式：

- **使用已编译的 goose 二进制**（推荐）：
  ```sh
  /tmp/familyup-migrate.exe up
  /tmp/familyup-migrate.exe down
  ```
  不经过 `go run`，避免 PowerShell 解析 URL 中的 `&`。

- **单条命令封装环境变量**：
  ```powershell
  $env:DATABASE_URL="postgres://..."; go run ./cmd/migrate up
  ```
  将环境变量赋值与命令放在同一行，避免跨行拆分导致 URL 被截断。

## 6. 移动端安装、升级与回退手验清单（待用户实机确认）

1. **首次安装**：在目标 Android/iOS 设备安装候选构建（或对应开发构建），指向候选 HTTPS API 地址；注册虚构账号、完成首次授权与年龄填写，确认「顾问 / 日记 / 我的」三个入口正常切换且「服务连接」显示「API 正常」。
2. **覆盖升级**：在同一设备安装更高版本号构建，确认登录/会话过期提示、已有虚构日记与咨询历史可读，无闪退或白屏。
3. **回退验证**：卸载新构建并安装上一版本构建，重新登录同一虚构账号，确认服务端数据可读、本地缓存隔离正常。
