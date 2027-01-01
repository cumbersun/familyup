import { useEffect, useRef, useState } from 'react';
import { KeyboardAvoidingView, Platform, Pressable, ScrollView, StyleSheet, Switch, TextInput, View } from 'react-native';
import { Button, InlineAction, PageHeader, Text, palette, typography } from './appearance';
import {
  AuthError,
  cancelAutoRenew,
  createOrder,
  getCommerceState,
  getPreferences,
  getReminders,
  listInbox,
  readInboxMessage,
  savePreferences,
  saveReminders,
  type InboxMessage,
  type OrderRecord,
  type ReminderSettings,
  type SubscriptionInfo,
  type UserPreferences,
} from './settingsCommerce';

export type SettingsSubView = 'inbox' | 'reminders' | 'commerce' | 'prefs';

export function SettingsCommerceScreen({
  token,
  initialView,
  onExpired,
  onExit,
}: {
  token: string;
  initialView: SettingsSubView;
  onExpired: () => void;
  onExit: () => void;
}) {
  const [view, setView] = useState<SettingsSubView>(initialView);
  const [messages, setMessages] = useState<InboxMessage[]>([]);
  const [reminders, setReminders] = useState<ReminderSettings>({
    planFollowupEnabled: false,
    weeklyReviewEnabled: false,
    remindTime: '20:00',
    timezone: 'Asia/Shanghai',
    quietRange: '21:30-08:00',
  });
  const [subscription, setSubscription] = useState<SubscriptionInfo | null>(null);
  const [orders, setOrders] = useState<OrderRecord[]>([]);
  const [commerceNotice, setCommerceNotice] = useState('');
  const [prefs, setPrefs] = useState<UserPreferences>({
    language: 'zh-CN',
    fontScale: 'standard',
    reduceMotion: false,
  });

  const [reloadSeq, setReloadSeq] = useState(0);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [statusMsg, setStatusMsg] = useState('');

  const onExpiredRef = useRef(onExpired);
  useEffect(() => {
    onExpiredRef.current = onExpired;
  }, [onExpired]);
  const actionRef = useRef<AbortController | null>(null);
  const mountedRef = useRef(true);
  const orderSeqRef = useRef(1);

  useEffect(() => {
    mountedRef.current = true;
    return () => {
      mountedRef.current = false;
      actionRef.current?.abort('unmount');
    };
  }, []);

  useEffect(() => {
    const controller = new AbortController();
    const timeout = setTimeout(() => controller.abort('timeout'), 10_000);
    let active = true;

    async function load() {
      try {
        if (view === 'inbox') {
          const list = await listInbox(token, controller.signal);
          if (active) {
            setMessages(list);
            setError('');
          }
        } else if (view === 'reminders') {
          const r = await getReminders(token, controller.signal);
          if (active) {
            setReminders(r);
            setError('');
          }
        } else if (view === 'commerce') {
          const c = await getCommerceState(token, controller.signal);
          if (active) {
            setSubscription(c.subscription);
            setOrders(c.orders);
            setCommerceNotice(c.notice);
            setError('');
          }
        } else {
          const p = await getPreferences(token, controller.signal);
          if (active) {
            setPrefs(p);
            setError('');
          }
        }
      } catch (err) {
        if (!active) return;
        if (controller.signal.aborted && controller.signal.reason !== 'timeout') return;
        if (err instanceof AuthError && err.status === 401) onExpiredRef.current();
        else setError('暂时无法加载设置数据，请重试。');
      } finally {
        clearTimeout(timeout);
      }
    }

    void load();
    return () => {
      active = false;
      clearTimeout(timeout);
      controller.abort('cleanup');
    };
  }, [token, view, reloadSeq]);

  async function runAction<T>(fn: (signal: AbortSignal) => Promise<T>, onSuccess: (res: T) => void, failMsg: string) {
    actionRef.current?.abort('superseded');
    const controller = new AbortController();
    actionRef.current = controller;
    const timeout = setTimeout(() => controller.abort('timeout'), 10_000);
    setBusy(true);
    setError('');
    setStatusMsg('');
    try {
      const res = await fn(controller.signal);
      if (mountedRef.current && !controller.signal.aborted) onSuccess(res);
    } catch (err) {
      if (!mountedRef.current) return;
      if (controller.signal.aborted && controller.signal.reason !== 'timeout') return;
      if (err instanceof AuthError && err.status === 401) onExpiredRef.current();
      else setError(controller.signal.reason === 'timeout' ? '请求超时，请重试。' : failMsg);
    } finally {
      clearTimeout(timeout);
      if (actionRef.current === controller) actionRef.current = null;
      if (mountedRef.current && (!controller.signal.aborted || controller.signal.reason === 'timeout')) {
        setBusy(false);
      }
    }
  }

  function submitOrder(outcome: 'confirmed' | 'failed') {
    const reqKey = `ord-ui-${outcome}-${orderSeqRef.current}`;
    void runAction(
      signal => createOrder(token, { planCode: 'family_plus_monthly', simulateOutcome: outcome }, reqKey, signal),
      () => {
        orderSeqRef.current += 1;
        setStatusMsg(outcome === 'confirmed' ? '渠道已确认，高级家庭版已生效。' : '支付失败，未解锁高级权益。');
        setReloadSeq(n => n + 1);
      },
      '订单提交失败，请重试。',
    );
  }

  const titleMap: Record<SettingsSubView, string> = {
    inbox: '消息中心',
    reminders: '提醒设置',
    commerce: '会员与订阅',
    prefs: '偏好设置',
  };

  return (
    <KeyboardAvoidingView style={styles.container} behavior={Platform.OS === 'ios' ? 'padding' : undefined}>
      <ScrollView style={styles.container} contentContainerStyle={styles.page} keyboardShouldPersistTaps="handled">
        <PageHeader title={titleMap[view]} leading={<InlineAction label="返回" onPress={onExit} />} />

        <ScrollView horizontal showsHorizontalScrollIndicator={false} contentContainerStyle={styles.chipRow}>
          {(['inbox', 'reminders', 'commerce', 'prefs'] as const).map(v => (
            <Pressable
              key={v}
              onPress={() => {
                setStatusMsg('');
                setView(v);
              }}
              style={[styles.chip, view === v && styles.chipActive]}
            >
              <Text style={view === v ? styles.chipTextActive : styles.chipText}>{titleMap[v]}</Text>
            </Pressable>
          ))}
        </ScrollView>

        {error ? (
          <View style={styles.errorRow}>
            <Text style={styles.error}>{error}</Text>
            <InlineAction label="重试" onPress={() => setReloadSeq(n => n + 1)} />
          </View>
        ) : null}
        {statusMsg ? <Text style={styles.notice}>{statusMsg}</Text> : null}

        {view === 'inbox' ? (
          <>
            <Text style={typography.meta}>锁屏仅展示非敏感摘要；失效目标不可继续访问。</Text>
            {!messages.length ? (
              <Text style={typography.meta}>暂无消息通知。</Text>
            ) : (
              messages.map(m => (
                <View key={m.id} style={[styles.card, m.status === 'invalidated' && styles.dimCard]}>
                  <Text style={styles.rowTitle}>
                    {m.category} · {m.status === 'unread' ? '未读' : m.status === 'read' ? '已读' : '已失效'}
                  </Text>
                  <Text style={styles.body}>{m.summary}</Text>
                  {m.status === 'unread' ? (
                    <InlineAction
                      label="标记已读"
                      disabled={busy}
                      onPress={() =>
                        void runAction(
                          signal => readInboxMessage(token, m.id, signal),
                          () => setReloadSeq(n => n + 1),
                          '标记已读失败，请重试。',
                        )
                      }
                    />
                  ) : null}
                </View>
              ))
            )}
          </>
        ) : view === 'reminders' ? (
          <View style={styles.card}>
            <Text style={styles.notice}>
              所有提醒默认关闭，仅自愿订阅开启；锁屏不暴露家庭隐私。
            </Text>
            <View style={styles.switchRow}>
              <Text style={styles.switchLabel}>实践计划温和跟进提醒</Text>
              <Switch
                disabled={busy}
                value={reminders.planFollowupEnabled}
                onValueChange={v => setReminders({ ...reminders, planFollowupEnabled: v })}
              />
            </View>
            <View style={styles.switchRow}>
              <Text style={styles.switchLabel}>每周成长复盘可选提示</Text>
              <Switch
                disabled={busy}
                value={reminders.weeklyReviewEnabled}
                onValueChange={v => setReminders({ ...reminders, weeklyReviewEnabled: v })}
              />
            </View>
            {(reminders.planFollowupEnabled || reminders.weeklyReviewEnabled) ? (
              <>
                <TextInput
                  style={styles.input}
                  placeholder="提醒时间（HH:MM，如 20:00）"
                  value={reminders.remindTime}
                  onChangeText={v => setReminders({ ...reminders, remindTime: v })}
                />
                <TextInput
                  style={styles.input}
                  placeholder="静默免打扰区间（选填，如 21:30-08:00）"
                  value={reminders.quietRange}
                  onChangeText={v => setReminders({ ...reminders, quietRange: v })}
                />
              </>
            ) : null}
            <Button
              title={busy ? '保存中…' : '保存提醒设置'}
              disabled={busy}
              onPress={() =>
                void runAction(
                  signal => saveReminders(token, reminders, signal),
                  saved => {
                    setReminders(saved);
                    setStatusMsg('提醒设置已保存。');
                  },
                  '保存失败，原提醒设置已保留，请检查时间格式（HH:MM）。',
                )
              }
            />
          </View>
        ) : view === 'commerce' ? (
          <>
            <Text style={styles.notice}>
              {commerceNotice || '基础安全响应与数据查看/导出/撤权/删除权利永不收费；具体高级方案价格待商业验证。'}
            </Text>
            {subscription ? (
              <View style={styles.card}>
                <Text style={styles.rowTitle}>{subscription.planName}</Text>
                <Text style={typography.meta}>
                  状态：{subscription.status === 'active' ? '生效中' : '免费基础版'} · 自动续费：
                  {subscription.autoRenew ? '已开启' : '未开启/已取消'}
                </Text>
                {subscription.expiresAt ? (
                  <Text style={typography.meta}>有效期至：{new Date(subscription.expiresAt).toLocaleDateString()}</Text>
                ) : null}
                {subscription.status !== 'active' ? (
                  <>
                    <Button title="模拟渠道确认订阅（月度候选·待定价）" disabled={busy} onPress={() => submitOrder('confirmed')} />
                    <Button title="模拟支付失败（不解锁权益）" variant="danger" disabled={busy} onPress={() => submitOrder('failed')} />
                  </>
                ) : subscription.autoRenew ? (
                  <Button
                    title="取消自动续费（保留已付有效期）"
                    variant="danger"
                    disabled={busy}
                    onPress={() =>
                      void runAction(
                        signal => cancelAutoRenew(token, signal),
                        updated => {
                          setSubscription(updated);
                          setStatusMsg('已取消自动续费，已付有效期内继续保留权益。');
                        },
                        '取消续费失败，请重试。',
                      )
                    }
                  />
                ) : null}
              </View>
            ) : null}
            <View style={styles.section}>
              <Text style={styles.sectionTitle}>交易记录（{orders.length}）</Text>
              {!orders.length ? (
                <Text style={typography.meta}>暂无交易记录。</Text>
              ) : (
                orders.map(o => (
                  <View key={o.id} style={styles.card}>
                    <Text style={styles.rowTitle}>{o.planName}</Text>
                    <Text style={typography.meta}>
                      {o.amountLabel} · {o.status} · {o.channel}
                    </Text>
                  </View>
                ))
              )}
            </View>
          </>
        ) : (
          <View style={styles.card}>
            <Text style={typography.meta}>偏好设置仅影响展示体验，不改变科学检索与安全护栏规则。</Text>
            <View style={styles.chipRow}>
              <Pressable
                onPress={() => setPrefs({ ...prefs, fontScale: 'standard' })}
                style={[styles.chip, prefs.fontScale === 'standard' && styles.chipActive]}
              >
                <Text style={prefs.fontScale === 'standard' ? styles.chipTextActive : styles.chipText}>标准字号</Text>
              </Pressable>
              <Pressable
                onPress={() => setPrefs({ ...prefs, fontScale: 'large' })}
                style={[styles.chip, prefs.fontScale === 'large' && styles.chipActive]}
              >
                <Text style={prefs.fontScale === 'large' ? styles.chipTextActive : styles.chipText}>较大字号</Text>
              </Pressable>
            </View>
            <View style={styles.switchRow}>
              <Text style={styles.switchLabel}>减少动态效果</Text>
              <Switch
                disabled={busy}
                value={prefs.reduceMotion}
                onValueChange={v => setPrefs({ ...prefs, reduceMotion: v })}
              />
            </View>
            <Button
              title={busy ? '保存中…' : '保存偏好设置'}
              disabled={busy}
              onPress={() =>
                void runAction(
                  signal => savePreferences(token, prefs, signal),
                  saved => {
                    setPrefs(saved);
                    setStatusMsg('偏好设置已保存。');
                  },
                  '保存失败，已保留原偏好设置。',
                )
              }
            />
          </View>
        )}
      </ScrollView>
    </KeyboardAvoidingView>
  );
}

