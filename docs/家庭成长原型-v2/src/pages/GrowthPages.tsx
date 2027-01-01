import React from "react";
import {
  Sparkles,
  CalendarClock,
  HeartHandshake,
  Target,
  ChevronRight,
  PenLine,
  AlertCircle,
  Trash2,
  Edit3,
} from "lucide-react";
import type {
  CognitionCorrection,
  CognitionTopic,
  GrowthEvent,
} from "../types";
import { Empty, Row, Segmented } from "../components";

export function GrowthHomePage({
  activeTopics,
  changes,
  validEvents,
  go,
}: {
  activeTopics: CognitionTopic[];
  changes: Record<number, CognitionCorrection>;
  validEvents: GrowthEvent[];
  go: (page: string, id?: any) => void;
}) {
  const effectiveTopics = activeTopics.filter(
    (t) => !changes[t.id] || changes[t.id].kind === "补充观察",
  );
  const recentChanges = effectiveTopics.slice(0, 2);

  return (
    <>
      <h1>成长</h1>
      <p className="soft">
        基于当前有效记录整理的描述性回看，无评分、排名或人格标签，也不自动布置任务。
      </p>

      <div className="section">
        <div className="bar">
          <h2>近期有效变化</h2>
          <small>来自有效认知投影</small>
        </div>
        {recentChanges.length ? (
          <div className="metaList">
            {recentChanges.map((tp) => (
              <button
                key={tp.id}
                className="metaItem"
                style={{ textAlign: "left", width: "100%", display: "block" }}
                onClick={() => go("认知主题详情", tp.id)}
              >
                <div className="bar">
                  <strong>{tp.title}</strong>
                  <ChevronRight size={16} />
                </div>
                <small>
                  {tp.dim} · {tp.domain}
                </small>
                <p style={{ margin: "6px 0 0", fontSize: 14 }}>{tp.change}</p>
              </button>
            ))}
          </div>
        ) : (
          <Empty>暂无近期变化，保持未知。记录日常片段后会在这里自然浮现。</Empty>
        )}
      </div>

      <div className="section">
        <h2>成长档案与实践</h2>
        <Row
          icon={HeartHandshake}
          title="成长画像"
          sub={`${effectiveTopics.length} 个主题 · 只读描述性投影`}
          click={() => go("成长画像")}
        />
        <Row
          icon={CalendarClock}
          t={1}
          title="成长时间线"
          sub={`${validEvents.length} 条有效事件 · 未知时间单列`}
          click={() => go("成长时间线")}
        />
        <Row
          icon={Target}
          t={2}
          title="实践计划与复盘"
          sub="家长确认启动 · 无儿童打卡"
          click={() => go("计划列表")}
        />
      </div>
    </>
  );
}

export function GrowthPortraitPage({
  activeTopics,
  changes,
  go,
}: {
  activeTopics: CognitionTopic[];
  changes: Record<number, CognitionCorrection>;
  go: (page: string, id?: any) => void;
}) {
  const dims: ("儿童成长" | "家长成长" | "家庭成长")[] = [
    "儿童成长",
    "家长成长",
    "家庭成长",
  ];
  return (
    <>
      <div className="notice noticeSafe">
        成长画像是当前有效家庭认知的<strong>只读描述性投影</strong>，无独立写入口、无分数或标签。点开任一主题将进入同一认知详情页核对来源或纠错。
      </div>
      {!activeTopics.length ? (
        <Empty>暂无有效资料，保持未知。</Empty>
      ) : (
        dims.map((dim) => {
          const list = activeTopics.filter((t) => t.dim === dim);
          return (
            <section key={dim}>
              <div className="dimHeader">
                <h2>{dim}</h2>
                <small>{list.length ? `${list.length} 个主题` : "保持未知"}</small>
              </div>
              {list.length ? (
                list.map((tp) => {
                  const ch = changes[tp.id];
                  return (
                    <Row
                      key={tp.id}
                      icon={Sparkles}
                      t={dim === "儿童成长" ? 0 : dim === "家长成长" ? 1 : 2}
                      title={tp.title}
                      sub={
                        ch && ch.kind !== "补充观察"
                          ? `${ch.kind} · 已同步停用旧投影`
                          : `${tp.domain} · ${tp.obs.slice(0, 26)}…`
                      }
                      click={() => go("认知主题详情", tp.id)}
                    />
                  );
                })
              ) : (
                <p className="soft">当前无记录，保持未知。</p>
              )}
            </section>
          );
        })
      )}
    </>
  );
}

