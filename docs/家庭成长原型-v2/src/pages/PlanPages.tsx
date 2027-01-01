import React, { useState } from "react";
import {
  Target,
  Plus,
  Pause,
  Play,
  CheckCircle2,
  XCircle,
  Edit3,
  ClipboardList,
  AlertTriangle,
  Link2,
  RotateCcw,
} from "lucide-react";
import type {
  CognitionTopic,
  DiaryNote,
  ChatThread,
  PlanFeedback,
  PlanStatus,
  PracticePlan,
} from "../types";
import { Empty, Row, Segmented } from "../components";

export function PlanListPage({
  plans,
  statusFilter,
  setStatusFilter,
  onNewPlan,
  go,
}: {
  plans: PracticePlan[];
  statusFilter: string;
  setStatusFilter: (v: string) => void;
  onNewPlan: () => void;
  go: (page: string, id?: any) => void;
}) {
  const filters = ["全部", "进行中", "草稿", "已暂停", "已结束"];
  const filtered = plans.filter((p) => {
    if (statusFilter === "全部") return true;
    if (statusFilter === "已结束") return p.status === "已完成" || p.status === "已终止";
    return p.status === statusFilter;
  });

  return (
    <>
      <p className="soft">
        所有实践计划均须家长主动确认后才启动，不要求儿童打卡，也不以完成代表能力达标。
      </p>

      <div className="chipScroll" role="group" aria-label="按计划状态筛选">
        {filters.map((f) => (
          <button
            key={f}
            className={"chip " + (statusFilter === f ? "" : "chipSoft")}
            aria-pressed={statusFilter === f}
            onClick={() => setStatusFilter(f)}
          >
            {f}
          </button>
        ))}
      </div>

      {!filtered.length ? (
        <Empty>
          当前没有该状态的实践计划。AI 不会自动创建计划，你可以随时从日常困惑中发起。
        </Empty>
      ) : (
        filtered.map((p) => {
          const lastFb = p.feedbacks[0];
          return (
            <Row
              key={p.id}
              icon={Target}
              t={p.status === "进行中" ? 0 : p.status === "已暂停" ? 1 : 2}
              title={p.title}
              sub={`${p.subject} · v${p.currentVersion} · ${
                lastFb ? `最近反馈 ${lastFb.createdAt}` : "暂无实践反馈"
              }`}
              meta={p.status}
              click={() => go("计划详情", p.id)}
            />
          );
        })
      )}

      <div className="stackBtns rule">
        <button className="primary" onClick={onNewPlan}>
          <Plus size={18} />
          新建实践计划
        </button>
        <button className="ghost" onClick={() => go("成长复盘")}>
          <ClipboardList size={17} />
          主动查看成长复盘
        </button>
      </div>
    </>
  );
}

