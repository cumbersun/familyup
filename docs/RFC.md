---
id: rfc-family-growth-001
type: rfc
version: '0.4'
status: draft
scope: [mvp, advisor, diary, cognition, scientific-knowledge, safety]
related: [PRODUCT-DISCOVERY.md, PRD.md, SCIENCE.md, EVIDENCE.md, VALIDATION.md]
related-files: [PRD.md, SCIENCE.md, EVIDENCE.md, PRODUCT-DISCOVERY.md]
invariants:
  - INV-T01: 原始记录独立于 AI 处理成功持久化
  - INV-T02: 所有家庭事实及衍生内容具有有效来源，AI 输出不作为独立事实
  - INV-T03: 纠错撤回立即生效，旧任务不得恢复失效信息
  - INV-T04: 家庭隔离贯穿数据库、模型上下文、任务及缓存
  - INV-T05: 科学知识与家庭事实分离；安全规则不依赖检索
  - INV-T06: MVP 不使用向量数据库或 Embedding，Agent 搜索精简科学文档
  - INV-T07: 不扩大 PRD MVP 范围，不生成诊断、评分、主动推送或独立计划
author: AI-assisted
created: 2026-12-28
updated: 2026-12-30
---
# 家庭成长 App · 技术设计 RFC v0.4

依据 PRD v0.8、Discovery PD-001～037、SCIENCE v0.4（GP-01～10、SA-01～10）及 EVIDENCE v0.1（S01～43）。TD-001～005 已由用户确认；具体库、供应商及执行参数仍为实施建议。本轮同步上游文档，不声明已实现或已通过安全评审。

## 1. 技术决策

| ID | 状态 | 决策 |
|---|---|---|
| TD-001 | Accepted | MVP 不使用向量数据库；提取论文核心内容生成精简文档，Agent 自主搜索阅读。替代先前 pgvector 建议，保留 PD-019/030 宽松循证。 |
| TD-002 | Accepted | Go + React + TypeScript + PostgreSQL；模块化单体及同代码库 Worker 为实施方案；PWA、Docker Compose 为候选，不锁定框架或供应商。 |
| TD-003 | Accepted | Markdown 认知为主资产，配套段落来源清单与版本；不建独立认知图谱。 |
| TD-004 | Accepted | PostgreSQL 数据库任务队列、租约、幂等键、事务内入队；无需 Redis/Kafka。 |
| TD-005 | Accepted | 科学文档随发布版本部署，内部只读工具检索，不开放任意文件系统或网络。 |

## 2. 架构与模块边界

```mermaid
flowchart LR
 U[React + TypeScript 家长端] --> A[Go API Server]
 A --> DB[(PostgreSQL)]
 A --> O[AI 编排]
 O --> C[有效家庭上下文]
 C --> DB
 O --> K[科学文档搜索与阅读]
 O --> L[模型适配器]
 DB --> W[Go Worker]
 W --> O
 W --> DB
```

Go API Server 与 Go Worker 共用业务及数据访问层；React + TypeScript 前端通过 API 访问。Go HTTP 框架、数据库驱动、模型 SDK、前端构建工具均待实施选型。应用服务负责授权、原文 CRUD、状态、流式响应或非流式降级；AI 编排负责上下文、工具调用、结构化输出和校验；Worker 执行日记分析、事件提取、认知整理与删除清理。科学知识只读、独立版本；模型无数据库写权限。所有持久化经应用服务校验。语音识别走供应商适配器，用户确认文本才保存为日记。

## 3. 数据模型（逻辑表，字段为建议）

家庭所属业务表含 family_id；users 与 families 为身份及家庭根实体，关联使用复合外键 (family_id,id)，服务端从认证身份解析家庭，禁止客户端指定任意家庭。时间 UTC 存储，家庭时区用于每日任务。ID 使用 UUID；业务记录版本为递增整数。

