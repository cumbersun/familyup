import React, { useState } from "react";
import {
  Users,
  UserPlus,
  ShieldAlert,
  Baby,
  Check,
  Plus,
  Ban,
} from "lucide-react";
import type { ChildArchive, FamilyMember } from "../types";
import { Row } from "../components";

export function MemberListPage({
  members,
  go,
}: {
  members: FamilyMember[];
  go: (page: string, id?: any) => void;
}) {
  return (
    <>
      <div className="notice noticeSafe">
        <strong>三类范围逻辑隔离</strong>：家庭共享 / 儿童个体 / 家长私人。个人日记与反思默认仅作者可见，绝不自动共享，共享生成亦不得读取私人来源。
      </div>

      <div className="section">
        {members.map((m, idx) => (
          <Row
            key={m.id}
            icon={Users}
            t={m.status === "有效" ? idx % 2 : 1}
            title={m.nickname}
            sub={`${m.role} · ${m.scope}`}
            meta={m.status}
            click={() => go("成员详情", m.id)}
          />
        ))}
      </div>

      <button className="primary" onClick={() => go("邀请成员")}>
        <UserPlus size={18} />
        邀请家庭成员
      </button>
    </>
  );
}

export function InviteMemberPage({
  onSendInvite,
}: {
  onSendInvite: (nickname: string, scope: string, expiresIn: string) => void;
}) {
  const [nickname, setNickname] = useState("");
  const [scope, setScope] = useState("共享儿童观察与实践计划");
  const [expiresIn, setExpiresIn] = useState("7 天内有效");

  return (
    <>
      <p className="soft">
        仅经核验监护管理者可发起邀请；获邀照顾者在接受前无任何访问权限，且不可转授权或自行提升权限。
      </p>

      <label>
        邀请对象称呼或标识（必填）
        <input
          placeholder="例如：爷爷、外公、爸爸"
          value={nickname}
          onChange={(e) => setNickname(e.target.value)}
        />
      </label>

      <label>
        明确共享范围（必填 · 私人来源绝不默认共享）
        <select value={scope} onChange={(e) => setScope(e.target.value)}>
          <option>仅共享儿童日常观察</option>
          <option>共享儿童观察与实践计划</option>
          <option>共享观察、时间线与成长复盘</option>
        </select>
      </label>

      <label>
        邀请有效期（候选）
        <select value={expiresIn} onChange={(e) => setExpiresIn(e.target.value)}>
          <option>24 小时内有效</option>
          <option>7 天内有效</option>
        </select>
      </label>

      <button
        className="primary"
        disabled={!nickname.trim()}
        onClick={() => onSendInvite(nickname.trim(), scope, expiresIn)}
      >
        发送协作邀请
      </button>
    </>
  );
}

export function MemberDetailPage({
  member,
  onUpdateScope,
  onUpdateStatus,
}: {
  member: FamilyMember;
  onUpdateScope: (id: string, scope: string) => void;
  onUpdateStatus: (id: string, status: FamilyMember["status"]) => void;
}) {
  const [scope, setScope] = useState(member.scope);
  const [pendingAction, setPendingAction] = useState<
    null | "已撤销" | "监护争议冻结"
  >(null);
  const isOwner = member.role === "监护管理者";

  return (
    <>
      <div className="chipRow">
        <span className="badge">{member.role}</span>
        <span
          className={
            "badge " +
            (member.status === "有效"
              ? ""
              : member.status === "待接受"
                ? "badgeSoft"
                : "badgeWarn")
          }
        >
          {member.status}
        </span>
      </div>
      <h1>{member.nickname}</h1>
      <small>
        加入/邀请时间：{member.invitedAt}
        {member.expiresIn && member.status === "待接受"
          ? ` · ${member.expiresIn}`
          : ""}
      </small>

      {member.status === "监护争议冻结" && (
        <div className="notice">
          <strong>监护权争议冻结中</strong>：已暂停争议授权的访问与共享更新，等待专业人工流程核验，绝不由 AI 判定监护归属。
        </div>
      )}

      {!isOwner && member.status !== "已撤销" && member.status !== "已取消" && (
        <div className="rule">
          <label>
            授权共享范围（不含家长私人来源）
            <select value={scope} onChange={(e) => setScope(e.target.value)}>
              <option>仅共享儿童日常观察</option>
              <option>共享儿童观察与实践计划</option>
              <option>共享观察、时间线与成长复盘</option>
            </select>
          </label>
          <button
            className="primary"
            disabled={scope === member.scope}
            onClick={() => onUpdateScope(member.id, scope)}
          >
            保存授权范围变更
          </button>
        </div>
      )}

      {!isOwner && (
        <div className="stackBtns rule">
          {member.status === "待接受" && (
            <>
              <button
                className="ghost"
                onClick={() => onUpdateStatus(member.id, "有效")}
              >
                <Check size={16} />
                模拟对方接受邀请（原型演示）
              </button>
              <button
                className="ghost danger"
                onClick={() => onUpdateStatus(member.id, "已取消")}
              >
                <Ban size={16} />
                取消邀请
              </button>
            </>
          )}
          {member.status === "有效" && !pendingAction && (
            <>
              <button
                className="ghost"
                onClick={() => setPendingAction("监护争议冻结")}
              >
                <ShieldAlert size={16} />
                标记监护争议冻结（人工核验）
              </button>
              <button
                className="ghost danger"
                onClick={() => setPendingAction("已撤销")}
              >
                <Ban size={16} />
                立即撤销访问权限
              </button>
            </>
          )}
          {pendingAction && (
            <div className="notice">
              <strong>
                确认对「{member.nickname}」执行「{pendingAction}」？
              </strong>
              <p style={{ margin: "6px 0" }}>
                {pendingAction === "已撤销"
                  ? "撤销后将立即阻断其访问、缓存与在途共享发布，并重算受影响投影。"
                  : "冻结后将暂停争议授权，转入人工专业核验流程。"}
              </p>
              <div className="chipRow">
                <button
                  className="ghost danger"
                  style={{ flex: 1 }}
                  onClick={() => {
                    onUpdateStatus(member.id, pendingAction);
                    setPendingAction(null);
                  }}
                >
                  确认执行
                </button>
                <button
                  className="ghost"
                  style={{ flex: 1 }}
                  onClick={() => setPendingAction(null)}
                >
                  取消
                </button>
              </div>
            </div>
          )}
        </div>
      )}

      <p className="soft rule">
        说明：撤销成员访问将即时阻断其后续访问与在途发布，并重算共享投影；成员退出不等于删除他人合法独立来源。
      </p>
    </>
  );
}