export function PlanEditPage({
  draft,
  setDraft,
  isNewVersion,
  onSaveDraft,
  onConfirmStart,
}: {
  draft: {
    id?: string;
    title: string;
    subject: "主要儿童" | "家长" | "家庭";
    goal: string;
    scenario: string;
    strategy: string;
    observePoint: string;
    stopCondition: string;
    cycle: string;
    reason: string;
  };
  setDraft: (v: any) => void;
  isNewVersion: boolean;
  onSaveDraft: () => void;
  onConfirmStart: () => void;
}) {
  const ready =
    draft.title.trim() &&
    draft.goal.trim() &&
    draft.scenario.trim() &&
    draft.strategy.trim() &&
    draft.observePoint.trim() &&
    draft.stopCondition.trim();

  return (
    <>
      {isNewVersion ? (
        <div className="notice">
          <strong>修改已启动计划将生成新版本（INV-11）</strong>：确认后原子关闭当前版本并启用新版本，历史反馈仍保留在原版本下，不追溯改写。
        </div>
      ) : (
        <p className="soft">
          草稿允许不完整保存；确认启动前须明确可观察目标与停止条件，尊重儿童意愿。
        </p>
      )}

      <label>
        计划标题（启动必填）
        <input
          placeholder="例如：出门前放慢节奏，用等待替代催促"
          value={draft.title}
          onChange={(e) => setDraft({ ...draft, title: e.target.value })}
        />
      </label>

      <label>
        主体（启动必填）
        <select
          value={draft.subject}
          onChange={(e) => setDraft({ ...draft, subject: e.target.value })}
        >
          <option value="家长">家长</option>
          <option value="主要儿童">主要儿童</option>
          <option value="家庭">家庭</option>
        </select>
      </label>

      <label>
        目标描述（可观察且尊重自主性，启动必填）
        <textarea
          className="box"
          rows={2}
          placeholder="想尝试什么具体改变？"
          value={draft.goal}
          onChange={(e) => setDraft({ ...draft, goal: e.target.value })}
        />
      </label>

      <label>
        适用情境（启动必填）
        <input
          placeholder="例如：工作日早晨出门穿鞋环节"
          value={draft.scenario}
          onChange={(e) => setDraft({ ...draft, scenario: e.target.value })}
        />
      </label>

      <label>
        自然生活策略（启动必填）
        <textarea
          className="box"
          rows={2}
          placeholder="打算怎么温和地尝试？"
          value={draft.strategy}
          onChange={(e) => setDraft({ ...draft, strategy: e.target.value })}
        />
      </label>

      <label>
        观察重点（启动必填）
        <input
          placeholder="留意孩子和自己哪些具体反应？"
          value={draft.observePoint}
          onChange={(e) => setDraft({ ...draft, observePoint: e.target.value })}
        />
      </label>

      <label>
        停止条件（安全边界，启动必填）
        <textarea
          className="box"
          rows={2}
          placeholder="出现什么情况就立即暂停或调整？"
          value={draft.stopCondition}
          onChange={(e) => setDraft({ ...draft, stopCondition: e.target.value })}
        />
      </label>

      <label>
        试行周期（选填）
        <input
          placeholder="例如：试行 1 周，随时可停"
          value={draft.cycle}
          onChange={(e) => setDraft({ ...draft, cycle: e.target.value })}
        />
      </label>

      {isNewVersion && (
        <label>
          本次目标调整原因（选填）
          <input
            placeholder="例如：根据上次反馈调低了步子"
            value={draft.reason}
            onChange={(e) => setDraft({ ...draft, reason: e.target.value })}
          />
        </label>
      )}

      <div className="stackBtns rule">
        <button className="primary" disabled={!ready} onClick={onConfirmStart}>
          {isNewVersion ? "确认发布新版本" : "家长确认并启动计划"}
        </button>
        {!isNewVersion && (
          <button
            className="ghost"
            disabled={!draft.title.trim() && !draft.goal.trim()}
            onClick={onSaveDraft}
          >
            仅保存为草稿（暂不生效）
          </button>
        )}
      </div>
    </>
  );
}