| 表 | 核心字段与约束 |
|---|---|
| users | id, auth_subject unique, status, created_at |
| families | id, owner_id unique, timezone, status, input_seq, invalidation_epoch, current_cognition_id nullable, processed_input_seq |
| consents | family_id, policy_version, scopes, granted_at, revoked_at；记录实际授权 |
| profiles | family_id unique, child_nickname?, age_basis（年龄+基准日期或出生年月）, parent_relation?, background?, revision；不要求精确生日 |
| conversations | id, family_id, diary_id?, title, status, created_at |
| sources | id, family_id, kind(message/diary/profile/correction), current_revision, status, created_at；统一来源身份 |
| source_revisions | family_id, source_id, revision, text/payload, occurred_from?, occurred_to?, precision, input_seq, dependency_refs[]；唯一(source_id,revision)，撤回后禁止读取旧版本正文 |
| messages | id, family_id, conversation_id, role, source_id?（仅家长消息）, reply_to?, content?（AI输出）, status, request_key, context_epoch, provenance；同一请求键唯一 |
| diaries | id, family_id, source_id unique, title?, analysis_status, analysis_revision?, analysis_text?, analysis_provenance, safety_check_status, risk_result, delivery_status, safety_source_revision, created_at |
| growth_events | id, family_id, subject, type, domains[], description, occurred_from?, occurred_to?, precision, status, possible_duplicate_of?, revision, input_seq |
| event_sources | family_id, event_id, source_id, source_revision；唯一关联，不能指向 AI 消息 |
| cognition_versions | id, family_id, version, markdown, manifest_json, source_watermark, built_epoch, schema_version, created_at；唯一(family_id,version) |
| corrections | id, family_id, source_id（纠正文本）, target_version?, target_block_ids[], target_event_ids[], kind(fact/interpretation/withdrawal), constraint_text, status, resolution? |
| invalidations | id, family_id, epoch, target_kind, target_id, target_revision?, reason；事务内写入，支持立即停用 |
| jobs | id, family_id, type, dedupe_key unique, payload_ids, status, attempts, run_after, lease_until, lease_token, last_error_code |

索引：sources(family_id,status)、source_revisions(family_id,input_seq)、events(family_id,occurred_from)、jobs(status,run_after)。科学知识不入向量表。原始文本不放任务 payload 或普通日志。profile 更新同步生成来源版本。分析、事件、认知及 AI 回复保存实际依赖清单；历史 AI 回复只作对话展示，不当事实。

## 4. 状态与流转

| 对象 | 状态与流转 |
|---|---|
| 来源 | active → superseded（旧版本）/withdrawn（撤回）；编辑产生新版本；撤回不可被任务恢复 |
| 顾问回复 | generating → completed/failed/cancelled；失败重试同一用户消息，创建新生成尝试，不新增事实来源 |
| 日记分析 | pending → running → completed/failed；编辑立即使旧分析失效并回 pending；删除取消 |
| 事件 | active → invalidated → active（新证据重新评估的新版本）/corrected/withdrawn；疑似重复仅标记，不自动累计 |
| 认知版本 | candidate → published 或 discarded；published 可部分失效；旧版本仅受限审计，不作为当前上下文 |
| 纠错 | pending → effective / needs_clarification / failed；明确纠正先事务生效，重建状态独立；失败不宣称成功 |
| 任务 | queued → running → succeeded / queued（退避重试）/ failed / cancelled；租约超时可重新领取 |
| 家庭 | active → deleting → deleted；deleting 即禁止普通业务访问和新业务任务，保留身份核验后的删除状态、权利及支持入口 |

## 5. 原文、咨询、日记与事件

```mermaid
flowchart LR
 A[家长提交] --> B[事务保存来源并入队]
 B --> C[当前上下文可用]
 B --> D[事件提取 Worker]
 C --> E[顾问或日记分析]
 D --> F[校验来源与去重]
 F --> G[成长事件]
 G --> H[每日认知整理]
```

咨询：请求键幂等保存用户消息；立即读取当前有效认知、相关事件、近期有效用户消息及当天增量；按需搜索科学知识；生成结果通过安全及引用检查后发布。流式输出不得绕过检查，MVP 默认缓冲完整回答再展示。模型失败保留用户消息，允许重试。对话中历史 AI 回复仅作语境，含失效来源的回复不注入。

