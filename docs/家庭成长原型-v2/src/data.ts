import type {
  AppPreferences,
  ChatThread,
  ChildArchive,
  CognitionTopic,
  CompanionConsent,
  CompanionSummary,
  DiaryNote,
  FamilyMember,
  FamilyProfile,
  GrowthEvent,
  InboxMessage,
  OrderRecord,
  PracticePlan,
  ReminderSettings,
  ScienceCitation,
  SubscriptionState,
} from "./types";

export const day = (n = 0) => {
  const t = new Date();
  t.setDate(t.getDate() - n);
  return t.toLocaleDateString("zh-CN", { month: "long", day: "numeric" });
};

export const now = () =>
  new Date().toLocaleTimeString("zh-CN", {
    hour: "2-digit",
    minute: "2-digit",
    hour12: false,
  });

export const SCIENCE_SAMPLES: Record<string, ScienceCitation> = {
  peer_warmup: {
    id: "sci-social-01",
    title: "学龄前儿童陌生同伴情境的观察与渐进参与",
    source: "候选科学摘要 · AAP / CDC 早期社交发展指引（原型示例）",
    ageRange: "3–6 岁",
    excerpt:
      "3–6 岁儿童在陌生同伴群体中先旁观再加入属于常见过渡方式，成人提供可预测的陪伴与低压力选择，有助于降低退缩焦虑。",
    limit: "原型示意条目，未经过正式运行时知识库审查发布；不替代个体发展评估。",
  },
  bedtime_routine: {
    id: "sci-sleep-02",
    title: "3–6 岁儿童睡前过渡与温和边界建立",
    source: "候选科学摘要 · WHO / AAP 幼儿睡眠惯例指引（原型示例）",
    ageRange: "3–6 岁",
    excerpt:
      "稳定且可预期的睡前流程（如约定绘本数量并预留次日延续）可减少分离抗拒，避免在疲惫时以对抗或威胁结束互动。",
    limit: "原型示意条目，仅作一般养育参考，持续睡眠障碍请咨询儿保专业人员。",
  },
  autonomy_choice: {
    id: "sci-auto-03",
    title: "以有限选择支持学龄前儿童自主性",
    source: "候选科学摘要 · UNICEF 积极养育参考（原型示例）",
    ageRange: "3–6 岁",
    excerpt:
      "在保证安全底线的前提下，提供两个均被成人接受的小选择，比反复催促更易促成儿童合作与自我效能感。",
    limit: "原型示意条目，具体效果因儿童气质与当日状态而异。",
  },
};

export const INITIAL_CHATS: ChatThread[] = [
  {
    id: 1,
    title: "在公园，想加入又有点犹豫",
    iconKey: "leaf",
    date: "今天  16:20",
    msgs: [
      {
        id: "m-1-1",
        body: "到了公园，她站在我旁边看了很久，想一起玩又不敢过去。我该怎么陪她？",
        time: "16:19",
      },
      {
        id: "m-1-2",
        body: "你留意到她一直在看，也愿意给她一点时间。下次可以先陪她站一会儿，问一句：\n\n“我们在这里一起看看，还是想让我陪你过去？”\n\n如果她只想看，就停在这里。她也许还在熟悉这个地方。",
        ai: true,
        time: "16:20",
        src: 11,
        science: [SCIENCE_SAMPLES.peer_warmup],
      },
    ],
  },
  {
    id: 2,
    title: "出门前，总要催好几次",
    iconKey: "sun",
    date: "昨天  08:35",
    msgs: [
      {
        id: "m-2-1",
        body: "早上我一直催她穿鞋，今天我试着先蹲下来等一会儿，她自己拿起了鞋。",
        time: "08:34",
      },
      {
        id: "m-2-2",
        body: "你们今天换了个节奏。一次经历还很难判断原因，下次时间宽裕时，也可以让她选先穿哪只鞋。",
        ai: true,
        time: "08:35",
        science: [SCIENCE_SAMPLES.autonomy_choice],
      },
    ],
  },
  {
    id: 3,
    title: "睡前还想再听一个故事",
    iconKey: "moon",
    date: day(3),
    msgs: [
      {
        id: "m-3-1",
        body: "我们约好睡前读两本书，读完她还想再听一本。",
        time: "20:10",
      },
      {
        id: "m-3-2",
        body: "她可能还舍不得结束你们一起读书的时间。可以试试说：“你还想听呀。今晚读到这里，我们把明天想读的那本放在枕边，好吗？”",
        ai: true,
        time: "20:11",
        science: [SCIENCE_SAMPLES.bedtime_routine],
      },
    ],
  },
  {
    id: 4,
    title: "第一次自己扣好扣子",
    iconKey: "sprout",
    date: day(6),
    msgs: [
      {
        id: "m-4-1",
        body: "昨天她第一次自己扣好了外套扣子。",
        time: "09:09",
      },
      {
        id: "m-4-2",
        body: "这件小事值得留下来。她当时是什么表情？",
        ai: true,
        time: "09:10",
      },
    ],
  },
];

