# FamilyUp

面向 3–6 岁儿童家长的个性化 AI 儿童教育顾问，帮助家长理解儿童、改善养育行为，促进儿童、家长与家庭共同成长。

> 项目当前处于产品与技术方案阶段。具体实现框架、数据库驱动、模型供应商及部署参数尚未选定，仓库暂不包含运行时代码。

## 文档

全部项目文档位于 [`docs/`](docs/README.md)：

- [`PRD.md`](docs/PRD.md)：产品范围、功能需求与验收基线
- [`RFC.md`](docs/RFC.md)：技术决策、数据模型、架构边界与实施顺序
- [`PRODUCT-DISCOVERY.md`](docs/PRODUCT-DISCOVERY.md)：原始需求、方案演进与产品决策
- [`SCIENCE.md`](docs/SCIENCE.md)：科学框架、认知模型与 AI 行为规范
- [`EVIDENCE.md`](docs/EVIDENCE.md)：研究证据、限制与产品追溯
- [`VALIDATION.md`](docs/VALIDATION.md)：分阶段验证、评测与上线门槛

## 当前状态

- 已确认技术基线：Go + React + TypeScript + PostgreSQL；模块化单体及同代码库 Worker。
- 待确认事项：登录方式、模型与语音供应商、部署地区、数据保留期限及成本目标。
- 实施前应先阅读 [`PRD.md`](docs/PRD.md)、[`RFC.md`](docs/RFC.md) 和 [`VALIDATION.md`](docs/VALIDATION.md)。
