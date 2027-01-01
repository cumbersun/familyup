# FamilyUp

面向 3–6 岁儿童家长的个性化 AI 儿童教育顾问，帮助家长理解儿童、改善养育行为，促进儿童、家长与家庭共同成长。

> 仓库包含 App、API 与 Worker 的开发骨架。

开发协作见 [AGENTS.md](AGENTS.md)。WBS 管理范围及依赖，GitHub Issue 管理执行进度。

## 文档

全部项目文档位于 [`docs/`](docs/README.md)：

- [`PRD.md`](docs/PRD.md)：产品范围、功能需求与验收基线
- [`RFC.md`](docs/RFC.md)：技术决策、数据模型、架构边界与实施顺序
- [`PRODUCT-DISCOVERY.md`](docs/PRODUCT-DISCOVERY.md)：原始需求、方案演进与产品决策
- [`SCIENCE.md`](docs/SCIENCE.md)：科学框架、认知模型与 AI 行为规范
- [`EVIDENCE.md`](docs/EVIDENCE.md)：研究证据、限制与产品追溯
- [`VALIDATION.md`](docs/VALIDATION.md)：分阶段验证、评测与上线门槛
- [WBS.md](docs/WBS.md)：实施顺序、工作包、依赖与验收追溯

## 启动开发骨架

需要 Node.js 22.13+、Go 1.25+，以及支持 SDK 56 的 Expo Go 或相应开发构建。

在仓库根目录安装并验证：

```sh
npm ci
npm ci --prefix apps/mobile
npm run verify
```

在两个终端分别启动 API 和 Worker：

```sh
cd apps/backend
go run ./cmd/api
```

```sh
cd apps/backend
go build -o /tmp/familyup-worker ./cmd/worker
/tmp/familyup-worker
```