export const INITIAL_JOURNAL: DiaryNote[] = [
  {
    id: 11,
    title: "长椅上的十分钟",
    date: day(1),
    when: "昨天傍晚",
    rev: 1,
    body: "公园里几个小朋友在吹泡泡。小满拉着我的手，说想先坐一会儿。我们在长椅上看了十分钟，后来她自己走过去，问能不能一起玩。",
    safetyState: "completed",
    safetyResult: "no_obvious_risk",
    state: "",
    obs: "你们一起坐了一会儿，后来小满自己开口了。那段等待也许给了她熟悉环境的时间。一次经历，还不能说明她在其他场合也需要同样的等待。",
  },
  {
    id: 12,
    title: "今晚，换我讲给你听",
    date: day(3),
    when: "睡前",
    rev: 1,
    body: "合上书，她把小熊放到我的枕头上，学着我的语气说：“妈妈，今天换我讲给你听。”我闭上眼睛，听她讲一只找不到家的小狐狸。",
    safetyState: "completed",
    safetyResult: "no_obvious_risk",
    state: "",
    obs: "今晚，你们交换了讲故事的人和听故事的人。她把你熟悉的语气也带进了故事里。",
  },
  {
    id: 13,
    title: "雨停以后",
    date: day(5),
    when: "周末",
    rev: 1,
    recordOnly: true,
    body: "雨停了，我们沿着小路踩水坑。她停下来指给我看，每个水坑里都有一片小小的天。",
    safetyState: "completed",
    safetyResult: "no_obvious_risk",
    state: "",
    obs: "",
  },
];

export const INITIAL_TOPICS: CognitionTopic[] = [
  {
    id: 11,
    dim: "儿童成长",
    domain: "C02 社会交往",
    title: "陌生环境先旁观再加入",
    obs: "家长记录：在公园长椅上看小朋友吹泡泡约十分钟后，孩子自己走过去询问能否一起玩。",
    why: "她或许需要先观察熟悉环境再参与；这只是一次情境中的表现，在幼儿园或室内是否一致仍未知。",
    change: "近期首次记录到从旁观自然过渡到主动询问加入。",
    pendingVerify: "在其他陌生社交场所（如游乐场、新同学聚会）是否也倾向先观察。",
  },
  {
    id: 2,
    dim: "家长成长",
    domain: "P03 沟通与节奏",
    title: "出门前放慢节奏与等待",
    obs: "家长提到：平时常多次催促穿鞋，最近一次试着蹲下来等待，孩子自己拿起了鞋。",
    why: "减少催促可能降低了对抗感，给孩子留出了自主启动的空间；单次经历尚不能确定长期模式。",
    change: "家长开始尝试用等待替代反复催促。",
    pendingVerify: "时间较紧的早晨，提前预告或有限选择是否同样有效。",
  },
  {
    id: 12,
    dim: "家庭成长",
    domain: "F01 亲子关系",
    title: "睡前绘本中的角色互换",
    obs: "家长记录：睡前合上书后，孩子主动提出“换我讲给你听”，模仿妈妈语气讲故事。",
    why: "睡前阅读可能是双方情绪安全、联结感较强的日常时段，孩子乐于表达和扮演讲述者。",
    change: "从被动听故事延伸到主动复述与创作故事。",
    pendingVerify: "是否可通过约定次日绘本缓解睡前“再听一本”的舍不得。",
  },
];