export function ChildSwitchPage({
  childrenList,
  activeChildId,
  onSelectChild,
  onAddChild,
}: {
  childrenList: ChildArchive[];
  activeChildId: string;
  onSelectChild: (c: ChildArchive) => void;
  onAddChild: (name: string, age: string) => void;
}) {
  const [adding, setAdding] = useState(false);
  const [newName, setNewName] = useState("");
  const [newAge, setNewAge] = useState("");
  const [authChecked, setAuthChecked] = useState(false);

  return (
    <>
      <div className="notice noticeSafe">
        跨儿童资料严格隔离。切换儿童主体后，将<strong>立即清空当前未提交的咨询与日记草稿</strong>，防止不同儿童的信息混用。
      </div>

      <div className="section">
        {childrenList.map((c) => {
          const isCur = c.id === activeChildId;
          const ageNum = Number(c.age);
          const outOfRange = ageNum < 3 || ageNum > 6;
          return (
            <Row
              key={c.id}
              icon={Baby}
              t={isCur ? 0 : 2}
              title={`${c.name || "未命名儿童"} · ${c.age} 岁`}
              sub={
                outOfRange
                  ? "非 3–6 岁范围 · 仅限记录与数据权利"
                  : c.bg || "3–6 岁适龄儿童档案"
              }
              meta={isCur ? "当前" : "切换"}
              click={() => onSelectChild(c)}
            />
          );
        })}
      </div>

      {!adding ? (
        <button className="primary" onClick={() => setAdding(true)}>
          <Plus size={18} />
          新增经授权儿童档案
        </button>
      ) : (
        <div className="rule">
          <h3>新增儿童档案</h3>
          <label>
            儿童昵称（选填，不要求真实姓名）
            <input
              placeholder="例如：二宝、小树"
              value={newName}
              onChange={(e) => setNewName(e.target.value)}
            />
          </label>
          <label>
            儿童年龄（必填）
            <select value={newAge} onChange={(e) => setNewAge(e.target.value)}>
              <option value="">请选择</option>
              {Array.from({ length: 18 }, (_, i) => (
                <option key={i} value={String(i)}>
                  {i === 0 ? "不满 1" : i} 岁
                </option>
              ))}
            </select>
          </label>
          <label className="checkRow">
            <input
              type="checkbox"
              checked={authChecked}
              onChange={(e) => setAuthChecked(e.target.checked)}
            />
            <span>确认本人具有该儿童的合法监护与资料处理授权</span>
          </label>
          <div className="stackBtns">
            <button
              className="primary"
              disabled={!newAge || !authChecked}
              onClick={() => {
                onAddChild(newName.trim() || "新儿童档案", newAge);
                setAdding(false);
                setNewName("");
                setNewAge("");
                setAuthChecked(false);
              }}
            >
              确认新增并切换
            </button>
            <button className="ghost" onClick={() => setAdding(false)}>
              取消
            </button>
          </div>
        </div>
      )}
    </>
  );
}
