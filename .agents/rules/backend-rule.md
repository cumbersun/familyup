# Go 服务

go-zero API 与 Worker 共用业务规则和 PostgreSQL。服务端全面启用 `DisallowUnknownFields()`，跨端接口拆卡必须遵守 **Expand-Contract 向后兼容原则**（后端先增可选字段，破坏性变更走原子跨端 PR 或三步迁移），同步核对请求、响应、错误码和 `apps/mobile/*.ts` 校验器。服务端从认证身份解析家庭，读取、写入、缓存及任务均需限定家庭；密码只存安全哈希。

原文与任务入队同事务，模型调用在事务外。租约过期可恢复，幂等键防止重复结果；发布前通过 `CommitWithCheck` 校验来源版本与家庭 epoch。迁移验证干净空库全量 `up → down → up`、升级和恢复路径。涉及隔离或竞态时用两户及并发场景做数据库集成验证；Instabox 本地 Go 测试统一限核 `GOMAXPROCS=2 go test -p 1`。