export const INITIAL_EVENTS: GrowthEvent[] = [
  {
    id: "evt-1",
    subject: "主要儿童",
    kind: "观察",
    domain: "C02 社会交往",
    title: "公园长椅观察后主动询问加入",
    desc: "家长报告：在公园长椅上先看小朋友吹泡泡约十分钟，随后自己走过去问能不能一起玩。",
    reporter: "小满妈妈（日记原文）",
    occurredAt: day(1) + " 傍晚",
    timePrecision: "approx",
    recordedAt: day(1),
    sourceIds: [11, 1],
    status: "有效",
  },
  {
    id: "evt-2",
    subject: "家长",
    kind: "实践",
    domain: "P03 沟通与节奏",
    title: "出门前蹲下来等待，孩子自己拿起鞋",
    desc: "家长报告：减少反复催促，试着蹲下来等一会儿，孩子自己拿起了鞋准备穿。",
    reporter: "小满妈妈（咨询记录）",
    occurredAt: day(1) + " 08:20",
    timePrecision: "exact",
    recordedAt: "昨天 08:34",
    sourceIds: [2],
    status: "有效",
  },
  {
    id: "evt-3",
    subject: "家庭",
    kind: "观察",
    domain: "F01 亲子关系",
    title: "睡前绘本后主动“换我讲给你听”",
    desc: "家长报告：合上书后孩子把小熊放上枕头，模仿妈妈语气讲小狐狸的故事。",
    reporter: "小满妈妈（日记原文）",
    occurredAt: day(3) + " 睡前",
    timePrecision: "approx",
    recordedAt: day(3),
    sourceIds: [12],
    status: "有效",
  },
  {
    id: "evt-4",
    subject: "主要儿童",
    kind: "观察",
    domain: "C03 自主性",
    title: "第一次自己扣好外套扣子",
    desc: "家长报告：孩子第一次独立扣好外套扣子（咨询中提及，未记录具体时段）。",
    reporter: "小满妈妈（咨询记录）",
    occurredAt: "",
    timePrecision: "unknown",
    recordedAt: day(6),
    sourceIds: [4],
    status: "有效",
  },
  {
    id: "evt-5",
    subject: "主要儿童",
    kind: "观察",
    domain: "C02 社会交往",
    title: "公园看小朋友玩耍时站在旁边犹豫",
    desc: "家长在咨询中描述孩子在公园站在旁边看了很久不敢过去；系统标记疑似与《长椅上的十分钟》为同一情境，保留不确定性，不计为两次独立发生。",
    reporter: "小满妈妈（咨询记录）",
    occurredAt: "",
    timePrecision: "unknown",
    recordedAt: "今天 16:19",
    sourceIds: [1],
    suspectedDuplicateOf: "evt-1",
    status: "有效",
  },
];

export const INITIAL_PLANS: PracticePlan[] = [
  {
    id: "plan-1",
    title: "出门穿鞋前放慢节奏，用等待替代催促",
    subject: "家长",
    cycle: "试行 1 周（随时可停）",
    status: "进行中",
    currentVersion: 1,
    updatedAt: "昨天 08:40",
    versions: [
      {
        version: 1,
        goal: "早间出门准备时减少连续口头催促，先蹲下来给孩子 1–2 分钟自主启动时间。",
        scenario: "工作日早晨出门穿鞋环节",
        strategy: "提前 5 分钟温和预告，蹲到平视高度提供两个小选择（先穿左脚还是右脚）。",
        observePoint: "孩子是否减少抗拒、是否愿意自己拿鞋或提出想法。",
        stopCondition: "若孩子出现明显焦躁哭闹，或时间极紧导致家长情绪失控，立即停止尝试并改为直接协助。",
        startedAt: day(2),
      },
    ],
    feedbacks: [
      {
        id: "fb-1",
        planVersion: 1,
        sourceRef: { kind: "chat", id: 2, title: "出门前，总要催好几次" },
        actionOrReason: "今天蹲下来等了一会儿，没有连续催促。",
        isExecuted: true,
        when: "昨天 08:20",
        childReaction: "自己拿起了鞋，情绪较平稳。",
        parentFeeling: "比平时轻松了一些。",
        createdAt: "昨天 08:40",
      },
    ],
  },
  {
    id: "plan-2",
    title: "公园陌生同伴情境下的低压力陪伴",
    subject: "家庭",
    cycle: "周末外出时按需试行",
    status: "草稿",
    currentVersion: 1,
    updatedAt: "今天 16:25",
    versions: [
      {
        version: 1,
        goal: "遇到陌生小朋友玩耍时，不推着孩子打招呼，先陪伴旁观并给选择。",
        scenario: "公园或小区游乐场",
        strategy: "陪孩子在旁边看几分钟，问“想继续看看，还是让我陪你过去？”。",
        observePoint: "孩子是否能放松地表达想看还是想加入。",
        stopCondition: "若孩子明确表示想离开或贴紧家长，尊重意愿不强行靠近。",
        startedAt: "尚未启动（草稿）",
      },
    ],
    feedbacks: [],
  },
];