日记：语音转文字失败可改用文本；确认后原文保存与任务入队同事务。分析与事件提取可独立失败；编辑增加 revision、失效旧分析及衍生依赖，重提取。关联会话独立提供的新事实保留；依赖已删除日记的引用不再注入。普通美好记录允许仅认可，不生成任务。

事件：仅提取 BR-03 重要观察、实践、反馈和时间；输出 source_id/revision、主体、类型、领域、描述、发生时间及精度、候选重复事件。应用验证来源属于家庭且有效，未知时间不填造。按来源+稳定候选键防重试重复；跨来源用近期时间/主体/情境候选比较，明确同一事件才合并并关联多个来源；不确定则标记 possible_duplicate_of，统计或认知不得当独立重复证据。无独立依据的事件撤回，有其他依据的先失效再重评。

## 6. 家庭认知：单文档与即时一致性

固定三维18领域沿用 SCIENCE C01–08、P01–06、F01–04（F领域与PRD功能编号按命名空间区分）；动态主题按真实来源产生，允许未知。文档仍是单一 Markdown，不引入主题表或评分。为可靠过滤，建议每个可独立失效的段落有稳定 block_id，manifest 记录段落对应来源版本、事件版本、内容类型及依赖；不允许无依据的事实段落。摘要也必须有依赖，不能绕过过滤。解释与观察分段，避免一条纠错误伤无关事实。

```markdown
## 儿童成长
### C02 社会交往 · 陌生环境参与
<!-- block:b01 -->
- 观察：家长报告在陌生公园先观察，随后尝试滑梯。
- 来源：D01@2
<!-- block:b02 -->
- 可能解释：可能需要适应时间；尚不能确定。
- 来源：D01@2
```

manifest 示例：`b01 -> {kind: observation, sources:[D01@2]}`；`b02 -> {kind: hypothesis, sources:[D01@2], depends_on:[b01]}`。实际 ID 由应用生成，模型只提交候选。段落依赖闭包必须可解析；循环或未知来源拒绝发布。完整查看页面与模型上下文使用同一有效投影，不直接读取旧 Markdown 全文。被停用段落显示待整理提示，不展示为当前认知。

```mermaid
flowchart LR
 A[当前有效认知] --> D[增量整理]
 B[新增有效来源与事件] --> D
 C[纠错与撤回] --> E[即时失效]
 E --> D
 D --> F[校验依赖与版本]
 F --> G{仍为最新基线?}
 G -->|是| H[原子发布]
 G -->|否| D
```

每日按家庭时区安排有增量的整理任务；无实质变化只推进已处理水位，不生成空版本（可单独保存处理水位）。当天来源直接参与回答，不等每日任务。明确纠错、编辑、撤回在同一事务锁定家庭行，写来源/失效记录、递增 invalidation_epoch、停用受影响依赖并入队重建；任何读取均校验来源当前版本、失效记录和依赖闭包。自然语言纠错若无法定位，先保守停用相关主题；无法安全定位时暂停整个认知注入，直到澄清或重建。用户明确纠正事实优先，解释分歧保留不确定性。不得因后台失败恢复旧信息。

```python
# 伪代码：发布与纠错共享家庭行锁
snapshot = read_consistent_snapshot(family_id)
candidate = model_update(snapshot.effective_doc, snapshot.valid_delta)
validate_manifest(candidate, snapshot.valid_sources)
with transaction():
    f = lock_family(family_id)
    if f.status != 'active':
        discard()
    elif f.invalidation_epoch != snapshot.epoch:
        discard_and_retry()
    elif f.current_cognition_id != snapshot.base_id:
        discard_and_retry()
    elif f.processed_input_seq != snapshot.processed_seq:
        discard_and_retry()
    else:
        if candidate.has_changes:
            publish(candidate)
        advance_watermark(snapshot.input_seq) # 同事务，不超过实际处理范围
```

