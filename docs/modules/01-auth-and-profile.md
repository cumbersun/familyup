# 01 · 账号、授权与基础资料（F01）

> **一句话总结**：完成家长注册登录、隐私与 AI 处理授权以及主要儿童年龄/家庭背景录入；未完成必要授权或资料时拦截普通业务，年龄精度不足时自动降级为低风险通用指导而不阻断记录与基础权利。

## 速览表

| 维度 | 内容 |
|---|---|
| 对应 PRD / RFC | [PRD F01](../PRD.md#f01-基础资料与首次使用pd-011014036) · [RFC §3, §13](../RFC.md#3-数据模型逻辑表字段为建议) |
| 实现状态 | **已落地**（用户名密码认证、24h 会话、授权版本控制、三种年龄精度与适龄资格判定） |
| 后端入口 | `apps/backend/internal/auth/auth.go` · `apps/backend/internal/family/profile.go` · `http.go` |
| 前端入口 | `apps/mobile/SignIn.tsx` · `ProfileForm.tsx` · `App.tsx` · `auth.ts` |
| 核心数据表 | `users`, `sessions`, `families`, `consents`, `profiles`（迁移 `00002`, `00003`, `00004`, `00018`） |

---

## 1. PRD 需求摘要

- **MVP 边界**：单主要家长账号、单主要儿童；其他家庭成员仅作为家庭背景文本，不建独立档案。
- **最小准入**：完成登录 + 明确隐私授权 + 填写儿童年龄（或出生年月）即可进入默认「顾问」页；非必要信息可跳过并随时修改。
- **年龄精度与适龄策略**：
  - 支持三种口径：`completed_years`（已满周岁 + 基准日）、`estimated_years`（估计年龄）、`birth_month`（出生年月，不要求精确生日）。
  - 处于 3–6 岁且精度充分时开放个性化适龄指导；跨界或精度不足时保留记录、查看、纠错、删除及安全响应，仅限制依赖年龄精度的个性化指导，提供低风险通用指导。
- **即时生效**：修改资料立即影响后续回答，不改写历史事件记录的年龄。

---

## 2. 当前技术实现

### 2.1 API 契约

| 方法与路径 | 说明 | 鉴权 |
|---|---|---|
| `POST /auth/register` | 注册虚构/测试账号（密码至少 12 位），同时初始化 `families` 行 | 无 |
| `POST /auth/login` | 登录签发 64 位十六进制 Token，服务端会话有效期 24 小时 | 无 |
| `GET /auth/session` | 校验当前会话有效性 | Bearer Token |
| `POST /auth/logout` | 立即撤销当前服务端会话 | Bearer Token |
| `GET /family` / `PATCH /family` | 读取家庭 ID 与时区 / 更新合法 IANA 时区 | Bearer Token |
| `GET /family/profile` | 返回当前 `policyVersion`、`consentGranted`、`profile` 及 `personalizedGuidanceAllowed` | Bearer Token |
| `PUT /family/profile` | 保存/更新授权与儿童年龄/家庭背景；同事务推进 `invalidation_epoch` | Bearer Token |

### 2.2 核心流转

```mermaid
flowchart LR
  A[SignIn 注册/登录] --> B[GET /family/profile]
  B --> C{已授权且有资料?}
  C -->|否| D[ProfileForm 引导设置]
  D -->|PUT /family/profile| E[主框架: 顾问/日记/我的]
  C -->|是| E
  D -->|数据与隐私管理| F[基础权利入口 始终可用]
```

### 2.3 前端实现要点
- `App.tsx` 在未完成授权或资料时渲染 `ProfileForm`，同时保留「数据与隐私管理」入口，确保基础数据权利不依赖普通业务授权（INV-09）。
- 回到前台（`AppState`）与每 60 秒轮询刷新 `/family/profile`，401 时立即登出清理会话态。
- App 进程重启后需重新登录；发布构建强制 HTTPS 访问认证接口（`auth.ts`）。

---

<details>
<summary>展开：字段契约、异常边界与待确认项</summary>

### 字段与校验规则
- **密码与会话**：服务端存储安全哈希（`internal/auth/auth.go`）；Token 为 64 位 hex；会话 24h 过期。
- **授权版本**：当前常量 `policyVersion = "sp001-profile-v1"`；策略升级时 `GET /family/profile` 返回新版本，`ProfileForm` 要求重新确认。
- **年龄字段（迁移 `00018`）**：
  - `ageKind`: `completed_years` | `estimated_years` | `birth_month`
  - `ageAsOf`: 基准日期（仅更新 `background` 时不重置 `ageAsOf`）
  - `personalizedGuidanceAllowed`: 仅当 `completed_years` 且当前推算年龄在 3–6 岁明确范围内为 `true`；`estimated_years` 与超龄均返回 `false`。
- **更新失效传播**：修改资料在同一事务推进 `invalidation_epoch`，使依赖旧资料的在途生成作废。

### 当前缺口与待确认项
- 生产环境登录方式（托管认证 / 邮箱验证码 / 账号恢复）尚未最终定型，当前使用本地用户名密码。
- 3–6 岁精确上下界（如 6 岁 11 个月处理）待产品最终确认。

### 上游追溯
- [PRD.md §6 F01](../PRD.md#f01-基础资料与首次使用pd-011014036) · [PRD.md §8.2](../PRD.md#82-登录与首次使用f01f07)
- 测试证据：`apps/backend/integration/profile_age_test.go`、`apps/backend/internal/family/profile_age_test.go`

</details>
