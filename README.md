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

访问 `http://127.0.0.1:8080/healthz`，预期 HTTP 200 和 `{"status":"ok"}`。Worker 显示 `Worker started`，按 Ctrl+C 后显示 `Worker stopped` 并退出。数据库配置和迁移见 [#2](https://github.com/cumbersun/familyup/issues/2)。

### App 手动验收

1. Android 模拟器使用 `http://10.0.2.2:8080`。同机 iOS 模拟器使用 `http://127.0.0.1:8080`。同一局域网真机使用开发机局域网 IP，并以 `go run ./cmd/api -host 0.0.0.0` 启动 API。设备需要能访问 Metro 和 API。
2. 在根目录运行以下命令，替换为对应地址。按 Expo CLI 提示打开模拟器，或用 Expo Go 扫描二维码。

   ```sh
   EXPO_PUBLIC_API_URL=http://10.0.2.2:8080 npm start --prefix apps/mobile
   ```
3. 打开 App 后应显示「API 正常」。停止 API，点击「重新检查」，应显示「API 不可用」。重启 API 后再次点击，应恢复「API 正常」。
4. 将设备、系统版本和上述实际结果反馈到 [#1](https://github.com/cumbersun/familyup/issues/1)。

## 当前状态

- 已确认技术基线：Go + React + TypeScript + PostgreSQL；模块化单体及同代码库 Worker。
- 待确认事项：登录方式、模型与语音供应商、部署地区、数据保留期限及成本目标。
- 实施前应先阅读 [`PRD.md`](docs/PRD.md)、[`RFC.md`](docs/RFC.md) 和 [`VALIDATION.md`](docs/VALIDATION.md)。