访问 `http://127.0.0.1:8080/healthz`，预期 HTTP 200 和 `{"status":"ok"}`。App 的连接检查使用 `/readyz`，仅在配置的数据库可连接时返回 200。Worker 显示 `Worker started`，按 Ctrl+C 后显示 `Worker stopped` 并退出。数据库配置见[本地 PostgreSQL](#本地-postgresql)。

### App 手动验收

1. Android 模拟器使用 `http://10.0.2.2:8080`。同机 iOS 模拟器使用 `http://127.0.0.1:8080`。同一局域网真机使用开发机局域网 IP，并以 `go run ./cmd/api -host 0.0.0.0` 启动 API。设备需要能访问 Metro 和 API。
2. 在根目录运行以下命令，替换为对应地址。按 Expo CLI 提示打开模拟器，或用 Expo Go 扫描二维码。

   ```sh
   EXPO_PUBLIC_API_URL=http://10.0.2.2:8080 npm start --prefix apps/mobile
   ```
3. 先按本页「本地 PostgreSQL」启动并迁移测试库，再带上同一 `DATABASE_URL` 启动 API。打开 App，用虚构账号注册并登录（例如账号 `demo-parent`，密码至少 12 个字符）。首次登录时确认测试资料授权，填入虚构儿童年龄（例如 4 岁），可留空家庭背景。保存后默认进入「顾问」。切换到「我的」，在「服务连接」中应显示「API 正常」。停止 API，点击「重新检查」，应显示「API 不可用」。重启 API 后再次点击，应恢复「API 正常」。
4. 将设备、系统版本和上述实际结果反馈到 [#1](https://github.com/cumbersun/familyup/issues/1)。

## 本地全量检查

在仓库根目录安装两份 npm 依赖后，运行 `npm run check:local`。需要 Bash、Go 1.25+、Docker Compose 和 OpenSSL。命令先运行移动端类型检查和 Android/iOS 导出，再构建 Go 命令、初始化独立 PostgreSQL 测试库并运行 Go 测试。临时库使用本机动态端口，入口退出时清理。本地开发数据库可按下面的说明独立运行。

## 本地 PostgreSQL

在 `apps/backend` 中运行以下命令。需要 Docker Compose 和 OpenSSL。命令为本地开发生成密码，并启动仅绑定到本机的 PostgreSQL 16。

```sh
export POSTGRES_PASSWORD="$(openssl rand -hex 24)"
export FAMILYUP_DB_PORT=5432
export DATABASE_URL="postgres://familyup:${POSTGRES_PASSWORD}@127.0.0.1:${FAMILYUP_DB_PORT}/familyup?sslmode=disable"
docker compose up -d --wait
go run ./cmd/migrate up
go run ./cmd/migrate status
```

首次迁移应输出当前 `apps/backend/cmd/migrate/migrations/` 中的最新 schema 版本号（例如 `schema version: 21`）。队列表含家庭、类型、幂等键、JSON 元数据、尝试次数和租约字段。原文创建和版本编辑与队列入队处于同一个数据库事务，任务 payload 不含原文。Worker 使用短租约领取可运行任务，异常退出后租约过期可重领；处理失败按递增退避重试，达到最大次数后标记失败。来源编辑、撤回及资料更新会在同一事务内推进家庭 `invalidation_epoch` 并写入失效记录，提交前校验家庭状态、epoch、来源当前版本与租约令牌，读取自动过滤失效来源。仅在可丢弃的本地测试库中验证回退。

账号功能仅在 API 配置 `DATABASE_URL` 时开放。App 进程重启后需要重新登录。服务端会话 24 小时后到期，退出会立即撤销当前会话。局域网 HTTP 调试仅使用虚构账号，App 发布构建通过 HTTPS 访问认证接口。

`docker compose down` 停止服务并保留数据卷。复用同一数据卷时，需要沿用初始化时的密码。请通过本地环境保存配置。需要从空库重建时，可使用另一个 Compose 项目名和空闲端口。

### 模型适配与探测

后端模型适配器通过服务端环境变量 `FAMILYUP_LLM_PROVIDER` 配置真实供应商（例如 `nvidia`，NVIDIA NIM OpenAI 兼容接口）；未配置时相关 AI 功能在前端显示「即将开放」，不再提供模拟回复。`NVIDIA_API_KEY` 仅配置在服务端，客户端不持有模型密钥。可通过 `NVIDIA_MODEL`（默认候选 `meta/llama-3.3-70b-instruct`）与 `FAMILYUP_LLM_TIMEOUT`（默认 `30s`）调整参数，并在 `apps/backend` 中运行 `go run ./cmd/llmprobe` 输出脱敏探测结果。

## 当前状态

- 已确认技术基线：Go + React + TypeScript + PostgreSQL；模块化单体及同代码库 Worker。
- 待确认事项：登录方式、模型与语音供应商、部署地区、数据保留期限及成本目标。
- 实施前应先阅读 [`PRD.md`](docs/PRD.md)、[`RFC.md`](docs/RFC.md) 和 [`VALIDATION.md`](docs/VALIDATION.md)。

---

## 本机开发启动手册（手机验证）

### 前置条件

- Node.js 22.13+、Go 1.25+、Docker / Docker Compose
- 手机与本机处于同一 WiFi，已安装 Expo Go

### 1. 启动 PostgreSQL（不重建数据库）

工作目录：`apps/backend`

首次启动（仅执行一次，后续不再运行）：

```sh
docker run --name familyup-postgres \
  --env POSTGRES_DB=familyup \
  --env POSTGRES_USER=familyup \
  --env POSTGRES_PASSWORD=dev-local-pw \
  --publish 127.0.0.1:5432:5432 \
  --detach postgres:16-alpine
```

每次启动：

```sh
docker start familyup-postgres
```

> 禁忌：不要 `docker rm -v familyup-postgres`，不要重复运行 `docker run --name familyup-postgres`，避免数据库重建。新迁移增量执行 `go run ./cmd/migrate up`，具体版本号以 `apps/backend/cmd/migrate/migrations/` 为准。

### 2. 启动后端 API

工作目录：`apps/backend`

已在 `apps/backend/.env` 中预置配置，后端启动时会自动加载：
```
DATABASE_URL=postgres://familyup:dev-local-pw@127.0.0.1:5432/familyup?sslmode=disable
FAMILYUP_LLM_PROVIDER=nvidia
NVIDIA_API_KEY=<你的 NVIDIA NIM API Key>
NVIDIA_BASE_URL=https://integrate.api.nvidia.com/v1
NVIDIA_MODEL=meta/llama-3.3-70b-instruct
FAMILYUP_LLM_TIMEOUT=30s
FAMILYUP_STT_PROVIDER=mock
FAMILYUP_STT_API_KEY=
FAMILYUP_STT_BASE_URL=
FAMILYUP_STT_MODEL=whisper-1
FAMILYUP_STT_TIMEOUT=30s
```

**在启动前，请先编辑 `apps/backend/.env`，把 `NVIDIA_API_KEY=` 后面填上你的密钥。**

启动命令：

```sh
go run ./cmd/api -host 0.0.0.0 -port 8080
```

验证：

```sh
curl http://127.0.0.1:8080/healthz
# 期望输出：{"status":"ok"} HTTP 200
```

### 3. 启动 Expo Metro（供手机扫码）

工作目录：仓库根目录

前端已在 `apps/mobile/.env` 中配置：
```
EXPO_PUBLIC_API_URL=http://192.168.0.109:8080
```

启动命令：

```sh
npm start --prefix apps/mobile
```

Metro 会监听 `0.0.0.0:8081`，终端会输出二维码。

### 4. 手机验证

1. 手机打开 Expo Go，与本机同一 WiFi（本机局域网 IP：`192.168.0.109`）。
2. 扫码 Metro 终端中的二维码，或在 Expo Go 中输入 `192.168.0.109:8081` 连接。
3. App 会通过 `EXPO_PUBLIC_API_URL` 访问 `http://192.168.0.109:8080` 的后端 API。
4. 测试账号（已注册，登录验证通过）：
   - 账号：`miao`
   - 密码：`TempTestPass12345678`

### 5. 常见问题

| 现象 | 原因 | 处理 |
|------|------|------|
| 手机连不上 API | 8080 被其他容器（如 caddy）占用 | 停掉占用 8080 的容器，或将 API 改用其他端口并同步修改 `apps/mobile/.env` |
| 登录/注册报 503 | `EXPO_PUBLIC_API_URL` 未生效 | 确认 `apps/mobile/.env` 已写入，并重启 Metro |
| 咨询功能提示“暂时无法提供” | `nvidia` provider 的 `Simulated()` 为 `false`，代码中咨询回复仅在模拟模式下生成 | 切回 `FAMILYUP_LLM_PROVIDER=mock` 使用模拟回复，或等待 Issue #47 实现真实路径 |
| 数据库重建 | 误删容器卷或重复 `docker run --name` | 只用 `docker start familyup-postgres` 启动已有容器 |

### 6. 停止服务

- Metro：终端 `Ctrl+C`
- API：停止对应 `go run` 进程
- PostgreSQL：`docker stop familyup-postgres`（保留卷，下次 `docker start` 即可恢复数据）