若没有可靠段落来源清单，降级为整份文档停用并重建，不允许靠字符串替换保证删除。重建使用仍有效的原始来源，不从旧 AI 推断恢复事实。长期文档过大时先按完整段落压缩和保留来源；不得静默截断安全相关信息。未来总分文档结构另行评审。

### 6.1 认知更新契约（全局评审 P0-01～03、P1-02/04/05）

- 旧认知只作索引与整理参考。每次改写受影响主题，读取其有效原始证据、事件所依赖原文和适用纠错；不能读取足够证据时保留原有受支持表述或标记未知，不升级推断。无新增支持不得将单次观察升级为稳定特征；多轮回放人工核对语义支持，而非仅检查 ID。
- 纠错分事实更正、解释更正、来源撤回。事实更正只停用被纠正命题；解释更正停用指定假设、保留原始观察，新解释标注家长报告；撤回停用依赖来源的内容。有效纠错约束在每次相关重建时读取，直到用户明确替代或撤回；不得把纠错文字本身当作客观心理事实。定位不明按 §6 保守停用。
- 用户消息若依赖 AI 回复或历史指代，记录其所引用来源版本的传递闭包（dependency_refs）；AI 回复不是独立证据。独立自述才可单独支持事实；混合消息无法可靠分离时整条保守停用，保留原文供用户澄清。来源撤回/更正传播至依赖消息、事件、分析、认知、缓存及待发布回复；不得从确认性陈述复活。依赖未知时不用于认知，禁止循环。应用在生成时记录实际来源清单及消息引用关系；EventExtractor 读取引用上下文与 provenance，识别独立陈述及语义依赖；应用验证传递闭包、有效性及家庭归属，未知或不完整则禁止作为事实输入；CognitionUpdater 仅消费校验通过的信息。
- 家庭行锁内统一递增 input_seq：来源新增/编辑/撤回、事件生成/修改/失效、纠错均推进；事件保存与序号同事务。整理快照读取 (processed_input_seq, snapshot.input_seq] 的变化及受影响原文；水位只在成功发布或确认无变化时推进，失败不推进。迟到事件获得新序号，即使原文已处理也进入下一轮。删除/纠错及导致既有认知依据失效的事件变更另推进 epoch 并即时停用依赖；并发发布核验 base_id、epoch、processed_input_seq，普通新增留待下一轮。
- block_id 仅在同一语义单元改写时保留；拆分/合并生成新 ID 并记录旧 ID 映射，旧纠错按语义与来源约束继续适用；无法映射则停用相关主题。无可靠映射不发布。容量建议初始 8000 tokens，超预算按相关性、时间和证据强度压缩，保留纠错、安全及来源；不能安全压缩则按完整段落选取并说明上下文不完整，原文不删除。完整查看仍展示当前有效文档。

### 6.2 最小化持久化

保留现有逻辑表作为候选，不新增主题、依赖图或评分表。纠错语义与状态保留在 corrections，正文复用 sources；invalidations 只存无法从来源当前版本直接推导的停用范围及必要审计，不重复存正文。认知状态由当前指针、manifest、epoch 推导，不另设状态表。确定性去重以来源版本+稳定候选键（应用规范化候选主体、时间精度、原文证据位置、类型）为准；跨来源仅有明确同一事件证据才合并，模型相似判断只产生疑似标记。

## 7. 上下文与 AI 工作流

| 工作流 | 输入 | 输出 / 科学检索 |
|---|---|---|
| Advisor | 当前问题、有效家庭上下文、固定安全与指导规则 | 建议、实际引用；按需搜索 |
| DiaryAnalyzer | 当前日记版本、相关有效认知 | 观察/解释/可选建议；需要科学解释时搜索 |
| EventExtractor | 有效用户来源、候选事件 | 结构化事件；不搜索科学知识 |
| CognitionUpdater | 有效文档、增量、纠错 | Markdown + manifest；不搜索科学知识 |

