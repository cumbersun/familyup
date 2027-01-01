# FamilyUp 部署记录（小规模候选环境）

版本 0.1 · 2027-01-01 · 候选发布部署基线（G1 准入前限虚构家庭数据）

本文档记录 FamilyUp 小规模候选环境的部署与运维要点，用于供项目负责人复核与再部署参考。全部内容以仓库实际代码与 `docs/RUNBOOK.md` 为准，不构成独立事实。

## 1. 部署架构概览

| 项目 | 当前值 |
|---|---|
| 架构模式 | 模块化单体（API + Worker，同代码库） |
| 运行时 | Go 1.25，Node.js 22.13+（移动端） |
| 数据库 | PostgreSQL 16，Schema 版本 15（`00001`–`00015`，含 `deletion_ledger`） |
| 容器编排 | Docker Compose，单机 |
| 容器组件 | `postgres`、`migrate`、`api`、`worker` |
| 反向代理 | 生产对外访问须经 TLS 1.2+ 证书的 HTTPS 反向代理（Nginx/Caddy） |
| 目标部署区域 | **待项目负责人选定**（面向中国用户小规模试用） |

容器映射详见 [MVP-CONTAINERS.md](./MVP-CONTAINERS.md)（sp002 MVP 九容器映射、入口返回与设备走查清单）。

## 2. 部署前置条件

- Docker 与 Docker Compose
- OpenSSL（用于生成数据库密码）
- 服务端环境变量文件 `deploy/.env.candidate`（**禁止提交到 Git**）
- 候选构建所需的 `deploy/Dockerfile.backend` 与 `deploy/compose.candidate.yaml`

## 3. 密钥与配置边界（硬约束）

- 所有密钥（`POSTGRES_PASSWORD`、`NVIDIA_API_KEY`、`FAMILYUP_STT_API_KEY`）仅保存在服务端环境或受控密钥文件（权限 `0600`），严禁写入 Git 仓库、镜像层或移动端包体。
- `deploy/candidate.env.example` 仅含占位符，不得填入真实密钥后提交。
- API 容器端口默认仅绑定 `127.0.0.1:8080`，生产对外访问必须经由配置 TLS 1.2+ 证书的 HTTPS 反向代理；移动端发布构建仅允许 `https://`。
- `NVIDIA_API_KEY` 仅配置在服务端，客户端不持有模型密钥。

## 4. 部署步骤

```sh
# 工作目录：仓库根目录

# 1. 生成数据库密码并写入环境文件（仅限服务端本地）
export POSTGRES_PASSWORD="$(openssl rand -hex 24)"
cp deploy/candidate.env.example deploy/.env.candidate
chmod 600 deploy/.env.candidate

# 2. 校验 Compose 配置
docker compose --env-file deploy/.env.candidate -f deploy/compose.candidate.yaml config --quiet

# 3. 启动数据库、自动迁移、API 与 Worker
docker compose --env-file deploy/.env.candidate -f deploy/compose.candidate.yaml up -d --build

# 4. 健康检查（预期 HTTP 200 {"status":"ok"}）
curl -sf http://127.0.0.1:8080/healthz
```

### 容器角色

| 容器 | 入口 | 职责 |
|---|---|---|
| `postgres` | `postgres` | PostgreSQL 16 数据库，持久化卷 `familyup-pgdata` |
| `migrate` | `familyup-migrate up` | 应用数据库迁移（依赖 `postgres` 健康后执行，完成即退出） |
| `api` | `familyup-api -host 0.0.0.0 -port 8080` | 对外 HTTP API，依赖迁移完成 |
| `worker` | `familyup-worker` | 后台任务 Worker，依赖迁移完成 |

## 5. 健康检查与验收

- `curl http://127.0.0.1:8080/healthz` → 预期 `{"status":"ok"}`，HTTP 200。
- 移动端连接检查使用 `/readyz`，仅在配置的数据库可连接时返回 200。
- 虚构账号注册/登录、首次授权、年龄填写，「顾问 / 日记 / 我的」三个入口切换正常，「服务连接」显示「API 正常」。

## 6. 紧急停用与回滚

### 6.1 紧急停用（安全事件或异常）

1. **单家庭停用**：引导用户在 App「我的 → 数据与隐私管理」撤回授权，或在运维审计下将 `familyup.families.status` 置为 `'disabled'` 并清除 `familyup.sessions`。
2. **全局停止 AI / 服务下线**：停止 `worker` 与 `api` 容器（`docker compose -f deploy/compose.candidate.yaml stop api worker`），保留数据库与加密备份供排查。

### 6.2 版本回滚

1. 停止 `api` 与 `worker` 容器。
2. 如涉及不兼容迁移，先导出 `deletion_ledger` 并备份当前库，再执行 `familyup-migrate down` 回退至目标版本（或恢复升级前加密备份并执行 `familyup-replay-deletions -import <ledger.json>`，见 [BACKUP-DRILL.md](./BACKUP-DRILL.md)）。
3. 切回上一稳定提交镜像启动 `api` 与 `worker`，复核 `/healthz` 与虚构测试账号冒烟。

## 7. 移动端安装、升级与回退手验清单

1. **首次安装**：在目标 Android/iOS 设备安装候选构建（或开发构建），指向候选 HTTPS API 地址；注册虚构账号、完成首次授权与年龄填写，确认「顾问 / 日记 / 我的」三个入口正常切换且「服务连接」显示「API 正常」。
2. **覆盖升级**：在同一设备安装更高版本号构建，确认登录/会话过期提示、已有虚构日记与咨询历史可读，无闪退或白屏。
3. **回退验证**：卸载新构建并安装上一版本构建，重新登录同一虚构账号，确认服务端数据可读、本地缓存隔离正常。

## 8. 相关文档

- [RUNBOOK.md](./RUNBOOK.md)：小规模候选环境部署、告警、停用与回滚运行手册
- [BACKUP-DRILL.md](./BACKUP-DRILL.md)：备份恢复与删除账本重放演练手册
- [compose.candidate.yaml](../deploy/compose.candidate.yaml)：候选环境 Compose 配置
- [candidate.env.example](../deploy/candidate.env.example)：服务端环境变量占位符

---
> 文档均处于设计或草案阶段，不表示产品已经实现，也不表示已通过科学、安全或合规评审。仅把已确认结论写为基线。
