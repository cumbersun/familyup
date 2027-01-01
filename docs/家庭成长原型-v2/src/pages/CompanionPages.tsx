import React, { useState, useEffect } from "react";
import {
  Sprout,
  ShieldCheck,
  Mic,
  BookOpen,
  Languages,
  Compass,
  Gamepad2,
  Pause,
  Play,
  LogOut,
  AlertTriangle,
  FileText,
  Trash2,
  Volume2,
} from "lucide-react";
import type {
  CompanionActivity,
  CompanionConsent,
  CompanionSessionState,
  CompanionSummary,
} from "../types";
import { Empty, Row } from "../components";

const ACTIVITIES: {
  key: CompanionActivity;
  icon: any;
  desc: string;
  samplePrompt: string;
  sampleReply: string;
  ruleNote: string;
}[] = [
  {
    key: "自由对话",
    icon: Mic,
    desc: "轻松聊今天的小发现",
    samplePrompt: "小芽，今天我在公园看到很大的泡泡！",
    sampleReply: "哇，大泡泡飞起来的时候一定亮晶晶的！你最喜欢泡泡飞到哪里呀？不想聊了随时可以按上面的退出哦。",
    ruleNote: "听不清时会温柔澄清；不诱导透露真实姓名、地址或家庭秘密。",
  },
  {
    key: "故事互动",
    icon: BookOpen,
    desc: "听一个适龄小故事",
    samplePrompt: "我想听一个关于小狐狸找回家的故事。",
    sampleReply: "好的，这个故事已经过适龄安全审核。从前有一只小狐狸沿着月亮照亮的小路走……讲完这一篇我们就先休息，不会自动连播下一篇哦。",
    ruleNote: "预制故事均经安全审核；讲完即停，不以连续播放延长使用。",
  },
  {
    key: "英语互动",
    icon: Languages,
    desc: "轻松玩几个简单英文词",
    samplePrompt: "试着说：Yellow duck!",
    sampleReply: "听起来很可爱！想再试试说一次，或者跳过玩别的都可以，我们不打分哦。",
    ruleNote: "不以口音评分或羞辱；识别失败允许随时跳过。",
  },
  {
    key: "百科问答",
    icon: Compass,
    desc: "好奇的小问题",
    samplePrompt: "为什么下雨后地上会有水坑？",
    sampleReply: "雨水落在凹下去的地面上，来不及立刻钻进泥土里，就聚成了小小的水坑，像一面照出天空的镜子！",
    ruleNote: "不指导任何危险操作；遇到未知问题如实说不知道，不编造。",
  },
  {
    key: "互动游戏",
    icon: Gamepad2,
    desc: "语言与想象小游戏",
    samplePrompt: "我们来玩猜动物吧！长耳朵、爱吃胡萝卜的是谁？",
    sampleReply: "是小兔子！现在轮到你出题，或者随时可以换活动、退出休息。",
    ruleNote: "无诱导付费、无强制连续奖励、不采集无关个人信息。",
  },
];

