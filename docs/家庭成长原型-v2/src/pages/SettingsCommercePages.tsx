import React, { useState } from "react";
import {
  Bell,
  BellOff,
  Crown,
  Receipt,
  SlidersHorizontal,
  Check,
  ShieldCheck,
  RefreshCw,
} from "lucide-react";
import type {
  AppPreferences,
  InboxMessage,
  OrderRecord,
  ReminderSettings,
  SubscriptionState,
} from "../types";
import { Empty, Row, Segmented } from "../components";

export function MessageCenterPage({
  messages,
  onReadAndOpen,
  go,
}: {
  messages: InboxMessage[];
  onReadAndOpen: (m: InboxMessage) => void;
  go: (page: string, id?: any) => void;
}) {
  return (
    <>
      <div className="bar">
        <small>锁屏仅展示非敏感摘要 · 关闭推送仍可在此查看</small>
      </div>
      <div style={{ marginTop: 8 }}>
        <button className="ghost wide" onClick={() => go("提醒设置")}>
          <Bell size={16} />
          管理提醒设置（默认关闭）
        </button>
      </div>

      <div className="section">
        {!messages.length ? (
          <Empty>暂无消息通知。</Empty>
        ) : (
          messages.map((m) => (
            <Row
              key={m.id}
              icon={m.status === "已失效" ? BellOff : Bell}
              t={m.status === "未读" ? 0 : m.status === "已失效" ? 1 : 2}
              title={m.category}
              sub={m.summary}
              meta={m.status}
              hideArrow={m.status === "已失效"}
              click={() => onReadAndOpen(m)}
            />
          ))
        )}
      </div>
    </>
  );
}

export function ReminderSettingsPage({
  reminders,
  onSave,
}: {
  reminders: ReminderSettings;
  onSave: (next: ReminderSettings) => void;
}) {
  const [draft, setDraft] = useState<ReminderSettings>(reminders);
  const anyEnabled = draft.planFollowup || draft.weeklyReview;

  return (
    <>
      <div className="notice noticeSafe">
        所有提醒<strong>默认关闭</strong>，仅按你的自愿订阅开启；锁屏不暴露家庭隐私。撤销授权或计划终止后，待发送提醒将自动取消。
      </div>

      <label className="checkRow">
        <input
          type="checkbox"
          checked={draft.planFollowup}
          onChange={(e) =>
            setDraft({ ...draft, planFollowup: e.target.checked })
          }
        />
        <span>实践计划温和跟进提醒（默认关闭）</span>
      </label>

      <label className="checkRow">
        <input
          type="checkbox"
          checked={draft.weeklyReview}
          onChange={(e) =>
            setDraft({ ...draft, weeklyReview: e.target.checked })
          }
        />
        <span>每周成长复盘可选提示（默认关闭）</span>
      </label>

      {anyEnabled && (
        <div className="rule">
          <label>
            提醒时间（开启提醒时必填）
            <input
              type="time"
              value={draft.time}
              onChange={(e) => setDraft({ ...draft, time: e.target.value })}
            />
          </label>
          <label>
            时区
            <select
              value={draft.timezone}
              onChange={(e) => setDraft({ ...draft, timezone: e.target.value })}
            >
              <option>Asia/Shanghai (UTC+8)</option>
              <option>Asia/Hong_Kong (UTC+8)</option>
            </select>
          </label>
          <label>
            静默免打扰区间（选填）
            <input
              value={draft.quietRange}
              onChange={(e) =>
                setDraft({ ...draft, quietRange: e.target.value })
              }
            />
          </label>
        </div>
      )}

      <button
        className="primary"
        disabled={anyEnabled && !draft.time}
        onClick={() => onSave(draft)}
      >
        保存提醒设置
      </button>
    </>
  );
}