export function PlanDetailPage({
  plan,
  onEditPlan,
  onOpenFeedback,
  onChangeStatus,
  onOpenReview,
}: {
  plan: PracticePlan;
  onEditPlan: (p: PracticePlan) => void;
  onOpenFeedback: (p: PracticePlan) => void;
  onChangeStatus: (p: PracticePlan, next: PlanStatus) => void;
  onOpenReview: () => void;
}) {
  const curVer =
    plan.versions.find((v) => v.version === plan.currentVersion) ||
    plan.versions[0];
  const hasAdverse = plan.feedbacks.some(
    (fb) => fb.adverseEffect && fb.adverseEffect.trim().length > 0,
  );
  const isTerminal = plan.status === "已完成" || plan.status === "已终止";

  return (
    <>
      <div className="chipRow">
        <span
          className={
            "badge " +
            (plan.status === "进行中"
              ? ""
              : plan.status === "已暂停"
                ? "badgeWarn"
                : "badgeSoft")
          }
        >
          {plan.status}
        </span>
        <span className="badge badgeSoft">
          {plan.subject} · 目标 v{plan.currentVersion}
        </span>
        {plan.cycle && <span className="badge badgeSoft">{plan.cycle}</span>}
      </div>

      <h1>{plan.title}</h1>

      {hasAdverse && plan.status === "进行中" && (
        <div className="notice">
          <div className="flex" style={{ gap: 6, marginBottom: 4 }}>
            <AlertTriangle size={16} />
            <strong>收到负面反应反馈</strong>
          </div>
          建议先暂停或调整策略，不强制坚持。
          <div style={{ marginTop: 8 }}>
            <button
              className="ghost"
              onClick={() => onChangeStatus(plan, "已暂停")}
            >
              立即暂停计划
            </button>
          </div>
        </div>
      )}

      {isTerminal && (
        <div className="notice noticeSafe">
          本计划已处于终态（{plan.status}）。
          {plan.status === "已完成"
            ? "“完成”仅表示家长结束本轮实践，不等于儿童能力达标。"
            : "已停止后续实践。"}
          如需继续，请新建计划。
        </div>
      )}

      <h3>当前目标（v{curVer.version} · {curVer.startedAt}）</h3>
      <p>{curVer.goal}</p>

      <h3>适用情境与自然策略</h3>
      <p>
        {curVer.scenario}：{curVer.strategy}
      </p>

      <h3>观察重点</h3>
      <p>{curVer.observePoint}</p>

      <div className="notice">
        <strong>停止条件（安全边界）</strong>：{curVer.stopCondition}
      </div>

      {plan.versions.length > 1 && (
        <details>
          <summary>查看历史目标版本（共 {plan.versions.length} 个版本）</summary>
          <div className="metaList">
            {plan.versions
              .filter((v) => v.version !== plan.currentVersion)
              .map((v) => (
                <div className="metaItem" key={v.version}>
                  <strong>
                    v{v.version}（{v.startedAt} ~ {v.endedAt || "已关闭"}）
                  </strong>
                  <p style={{ margin: "4px 0" }}>{v.goal}</p>
                  {v.reason && <small>调整原因：{v.reason}</small>}
                </div>
              ))}
          </div>
        </details>
      )}

      <div className="rule">
        <div className="bar">
          <h2>实践反馈历史</h2>
          <small>{plan.feedbacks.length} 条</small>
        </div>
        {!plan.feedbacks.length ? (
          <p className="soft">暂无反馈，当前状态保持未知。</p>
        ) : (
          <div className="metaList">
            {plan.feedbacks.map((fb) => (
              <div className="metaItem" key={fb.id}>
                <div className="bar">
                  <small>
                    {fb.planVersion ? `关联目标 v${fb.planVersion}` : "时间未知 · 未关联版本"}
                    {fb.duringPause ? " · 暂停期实践" : ""}
                  </small>
                  <span
                    className={
                      "badge " +
                      (fb.adverseEffect
                        ? "badgeWarn"
                        : fb.isExecuted
                          ? ""
                          : "badgeSoft")
                    }
                  >
                    {fb.adverseEffect
                      ? "含负面反应"
                      : fb.isExecuted
                        ? "已实践"
                        : "未执行"}
                  </span>
                </div>
                <p style={{ margin: "6px 0" }}>{fb.actionOrReason}</p>
                {fb.childReaction && (
                  <div>
                    <small>孩子反应：{fb.childReaction}</small>
                  </div>
                )}
                {fb.parentFeeling && (
                  <div>
                    <small>家长感受：{fb.parentFeeling}</small>
                  </div>
                )}
                {fb.adverseEffect && (
                  <div style={{ color: "var(--clay)" }}>
                    <small style={{ color: "var(--clay)" }}>
                      不良影响：{fb.adverseEffect}
                    </small>
                  </div>
                )}
                {fb.sourceRef && (
                  <div style={{ marginTop: 4 }}>
                    <small>
                      <Link2 size={12} style={{ verticalAlign: "middle" }} /> 来源：
                      {fb.sourceRef.kind === "independent"
                        ? "独立反馈原文"
                        : `${fb.sourceRef.kind === "diary" ? "日记" : "咨询"} · ${fb.sourceRef.title}`}
                    </small>
                  </div>
                )}
              </div>
            ))}
          </div>
        )}
      </div>

      {!isTerminal && (
        <div className="stackBtns rule">
          {plan.status === "草稿" ? (
            <button className="primary" onClick={() => onEditPlan(plan)}>
              <Play size={17} />
              核对必填项并确认启动
            </button>
          ) : (
            <>
              <button className="primary" onClick={() => onOpenFeedback(plan)}>
                <Plus size={18} />
                记录实践反馈
              </button>
              <button className="ghost" onClick={() => onEditPlan(plan)}>
                <Edit3 size={16} />
                调整目标（生成新版本）
              </button>
              <div className="chipRow">
                {plan.status === "进行中" ? (
                  <button
                    className="ghost"
                    style={{ flex: 1 }}
                    onClick={() => onChangeStatus(plan, "已暂停")}
                  >
                    <Pause size={16} />
                    暂停
                  </button>
                ) : (
                  <button
                    className="ghost"
                    style={{ flex: 1 }}
                    onClick={() => onChangeStatus(plan, "进行中")}
                  >
                    <RotateCcw size={16} />
                    恢复进行
                  </button>
                )}
                {plan.status === "进行中" && (
                  <button
                    className="ghost"
                    style={{ flex: 1 }}
                    onClick={() => onChangeStatus(plan, "已完成")}
                  >
                    <CheckCircle2 size={16} />
                    结束（完成）
                  </button>
                )}
                <button
                  className="ghost danger"
                  style={{ flex: 1 }}
                  onClick={() => onChangeStatus(plan, "已终止")}
                >
                  <XCircle size={16} />
                  终止
                </button>
              </div>
            </>
          )}
        </div>
      )}

      <div style={{ marginTop: 12 }}>
        <button className="ghost wide" onClick={onOpenReview}>
          <ClipboardList size={16} />
          打开成长复盘
        </button>
      </div>
    </>
  );
}