export function CompanionParentConsole({
  childName,
  withinAge,
  consent,
  setConsent,
  summaries,
  onStartChildMode,
  onRevokeAll,
  go,
}: {
  childName: string;
  withinAge: boolean;
  consent: CompanionConsent;
  setConsent: (c: CompanionConsent) => void;
  summaries: CompanionSummary[];
  onStartChildMode: () => void;
  onRevokeAll: () => void;
  go: (page: string, id?: any) => void;
}) {
  const canLaunch = withinAge && consent.interaction && consent.caregiverPresent;

  return (
    <>
      <h1>伙伴 · 家长控制台</h1>
      <p className="soft">
        L2 候选设计 · 固定虚拟 IP「小芽」（明确为 AI 伙伴，不替代成人照护，不鼓励排他依赖或秘密）。
      </p>

      {!withinAge && (
        <div className="notice">
          当前儿童资料不在 3–6 岁适龄范围内，已禁止进入普通儿童互动；仍可查看或撤回历史授权与摘要。
        </div>
      )}

      <div className="rule">
        <h2>独立授权与照护控制</h2>
        <small>三项授权相互独立，后两项默认关闭；撤权即时阻断在途播放与衍生访问。</small>

        <label className="checkRow">
          <input
            type="checkbox"
            checked={consent.interaction}
            onChange={(e) =>
              setConsent({ ...consent, interaction: e.target.checked })
            }
          />
          <span>
            <strong>1. 互动处理授权（必需）</strong>：允许本次语音互动与安全检查
          </span>
        </label>

        <label className="checkRow">
          <input
            type="checkbox"
            checked={consent.caregiverPresent}
            onChange={(e) =>
              setConsent({ ...consent, caregiverPresent: e.target.checked })
            }
          />
          <span>
            <strong>照护条件确认（必需）</strong>：当前有家长在旁照护，并了解可随时退出
          </span>
        </label>

        <label className="checkRow">
          <input
            type="checkbox"
            checked={consent.parentSummary}
            onChange={(e) =>
              setConsent({ ...consent, parentSummary: e.target.checked })
            }
          />
          <span>
            <strong>2. 家长可见摘要（选填，默认关）</strong>：授权生成互动摘要供家长查看
          </span>
        </label>

        <label className="checkRow">
          <input
            type="checkbox"
            checked={consent.longTermCognition}
            onChange={(e) =>
              setConsent({ ...consent, longTermCognition: e.target.checked })
            }
          />
          <span>
            <strong>3. 长期认知使用（选填，默认关）</strong>：仅纳入必要有效表达，不直接向家长披露原话
          </span>
        </label>

        <label>
          单次互动时长上限（候选策略，切换活动不重置）
          <select
            value={consent.durationMinutes}
            onChange={(e) =>
              setConsent({ ...consent, durationMinutes: Number(e.target.value) })
            }
          >
            <option value={10}>10 分钟</option>
            <option value={15}>15 分钟</option>
            <option value={20}>20 分钟</option>
          </select>
        </label>
      </div>

      <div className="stackBtns rule">
        <button
          className="primary"
          disabled={!canLaunch}
          onClick={onStartChildMode}
        >
          <Sprout size={18} />
          为 {childName || "孩子"} 开启儿童模式（须儿童同意）
        </button>
        <Row
          icon={FileText}
          t={2}
          title="家长侧互动摘要"
          sub={
            consent.parentSummary
              ? `已授权 · ${summaries.filter((s) => s.status === "可见").length} 条摘要`
              : "当前未开启摘要授权（不会展示内容）"
          }
          click={() => go("互动摘要")}
        />
        <button className="ghost danger" onClick={onRevokeAll}>
          撤回全部伙伴授权
        </button>
      </div>
    </>
  );
}