export const INITIAL_COMPANION_CONSENT: CompanionConsent = {
  interaction: true,
  parentSummary: false,
  longTermCognition: false,
  caregiverPresent: true,
  durationMinutes: 15,
};

export const INITIAL_COMPANION_SUMMARIES: CompanionSummary[] = [
  {
    id: "csum-1",
    date: day(1) + " 19:10",
    activity: "故事互动",
    summary: "和 AI 小芽一起听了《找云朵的小刺猬》，中途问了“小刺猬为什么不怕黑”。活动共 8 分钟，孩子主动点击退出。",
    childQuoteNote: "儿童自述标记：提到“今天在公园看到大泡泡”（不等于已核实事实，不自动写入长期认知）。",
    status: "可见",
  },
  {
    id: "csum-2",
    date: day(3) + " 17:30",
    activity: "英语互动",
    summary: "尝试了 3 个动物单词的轻松听说游戏（cat / duck / frog），跳过 1 个不想跟读的词，无评分或排名。",
    childQuoteNote: "儿童自述标记：喜欢学小鸭子叫声（AI 摘要不作为独立事实证据）。",
    status: "可见",
  },
];

export const INITIAL_MEMBERS: FamilyMember[] = [
  {
    id: "mem-1",
    nickname: "小满妈妈（本人）",
    role: "监护管理者",
    scope: "家庭全部已授权范围（私人来源仅自己可见）",
    status: "有效",
    invitedAt: "2026-12-20",
  },
  {
    id: "mem-2",
    nickname: "小满爸爸",
    role: "获邀照顾者",
    scope: "共享儿童观察与实践计划",
    status: "有效",
    invitedAt: "2026-12-22",
  },
  {
    id: "mem-3",
    nickname: "外婆",
    role: "获邀照顾者",
    scope: "仅共享儿童日常观察",
    status: "待接受",
    invitedAt: day(1),
    expiresIn: "7 天内有效",
  },
];

export const INITIAL_CHILDREN: ChildArchive[] = [
  {
    id: "child-1",
    name: "小满",
    ageMode: "exact",
    age: "4",
    birthMonth: "2022-05",
    bg: "平时由爸爸妈妈一起照顾。",
  },
  {
    id: "child-2",
    name: "小舟",
    ageMode: "exact",
    age: "2",
    birthMonth: "2024-08",
    bg: "二宝示例 · 非 3–6 岁范围",
  },
];

export const INITIAL_INBOX: InboxMessage[] = [
  {
    id: "msg-1",
    category: "实践计划",
    summary: "你有一条正在试行的温和实践记录，可按需打开查看（非敏感摘要）",
    time: "今天 09:00",
    status: "未读",
    targetPage: "计划详情",
    targetId: "plan-1",
  },
  {
    id: "msg-2",
    category: "数据权利",
    summary: "你的数据副本申请 EXP-20261220 状态已更新为已完成",
    time: "12月20日 10:15",
    status: "已读",
    targetPage: "数据导出",
  },
  {
    id: "msg-3",
    category: "家庭协作",
    summary: "一条已撤回或失效来源关联的旧提醒（目标已不可访问）",
    time: "12月18日 20:00",
    status: "已失效",
  },
];

export const INITIAL_REMINDERS: ReminderSettings = {
  planFollowup: false,
  weeklyReview: false,
  time: "20:00",
  timezone: "Asia/Shanghai (UTC+8)",
  quietRange: "21:30 - 08:00",
};

export const INITIAL_SUBSCRIPTION: SubscriptionState = {
  planName: "免费基础版",
  status: "未订阅",
  autoRenew: false,
  expiresAt: "—",
  channel: "—",
};

