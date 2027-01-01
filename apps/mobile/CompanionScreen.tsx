import { useEffect, useRef, useState } from 'react';
import { Pressable, ScrollView, StyleSheet, Switch, View } from 'react-native';
import { Button, InlineAction, PageHeader, Text, palette, typography } from './appearance';
import {
  AuthError,
  getCompanionConsent,
  listCompanionSummaries,
  removeCompanionSummary,
  saveCompanionConsent,
  startCompanionSession,
  transitionCompanionSession,
  type CompanionActivity,
  type CompanionConsent,
  type CompanionSession,
  type CompanionSummary,
} from './companion';

const ACTIVITY_LABELS: Record<CompanionActivity, string> = {
  free_chat: '自由对话',
  story: '故事互动',
  english: '英语互动',
  encyclopedia: '百科问答',
  game: '互动游戏',
};

const ACTIVITY_NOTES: Record<CompanionActivity, string> = {
  free_chat: '听不清时会温柔澄清；不诱导透露姓名、地址或家庭秘密。',
  story: '故事经安全审核；讲完即停，不连续自动播放延长使用。',
  english: '不以口音评分或羞辱；识别失败允许随时跳过。',
  encyclopedia: '不指导危险操作；未知如实说明，不编造。',
  game: '无诱导付费、无强制连续奖励、不采集无关信息。',
};

type Mode = 'console' | 'child' | 'summaries';