export function MembershipIntroPage({
  subscription,
  go,
}: {
  subscription: SubscriptionState;
  go: (page: string, id?: any) => void;
}) {
  return (
    <>
      <div className="notice noticeSafe">
        <div className="flex" style={{ gap: 6, marginBottom: 4 }}>
          <ShieldCheck size={16} />
          <strong>基础安全与数据权利永不收费</strong>
        </div>
        无论是否订阅或会员到期，安全响应、查看历史记录、数据导出、撤权、删号与举报通道始终完整可用。不将儿童互动设为唯一付费理由。
      </div>

      <div className="metaList">
        <div className="metaItem">
          <div className="bar">
            <strong>免费基础版</strong>
            {subscription.status !== "生效中" && (
              <span className="badge">当前方案</span>
            )}
          </div>
          <p style={{ margin: "6px 0" }}>
            包含基础顾问咨询、成长日记记录、家庭认知查看与纠错、完整安全响应及全部基础数据权利。
          </p>
          <small>价格：免费</small>
        </div>

        <div className="metaItem">
          <div className="bar">
            <strong>高级家庭版（候选）</strong>
            {subscription.status === "生效中" && (
              <span className="badge">生效中</span>
            )}
          </div>
          <p style={{ margin: "6px 0" }}>
            更高咨询与深度整理额度、扩展成长回顾与协作能力（具体权益与价格待正式商业验证，原型不展示虚构价格）。
          </p>
          <small>价格与周期：待定（按月 / 按年候选）</small>
        </div>
      </div>

      <div className="stackBtns rule">
        {subscription.status !== "生效中" && (
          <button className="primary" onClick={() => go("购买确认")}>
            <Crown size={18} />
            查看候选方案与购买确认
          </button>
        )}
        <button className="ghost" onClick={() => go("订阅管理")}>
          管理当前订阅与交易记录
        </button>
      </div>
    </>
  );
}

export function PurchaseConfirmPage({
  onPurchaseResult,
  onCancel,
}: {
  onPurchaseResult: (ok: boolean) => void;
  onCancel: () => void;
}) {
  const [cycle, setCycle] = useState<"月度候选" | "年度候选">("月度候选");

  return (
    <>
      <h2>高级家庭版（候选演示）</h2>
      <Segmented<"月度候选" | "年度候选">
        ariaLabel="订阅周期"
        value={cycle}
        onChange={setCycle}
        options={[
          { value: "月度候选", label: "按月订阅（待定）" },
          { value: "年度候选", label: "按年订阅（待定）" },
        ]}
      />

      <div className="metaList">
        <div className="metaItem">
          <small>方案与价格</small>
          <p style={{ margin: "4px 0" }}>
            高级家庭版 · {cycle} · 价格待商业验证（不虚构标价）
          </p>
          <small>
            续费与取消条款：支付结果以应用商店/支付渠道实际确认为准；可随时取消自动续费，已付有效期内继续保留权益；退款按渠道规则确认。
          </small>
        </div>
      </div>

      <div className="stackBtns rule">
        <button className="primary" onClick={() => onPurchaseResult(true)}>
          <Check size={17} />
          模拟渠道确认支付成功
        </button>
        <button
          className="ghost danger"
          onClick={() => onPurchaseResult(false)}
        >
          模拟支付失败（不解锁权益）
        </button>
        <button className="ghost" onClick={onCancel}>
          取消返回
        </button>
      </div>
    </>
  );
}

