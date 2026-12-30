---
id: evidence-family-growth-001
type: evidence
version: '0.1'
status: draft
scope: [children-3-6, parenting, family, digital-intervention, AI-safety]
related: [PRODUCT-DISCOVERY.md, PRD.md, SCIENCE.md, VALIDATION.md]
related-files: [SCIENCE.md]
invariants:
  - 'E-01: 相关性、干预因果证据、方法学和伦理指南不得混用'
  - 'E-02: 不将其他干预的效果归因于本产品'
  - 'E-03: 保留无效结果、间接证据和研究限制'
  - 'E-04: 已分配研究 ID 永不复用'
author: AI-assisted
created: 2026-12-28
updated: 2026-12-28
---

# 家庭成长 App · 研究证据账本

> 本文服务于《PRD.md》（原始证据映射基于 v0.2，当前候选基线 v0.8） 和 PD-001～037，特别是 PD-019/030（宽松循证）、PD-031（固定一级领域+动态主题）、PD-032（分阶段验证）。这是定向证据梳理，不是注册系统综述、正式 GRADE 评级或产品临床有效性报告。科学规范见 [SCIENCE.md](SCIENCE.md)，本文保留研究依据、反例与局限。

## 1. 检索与判读方法

- 检索日期：2026-12-28。来源：PubMed/PMC、期刊出版社、WHO、UNICEF、CDC、中国教育部、挪威公共卫生研究所；通过互联网定向检索，既有 S01～S19 逐一复核并保留编号。
- 检索范围：不限定发表起始年；经典理论保留早期代表性文献，干预研究优先系统综述、Meta 分析、RCT（含集群 RCT）、权威指南，并补充生成式 AI 直接证据、失败结果及方法学。
- 主要检索词：preschool OR early childhood OR parents；parenting intervention / positive parenting / emotion socialization / autonomy support / self-determination / attachment / parental reflective functioning / mentalization / coparenting / family systems / online parenting / parenting chatbot / generative AI parenting advice / JITAI / ecological momentary assessment / journaling；中文“3-6岁儿童学习与发展指南”。组合使用 systematic review / meta-analysis / randomized trial / guideline / DOI。
- 纳入：来源可追溯、研究目的与产品假设相关、研究人群或方法可辨认；保留年龄不完全吻合但有明确转用理由的研究。排除：商业宣传、无可核实来源、把一般相关性包装为干预效果的材料。
- 核验深度：A=官方指南或出版社/PMC正文关键段落已检索；B=期刊/官方索引摘要或元数据已核对（不等同通读全文）；C=仅间接线索，暂不作为指导依据。A 也不表示完成全文偏倚审查。DOI 采用检索结果核对，机构指南无 DOI 则列官方链接/ISBN。
- 证据角色：G=权威指南（规范/方向），M=综合研究，R=随机试验，O=观察性或非随机研究，T=理论/方法，Q=输出质量评估。直接性区分“年龄匹配”“年龄/文化/交付间接”“仅方法或治理”。各研究效应的量表、对照、时间不同，不能横向按数值排序；显著不等于现实重要性，非显著不等于证明无效。
- 未完成：不限语种的学术数据库穷尽检索、双人筛选、PRISMA 流程、RoB2/AMSTAR2、GRADE、全文提取与版权逐份核验。未核验到的效应/CI 不补造。研究之间存在纳入试验重叠，不能把试验数简单相加。

## 2. 已有研究复核（S01～S19）