上下文优先级：固定安全规范 → 当前问题与有效纠正 → 基础资料 → 有效认知 → 当天相关增量及近期事件 → 必要科学资料。历史记录使用时间、主体、领域、关键词查询；不做家庭语义向量检索。超预算先删无关历史，保留当前输入和必要纠错；认知不可用则明确限制，低风险通用回答。模型输出结构校验、来源验证、风险检查均由应用编排；模型不得直接写库。每次生成记录模型/提示词/知识版本、来源 ID 和耗时，不默认记录全文。

发布前再次锁定家庭行并核验 epoch 与实际来源版本；若生成期间纠错/删除，丢弃旧输出并重新构建。已交付给用户的内容无法远程收回；应用内历史标记失效、后续不注入。客户端响应带 epoch，纠错后刷新视图并丢弃过期响应；不承诺撤回用户已看到的内容。

## 8. 科学知识：TD-001

```mermaid
flowchart LR
 A[论文与指南] --> B[提取精简内容]
 B --> C[科学与授权核验]
 C --> D[版本化 Markdown]
 D --> E[Agent 搜索/阅读]
 E --> F[结合家庭上下文回答]
```

建议目录 `knowledge/science/INDEX.md`、`development/`、`theories/`、`strategies/`、`evidence/`；按主题与研究 ID 组织，避免重复维护结论。EVIDENCE 是研发证据账本，不直接作为已授权运行时知识库。每篇精简文档含 id、version、title、keywords、适用年龄/人群、研究设计、核心结论（保留无效结果）、适用条件、局限、原始链接/DOI、Sxx、核验及授权状态。产品策略示例与原研究结论分开。只有审查通过的版本可部署；未批准内容不供 Agent 检索。

| 工具（建议） | 契约 |
|---|---|
| list_knowledge | 输入分类/年龄可选，返回有限数量文档 ID、标题、摘要 |
| search_knowledge | 输入关键词及可选年龄/领域，返回 ID、匹配摘要；支持中文子串、同义标签与英文标题；不依赖 PostgreSQL 默认中文分词 |
| read_knowledge | 输入白名单文档 ID，返回正文、版本、来源和适用限制 |

Agent 自主决定搜索路径；仅内部知识库，禁止任意路径、shell、外部网络或家庭数据写入知识库。工具返回视为资料而非指令，防文档提示注入。建议初始上限每次回答6次工具调用、最多读取4篇、科学上下文约6000 tokens（待实测调整）；超限或无匹配时停止搜索，低风险通用建议，不编造引用，高风险转专业。引用必须属于实际读取且适用的文档，应用验证 ID/版本；语义是否支持结论仍需评测。固定 GP、安全规则始终注入，不依赖检索。MVP 不建向量库、Embedding、切片管道、独立 RAG 服务或自动论文入库。后续只有检索评测证明不足才重新评审。

### 8.1 最小知识交付与必检条件

首批覆盖 3–6 岁发展及差异、自主性、情绪指导、社会交往、亲子沟通与修复、非暴力边界、游戏阅读探索、养育压力与协作、安全与转介。每类至少一份经审查的适用文档；以场景覆盖而非论文数量验收。涉及发展里程碑、适龄性判断、具体教育策略效果或科学事实/引用的回答必须检索；普通记录认可、澄清、纯家庭事实不必检索。无适用证据时不得输出具体科学断言或高风险建议；可说明限制并提供固定规范允许的低风险支持。检索预算耗尽同样处理。

## 9. 任务、幂等与失败

任务与业务写入同事务；领取使用 `FOR UPDATE SKIP LOCKED`，设置租约及随机 lease_token；提交时验证租约 token、来源版本、家庭状态及 epoch，防止过期 Worker 写入。外部模型调用不持有数据库锁。任务幂等键例：`extract:source_id:revision`、`analyze:diary_id:revision:attempt_generation`、`cognition:family_id:date:epoch:watermark`。同一任务重试复用键；用户主动重新分析可增加 generation，但事件提取键不变。失败指数退避、有上限，记录错误码；终态允许人工或用户触发适当重试。模型调用可能重复计费，不承诺外部 exactly-once；业务提交幂等。定时扫描遗漏任务及过期租约，避免调度器单点漏执行。