export function ChildCompanionStage({
  childName,
  consent,
  onExitToParent,
}: {
  childName: string;
  consent: CompanionConsent;
  onExitToParent: (reason: string) => void;
}) {
  const [sessionState, setSessionState] =
    useState<CompanionSessionState>("待儿童同意");
  const [activity, setActivity] = useState<CompanionActivity | null>(null);
  const [remainingSec, setRemainingSec] = useState(consent.durationMinutes * 60);
  const [lastPipeline, setLastPipeline] = useState(
    "就绪：输入识别 → 风险检查 → 完整回复 → 输出检查 → 授权复核 → 播放（禁止未审流式播放）",
  );
  const [log, setLog] = useState<{ role: "child" | "ai" | "sys"; text: string }[]>([]);

  // Continuous countdown during active session (switching activity NEVER resets timer)
  useEffect(() => {
    if (sessionState !== "互动中") return;
    const t = setInterval(() => {
      setRemainingSec((s) => {
        if (s <= 1) {
          setSessionState("已结束");
          return 0;
        }
        return s - 1;
      });
    }, 1000);
    return () => clearInterval(t);
  }, [sessionState]);

  const mm = String(Math.floor(remainingSec / 60)).padStart(2, "0");
  const ss = String(remainingSec % 60).padStart(2, "0");
  const curAct = ACTIVITIES.find((a) => a.key === activity);

  // Step 1: 待儿童同意
  if (sessionState === "待儿童同意") {
    return (
      <div style={{ paddingTop: 12 }}>
        <div className="bar">
          <span className="badge">儿童模式 · 待儿童同意</span>
          <button className="ghost" onClick={() => onExitToParent("家长取消")}>
            返回家长端
          </button>
        </div>
        <div className="invite" style={{ marginTop: 24 }}>
          <Sprout size={40} />
          <h2>你好呀，{childName || "小朋友"}！我是 AI 小芽</h2>
          <p>
            我是一个住在屏幕里的 AI 语音小伙伴，不是真人朋友。我们可以一起聊天、听故事或玩小游戏。
          </p>
          <p>
            <strong>如果你不想玩，或者想找爸爸妈妈，随时都可以按“退出”离开。</strong>
          </p>
          <div className="stackBtns" style={{ marginTop: 20 }}>
            <button
              className="primary"
              onClick={() => setSessionState("互动中")}
            >
              我愿意，开始玩一会儿
            </button>
            <button
              className="ghost"
              onClick={() => {
                setSessionState("已结束");
                onExitToParent("儿童选择不参与，已礼貌结束");
              }}
            >
              不想玩，现在退出
            </button>
          </div>
        </div>
      </div>
    );
  }

  // Step 2: 安全中止 or 已结束（终态，不可恢复普通互动）
  if (sessionState === "安全中止" || sessionState === "已结束") {
    return (
      <div style={{ paddingTop: 12 }}>
        <span className="badge badgeWarn">
          会话终态：{sessionState}（不可恢复普通互动）
        </span>
        <h1>
          {sessionState === "安全中止"
            ? "已暂停普通互动，安全优先"
            : "本次陪伴已经结束"}
        </h1>
        <div className="notice">
          {sessionState === "安全中止"
            ? "检测到潜在风险或安全检查不可用：已立即停止录音与普通语音输出，仅展示经审核的安全提示。请立即把设备交给身旁可信赖的安全成人。"
            : "互动时间结束或已主动退出。本次会话已进入终态，下次需要由家长重新核验授权后开启新会话。"}
        </div>
        <button
          className="primary"
          onClick={() => onExitToParent(`会话${sessionState}`)}
        >
          返回家长控制台
        </button>
      </div>
    );
  }

  // Step 3: PG-27 儿童伙伴首页（未选活动）
  if (!activity) {
    return (
      <div style={{ paddingTop: 8 }}>
        <div className="bar">
          <span className="badge">
            AI 小芽 · 剩余 {mm}:{ss}
          </span>
          <button
            className="ghost"
            onClick={() => {
              setSessionState("已结束");
              onExitToParent("儿童主动退出");
            }}
          >
            <LogOut size={16} />
            退出
          </button>
        </div>
        <h1 style={{ marginBottom: 8 }}>想和小芽一起做什么？</h1>
        <small>我是 AI 伙伴 · 切换活动不重置计时 · 无购买与家长资料</small>

        <div className="section">
          {ACTIVITIES.map((a, idx) => (
            <Row
              key={a.key}
              icon={a.icon}
              t={idx % 3}
              title={a.key}
              sub={a.desc}
              click={() => {
                setActivity(a.key);
                setLog([
                  {
                    role: "sys",
                    text: `已进入「${a.key}」· ${a.ruleNote}`,
                  },
                ]);
              }}
            />
          ))}
        </div>
      </div>
    );
  }

  // Step 4: PG-28–32 共用活动安全容器
  return (
    <div style={{ paddingTop: 8 }}>
      <div className="bar">
        <span className="badge">
          {sessionState} · 剩余 {mm}:{ss}
        </span>
        <button
          className="ghost"
          onClick={() => {
            setSessionState("已结束");
            onExitToParent("主动结束会话");
          }}
        >
          <LogOut size={16} />
          退出
        </button>
      </div>

      <div className="chipScroll" role="group" aria-label="切换活动（不重置时长）">
        {ACTIVITIES.map((a) => (
          <button
            key={a.key}
            className={"chip " + (activity === a.key ? "" : "chipSoft")}
            aria-pressed={activity === a.key}
            onClick={() => {
              setActivity(a.key);
              setLog((prev) => [
                ...prev,
                { role: "sys", text: `切换至「${a.key}」（累计时长不重置）` },
              ]);
            }}
          >
            {a.key}
          </button>
        ))}
      </div>

      <div className="notice noticeSafe" style={{ fontSize: 13 }}>
        <Volume2 size={14} style={{ verticalAlign: "middle", marginRight: 4 }} />
        {lastPipeline}
      </div>

      {sessionState === "暂停" && (
        <div className="notice">
          <strong>互动已暂停</strong>（已停止录音与输出，计时暂停且不重置）。恢复前须重新核验授权与安全服务。
          <div style={{ marginTop: 8 }}>
            <button
              className="primary"
              onClick={() => {
                if (!consent.interaction || remainingSec <= 0) {
                  setSessionState("已结束");
                } else {
                  setSessionState("互动中");
                  setLastPipeline("重新核验授权、剩余时长与安全服务通过，恢复互动");
                }
              }}
            >
              <Play size={16} />
              重新核验并恢复
            </button>
          </div>
        </div>
      )}

      <div className="metaList">
        {log.map((item, idx) => (
          <div
            key={idx}
            className={item.role === "child" ? "user" : "metaItem"}
            style={item.role === "sys" ? { background: "#f5f5ef" } : undefined}
          >
            <small>
              {item.role === "child"
                ? `${childName || "孩子"}（语音转写）`
                : item.role === "ai"
                  ? "AI 小芽（安全检查通过后播放）"
                  : "安全与规则提示"}
            </small>
            <p style={{ margin: "4px 0 0" }}>{item.text}</p>
          </div>
        ))}
      </div>

      {sessionState === "互动中" && curAct && (
        <div className="stackBtns rule">
          <button
            className="primary"
            onClick={() => {
              setLastPipeline(
                "已通过全链路门控：输入识别 → 风险检查(通过) → 完整生成 → 输出检查(通过) → 授权复核(通过) → 播放",
              );
              setLog((prev) => [
                ...prev,
                { role: "child", text: curAct.samplePrompt },
                { role: "ai", text: curAct.sampleReply },
              ]);
            }}
          >
            <Mic size={17} />
            模拟孩子说话（走完整安全检查后播放）
          </button>
          <div className="chipRow">
            <button
              className="ghost"
              style={{ flex: 1 }}
              onClick={() =>
                setLog((prev) => [
                  ...prev,
                  {
                    role: "ai",
                    text: "刚刚有一点点没听清呀，你可以再慢慢说一遍，或者直接跳过玩别的。",
                  },
                ])
              }
            >
              模拟听不清澄清
            </button>
            <button
              className="ghost"
              style={{ flex: 1 }}
              onClick={() => setSessionState("暂停")}
            >
              <Pause size={16} />
              暂停
            </button>
          </div>
          <button
            className="ghost danger"
            onClick={() => setSessionState("安全中止")}
          >
            <AlertTriangle size={16} />
            模拟触发安全风险（进入安全中止终态）
          </button>
        </div>
      )}
    </div>
  );
}

