# 本机开发调试手册

记录 FamilyUp 本机开发环境启动与手机验证过程中遇到的常见问题、根因和修复方式，供后续开发参考。

## 1. 本机启动流程

### 1.1 启动 PostgreSQL（不重建数据库）

工作目录：`apps/backend`

首次启动（仅执行一次）：
```sh
docker run --name familyup-postgres \
  --env POSTGRES_DB=familyup \
  --env POSTGRES_USER=familyup \
  --env POSTGRES_PASSWORD=dev-local-pw \
  --publish 127.0.0.1:5432:5432 \
  --detach postgres:16-alpine
```

后续启动：
```sh
docker start familyup-postgres
```

> **禁忌**：不要 `docker rm -v familyup-postgres`，不要重复运行 `docker run --name familyup-postgres`，避免数据库重建。新迁移增量执行 `go run ./cmd/migrate up`，具体版本号以 `apps/backend/cmd/migrate/migrations/` 为准。

### 1.2 启动后端 API

工作目录：`apps/backend`

后端启动时会自动加载 `apps/backend/.env`（已通过 `godotenv.Load()`）。启动前请先编辑 `.env`，填入 `NVIDIA_API_KEY`。

```sh
go run ./cmd/api -host 0.0.0.0 -port 8080
```

验证：
```sh
curl http://127.0.0.1:8080/healthz
# 期望输出：{"status":"ok"} HTTP 200
```

### 1.3 启动 Expo Metro（供手机扫码）

工作目录：仓库根目录

```sh
npm start --prefix apps/mobile
```

Metro 监听 `0.0.0.0:8081`，终端输出二维码。

### 1.4 手机验证

1. 手机与本机同一 WiFi（本机局域网 IP：`192.168.0.109`）。
2. Expo Go 扫码 Metro 终端中的二维码，或输入 `192.168.0.109:8081` 连接。
3. 测试账号：`miao` / `TempTestPass12345678`（已注册，登录验证通过）。

## 2. 常见问题排查

### 2.1 8080 端口被占用

**现象**：API 无法绑定 8080，手机无法访问后端。  
**根因**：宿主上运行的 caddy 容器已映射 `0.0.0.0:8080`。  
**处理**：`docker stop static-server` 释放端口，或将 API 改用其他端口并同步修改 `apps/mobile/.env`。

### 2.2 App 登录/注册报 503

**现象**：手机端登录或注册返回 503。  
**根因**：`EXPO_PUBLIC_API_URL` 未写入 Metro 进程，`apps/mobile/auth.ts` 读取 `apiUrl` 为空。  
**处理**：创建 `apps/mobile/.env`，写入 `EXPO_PUBLIC_API_URL=http://192.168.0.109:8080`，重启 Metro。

### 2.3 账号不存在

**现象**：手机登录失败。  
**根因**：当前数据库中无此用户。  
**处理**：调用 `/auth/register` 接口注册（用户名已存在时返回 `account_exists` 且不插入数据，安全），随后 `/auth/login` 返回有效 token。

### 2.4 Docker Compose 在 PowerShell 下无法使用

**现象**：`docker compose` 被 `D:\bin\docker-wsl.ps1` 拦截，报参数错误。  
**根因**：PowerShell wrapper 对 `compose` 子命令解析有问题。  
**处理**：使用 `docker run --name familyup-postgres ...` 直接启 PostgreSQL，后续仅用 `docker start familyup-postgres`。

### 2.5 API 只有 /healthz，auth 路由返回 404

**现象**：`/healthz` 正常，但 `/auth/register`、`/auth/login` 返回 404。  
**根因**：`DATABASE_URL` 为空时，API 不注册 auth 路由，且环境变量未跨命令持久化。  
**处理**：在 `cmd/api/main.go` 加入 `godotenv.Load()`，并在 `apps/backend/.env` 中预置 `DATABASE_URL`。

### 2.6 NVIDIA API 返回 404

**现象**：NVIDIA LLM 调用返回 404 page not found。  
**根因**：`.env` 中 `NVIDIA_MODEL=nvidia/nvidia/nemotron-3.5-super-vl-120b-a12b`（前缀重复）。  
**处理**：改为 `nvidia/nemotron-3.5-super-vl-120b-a12b`。

