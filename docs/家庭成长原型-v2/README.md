# 家庭成长 App · 完整产品候选交互原型（v2）

本原型沿用方案 A「自然疗愈」，完整覆盖 [PRD.md](../PRD.md) v0.8 的全部 **52 个逻辑视图（PG-01–PG-52，涵盖 M / L1 / L2 / P 全部 F01–F13）**。

## 运行与构建

```sh
npm ci
npm run build
```

构建后直接打开 `dist/index.html` 即可体验。

## 重要声明

- 原型仅使用本地虚构数据，刷新页面后恢复初始状态；AI 对话、分析、语音转写、支付与数据导出均为本地模拟。
- L1（成长档案与计划）、L2（儿童 AI 小伙伴）与 P（家庭协作、提醒、商业化、偏好）在原型中以五入口候选导航（`顾问 / 日记 / 成长 / 伙伴 / 我的`）完整呈现，仅用于产品设计与交互评审，**不代表已获批上线或已进入生产代码**。
- 详细 52 PG 追溯与各工作包 2 轮评审台账见 [WBS-DESIGN-PROTOTYPE.md](../WBS-DESIGN-PROTOTYPE.md)。

## 常用演示参数

- `?first`：首次使用完整引导（登录授权 / 拒绝进受限模式 → 年龄精度 → 顾问）
- `?empty`：空数据态
- `?fail=save|analysis|safety|reply|voice|profile|correct|delete|export|reminder|prefs`：触发对应失败与恢复路径
- `?page=<页面名>&id=<示例ID>`：直达指定页面（仅限虚构示例路由）
