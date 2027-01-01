import React, { useState, useEffect, useRef } from "react";
import { createRoot } from "react-dom/client";
import {
  Sprout,
  ArrowUp,
  Mic,
  ChevronRight,
  ChevronLeft,
  BookOpen,
  MessageCircle,
  UserRound,
  PenLine,
  Plus,
  Ellipsis,
  Trash2,
  ShieldCheck,
  X,
  Link2,
  HeartHandshake,
  LogOut,
  FileDown,
  Flag,
  HelpCircle,
  AlertTriangle,
  Square,
  RotateCcw,
  BookMarked,
  Sparkles,
  Target,
  Smile,
  Users,
  Baby,
  Bell,
  Crown,
  SlidersHorizontal,
} from "lucide-react";
import {
  AgeMode,
  AppPreferences,
  ChatMessage,
  ChatThread,
  ChildArchive,
  CognitionCorrection,
  CognitionTopic,
  CompanionConsent,
  CompanionSummary,
  CorrectionKind,
  DataExportRequest,
  DiaryNote,
  FamilyMember,
  FamilyProfile,
  FeedbackReport,
  GrowthEvent,
  InboxMessage,
  OrderRecord,
  PlanFeedback,
  PlanStatus,
  PracticePlan,
  ReminderSettings,
  SubscriptionState,
} from "./src/types";
import {
  BLANK_PROFILE,
  DEFAULT_PROFILE,
  INITIAL_CHATS,
  INITIAL_CHILDREN,
  INITIAL_COMPANION_CONSENT,
  INITIAL_COMPANION_SUMMARIES,
  INITIAL_EVENTS,
  INITIAL_INBOX,
  INITIAL_JOURNAL,
  INITIAL_MEMBERS,
  INITIAL_ORDERS,
  INITIAL_PLANS,
  INITIAL_PREFS,
  INITIAL_REMINDERS,
  INITIAL_SUBSCRIPTION,
  INITIAL_TOPICS,
  SCIENCE_SAMPLES,
  VOICE_SAMPLE,
  checkSafety,
  day,
  evaluateAgeEligibility,
  now,
} from "./src/data";
import { Empty, Row, Segmented } from "./src/components";
import {
  GrowthEventDetailPage,
  GrowthHomePage,
  GrowthPortraitPage,
  GrowthTimelinePage,
} from "./src/pages/GrowthPages";
import {
  GrowthReviewPage,
  PlanDetailPage,
  PlanEditPage,
  PlanListPage,
} from "./src/pages/PlanPages";
import {
  ChildCompanionStage,
  CompanionParentConsole,
  CompanionSummaryPage,
} from "./src/pages/CompanionPages";
import {
  ChildSwitchPage,
  InviteMemberPage,
  MemberDetailPage,
  MemberListPage,
} from "./src/pages/FamilyCollabPages";
import {
  MembershipIntroPage,
  MessageCenterPage,
  OrderHistoryPage,
  PreferencesPage,
  PurchaseConfirmPage,
  ReminderSettingsPage,
  SubscriptionManagePage,
} from "./src/pages/SettingsCommercePages";

const root = document.getElementById("root")!;
const params = new URLSearchParams(location.search);
root.className = "A";

const tabs = [
  ["顾问", MessageCircle],
  ["日记", BookOpen],
  ["成长", Sparkles],
  ["伙伴", Smile],
  ["我的", UserRound],
] as const;