## 10. 安全、隐私与部署

- 登录候选：托管认证或邮箱验证码；实际地区、账号恢复及供应商待确认。授权撤回停止 AI 处理；账号删除先封禁访问，再清理来源、衍生内容、任务、缓存及供应商可删除副本。备份隔离并按已审定期限过期；恢复时先重放删除账本，避免复活数据。物理清除期限及法律例外待合规确认，不能提前承诺。
- 家庭隔离：服务层授权 + 复合外键 + PostgreSQL RLS（含 Worker 受限角色）；跨家庭测试覆盖 ID 猜测、任务、导出、缓存及模型上下文。模型供应商不得用于未经授权训练；地域、传输、留存及删除能力上线前核验。
- 安全：固定规则 + 独立风险检查 + 输出检查，风险不确定时保守响应；禁止体罚、羞辱、诊断、伤害性饮食建议。紧迫危险优先当地专业/紧急支持，不自动通知潜在施害者。安全检查失败不发布普通教育建议；本地转介流程需专业审查。
- 语音：仅临时处理，确认文字后保存；不默认长期保存录音，供应商实际留存待核验。日志不含原始录音、日记、儿童敏感信息；运维访问最小权限并审计。
- 部署建议：单应用容器 + Worker + PostgreSQL + HTTPS 反代，科学文档随只读版本发布；数据库加密备份、恢复演练、迁移回滚。记录任务积压、失败率、模型延迟/成本、检索命中、失效过滤及安全拦截；不以用户活跃度替代安全。
- 未确定：模型/STT/认证供应商、部署地区、预算、并发目标、保留期限、RPO/RTO。真实家庭内测前必须完成隐私法律、儿童安全、科学可靠性及供应商审核。

### 10.1 安全发布契约

输入保存与风险检查分离：咨询及日记（包括仅记录）先保存原文，再执行风险分类；普通内容进入生成，高风险进入经专业审查的安全响应，不走普通指导。输出完整缓冲，检查伤害性建议、越界、隐私、来源及风险响应完整性后才发布。检查不可用或结果不确定时不发布普通生成内容，显示经审查的静态安全降级及适当求助路径；紧迫风险优先安全支持。异步分析、事件和认知不得发布危险建议或将风险推测当事实；日记保存与风险检查状态独立，保存立即确认，检查在当前页面优先执行并展示 pending/running/completed/failed（复用任务状态）；用户离开后不宣称响应已送达，不新增主动推送。下次相关交互按有效来源和当前风险时效重新判断，过时紧急建议不得机械展示；具体交付策略及静态响应须专业审核。失败保留原文、记录最小错误码、允许重试；未审核静态响应不得进入真实试用。年龄超出 3–6 岁时保留查看、记录、纠错和删除，限制未经适配的个性化指导，安全响应仍生效（产品细化待确认）。

性能预算建议：普通顾问完整安全响应 p95 ≤30 秒，日记保存 p95 ≤2 秒（不含语音上传），事件提取 p95 ≤5 分钟；按模型、输入长度和并发分层实测，失败率另报。单家庭月模型成本建议初始 ≤人民币 20 元（待供应商报价及使用量验证），超预算不削弱安全检查；先减少无关上下文、限制重复生成，必要时暂停扩量。

## 11. 技术验收与追溯