export function GrowthReviewPage({
  plans,
  activeTopics,
  go,
}: {
  plans: PracticePlan[];
  activeTopics: CognitionTopic[];
  go: (page: string, id?: any) => void;
}) {
  const [period, setPeriod] = useState<"7d" | "30d" | "all">("7d");
  const allFeedbacks = plans.flatMap((p) =>
    p.feedbacks.map((fb) => ({ ...fb, planTitle: p.title, planId: p.id })),
  );
  const adverseList = allFeedbacks.filter((f) => f.adverseEffect);

  return (
    <>
      <Segmented<"7d" | "30d" | "all">
        ariaLabel="复盘周期"
        value={period}
        onChange={setPeriod}
        options={[
          { value: "7d", label: "近 7 天" },
          { value: "30d", label: "近 30 天" },
          { value: "all", label: "全部有效记录" },
        ]}
      />

      <div className="notice noticeSafe">
        成长复盘仅汇总当前有效观察、实际实践、负面变化与未知项；<strong>不输出因果效果，也不将自然发育归因于产品。</strong>
      </div>

      <section className="rule">
        <h2>有效观察变化</h2>
        {activeTopics.length ? (
          <div className="metaList">
            {activeTopics.map((tp) => (
              <div className="metaItem" key={tp.id}>
                <strong>{tp.title}</strong>
                <p style={{ margin: "4px 0" }}>{tp.change}</p>
                <small>待验证：{tp.pendingVerify}</small>
              </div>
            ))}
          </div>
        ) : (
          <p className="soft">当前周期暂无有效观察，保持未知。</p>
        )}
      </section>

      <section className="rule">
        <h2>实际实践记录</h2>
        {allFeedbacks.length ? (
          <div className="metaList">
            {allFeedbacks.map((fb) => (
              <button
                key={fb.id}
                className="metaItem"
                style={{ textAlign: "left", width: "100%", display: "block" }}
                onClick={() => go("计划详情", fb.planId)}
              >
                <div className="bar">
                  <strong>{fb.planTitle}</strong>
                  <span className="badge badgeSoft">
                    {fb.planVersion ? `v${fb.planVersion}` : "未关联版本"}
                  </span>
                </div>
                <p style={{ margin: "4px 0" }}>{fb.actionOrReason}</p>
                <small>
                  {fb.isExecuted ? "已实践" : "未执行"} · {fb.when || "时间未知"}
                </small>
              </button>
            ))}
          </div>
        ) : (
          <p className="soft">尚未记录实践反馈，当前保持未知。</p>
        )}
      </section>

      <section className="rule">
        <h2>负面变化与停止提醒</h2>
        {adverseList.length ? (
          adverseList.map((fb) => (
            <div className="notice" key={fb.id}>
              <strong>{fb.planTitle}</strong>：{fb.adverseEffect}
            </div>
          ))
        ) : (
          <p className="soft">当前周期未记录负面反应或不良影响。</p>
        )}
      </section>
    </>
  );
}