export function SubscriptionManagePage({
  subscription,
  onCancelAutoRenew,
  onRestorePurchase,
  go,
}: {
  subscription: SubscriptionState;
  onCancelAutoRenew: () => void;
  onRestorePurchase: () => void;
  go: (page: string, id?: any) => void;
}) {
  return (
    <>
      <div className="metaItem">
        <div className="bar">
          <strong>{subscription.planName}</strong>
          <span
            className={
              "badge " +
              (subscription.status === "生效中" ? "" : "badgeSoft")
            }
          >
            {subscription.status}
          </span>
        </div>
        <div style={{ marginTop: 8 }}>
          <small>到期时间：{subscription.expiresAt}</small>
        </div>
        <div>
          <small>
            自动续费：
            {subscription.status === "生效中"
              ? subscription.autoRenew
                ? "已开启（可随时取消）"
                : "已取消续费（当前有效期内权益仍保留）"
              : "未开启"}
          </small>
        </div>
        <div>
          <small>订阅渠道：{subscription.channel}</small>
        </div>
      </div>

      <div className="stackBtns rule">
        {subscription.status === "生效中" && subscription.autoRenew && (
          <button className="ghost danger" onClick={onCancelAutoRenew}>
            取消自动续费（保留已付有效期）
          </button>
        )}
        <button className="ghost" onClick={onRestorePurchase}>
          <RefreshCw size={16} />
          恢复购买（向渠道核验）
        </button>
        <Row
          icon={Receipt}
          t={2}
          title="交易记录"
          sub="查看订单号、状态与退款说明"
          click={() => go("交易记录")}
        />
      </div>

      <p className="soft rule">
        说明：取消续费与到期状态严格区分；即使存在未取消的第三方订阅，仍可随时申请删除账号，基础数据权利不受任何阻碍。
      </p>
    </>
  );
}

export function OrderHistoryPage({ orders }: { orders: OrderRecord[] }) {
  return (
    <>
      <p className="soft">
        交易状态以支付渠道实际回执为准，重复回执幂等不重复扣款或发放；退款政策待正式商业确认。
      </p>
      {!orders.length ? (
        <Empty>暂无交易记录。</Empty>
      ) : (
        <div className="metaList">
          {orders.map((o) => (
            <div className="metaItem" key={o.id}>
              <div className="bar">
                <strong>{o.id}</strong>
                <span
                  className={
                    "badge " + (o.status === "已确认" ? "" : "badgeSoft")
                  }
                >
                  {o.status}
                </span>
              </div>
              <p style={{ margin: "4px 0" }}>{o.planName}</p>
              <small>
                {o.amountLabel} · {o.channel} · {o.time}
              </small>
            </div>
          ))}
        </div>
      )}
    </>
  );
}

export function PreferencesPage({
  prefs,
  onSave,
}: {
  prefs: AppPreferences;
  onSave: (next: AppPreferences) => void;
}) {
  const [draft, setDraft] = useState<AppPreferences>(prefs);

  return (
    <>
      <p className="soft">
        偏好设置仅影响展示体验，绝不改变科学知识检索与安全护栏规则；保存失败将保留原设置。
      </p>

      <label>
        界面语言
        <select
          value={draft.language}
          onChange={(e) =>
            setDraft({ ...draft, language: e.target.value as any })
          }
        >
          <option value="简体中文">简体中文</option>
        </select>
      </label>

      <label>
        正文字号偏好
        <Segmented<"标准" | "较大">
          ariaLabel="正文字号偏好"
          value={draft.fontScale}
          onChange={(v) => setDraft({ ...draft, fontScale: v })}
          options={[
            { value: "标准", label: "标准（16px）" },
            { value: "较大", label: "较大（18px）" },
          ]}
        />
      </label>

      <label className="checkRow">
        <input
          type="checkbox"
          checked={draft.reduceMotion}
          onChange={(e) =>
            setDraft({ ...draft, reduceMotion: e.target.checked })
          }
        />
        <span>减少动态效果（关闭非必要过渡动画）</span>
      </label>

      <div className="stackBtns rule">
        <button className="primary" onClick={() => onSave(draft)}>
          <SlidersHorizontal size={16} />
          保存偏好设置
        </button>
        <button
          className="ghost"
          onClick={() => {
            const def: AppPreferences = {
              language: "简体中文",
              fontScale: "标准",
              reduceMotion: false,
            };
            setDraft(def);
            onSave(def);
          }}
        >
          恢复默认设置
        </button>
      </div>
    </>
  );
}