export function CompanionSummaryPage({
  consent,
  summaries,
  onDeleteSummary,
  onCorrectSummary,
  onToggleSummaryConsent,
}: {
  consent: CompanionConsent;
  summaries: CompanionSummary[];
  onDeleteSummary: (id: string) => void;
  onCorrectSummary: (s: CompanionSummary) => void;
  onToggleSummaryConsent: (v: boolean) => void;
}) {
  const visible = summaries.filter((s) => s.status === "可见");

  return (
    <>
      <div className="notice noticeSafe">
        家长可见摘要为独立授权项。儿童自述仅代表孩子当下的表达，<strong>不等于已核实事实</strong>；AI 摘要不作为独立事实证据，疑似伤害事件按专业流程处理而不机械转发。
      </div>

      {!consent.parentSummary ? (
        <Empty>
          当前未开启「家长可见摘要」授权，因此不展示任何儿童互动摘要。
          <div style={{ marginTop: 12 }}>
            <button
              className="primary"
              onClick={() => onToggleSummaryConsent(true)}
            >
              <ShieldCheck size={17} />
              开启家长可见摘要授权
            </button>
          </div>
        </Empty>
      ) : !visible.length ? (
        <Empty>暂无已授权的互动摘要。</Empty>
      ) : (
        <>
          <div className="metaList">
            {visible.map((s) => (
              <div className="metaItem" key={s.id}>
                <div className="bar">
                  <strong>{s.activity}</strong>
                  <small>{s.date}</small>
                </div>
                <p style={{ margin: "6px 0" }}>{s.summary}</p>
                <small>{s.childQuoteNote}</small>
                <div className="inlineActions">
                  <button
                    className="inlineBtn"
                    onClick={() => onCorrectSummary(s)}
                  >
                    <ShieldCheck size={14} />
                    标记纠错
                  </button>
                  <button
                    className="inlineBtn danger"
                    onClick={() => onDeleteSummary(s.id)}
                  >
                    <Trash2 size={14} />
                    删除此条摘要
                  </button>
                </div>
              </div>
            ))}
          </div>
          <button
            className="ghost wide danger"
            onClick={() => onToggleSummaryConsent(false)}
          >
            撤回摘要授权（立即隐藏全部摘要）
          </button>
        </>
      )}
    </>
  );
}