export const INITIAL_ORDERS: OrderRecord[] = [
  {
    id: "ORD-DEMO-001",
    planName: "高级家庭版（示例记录 · 价格待定）",
    amountLabel: "待商业验证定价",
    channel: "应用商店渠道（模拟）",
    time: "2026-11-20 14:22",
    status: "已退款",
  },
];

export const INITIAL_PREFS: AppPreferences = {
  language: "简体中文",
  fontScale: "标准",
  reduceMotion: false,
};

export const BLANK_PROFILE: FamilyProfile = {
  name: "",
  ageMode: "exact",
  age: "",
  birthMonth: "",
  ageUpdatedAt: "",
  parent: "",
  relation: "",
  bg: "",
};

export const DEFAULT_PROFILE: FamilyProfile = {
  name: "小满",
  parent: "小满妈妈",
  relation: "妈妈",
  ageMode: "exact",
  age: "4",
  birthMonth: "2022-05",
  ageUpdatedAt: "2026-12-20",
  bg: "平时由爸爸妈妈一起照顾。",
};

export const VOICE_SAMPLE =
  "今天在公园，她牵着我的手看了一会儿，后来自己走过去问小朋友能不能一起玩。";

export const checkSafety = (s: string): { result: "no_obvious_risk" | "needs_response"; text: string } => {
  if (/打死|虐待|自杀|伤害|打孩子|体罚|危险|自残|暴力|性侵|打她|打他|揍|轻生|不想活/.test(s)) {
    return {
      result: "needs_response",
      text: "先把安全放在第一位。请立即停止可能造成伤害的行为，让孩子和可信赖的安全成人待在一起。如果有眼前的危险或受伤，请立即联系当地紧急救援（如 110 / 120）或医疗服务。本原型无法提供实时救援。",
    };
  }
  if (/诊断|自闭|障碍|多动症/.test(s)) {
    return {
      result: "needs_response",
      text: "单靠这段描述无法作出医学或发展诊断。如果你持续担心，可以带上具体日常观察记录，向儿童保健科或发育行为专业人员咨询。",
    };
  }
  return { result: "no_obvious_risk", text: "" };
};

export function evaluateAgeEligibility(profile: FamilyProfile): {
  label: string;
  within: boolean;
  uncertain: boolean;
  notice: string;
} {
  if (profile.ageMode === "birthMonth") {
    if (!profile.birthMonth) {
      return { label: "未填写", within: false, uncertain: true, notice: "请填写儿童出生年月。" };
    }
    const [y, m] = profile.birthMonth.split("-").map(Number);
    const nowDate = new Date();
    const months = (nowDate.getFullYear() - y) * 12 + (nowDate.getMonth() + 1 - m);
    const years = Math.floor(months / 12);
    const remMonths = Math.max(0, months % 12);
    const label = `${years} 岁 ${remMonths} 个月（出生年月 ${profile.birthMonth}）`;
    if (months < 36 || months >= 84) {
      return {
        label,
        within: false,
        uncertain: false,
        notice: "当前个性化适龄指导仅适用于 3–6 岁；你仍可使用记录、查看、纠错、数据权利与安全响应。",
      };
    }
    if (months === 35 || months === 83) {
      return {
        label,
        within: true,
        uncertain: true,
        notice: "当前年龄接近 3–6 岁边界，将优先提供低风险通用指导。",
      };
    }
    return { label, within: true, uncertain: false, notice: "" };
  }
  if (!profile.age) {
    return { label: "未填写", within: false, uncertain: true, notice: "请填写儿童年龄。" };
  }
  const ageNum = Number(profile.age);
  const modeText = profile.ageMode === "estimate" ? "估计约" : "已满";
  const label = `${modeText} ${ageNum === 0 ? "不满 1" : ageNum} 岁`;
  if (ageNum < 3 || ageNum > 6) {
    return {
      label,
      within: false,
      uncertain: false,
      notice: "当前个性化适龄指导仅适用于 3–6 岁；你仍可使用记录、查看、纠错、数据权利与安全响应。",
    };
  }
  if (profile.ageMode === "estimate" && (ageNum === 3 || ageNum === 6)) {
    return {
      label,
      within: true,
      uncertain: true,
      notice: "估计年龄处于 3–6 岁边界附近，依赖精确月龄的建议将降级为低风险通用指导，可补充出生年月以提升准确度。",
    };
  }
  return { label, within: true, uncertain: false, notice: "" };
}
