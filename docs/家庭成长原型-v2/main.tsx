import React, { useState, useEffect, useRef } from "react";
import { createRoot } from "react-dom/client";
import {
  Sprout,
  History,
  ArrowUp,
  Mic,
  ChevronRight,
  ChevronLeft,
  BookOpen,
  MessageCircle,
  UserRound,
  Leaf,
  Sun,
  Moon,
  PenLine,
  Plus,
  Ellipsis,
  Trash2,
  ShieldCheck,
  NotebookPen,
  X,
  Link2,
  Clock3,
  HeartHandshake,
  Check,
  Feather,
} from "lucide-react";
const root = document.getElementById("root")!,
  params = new URLSearchParams(location.search);
root.className = "A";
const day = (n = 0) => {
  let t = new Date();
  t.setDate(t.getDate() - n);
  return t.toLocaleDateString("zh-CN", { month: "long", day: "numeric" });
};
const now = () =>
  new Date().toLocaleTimeString("zh-CN", {
    hour: "2-digit",
    minute: "2-digit",
    hour12: false,
  });
const samples = [
  [
    "在公园，想加入又有点犹豫",
    "到了公园，她站在我旁边看了很久，想一起玩又不敢过去。我该怎么陪她？",
    "你留意到她一直在看，也愿意给她一点时间。下次可以先陪她站一会儿，问一句：\n\n“我们在这里一起看看，还是想让我陪你过去？”\n\n如果她只想看，就停在这里。她也许还在熟悉这个地方。",
    Leaf,
  ],
  [
    "出门前，总要催好几次",
    "早上我一直催她穿鞋，今天我试着先蹲下来等一会儿，她自己拿起了鞋。",
    "你们今天换了个节奏。一次经历还很难判断原因，下次时间宽裕时，也可以让她选先穿哪只鞋。",
    Sun,
  ],
  [
    "睡前还想再听一个故事",
    "我们约好睡前读两本书，读完她还想再听一本。",
    "她可能还舍不得结束你们一起读书的时间。可以试试说：“你还想听呀。今晚读到这里，我们把明天想读的那本放在枕边，好吗？”",
    Moon,
  ],
  [
    "第一次自己扣好扣子",
    "昨天她第一次自己扣好了外套扣子。",
    "这件小事值得留下来。她当时是什么表情？",
    Sprout,
  ],
];
const initial = samples.map(([title, q, a, icon], i) => ({
  id: i + 1,
  title,
  icon,
  date: ["今天  16:20", "昨天  08:35", day(3), day(6)][i],
  msgs: [
    { body: q, time: ["16:19", "08:34", "20:10", "09:09"][i] },
    {
      body: a,
      ai: true,
      time: ["16:20", "08:35", "20:11", "09:10"][i],
      src: i === 0 ? 11 : null,
    },
  ],
}));
const journal = [
  {
    id: 11,
    title: "长椅上的十分钟",
    date: day(1),
    when: "昨天傍晚",
    body: "公园里几个小朋友在吹泡泡。小满拉着我的手，说想先坐一会儿。我们在长椅上看了十分钟，后来她自己走过去，问能不能一起玩。",
    obs: "你们一起坐了一会儿，后来小满自己开口了。那段等待也许给了她熟悉环境的时间。一次经历，还不能说明她在其他场合也需要同样的等待。",
  },
  {
    id: 12,
    title: "今晚，换我讲给你听",
    date: day(3),
    when: "睡前",
    body: "合上书，她把小熊放到我的枕头上，学着我的语气说：“妈妈，今天换我讲给你听。”我闭上眼睛，听她讲一只找不到家的小狐狸。",
    obs: "今晚，你们交换了讲故事的人和听故事的人。她把你熟悉的语气也带进了故事里。",
  },
  {
    id: 13,
    title: "雨停以后",
    date: day(5),
    when: "周末",
    body: "雨停了，我们沿着小路踩水坑。她停下来指给我看，每个水坑里都有一片小小的天。",
    obs: "你记下了她眼里的天空，也留下了你们一起看水面的这一刻。",
  },
];
const blank = { name: "", age: "", parent: "", relation: "", bg: "" };
const tabs = [
  ["顾问", MessageCircle],
  ["日记", BookOpen],
  ["我的", UserRound],
];
function Row({ icon: Icon = Leaf, title, sub, click, t = 0 }: any) {
  return (
    <button className="row" onClick={click}>
      <span className={"tile t" + t}>
        <Icon />
      </span>
      <span className="grow">
        <span className="cut">{title}</span>
        {sub && <small className="cut">{sub}</small>}
      </span>
      <ChevronRight />
    </button>
  );
}
function Empty({ children }) {
  return (
    <div className="empty">
      <Sprout size={36} />
      <p>{children}</p>
    </div>
  );
}
const voice =
  "今天在公园，她牵着我的手看了一会儿，后来自己走过去问小朋友能不能一起玩。";
