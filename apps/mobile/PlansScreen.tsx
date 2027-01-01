import { useEffect, useRef, useState } from 'react';
import { Alert, KeyboardAvoidingView, Platform, Pressable, ScrollView, StyleSheet, TextInput, View } from 'react-native';
import { Button, InlineAction, PageHeader, Text, palette, typography } from './appearance';
import {
  AuthError,
  addPlanFeedback,
  changePlanStatus,
  createPlan,
  fetchGrowthReview,
  getPlan,
  listPlans,
  updatePlan,
  type GrowthReview,
  type PlanStatus,
  type PlanWritePayload,
  type PracticePlan,
} from './plans';

type SubMode = 'list' | 'edit' | 'detail' | 'review';

const statusLabels: Record<PlanStatus, string> = {
  draft: '草稿',
  active: '进行中',
  paused: '已暂停',
  completed: '已完成',
  terminated: '已终止',
};

const emptyDraft: PlanWritePayload = {
  title: '',
  subject: 'parent',
  cycle: '',
  confirmStart: false,
  goal: '',
  scenario: '',
  strategy: '',
  observePoint: '',
  stopCondition: '',
  reason: '',
};

export function PlansScreen({
  token,
  onExpired,
  onExit,
}: {
  token: string;
  onExpired: () => void;
  onExit: () => void;
}) {
  const [mode, setMode] = useState<SubMode>('list');
  const [filter, setFilter] = useState('all');
  const [plans, setPlans] = useState<PracticePlan[]>([]);
  const [selected, setSelected] = useState<PracticePlan | null>(null);
  const [review, setReview] = useState<GrowthReview | null>(null);
  const [editingId, setEditingId] = useState<string | null>(null);
  const [draft, setDraft] = useState<PlanWritePayload>(emptyDraft);
  const [reloadSeq, setReloadSeq] = useState(0);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');

  // Feedback form
  const [fbExecuted, setFbExecuted] = useState(true);
  const [fbAction, setFbAction] = useState('');
  const [fbReaction, setFbReaction] = useState('');
  const [fbFeeling, setFbFeeling] = useState('');
  const [fbAdverse, setFbAdverse] = useState('');
  const [fbMessage, setFbMessage] = useState('');

  const onExpiredRef = useRef(onExpired);
  useEffect(() => {
    onExpiredRef.current = onExpired;
  }, [onExpired]);
  const actionRef = useRef<AbortController | null>(null);
  const mountedRef = useRef(true);
  const fbSeqRef = useRef(0);

  useEffect(() => {
    mountedRef.current = true;
    return () => {
      mountedRef.current = false;
      actionRef.current?.abort('unmount');
    };
  }, []);

  useEffect(() => {
    if (mode !== 'list' && mode !== 'review') return;
    const controller = new AbortController();
    const timeout = setTimeout(() => controller.abort('timeout'), 10_000);
    let active = true;

    async function load() {
      try {
        if (mode === 'list') {
          const items = await listPlans(token, filter, controller.signal);
          if (active) {
            setPlans(items);
            setError('');
          }
        } else {
          const data = await fetchGrowthReview(token, controller.signal);
          if (active) {
            setReview(data);
            setError('');
          }
        }
      } catch (err) {
        if (!active) return;
        if (controller.signal.aborted && controller.signal.reason !== 'timeout') return;
        if (err instanceof AuthError && err.status === 401) onExpiredRef.current();
        else setError('暂时无法加载数据，请重试。');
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
  }, [token, mode, filter, reloadSeq]);

  async function runAction<T>(fn: (signal: AbortSignal) => Promise<T>, onSuccess: (res: T) => void, failMsg: string) {
    actionRef.current?.abort('superseded');
    const controller = new AbortController();
    actionRef.current = controller;
    const timeout = setTimeout(() => controller.abort('timeout'), 10_000);
    setBusy(true);
    setError('');
    try {
      const result = await fn(controller.signal);
      if (mountedRef.current && !controller.signal.aborted) onSuccess(result);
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

  function openDetail(id: string) {
    setFbMessage('');
    void runAction(
      signal => getPlan(token, id, signal),
      detail => {
        setSelected(detail);
        setMode('detail');
      },
      '暂时无法读取该实践计划。',
    );
  }

  function openEditor(plan?: PracticePlan) {
    if (plan) {
      const cur = plan.versions?.[0];
      setEditingId(plan.id);
      setDraft({
        title: plan.title,
        subject: plan.subject,
        cycle: plan.cycle || '',
        confirmStart: plan.status !== 'draft',
        goal: cur?.goal || '',
        scenario: cur?.scenario || '',
        strategy: cur?.strategy || '',
        observePoint: cur?.observePoint || '',
        stopCondition: cur?.stopCondition || '',
        reason: '',
      });
    } else {
      setEditingId(null);
      setDraft(emptyDraft);
    }
    setMode('edit');
  }

  function savePlan(confirmStart: boolean) {
    const payload: PlanWritePayload = { ...draft, confirmStart };
    void runAction(
      signal => (editingId ? updatePlan(token, editingId, payload, signal) : createPlan(token, payload, signal)),
      saved => {
        setSelected(saved);
        setMode('detail');
        setReloadSeq(n => n + 1);
      },
      confirmStart ? '请补齐标题、目标、情境、策略、观察点与停止条件后再启动。' : '保存草稿失败，请重试。',
    );
  }

  function confirmStatus(plan: PracticePlan, next: PlanStatus) {
    Alert.alert(
      `确认变更为「${statusLabels[next]}」`,
      next === 'completed'
        ? '「完成」仅表示家长结束本轮实践，不等于儿童能力达标；终态不可重启。'
        : next === 'terminated'
          ? '终止后将进入终态，如需再次尝试需新建计划。'
          : `确认将计划状态变更为「${statusLabels[next]}」吗？`,
      [
        { text: '取消', style: 'cancel' },
        {
          text: '确认',
          onPress: () =>
            void runAction(
              signal => changePlanStatus(token, plan.id, next, signal),
              updated => {
                setSelected(updated);
                setReloadSeq(n => n + 1);
              },
              '状态变更失败，请检查必填项或重试。',
            ),
        },
      ],
    );
  }

  function submitFeedback() {
    if (!selected || !fbAction.trim()) return;
    setFbMessage('');
    const reqKey = `plan-fb-${selected.id}-${fbSeqRef.current}`;
    void runAction(
      signal =>
        addPlanFeedback(
          token,
          selected.id,
          {
            planVersion: selected.currentVersion,
            sourceKind: 'independent',
            isExecuted: fbExecuted,
            actionOrReason: fbAction.trim(),
            childReaction: fbReaction.trim() || undefined,
            parentFeeling: fbFeeling.trim() || undefined,
            adverseEffect: fbAdverse.trim() || undefined,
          },
          reqKey,
          signal,
        ),
      () => {
        fbSeqRef.current += 1;
        setFbAction('');
        setFbReaction('');
        setFbFeeling('');
        setFbAdverse('');
        setFbMessage('实践反馈已保存。');
        openDetail(selected.id);
      },
      '反馈保存失败，输入已保留，请重试。',
    );
  }

  if (mode === 'review') {
    return (
      <ScrollView style={styles.container} contentContainerStyle={styles.page}>
        <PageHeader title="成长复盘" leading={<InlineAction label="返回" onPress={() => setMode('list')} />} />
        <Text style={styles.notice}>
          {review?.disclaimer || '成长复盘仅汇总当前有效观察、实际实践与负面变化，不输出因果效果，也不将自然发育归因于产品。'}
        </Text>
        {error ? (
          <View style={styles.errorRow}>
            <Text style={styles.error}>{error}</Text>
            <InlineAction label="重试" onPress={() => setReloadSeq(n => n + 1)} />
          </View>
        ) : null}
        <View style={styles.section}>
          <Text style={styles.sectionTitle}>有效观察（{review?.observations.length ?? 0}）</Text>
          {!review?.observations.length ? (
            <Text style={typography.meta}>暂无已发布的有效观察，保持未知。</Text>
          ) : (
            review.observations.map(obs => (
              <View key={obs.id} style={styles.card}>
                <Text style={typography.meta}>{obs.domains.join(' · ') || obs.kind}</Text>
                <Text style={styles.body}>{obs.text}</Text>
              </View>
            ))
          )}
        </View>
        <View style={styles.section}>
          <Text style={styles.sectionTitle}>实际实践记录（{review?.practices.length ?? 0}）</Text>
          {!review?.practices.length ? (
            <Text style={typography.meta}>暂无实践反馈，保持未知。</Text>
          ) : (
            review.practices.map(item => (
              <View key={`${item.planId}-${item.createdAt}`} style={styles.card}>
                <Text style={styles.rowTitle}>{item.planTitle}</Text>
                <Text style={typography.meta}>
                  {item.planVersion ? `v${item.planVersion}` : '未关联版本'} · {item.isExecuted ? '已实践' : '未执行'}
                  {item.duringPause ? ' · 暂停期' : ''}
                </Text>
                <Text style={styles.body}>{item.actionOrReason}</Text>
                {item.adverseEffect ? <Text style={styles.warnText}>负面反应：{item.adverseEffect}</Text> : null}
              </View>
            ))
          )}
        </View>
      </ScrollView>
    );
  }

  if (mode === 'edit') {
    const isNewVersion = Boolean(editingId && selected && selected.status !== 'draft');
    const readyToStart = Boolean(
      draft.title.trim() &&
        draft.goal.trim() &&
        draft.scenario.trim() &&
        draft.strategy.trim() &&
        draft.observePoint.trim() &&
        draft.stopCondition.trim(),
    );
    return (
      <KeyboardAvoidingView style={styles.container} behavior={Platform.OS === 'ios' ? 'padding' : undefined}>
        <ScrollView style={styles.container} contentContainerStyle={styles.page} keyboardShouldPersistTaps="handled">
          <PageHeader
            title={isNewVersion ? '调整目标（生成新版本）' : '实践计划编辑'}
            leading={<InlineAction label="返回" onPress={() => setMode(selected ? 'detail' : 'list')} />}
          />
          {isNewVersion ? (
            <Text style={styles.warnBox}>
              修改已启动计划将原子关闭当前版本并生成新版本，历史反馈仍保留在旧版本中，不追溯改写。
            </Text>
          ) : (
            <Text style={typography.meta}>草稿可不完整保存；家长确认启动前须明确可观察目标与停止条件。</Text>
          )}
          {error ? <Text style={styles.error}>{error}</Text> : null}
          <TextInput style={styles.input} placeholder="计划标题（启动必填）" value={draft.title} onChangeText={v => setDraft({ ...draft, title: v })} />
          <View style={styles.chipRow}>
            {(['parent', 'child', 'family'] as const).map(sub => (
              <Pressable key={sub} onPress={() => setDraft({ ...draft, subject: sub })} style={[styles.chip, draft.subject === sub && styles.chipActive]}>
                <Text style={draft.subject === sub ? styles.chipTextActive : styles.chipText}>
                  {sub === 'parent' ? '家长' : sub === 'child' ? '主要儿童' : '家庭'}
                </Text>
              </Pressable>
            ))}
          </View>
          <TextInput style={[styles.input, styles.multiline]} multiline placeholder="可观察目标描述（启动必填）" value={draft.goal} onChangeText={v => setDraft({ ...draft, goal: v })} />
          <TextInput style={styles.input} placeholder="适用情境（启动必填）" value={draft.scenario} onChangeText={v => setDraft({ ...draft, scenario: v })} />
          <TextInput style={[styles.input, styles.multiline]} multiline placeholder="自然生活策略（启动必填）" value={draft.strategy} onChangeText={v => setDraft({ ...draft, strategy: v })} />
          <TextInput style={styles.input} placeholder="观察重点（启动必填）" value={draft.observePoint} onChangeText={v => setDraft({ ...draft, observePoint: v })} />
          <TextInput style={[styles.input, styles.multiline]} multiline placeholder="停止条件 / 安全边界（启动必填）" value={draft.stopCondition} onChangeText={v => setDraft({ ...draft, stopCondition: v })} />
          <TextInput style={styles.input} placeholder="试行周期（选填）" value={draft.cycle} onChangeText={v => setDraft({ ...draft, cycle: v })} />
          {isNewVersion ? (
            <TextInput style={styles.input} placeholder="目标调整原因（选填）" value={draft.reason} onChangeText={v => setDraft({ ...draft, reason: v })} />
          ) : null}
          <Button
            title={isNewVersion ? '确认发布新版本' : '家长确认并启动计划'}
            disabled={!readyToStart || busy}
            onPress={() => savePlan(true)}
          />
          {!isNewVersion ? (
            <Button
              title="仅保存为草稿（暂不生效）"
              disabled={(!draft.title.trim() && !draft.goal.trim()) || busy}
              onPress={() => savePlan(false)}
            />
          ) : null}
        </ScrollView>
      </KeyboardAvoidingView>
    );
  }

  if (mode === 'detail' && selected) {
    const curVer = selected.versions?.[0];
    const isTerminal = selected.status === 'completed' || selected.status === 'terminated';
    return (
      <KeyboardAvoidingView style={styles.container} behavior={Platform.OS === 'ios' ? 'padding' : undefined}>
        <ScrollView style={styles.container} contentContainerStyle={styles.page} keyboardShouldPersistTaps="handled">
          <PageHeader title="计划详情" leading={<InlineAction label="返回" onPress={() => setMode('list')} />} />
          {error ? <Text style={styles.error}>{error}</Text> : null}
          <Text style={typography.meta}>
            状态：{statusLabels[selected.status]} · {selected.subject} · 目标 v{selected.currentVersion}
          </Text>
          <Text style={styles.sectionTitle}>{selected.title}</Text>
          {selected.hasAdverse && selected.status === 'active' ? (
            <View style={styles.warnBox}>
              <Text style={styles.warnText}>收到负面反应反馈：建议先暂停或调整策略，不强制坚持。</Text>
              <InlineAction label="立即暂停计划" onPress={() => confirmStatus(selected, 'paused')} />
            </View>
          ) : null}
          {curVer ? (
            <View style={styles.card}>
              <Text style={typography.meta}>当前目标（v{curVer.version}）</Text>
              <Text style={styles.body}>{curVer.goal || '未填写'}</Text>
              <Text style={typography.meta}>情境与策略</Text>
              <Text style={styles.body}>{curVer.scenario}：{curVer.strategy}</Text>
              <Text style={typography.meta}>观察重点</Text>
              <Text style={styles.body}>{curVer.observePoint}</Text>
              <Text style={styles.warnText}>停止条件：{curVer.stopCondition || '未填写'}</Text>
            </View>
          ) : null}

          {!isTerminal ? (
            <View style={styles.section}>
              <Button title={selected.status === 'draft' ? '补齐并确认启动' : '调整目标（生成新版本）'} disabled={busy} onPress={() => openEditor(selected)} />
              <View style={styles.chipRow}>
                {selected.status === 'active' ? (
                  <InlineAction label="暂停" onPress={() => confirmStatus(selected, 'paused')} />
                ) : selected.status === 'paused' ? (
                  <InlineAction label="恢复进行" onPress={() => confirmStatus(selected, 'active')} />
                ) : null}
                {selected.status === 'active' ? (
                  <InlineAction label="结束（完成）" onPress={() => confirmStatus(selected, 'completed')} />
                ) : null}
                <InlineAction label="终止" onPress={() => confirmStatus(selected, 'terminated')} />
              </View>
            </View>
          ) : null}

          {selected.status !== 'draft' ? (
            <View style={styles.card}>
              <Text style={styles.rowTitle}>记录实践反馈（关联 v{selected.currentVersion}）</Text>
              <View style={styles.chipRow}>
                <Pressable onPress={() => setFbExecuted(true)} style={[styles.chip, fbExecuted && styles.chipActive]}>
                  <Text style={fbExecuted ? styles.chipTextActive : styles.chipText}>记录实际行动</Text>
                </Pressable>
                <Pressable onPress={() => setFbExecuted(false)} style={[styles.chip, !fbExecuted && styles.chipActive]}>
                  <Text style={!fbExecuted ? styles.chipTextActive : styles.chipText}>记录未执行原因</Text>
                </Pressable>
              </View>
              <TextInput
                style={[styles.input, styles.multiline]}
                multiline
                placeholder={fbExecuted ? '实际行动描述（必填）' : '未执行原因（必填）'}
                value={fbAction}
                onChangeText={setFbAction}
              />
              <TextInput style={styles.input} placeholder="孩子反应（选填）" value={fbReaction} onChangeText={setFbReaction} />
              <TextInput style={styles.input} placeholder="家长感受（选填）" value={fbFeeling} onChangeText={setFbFeeling} />
              <TextInput style={styles.input} placeholder="不良影响/负面反应（选填，填写后将提示暂停）" value={fbAdverse} onChangeText={setFbAdverse} />
              {fbMessage ? <Text style={typography.meta}>{fbMessage}</Text> : null}
              <Button title={busy ? '保存中…' : '保存实践反馈'} disabled={!fbAction.trim() || busy} onPress={submitFeedback} />
            </View>
          ) : null}

          <View style={styles.section}>
            <Text style={styles.sectionTitle}>实践反馈历史（{selected.feedbacks?.length ?? 0}）</Text>
            {!selected.feedbacks?.length ? (
              <Text style={typography.meta}>暂无反馈，保持未知。</Text>
            ) : (
              selected.feedbacks.map(fb => (
                <View key={fb.id} style={styles.card}>
                  <Text style={typography.meta}>
                    {fb.planVersion ? `关联目标 v${fb.planVersion}` : '未关联版本'} · {fb.isExecuted ? '已实践' : '未执行'}
                    {fb.duringPause ? ' · 暂停期实践' : ''}
                  </Text>
                  <Text style={styles.body}>{fb.actionOrReason}</Text>
                  {fb.childReaction ? <Text style={typography.meta}>孩子反应：{fb.childReaction}</Text> : null}
                  {fb.parentFeeling ? <Text style={typography.meta}>家长感受：{fb.parentFeeling}</Text> : null}
                  {fb.adverseEffect ? <Text style={styles.warnText}>负面反应：{fb.adverseEffect}</Text> : null}
                </View>
              ))
            )}
          </View>
        </ScrollView>
      </KeyboardAvoidingView>
    );
  }

  return (
    <ScrollView style={styles.container} contentContainerStyle={styles.page}>
      <PageHeader title="实践计划" leading={<InlineAction label="返回" onPress={onExit} />} />
      <Text style={typography.meta}>
        仅家长主动确认后才启动，无儿童打卡，也不以完成代表儿童能力达标。
      </Text>
      <ScrollView horizontal showsHorizontalScrollIndicator={false} contentContainerStyle={styles.chipRow}>
        {[
          { k: 'all', l: '全部' },
          { k: 'active', l: '进行中' },
          { k: 'draft', l: '草稿' },
          { k: 'paused', l: '已暂停' },
          { k: 'ended', l: '已结束' },
        ].map(f => (
          <Pressable key={f.k} onPress={() => setFilter(f.k)} style={[styles.chip, filter === f.k && styles.chipActive]}>
            <Text style={filter === f.k ? styles.chipTextActive : styles.chipText}>{f.l}</Text>
          </Pressable>
        ))}
      </ScrollView>
      {error ? (
        <View style={styles.errorRow}>
          <Text style={styles.error}>{error}</Text>
          <InlineAction label="重试" onPress={() => setReloadSeq(n => n + 1)} />
        </View>
      ) : null}
      {!plans.length ? (
        <Text style={typography.meta}>暂无实践计划，AI 不会自动创建计划。</Text>
      ) : (
        plans.map(p => (
          <Pressable key={p.id} style={styles.card} onPress={() => openDetail(p.id)}>
            <Text style={styles.rowTitle}>{p.title}</Text>
            <Text style={typography.meta}>
              {statusLabels[p.status]} · {p.subject} · v{p.currentVersion}
              {p.hasAdverse ? ' · 含负面反应提醒' : ''}
            </Text>
          </Pressable>
        ))
      )}
      <Button title="新建实践计划" onPress={() => openEditor()} />
      <Button title="主动查看成长复盘" onPress={() => setMode('review')} />
    </ScrollView>
  );
}

const styles = StyleSheet.create({
  container: { flex: 1, backgroundColor: palette.canvas },
  page: { padding: 24, gap: 14, paddingBottom: 32 },
  section: { gap: 10 },
  sectionTitle: { fontSize: 18, fontWeight: '600', color: palette.ink },
  rowTitle: { fontSize: 16, fontWeight: '600', color: palette.ink },
  body: { fontSize: 15, lineHeight: 24, color: palette.ink },
  card: {
    backgroundColor: palette.surface,
    borderRadius: 16,
    borderWidth: 1,
    borderColor: palette.divider,
    padding: 16,
    gap: 6,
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
    gap: 6,
    fontSize: 14,
    color: palette.clay,
  },
  warnText: { fontSize: 13, color: palette.clay },
  errorRow: { flexDirection: 'row', alignItems: 'center', justifyContent: 'space-between', gap: 12 },
  error: { fontSize: 14, color: palette.clay, flex: 1 },
  chipRow: { flexDirection: 'row', flexWrap: 'wrap', gap: 8, paddingVertical: 4 },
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
  multiline: { minHeight: 76, textAlignVertical: 'top' },
});