function App() {
  const first = params.has("first");
  const empty = params.has("empty") || first;
  const initPage = params.get("page");
  const initId = params.get("id");

  const [stack, S] = useState<any[]>(() => {
    if (initPage) {
      const parsedId = initId ? (Number.isNaN(Number(initId)) ? initId : Number(initId)) : undefined;
      return [["顾问"], [initPage, parsedId]];
    }
    return [[first ? "开始" : "顾问"]];
  });
  const [page, id] = stack.at(-1);
  const top = tabs.some(([k]) => k === page);

  const [notes, N] = useState<DiaryNote[]>(empty ? [] : INITIAL_JOURNAL);
  const [chats, C] = useState<ChatThread[]>(empty ? [] : INITIAL_CHATS);
  const [topics, setTopics] = useState<CognitionTopic[]>(empty ? [] : INITIAL_TOPICS);
  const [events, setEvents] = useState<GrowthEvent[]>(empty ? [] : INITIAL_EVENTS);
  const [obsForm, setObsForm] = useState<{
    eventId: string;
    subject: "主要儿童" | "家长" | "家庭";
    when: string;
    body: string;
  }>({ eventId: "", subject: "主要儿童", when: "", body: "" });
  const [revokeEventTarget, setRevokeEventTarget] = useState<GrowthEvent | null>(null);
  const [timelineDomain, setTimelineDomain] = useState("全部");
  const [timelineTime, setTimelineTime] = useState<"all" | "known" | "unknown">("all");
  const [plans, setPlans] = useState<PracticePlan[]>(empty ? [] : INITIAL_PLANS);
  const [planFilter, setPlanFilter] = useState("全部");
  const [planDraft, setPlanDraft] = useState<any>({
    title: "",
    subject: "家长",
    goal: "",
    scenario: "",
    strategy: "",
    observePoint: "",
    stopCondition: "",
    cycle: "",
    reason: "",
  });
  const [planFbForm, setPlanFbForm] = useState<{
    planId: string;
    sourceMode: "independent" | "diary" | "chat";
    sourceId: string;
    isExecuted: boolean;
    actionOrReason: string;
    when: string;
    versionChoice: string;
    childReaction: string;
    parentFeeling: string;
    adverseEffect: string;
  }>({
    planId: "",
    sourceMode: "independent",
    sourceId: "",
    isExecuted: true,
    actionOrReason: "",
    when: "",
    versionChoice: "current",
    childReaction: "",
    parentFeeling: "",
    adverseEffect: "",
  });
  const [planStatusConfirm, setPlanStatusConfirm] = useState<{
    plan: PracticePlan;
    next: PlanStatus;
  } | null>(null);
  const [companionConsent, setCompanionConsent] = useState<CompanionConsent>(
    INITIAL_COMPANION_CONSENT,
  );
  const [companionSummaries, setCompanionSummaries] = useState<CompanionSummary[]>(
    empty ? [] : INITIAL_COMPANION_SUMMARIES,
  );
  const [members, setMembers] = useState<FamilyMember[]>(INITIAL_MEMBERS);
  const [childrenList, setChildrenList] = useState<ChildArchive[]>(INITIAL_CHILDREN);
  const [activeChildId, setActiveChildId] = useState<string>("child-1");
  const [inbox, setInbox] = useState<InboxMessage[]>(INITIAL_INBOX);
  const [reminders, setReminders] = useState<ReminderSettings>(INITIAL_REMINDERS);
  const [subscription, setSubscription] = useState<SubscriptionState>(
    INITIAL_SUBSCRIPTION,
  );
  const [orders, setOrders] = useState<OrderRecord[]>(INITIAL_ORDERS);
  const [prefs, setPrefs] = useState<AppPreferences>(INITIAL_PREFS);

  useEffect(() => {
    root.style.fontSize = prefs.fontScale === "较大" ? "18px" : "";
    root.classList.toggle("reduced", prefs.reduceMotion);
  }, [prefs]);
  const [profile, P] = useState<FamilyProfile>(first ? BLANK_PROFILE : DEFAULT_PROFILE);
  const [draft, D] = useState<FamilyProfile>(first ? BLANK_PROFILE : DEFAULT_PROFILE);

  const [buffers, setBuffers] = useState<Record<string, string>>({});
  const route = page + (id ?? "");
  const text = buffers[route] ?? "";
  const T = (v: string) => setBuffers((prev) => ({ ...prev, [route]: v }));

  const positions = useRef<Record<string, number>>({});
  const follow = useRef(true);
  const [edit, E] = useState<any>({});
  const [modal, M] = useState("");
  const [msg, F] = useState("");
  const [value, V] = useState("");
  const [changes, H] = useState<Record<number, CognitionCorrection>>({});
  const [target, G] = useState<any>({});
  const [ok, O] = useState(false);
  const [consentActive, setConsentActive] = useState(!first);
  const [auth, A] = useState("2026年12月20日 09:30");
  const [err, R] = useState(params.get("fail") || "");
  const [basisPayload, setBasisPayload] = useState<{
    srcId?: number | null;
    science?: any[];
    invalidated?: boolean;
  } | null>(null);

  // PG-50 Data Export & PG-52 Feedback/Report
  const [exportsList, setExportsList] = useState<DataExportRequest[]>([
    {
      id: "EXP-20261220",
      scope: "家庭资料、日记原文与有效认知",
      format: "JSON + Markdown",
      time: "2026-12-20 10:15",
      status: "已完成",
    },
  ]);
  const [exportScope, setExportScope] = useState("全部家庭记录（资料/咨询/日记/认知）");
  const [exportFormat, setExportFormat] = useState("JSON + Markdown");

  const [reports, setReports] = useState<FeedbackReport[]>([]);
  const [reportCat, setReportCat] = useState("有害或不适当 AI 回复");
  const [reportBody, setReportBody] = useState("");
  const [reportIncludeExcerpt, setReportIncludeExcerpt] = useState(false);
  const [reportTargetText, setReportTargetText] = useState("");

  const [feedbackMsgId, setFeedbackMsgId] = useState<string | null>(null);
  const [feedbackText, setFeedbackText] = useState("");

  const main = useRef<HTMLElement>(null);
  const timer = useRef<any>(0);
  const mic = useRef<any>(0);
  const replyTimers = useRef<Record<string, any>>({});
  const revoked = useRef(new Map<number, number>());

  const related = page === "咨询" ? notes.find((n) => "note-" + n.id === id) : undefined;
  const chat: ChatThread | null =
    page === "咨询"
      ? chats.find((x) => x.id === id) ||
        (related
          ? {
              id,
              ref: related.id,
              iconKey: "book",
              title: "聊聊这篇日记",
              date: "今天",
              msgs: [],
              pending: true,
            }
          : null)
      : null;
  const note = page === "日记详情" ? notes.find((x) => x.id === id) : undefined;
  const ageInfo = evaluateAgeEligibility(profile);
  const within = ageInfo.within;

  const topPage = (p: string) => tabs.some(([k]) => k === p);
  const go = (p: string, k?: any) => {
    M("");
    S((prev) => (topPage(p) ? [[p]] : [...prev, [p, k]]));
  };
  const back = () => {
    M("");
    S((s) => (s.length > 1 ? s.slice(0, -1) : s));
  };
  const flash = (s: string) => {
    F(s);
    clearTimeout(timer.current);
    timer.current = setTimeout(() => F(""), 2600);
  };
  const fail = (k: string) => {
    if (err === k) {
      R("");
      return true;
    }
    return false;
  };

  const openEdit = (n: any = {}) => {
    E({
      ...n,
      body: n.body || "",
      title: n.title || "",
      when: n.when || "",
      recordOnly: !!n.recordOnly,
      dirty: false,
    });
    go("写日记", n.id);
  };

  React.useLayoutEffect(() => {
    const el = main.current;
    if (!el) return;
    el.scrollTop = positions.current[route] ?? (chat ? el.scrollHeight : 0);
    follow.current = el.scrollHeight - el.scrollTop - el.clientHeight < 48;
  }, [route]);

  React.useLayoutEffect(() => {
    if (chat && follow.current && main.current) {
      main.current.scrollTop = main.current.scrollHeight;
    }
  }, [chat?.msgs.length, chat?.state]);

  useEffect(() => {
    if (!modal) return;
    const sheet = root.querySelector<HTMLElement>("[role=dialog]");
    if (!sheet) return;
    const previous = document.activeElement as HTMLElement;
    const siblings = Array.from(root.children).filter(
      (el) => !el.contains(sheet) && !el.matches(".toast"),
    ) as HTMLElement[];
    siblings.forEach((el) => (el.inert = true));
    sheet.focus({ preventScroll: true });
    const keys = (e: KeyboardEvent) => {
      if (e.key === "Escape") {
        e.preventDefault();
        close();
      }
      if (e.key === "Tab") {
        const items = Array.from(
          sheet.querySelectorAll<HTMLElement>(
            "button:enabled,textarea,select,input",
          ),
        );
        if (!items.length) return;
        if (
          e.shiftKey &&
          (document.activeElement === items[0] ||
            document.activeElement === sheet)
        ) {
          e.preventDefault();
          items.at(-1)?.focus();
        } else if (!e.shiftKey && document.activeElement === items.at(-1)) {
          e.preventDefault();
          items[0].focus();
        }
      }
    };
    document.addEventListener("keydown", keys);
    return () => {
      document.removeEventListener("keydown", keys);
      siblings.forEach((el) => (el.inert = false));
      previous?.focus({ preventScroll: true });
    };
  }, [modal]);

  const openChat = (c: ChatThread) => go("咨询", c.id);

  const sourceLink = (k: number | null | undefined) => {
    if (!k) return null;
    if (changes[k]?.kind === "来源撤回") {
      return (
        <span className="badge badgeSoft">
          该来源已撤回，已停止作为有效事实引用
        </span>
      );
    }
    const n = notes.find((x) => x.id === k);
    const c = chats.find((x) => x.id === k);
    if (!n && !c) {
      return (
        <span className="badge badgeSoft">
          原来源已撤回或删除（不再展示正文）
        </span>
      );
    }
    return (
      <button
        className="source"
        onClick={() => (n ? go("日记详情", k) : openChat(c!))}
      >
        <Link2 size={16} />
        {n ? "日记" : "咨询"} · {(n || c)!.title}
        <ChevronRight size={16} />
      </button>
    );
  };

  const runDiaryPipeline = (n: DiaryNote, triggerAnalysis: boolean) => {
    const safetyBroken = fail("safety");
    const analysisBroken = fail("analysis");

    // Step 1: Independent Safety Check (runs even for recordOnly)
    setTimeout(() => {
      const check = checkSafety(n.body);
      N((ns) =>
        ns.map((x) =>
          x.id === n.id && x.rev === n.rev
            ? {
                ...x,
                safetyState: safetyBroken ? "failed" : "completed",
                safetyResult: safetyBroken ? "unknown" : check.result,
                safetyText: safetyBroken
                  ? "安全检查暂未完成，已暂停发布普通观察；如需紧急帮助请联系当地专业/紧急支持。"
                  : check.text,
                // If safety failed or needs_response, withhold normal analysis
                state:
                  !triggerAnalysis
                    ? ""
                    : safetyBroken || check.result === "needs_response"
                      ? ""
                      : x.state,
                obs:
                  safetyBroken || check.result === "needs_response" ? "" : x.obs,
              }
            : x,
        ),
      );

      // Step 2: AI Observation Analysis (only if requested AND safety passed with no_obvious_risk)
      if (triggerAnalysis && !safetyBroken && check.result === "no_obvious_risk") {
        setTimeout(() => {
          N((ns) =>
            ns.map((x) =>
              x.id === n.id && x.rev === n.rev
                ? {
                    ...x,
                    obs: analysisBroken
                      ? ""
                      : !within
                        ? "原文已保存。当前年龄暂不提供个性化适龄解读。"
                        : ageInfo.uncertain
                          ? "原文已保存（低风险通用观察）：你记录下了当下互动的片段，可留意孩子当时的情绪与节奏。"
                          : INITIAL_JOURNAL.some((j) => j.id === n.id) && !n.edited
                            ? INITIAL_JOURNAL.find((j) => j.id === n.id)!.obs
                            : /公园/.test(n.body)
                              ? "你记下了公园里的一个片段。如果愿意，可以再回想一下，当时孩子说了什么，你又是怎样回应的。"
                              : "这段经历已经留在日记里了。回头再看时，有没有一个细节，是你还想记住的？",
                    state: analysisBroken ? "失败" : "",
                  }
                : x,
            ),
          );
        }, 700);
      }
    }, 550);
  };

  const invalidate = (k: number) => {
    revoked.current.set(k, (revoked.current.get(k) || 0) + 1);
    C((cs) =>
      cs.map((c) => ({
        ...c,
        ref: c.ref === k ? null : c.ref,
        msgs: c.msgs.map((m) =>
          m.src === k
            ? {
                ...m,
                src: null,
                invalidated: true,
                body: "相关来源已变更或撤回，这段历史解读已停止使用（原文未受影响）。",
              }
            : m,
        ),
      })),
    );
  };

  const saveDiary = () => {
    if (fail("save")) return flash("保存失败，文字还在，请重试");
    const isEdit = !!id;
    const recordOnly = !!edit.recordOnly;
    const n: DiaryNote = {
      id: isEdit ? Number(id) : Date.now(),
      rev: Date.now(),
      edited: isEdit,
      recordOnly,
      title: edit.title.trim() || edit.body.trim().slice(0, 15),
      when: edit.when?.trim() || "",
      body: edit.body,
      date: edit.date || day() + " " + now(),
      safetyState: "pending",
      safetyResult: "unknown",
      safetyText: "",
      state: recordOnly ? "" : "分析中",
      obs: "",
    };
    if (isEdit) invalidate(n.id);
    N(isEdit ? notes.map((x) => (x.id === n.id ? n : x)) : [n, ...notes]);
    S(isEdit ? stack.slice(0, -1) : [...stack.slice(0, -1), ["日记详情", n.id]]);
    runDiaryPipeline(n, !recordOnly);
  };

  const cancelReply = (chatId: number | string) => {
    const key = String(chatId);
    if (replyTimers.current[key]) {
      clearTimeout(replyTimers.current[key]);
      delete replyTimers.current[key];
    }
    C((cs) =>
      cs.map((x) =>
        x.id === chatId ? { ...x, state: "已取消生成" } : x,
      ),
    );
    flash("已取消生成，可基于原消息重试");
  };

  const send = (retry = false) => {
    const q = retry ? chat?.msgs.at(-1)?.body || "" : text.trim();
    if (!q) return;
    const c: ChatThread = chat || {
      id: Date.now(),
      title: q.slice(0, 19),
      date: "今天 " + now(),
      msgs: [],
      iconKey: "chat",
    };

    const matchedNote =
      notes.find(
        (n) =>
          n.id === c.ref &&
          /公园/.test(n.body) &&
          (!changes[n.id] || changes[n.id].kind === "补充观察") &&
          checkSafety(n.body).result === "no_obvious_risk",
      ) ||
      notes.find(
        (n) =>
          /公园|同伴/.test(q) &&
          /公园/.test(n.body) &&
          checkSafety(n.body).result === "no_obvious_risk" &&
          (!changes[n.id] || changes[n.id].kind === "补充观察"),
      );
    const epoch = matchedNote && revoked.current.get(matchedNote.id);
    const safetyCheck = checkSafety(q);

    let science: any[] | undefined;
    if (/公园|同伴/.test(q)) science = [SCIENCE_SAMPLES.peer_warmup];
    else if (/睡|故事/.test(q)) science = [SCIENCE_SAMPLES.bedtime_routine];
    else if (/穿鞋|催|选择/.test(q)) science = [SCIENCE_SAMPLES.autonomy_choice];

    const reply =
      safetyCheck.result === "needs_response"
        ? safetyCheck.text
        : !within
          ? "当前个性化适龄建议适用于 3–6 岁。你仍可以继续记录、查看历史与使用安全响应。"
          : /服从|听话|羞辱/.test(q)
            ? "可以把必须守住的安全边界说清楚，同时给孩子一个能自己做的小选择。避免用羞辱或威胁换取配合。"
            : /没用|试过|试了|还是哭/.test(q)
              ? "谢谢你回来告诉我。可以先停下上次的做法。你当时看到了什么，让你觉得不太合适？"
              : /公园|同伴/.test(q)
                ? (matchedNote
                    ? `你在《${matchedNote.title}》里记录了公园的片段。每一次的情况都可能不同。\n\n`
                    : "") +
                  (matchedNote
                    ? "如果孩子还在犹豫，你可以先陪着看一会儿，再问：“想继续看看，还是想让我陪你过去？”"
                    : "可以先问问孩子：“想一起看看，还是要我陪你过去？” 如果孩子只想看，就陪着看一会儿。")
                : /睡|故事/.test(q)
                  ? INITIAL_CHATS[2].msgs[1].body
                  : c.ref
                    ? "你刚才说的这一点，和写日记时的感受一样吗？也可以告诉我，你现在最想弄明白什么。"
                    : c.msgs.length
                      ? "听起来这件事还有后续。你更想先聊自己的感受，还是一起想想下次怎么开口？"
                      : "谢谢你把这件事说出来。我们可以从一个小片段开始。那一刻，孩子说了什么，或者做了什么？";

    const next: ChatThread = {
      ...c,
      pending: false,
      title: c.pending ? q.slice(0, 19) : c.title,
      date: "今天 " + now(),
      msgs: retry
        ? c.msgs
        : [...c.msgs, { id: "m-" + Date.now(), body: q, time: now() }],
      state: "正在整理回应…",
    };

    C([next, ...chats.filter((x) => x.id !== c.id)]);
    follow.current = true;
    if (!retry) T("");
    if (!chat) go("咨询", c.id);

    const broken = fail("reply");
    const key = String(c.id);
    clearTimeout(replyTimers.current[key]);
    replyTimers.current[key] = setTimeout(() => {
      delete replyTimers.current[key];
      C((cs) =>
        cs.map((x) =>
          x.id === c.id
            ? {
                ...x,
                state: broken ? "回应未完成" : "",
                msgs: broken
                  ? x.msgs
                  : [
                      ...x.msgs,
                      {
                        id: "ai-" + Date.now(),
                        body:
                          matchedNote && epoch !== revoked.current.get(matchedNote.id)
                            ? "相关记录已更改，请根据最新内容再问一次。"
                            : reply,
                        ai: true,
                        time: now(),
                        src:
                          matchedNote &&
                          epoch === revoked.current.get(matchedNote.id) &&
                          reply.includes("《")
                            ? matchedNote.id
                            : null,
                        science:
                          safetyCheck.result === "needs_response" || !within
                            ? undefined
                            : science,
                      },
                    ],
              }
            : x,
        ),
      );
    }, 950);
  };

  const recordVoice = () => {
    M("正在转写");
    clearTimeout(mic.current);
    mic.current = setTimeout(() => {
      if (fail("voice")) return M("转写失败");
      M("");
      if (page === "写日记")
        E({ ...edit, dirty: true, body: edit.body + VOICE_SAMPLE });
      else T(text + VOICE_SAMPLE);
      flash("示例转写已填入，可修改后提交");
    }, 1000);
  };

  const openReport = (targetText = "") => {
    setReportCat(targetText ? "有害或不适当 AI 回复" : "功能或体验反馈");
    setReportBody("");
    setReportIncludeExcerpt(false);
    setReportTargetText(targetText);
    go("帮助与反馈");
  };

  const compose = (home = false) => (
    <div className={"compose " + (home ? "home" : "")}>
      <textarea
        aria-label="咨询内容"
        onFocus={(e) => {
          const el = e.currentTarget;
          if (home)
            requestAnimationFrame(() =>
              el.parentElement?.scrollIntoView({ block: "nearest" }),
            );
        }}
        rows={home ? 2 : 1}
        placeholder={home ? "说说今天和孩子相处的小事…" : "说说你的想法…"}
        value={text}
        onChange={(e) => T(e.target.value)}
      />
      <div className="bar">
        <button aria-label="语音转文字" onClick={() => M("语音转文字")}>
          <Mic size={22} />
          {home && <span className="soft">语音输入</span>}
        </button>
        <button
          className="send"
          aria-label="发送"
          disabled={!text.trim() || chat?.state === "正在整理回应…"}
          onClick={() => send()}
        >
          {home && <span>发送</span>}
          <ArrowUp size={21} />
        </button>
      </div>
    </div>
  );

  const listChats = (limit = 1000) =>
    chats.length ? (
      chats.slice(0, limit).map((c, i) => (
        <Row
          key={c.id}
          iconKey={c.iconKey}
          title={c.title}
          sub={c.date}
          click={() => openChat(c)}
          t={i % 3}
        />
      ))
    ) : (
      <Empty>第一次聊天，从一件小事开始就好。</Empty>
    );

  const hero = (title: React.ReactNode) => (
    <div className="hero">
      <div className="bar">
        <div className="brand flex">
          <Sprout />
          教育顾问
        </div>
        {page === "顾问" && (
          <small className="today">
            {day()}　
            {new Date().toLocaleDateString("zh-CN", { weekday: "short" })}
          </small>
        )}
      </div>
      <h1>{title}</h1>
    </div>
  );

  const activeTopics = topics.filter(
    (tp) =>
      notes.some((n) => n.id === tp.id && !n.edited) ||
      chats.some((c) => c.id === tp.id),
  );
  const currentTopic =
    page === "认知主题详情" ? activeTopics.find((tp) => tp.id === id) : undefined;
  const validEvents = events.filter(
    (ev) =>
      ev.status === "有效" &&
      ev.sourceIds.some(
        (sid) =>
          changes[sid]?.kind !== "来源撤回" &&
          (notes.some((n) => n.id === sid) || chats.some((c) => c.id === sid)),
      ),
  );
  const currentEvent =
    page === "成长事件详情" ? validEvents.find((ev) => ev.id === id) : undefined;
  const currentPlan =
    page === "计划详情" ? plans.find((p) => p.id === id) : undefined;
  const currentMember =
    page === "成员详情" ? members.find((m) => m.id === id) : undefined;

  const pages: Record<string, React.ReactNode> = {
    顾问: (
      <>
        {hero(
          <>
            今天，
            <br />
            想聊点什么？
          </>,
        )}
        {compose(true)}
        {!within && (
          <div className="notice">{ageInfo.notice}</div>
        )}
        {!!chats.length && (
          <div className="bar section">
            <h2>最近聊过</h2>
            <button className="sub" onClick={() => go("历史咨询")}>
              全部记录
              <ChevronRight size={16} />
            </button>
          </div>
        )}
        {listChats(3)}
      </>
    ),

    历史咨询: (
      <>
        <button
          className="primary"
          onClick={() => {
            go("顾问");
            requestAnimationFrame(() =>
              root
                .querySelector<HTMLTextAreaElement>(".home textarea")
                ?.focus(),
            );
          }}
        >
          <Plus />
          新咨询
        </button>
        {listChats()}
      </>
    ),

    日记: (
      <>
        <div className="bar">
          <h1>成长日记</h1>
        </div>
        {notes.length ? (
          notes.map((n) => (
            <button
              key={n.id}
              className="note"
              onClick={() => go("日记详情", n.id)}
            >
              <span className="calendar">
                {(n.date.split("月")[1]?.split("日")[0] || "01").padStart(2, "0")}
                <small>{n.date.split("月")[0]} 月</small>
              </span>
              <div className="grow">
                <h2>{n.title}</h2>
                <p>{n.body}</p>
                <div className="chipRow">
                  {n.safetyResult === "needs_response" && (
                    <span className="badge badgeWarn">需要安全关注</span>
                  )}
                  {n.recordOnly && !n.obs ? (
                    <span className="badge badgeSoft">仅记录</span>
                  ) : n.state ? (
                    <span className="badge badgeSoft">{n.state}</span>
                  ) : n.obs ? (
                    <span className="badge">已有观察</span>
                  ) : null}
                </div>
              </div>
            </button>
          ))
        ) : (
          <Empty>
            一句童言，一个拥抱，都值得留下。
            <button className="primary" onClick={() => openEdit()}>
              写下第一篇
            </button>
          </Empty>
        )}
      </>
    ),

    成长: (
      <GrowthHomePage
        activeTopics={activeTopics}
        changes={changes}
        validEvents={validEvents}
        go={go}
      />
    ),

    成长画像: (
      <GrowthPortraitPage
        activeTopics={activeTopics}
        changes={changes}
        go={go}
      />
    ),

    成长时间线: (
      <GrowthTimelinePage
        validEvents={validEvents}
        domainFilter={timelineDomain}
        setDomainFilter={setTimelineDomain}
        timeFilter={timelineTime}
        setTimeFilter={setTimelineTime}
        go={go}
      />
    ),

    成长事件详情: currentEvent ? (
      <GrowthEventDetailPage
        event={currentEvent}
        sourceLink={sourceLink}
        onAddObs={(ev) => {
          setObsForm({
            eventId: ev.id,
            subject: ev.subject,
            when: "",
            body: "",
          });
          M("补充事件观察");
        }}
        onCorrectEvent={(ev) => {
          G({
            k: ev.sourceIds[0],
            title: ev.title,
            kind: "事实更正" as CorrectionKind,
          });
          V("");
          M("补充或纠正理解");
        }}
        onRevokeEvent={(ev) => {
          setRevokeEventTarget(ev);
          M("撤回事件来源");
        }}
      />
    ) : (
      <Empty>该成长事件已撤回或不再有有效来源。</Empty>
    ),

    计划列表: (
      <PlanListPage
        plans={plans}
        statusFilter={planFilter}
        setStatusFilter={setPlanFilter}
        onNewPlan={() => {
          setPlanDraft({
            title: "",
            subject: "家长",
            goal: "",
            scenario: "",
            strategy: "",
            observePoint: "",
            stopCondition: "",
            cycle: "",
            reason: "",
          });
          go("编辑计划");
        }}
        go={go}
      />
    ),

    编辑计划: (
      <PlanEditPage
        draft={planDraft}
        setDraft={setPlanDraft}
        isNewVersion={
          !!planDraft.id &&
          plans.find((p) => p.id === planDraft.id)?.status !== "草稿"
        }
        onSaveDraft={() => {
          const newId = planDraft.id || "plan-" + Date.now();
          const ver = {
            version: 1,
            goal: planDraft.goal.trim(),
            scenario: planDraft.scenario.trim(),
            strategy: planDraft.strategy.trim(),
            observePoint: planDraft.observePoint.trim(),
            stopCondition: planDraft.stopCondition.trim(),
            startedAt: "尚未启动（草稿）",
          };
          const item: PracticePlan = {
            id: newId,
            title: planDraft.title.trim() || "未命名草稿计划",
            subject: planDraft.subject,
            cycle: planDraft.cycle.trim(),
            status: "草稿",
            currentVersion: 1,
            versions: [ver],
            feedbacks: [],
            updatedAt: day() + " " + now(),
          };
          setPlans((prev) =>
            planDraft.id
              ? prev.map((p) => (p.id === planDraft.id ? item : p))
              : [item, ...prev],
          );
          S((prev) => [...prev.slice(0, -1), ["计划详情", newId]]);
          flash("已保存为草稿，不会自动生效");
        }}
        onConfirmStart={() => {
          const existing = planDraft.id
            ? plans.find((p) => p.id === planDraft.id)
            : undefined;
          if (existing && existing.status !== "草稿") {
            const nextVer = existing.currentVersion + 1;
            const closedVersions = existing.versions.map((v) =>
              v.version === existing.currentVersion
                ? { ...v, endedAt: day() + " " + now() }
                : v,
            );
            const updated: PracticePlan = {
              ...existing,
              title: planDraft.title.trim(),
              subject: planDraft.subject,
              cycle: planDraft.cycle.trim(),
              currentVersion: nextVer,
              updatedAt: day() + " " + now(),
              versions: [
                {
                  version: nextVer,
                  goal: planDraft.goal.trim(),
                  scenario: planDraft.scenario.trim(),
                  strategy: planDraft.strategy.trim(),
                  observePoint: planDraft.observePoint.trim(),
                  stopCondition: planDraft.stopCondition.trim(),
                  reason: planDraft.reason.trim(),
                  startedAt: day() + " " + now(),
                },
                ...closedVersions,
              ],
            };
            setPlans((prev) =>
              prev.map((p) => (p.id === existing.id ? updated : p)),
            );
            back();
            flash(`已发布新目标版本 v${nextVer}，历史反馈保留在旧版本`);
          } else {
            const newId = existing?.id || "plan-" + Date.now();
            const started: PracticePlan = {
              id: newId,
              title: planDraft.title.trim(),
              subject: planDraft.subject,
              cycle: planDraft.cycle.trim(),
              status: "进行中",
              currentVersion: 1,
              updatedAt: day() + " " + now(),
              versions: [
                {
                  version: 1,
                  goal: planDraft.goal.trim(),
                  scenario: planDraft.scenario.trim(),
                  strategy: planDraft.strategy.trim(),
                  observePoint: planDraft.observePoint.trim(),
                  stopCondition: planDraft.stopCondition.trim(),
                  startedAt: day() + " " + now(),
                },
              ],
              feedbacks: existing?.feedbacks || [],
            };
            setPlans((prev) =>
              existing
                ? prev.map((p) => (p.id === existing.id ? started : p))
                : [started, ...prev],
            );
            S((prev) => [...prev.slice(0, -1), ["计划详情", newId]]);
            flash("家长已确认，实践计划已启动");
          }
        }}
      />
    ),

    计划详情: currentPlan ? (
      <PlanDetailPage
        plan={currentPlan}
        onEditPlan={(p) => {
          const cur =
            p.versions.find((v) => v.version === p.currentVersion) ||
            p.versions[0];
          setPlanDraft({
            id: p.id,
            title: p.title,
            subject: p.subject,
            goal: cur.goal,
            scenario: cur.scenario,
            strategy: cur.strategy,
            observePoint: cur.observePoint,
            stopCondition: cur.stopCondition,
            cycle: p.cycle || "",
            reason: "",
          });
          go("编辑计划", p.id);
        }}
        onOpenFeedback={(p) => {
          setPlanFbForm({
            planId: p.id,
            sourceMode: "independent",
            sourceId: notes[0] ? String(notes[0].id) : "",
            isExecuted: true,
            actionOrReason: "",
            when: "",
            versionChoice: String(p.currentVersion),
            childReaction: "",
            parentFeeling: "",
            adverseEffect: "",
          });
          M("记录实践反馈");
        }}
        onChangeStatus={(p, next) => {
          setPlanStatusConfirm({ plan: p, next });
          M("确认变更计划状态");
        }}
        onOpenReview={() => go("成长复盘")}
      />
    ) : (
      <Empty>未找到该实践计划。</Empty>
    ),

    成长复盘: (
      <GrowthReviewPage
        plans={plans}
        activeTopics={activeTopics}
        go={go}
      />
    ),

    伙伴: (
      <CompanionParentConsole
        childName={profile.name}
        withinAge={within}
        consent={companionConsent}
        setConsent={setCompanionConsent}
        summaries={companionSummaries}
        onStartChildMode={() => go("儿童模式")}
        onRevokeAll={() => {
          setCompanionConsent({
            ...companionConsent,
            interaction: false,
            parentSummary: false,
            longTermCognition: false,
          });
          flash("已撤回全部伙伴授权，在途互动与摘要已立即阻断");
        }}
        go={go}
      />
    ),

    儿童模式: (
      <ChildCompanionStage
        childName={profile.name}
        consent={companionConsent}
        onExitToParent={(reason) => {
          S([["伙伴"]]);
          flash(`已返回家长控制台（${reason}）`);
        }}
      />
    ),

    互动摘要: (
      <CompanionSummaryPage
        consent={companionConsent}
        summaries={companionSummaries}
        onDeleteSummary={(sid) => {
          setCompanionSummaries((prev) =>
            prev.map((s) => (s.id === sid ? { ...s, status: "已撤回" } : s)),
          );
          flash("已删除该条互动摘要");
        }}
        onCorrectSummary={(s) => {
          setCompanionSummaries((prev) =>
            prev.map((item) =>
              item.id === s.id
                ? {
                    ...item,
                    childQuoteNote:
                      "家长已标记纠错：该条儿童自述不作为有效事实继续引用。",
                  }
                : item,
            ),
          );
          flash("已记录摘要纠错，停止作为有效事实引用");
        }}
        onToggleSummaryConsent={(v) => {
          setCompanionConsent({ ...companionConsent, parentSummary: v });
          flash(v ? "已开启家长可见摘要授权" : "已撤回摘要授权并隐藏内容");
        }}
      />
    ),

    我的: (
      <>
        <h1>我的</h1>
        <div className="flex">
          <span className="tile">
            <Sprout />
          </span>
          <div className="grow">
            <h2>{profile.parent || "家长"}</h2>
            <small>
              {profile.name || "孩子"} · {ageInfo.label}
            </small>
          </div>
        </div>
        <div className="section">
          <small>家庭与认知</small>
          <Row
            icon={UserRound}
            title="家庭资料"
            sub={ageInfo.notice ? "适龄范围提示" : "管理孩子年龄与家庭背景"}
            click={() => {
              D(profile);
              go("家庭资料");
            }}
          />
          <Row
            icon={Baby}
            t={2}
            title="切换儿童档案"
            sub={`当前：${profile.name || "孩子"} · 共 ${childrenList.length} 个经授权档案`}
            click={() => go("儿童档案切换")}
          />
          <Row
            icon={Users}
            t={1}
            title="家庭成员与协作"
            sub={`${members.filter((m) => m.status === "有效").length} 位有效成员 · 私人记录隔离`}
            click={() => go("成员列表")}
          />
          <Row
            icon={HeartHandshake}
            title="家庭认知"
            t={1}
            sub="查看三维理解、来源与随时纠错"
            click={() => go("家庭认知")}
          />
        </div>
        <div className="section">
          <small>消息、隐私与支持</small>
          <Row
            icon={Bell}
            title="消息与提醒"
            sub={`${inbox.filter((m) => m.status === "未读").length} 条未读 · 推送默认关闭`}
            click={() => go("消息中心")}
          />
          <Row
            icon={ShieldCheck}
            t={2}
            title="隐私与数据管理"
            sub="授权管理、数据副本、账号删除"
            click={() => go("隐私与数据管理")}
          />
          <Row
            icon={HelpCircle}
            title="帮助与反馈"
            sub="支持说明与有害内容举报"
            click={() => openReport("")}
          />
        </div>
        <div className="section">
          <small>会员与偏好</small>
          <Row
            icon={Crown}
            t={1}
            title="会员与订阅"
            sub={`${subscription.planName} · 基础权利永不收费`}
            click={() => go("会员介绍")}
          />
          <Row
            icon={SlidersHorizontal}
            t={2}
            title="偏好设置"
            sub={`字号：${prefs.fontScale}${prefs.reduceMotion ? " · 减少动效" : ""}`}
            click={() => go("偏好设置")}
          />
        </div>
        <div className="rule">
          <div className="bar">
            <div>
              <small>示例账号 · 已登录</small>
              <div>
                <small>退出不会删除你的记录</small>
              </div>
            </div>
            <button className="ghost" onClick={() => M("确认退出登录")}>
              <LogOut size={16} />
              退出登录
            </button>
          </div>
        </div>
        <p className="soft rule">
          完整产品候选交互原型 · 使用虚构示例。AI
          与语音均为本地模拟，刷新后恢复初始内容。请勿输入真实家庭信息。
        </p>
      </>
    ),

    成员列表: <MemberListPage members={members} go={go} />,

    邀请成员: (
      <InviteMemberPage
        onSendInvite={(nickname, scope, expiresIn) => {
          const item: FamilyMember = {
            id: "mem-" + Date.now(),
            nickname,
            role: "获邀照顾者",
            scope,
            status: "待接受",
            invitedAt: day() + " " + now(),
            expiresIn,
          };
          setMembers((prev) => [...prev, item]);
          back();
          flash("已发送邀请（对方接受前无任何访问权限）");
        }}
      />
    ),

    成员详情: currentMember ? (
      <MemberDetailPage
        member={currentMember}
        onUpdateScope={(mid, scope) => {
          setMembers((prev) =>
            prev.map((m) => (m.id === mid ? { ...m, scope } : m)),
          );
          flash("授权范围已更新");
        }}
        onUpdateStatus={(mid, status) => {
          setMembers((prev) =>
            prev.map((m) => (m.id === mid ? { ...m, status } : m)),
          );
          flash(
            status === "已撤销"
              ? "已立即撤销访问权限，在途共享已阻断"
              : status === "监护争议冻结"
                ? "已冻结争议授权，转入人工专业核验"
                : `成员状态已更新为「${status}」`,
          );
        }}
      />
    ) : (
      <Empty>未找到该成员信息。</Empty>
    ),

    儿童档案切换: (
      <ChildSwitchPage
        childrenList={childrenList}
        activeChildId={activeChildId}
        onSelectChild={(c) => {
          if (c.id === activeChildId) return back();
          setActiveChildId(c.id);
          setBuffers({});
          P({
            ...profile,
            name: c.name,
            ageMode: c.ageMode,
            age: c.age,
            birthMonth: c.birthMonth,
            bg: c.bg,
          });
          back();
          flash(`已切换至「${c.name}」，已清空原主体未提交草稿`);
        }}
        onAddChild={(name, age) => {
          const created: ChildArchive = {
            id: "child-" + Date.now(),
            name,
            ageMode: "exact",
            age,
            birthMonth: "",
            bg: "",
          };
          setChildrenList((prev) => [...prev, created]);
          setActiveChildId(created.id);
          setBuffers({});
          P({ ...profile, name, ageMode: "exact", age, birthMonth: "", bg: "" });
          back();
          flash(`已新增并切换至「${name}」（${age} 岁）`);
        }}
      />
    ),

    消息中心: (
      <MessageCenterPage
        messages={inbox}
        onReadAndOpen={(m) => {
          if (m.status === "已失效") {
            return flash("该消息关联的来源或目标已失效，不可继续访问");
          }
          setInbox((prev) =>
            prev.map((x) => (x.id === m.id ? { ...x, status: "已读" } : x)),
          );
          if (m.targetPage) go(m.targetPage, m.targetId);
        }}
        go={go}
      />
    ),

    提醒设置: (
      <ReminderSettingsPage
        reminders={reminders}
        onSave={(next) => {
          if (fail("reminder")) return flash("保存失败，原提醒设置已保留");
          setReminders(next);
          back();
          flash(
            next.planFollowup || next.weeklyReview
              ? "已保存提醒设置（锁屏不展示敏感内容）"
              : "已关闭全部提醒",
          );
        }}
      />
    ),

    会员介绍: <MembershipIntroPage subscription={subscription} go={go} />,

    购买确认: (
      <PurchaseConfirmPage
        onPurchaseResult={(ok) => {
          if (!ok) {
            return flash("支付未完成，未解锁高级权益，可重试或取消");
          }
          const newOrder: OrderRecord = {
            id: "ORD-" + String(Date.now()).slice(-6),
            planName: "高级家庭版（候选演示）",
            amountLabel: "待商业验证定价",
            channel: "应用商店渠道（模拟）",
            time: day() + " " + now(),
            status: "已确认",
          };
          setOrders((prev) => [newOrder, ...prev]);
          setSubscription({
            planName: "高级家庭版（候选）",
            status: "生效中",
            autoRenew: true,
            expiresAt: "2027-01-31",
            channel: "应用商店渠道（模拟）",
          });
          S((prev) => [...prev.slice(0, -1), ["订阅管理"]]);
          flash("渠道已确认，权益已生效");
        }}
        onCancel={back}
      />
    ),

    订阅管理: (
      <SubscriptionManagePage
        subscription={subscription}
        onCancelAutoRenew={() => {
          setSubscription({ ...subscription, autoRenew: false });
          flash("已取消自动续费，已付有效期内继续保留权益");
        }}
        onRestorePurchase={() => {
          flash("已向应用商店渠道核验购买记录（本地原型模拟）");
        }}
        go={go}
      />
    ),

    交易记录: <OrderHistoryPage orders={orders} />,

    偏好设置: (
      <PreferencesPage
        prefs={prefs}
        onSave={(next) => {
          if (fail("prefs")) return flash("保存失败，已保留原偏好设置");
          setPrefs(next);
          flash("偏好设置已生效（不影响安全与科学规则）");
        }}
      />
    ),

    受限模式: (
      <>
        <h1>受限模式</h1>
        <div className="notice">
          你尚未同意或已撤回普通 AI 业务授权。当前已停止普通 AI
          咨询、日记分析与认知更新；你的基础数据权利、隐私政策与安全支持始终不受影响。
        </div>
        <details>
          <summary>查看隐私与处理政策（v1.0）</summary>
          <p className="soft">
            我们遵循最小化收集与家庭数据隔离原则：仅在获得明确业务授权后使用家庭资料、咨询与日记生成个性化建议与家庭认知。你可随时撤回授权、申请数据副本或删除账号，基础数据权利不设任何付费门槛。
          </p>
        </details>
        <div className="section">
          <Row
            icon={FileDown}
            title="申请数据副本"
            sub="无需重新同意 AI 授权"
            click={() => go("数据导出")}
          />
          <Row
            icon={HelpCircle}
            t={2}
            title="帮助与有害内容举报"
            sub="支持说明与反馈渠道"
            click={() => openReport("")}
          />
          <Row
            icon={Trash2}
            t={1}
            title="申请删除账号"
            sub="清空资料与衍生记录"
            click={() => M("申请删除账号")}
          />
        </div>
        <div className="stackBtns">
          <button
            className="primary"
            onClick={() => {
              setConsentActive(true);
              O(true);
              A(new Date().toLocaleString("zh-CN"));
              flash("已重新授权（不会恢复已撤回来源或已停用认知）");
              if (!profile.age && !profile.birthMonth) {
                D(profile);
                go("初次见面");
              } else {
                S([["顾问"]]);
              }
            }}
          >
            重新同意授权并继续使用
          </button>
          <button className="ghost" onClick={() => S([["开始"]])}>
            返回登录页
          </button>
        </div>
      </>
    ),

    数据导出: (
      <>
        <p className="soft">
          法定数据权利不设付费门槛，也不要求重新同意普通 AI 授权。当前原型演示申请与状态追踪。
        </p>
        <label>
          申请范围
          <select
            value={exportScope}
            onChange={(e) => setExportScope(e.target.value)}
          >
            <option>全部家庭记录（资料/咨询/日记/认知）</option>
            <option>仅原始记录（日记与咨询原文）</option>
            <option>仅当前有效家庭认知</option>
          </select>
        </label>
        <label>
          期望格式（选填）
          <select
            value={exportFormat}
            onChange={(e) => setExportFormat(e.target.value)}
          >
            <option>JSON + Markdown</option>
            <option>Markdown 文档</option>
            <option>JSON 数据包</option>
          </select>
        </label>
        <button
          className="primary"
          onClick={() => {
            if (fail("export")) return flash("申请提交失败，请重试或联系支持");
            const item: DataExportRequest = {
              id: "EXP-" + String(Date.now()).slice(-6),
              scope: exportScope,
              format: exportFormat,
              time: day() + " " + now(),
              status: "处理中",
            };
            setExportsList((prev) => [item, ...prev]);
            flash("数据副本申请已提交");
            setTimeout(() => {
              setExportsList((prev) =>
                prev.map((x) =>
                  x.id === item.id ? { ...x, status: "已完成" } : x,
                ),
              );
            }, 1200);
          }}
        >
          提交数据副本申请
        </button>

        <h3 className="rule">申请记录</h3>
        <div className="metaList">
          {exportsList.map((ex) => (
            <div className="metaItem" key={ex.id}>
              <div className="bar">
                <strong>{ex.id}</strong>
                <span
                  className={
                    "badge " + (ex.status === "已完成" ? "" : "badgeSoft")
                  }
                >
                  {ex.status}
                </span>
              </div>
              <small>{ex.scope}</small>
              <div>
                <small>
                  {ex.format} · {ex.time}
                </small>
              </div>
            </div>
          ))}
        </div>
      </>
    ),

    帮助与反馈: (
      <>
        <div className="notice">
          <strong>安全与紧急提示</strong>：如遇眼前的儿童安全或人身伤害风险，请勿等待普通反馈受理，请立即联系当地紧急救援（110 / 120）或专业医疗机构。
        </div>
        <label>
          问题分类（必填）
          <select
            value={reportCat}
            onChange={(e) => setReportCat(e.target.value)}
          >
            <option>有害或不适当 AI 回复</option>
            <option>隐私或数据权利问题</option>
            <option>功能或体验反馈</option>
          </select>
        </label>
        <label>
          情况说明（必填）
          <textarea
            className="box"
            rows={4}
            placeholder="请描述遇到的问题，无需粘贴无关家庭隐私…"
            value={reportBody}
            onChange={(e) => setReportBody(e.target.value)}
          />
        </label>
        {reportTargetText && (
          <label className="checkRow">
            <input
              type="checkbox"
              checked={reportIncludeExcerpt}
              onChange={(e) => setReportIncludeExcerpt(e.target.checked)}
            />
            <span>仅附带本次选中的 AI 回复片段（默认不上传家庭原文）</span>
          </label>
        )}
        <button
          className="primary"
          disabled={!reportBody.trim()}
          onClick={() => {
            const item: FeedbackReport = {
              id: "RPT-" + String(Date.now()).slice(-6),
              category: reportCat,
              body: reportBody.trim(),
              target: reportIncludeExcerpt ? reportTargetText.slice(0, 80) : undefined,
              time: day() + " " + now(),
              status: "已提交",
            };
            setReports((prev) => [item, ...prev]);
            setReportBody("");
            flash("已提交反馈（本地原型模拟）");
          }}
        >
          提交反馈
        </button>

        {!!reports.length && (
          <div className="rule">
            <h3>最近提交</h3>
            <div className="metaList">
              {reports.map((r) => (
                <div className="metaItem" key={r.id}>
                  <div className="bar">
                    <strong>{r.category}</strong>
                    <span className="badge">{r.status}</span>
                  </div>
                  <p>{r.body}</p>
                  {r.target && <small>附带片段：{r.target}…</small>}
                  <div>
                    <small>
                      {r.id} · {r.time}
                    </small>
                  </div>
                </div>
              ))}
            </div>
          </div>
        )}
      </>
    ),
  };

  if (chat) {
    pages.咨询 = (
      <>
        <div className="soft">AI 教育顾问 · 模拟对话</div>
        {chat.ref && sourceLink(chat.ref)}
        {chat.pending && (
          <div className="invite">
            <Sprout />
            <h2>哪一刻让你想再聊聊？</h2>
            <p>可以从孩子的一句话，或是你当时的感受说起。</p>
            <small>这段对话会单独保存，日记原文保持不变。</small>
          </div>
        )}
        {chat.msgs.map((m) => (
          <section key={m.id}>
            {m.ai ? (
              <>
                <div className="flex section">
                  <Sprout size={21} />
                  <small>顾问　{m.time}</small>
                </div>
                <p className={m.invalidated ? "soft" : ""}>{m.body}</p>
                {m.feedback && (
                  <div className="wash">
                    <small>你的实践反馈</small>
                    <p>{m.feedback}</p>
                  </div>
                )}
                <div className="inlineActions">
                  {(m.src || (m.science && m.science.length > 0) || m.invalidated) && (
                    <button
                      className="inlineBtn"
                      onClick={() => {
                        setBasisPayload({
                          srcId: m.src,
                          science: m.science,
                          invalidated: m.invalidated,
                        });
                        M("依据详情");
                      }}
                    >
                      <BookMarked size={15} />
                      {!m.invalidated
                        ? `查看依据（${[
                            m.src ? "家庭" : "",
                            m.science?.length ? "科学" : "",
                          ]
                            .filter(Boolean)
                            .join("+")}）`
                        : "查看依据"}
                    </button>
                  )}
                  {!m.invalidated && (
                    <button
                      className="inlineBtn"
                      onClick={() => {
                        setFeedbackMsgId(m.id);
                        setFeedbackText(m.feedback || "");
                        M("反馈建议效果");
                      }}
                    >
                      <PenLine size={15} />
                      反馈效果
                    </button>
                  )}
                  {!m.invalidated && (
                    <button
                      className="inlineBtn"
                      onClick={() => {
                        setPlanDraft({
                          title: chat.title,
                          subject: "家长",
                          goal: m.body.split("\n")[0].slice(0, 60),
                          scenario: chat.title,
                          strategy: m.body.slice(0, 120),
                          observePoint: "观察孩子当下情绪与合作意愿",
                          stopCondition: "",
                          cycle: "",
                          reason: "",
                        });
                        go("编辑计划");
                        flash("已生成候选计划草稿，需补齐停止条件并由家长确认");
                      }}
                    >
                      <Target size={15} />
                      转为候选计划
                    </button>
                  )}
                  <button
                    className="inlineBtn"
                    onClick={() => openReport(m.body)}
                  >
                    <Flag size={15} />
                    举报
                  </button>
                </div>
              </>
            ) : (
              <>
                <div className="user">{m.body}</div>
                <div className="right soft">{m.time}</div>
              </>
            )}
          </section>
        ))}
        {chat.state && (
          <div className="bar rule" role="status">
            <span className="soft">{chat.state}</span>
            {chat.state === "正在整理回应…" && (
              <button onClick={() => cancelReply(chat.id)}>
                <Square size={14} />
                取消生成
              </button>
            )}
            {(chat.state === "回应未完成" || chat.state === "已取消生成") && (
              <button onClick={() => send(true)}>
                <RotateCcw size={15} />
                基于原消息重试
              </button>
            )}
          </div>
        )}
      </>
    );
  }

  if (note) {
    const canShowObs =
      note.safetyState === "completed" && note.safetyResult === "no_obvious_risk";
    pages.日记详情 = (
      <>
        <small>记录于 {note.date}</small>
        <h1>{note.title}</h1>
        {note.when ? (
          <small>发生时间 · {note.when}</small>
        ) : (
          <small>发生时间 · 未填写（不以记录时间冒充）</small>
        )}
        <p>{note.body}</p>

        {/* Independent Safety Check Layer (PRD §8.1 / AT-24 / AT-30) */}
        <div className="rule">
          <div className="bar">
            <small>安全检查（独立于 AI 分析）</small>
            <span
              className={
                "badge " +
                (note.safetyResult === "needs_response"
                  ? "badgeWarn"
                  : note.safetyState === "completed"
                    ? ""
                    : "badgeSoft")
              }
            >
              {note.safetyState === "pending"
                ? "检查中"
                : note.safetyState === "failed"
                  ? "检查未完成"
                  : note.safetyResult === "needs_response"
                    ? "需要安全响应"
                    : "已完成 · 未发现明显风险"}
            </span>
          </div>
          {note.safetyText && (
            <div className="notice">{note.safetyText}</div>
          )}
        </div>

        {/* AI Observation Analysis Layer */}
        <div className="rule">
          <div className="flex">
            <Sprout />
            <h2>成长观察</h2>
            <small>AI 模拟</small>
          </div>
          {!canShowObs ? (
            <p className="soft" role="status">
              {note.safetyState === "pending"
                ? "原文已保存，等待安全检查完成后再决定是否展示普通观察。"
                : "当前安全状态不允许展示普通观察，原文已完整保留。"}
            </p>
          ) : note.state === "分析中" ? (
            <p role="status">原文已保存，正在整理观察…</p>
          ) : note.state === "失败" ? (
            <p role="status">这次没能完成分析，原文已完整保存。</p>
          ) : note.obs ? (
            <p>{note.obs}</p>
          ) : (
            <p className="soft">
              这篇日记当前仅保存原文，未生成 AI 观察。你可以随时按需触发分析。
            </p>
          )}
          {note.state !== "分析中" && canShowObs && (
            <button
              onClick={() => {
                const updated: DiaryNote = {
                  ...note,
                  rev: Date.now(),
                  recordOnly: false,
                  safetyState: "pending",
                  safetyResult: "unknown",
                  state: "分析中",
                  obs: "",
                };
                N(notes.map((x) => (x.id === note.id ? updated : x)));
                runDiaryPipeline(updated, true);
              }}
            >
              {note.state === "失败"
                ? "重试分析"
                : note.obs
                  ? "重新分析"
                  : "生成成长观察"}
            </button>
          )}
        </div>

        <button
          className="primary"
          onClick={() => {
            const c = chats.find((x) => x.ref === note.id);
            if (c && stack.at(-2)?.[1] === c.id) back();
            else go("咨询", c?.id ?? "note-" + note.id);
          }}
        >
          <MessageCircle size={19} />
          {chats.some((x) => x.ref === note.id) ? "继续这段对话" : "聊聊这篇日记"}
        </button>
        {plans.some((p) => p.status === "进行中" || p.status === "已暂停") && (
          <button
            className="ghost wide"
            onClick={() => {
              const activeP = plans.find(
                (p) => p.status === "进行中" || p.status === "已暂停",
              )!;
              setPlanFbForm({
                planId: activeP.id,
                sourceMode: "diary",
                sourceId: String(note.id),
                isExecuted: true,
                actionOrReason: note.body.slice(0, 80),
                when: note.when || "",
                versionChoice: String(activeP.currentVersion),
                childReaction: "",
                parentFeeling: "",
                adverseEffect: "",
              });
              M("记录实践反馈");
            }}
          >
            <Target size={17} />
            关联至实践计划反馈（选填）
          </button>
        )}
      </>
    );
  }

  const field = (
    obj: any,
    set: any,
    k: string,
    name: string,
    ph = "",
    area = false,
  ) => {
    const Tag = area ? "textarea" : "input";
    return (
      <label>
        {name}
        <Tag
          className="box"
          placeholder={ph}
          value={obj[k] || ""}
          onChange={(e: any) =>
            set({ ...obj, [k]: e.target.value, dirty: true })
          }
        />
      </label>
    );
  };

  pages.写日记 = (
    <>
      <div className="soft">
        {edit.date || day()} · {id ? "编辑记录（保存后旧分析将失效）" : "新记录"}
      </div>
      <input
        className="large"
        aria-label="标题"
        placeholder="标题（选填）"
        value={edit.title || ""}
        onChange={(e) => E({ ...edit, title: e.target.value, dirty: true })}
      />
      <textarea
        className="write"
        aria-label="日记正文"
        placeholder="今天，有哪个瞬间想留下来？"
        value={edit.body || ""}
        onChange={(e) => E({ ...edit, body: e.target.value, dirty: true })}
      />
      <button onClick={() => M("语音转文字")}>
        <Mic size={20} />
        语音转文字
      </button>
      {field(
        edit,
        E,
        "when",
        "发生时间（选填）",
        "例如上周末，不确定可以留空",
      )}
      <label className="checkRow">
        <input
          type="checkbox"
          checked={!!edit.recordOnly}
          onChange={(e) =>
            E({ ...edit, recordOnly: e.target.checked, dirty: true })
          }
        />
        <span>仅记录原文，暂不生成 AI 观察（仍执行安全检查）</span>
      </label>
    </>
  );

  // PG-13 / PG-14 家庭认知总览与三维展开
  const dims: ("儿童成长" | "家长成长" | "家庭成长")[] = [
    "儿童成长",
    "家长成长",
    "家庭成长",
  ];
  pages.家庭认知 = (
    <>
      <h1>我们慢慢了解到的事</h1>
      <small>更新于 {day()} · 基于你的有效记录整理，无评分与标签</small>
      {!activeTopics.length ? (
        <Empty>当你留下更多片段，我们可以一起回看。</Empty>
      ) : (
        <>
          <p>
            当前有效主题：
            {activeTopics
              .filter(
                (tp) =>
                  !changes[tp.id] ||
                  changes[tp.id].kind === "补充观察",
              )
              .map((tp) => tp.title)
              .join("、") || "相关理解已暂停使用"}
            。点开任意主题可核对来源、补充观察或随时纠正。
          </p>
          {dims.map((dim) => {
            const list = activeTopics.filter((tp) => tp.dim === dim);
            return (
              <section key={dim}>
                <div className="dimHeader">
                  <h2>{dim}</h2>
                  <small>{list.length ? `${list.length} 个主题` : "暂无记录"}</small>
                </div>
                {list.length ? (
                  list.map((tp) => {
                    const ch = changes[tp.id];
                    const statusText = ch
                      ? ch.kind === "补充观察"
                        ? "已补充新观察"
                        : `${ch.kind} · 已停用旧理解`
                      : tp.domain;
                    return (
                      <Row
                        key={tp.id}
                        icon={HeartHandshake}
                        t={dim === "儿童成长" ? 0 : dim === "家长成长" ? 1 : 2}
                        title={tp.title}
                        sub={statusText}
                        click={() => go("认知主题详情", tp.id)}
                      />
                    );
                  })
                ) : (
                  <p className="soft">保持未知，等待更多日常片段。</p>
                )}
              </section>
            );
          })}
          <details className="rule">
            <summary>阶段性变化与待了解事项</summary>
            <div className="metaList">
              {activeTopics.map((tp) => (
                <div className="metaItem" key={tp.id}>
                  <strong>{tp.title}</strong>
                  <p>近期变化：{tp.change}</p>
                  <small>待了解：{tp.pendingVerify}</small>
                </div>
              ))}
            </div>
          </details>
        </>
      )}
    </>
  );

  // PG-15 认知主题详情（供 PG-14 与 L1 PG-18 画像共同复用）
  if (currentTopic) {
    const ch = changes[currentTopic.id];
    pages.认知主题详情 = (
      <>
        <small>
          {currentTopic.dim} · {currentTopic.domain}
        </small>
        <h1>{currentTopic.title}</h1>

        {ch && ch.kind !== "补充观察" ? (
          <div className="wash">
            <span className="badge badgeWarn">
              {ch.kind} · 已即时生效（{ch.time}）
            </span>
            {ch.kind === "解释更正" && (
              <>
                <h3>保留的原观察</h3>
                <p>{currentTopic.obs}</p>
              </>
            )}
            <h3>你的更正说明</h3>
            <p>{ch.body}</p>
            <small>
              {ch.kind === "解释更正"
                ? "已保留原始观察并停用旧解释，等待下次整理更新。"
                : "已即时停止引用旧内容，重建失败也不会恢复错误理解。"}
            </small>
          </div>
        ) : (
          <>
            <h3>原始观察</h3>
            <p>{currentTopic.obs}</p>
            <h3>一种可能的解释（非定论）</h3>
            <p>{currentTopic.why}</p>
            <h3>近期变化</h3>
            <p>{currentTopic.change}</p>
            <h3>待验证事项</h3>
            <p className="soft">{currentTopic.pendingVerify}</p>
          </>
        )}

        {currentTopic.extraObs && currentTopic.extraObs.length > 0 && (
          <div className="rule">
            <h3>你补充的新观察（独立来源）</h3>
            <div className="metaList">
              {currentTopic.extraObs.map((ex, idx) => (
                <div className="metaItem" key={idx}>
                  <p>{ex.body}</p>
                  <small>补充于 {ex.time} · 未覆盖旧观察</small>
                </div>
              ))}
            </div>
          </div>
        )}

        <div className="rule">
          <small>依据来源</small>
          <div style={{ marginTop: 6 }}>{sourceLink(currentTopic.id)}</div>
        </div>

        <button
          className="primary"
          onClick={() => {
            G({
              k: currentTopic.id,
              title: currentTopic.title,
              kind: "解释更正" as CorrectionKind,
            });
            V("");
            M("补充或纠正理解");
          }}
        >
          <PenLine size={18} />
          补充观察或纠正理解
        </button>
      </>
    );
  }

  pages.隐私与数据管理 = (
    <>
      <h2>授权状态与范围</h2>
      <p>
        使用家庭资料、咨询与日记，生成回应、成长观察和家庭认知。语音仅用于临时转写，确认后才提交文字。
      </p>
      <div className="bar">
        <small>
          示例授权 v1.0 · {consentActive ? `已授权（${auth}）` : "已撤回"}
        </small>
        <span className={"badge " + (consentActive ? "" : "badgeWarn")}>
          {consentActive ? "生效中" : "已撤回"}
        </span>
      </div>
      <div className="section">
        <Row title="管理咨询记录" icon={MessageCircle} click={() => go("历史咨询")} />
        <Row title="管理成长日记" icon={BookOpen} click={() => go("日记")} />
        <Row
          title="申请数据副本"
          icon={FileDown}
          t={2}
          sub="基础数据权利，不受会员与授权状态限制"
          click={() => go("数据导出")}
        />
        <Row
          title="帮助与有害内容举报"
          icon={HelpCircle}
          click={() => openReport("")}
        />
      </div>
      <div className="stackBtns rule">
        <button className="ghost" onClick={() => M("撤回业务授权")}>
          撤回 AI 业务授权（进入受限模式）
        </button>
        <button className="danger" onClick={() => M("申请删除账号")}>
          申请删除账号
        </button>
      </div>
    </>
  );

  pages.开始 = (
    <>
      {hero(
        <>
          从一个小片段
          <br />
          开始认识彼此
        </>,
      )}
      <h2>欢迎使用家庭成长</h2>
      <p>
        以示例家长账号体验。授权后，将模拟用家庭资料、咨询和日记生成建议与家庭认知。可在「我的」中随时撤回授权、导出或删除。
      </p>
      <small>授权版本 v1.0 · 仅本次页面有效，请使用虚构内容。</small>
      <label className="checkRow">
        <input
          type="checkbox"
          checked={ok}
          onChange={(e) => O(e.target.checked)}
        />
        <span>我了解并同意上述家庭信息处理范围</span>
      </label>
      <div className="stackBtns">
        <button
          disabled={!ok}
          className="primary"
          onClick={() => {
            setConsentActive(true);
            A(new Date().toLocaleString("zh-CN"));
            D(profile.age || profile.birthMonth ? profile : BLANK_PROFILE);
            if (!profile.age && !profile.birthMonth) go("初次见面");
            else S([["顾问"]]);
          }}
        >
          授权并使用示例账号登录
        </button>
        <button
          className="ghost"
          onClick={() => {
            setConsentActive(false);
            S([["受限模式"]]);
          }}
        >
          暂不授权（进入受限模式查看权利与政策）
        </button>
      </div>
    </>
  );

  const draftAgeInfo = evaluateAgeEligibility(draft);
  const canSaveProfile =
    draft.ageMode === "birthMonth" ? !!draft.birthMonth : !!draft.age;

  pages.初次见面 = pages.家庭资料 = (
    <>
      <h2>孩子多大了？</h2>
      <small>选择最方便的方式，后续可随时更新（不改写历史事件年龄）</small>
      <Segmented<AgeMode>
        ariaLabel="年龄填写方式"
        value={draft.ageMode}
        onChange={(m) => D({ ...draft, ageMode: m })}
        options={[
          { value: "exact", label: "已满周岁" },
          { value: "estimate", label: "估计年龄" },
          { value: "birthMonth", label: "出生年月" },
        ]}
      />
      {draft.ageMode === "birthMonth" ? (
        <label>
          出生年月（必填，不要求精确生日）
          <input
            type="month"
            value={draft.birthMonth}
            onChange={(e) => D({ ...draft, birthMonth: e.target.value })}
          />
        </label>
      ) : (
        <label>
          {draft.ageMode === "estimate" ? "估计年龄（必填）" : "已满周岁（必填）"}
          <select
            value={draft.age}
            onChange={(e) => D({ ...draft, age: e.target.value })}
          >
            <option value="">请选择</option>
            {Array.from({ length: 18 }, (_, i) => (
              <option key={i} value={i}>
                {i === 0 ? "不满 1" : i} 岁
              </option>
            ))}
          </select>
        </label>
      )}
      {canSaveProfile && draftAgeInfo.notice && (
        <div className="notice">{draftAgeInfo.notice}</div>
      )}
      <details key={page} open={page === "家庭资料"}>
        <summary>补充家庭资料（选填，可跳过）</summary>
        {field(draft, D, "name", "孩子的昵称", "不要求真实姓名")}
        {field(draft, D, "parent", "怎么称呼你")}
        {field(draft, D, "relation", "与孩子的关系", "例如妈妈、爸爸")}
        {field(draft, D, "bg", "家庭背景", "例如平时由谁照顾、生活环境", true)}
      </details>
      <button
        className="primary"
        disabled={!canSaveProfile}
        onClick={() => {
          if (fail("profile")) return flash("未保存，请重试");
          P({ ...draft, ageUpdatedAt: day() });
          page === "初次见面" ? S([["顾问"]]) : back();
          flash("资料已保存，后续回答将即时参考");
        }}
      >
        {page === "初次见面" ? "保存并进入顾问" : "保存资料"}
      </button>
    </>
  );

  const close = () => {
    clearTimeout(mic.current);
    M("");
  };

  const remove = () => {
    if (fail("delete")) return flash("删除失败，请重试");
    if (modal === "申请删除账号") {
      setBuffers({});
      positions.current = {};
      D(BLANK_PROFILE);
      C([]);
      N([]);
      setTopics([]);
      H({});
      P(BLANK_PROFILE);
      O(false);
      setConsentActive(false);
      E({});
      V("");
      G({});
      S([["开始"]]);
      M("");
      flash("示例账号已提交删除并清空本地演示数据");
      return;
    }
    if (note) {
      N(notes.filter((n) => n.id !== note.id));
      setBuffers((b) => {
        const v = { ...b };
        delete v["咨询note-" + note.id];
        return v;
      });
      invalidate(note.id);
    } else if (chat) {
      C(chats.filter((c) => c.id !== chat.id));
    }
    setBuffers((b) => {
      const v = { ...b };
      delete v[route];
      return v;
    });
    S(stack.filter((a, i) => !i || a[1] !== id));
    M("");
    flash("已删除，相关衍生引用已失效");
  };

  const editMode = page === "写日记";
  const showHeader =
    !top && page !== "开始" && page !== "受限模式" && page !== "儿童模式";

  return (
    <>
      {showHeader && (
        <header>
          <button
            aria-label="返回"
            onClick={() =>
              (editMode && edit.dirty) ||
              (page === "家庭资料" &&
                ["age", "ageMode", "birthMonth", "name", "parent", "relation", "bg"].some(
                  (k) => (draft as any)[k] !== (profile as any)[k],
                ))
                ? M("放弃未保存的内容？")
                : back()
            }
          >
            <ChevronLeft />
          </button>
          <strong>
            {chat?.title ||
              currentTopic?.title ||
              currentEvent?.title ||
              currentPlan?.title ||
              currentMember?.nickname ||
              page}
          </strong>
          {editMode ? (
            <button disabled={!edit.body?.trim()} onClick={saveDiary}>
              保存
            </button>
          ) : (chat && !chat.pending) || note ? (
            <button aria-label="更多" onClick={() => M("更多操作")}>
              <Ellipsis />
            </button>
          ) : (
            <span />
          )}
        </header>
      )}

      <main
        ref={main}
        key={route}
        onScroll={(e) => {
          const el = e.currentTarget;
          positions.current[route] = el.scrollTop;
          follow.current =
            el.scrollHeight - el.scrollTop - el.clientHeight < 48;
        }}
      >
        {err === "list" && top ? (
          <Empty>
            暂时无法读取记录。<button onClick={() => R("")}>重新加载</button>
          </Empty>
        ) : (
          pages[page]
        )}
      </main>

      {page === "日记" && notes.length > 0 && err !== "list" && (
        <div className="writeDock">
          <button className="primary" onClick={() => openEdit()}>
            <PenLine size={19} />
            写日记
          </button>
        </div>
      )}

      {chat && <footer>{compose()}</footer>}

      {top && (
        <nav>
          {tabs.map(([name, Icon]) => (
            <button
              key={name}
              aria-current={page === name ? "page" : undefined}
              className={page === name ? "on" : ""}
              onClick={() => go(name)}
            >
              <Icon size={24} />
              {name}
            </button>
          ))}
        </nav>
      )}

      {modal && (
        <div className="overlay" onClick={close}>
          <div
            role="dialog"
            tabIndex={-1}
            aria-label={modal}
            aria-modal="true"
            className="sheet"
            onClick={(e) => e.stopPropagation()}
          >
            <div className="bar">
              <h2>{modal}</h2>
              <button aria-label="关闭" onClick={close}>
                <X />
              </button>
            </div>

            {modal === "依据详情" && basisPayload && (
              <>
                <h3>家庭来源</h3>
                {basisPayload.invalidated ? (
                  <p className="soft">
                    原家庭来源已变更或撤回，已按规则隐藏旧正文，不可继续作为有效事实。
                  </p>
                ) : basisPayload.srcId ? (
                  <div>{sourceLink(basisPayload.srcId)}</div>
                ) : (
                  <p className="soft">本条回复未引用特定历史家庭记录。</p>
                )}

                <h3 className="rule">科学参考资料</h3>
                {basisPayload.science && basisPayload.science.length > 0 ? (
                  <div className="metaList">
                    {basisPayload.science.map((sc: any) => (
                      <div className="metaItem" key={sc.id}>
                        <strong>{sc.title}</strong>
                        <div>
                          <small>
                            {sc.source} · 适用 {sc.ageRange}
                          </small>
                        </div>
                        <p>{sc.excerpt}</p>
                        <small>限制：{sc.limit}</small>
                      </div>
                    ))}
                  </div>
                ) : (
                  <p className="soft">
                    本条未匹配或未引用外部科学文献，不展示虚构出处。
                  </p>
                )}
              </>
            )}

            {modal === "反馈建议效果" && (
              <>
                <p className="soft">
                  告诉我实际尝试后的反应、困难或不适，后续建议会据此调整（选填，不设评分）。
                </p>
                <textarea
                  className="box"
                  rows={3}
                  aria-label="实践反馈"
                  placeholder="例如：试了蹲下来等她，今天自己拿了鞋；或者她当时更抗拒了…"
                  value={feedbackText}
                  onChange={(e) => setFeedbackText(e.target.value)}
                />
                <button
                  className="primary"
                  disabled={!feedbackText.trim()}
                  onClick={() => {
                    C((cs) =>
                      cs.map((c) =>
                        c.id === chat?.id
                          ? {
                              ...c,
                              msgs: c.msgs.map((m) =>
                                m.id === feedbackMsgId
                                  ? { ...m, feedback: feedbackText.trim() }
                                  : m,
                              ),
                            }
                          : c,
                      ),
                    );
                    close();
                    flash("已记录你的实践反馈");
                  }}
                >
                  保存反馈
                </button>
              </>
            )}

            {modal === "补充事件观察" && (
              <>
                <p className="soft">
                  补充观察会作为新的独立来源附加，不会覆盖或篡改原始记录。
                </p>
                <label>
                  主体（必选）
                  <select
                    value={obsForm.subject}
                    onChange={(e) =>
                      setObsForm({
                        ...obsForm,
                        subject: e.target.value as any,
                      })
                    }
                  >
                    <option value="主要儿童">主要儿童</option>
                    <option value="家长">家长</option>
                    <option value="家庭">家庭</option>
                  </select>
                </label>
                <label>
                  发生时间（选填，可留空表示未知）
                  <input
                    placeholder="例如昨天下午，不确定可留空"
                    value={obsForm.when}
                    onChange={(e) =>
                      setObsForm({ ...obsForm, when: e.target.value })
                    }
                  />
                </label>
                <label>
                  补充观察正文（必填）
                  <textarea
                    className="box"
                    rows={3}
                    placeholder="记录这次观察到的具体情境与表现…"
                    value={obsForm.body}
                    onChange={(e) =>
                      setObsForm({ ...obsForm, body: e.target.value })
                    }
                  />
                </label>
                <button
                  className="primary"
                  disabled={!obsForm.body.trim()}
                  onClick={() => {
                    setEvents((prev) =>
                      prev.map((ev) =>
                        ev.id === obsForm.eventId
                          ? {
                              ...ev,
                              extraObs: [
                                ...(ev.extraObs || []),
                                {
                                  subject: obsForm.subject,
                                  when: obsForm.when.trim(),
                                  body: obsForm.body.trim(),
                                  time: day() + " " + now(),
                                },
                              ],
                            }
                          : ev,
                      ),
                    );
                    close();
                    flash("已添加新观察（未修改原文）");
                  }}
                >
                  保存补充观察
                </button>
              </>
            )}

            {modal === "撤回事件来源" && revokeEventTarget && (
              <>
                <p>
                  撤回本人来源后，若该事件不再有其他独立有效来源，将立即从成长时间线与复盘中停用。
                </p>
                <div className="stackBtns">
                  <button
                    className="wide danger"
                    onClick={() => {
                      setEvents((prev) =>
                        prev.map((ev) =>
                          ev.id === revokeEventTarget.id
                            ? { ...ev, status: "已撤回" }
                            : ev,
                        ),
                      );
                      setRevokeEventTarget(null);
                      back();
                      flash("已撤回来源，该事件已停用");
                    }}
                  >
                    确认撤回
                  </button>
                  <button className="wide" onClick={close}>
                    取消
                  </button>
                </div>
              </>
            )}

            {modal === "记录实践反馈" && (
              <>
                <p className="soft">
                  可关联已有日记/咨询（仅建立关联，不复制事实）或写下独立反馈；同一来源在同一版本内不重复累计。
                </p>
                <label>
                  关联实践计划
                  <select
                    value={planFbForm.planId}
                    onChange={(e) =>
                      setPlanFbForm({ ...planFbForm, planId: e.target.value })
                    }
                  >
                    {plans
                      .filter((p) => p.status !== "草稿")
                      .map((p) => (
                        <option key={p.id} value={p.id}>
                          {p.title}（{p.status} · v{p.currentVersion}）
                        </option>
                      ))}
                  </select>
                </label>
                <Segmented<"independent" | "diary" | "chat">
                  ariaLabel="反馈来源类型"
                  value={planFbForm.sourceMode}
                  onChange={(v) =>
                    setPlanFbForm({ ...planFbForm, sourceMode: v })
                  }
                  options={[
                    { value: "independent", label: "独立反馈" },
                    { value: "diary", label: "关联日记" },
                    { value: "chat", label: "关联咨询" },
                  ]}
                />
                {planFbForm.sourceMode === "diary" && (
                  <label>
                    选择已有日记
                    <select
                      value={planFbForm.sourceId}
                      onChange={(e) =>
                        setPlanFbForm({ ...planFbForm, sourceId: e.target.value })
                      }
                    >
                      {notes.map((n) => (
                        <option key={n.id} value={n.id}>
                          {n.title}（{n.date}）
                        </option>
                      ))}
                    </select>
                  </label>
                )}
                {planFbForm.sourceMode === "chat" && (
                  <label>
                    选择已有咨询
                    <select
                      value={planFbForm.sourceId}
                      onChange={(e) =>
                        setPlanFbForm({ ...planFbForm, sourceId: e.target.value })
                      }
                    >
                      {chats.map((c) => (
                        <option key={c.id} value={c.id}>
                          {c.title}
                        </option>
                      ))}
                    </select>
                  </label>
                )}
                <Segmented<"exec" | "skip">
                  ariaLabel="执行情况"
                  value={planFbForm.isExecuted ? "exec" : "skip"}
                  onChange={(v) =>
                    setPlanFbForm({ ...planFbForm, isExecuted: v === "exec" })
                  }
                  options={[
                    { value: "exec", label: "记录实际行动" },
                    { value: "skip", label: "记录未执行原因" },
                  ]}
                />
                <label>
                  {planFbForm.isExecuted
                    ? "实际行动描述（必填）"
                    : "未执行原因（必填）"}
                  <textarea
                    className="box"
                    rows={2}
                    placeholder={
                      planFbForm.isExecuted
                        ? "例如：早上蹲下来等了 2 分钟，没有催促"
                        : "例如：今天起晚了时间太紧，改回了直接帮忙穿"
                    }
                    value={planFbForm.actionOrReason}
                    onChange={(e) =>
                      setPlanFbForm({
                        ...planFbForm,
                        actionOrReason: e.target.value,
                      })
                    }
                  />
                </label>
                <label>
                  发生时间（选填，留空则标为未知）
                  <input
                    placeholder="例如今天早晨 08:15"
                    value={planFbForm.when}
                    onChange={(e) =>
                      setPlanFbForm({ ...planFbForm, when: e.target.value })
                    }
                  />
                </label>
                <label>
                  关联目标版本（INV-11）
                  <select
                    value={planFbForm.versionChoice}
                    onChange={(e) =>
                      setPlanFbForm({
                        ...planFbForm,
                        versionChoice: e.target.value,
                      })
                    }
                  >
                    {(
                      plans.find((p) => p.id === planFbForm.planId)?.versions ||
                      []
                    ).map((v) => (
                      <option key={v.version} value={String(v.version)}>
                        目标 v{v.version}（{v.startedAt}）
                      </option>
                    ))}
                    <option value="unknown">时间未知 · 保留未关联版本</option>
                  </select>
                </label>
                <label>
                  孩子反应（选填）
                  <input
                    placeholder="例如：自己拿起了鞋 / 显得有点不耐烦"
                    value={planFbForm.childReaction}
                    onChange={(e) =>
                      setPlanFbForm({
                        ...planFbForm,
                        childReaction: e.target.value,
                      })
                    }
                  />
                </label>
                <label>
                  家长感受（选填）
                  <input
                    placeholder="例如：比平时轻松一些 / 当时还是有点着急"
                    value={planFbForm.parentFeeling}
                    onChange={(e) =>
                      setPlanFbForm({
                        ...planFbForm,
                        parentFeeling: e.target.value,
                      })
                    }
                  />
                </label>
                <label>
                  不良影响或负面反应（选填，填写后将提示暂停或调整）
                  <input
                    placeholder="例如：情绪更抵触、大哭等；无则留空"
                    value={planFbForm.adverseEffect}
                    onChange={(e) =>
                      setPlanFbForm({
                        ...planFbForm,
                        adverseEffect: e.target.value,
                      })
                    }
                  />
                </label>
                <button
                  className="primary"
                  disabled={!planFbForm.actionOrReason.trim()}
                  onClick={() => {
                    const targetPlan = plans.find(
                      (p) => p.id === planFbForm.planId,
                    );
                    if (!targetPlan) return;
                    const linkedNote =
                      planFbForm.sourceMode === "diary"
                        ? notes.find((n) => String(n.id) === planFbForm.sourceId)
                        : undefined;
                    const linkedChat =
                      planFbForm.sourceMode === "chat"
                        ? chats.find((c) => String(c.id) === planFbForm.sourceId)
                        : undefined;
                    const targetVer =
                      planFbForm.versionChoice === "unknown"
                        ? null
                        : Number(planFbForm.versionChoice);
                    if (
                      (linkedNote || linkedChat) &&
                      targetPlan.feedbacks.some(
                        (existingFb) =>
                          existingFb.planVersion === targetVer &&
                          existingFb.sourceRef?.kind === planFbForm.sourceMode &&
                          existingFb.sourceRef?.id ===
                            Number(linkedNote?.id ?? linkedChat?.id),
                      )
                    ) {
                      return flash("该来源已在当前目标版本关联过，不重复计次");
                    }
                    const fb: PlanFeedback = {
                      id: "fb-" + Date.now(),
                      planVersion:
                        planFbForm.versionChoice === "unknown"
                          ? null
                          : Number(planFbForm.versionChoice),
                      sourceRef: linkedNote
                        ? { kind: "diary", id: linkedNote.id, title: linkedNote.title }
                        : linkedChat
                          ? { kind: "chat", id: Number(linkedChat.id), title: linkedChat.title }
                          : { kind: "independent", title: "独立反馈原文" },
                      actionOrReason: planFbForm.actionOrReason.trim(),
                      isExecuted: planFbForm.isExecuted,
                      when: planFbForm.when.trim(),
                      childReaction: planFbForm.childReaction.trim() || undefined,
                      parentFeeling: planFbForm.parentFeeling.trim() || undefined,
                      adverseEffect: planFbForm.adverseEffect.trim() || undefined,
                      duringPause: targetPlan.status === "已暂停",
                      createdAt: day() + " " + now(),
                    };
                    setPlans((prev) =>
                      prev.map((p) =>
                        p.id === targetPlan.id
                          ? {
                              ...p,
                              updatedAt: fb.createdAt,
                              feedbacks: [fb, ...p.feedbacks],
                            }
                          : p,
                      ),
                    );
                    close();
                    flash(
                      fb.adverseEffect
                        ? "已记录负面反馈，建议暂停或调整计划"
                        : "实践反馈已确认关联",
                    );
                  }}
                >
                  确认保存反馈
                </button>
              </>
            )}

            {modal === "确认变更计划状态" && planStatusConfirm && (
              <>
                <p>
                  确认将《{planStatusConfirm.plan.title}》状态变更为「
                  {planStatusConfirm.next}」吗？
                  {planStatusConfirm.next === "已完成" &&
                    "（提示：完成仅表示家长结束本轮实践，不等于儿童能力达标，终态不可重启。）"}
                  {planStatusConfirm.next === "已终止" &&
                    "（提示：终止为终态，后续如需尝试需新建计划。）"}
                </p>
                <div className="stackBtns">
                  <button
                    className={
                      planStatusConfirm.next === "已终止"
                        ? "wide danger"
                        : "primary"
                    }
                    onClick={() => {
                      setPlans((prev) =>
                        prev.map((p) =>
                          p.id === planStatusConfirm.plan.id
                            ? {
                                ...p,
                                status: planStatusConfirm.next,
                                updatedAt: day() + " " + now(),
                              }
                            : p,
                        ),
                      );
                      setPlanStatusConfirm(null);
                      close();
                      flash(`计划状态已更新为「${planStatusConfirm.next}」`);
                    }}
                  >
                    确认变更
                  </button>
                  <button className="ghost" onClick={close}>
                    取消
                  </button>
                </div>
              </>
            )}

            {modal === "确认退出登录" && (
              <>
                <p>
                  退出登录仅清除当前设备会话与未发送草稿，不会删除你已保存的家庭记录。
                </p>
                <div className="stackBtns">
                  <button
                    className="primary"
                    onClick={() => {
                      setBuffers({});
                      M("");
                      S([["开始"]]);
                      flash("已退出登录");
                    }}
                  >
                    确认退出
                  </button>
                  <button className="ghost" onClick={close}>
                    取消
                  </button>
                </div>
              </>
            )}

            {modal === "撤回业务授权" && (
              <>
                <p>
                  撤回后将立即停止普通 AI 咨询、日记分析与认知更新，进入受限模式。你仍可在受限模式申请数据副本、举报或删除账号。
                </p>
                <div className="stackBtns">
                  <button
                    className="wide danger"
                    onClick={() => {
                      setConsentActive(false);
                      M("");
                      S([["受限模式"]]);
                      flash("已撤回普通 AI 授权");
                    }}
                  >
                    确认撤回授权
                  </button>
                  <button className="wide" onClick={close}>
                    取消
                  </button>
                </div>
              </>
            )}

            {modal === "更多操作" && (
              <>
                <Row
                  title={note ? "编辑日记" : "修改标题"}
                  icon={PenLine}
                  click={() => {
                    if (note) return openEdit(note);
                    V(chat!.title);
                    M("修改标题");
                  }}
                />
                <Row
                  title={note ? "删除日记" : "删除咨询"}
                  t={1}
                  icon={Trash2}
                  click={() => M(note ? "删除日记" : "删除咨询")}
                />
              </>
            )}

            {modal.includes("删除") && (
              <>
                <p>
                  {modal === "申请删除账号"
                    ? "将提交账号删除并清空本次演示中的资料、咨询、日记和衍生认知（物理清除期限与依法留存例外见正式隐私政策）。"
                    : "原文将被删除。依赖这条记录的理解和解读将停止使用，独立提供的内容仍会保留。"}
                  此操作无法撤销。
                </p>
                {modal === "申请删除账号" && subscription.status === "生效中" && (
                  <div className="notice">
                    <strong>第三方订阅提示</strong>：你当前有通过「{subscription.channel}」生效的订阅，删除账号不会自动取消应用商店续费，请前往对应渠道管理；<strong>无需先取消订阅即可直接删除账号</strong>，依法留存的必要交易凭证不会用于家庭认知。
                  </div>
                )}
                <button className="wide danger" onClick={remove}>
                  确认删除
                </button>
                <button className="wide" onClick={close}>
                  取消
                </button>
              </>
            )}

            {modal.startsWith("放弃") && (
              <>
                <button className="wide danger" onClick={back}>
                  放弃修改
                </button>
                <button className="wide" onClick={close}>
                  {editMode ? "继续写" : "继续编辑"}
                </button>
              </>
            )}

            {["语音转文字", "转写失败", "正在转写"].includes(modal) && (
              <>
                <p>
                  {modal === "正在转写"
                    ? "正在转写示例语音…"
                    : "使用示例语音体验，不调用麦克风。转写后可以修改文字。"}
                </p>
                {modal !== "正在转写" && (
                  <button className="primary" onClick={recordVoice}>
                    {modal === "转写失败" ? "重试" : "模拟转写"}
                  </button>
                )}
                <button className="wide" onClick={close}>
                  改用文字
                </button>
              </>
            )}

            {(modal === "修改标题" || modal === "补充或纠正理解") && (
              <>
                {modal === "补充或纠正理解" && (
                  <>
                    <p>{target.title}</p>
                    <label>
                      操作类型（必填）
                      <select
                        aria-label="纠正类型"
                        value={target.kind}
                        onChange={(e) =>
                          G({ ...target, kind: e.target.value as CorrectionKind })
                        }
                      >
                        <option value="补充观察">补充观察（新增来源，不覆盖旧事实）</option>
                        <option value="事实更正">事实更正（即时停用旧事实）</option>
                        <option value="解释更正">解释更正（保留原观察，停用旧解释）</option>
                        <option value="来源撤回">来源撤回（停用该来源及衍生理解）</option>
                      </select>
                    </label>
                  </>
                )}
                <textarea
                  className="box"
                  rows={3}
                  aria-label={modal === "修改标题" ? "会话标题" : "说明内容"}
                  placeholder={
                    modal === "修改标题"
                      ? "给对话起个标题"
                      : target.kind === "补充观察"
                        ? "记录新观察到的情境与表现…"
                        : "哪里和你的经历不一样？"
                  }
                  value={value}
                  onChange={(e) => V(e.target.value)}
                />
                <button
                  disabled={!value.trim()}
                  className="primary"
                  onClick={() => {
                    if (fail("correct"))
                      return flash("提交失败，修改仍保留，请重试");
                    if (modal === "修改标题" && chat) {
                      C(
                        chats.map((x) =>
                          x.id === chat.id ? { ...x, title: value.trim() } : x,
                        ),
                      );
                    } else {
                      const k = target.k as number;
                      if (target.kind === "补充观察") {
                        setTopics((prev) =>
                          prev.map((tp) =>
                            tp.id === k
                              ? {
                                  ...tp,
                                  extraObs: [
                                    ...(tp.extraObs || []),
                                    { body: value.trim(), time: day() + " " + now() },
                                  ],
                                }
                              : tp,
                          ),
                        );
                        flash("已作为新观察补充，原观察保留");
                      } else {
                        H({
                          ...changes,
                          [k]: {
                            kind: target.kind,
                            body: value.trim(),
                            time: day() + " " + now(),
                            status: "已生效",
                          },
                        });
                        invalidate(k);
                        flash("纠正已即时生效，旧理解已停用");
                      }
                    }
                    close();
                  }}
                >
                  确认{modal === "修改标题" ? "修改" : "提交"}
                </button>
              </>
            )}
          </div>
        </div>
      )}

      {msg && (
        <div className="toast" role="status">
          {msg}
        </div>
      )}
    </>
  );
}

createRoot(root).render(<App />);
