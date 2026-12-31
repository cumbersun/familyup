# 家长 App

React Native + Expo + TypeScript。视觉语言与体验规范见 [family-growth-ui](../skills/family-growth-ui/SKILL.md)（仅视觉/排版/交互改动加载；headless 自动化严禁打开 `references/*.png`），本文件负责移动端技术约束、性能门禁与分层验证要求。按 PRD §6 保持顾问、日记、我的三个入口。处理安全区、软键盘、返回、权限拒绝、断网、草稿、失败重试和重复点击。语音识别后允许编辑再提交。API 密钥留在服务端，退出或切户清理家庭缓存。

**分层验证口径**：
- **Tier 1（PR 合入门禁）**：执行 `npm run verify`（含全量 `tsc`、ESLint/React Compiler 护栏、`tooling/mobile-client.test.cjs` 客户端逻辑与契约单测、`expo export --platform android --platform ios`）及静态 UI/性能核查。
- **Tier 2（人类真机 UAT）**：真机/模拟器上的视觉、安全区、软键盘与交互体验由维护者通过 `familyup-uat guide` + Expo Go 实测；单包代码 PR 缺真机时如实记 `PENDING_HUMAN_DEVICE`（严禁伪造 `PASS`），不阻塞 PR 合入 `main`，但阻塞 `wbs-done` 关单（受未验 Mobile UI WIP 债上限 `≤ 2` 约束）。G1 / `release-gate` 专项缺设备证据仍强制记 `BLOCKED`。

## React 性能

适用于 App 组件、Hooks、客户端数据层和性能门禁变更。App 骨架接入步骤及测量清单见 [验证文档](../../docs/VALIDATION.md)。

- **MUST** 将状态放在最小使用边界。全局 Store 只订阅所需字段，按更新频率拆分 Context，能从现有输入得到的值直接派生。实时输入、手势、音频进度和流式 token 由实际消费的子树订阅，历史消息与生成中的消息分离。
- **MUST** 通过统一数据访问层维护服务端状态。缓存键包含实际请求参数和家庭范围，对并发请求去重，对长集合分页，变更后按受影响的键失效。
- **MUST** 对无界列表使用虚拟化及稳定业务 ID，避免在同轴普通 ScrollView 中嵌套虚拟化列表。渲染路径不得执行同步 IO 或无界计算。离开页面、切户或卸载时，按资源所有权取消请求、订阅和定时器并释放播放器和录音实例。后台播放等明确业务需求由独立生命周期管理。
- **SHOULD** 优先使用已验证的 React Compiler，保持可读的内联 JSX。逐帧动画优先用原生驱动或 Reanimated。按显示尺寸加载图片，必要时合并流式更新并保留最终状态与可访问性。
- **MAY** 对已测量的瓶颈或有明确身份契约的接口使用手动记忆化，记录依据。固定且不会重排的装饰性序列可保留索引 key 警告并记录原因。
- **MUST** 运行统一验证入口，记录警告及处理决定。改动启动、导航、长列表、高频交互或资源生命周期时按验证清单补代表设备证据。禁止通过内联 ESLint 指令、Compiler 退出指令、改忽略范围、降低等级或弱化断言掩盖问题。例外集中写入 ESLint 配置或对应 Compiler 配置，注明具体范围、原因和移除条件。门禁或例外变更须经过独立评审与维护者人工合入。