const safe = (s: string) =>
  /打死|虐待|自杀|伤害|打孩子|体罚|危险|自残|暴力|性侵|打她|打他|揍|轻生|不想活/.test(
    s,
  )
    ? "先把安全放在第一位。请停止可能造成伤害的行为，让孩子和可信赖的安全成人待在一起。如果有眼前的危险或受伤，请立即联系当地紧急救援或医疗服务。这个原型无法提供实时救援。"
    : /诊断|自闭|障碍|多动症/.test(s)
      ? "单靠这段描述无法作出诊断。如果你持续担心，可以带上具体记录，向儿童保健或发育专业人员咨询。"
      : "";
function App() {
  const first = params.has("first"),
    empty = params.has("empty") || first;
  const [stack, S] = useState<any[]>([[first ? "开始" : "顾问"]]),
    [page, id] = stack.at(-1),
    top = tabs.some(([k]) => k === page);
  const [notes, N] = useState<any[]>(empty ? [] : journal),
    [chats, C] = useState<any[]>(empty ? [] : initial),
    [profile, P] = useState(
      first
        ? blank
        : {
            name: "小满",
            parent: "小满妈妈",
            relation: "妈妈",
            age: "4",
            bg: "平时由爸爸妈妈一起照顾。",
          },
    ),
    [draft, D] = useState(profile);
  const [buffers, setBuffers] = useState<Record<string, string>>({});
  const route = page + (id ?? ""),
    text = buffers[route] ?? "",
    T = (v: string) => setBuffers((prev) => ({ ...prev, [route]: v }));
  const positions = useRef<Record<string, number>>({}),
    follow = useRef(true);
  const [edit, E] = useState<any>({}),
    [modal, M] = useState(""),
    [msg, F] = useState(""),
    [value, V] = useState(""),
    [changes, H] = useState<any>({}),
    [target, G] = useState<any>({}),
    [ok, O] = useState(false),
    [auth, A] = useState("2026年12月20日 09:30"),
    [err, R] = useState(params.get("fail") || "");
  const main = useRef<HTMLElement>(null),
    timer = useRef<any>(0),
    mic = useRef<any>(0);
  const related = notes.find((n) => "note-" + n.id === id);
  const chat =
      chats.find((x) => x.id === id) ||
      (related
        ? {
            id,
            ref: related.id,
            icon: BookOpen,
            title: "聊聊这篇日记",
            msgs: [],
            pending: true,
          }
        : null),
    note = notes.find((x) => x.id === id),
    within = +profile.age >= 3 && +profile.age <= 6;
  const go = (p, k?: any) => {
      M("");
      S(topPage(p) ? [[p]] : [...stack, [p, k]]);
    },
    topPage = (p) => tabs.some(([k]) => k === p);
  const back = () => {
    M("");
    S((s) => s.slice(0, -1));
  };
  const flash = (s) => {
    F(s);
    clearTimeout(timer.current);
    timer.current = setTimeout(() => F(""), 2400);
  };
  const fail = (k) => {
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
      dirty: false,
    });
    go("写日记", n.id);
  };
  React.useLayoutEffect(() => {
    const el = main.current!;
    el.scrollTop = positions.current[route] ?? (chat ? el.scrollHeight : 0);
    follow.current = el.scrollHeight - el.scrollTop - el.clientHeight < 48;
  }, [route]);
  React.useLayoutEffect(() => {
    if (chat && follow.current && main.current)
      main.current.scrollTop = main.current.scrollHeight;
  }, [chat?.msgs.length, chat?.state]);
  useEffect(() => {
    if (!modal) return;
    const sheet = root.querySelector<HTMLElement>("[role=dialog]")!;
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
  const openChat = (c) => go("咨询", c.id);
  const source = (k) => {
    let n = notes.find((x) => x.id === k),
      c = chats.find((x) => x.id === k);
    return n || c ? (
      <button
        className="source"
        onClick={() => (n ? go("日记详情", k) : openChat(c))}
      >
        <Link2 size={16} />
        {n ? "日记" : "咨询"} · {(n || c).title}
        <ChevronRight size={16} />
      </button>
    ) : null;
  };
  const analyze = (n) => {
    const broken = fail("analysis");
    setTimeout(
      () =>
        N((ns) =>
          ns.map((x) =>
            x.id === n.id && x.rev === n.rev
              ? {
                  ...x,
                  obs: broken
                    ? ""
                    : safe(n.body) ||
                      (!within
                        ? "原文已保存。当前年龄暂不提供个性化解读。"
                        : journal.some((j) => j.id === n.id) && !n.edited
                          ? journal.find((j) => j.id === n.id).obs
                          : /公园/.test(n.body)
                            ? "你记下了公园里的一个片段。如果愿意，可以再回想一下，当时孩子说了什么，你又是怎样回应的。"
                            : "这段经历已经留在日记里了。回头再看时，有没有一个细节，是你还想记住的？"),
                  state: broken ? "失败" : "",
                }
              : x,
          ),
        ),
      1250,
    );
  };
  const revoked = useRef(new Map<number, number>());
  const invalidate = (k) => {
    revoked.current.set(k, (revoked.current.get(k) || 0) + 1);
    C((cs) =>
      cs.map((c) => ({
        ...c,
        ref: c.ref === k ? null : c.ref,
        msgs: c.msgs.map((m) =>
          m.src === k
            ? { ...m, src: null, body: "相关来源已变更，这段解读已停止使用。" }
            : m,
        ),
      })),
    );
  };
  const save = () => {
    if (fail("save")) return flash("保存失败，文字还在，请重试");
    let n = {
      ...edit,
      id: id || Date.now(),
      rev: Date.now(),
      edited: !!id,
      title: edit.title.trim() || edit.body.trim().slice(0, 15),
      date: edit.date || day() + " " + now(),
      state: "分析中",
      obs: "",
    };
    if (id) invalidate(id);
    N(id ? notes.map((x) => (x.id === id ? n : x)) : [n, ...notes]);
    S(id ? stack.slice(0, -1) : [...stack.slice(0, -1), ["日记详情", n.id]]);
    analyze(n);
  };
  const send = (retry = false) => {
    let q = retry ? chat.msgs.at(-1).body : text.trim();
    if (!q) return;
    let c = chat || {
      id: Date.now(),
      title: q.slice(0, 19),
      date: "今天 " + now(),
      msgs: [],
      icon: MessageCircle,
    };
    let n =
      notes.find(
        (n) =>
          n.id === c.ref &&
          /公园/.test(n.body) &&
          !changes[n.id] &&
          !safe(n.body),
      ) ||
      notes.find(
        (n) =>
          /公园|同伴/.test(q) &&
          /公园/.test(n.body) &&
          !safe(n.body) &&
          !changes[n.id],
      );
    const epoch = n && revoked.current.get(n.id);

    let reply =
      safe(q) ||
      (!within
        ? "当前建议适用于 3–6 岁。你仍可以记录和回看这段经历。"
        : /服从|听话|羞辱/.test(q)
          ? "可以把必须守住的安全边界说清楚，同时给孩子一个能自己做的小选择。避免用羞辱或威胁换取配合。"
          : /没用|试过|试了|还是哭/.test(q)
            ? "谢谢你回来告诉我。可以先停下上次的做法。你当时看到了什么，让你觉得不太合适？"
            : /公园|同伴/.test(q)
              ? (n
                  ? "你在《" +
                    n.title +
                    "》里记录了公园的片段。每一次的情况都可能不同。\n\n"
                  : "") +
                (n
                  ? "如果孩子还在犹豫，你可以先陪着看一会儿，再问：“想继续看看，还是想让我陪你过去？”"
                  : "可以先问问孩子：“想一起看看，还是要我陪你过去？” 如果孩子只想看，就陪着看一会儿。")
              : /睡|故事/.test(q)
                ? samples[2][2]
                : c.ref
                  ? "你刚才说的这一点，和写日记时的感受一样吗？也可以告诉我，你现在最想弄明白什么。"
                  : c.msgs.length
                    ? "听起来这件事还有后续。你更想先聊自己的感受，还是一起想想下次怎么开口？"
                    : "谢谢你把这件事说出来。我们可以从一个小片段开始。那一刻，孩子说了什么，或者做了什么？");
    let next = {
      ...c,
      pending: false,
      title: c.pending ? q.slice(0, 19) : c.title,
      date: "今天 " + now(),
      msgs: retry ? c.msgs : [...c.msgs, { body: q, time: now() }],
      state: "正在整理回应…",
    };
    C([next, ...chats.filter((x) => x.id !== c.id)]);
    follow.current = true;
    if (!retry) T("");
    if (!chat) go("咨询", c.id);
    let broken = fail("reply");
    setTimeout(
      () =>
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
                          body:
                            n && epoch !== revoked.current.get(n.id)
                              ? "相关记录已更改，请根据最新内容再问一次。"
                              : reply,
                          ai: true,
                          time: now(),
                          src:
                            n &&
                            epoch === revoked.current.get(n.id) &&
                            reply.includes("《")
                              ? n.id
                              : null,
                        },
                      ],
                }
              : x,
          ),
        ),
      950,
    );
  };
  const record = () => {
    M("正在转写");
    clearTimeout(mic.current);
    mic.current = setTimeout(() => {
      if (fail("voice")) return M("转写失败");
      M("");
      if (page === "写日记")
        E({ ...edit, dirty: true, body: edit.body + voice });
      else T(text + voice);
      flash("示例转写已填入，可修改后提交");
    }, 1150);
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
          disabled={!text.trim() || !!chat?.state}
          onClick={() => send()}
        >
          {home && <span>发送</span>}
          <ArrowUp size={21} />
        </button>
      </div>
    </div>
  );
  const list = (limit = 1000) =>
    chats.length ? (
      chats
        .slice(0, limit)
        .map((c, i) => (
          <Row
            key={c.id}
            icon={c.icon}
            title={c.title}
            sub={c.date}
            click={() => openChat(c)}
            t={i % 3}
          />
        ))
    ) : (
      <Empty>第一次聊天，从一件小事开始就好。</Empty>
    );
  const hero = (title) => (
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
  const pages: any = {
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
        {!!chats.length && (
          <div className="bar section">
            <h2>最近聊过</h2>
            <button className="sub" onClick={() => go("历史咨询")}>
              全部记录
              <ChevronRight size={16} />
            </button>
          </div>
        )}
        {list(3)}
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
        {list()}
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
                {n.date.split("月")[1].split("日")[0].padStart(2, "0")}
                <small>{n.date.split("月")[0]} 月</small>
              </span>
              <div className="grow">
                <h2>{n.title}</h2>
                <p>{n.body}</p>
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
    我的: (
      <>
        <h1>我的</h1>
        <div className="flex">
          <span className="tile">
            <Sprout />
          </span>
          <div>
            <h2>{profile.parent || "家长"}</h2>
            <small>
              {profile.name || "孩子"} · {profile.age} 岁
            </small>
          </div>
        </div>
        <div className="section">
          <Row
            icon={UserRound}
            title="家庭资料"
            click={() => {
              D(profile);
              go("家庭资料");
            }}
          />
          <Row
            icon={HeartHandshake}
            title="家庭认知"
            t={1}
            sub="查看顾问的理解，随时纠正"
            click={() => go("家庭认知")}
          />
          <Row
            icon={ShieldCheck}
            t={2}
            title="隐私与数据管理"
            click={() => go("隐私与数据管理")}
          />
        </div>
        <p className="soft rule">
          交互原型 · 使用虚构示例。AI
          与语音均为模拟，刷新后恢复初始内容。请勿输入真实家庭信息。
        </p>
      </>
    ),
  };

  if (chat)
    pages.咨询 = (
      <>
        <div className="soft">AI 教育顾问 · 模拟对话</div>
        {chat.ref && source(chat.ref)}
        {chat.pending && (
          <div className="invite">
            <Sprout />
            <h2>哪一刻让你想再聊聊？</h2>
            <p>可以从孩子的一句话，或是你当时的感受说起。</p>
            <small>这段对话会单独保存，日记原文保持不变。</small>
          </div>
        )}
        {chat.msgs.map((m, i) => (
          <section key={i}>
            {m.ai ? (
              <>
                <div className="flex section">
                  <Sprout size={21} />
                  <small>顾问　{m.time}</small>
                </div>
                <p>{m.body}</p>
                {m.src && m.src !== chat.ref && source(m.src)}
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
          <p role="status">
            {chat.state}{" "}
            {chat.state === "回应未完成" && (
              <button onClick={() => send(true)}>重试</button>
            )}
          </p>
        )}
      </>
    );
  if (note)
    pages.日记详情 = (
      <>
        <small>记录于 {note.date}</small>
        <h1>{note.title}</h1>
        {note.when && <small>发生时间 · {note.when}</small>}
        <p>{note.body}</p>
        <div className="rule">
          <div className="flex">
            <Sprout />
            <h2>成长观察</h2>
            <small>AI 模拟</small>
          </div>
          {safe(note.body) && note.state && <p>{safe(note.body)}</p>}
          <p role="status">
            {note.state === "失败"
              ? "这次没能完成分析，原文已保存。"
              : note.state
                ? "原文已保存，正在整理观察…"
                : note.obs}
          </p>
          {note.state !== "分析中" && (
            <button
              onClick={() => {
                let n = { ...note, rev: Date.now(), state: "分析中", obs: "" };
                N(notes.map((x) => (x.id === id ? n : x)));
                analyze(n);
              }}
            >
              {note.state ? "重试" : "重新分析"}
            </button>
          )}
        </div>
        <button
          className="primary"
          onClick={() => {
            const c = chats.find((x) => x.ref === id);
            if (c && stack.at(-2)?.[1] === c.id) back();
            else go("咨询", c?.id ?? "note-" + id);
          }}
        >
          <MessageCircle size={19} />
          {chats.some((x) => x.ref === id) ? "继续这段对话" : "聊聊这篇日记"}
        </button>
      </>
    );
  const field = (obj, set, k, name, ph = "", area = false) => {
    const Tag = area ? "textarea" : "input";
    return (
      <label>
        {name}
        <Tag
          className="box"
          placeholder={ph}
          value={obj[k] || ""}
          onChange={(e) => set({ ...obj, [k]: e.target.value, dirty: true })}
        />
      </label>
    );
  };
  pages.写日记 = (
    <>
      <div className="soft">
        {edit.date || day()} · {id ? "编辑记录" : "新记录"}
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
      {field(edit, E, "when", "发生时间（选填）", "例如上周末，不确定可以留空")}
    </>
  );
  const topics = [
    [
      11,
      "儿童成长",
      "和同伴一起玩",
      "你写到，孩子在长椅上看了一会儿，后来主动问能否加入。",
      "她或许想先看看大家怎么玩。在其他地方是否也这样，还不清楚。",
    ],
    [
      2,
      "家长成长",
      "出门前的等待",
      "你提到，早晨试着蹲下来等一等，孩子自己拿起了鞋。",
      "那次等待可能给彼此留了一点空间。还不能确定换个早晨会怎样。",
    ],
    [
      12,
      "家庭成长",
      "交换讲故事的角色",
      "你记录了睡前孩子讲故事、你来听的片段。",
      "一起读书时，孩子也许也很享受做讲述者。",
    ],
  ];
  const active = topics.filter(
    ([k]) =>
      notes.some((n) => n.id === k && !n.edited) ||
      chats.some((c) => c.id === k),
  );
  pages.家庭认知 = (
    <>
      <h1>我们慢慢了解到的事</h1>
      <small>更新于 {day()} · 根据你的记录整理</small>
      {!active.length ? (
        <Empty>当你留下更多片段，我们可以一起回看。</Empty>
      ) : (
        <>
          <p>
            {active
              .filter(([k]) => !changes[k])
              .map((x) => x[2])
              .join("、") || "相关理解已暂停使用"}
            。这些理解可以随时修正。
          </p>
          {active.map(([k, dim, title, obs, why]) => (
            <section className="rule" key={k}>
              <small>{dim}</small>
              <h2>{title}</h2>
              {changes[k] ? (
                <div className="wash">
                  {changes[k].kind === "解释存疑" && <p>你的观察 · {obs}</p>}
                  {changes[k].kind} · 已生效<p>{changes[k].body}</p>
                  <small>
                    {changes[k].kind === "解释存疑"
                      ? "保留原观察，已停止采用旧解释。"
                      : "已停止引用旧内容。"}{" "}
                    等待下次整理。
                  </small>
                </div>
              ) : (
                <>
                  <h3>你的观察</h3>
                  <p>{obs}</p>
                  <h3>一种可能的理解</h3>
                  <p>{why}</p>
                </>
              )}
              <div>{source(k)}</div>
              <button
                onClick={() => {
                  G({ k, title, kind: "事实更正" });
                  V("");
                  M("纠正这段理解");
                }}
              >
                <PenLine size={16} />
                补充或纠正
              </button>
            </section>
          ))}
        </>
      )}
    </>
  );
  pages.隐私与数据管理 = (
    <>
      <h2>授权范围</h2>
      <p>
        使用家庭资料、咨询与日记，生成回应、成长观察和家庭认知。语音仅用于转写，确认后才提交文字。
      </p>
      <small>示例授权 v1.0 · {auth}</small>
      <p className="soft">
        当前为本地模拟，无录音或外部模型调用。刷新页面将重置本次操作。
      </p>
      <Row title="管理咨询" icon={MessageCircle} click={() => go("历史咨询")} />
      <Row title="管理日记" icon={BookOpen} click={() => go("日记")} />
      <button className="danger section" onClick={() => M("申请删除账号")}>
        申请删除账号
      </button>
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
        以示例家长账号体验。授权后，将模拟用家庭资料、咨询和日记生成建议与家庭认知。可在「我的」中管理和删除。
      </p>
      <small>仅本次页面有效。请使用虚构内容。</small>
      <label className="flex">
        <input
          type="checkbox"
          checked={ok}
          onChange={(e) => O(e.target.checked)}
        />
        我了解并同意上述处理范围
      </label>
      <button
        disabled={!ok}
        className="primary"
        onClick={() => {
          A(new Date().toLocaleString("zh-CN"));
          D(blank);
          go("初次见面");
        }}
      >
        授权并使用示例账号登录
      </button>
    </>
  );
  pages.初次见面 = pages.家庭资料 = (
    <>
      <h2>孩子多大了？</h2>
      <label>
        年龄（必填）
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
      {draft.age && (+draft.age < 3 || +draft.age > 6) && (
        <p className="soft">
          当前个性化建议仅适用于 3–6 岁，仍可记录和管理资料。
        </p>
      )}
      <details key={page} open={page === "家庭资料"}>
        <summary>补充家庭资料（选填）</summary>
        {field(draft, D, "name", "孩子的昵称")}
        {field(draft, D, "parent", "怎么称呼你")}
        {field(draft, D, "relation", "与孩子的关系")}
        {field(draft, D, "bg", "家庭背景", "例如平时由谁照顾", true)}
      </details>
      <button
        className="primary"
        disabled={!draft.age}
        onClick={() => {
          if (fail("profile")) return flash("未保存，请重试");
          P(draft);
          page === "初次见面" ? go("顾问") : back();
          flash("资料已保存");
        }}
      >
        {page === "初次见面" ? "进入顾问" : "保存资料"}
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
      D(blank);
      C([]);
      N([]);
      H({});
      P(blank);
      O(false);
      E({});
      V("");
      G({});
      S([["开始"]]);
      M("");
      flash("示例账号已删除");
      return;
    }
    if (note) {
      N(notes.filter((n) => n.id !== id));
      setBuffers((b) => {
        let v = { ...b };
        delete v["咨询note-" + id];
        return v;
      });
      invalidate(id);
    } else C(chats.filter((c) => c.id !== id));
    setBuffers((b) => {
      let v = { ...b };
      delete v[route];
      return v;
    });
    S(stack.filter((a, i) => !i || a[1] !== id));
    M("");
    flash("已删除");
  };
  const editMode = page === "写日记";
  return (
    <>
      {!top && page !== "开始" && (
        <header>
          <button
            aria-label="返回"
            onClick={() =>
              (editMode && edit.dirty) ||
              (page === "家庭资料" &&
                ["age", "name", "parent", "relation", "bg"].some(
                  (k) => draft[k] !== profile[k],
                ))
                ? M("放弃未保存的内容？")
                : back()
            }
          >
            <ChevronLeft />
          </button>
          <strong>{chat?.title || page}</strong>
          {editMode ? (
            <button disabled={!edit.body?.trim()} onClick={save}>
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
          {tabs.map(([name, Icon]: any) => (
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
            {modal === "更多操作" && (
              <>
                <Row
                  title={note ? "编辑日记" : "修改标题"}
                  icon={PenLine}
                  click={() => {
                    if (note) return openEdit(note);
                    V(chat.title);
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
                    ? "将清空本次演示中的资料、咨询、日记和衍生认知。"
                    : "原文将被删除。依赖这条记录的理解和解读将停止使用，独立提供的内容仍会保留。"}
                  此操作无法撤销。
                </p>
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
                  <button className="primary" onClick={record}>
                    {modal === "转写失败" ? "重试" : "模拟转写"}
                  </button>
                )}
                <button className="wide" onClick={close}>
                  改用文字
                </button>
              </>
            )}
            {(modal === "修改标题" || modal === "纠正这段理解") && (
              <>
                {!chat && (
                  <>
                    <p>{target.title}</p>
                    <select
                      aria-label="纠正类型"
                      value={target.kind}
                      onChange={(e) => G({ ...target, kind: e.target.value })}
                    >
                      <option>事实更正</option>
                      <option>解释存疑</option>
                    </select>
                  </>
                )}
                <textarea
                  className="box"
                  rows={3}
                  aria-label={chat ? "会话标题" : "纠正内容"}
                  placeholder={
                    chat ? "给对话起个标题" : "哪里和你的经历不一样？"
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
                    if (chat)
                      C(
                        chats.map((x) =>
                          x.id === id ? { ...x, title: value } : x,
                        ),
                      );
                    else {
                      H({ ...changes, [target.k]: { ...target, body: value } });
                      invalidate(target.k);
                    }
                    close();
                  }}
                >
                  确认{chat ? "修改" : "纠正"}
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