const styles = StyleSheet.create({
  container: { flex: 1, backgroundColor: palette.canvas },
  page: { padding: 24, gap: 14, paddingBottom: 32 },
  section: { gap: 10 },
  sectionTitle: { fontSize: 17, fontWeight: '600', color: palette.ink },
  rowTitle: { fontSize: 15, fontWeight: '600', color: palette.ink },
  body: { fontSize: 15, lineHeight: 24, color: palette.ink },
  card: {
    backgroundColor: palette.surface,
    borderRadius: 16,
    borderWidth: 1,
    borderColor: palette.divider,
    padding: 16,
    gap: 10,
  },
  dimCard: { opacity: 0.65 },
  notice: {
    backgroundColor: palette.sage,
    borderRadius: 12,
    padding: 12,
    fontSize: 14,
    lineHeight: 22,
    color: palette.ink,
  },
  errorRow: { flexDirection: 'row', alignItems: 'center', justifyContent: 'space-between', gap: 12 },
  error: { fontSize: 14, color: palette.clay, flex: 1 },
  chipRow: { flexDirection: 'row', gap: 8, paddingVertical: 4 },
  chip: {
    minHeight: 44,
    paddingHorizontal: 14,
    borderRadius: 14,
    backgroundColor: '#F1F2EB',
    justifyContent: 'center',
  },
  chipActive: { backgroundColor: palette.sage },
  chipText: { fontSize: 13, color: palette.ink },
  chipTextActive: { fontSize: 13, fontWeight: '600', color: palette.primary },
  input: {
    backgroundColor: palette.canvas,
    borderWidth: 1,
    borderColor: palette.divider,
    borderRadius: 12,
    padding: 12,
    fontSize: 15,
    color: palette.ink,
  },
  switchRow: { flexDirection: 'row', alignItems: 'center', justifyContent: 'space-between', gap: 12 },
  switchLabel: { flex: 1, fontSize: 14, color: palette.ink },
});
