export type AgeMode = "exact" | "estimate" | "birthMonth";

export interface ChildProfile {
  id: string;
  name: string;
  ageMode: AgeMode;
  age: string; // integer years when exact/estimate
  birthMonth: string; // YYYY-MM when birthMonth
  ageUpdatedAt: string;
  relation: string;
  bg: string;
}

export interface FamilyProfile {
  parent: string;
  relation: string;
  name: string;
  ageMode: AgeMode;
  age: string;
  birthMonth: string;
  ageUpdatedAt: string;
  bg: string;
}

export interface ScienceCitation {
  id: string;
  title: string;
  source: string;
  ageRange: string;
  excerpt: string;
  limit: string;
}

export interface ChatMessage {
  id: string;
  body: string;
  ai?: boolean;
  time: string;
  src?: number | null;
  science?: ScienceCitation[];
  feedback?: string;
  invalidated?: boolean;
  cancelled?: boolean;
}

export interface ChatThread {
  id: number | string;
  title: string;
  iconKey: string;
  date: string;
  ref?: number | null;
  pending?: boolean;
  state?: "" | "正在整理回应…" | "回应未完成" | "已取消生成";
  msgs: ChatMessage[];
}

export type SafetyState = "pending" | "completed" | "failed";
export type SafetyResult = "unknown" | "no_obvious_risk" | "needs_response";

export interface DiaryNote {
  id: number;
  title: string;
  date: string;
  when: string;
  body: string;
  rev: number;
  edited?: boolean;
  recordOnly?: boolean;
  safetyState: SafetyState;
  safetyResult: SafetyResult;
  safetyText?: string;
  state: "" | "待分析" | "分析中" | "失败";
  obs: string;
}

export type CorrectionKind =
  | "补充观察"
  | "事实更正"
  | "解释更正"
  | "来源撤回";

export interface CognitionCorrection {
  kind: CorrectionKind;
  body: string;
  time: string;
  status: "已生效" | "需澄清";
}

export interface CognitionTopic {
  id: number; // linked source id (note or chat)
  dim: "儿童成长" | "家长成长" | "家庭成长";
  domain: string;
  title: string;
  obs: string;
  why: string;
  change: string;
  pendingVerify: string;
  extraObs?: { body: string; time: string }[];
}

export interface DataExportRequest {
  id: string;
  scope: string;
  format: string;
  time: string;
  status: "已提交" | "处理中" | "已完成" | "失败";
}

export interface FeedbackReport {
  id: string;
  category: string;
  body: string;
  target?: string;
  time: string;
  status: "已提交";
}

export type TimePrecision = "exact" | "approx" | "unknown";

export interface GrowthEvent {
  id: string;
  subject: "主要儿童" | "家长" | "家庭";
  kind: "观察" | "实践" | "反馈";
  domain: string;
  title: string;
  desc: string;
  reporter: string;
  occurredAt: string; // display text, empty when unknown
  timePrecision: TimePrecision;
  recordedAt: string;
  sourceIds: number[]; // linked note/chat ids
  suspectedDuplicateOf?: string;
  status: "有效" | "已纠正" | "已撤回";
  extraObs?: { subject: "主要儿童" | "家长" | "家庭"; when: string; body: string; time: string }[];
}

export type PlanStatus = "草稿" | "进行中" | "已暂停" | "已完成" | "已终止";

export interface PlanVersion {
  version: number;
  goal: string;
  scenario: string;
  strategy: string;
  observePoint: string;
  stopCondition: string;
  reason?: string;
  startedAt: string;
  endedAt?: string;
}

export interface PlanFeedback {
  id: string;
  planVersion: number | null; // null = 时间未知未关联版本
  sourceRef?: { kind: "diary" | "chat" | "independent"; id?: number; title: string };
  actionOrReason: string;
  isExecuted: boolean;
  when: string;
  childReaction?: string;
  parentFeeling?: string;
  adverseEffect?: string;
  duringPause?: boolean;
  createdAt: string;
}

export interface PracticePlan {
  id: string;
  title: string;
  subject: "主要儿童" | "家长" | "家庭";
  cycle?: string;
  status: PlanStatus;
  currentVersion: number;
  versions: PlanVersion[];
  feedbacks: PlanFeedback[];
  updatedAt: string;
}

export type CompanionActivity = "自由对话" | "故事互动" | "英语互动" | "百科问答" | "互动游戏";
export type CompanionSessionState =
  | "待儿童同意"
  | "互动中"
  | "暂停"
  | "安全中止"
  | "已结束";

export interface CompanionConsent {
  interaction: boolean; // 互动处理授权
  parentSummary: boolean; // 家长可见摘要（默认关闭）
  longTermCognition: boolean; // 长期认知使用（默认关闭）
  caregiverPresent: boolean; // 家长在旁照护确认
  durationMinutes: number; // 单次时长候选
}

export interface CompanionSummary {
  id: string;
  date: string;
  activity: CompanionActivity;
  summary: string;
  childQuoteNote: string;
  status: "可见" | "已撤回";
}

export type MemberStatus = "有效" | "待接受" | "已撤销" | "监护争议冻结" | "已取消";

export interface FamilyMember {
  id: string;
  nickname: string;
  role: "监护管理者" | "获邀照顾者";
  scope: string;
  status: MemberStatus;
  invitedAt: string;
  expiresIn?: string;
}

export interface ChildArchive {
  id: string;
  name: string;
  ageMode: AgeMode;
  age: string;
  birthMonth: string;
  bg: string;
}

export interface InboxMessage {
  id: string;
  category: string;
  summary: string;
  time: string;
  status: "未读" | "已读" | "已失效";
  targetPage?: string;
  targetId?: any;
}

export interface ReminderSettings {
  planFollowup: boolean; // 默认关闭
  weeklyReview: boolean; // 默认关闭
  time: string;
  timezone: string;
  quietRange: string;
}

export interface SubscriptionState {
  planName: string;
  status: "未订阅" | "生效中" | "已到期";
  autoRenew: boolean;
  expiresAt: string;
  channel: string;
}

export interface OrderRecord {
  id: string;
  planName: string;
  amountLabel: string;
  channel: string;
  time: string;
  status: "已确认" | "待核对" | "已退款";
}

export interface AppPreferences {
  language: "简体中文";
  fontScale: "标准" | "较大";
  reduceMotion: boolean;
}





