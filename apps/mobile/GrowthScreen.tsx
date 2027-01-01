import { useEffect, useRef, useState } from 'react';
import { KeyboardAvoidingView, Platform, Pressable, ScrollView, StyleSheet, TextInput, View } from 'react-native';
import { Button, InlineAction, PageHeader, Text, palette, typography } from './appearance';
import {
  AuthError,
  appendGrowthObservation,
  fetchGrowthEventDetail,
  fetchGrowthOverview,
  fetchGrowthTimeline,
  type GrowthEventItem,
  type GrowthOverview,
  type GrowthTimeline,
} from './growth';

type ViewMode = 'home' | 'portrait' | 'timeline' | 'event';

export function GrowthScreen({
  token,
  onExpired,
  onOpenCognition,
  onOpenPlans,
}: {
  token: string;
  onExpired: () => void;
  onOpenCognition: () => void;
  onOpenPlans?: () => void;
}) {
  const [mode, setMode] = useState<ViewMode>('home');
  const [overview, setOverview] = useState<GrowthOverview | null>(null);
  const [timeline, setTimeline] = useState<GrowthTimeline | null>(null);
  const [domainFilter, setDomainFilter] = useState('all');
  const [timeFilter, setTimeFilter] = useState<'all' | 'known' | 'unknown'>('all');
  const [selectedEvent, setSelectedEvent] = useState<GrowthEventItem | null>(null);
  const [reloadSeq, setReloadSeq] = useState(0);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  // Supplemental observation form (AT-20 / AT-31)
  const [obsSubject, setObsSubject] = useState<'child' | 'parent' | 'family'>('child');
  const [obsText, setObsText] = useState('');
  const [obsDate, setObsDate] = useState('');
  const [obsBusy, setObsBusy] = useState(false);
  const [obsMessage, setObsMessage] = useState('');

  const onExpiredRef = useRef(onExpired);
  useEffect(() => {
    onExpiredRef.current = onExpired;
  }, [onExpired]);
  const actionControllerRef = useRef<AbortController | null>(null);
  const mountedRef = useRef(true);

  useEffect(() => {
    mountedRef.current = true;
    return () => {
      mountedRef.current = false;
      actionControllerRef.current?.abort('unmount');
    };
  }, []);

  useEffect(() => {
    if (mode === 'event') return;
    const controller = new AbortController();
    const timeout = setTimeout(() => controller.abort('timeout'), 10_000);
    let active = true;

    async function load() {
      try {
        if (mode === 'home' || mode === 'portrait') {
          const data = await fetchGrowthOverview(token, controller.signal);
          if (active) {
            setOverview(data);
            setError('');
          }
        } else if (mode === 'timeline') {
          const data = await fetchGrowthTimeline(
            token,
            { domain: domainFilter, timePrecision: timeFilter },
            controller.signal,
          );
          if (active) {
            setTimeline(data);
            setError('');
          }
        }
      } catch (err) {
        if (!active) return;
        if (controller.signal.aborted && controller.signal.reason !== 'timeout') return;
        if (err instanceof AuthError && err.status === 401) onExpiredRef.current();
        else setError(mode === 'timeline' ? '暂时无法加载成长时间线，请稍后重试。' : '暂时无法加载成长档案，请稍后重试。');
      } finally {
        clearTimeout(timeout);
        if (active) setLoading(false);
      }
    }

    void load();
    return () => {
      active = false;
      clearTimeout(timeout);
      controller.abort('cleanup');
    };
  }, [token, mode, domainFilter, timeFilter, reloadSeq]);

  function triggerReload() {
    setLoading(true);
    setError('');
    setReloadSeq(n => n + 1);
  }

  async function openEvent(id: string) {
    actionControllerRef.current?.abort('superseded');
    const controller = new AbortController();
    actionControllerRef.current = controller;
    const timeout = setTimeout(() => controller.abort('timeout'), 10_000);
    setError('');
    setObsMessage('');
    setObsText('');
    setObsDate('');
    setLoading(true);
    try {
      const detail = await fetchGrowthEventDetail(token, id, controller.signal);
      if (mountedRef.current && !controller.signal.aborted) {
        setSelectedEvent(detail);
        setMode('event');
      }
    } catch (err) {
      if (!mountedRef.current) return;
      if (controller.signal.aborted && controller.signal.reason !== 'timeout') return;
      if (err instanceof AuthError && err.status === 401) onExpiredRef.current();
      else setError(controller.signal.reason === 'timeout' ? '请求超时，请稍后重试。' : '该事件已撤回或暂时无法读取。');
    } finally {
      clearTimeout(timeout);
      if (actionControllerRef.current === controller) {
        actionControllerRef.current = null;
      }
      if (mountedRef.current && (!controller.signal.aborted || controller.signal.reason === 'timeout')) {
        setLoading(false);
      }
    }
  }

  async function submitObservation() {
    if (!selectedEvent || !obsText.trim() || obsBusy) return;
    actionControllerRef.current?.abort('superseded');
    const controller = new AbortController();
    actionControllerRef.current = controller;
    const timeout = setTimeout(() => controller.abort('timeout'), 10_000);
    setObsBusy(true);
    setObsMessage('');
    const reqKey = `evt-obs-${selectedEvent.id}-${Date.now()}`;
    const trimmedDate = obsDate.trim();
    try {
      await appendGrowthObservation(
        token,
        selectedEvent.id,
        {
          subject: obsSubject,
          text: obsText.trim(),
          occurredFrom: trimmedDate || undefined,
          occurredTo: trimmedDate || undefined,
        },
        reqKey,
        controller.signal,
      );
      if (mountedRef.current && !controller.signal.aborted) {
        setObsText('');
        setObsDate('');
        setObsMessage('已作为独立新观察保存，原事件原文未受影响。');
      }
    } catch (err) {
      if (!mountedRef.current) return;
      if (controller.signal.aborted && controller.signal.reason !== 'timeout') return;
      if (err instanceof AuthError && err.status === 401) onExpiredRef.current();
      else if (err instanceof AuthError && err.status === 400) {
        setObsMessage('请检查观察内容或日期格式（YYYY-MM-DD）。');
      } else if (controller.signal.reason === 'timeout') {
        setObsMessage('提交超时，已保留输入，请重试。');
      } else {
        setObsMessage('补充观察保存失败，已保留输入，请重试。');
      }
    } finally {
      clearTimeout(timeout);
      if (actionControllerRef.current === controller) {
        actionControllerRef.current = null;
      }
      if (mountedRef.current && (!controller.signal.aborted || controller.signal.reason === 'timeout')) {
        setObsBusy(false);
      }
    }
  }

  if (mode === 'portrait') {
    return (
      <ScrollView style={styles.container} contentContainerStyle={styles.page}>
        <PageHeader title="成长画像" leading={<InlineAction label="返回" onPress={() => setMode('home')} />} />
        <Text style={styles.notice}>
          成长画像是当前有效家庭认知的只读描述性投影，无评分、排名或人格标签。如需核对来源或纠错，请进入家庭认知详情。
        </Text>
        {error ? (
          <View style={styles.errorRow}>
            <Text style={styles.error}>{error}</Text>
            <InlineAction label="重试" onPress={triggerReload} />
          </View>
        ) : null}
        {!overview?.portraitBlocks?.length ? (
          <Text style={typography.meta}>暂无有效认知投影，保持未知。</Text>
        ) : (
          overview.portraitBlocks.map(block => (
            <View key={block.id} style={styles.card}>
              <Text style={typography.meta}>{block.domains.join(' · ') || block.kind}</Text>
              <Text style={styles.body}>{block.text}</Text>
              <InlineAction label="在家庭认知中核对与纠错" onPress={onOpenCognition} />
            </View>
          ))
        )}
      </ScrollView>
    );
  }

  if (mode === 'timeline') {
    const domains = ['all', ...(timeline?.domains || [])];
    const uniqueKnownCount = (timeline?.knownEvents || []).filter(ev => !ev.possibleDuplicateOf).length;
    return (
      <ScrollView style={styles.container} contentContainerStyle={styles.page}>
        <PageHeader title="成长时间线" leading={<InlineAction label="返回" onPress={() => setMode('home')} />} />
        <Text style={typography.meta}>按事件实际发生时间投影，未知发生时间单列展示，疑似重复不累计。</Text>
        <ScrollView horizontal showsHorizontalScrollIndicator={false} contentContainerStyle={styles.chipRow}>
          {domains.map(d => (
            <Pressable
              key={d}
              onPress={() => setDomainFilter(d)}
              style={[styles.chip, domainFilter === d && styles.chipActive]}
            >
              <Text style={domainFilter === d ? styles.chipTextActive : styles.chipText}>
                {d === 'all' ? '全部领域' : d}
              </Text>
            </Pressable>
          ))}
        </ScrollView>
        <View style={styles.chipRow}>
          {(['all', 'known', 'unknown'] as const).map(tf => (
            <Pressable
              key={tf}
              onPress={() => setTimeFilter(tf)}
              style={[styles.chip, timeFilter === tf && styles.chipActive]}
            >
              <Text style={timeFilter === tf ? styles.chipTextActive : styles.chipText}>
                {tf === 'all' ? '全部时间' : tf === 'known' ? '已知时间' : '时间未知'}
              </Text>
            </Pressable>
          ))}
        </View>
        {error ? (
          <View style={styles.errorRow}>
            <Text style={styles.error}>{error}</Text>
            <InlineAction label="重试" onPress={triggerReload} />
          </View>
        ) : null}
        {loading ? <Text style={typography.meta}>正在加载…</Text> : null}

        {!!timeline?.knownEvents?.length && (
          <View style={styles.section}>
            <Text style={styles.sectionTitle}>按发生时间（{uniqueKnownCount} 条独立事件）</Text>
            {timeline.knownEvents.map(ev => (
              <Pressable key={ev.id} style={styles.card} onPress={() => void openEvent(ev.id)}>
                <Text style={typography.meta}>
                  {ev.occurredFrom}（{ev.timePrecision === 'exact' ? '精确' : '近似'}） · {ev.subject} · {ev.kind}
                </Text>
                <Text style={styles.body}>{ev.description}</Text>
                {ev.possibleDuplicateOf ? (
                  <Text style={styles.warnText}>疑似重复事件 · 保留不确定性，不累计计数</Text>
                ) : null}
              </Pressable>
            ))}
          </View>
        )}

        {!!timeline?.unknownEvents?.length && (
          <View style={styles.section}>
            <Text style={styles.sectionTitle}>发生时间未知（单列 · 不以记录时间冒充）</Text>
            {timeline.unknownEvents.map(ev => (
              <Pressable key={ev.id} style={styles.card} onPress={() => void openEvent(ev.id)}>
                <Text style={typography.meta}>发生时间未知 · {ev.subject} · {ev.kind}</Text>
                <Text style={styles.body}>{ev.description}</Text>
                {ev.possibleDuplicateOf ? (
                  <Text style={styles.warnText}>疑似重复事件 · 保留不确定性，不累计计数</Text>
                ) : null}
              </Pressable>
            ))}
          </View>
        )}

        {!loading && !timeline?.knownEvents?.length && !timeline?.unknownEvents?.length && (
          <Text style={typography.meta}>当前筛选条件下暂无有效成长事件。</Text>
        )}
      </ScrollView>
    );
  }

  if (mode === 'event' && selectedEvent) {
    return (
      <KeyboardAvoidingView style={styles.container} behavior={Platform.OS === 'ios' ? 'padding' : undefined}>
        <ScrollView style={styles.container} contentContainerStyle={styles.page} keyboardShouldPersistTaps="handled">
          <PageHeader title="成长事件详情" leading={<InlineAction label="返回" onPress={() => setMode('timeline')} />} />
          <View style={styles.card}>
            <Text style={typography.meta}>
              主体：{selectedEvent.subject} · 类型：{selectedEvent.kind} · 领域：{selectedEvent.domains.join(' / ')}
            </Text>
            <Text style={typography.meta}>
              发生时间：
              {selectedEvent.timePrecision === 'unknown'
                ? '未知（不以记录时间冒充）'
                : `${selectedEvent.occurredFrom}（${selectedEvent.timePrecision === 'exact' ? '精确' : '近似'}）`}
            </Text>
            {selectedEvent.possibleDuplicateOf ? (
              <Text style={styles.warnText}>疑似重复事件 · 不计为多次独立发生</Text>
            ) : null}
            <Text style={styles.body}>{selectedEvent.description}</Text>
            <Text style={typography.meta}>关联有效来源：{selectedEvent.sources.length} 条</Text>
          </View>

          <View style={styles.card}>
            <Text style={styles.sectionTitle}>补充新观察（生成独立来源，不覆盖原文）</Text>
            <View style={styles.chipRow}>
              {(['child', 'parent', 'family'] as const).map(s => (
                <Pressable
                  key={s}
                  onPress={() => setObsSubject(s)}
                  style={[styles.chip, obsSubject === s && styles.chipActive]}
                >
                  <Text style={obsSubject === s ? styles.chipTextActive : styles.chipText}>
                    {s === 'child' ? '主要儿童' : s === 'parent' ? '家长' : '家庭'}
                  </Text>
                </Pressable>
              ))}
            </View>
            <TextInput
              style={styles.input}
              placeholder="发生日期（选填，YYYY-MM-DD，不确定可留空）"
              value={obsDate}
              onChangeText={setObsDate}
            />
            <TextInput
              style={[styles.input, styles.multiline]}
              placeholder="记录这次新观察到的具体情境与表现（必填）"
              value={obsText}
              onChangeText={setObsText}
              multiline
            />
            {obsMessage ? <Text style={typography.meta}>{obsMessage}</Text> : null}
            <Button
              title={obsBusy ? '正在保存…' : '保存补充观察'}
              disabled={!obsText.trim() || obsBusy}
              onPress={() => void submitObservation()}
            />
          </View>
        </ScrollView>
      </KeyboardAvoidingView>
    );
  }

  return (
    <ScrollView style={styles.container} contentContainerStyle={styles.page}>
      <PageHeader title="成长" />
      <Text style={typography.meta}>
        基于当前有效记录整理的描述性回看，无评分、排名或人格标签，也不自动布置任务。
      </Text>
      {error ? (
        <View style={styles.errorRow}>
          <Text style={styles.error}>{error}</Text>
          <InlineAction label="重试" onPress={triggerReload} />
        </View>
      ) : null}

      <View style={styles.section}>
        <Text style={styles.sectionTitle}>近期有效变化</Text>
        {!overview?.recentBlocks?.length ? (
          <Text style={typography.meta}>暂无近期有效变化，保持未知。</Text>
        ) : (
          overview.recentBlocks.map(block => (
            <Pressable key={block.id} style={styles.card} onPress={onOpenCognition}>
              <Text style={typography.meta}>{block.domains.join(' · ') || block.kind}</Text>
              <Text style={styles.body}>{block.text}</Text>
            </Pressable>
          ))
        )}
      </View>

      <View style={styles.section}>
        <Text style={styles.sectionTitle}>成长档案与实践</Text>
        <View style={styles.card}>
          <Text style={styles.rowTitle}>成长画像（只读投影）</Text>
          <Text style={typography.meta}>
            当前有效投影 {overview?.portraitBlocks?.length ?? 0} 条 · 复用家庭认知权威来源
          </Text>
          <InlineAction label="查看完整成长画像" onPress={() => setMode('portrait')} />
        </View>
        <View style={styles.card}>
          <Text style={styles.rowTitle}>成长时间线</Text>
          <Text style={typography.meta}>
            有效事件 {overview?.eventCount ?? 0} 条（其中时间未知 {overview?.unknownTimeCount ?? 0} 条单列）
          </Text>
          <InlineAction label="打开成长时间线" onPress={() => setMode('timeline')} />
        </View>
        {onOpenPlans ? (
          <View style={styles.card}>
            <Text style={styles.rowTitle}>实践计划与成长复盘</Text>
            <Text style={typography.meta}>家长确认后才启动，无儿童打卡与效果保证</Text>
            <InlineAction label="进入实践计划" onPress={onOpenPlans} />
          </View>
        ) : null}
      </View>
    </ScrollView>
  );
}

const styles = StyleSheet.create({
  container: { flex: 1, backgroundColor: palette.canvas },
  page: { padding: 24, gap: 16, paddingBottom: 32 },
  section: { gap: 12 },
  sectionTitle: { fontSize: 18, fontWeight: '600', color: palette.ink },
  rowTitle: { fontSize: 16, fontWeight: '600', color: palette.ink },
  body: { fontSize: 15, lineHeight: 24, color: palette.ink },
  card: {
    backgroundColor: palette.surface,
    borderRadius: 16,
    borderWidth: 1,
    borderColor: palette.divider,
    padding: 16,
    gap: 8,
  },
  notice: {
    backgroundColor: palette.sage,
    borderRadius: 12,
    padding: 12,
    fontSize: 14,
    lineHeight: 22,
    color: palette.ink,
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
  multiline: { minHeight: 84, textAlignVertical: 'top' },
});