export function CompanionScreen({
  token,
  childName,
  onExpired,
  onChildModeChange,
}: {
  token: string;
  childName?: string;
  onExpired: () => void;
  onChildModeChange?: (active: boolean) => void;
}) {
  const [mode, setMode] = useState<Mode>('console');
  const [consent, setConsent] = useState<CompanionConsent | null>(null);
  const [session, setSession] = useState<CompanionSession | null>(null);
  const [elapsed, setElapsed] = useState(0);
  const [summaries, setSummaries] = useState<{ authorized: boolean; summaries: CompanionSummary[] }>({
    authorized: false,
    summaries: [],
  });
  const [reloadSeq, setReloadSeq] = useState(0);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');

  const onExpiredRef = useRef(onExpired);
  useEffect(() => {
    onExpiredRef.current = onExpired;
  }, [onExpired]);
  const onChildModeChangeRef = useRef(onChildModeChange);
  useEffect(() => {
    onChildModeChangeRef.current = onChildModeChange;
  }, [onChildModeChange]);
  useEffect(() => {
    onChildModeChangeRef.current?.(mode === 'child');
    return () => {
      onChildModeChangeRef.current?.(false);
    };
  }, [mode]);
  const actionRef = useRef<AbortController | null>(null);
  const mountedRef = useRef(true);
  const limitTriggeredRef = useRef(false);

  useEffect(() => {
    mountedRef.current = true;
    return () => {
      mountedRef.current = false;
      actionRef.current?.abort('unmount');
    };
  }, []);

  useEffect(() => {
    if (mode === 'child') return;
    const controller = new AbortController();
    const timeout = setTimeout(() => controller.abort('timeout'), 10_000);
    let active = true;

    async function load() {
      try {
        if (mode === 'console') {
          const c = await getCompanionConsent(token, controller.signal);
          if (active) {
            setConsent(c);
            setError('');
          }
        } else if (mode === 'summaries') {
          const s = await listCompanionSummaries(token, controller.signal);
          if (active) {
            setSummaries(s);
            setError('');
          }
        }
      } catch (err) {
        if (!active) return;
        if (controller.signal.aborted && controller.signal.reason !== 'timeout') return;
        if (err instanceof AuthError && err.status === 401) onExpiredRef.current();
        else setError('暂时无法加载伙伴数据，请重试。');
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
  }, [token, mode, reloadSeq]);

  // Monotonic timer while child session is active (never resets on activity switch; auto-ends at duration limit)
  useEffect(() => {
    if (mode !== 'child' || session?.state !== 'active') return;
    const durationLimit = session.durationSeconds;
    const sessionId = session.id;
    const id = setInterval(() => {
      setElapsed(prev => {
        const next = prev + 1;
        if (next >= durationLimit && !limitTriggeredRef.current) {
          limitTriggeredRef.current = true;
          const controller = new AbortController();
          void transitionCompanionSession(
            token,
            sessionId,
            { action: 'end', reason: 'duration_limit', elapsedSeconds: next },
            controller.signal,
          )
            .then(updated => {
              if (mountedRef.current) setSession(updated);
            })
            .catch(() => {
              if (mountedRef.current) {
                setSession(cur => (cur ? { ...cur, state: 'ended', endReason: 'duration_limit' } : cur));
              }
            });
        }
        return next;
      });
    }, 1000);
    return () => clearInterval(id);
  }, [mode, session?.state, session?.durationSeconds, session?.id, token]);

  async function runAction<T>(fn: (signal: AbortSignal) => Promise<T>, onSuccess: (res: T) => void, failMsg: string) {
    actionRef.current?.abort('superseded');
    const controller = new AbortController();
    actionRef.current = controller;
    const timeout = setTimeout(() => controller.abort('timeout'), 10_000);
    setBusy(true);
    setError('');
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

  function updateConsentPatch(patch: Partial<CompanionConsent>) {
    if (!consent) return;
    const next = { ...consent, ...patch };
    void runAction(
      signal =>
        saveCompanionConsent(
          token,
          {
            interactionGranted: next.interactionGranted,
            parentSummaryGranted: next.parentSummaryGranted,
            longTermCognitionGranted: next.longTermCognitionGranted,
            caregiverPresent: next.caregiverPresent,
            durationMinutes: next.durationMinutes,
          },
          signal,
        ),
      saved => setConsent(saved),
      '授权更新失败，原设置已保留，请重试。',
    );
  }

  function launchChildMode() {
    limitTriggeredRef.current = false;
    void runAction(
      signal => startCompanionSession(token, 'free_chat', signal),
      created => {
        setSession(created);
        setElapsed(created.elapsedSeconds);
        setMode('child');
      },
      '无法开启儿童模式：请确认 3–6 岁适龄、互动授权与家长在旁照护已开启。',
    );
  }

  function stepSession(
    action: 'child_accept' | 'child_decline' | 'switch_activity' | 'pause' | 'resume' | 'safety_abort' | 'end',
    activity?: CompanionActivity,
  ) {
    if (!session) return;
    void runAction(
      signal =>
        transitionCompanionSession(
          token,
          session.id,
          { action, activity, elapsedSeconds: elapsed },
          signal,
        ),
      updated => {
        setSession(updated);
        if (updated.elapsedSeconds > elapsed) setElapsed(updated.elapsedSeconds);
        if (action === 'child_decline') {
          setMode('console');
        }
      },
      '状态切换失败，请重试或直接退出。',
    );
  }

  if (mode === 'summaries') {
    return (
      <ScrollView style={styles.container} contentContainerStyle={styles.page}>
        <PageHeader title="互动摘要" leading={<InlineAction label="返回" onPress={() => setMode('console')} />} />
        <Text style={styles.notice}>
          家长可见摘要为独立授权项。儿童自述不等于已核实事实，AI 摘要不作为独立事实证据；疑似伤害按专业流程处理，不机械转发。
        </Text>
        {error ? (
          <View style={styles.errorRow}>
            <Text style={styles.error}>{error}</Text>
            <InlineAction label="重试" onPress={() => setReloadSeq(n => n + 1)} />
          </View>
        ) : null}
        {!summaries.authorized ? (
          <Text style={typography.meta}>当前未开启「家长可见摘要」授权，不展示任何互动摘要。</Text>
        ) : !summaries.summaries.length ? (
          <Text style={typography.meta}>暂无已授权的互动摘要。</Text>
        ) : (
          summaries.summaries.map(item => (
            <View key={item.id} style={styles.card}>
              <Text style={styles.rowTitle}>
                {ACTIVITY_LABELS[item.activity as CompanionActivity] || item.activity}
              </Text>
              <Text style={styles.body}>{item.summaryText}</Text>
              <Text style={typography.meta}>{item.childQuoteNote}</Text>
              <InlineAction
                label="删除此条摘要"
                onPress={() =>
                  void runAction(
                    signal => removeCompanionSummary(token, item.id, signal),
                    () => setReloadSeq(n => n + 1),
                    '删除摘要失败，请重试。',
                  )
                }
              />
            </View>
          ))
        )}
      </ScrollView>
    );
  }

  if (mode === 'child' && session) {
    const remaining = Math.max(0, session.durationSeconds - elapsed);
    const mm = String(Math.floor(remaining / 60)).padStart(2, '0');
    const ss = String(remaining % 60).padStart(2, '0');

    if (session.state === 'awaiting_child_consent') {
      return (
        <ScrollView style={styles.container} contentContainerStyle={styles.page}>
          <PageHeader title="AI 小芽 · 待儿童同意" leading={<InlineAction label="返回家长端" onPress={() => stepSession('child_decline')} />} />
          {error ? <Text style={styles.error}>{error}</Text> : null}
          <View style={styles.card}>
            <Text style={styles.sectionTitle}>你好呀，{childName || '小朋友'}！我是 AI 小芽</Text>
            <Text style={styles.body}>
              我是屏幕里的 AI 伙伴，不是真人朋友。如果你不想玩，或者想找爸爸妈妈，随时都可以按退出离开。
            </Text>
            <Button title="我愿意，开始玩一会儿" disabled={busy} onPress={() => stepSession('child_accept')} />
            <Button title="不想玩，现在退出" disabled={busy} onPress={() => stepSession('child_decline')} />
          </View>
        </ScrollView>
      );
    }

    if (session.state === 'safety_aborted' || session.state === 'ended') {
      return (
        <ScrollView style={styles.container} contentContainerStyle={styles.page}>
          <PageHeader title={session.state === 'safety_aborted' ? '安全中止（终态）' : '本次互动已结束'} />
          <Text style={styles.warnBox}>
            {session.state === 'safety_aborted'
              ? '已立即停止录音与普通语音输出，本会话不得恢复普通互动。请将设备交给身旁可信赖的安全成人。'
              : '本次会话已进入终态，下次需要由家长重新核验授权后开启新会话。'}
          </Text>
          <Button title="返回家长控制台" onPress={() => setMode('console')} />
        </ScrollView>
      );
    }

    return (
      <ScrollView style={styles.container} contentContainerStyle={styles.page}>
        <PageHeader
          title={`AI 小芽 · 剩余 ${mm}:${ss}`}
          leading={
            <InlineAction
              label="退出"
              onPress={() => {
                if (error) setMode('console');
                else stepSession('end');
              }}
            />
          }
        />
        {error ? <Text style={styles.error}>{error}</Text> : null}
        <Text style={styles.notice}>
          语音安全门控：输入识别 → 风险检查 → 完整回复 → 输出检查 → 授权复核 → 播放（禁止未审流式播放；切换活动不重置计时）。
        </Text>
        <ScrollView horizontal showsHorizontalScrollIndicator={false} contentContainerStyle={styles.chipRow}>
          {(Object.keys(ACTIVITY_LABELS) as CompanionActivity[]).map(act => (
            <Pressable
              key={act}
              disabled={busy || session.state !== 'active'}
              onPress={() => stepSession('switch_activity', act)}
              style={[styles.chip, session.activity === act && styles.chipActive]}
            >
              <Text style={session.activity === act ? styles.chipTextActive : styles.chipText}>
                {ACTIVITY_LABELS[act]}
              </Text>
            </Pressable>
          ))}
        </ScrollView>
        <View style={styles.card}>
          <Text style={styles.rowTitle}>当前活动：{ACTIVITY_LABELS[session.activity]}</Text>
          <Text style={typography.meta}>{ACTIVITY_NOTES[session.activity]}</Text>
          <Text style={typography.meta}>
            注：真实儿童语音采集与审核方案待专项安全放行，当前为 L2 安全门控受控容器。
          </Text>
        </View>
        {session.state === 'paused' ? (
          <Button title="重新核验授权与剩余时长并恢复" disabled={busy} onPress={() => stepSession('resume')} />
        ) : (
          <Button title="暂停互动" disabled={busy} onPress={() => stepSession('pause')} />
        )}
        <Button title="触发安全中止（终态）" variant="danger" disabled={busy} onPress={() => stepSession('safety_abort')} />
      </ScrollView>
    );
  }

  const canStart = Boolean(consent?.ageEligible && consent.interactionGranted && consent.caregiverPresent);

  return (
    <ScrollView style={styles.container} contentContainerStyle={styles.page}>
      <PageHeader title="伙伴 · 家长控制台" />
      <Text style={typography.meta}>
        L2 候选受控入口 · 固定虚拟 IP「小芽」（明确为 AI 伙伴，不替代成人照护，真实儿童上线须通过专项安全评审）。
      </Text>
      {error ? (
        <View style={styles.errorRow}>
          <Text style={styles.error}>{error}</Text>
          <InlineAction label="重试" onPress={() => setReloadSeq(n => n + 1)} />
        </View>
      ) : null}
      {consent && !consent.ageEligible ? (
        <Text style={styles.warnBox}>当前儿童年龄不在 3–6 岁适龄范围内，已禁止开启普通儿童互动。</Text>
      ) : null}

      {consent ? (
        <View style={styles.card}>
          <Text style={styles.sectionTitle}>三项独立授权与照护控制</Text>
          <View style={styles.switchRow}>
            <View style={styles.switchBody}>
              <Text style={styles.rowTitle}>1. 互动处理授权（必需）</Text>
              <Text style={typography.meta}>撤回后立即终止在途会话</Text>
            </View>
            <Switch
              disabled={busy}
              value={consent.interactionGranted}
              onValueChange={v => updateConsentPatch({ interactionGranted: v })}
            />
          </View>
          <View style={styles.switchRow}>
            <View style={styles.switchBody}>
              <Text style={styles.rowTitle}>照护条件确认（必需）</Text>
              <Text style={typography.meta}>确认当前有家长在旁照护</Text>
            </View>
            <Switch
              disabled={busy}
              value={consent.caregiverPresent}
              onValueChange={v => updateConsentPatch({ caregiverPresent: v })}
            />
          </View>
          <View style={styles.switchRow}>
            <View style={styles.switchBody}>
              <Text style={styles.rowTitle}>2. 家长可见摘要（默认关闭）</Text>
              <Text style={typography.meta}>不因开启互动授权而自动开启</Text>
            </View>
            <Switch
              disabled={busy}
              value={consent.parentSummaryGranted}
              onValueChange={v => updateConsentPatch({ parentSummaryGranted: v })}
            />
          </View>
          <View style={styles.switchRow}>
            <View style={styles.switchBody}>
              <Text style={styles.rowTitle}>3. 长期认知使用（默认关闭）</Text>
              <Text style={typography.meta}>仅长期使用不向家长直接或间接披露原话</Text>
            </View>
            <Switch
              disabled={busy}
              value={consent.longTermCognitionGranted}
              onValueChange={v => updateConsentPatch({ longTermCognitionGranted: v })}
            />
          </View>
        </View>
      ) : null}

      <Button
        title={`为 ${childName || '孩子'} 开启儿童模式（须儿童同意）`}
        disabled={!canStart || busy}
        onPress={launchChildMode}
      />
      <Button title="查看家长侧互动摘要" onPress={() => setMode('summaries')} />
      {consent?.interactionGranted ? (
        <Button
          title="撤回全部伙伴授权"
          variant="danger"
          disabled={busy}
          onPress={() =>
            updateConsentPatch({
              interactionGranted: false,
              parentSummaryGranted: false,
              longTermCognitionGranted: false,
              caregiverPresent: false,
            })
          }
        />
      ) : null}
    </ScrollView>
  );
}

const styles = StyleSheet.create({
  container: { flex: 1, backgroundColor: palette.canvas },
  page: { padding: 24, gap: 14, paddingBottom: 32 },
  sectionTitle: { fontSize: 18, fontWeight: '600', color: palette.ink },
  rowTitle: { fontSize: 15, fontWeight: '600', color: palette.ink },
  body: { fontSize: 15, lineHeight: 24, color: palette.ink },
  card: {
    backgroundColor: palette.surface,
    borderRadius: 16,
    borderWidth: 1,
    borderColor: palette.divider,
    padding: 16,
    gap: 12,
  },
  notice: {
    backgroundColor: palette.sage,
    borderRadius: 12,
    padding: 12,
    fontSize: 14,
    lineHeight: 22,
    color: palette.ink,
  },
  warnBox: {
    backgroundColor: palette.clayWash,
    borderRadius: 12,
    padding: 12,
    fontSize: 14,
    lineHeight: 22,
    color: palette.clay,
  },
  errorRow: { flexDirection: 'row', alignItems: 'center', justifyContent: 'space-between', gap: 12 },
  error: { fontSize: 14, color: palette.clay, flex: 1 },
  switchRow: { flexDirection: 'row', alignItems: 'center', justifyContent: 'space-between', gap: 12 },
  switchBody: { flex: 1, minWidth: 0, gap: 2 },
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
});