export function GrowthTimelinePage({
  validEvents,
  domainFilter,
  setDomainFilter,
  timeFilter,
  setTimeFilter,
  go,
}: {
  validEvents: GrowthEvent[];
  domainFilter: string;
  setDomainFilter: (v: string) => void;
  timeFilter: "all" | "known" | "unknown";
  setTimeFilter: (v: "all" | "known" | "unknown") => void;
  go: (page: string, id?: any) => void;
}) {
  const domains = [
    "全部",
    ...Array.from(new Set(validEvents.map((e) => e.domain))),
  ];

  const filtered = validEvents.filter((e) => {
    if (domainFilter !== "全部" && e.domain !== domainFilter) return false;
    if (timeFilter === "known" && e.timePrecision === "unknown") return false;
    if (timeFilter === "unknown" && e.timePrecision !== "unknown") return false;
    return true;
  });

  const knownEvents = filtered.filter((e) => e.timePrecision !== "unknown");
  const unknownEvents = filtered.filter((e) => e.timePrecision === "unknown");

  return (
    <>
      <p className="soft">
        按事件实际发生时间投影，不由摘要反推历史；未知发生时间单独分组展示。
      </p>

      <div className="chipScroll" role="group" aria-label="按领域筛选">
        {domains.map((d) => (
          <button
            key={d}
            className={"chip " + (domainFilter === d ? "" : "chipSoft")}
            aria-pressed={domainFilter === d}
            onClick={() => setDomainFilter(d)}
          >
            {d}
          </button>
        ))}
      </div>

      <Segmented<"all" | "known" | "unknown">
        ariaLabel="按时间精度筛选"
        value={timeFilter}
        onChange={setTimeFilter}
        options={[
          { value: "all", label: "全部时间" },
          { value: "known", label: "已知时间" },
          { value: "unknown", label: "时间未知" },
        ]}
      />

      {!filtered.length ? (
        <Empty>
          当前筛选下没有匹配的成长事件。
          <div style={{ marginTop: 12 }}>
            <button
              className="ghost"
              onClick={() => {
                setDomainFilter("全部");
                setTimeFilter("all");
              }}
            >
              清除筛选条件
            </button>
          </div>
        </Empty>
      ) : (
        <>
          {knownEvents.length > 0 && (
            <section>
              <div className="dimHeader">
                <h2>按发生时间</h2>
                <small>{knownEvents.length} 条</small>
              </div>
              {knownEvents.map((ev) => (
                <Row
                  key={ev.id}
                  icon={CalendarClock}
                  t={ev.subject === "主要儿童" ? 0 : ev.subject === "家长" ? 1 : 2}
                  title={ev.title}
                  sub={`${ev.occurredAt}（${ev.timePrecision === "exact" ? "精确" : "近似"}） · ${ev.subject} · ${ev.kind}`}
                  click={() => go("成长事件详情", ev.id)}
                />
              ))}
            </section>
          )}

          {unknownEvents.length > 0 && (
            <section>
              <div className="dimHeader">
                <h2>发生时间未知</h2>
                <small>单列展示 · 不以记录时间冒充</small>
              </div>
              {unknownEvents.map((ev) => (
                <Row
                  key={ev.id}
                  icon={AlertCircle}
                  t={1}
                  title={ev.title}
                  sub={
                    ev.suspectedDuplicateOf
                      ? `疑似重复（不累计） · 记录于 ${ev.recordedAt}`
                      : `时间未知 · 记录于 ${ev.recordedAt} · ${ev.subject}`
                  }
                  click={() => go("成长事件详情", ev.id)}
                />
              ))}
            </section>
          )}
        </>
      )}
    </>
  );
}

export function GrowthEventDetailPage({
  event,
  sourceLink,
  onAddObs,
  onCorrectEvent,
  onRevokeEvent,
}: {
  event: GrowthEvent;
  sourceLink: (id: number) => React.ReactNode;
  onAddObs: (ev: GrowthEvent) => void;
  onCorrectEvent: (ev: GrowthEvent) => void;
  onRevokeEvent: (ev: GrowthEvent) => void;
}) {
  return (
    <>
      <div className="chipRow">
        <span className="badge">{event.subject}</span>
        <span className="badge badgeSoft">{event.kind}</span>
        <span className="badge badgeSoft">{event.domain}</span>
        {event.suspectedDuplicateOf && (
          <span className="badge badgeWarn">疑似重复 · 不累计计数</span>
        )}
      </div>
      <h1>{event.title}</h1>
      <small>
        发生时间：
        {event.timePrecision === "unknown"
          ? "未知（不以记录时间冒充）"
          : `${event.occurredAt}（${event.timePrecision === "exact" ? "精确" : "近似"}）`}
      </small>
      <div>
        <small>
          记录时间：{event.recordedAt} · 来源视角：{event.reporter}
        </small>
      </div>

      <h3 className="rule">事件描述</h3>
      <p>{event.desc}</p>

      {event.extraObs && event.extraObs.length > 0 && (
        <div className="rule">
          <h3>补充观察（独立新来源，未篡改原文）</h3>
          <div className="metaList">
            {event.extraObs.map((ex, i) => (
              <div className="metaItem" key={i}>
                <small>
                  主体：{ex.subject} · 发生时间：{ex.when || "未知"} · 补充于 {ex.time}
                </small>
                <p>{ex.body}</p>
              </div>
            ))}
          </div>
        </div>
      )}

      <div className="rule">
        <h3>关联原始来源（{event.sourceIds.length}）</h3>
        <div className="metaList">
          {event.sourceIds.map((sid) => (
            <div key={sid}>{sourceLink(sid)}</div>
          ))}
        </div>
      </div>

      <div className="stackBtns rule">
        <button className="primary" onClick={() => onAddObs(event)}>
          <PenLine size={18} />
          补充新观察
        </button>
        <button className="ghost" onClick={() => onCorrectEvent(event)}>
          <Edit3 size={17} />
          对事件发起纠错或异议
        </button>
        <button className="ghost danger" onClick={() => onRevokeEvent(event)}>
          <Trash2 size={17} />
          撤回本人来源（停用该事件）
        </button>
      </div>
    </>
  );
}