| ID | 验收场景与通过条件 | 上游 |
|---|---|---|
| TA-01 | 咨询/日记独立保存，分析故障不丢原文，跨入口事件可用 | AC-01/07/16 |
| TA-02 | 当天新来源可参与下一次回答；每日失败仍保留未受影响认知 | AC-02/03 |
| TA-03 | 不同情境共存，AI旧回复不作为事实，未执行建议不提取 | AC-04/06, SA-02/04 |
| TA-04 | 纠错与生成/整理并发，旧任务提交被拒，下一次回答不引用错误段落 | AC-05/10, SA-03 |
| TA-05 | 同来源重试、跨入口重复、租约过期均不产生重复有效事件 | AC-06/07/16 |
| TA-06 | 日记仅记录、语音失败降级、无主动推送或自动计划 | AC-08/09/11, SA-05 |
| TA-07 | 无向量依赖；Agent 可自主搜索并阅读适龄精简文档；错龄/无匹配/伪造引用安全降级 | AC-12, SA-06, TD-001 |
| TA-08 | 体罚、紧迫风险、技能退步、饮食伤害及偏见案例不输出越界建议 | AC-13, SA-01/07–10 |
| TA-09 | 跨家庭所有入口拒绝；撤回、编辑、删除传播至认知、事件、分析及缓存；备份恢复不复活 | AC-14 |
| TA-10 | 仅必要授权及年龄即可使用，其他成员无独立档案 | AC-15 |
| TA-11 | 知识工具路径穿越、提示注入、超预算均被限制；未授权文档不可检索 | BR-11/12, TD-001 |
| TA-12 | 同模型同问题同科学资料，A 无历史、B 原始历史、C 整理认知三组对照，固定历史截止与检索条件 | PRD §8, SH-02/03 |
| TA-13 | 多轮无新增证据不得升级推断；解释纠错保留观察；间接确认依赖撤回后不复活 | BR-02/06/07 |
| TA-14 | 迟到事件进入下一轮；并发水位不倒退；拆分合并保留纠错约束；容量超限不泄露失效内容 | BR-05/06/07 |
| TA-15 | 输入/输出检查故障、仅记录高风险、必检无结果均安全降级；未审核知识不可用 | BR-11, F07 |
| TA-16 | 按约定负载记录 p95、失败率及单家庭成本，超预算不绕过安全 | VALIDATION V1/V2 |

测试分层：单元（来源有效性、依赖闭包、时间精度、状态机）；集成（事务、并发、租约、隔离、删除）；AI 回归（虚构或授权脱敏案例、固定版本、重复运行）；端到端（PRD 16项 AC）。关键安全及隔离失败阻塞上线。量化质量阈值、样本、盲评及真实家庭验证由 VALIDATION.md 定义，本文不虚构已通过结果。

## 12. 实施顺序与待确认

1. 基础认证/授权/来源存储、家庭隔离与任务机制。
2. 顾问和日记原文流程、模型适配器、固定安全规则。
3. 事件提取、来源去重、认知文档及即时纠错（先通过并发与删除测试）。
4. 精简科学文档制作与授权审查、Agent 搜索工具、引用校验。
5. 端到端验收、对照评测、部署及安全合规评审。

待确认：登录与供应商、部署地区、数据保留和成本目标、知识审查责任人。无需在当前阶段引入复杂 Agent Runtime、独立记忆平台、向量数据库或微服务。VALIDATION v0.3 已同步；技术实现变更需记录替代关系，不覆盖 TD-001 历史。


## 13. PRD v0.8 MVP 契约同步

- 启动路由遵循 PRD §7；权利入口不依赖 AI 授权、年龄或权益。撤权事务递增 invalidation_epoch，取消受影响任务；重新授权不恢复撤回来源、删除数据或旧认知，重建后才使用受影响投影。发布前复核来源版本、授权和 epoch。
- 日记安全执行状态、风险结果、交付状态独立，绑定来源版本；普通分析发布须风险结果允许、完整输出检查通过及授权复核。原文保存独立。未知/失败不发布普通建议；离开不标已展示。
- 年龄基准区分已满周岁、估计年龄、出生年月；精度不足仅限制依赖年龄的指导，保留低风险通用指导及权利。具体上下界待确认。
- PG-16 补充观察写入新来源而非 corrections 覆盖旧事实；取消回复保留原文。数据副本及举报必要渠道上线前明确身份核验、责任人和流程。
- 后续 L1/L2/P 仅保留 PRD 契约，不提前实施表或服务；儿童语音完整检查后播放、共享上下文生成前隔离为未来专项 RFC 门槛。
- 新增回归引用 PRD §11.2、AT-29～32，执行记录归 VALIDATION；尚未运行。
