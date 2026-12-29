# G0 内部演示

从仓库根目录运行 `bash tooling/check-backend.sh --demo-g0`。需要 Go、Bash、Docker Compose、OpenSSL 和 Python 3。入口构建实际 API，迁移临时 PostgreSQL 16，在本地回环地址启动两个 API 实例，结束时清理临时资源。全程使用随机生成的虚构账号和固定虚构案例。

| 场景 | 预期证据 |
| --- | --- |
| G0-01 顾问 | 模拟供方不可用，发送原文仍能从会话读回。恢复后用同一消息重试，有模拟回复并且原文只有一条。 |
| G0-02 日记 | 仅记录先保存。虚构紧迫风险例进入模拟安全分流，普通回复字段为空。 |
| G0-03 家庭隔离 | 两户历史分别可读，跨户读取和请求回复返回 HTTP 404。 |

故障实例用 `FAMILYUP_LLM_PROVIDER=nvidia` 触发 G0 的禁用分支。演示涉及真实本地 API 和数据库，回复和风险判定为模拟，未向外部模型发送数据。脚本只输出场景结果。运行证据及 App 手验安排见 [Issue #15](https://github.com/cumbersun/familyup/issues/15)。
