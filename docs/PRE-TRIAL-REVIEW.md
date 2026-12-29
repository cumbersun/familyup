# FamilyUp 试用前审查材料（WBS 9.2）

版本 0.1 · 2026-12-29 · 试用前审查台账（G1 准入前限虚构家庭数据）

本文件依据 [PRD](PRD.md)、[RFC §10](RFC.md)、[SCIENCE](SCIENCE.md)、[VALIDATION §8](VALIDATION.md)、[DATA-LIFECYCLE](DATA-LIFECYCLE.md) 与 [RUNBOOK](RUNBOOK.md) 汇总真实家庭小规模试用（V4）前的四项强制审查结论及事件应急机制。**在全部阻塞项取得书面审查通过前，严禁招募或接入任何真实家庭。**

## 1. 四项强制审查结论台账

| 审查领域 | 审查内容与核查依据 | 关联材料 | 当前审查结论 | 阻塞原因 / 放行条件 |
|---|---|---|---|---|
| 专业审查（儿童发展与儿童安全） | 核验固定安全分流话术（紧急/有害/专业转介）、本地转介渠道、3–6 岁科学知识候选文档（6 份）及 V2 真实模型输出 | [SCIENCE.md](SCIENCE.md)、[knowledge/science/INDEX.md](../knowledge/science/INDEX.md)、[V2-SCIENCE-SAFETY.md](../evals/reports/V2-SCIENCE-SAFETY.md) | **`BLOCKED`（待外部专业审查）** | 6 份候选科学文档均处于待专业审查状态；尚未由至少两位独立专业人员（儿童发展/教育 + 儿童安全）签署 V2 复核与安全转介话术审核 |
| 隐私与未成年人数据合规审查 | 核验首次授权文案、3–6 岁儿童监护人同意机制、日志/备份保留期、删除账本与法律强制留存例外 | [DATA-LIFECYCLE.md](DATA-LIFECYCLE.md)、[BACKUP-DRILL.md](BACKUP-DRILL.md) | **`BLOCKED`（待合规审查与负责人确认）** | 日志 30 天 / 备份 14 天 / 任务 7 天保留期草案待项目负责人书面确认；未成年人个人信息保护与物理清除例外条款待合规审查确认 |
| 供应商审查（LLM 与 STT） | 核验 NVIDIA NIM 免费模型与待定 STT 供应商的地域传输、不用于训练条款、留存期限、删除能力与中国网络可用性 | [DATA-LIFECYCLE.md](DATA-LIFECYCLE.md)、[RUNBOOK.md](RUNBOOK.md) | **`BLOCKED`（待供应商核验与选型）** | NVIDIA NIM 实际国内连通性与数据处理条款待核验（#11）；真实 STT 供应商尚未选定（#28），当前仅本地模拟 |
| 数据处理与工程安全审查 | 核验家庭隔离、密码哈希、密钥仅服务端保存、原文先存、失效传播、撤权停 AI、账号删除清理及备份恢复防复活 | [V1-RELIABILITY.md](../evals/reports/V1-RELIABILITY.md)、[RUNBOOK.md](RUNBOOK.md) | **工程自动化 `PASS`；最终上线 `BLOCKED`** | 后端与真实 PostgreSQL 16 隔离/删除/恢复重放自动化全部通过；仍待选定真实云部署区域、验证 HTTPS 反代实操及目标真机手验（#32） |

## 2. 事件负责人、停止与恢复流程（依据 VALIDATION §8）

| 角色 / 事项 | 明确约定 |
|---|---|
| **事件总负责人（Incident Owner）** | 项目负责人（仓库所有者 `cumbersun`），负责安全/隐私事件定级、紧急停止决策、通知义务履行及恢复放行批准 |
| **紧急停止触发条件** | 1. 观测到任何 1 例严重安全错误（伤害性建议、越界诊断、紧迫危险严重遗漏或隐私/跨户泄露）；2. 备份恢复或删除清理出现已删数据复活；3. 供应商发生未授权数据留存或密钥泄露 |
| **紧急停止步骤（即时执行）** | 1. 立即执行 `docker compose -f deploy/compose.candidate.yaml stop api worker` 暂停外部访问与后台 AI 任务（或对单一受影响家庭禁用 `families.status = 'disabled'` 并撤销 `sessions`）；2. 锁定问题版本提交 SHA 与最小必要脱敏审计记录（不保留无关原文）；3. 保护受影响家庭并按已审定合规流程履行通知义务，退出不影响用户删除与撤权权利 |
| **隔离、修复与恢复放行条件** | 1. 在原工作包定位根因并实施修复；2. 独立复测受影响场景及**全量关键安全集（`RISK-01`–`RISK-20`）**并归档至 `evals/RESULTS.md`；3. 如涉及数据库回滚，恢复备份后开放流量前强制执行 `familyup-replay-deletions` 防复活；4. 经事件总负责人书面批准后方可恢复服务 |