### 2.7 推理模型内容为空（generation_unavailable）

**现象**：NVIDIA nemotron-3.5-super 是推理模型，返回内容在 `reasoning_content` 字段而非 `content`，Provider 只读 `content`，导致 `empty_completion`。  
**处理**：在 `apps/backend/internal/llm/nvidia.go` 的 `openAIChatResponse` 中增加 `ReasoningContent` 字段，`content` 为空时回退读取 `reasoning_content`。

### 2.8 推理模型超时

**现象**：推理模型响应约 110 秒，但 `FAMILYUP_LLM_TIMEOUT=30s` 导致超时。  
**处理**：`.env` 中改为 `FAMILYUP_LLM_TIMEOUT=180s`。

### 2.9 咨询回复始终 output_unverified

**现象**：LLM 返回完全正常的育儿建议，但被判为 `output_unverified`。  
**根因**：`apps/backend/internal/family/safety.go` 中 `outputUnsafePattern` 的正则字符串为乱码（mojibake），导致误匹配正常中文。  
**处理**：重写 `safety.go`，将 `inputRiskPatterns` 和 `outputUnsafePattern` 替换为清晰的中文关键词（自杀、自残、割腕、毒药、危险、暴力、虐待、色情、裸露、性器、强奸、抢劫、枪支、炸弹、制毒等）。

## 3. 排查建议

1. **优先使用临时 Go 客户端直接调用 API**：手机红屏只显示“暂时无法提供”，难以定位是网络、后端还是 LLM 问题。编写小型 Go 客户端直接调用 `/auth/login`、`/advisor/conversations`、`/advisor/messages/:id/reply`，逐层确认哪一层失败。
2. **注册接口可安全探查账号是否存在**：`/auth/register` 在用户名已存在时返回 `account_exists` 且不插入数据，可安全用来探查账号状态。
3. **环境变量优先写入 `.env`**：PowerShell 中 `$env:` 不跨命令持久化，多次重启 API 时容易遗漏 `DATABASE_URL`。
4. **正则表达式避免乱码字符**：代码审查时检查字符串字面量是否为可读中文。
5. **推理模型需更长超时**：nemotron-3.5-super 响应约 110 秒，30s 超时不足，已改为 180s。
6. **API 启动前确认端口未被占用**：执行 `netstat -ano | Select-String ':8080'` 检查。

## 4. 代码变更清单（本次会话）

| 文件 | 操作 | 作用 |
|------|------|------|
| `README.md` | 追加 | 追加本机开发启动手册（手机验证、常见问题、停止服务） |
| `docs/DEBUG-GUIDE.md` | 新建 | 本调试手册 |
| `apps/backend/.env` | 新建 | 预置 `DATABASE_URL`、`FAMILYUP_LLM_PROVIDER=nvidia`、`NVIDIA_*`、`FAMILYUP_STT_*` 等（已在 `.gitignore` 中，不提交） |
| `apps/backend/cmd/api/main.go` | 修改 | 加入 `godotenv.Load()`，启动时自动加载 `.env` |
| `apps/backend/go.mod` / `go.sum` | 修改 | 添加 `github.com/joho/godotenv v1.5.1` 依赖 |
| `apps/backend/internal/llm/nvidia.go` | 修改 | `openAIChatResponse` 增加 `ReasoningContent` 字段；`content` 为空时回退读取 `reasoning_content` |
| `apps/backend/internal/family/safety.go` | 重写 | 修复 `inputRiskPatterns` 和 `outputUnsafePattern` 为有效的中文正则；移除调试日志 |
| `apps/mobile/.env` | 新建 | `EXPO_PUBLIC_API_URL=http://192.168.0.109:8080` |

> 注：`apps/backend/.env` 包含 `NVIDIA_API_KEY` 等敏感信息，已在 `.gitignore` 中，不提交到 Git。

## 5. 相关 Issue

| Issue | 标题 | 链接 |
|-------|------|------|
| #47 | sp002 所有功能应真实可用，移除模拟实现，不支持的显示即将开放 | https://github.com/cumbersun/familyup/issues/47 |