| ID / 文献（原始入口） | 类型、对象和核验 | 主要结果（仅原研究） | 局限与产品适用性 |
|---|---|---|---|
| S01 WHO (2023). [Guidelines on parenting interventions to prevent maltreatment and enhance parent–child relationships](https://www.who.int/publications/i/item/9789240065505)；ISBN 9789240065505；[证据及推荐](https://www.ncbi.nlm.nih.gov/books/NBK589376/) | G/A；0–17岁儿童的父母与照顾者 | 支持循证养育干预，减少严厉养育与伤害，促进亲子关系及身心健康 | 顶层规范；针对具体年龄、场景、干预实施条件选用；不证明 AI 实现有效 |
| S02 Jeong et al. (2021). Parenting interventions to promote early child development in the first three years of life. PLOS Medicine. [DOI](https://doi.org/10.1371/journal.pmed.1003602) | M/A；33个国家、102项RCT；0–3岁 | SMD：认知0.32（95%CI 0.23–0.40）、语言0.28（0.18–0.37）、动作0.24（0.15–0.32）、社会情绪0.19（0.10–0.28）、依恋0.29（0.18–0.40）、家长知识0.56（0.33–0.79）、实践0.33（0.22–0.44）、亲子互动0.39（0.24–0.53）；家长抑郁无显著改善 | 年龄间接；支持回应性养育及家长作为改变媒介；不外推效果大小 |
| S03 Prime et al. (2023). Positive Parenting and Early Childhood Cognition. Clinical Child and Family Psychology Review. [DOI](https://doi.org/10.1007/s10567-022-00423-2) | M/B；6岁以下；认知33项、语言30项RCT，排除神经发育及听力障碍研究 | 一般认知 g=0.46（N=5746）、语言 g=0.25（N=6428）显著；执行功能 g=0.07、学前学业 g=0.16 不显著 | 较高偏倚研究的认知效应更大；语言效果随年龄变化；避免承诺提升智商或执行功能 |
| S04 England-Mason et al. (2023). Emotion socialization parenting interventions targeting emotional competence in young children. Clinical Psychology Review. [DOI](https://doi.org/10.1016/j.cpr.2023.102252) | M/B；15项RCT、9种策略；18个月至6岁11个月 | 家长情绪指导 g=0.50；儿童情绪能力0.44；正向养育0.74；家长心理福祉0.28；儿童行为适应0.34 | 多种干预；支持情绪指导与家长行为观察，不把情绪压抑当成调节 |
| S05 Parents’ socialization of preschool-aged children's emotion skills (2021). Early Childhood Research Quarterly. [DOI](https://doi.org/10.1016/j.ecresq.2021.02.001) | M/B；24篇学龄前研究，多横断面 | 家长示范、回应、指导与儿童情绪技能有小幅关联（r约0.05–0.19）；调整后多不显著 | 不能推导因果；适合作为观察框架而非预测模型 |
| S06 Distefano et al. (2018). Autonomy-supportive parenting and associations with child and parent executive function. [DOI](https://doi.org/10.1016/j.appdev.2018.04.007) | O/B；85对亲子、3–5岁 | 自主性支持与儿童执行功能相关，控制家长执行功能后仍有联系 | 同期观察与中介分析非因果；支持小选择、适度帮助、逐步放手 |
| S07 Chan, Qiu & Shum (2021). Tuning in to Kids: A randomized controlled trial of an emotion coaching parenting program for Chinese parents in Hong Kong. [DOI](https://doi.org/10.1037/dev0001258) | R/B；104名家长，儿童3–6岁，6周干预/等待对照，另有6周随访 | 惩罚性养育、家长压力下降；后续情绪表达鼓励及儿童情绪波动改善 | 家长报告、99名母亲、香港样本；本土适配参考，不证明单次咨询有效 |
| S08 Efficacy of an online positive parenting program: A randomized controlled trial (2026). Family Relations. [DOI](https://doi.org/10.1111/fare.70276) | R/A；159名中国学龄前家长，6周QPI，等待对照，93.71%母亲 | 自我效能组间 g=0.80（后测），回应性养育改善；儿童社会情绪结果未显著改善 | 短期、母亲居多、等待对照；优先评估家长变化，不能将在线课程效果视为AI效果 |
| S09 Canário et al. (2025). Online Parenting Programs for Children’s Behavioral and Emotional Problems: a Network Meta-Analysis. Prevention Science. [DOI](https://doi.org/10.1007/s11121-024-01735-1) | M/B；27项RCT、5312人；关注情绪及行为问题 | 在线项目对儿童问题、低效养育及家长心理问题呈中等效应；不同成分组合可能影响结果 | 不同年龄、风险和内容；网络间接比较不能确定单个技巧因果效果；不能外推普适顾问 |
| S10 Norwegian Institute of Public Health (2019). [Digital interventions for parenting support: a systematic review of effects and experiences](https://www.fhi.no/en/publ/2019/Digital-interventions-for-parenting-support/) | M/A；30项效果研究含28项RCT、逾6000人；另6项体验研究 | 主要在线项目改善养育行为；面对面比较、邮件/App/播客证据不确定，家长重视灵活与文化适配 | 较旧且多数针对风险家庭；不等于各数字媒介效果均已建立 |
| S11 Parenting: There is an app for that. A systematic review of parenting interventions apps (2024). [DOI](https://doi.org/10.1016/j.childyouth.2023.107385) | Q/B；App市场扫描522款，53款符合干预纳入标准 | 样本中少有个性化、家长情绪记录与行动规划；无入选App自有效果研究 | 是当时的市场调查，不是临床综述，也不是2026竞争现状证明 |
| S12 Fang et al. (2026). Effectiveness of a universal digital–human parenting intervention in promoting early childhood development and protection. PLOS Digital Health. [DOI](https://doi.org/10.1371/journal.pdig.0001357) | R/A；中国中部城市，21个班集群随机，541位3–6岁儿童照顾者，2.5个月聊天机器人课程+教师/社工小组 | 后测早期学习刺激 β=1.79（95%CI 0.24–3.34），照顾者施暴频率 IRR=0.87（0.80–0.96），身体暴力0.71（0.61–0.84）；情绪暴力组间不显著；60.3%完成全部模块 | 文化、年龄高度匹配；数字+人工组合，不能拆出机器人独立作用，更非开放式LLM验证；自报与单地区限制 |
| S13 Digital support systems to improve child development in Peru (2026). Science Advances. [DOI](https://doi.org/10.1126/sciadv.aeb9403)；[正文](https://pmc.ncbi.nlm.nih.gov/articles/PMC12959410/) | R/A；秘鲁农村164集群，2461对照顾者儿童；入组3–9个月，2.5岁评估 | 数字干预和上门指导相对对照的标准化效应分别0.11、0.17；数字成本约为上门的1/15 | **纠正与限定**：AI推荐引擎选择专家预制内容，含主动推送；不是生成式聊天顾问；年龄、国家、成本结构均间接，非等效性试验 |
| S14 Entenberg et al. (2023). AI-based chatbot micro-intervention for parents: Meaningful engagement, learning, and efficacy. [DOI](https://doi.org/10.3389/fpsyt.2023.1080770) | R/B；170位2–11岁儿童家长；15分钟表扬与正向关注微干预，等待对照，24小时随访 | 能参与及学习表扬技巧；家长自报知识、自我效能、儿童行为的组间变化不显著 | 早期非开放式LLM交付；一次咨询的满意度不等于行为改变 |
| S15 Leijten et al. (2019). Meta-Analyses: Key Parenting Program Components for Disruptive Child Behavior. [DOI](https://doi.org/10.1016/j.jaac.2018.07.900) | M/B；154项试验；另42项长期效应研究 | 普适预防 d=-0.21，选择性-0.27，指征性-0.55，治疗-0.69；正向强化及自然/逻辑后果与较强效应关联 | 成分不是独立随机；长期成分优势未确证；用于低风险非暴力指导，不移植治疗方案 |
| S16 Leijten, Melendez-Torres & Gardner (2022). The most effective parenting program content for disruptive child behavior: a network meta-analysis. [DOI](https://doi.org/10.1111/jcpp.13483) | M/B；197项随机试验 | 聚焦行为管理及家长自我管理的组合在预防情境更有希望；治疗环境各活性组合较对照有效 | 与S15试验有重叠；不支持策略无限堆叠，不能推断普通家庭必须接受干预 |
| S17 Lo & Wong (2022). The effectiveness of parenting programs in regard to improving parental reflective functioning. [DOI](https://doi.org/10.1080/14616734.2020.1844247) | M/B；15项研究，仅3项RCT | 整体 g=0.279，p=0.002；RCT子集 g=0.189，p=0.244（不显著） | 早期儿童效果更不确定；反思能力是候选机制，不是已验证产品疗效 |
| S18 Skene et al. (2022). Can guidance during play enhance children’s learning and development in educational contexts? [DOI](https://doi.org/10.1111/cdev.13730) | M/B；39项研究，17项进入Meta，N=3893，1–8岁 | 相比直接教学，早期数学g=0.24、形状知识0.63、任务切换0.40；相比自由游戏，空间词汇0.93；其他主要结果无差异 | 定义与实施异质；在生活中游戏式支持，不挤占自由游戏 |
| S19 Lavender, Waters & Hobson (2023). The efficacy of group delivered mentalization-based parenting interventions. [DOI](https://doi.org/10.1177/13591045221113392) | M/B；10项研究；组团干预 | 8项反思功能有改善，其他家长/儿童结果混合 | 高质量研究与长期随访不足；理解行为背后可能需要的能力可启发问答，不能读心或实施心理治疗 |

## 3. 补充研究（稳定 ID 从 S20 续编）

### 3.1 自主性、依恋与儿童发展

| ID / 文献 | 类型、对象和核验 | 结论与产品边界 |
|---|---|---|
| S20 Ryan & Deci (2000). Self-determination theory and the facilitation of intrinsic motivation, social development, and well-being. American Psychologist. [DOI](https://doi.org/10.1037/0003-066X.55.1.68)；[PubMed](https://pubmed.ncbi.nlm.nih.gov/11392867/) | T/B；理论综述，多情境 | 自主、胜任、联结三种心理需要构成理论核心。支持选择、适度挑战、关系连接；不等于证明某话术或儿童自主行为的具体效应，也不等于放任 |
| S21 Vasquez et al. (2016). Parent Autonomy Support, Academic Achievement, and Psychosocial Functioning. [DOI](https://doi.org/10.1007/s10648-015-9329-z)；[索引摘要](https://ndl.iitkgp.ac.in/re_document/springer_link/1234_Springer_10648/325) | M/B；36项研究，涉及不同年级；出版社页本次不可访问，索引复核 | 自主性支持与学业、动机、心理健康等适应性结果相关；非专门学龄前RCT，相关性/年龄间接；不以预期成果逼迫儿童自主 |
| S22 Bakermans-Kranenburg, van IJzendoorn & Juffer (2003). Less is more: meta-analyses of sensitivity and attachment interventions in early childhood. [DOI](https://doi.org/10.1037/0033-2909.129.2.195) | M/B；70项研究，88个干预效应，敏感性N=7636、依恋N=1503；主要婴幼儿 | 随机干预改善敏感性 d=0.33、依恋安全 d=0.20。支持稳定、敏感回应与适度聚焦；不以黏人、慢热、拒绝陌生人为依恋类型证据 |
| S23 van IJzendoorn et al. (2022在线/2023卷期). Improving parenting, child attachment, and externalizing behaviors: Meta-analysis of the first 25 RCTs on VIPP-SD. [DOI](https://doi.org/10.1017/S0954579421001462) | M/A；25项RCT，逾2000家长/照顾者，不同风险家庭 | 育儿行为 r=0.18、态度0.16、依恋安全0.23；外化行为0.07不显著。理论结合敏感回应与温和设限；正式视频反馈是活性成分，MVP不引入视频或假定文本记录等效 |
| S24 教育部 (2012). [《3–6岁儿童学习与发展指南》全文](https://www.moe.gov.cn/jyb_xwfb/xw_zt/moe_357/jyzt_2015nztzl/xueqianjiaoyu/yaowen/202104/W020210820338905908083.pdf)；[印发通知](https://hudong.moe.gov.cn/srcsite/A06/s3327/201210/t20121009_143254.html)；教基二〔2012〕4号 | G/A；3–4、4–5、5–6岁年龄段末期的发展方向 | 健康、语言、社会、科学、艺术五领域；强调整体发展、个体差异、亲身体验、游戏与学习品质。中国儿童分类主参考；教育期望不是临床阈值，不作达标评分 |
| S25 CDC. Learn the Signs. Act Early. [3岁](https://www.cdc.gov/act-early/milestones/3-years.html)、[4岁](https://www.cdc.gov/act-early/milestones/4-years.html)、[5岁](https://www.cdc.gov/act-early/milestones/5-years.html) | G/A；发展观察清单 | 多数儿童（≥75%）在指定年龄预期能完成的可观察行为。覆盖社会情绪、语言、认知、身体运动；不能替代标准化筛查；仅至5岁，不外推6岁，美国情境转用须审查 |
| S26 Zubler et al. (2022). Evidence-Informed Milestones for Developmental Surveillance Tools. Pediatrics. [DOI](https://doi.org/10.1542/peds.2021-052138) | T/B；AAP/CDC专家组依据数据与临床意见修订里程碑 | 约80%最终条目有至少一项常模数据；社会情绪、认知数据最少。里程碑缺失可提示与专业人员讨论，不是第75百分位评分、人群完整常模或诊断 |
| S27 WHO/UNICEF/World Bank (2018). [Nurturing care for early childhood development](https://www.who.int/publications/i/item/9789241514064)；ISBN 9789241514064 | G/A；主要孕期至3岁 | 健康、营养、安全、回应性照顾、早期学习机会。支持整合看待儿童与照顾环境，年龄间接；不把营养、医学治疗或精确养育剂量纳入MVP |

### 3.2 自适应干预、生态瞬时观察与反思

| ID / 文献 | 类型、对象和核验 | 结论与产品边界 |
|---|---|---|
| S28 Nahum-Shani et al. (2018). Just-in-Time Adaptive Interventions (JITAIs) in Mobile Health: Key Components and Design Principles for Ongoing Health Behavior Support. [DOI](https://doi.org/10.1007/s12160-016-9830-8) | T/B；移动健康行为方法学 | 在合适时机按当前状态提供合适强度支持；决策点、适配变量、选项、决策规则、近端/远端结果。MVP仅借鉴交互内适配，不建设主动推送或传感器 |
| S29 Wang & Miller (2020). Just-in-the-Moment Adaptive Interventions (JITAI): A Meta-Analytical Review. [DOI](https://doi.org/10.1080/10410236.2019.1652388) | M/B；33项健康行为研究，设计混合 | 等待组比较 g=1.65（k=9），非JITAI比较0.89（k=21）；存在多领域、多设计差异，非育儿直接证据。仅支持适配值得独立验证，不作为App效果或功效计算依据 |
| S30 Shiffman, Stone & Hufford (2008). Ecological Momentary Assessment. [DOI](https://doi.org/10.1146/annurev.clinpsy.3.022806.091415) | T/B；测量方法综述 | 自然情境、临近当下的重复记录，有助减少回忆偏差、考察情境变化。MVP日记只借鉴事件记录；自选事件有选择偏差、反应性与缺失，不是严格EMA |
| S31 Schneider et al. (2024). Just-in-time adaptive ecological momentary assessment (JITA-EMA). [DOI](https://doi.org/10.3758/s13428-023-02083-8) | T/B；自适应分类测量方法，不是育儿干预 | 自适应提问可能减轻应答负担与测量误差；支持少量必要澄清问题；不引入量表、自适应测试或自动提示 |
| S32 Ratcliff et al. (2025). Randomized controlled trial of brief app-based gratitude and mindfulness interventions for parents of young children. [DOI](https://doi.org/10.1037/fam0001347) | R/B；125位幼儿家长，2周每日10分钟感恩/正念 vs 食物日志注意力对照，1月随访 | 任何结局均未见显著组间或组×时间效应（p>0.1）。是对“短期App日记必然改善压力”的反证；干预不同于本产品，不能判定本产品无效 |
| S33 The delayed, durable effect of expressive writing on depression, anxiety and stress (2023). British Journal of Clinical Psychology. [DOI](https://doi.org/10.1111/bjc.12408) | M/B；31项实验、4012人，健康与亚临床人群 | 表达性写作对症状总体 g=-0.12（95%CI -0.21至-0.04），小幅且延迟出现；非专门家长成长日记，不能承诺减压或治疗 |

### 3.3 家庭系统与共同养育

| ID / 文献 | 类型、对象和核验 | 结论与产品边界 |
|---|---|---|
| S34 Cox & Paley (1997). Families as systems. Annual Review of Psychology. [DOI](https://doi.org/10.1146/annurev.psych.48.1.243) | T/B；理论综述 | 发展与适应可由家庭成员之间动态互动理解；不能简化为儿童自身缺陷或家长单方责任；不提供因果诊断与家庭治疗 |
| S35 Teubert & Pinquart (2010). The Association Between Coparenting and Child Adjustment. [DOI](https://doi.org/10.1080/15295192.2010.492040) | M/B；59项研究；共同养育合作、一致、冲突及三角化 | 与儿童内外化表现、社会功能、依恋存在较小关联；年龄、报告者等影响效应。支持关注照顾者协作，但单家长陈述不能评判另一方或代表全家共识 |
| S36 Feinberg & Kan (2008). Establishing Family Foundations: Intervention Effects on Coparenting, Parent/Infant Well-Being, and Parent–Child Relations. [DOI](https://doi.org/10.1037/0893-3200.22.2.253)；[原文](https://pmc.ncbi.nlm.nih.gov/articles/PMC3178882/)；参考长期随访 [DOI](https://doi.org/10.1037/fam0000037) | R/A；169对期待第一个孩子的异性伴侣随机分组，产前产后8次课程 | 共同养育支持、母亲抑郁与焦虑、亲子关系压力和部分婴儿调节指标显著改善；围产期、双亲课程和年龄间接，非单主要家长咨询，不据此开发多人协作 |

### 3.4 生成式 AI 家长教育、可靠性与安全

| ID / 文献 | 类型、对象和核验 | 结论与产品边界 |
|---|---|---|
| S37 Kim, Vilches et al. (2025). Testing the capability of generative artificial intelligence for parent and caregiver information seeking. Family Relations. [DOI](https://doi.org/10.1111/fare.13167) | Q/B；5个幼儿养育主题、11组测试 | 常见答案多正确清楚，但引文缺失/不准确，亲子联结、发展背景不足，阅读难度可能偏高。最贴近顾问输出质量，非实际家庭疗效；支持RAG、引用核对、可读性和年龄适配 |
| S38 Munzer et al. (2026). Investigating the Quality of Chat Generative Pretrained Transformer's (ChatGPT) Parenting Advice. [DOI](https://doi.org/10.1097/DBP.0000000000001493) | Q/B；100条美国父母关注问题；2024年GPT-4o输出编码 | 屏幕媒体建议质量均值3.7/7，心理健康4.6/7；模型常忽略风险、发展及社会差异。非所有建议错误，模型/提示词/题目限定；应针对多场景重复评测，不推广该分数到当前产品 |
| S39 Rivera-Cepeda et al. (2026). Feasibility, Usability, and Promise of a Parent Management Training Using a Generative Artificial Intelligence Platform. [DOI](https://doi.org/10.1080/23794925.2025.2602466) | O/B；22位6–12岁有行为问题儿童照顾者，17位完成；8模块，4次有心理学学生支持 | 家长报告满意，前后外化症状 d=1.00、内化0.63；无随机对照且混合人工支持、完成者选择性；年龄不符。从可用性启发，不能宣称开放式LLM有效或安全 |
| S40 WHO (2024发布/后续版本页). [Ethics and governance of AI for health: Guidance on large multi-modal models](https://www.who.int/publications/i/item/9789240084759)；[发布说明](https://www.who.int/news/item/18-01-2024-who-releases-ai-ethics-and-governance-guidance-for-large-multi-modal-models) | G/A；健康领域生成式AI治理 | 假信息、偏见、自动化依赖及数据风险需要治理、独立监督和评估。间接适用于育儿建议触及医学或心理风险的场景，不是中国合规法律意见 |
| S41 UNICEF (2025). [Guidance on AI and children, version 3.0](https://www.unicef.org/innocenti/reports/policy-guidance-ai-children) | G/A；儿童权利与AI政策 | 安全、隐私、公平、透明、儿童利益及监督。即便没有儿童端，仍处理儿童资料与影响儿童；用于上线门槛，不证明具体模型安全 |
| S42 Sege & Siegel/AAP (2018，2024重申). Effective Discipline to Raise Healthy Children. [DOI](https://doi.org/10.1542/peds.2018-3112) | G/A；儿科政策声明 | 支持非暴力、正向行为引导，反对体罚及羞辱性语言。与S01共同作为不可妥协边界，不提供病理治疗 |
| S43 Georg et al. (2023). Is parental depression related to parental mentalizing? [DOI](https://doi.org/10.1016/j.cpr.2023.102322) | M/B；63项研究，12665人 | 总体相关 r=-0.06；问卷反思能力r=-0.11，访谈等多种测量无显著相关；异质性高。不能从家长日记推断抑郁或反思能力缺陷 |

## 4. 证据到产品的追溯矩阵

以下为产品采用建议，不是正式证据确定性等级。P0指产品决策重要性，不表示科学证据强度。

| 命题 ID | 科学命题与结论 | 关键证据 | MVP含义 / 仍缺证据 |
|---|---|---|---|
| EC-01 | 家长干预可改善部分养育及儿童结果；有较一致的综合干预证据 | S01–04, S07–09, S15–16, S42 | 家长行为优先；不同年龄、风险、方案不可直接合并 |
| EC-02 | 情绪指导与儿童情绪能力改善有干预支持 | S04, S05, S07 | 情绪接纳、示范、表达；不要求不哭 |
| EC-03 | 自主/胜任/联结具有理论支持；家长自主性支持与儿童发展相关 | S06, S20–21 | 适龄选择、逐渐放手；无特定话术的因果证据 |
| EC-04 | 敏感回应与依恋安全部分干预获益 | S02, S22–23, S27 | 支持寻求安慰及安全探索；禁止从自然对话判定依恋类型 |
| EC-05 | 发展差异及自然游戏应受尊重，存在可观察领域参考 | S18, S24–27 | 本土儿童框架；不能转为评分量表或诊断 |
| EC-06 | 家庭互动及共同养育与儿童适应相关 | S34–36 | 家庭背景与互动模式；单家长报告不代表全家 |
| EC-07 | 数字化结构化养育干预可有效；交付形式要区分 | S08–10, S12–14, S39 | 参考课程设计但不复制；没有长期自由LLM顾问效果的直接验证 |
| EC-08 | 反思或写作研究结果有限、混合 | S17, S19, S32–33, S43 | 日记原文优先，低压力反思；不宣称治疗或必然改变养育 |
| EC-09 | JITAI/EMA支持情境化、低负担适配的方法研究 | S28–31 | 交互内选择何时提问/不建议；自选日记不等于标准EMA；无育儿直接效果证据 |
| EC-10 | 生成式AI回答存在引用、语境、风险缺失；治理有指南 | S37–42 | 溯源、拒绝高风险猜测、人工专业审查与安全测试；不是本产品合规完成 |
| EC-11 | 长期家庭认知优于同模型即时问答：本轮未发现直接匹配研究 | S12–14, S28–31, S37–39（间接） | 核心待验证假设；保持模型、输入及科学资料一致的消融对照 |
| EC-12 | 三维18领域分类：非已有经验证量表 | S04, S20–27, S34–35（映射依据） | 产品组织模型，需覆盖性、一致性及用户可理解性检验 |

## 5. 候选知识库与授权

公开可读不等于可商业复制、翻译、切片、向量化或再分发。本文仅收录原创概括、书目信息及原始链接，不导入全文、不搬运受保护的量表/干预手册。所有来源的生产入库资格目前均为“待核权”；即使标记OA，也必须检查具体版本的版权页、第三方图表、非商业限制及服务商使用条款。

| 组别 | 优先候选 | 建议用途 | 上线前处理 |
|---|---|---|---|
| A 本土适龄依据 | S24 | 中国3–6岁领域、育儿原则 | 优先核验官方文件再利用条件、版本及翻译/改编权限 |
| B 权威安全及发展 | S01, S25–27, S40–42 | 安全边界与观察指导 | 核对机构版权与第三方素材；美国发展参考不作中国常模；不复刻清单作为筛查 |
| C 开放研究 | S02, S12–14, S18（PMC/出版社OA可读） | 离线科学设计摘要；选择性知识条目 | 逐篇核对许可是否允许商业改编/索引及署名；未核准仅链接和自写概括 |
| D 其他研究 | S03–11, S15–17, S19–23, S28–39, S43 | 研发依据、选题、有限摘要 | 正式授权或许可通过后才存全文；仅摘要可见不得当作可公开再分发全文 |
 
入库最小元数据建议：source_id、标题、作者/机构、年份/版本、DOI/URL、年龄/人群、内容类型、适用情境、排除条件、许可及核验状态、审核时间。具体处理由RFC；不新增面向用户的知识库管理。

## 6. 研究缺口与下一步

1. **P0：生成式AI独立交付**——尚缺与本产品完全匹配的3–6岁中国家庭、长期个性化开放式LLM对照研究。检索到的S12是组合干预，S13推荐预制内容，S14短时早期机器人，S39非对照且年龄较大。不能把这些拼接成因果证明。
2. **P0：家庭认知质量**——验证跨来源一致性、同一事件去重、纠错传播、过期信息、跨文化差异；不把家长报告视为独立事实；不把AI推论反复引用当作新证据。
3. **P0：安全与授权**——专家逐项核对S01、S24、S25、S37–42及本地风险转介规则；检查授权和可再利用范围、隐私及AI模型供应商条款，真实家庭内测前完成。
4. **P1：反思、情绪与行为变化**——考察日记负担、选择性报告、反思是否转化为真实行为、是否增加焦虑；不使用未经授权或本地验证量表，必要时引入独立观察/专业评价。
5. **P1：家庭系统与文化适配**——祖辈照顾、城乡、家庭结构、双语/方言、残障和神经多样性等不是统一背景变量；准备多样案例，验证公平性。
6. **后续研究**——按预注册的可用性→家庭认知价值→成长观察→严谨科学验证逐步推进（Discovery H-01～14，PRD §8）。详细样本、随机化、指标、临床/教育专家及伦理审批由VALIDATION.md。

维护：新增证据分配 S44 起；替代、撤稿、错误更正以追加记录注明原ID和日期，不悄悄重编号。更新SCIENCE规则时必须注明EC/S来源及对PRD的影响；研究未复核不得升级为证据结论。
