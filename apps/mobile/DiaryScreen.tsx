import { Ionicons } from '@expo/vector-icons';
import { ScienceReferences } from './ScienceReferences';
import { Button, confirmDiscard, DetailHeader, InlineAction, PageHeader, Text, TextInput, palette, titleFont, typography } from './appearance';
import { useEffect, useRef, useState } from 'react';
import { Alert, BackHandler, FlatList, KeyboardAvoidingView, Platform, Pressable, ScrollView, StyleSheet, View } from 'react-native';
import type { Conversation } from './advisor';
import { AuthError } from './auth';
import {
  checkDiary, listDiary, openDiaryConversation, readDiary, readDiaryAnalysis, saveDiary, startDiaryAnalysis,
  type DiaryAnalysis, type DiaryEntry, type DiarySafety,
} from './diary';
import { deleteDiary } from './governance';
import { voiceRecordingSupported } from './speech';

export function DiaryScreen({
  token, invalidationEpoch, onDirtyChange, onExit, onContinue, suspended = false,
}: {
  token: string;
  invalidationEpoch?: number;
  suspended?: boolean;
  onDirtyChange: (dirty: boolean) => void;
  onExit: () => void;
  onContinue: (conversation: Conversation) => void;
}) {
  const [page, setPage] = useState<'list' | 'detail' | 'edit'>('list');
  const [entries, setEntries] = useState<DiaryEntry[]>([]);
  const [active, setActive] = useState<DiaryEntry | null>(null);
  const [text, setText] = useState('');
  const [title, setTitle] = useState('');
  const [date, setDate] = useState('');
  const [error, setError] = useState('');
  const [check, setCheck] = useState<DiarySafety | null>(null);
  const [safetyAttempt, setSafetyAttempt] = useState(0);
  const [analysis, setAnalysis] = useState<DiaryAnalysis | null>(null);
  const [analysisLoadFailed, setAnalysisLoadFailed] = useState(false);
  const analysisKey = useRef<string | undefined>(undefined);
  const [notice, setNotice] = useState('');
  const [busy, setBusy] = useState(false);
  const [loading, setLoading] = useState(true);
  const listRef = useRef<FlatList<DiaryEntry>>(null);
  const savedOffset = useRef(0);
  const needsRestore = useRef(false);
  const scrollOffset = useRef(0);
  const [hasMore, setHasMore] = useState(false);
  const [reload, setReload] = useState(0);
  const pending = useRef<AbortController | null>(null);
  const draftRequest = useRef<{ text: string; title: string; date: string; key: string } | null>(null);

  const dirty = page === 'edit' && (text !== (active?.text ?? '') || title !== (active?.title ?? '') || date !== (active?.occurredFrom ?? ''));

  useEffect(() => {
    onDirtyChange(dirty);
    return () => onDirtyChange(false);
  }, [dirty, onDirtyChange]);

  useEffect(() => () => pending.current?.abort(), []);

  useEffect(() => {
    const controller = new AbortController();
    const timeout = setTimeout(() => {
      controller.abort();
      setError('读取超时，请重试。');
      setLoading(false);
    }, 8000);
    void listDiary(token, controller.signal).then(result => {
      if (!controller.signal.aborted) {
        setEntries(result);
        setHasMore(result.length === 30);
      }
    }).catch(failure => {
      if (!controller.signal.aborted) {
        if (failure instanceof AuthError && [401, 403].includes(failure.status)) {
          setEntries([]);
          setHasMore(false);
          setError('当前没有权限查看日记。请检查登录和授权状态。');
        } else {
          setError('历史读取失败，请重试。');
        }
      }
    }).finally(() => {
      clearTimeout(timeout);
      if (!controller.signal.aborted) setLoading(false);
    });
    return () => {
      clearTimeout(timeout);
      controller.abort();
    };
  }, [reload, token]);

  useEffect(() => {
    if (suspended) return;
    function leave() {
      if (pending.current) return;
      setError('');
      setNotice('');
      draftRequest.current = null;
      if (page === 'list') {
        onExit();
      } else if (page === 'edit' && active) {
        setPage('detail');
      } else {
        setPage('list');
        setCheck(null);
      }
    }
    const subscription = BackHandler.addEventListener('hardwareBackPress', () => {
      if (dirty) confirmDiscard(leave);
      else leave();
      return true;
    });
    return () => subscription.remove();
  }, [page, active, dirty, onExit, suspended]);

  const activeId = active?.id;
  const activeRevision = active?.revision;
  const analysisState = analysis?.state;

  const safetyState = check?.state;
  const safetyEpoch = check?.invalidationEpoch;

  useEffect(() => {
    if (suspended || page !== 'detail' || !activeId) return;
    const controller = new AbortController();
    const timeout = setTimeout(() => {
      controller.abort();
      setCheck({ state: 'failed', risk: 'unknown' });
    }, 8000);
    void checkDiary(token, controller.signal, activeId).then(result => {
      if (!controller.signal.aborted) {
        setCheck(result.revision === activeRevision ? result : { state: 'failed', risk: 'unknown' });
      }
    }).catch(() => {
      if (!controller.signal.aborted) setCheck({ state: 'failed', risk: 'unknown' });
    }).finally(() => clearTimeout(timeout));
    return () => {
      clearTimeout(timeout);
      controller.abort();
    };
  }, [activeId, activeRevision, invalidationEpoch, page, safetyAttempt, suspended, token]);

  useEffect(() => {
    if (suspended || page !== 'detail' || !activeId) return;
    const controller = new AbortController();
    let request: AbortController | undefined;
    let timeout: ReturnType<typeof setTimeout> | undefined;
    async function read() {
      if (request || !activeId) return;
      const current = new AbortController();
      request = current;
      timeout = setTimeout(() => {
        current.abort();
        setAnalysisLoadFailed(true);
      }, 8000);
      try {
        const result = await readDiaryAnalysis(token, current.signal, activeId);
        if (!controller.signal.aborted && !current.signal.aborted) {
          if (result.revision === activeRevision) {
            setAnalysis(result);
            setAnalysisLoadFailed(false);
          } else {
            setAnalysis(null);
            setAnalysisLoadFailed(true);
          }
        }
      } catch {
        if (!controller.signal.aborted && !current.signal.aborted) setAnalysisLoadFailed(true);
      } finally {
        clearTimeout(timeout);
        request = undefined;
      }
    }
    void read();
    const timer = analysisState === 'pending' || analysisState === 'running'
      ? setInterval(() => { void read(); }, 1200) : undefined;
    return () => {
      controller.abort();
      request?.abort();
      clearTimeout(timeout);
      clearInterval(timer);
    };
  }, [activeId, activeRevision, analysisState, invalidationEpoch, page, safetyEpoch, safetyState, suspended, token]);

  function startAnalysis(id: string) {
    void run(async signal => {
      analysisKey.current ??= Date.now().toString(36) + '-' + Math.random().toString(36).slice(2);
      const result = await startDiaryAnalysis(token, signal, id, analysisKey.current);
      if (!signal.aborted) {
        setAnalysis(result);
        setAnalysisLoadFailed(false);
        analysisKey.current = undefined;
      }
    }, '启动分析失败，请重试。');
  }

  async function run(action: (signal: AbortSignal) => Promise<void>, failure: string) {
    if (pending.current) return;
    const controller = new AbortController();
    pending.current = controller;
    setBusy(true);
    setError('');
    const timeout = setTimeout(() => controller.abort('timeout'), 12000);
    try {
      await action(controller.signal);
    } catch (reason) {
      if (!controller.signal.aborted || controller.signal.reason === 'timeout') {
        setError(reason instanceof AuthError && reason.status === 409
          ? '记录已在其他请求中修改。当前草稿仍保留，请复制草稿后重新打开详情。' : failure);
      }
    } finally {
      clearTimeout(timeout);
      if (!controller.signal.aborted || controller.signal.reason === 'timeout') setBusy(false);
      pending.current = null;
    }
  }

  function edit(entry: DiaryEntry | null) {
    draftRequest.current = null;
    setCheck(null);
    setActive(entry);
    setText(entry?.text ?? '');
    setTitle(entry?.title ?? '');
    if (page === 'list') {
      savedOffset.current = scrollOffset.current;
      needsRestore.current = scrollOffset.current > 0;
    }
    setDate(entry?.occurredFrom ?? '');
    setNotice('');
    setError('');
    setPage('edit');
  }

  function exitEditor() {
    function leave() {
      setError('');
      setNotice('');
      draftRequest.current = null;
      if (active) {
        setPage('detail');
      } else {
        setPage('list');
      }
    }
    if (dirty) confirmDiscard(leave);
    else leave();
  }

  function submit() {
    if (!text.trim()) return;
    if (date && !/^\d{4}-\d{2}-\d{2}$/.test(date)) {
      setError('请按 YYYY-MM-DD 填写日期，或留空。');
      return;
    }
    void run(async signal => {
      if (draftRequest.current?.text !== text || draftRequest.current.date !== date || draftRequest.current.title !== title) {
        draftRequest.current = { text, title, date, key: Date.now().toString(36) + '-' + Math.random().toString(36).slice(2) };
      }
      let result: DiaryEntry;
      try {
        result = await saveDiary(token, signal, text, title, date, active, draftRequest.current.key);
      } catch (failure) {
        if (!(failure instanceof AuthError) || failure.status !== 409 || !active) throw failure;
        const latest = await readDiary(token, signal, active.id);
        if (signal.aborted) return;
        setActive({ ...latest, recordedAt: active.recordedAt });
        setEntries(previous => previous.map(entry => entry.id === latest.id
          ? { ...latest, recordedAt: entry.recordedAt } : entry));
        setNotice('该日记已在其他设备更新。下方草稿已保留。再次保存会将草稿应用到最新版。');
        return;
      }
      if (signal.aborted) return;
      const updated = active ? { ...result, recordedAt: active.recordedAt } : result;
      setActive(updated);
      setEntries(current => active
        ? current.map(entry => entry.id === result.id ? { ...result, recordedAt: entry.recordedAt } : entry)
        : [result, ...current.filter(entry => entry.id !== result.id)]);
      if (!active) {
        savedOffset.current = 0;
        needsRestore.current = false;
        scrollOffset.current = 0;
      }
      setCheck(null);
      setAnalysis(null);
      setAnalysisLoadFailed(false);
      analysisKey.current = undefined;
      setPage('detail');
      setNotice('原文已保存。');
      draftRequest.current = null;
    }, '保存失败，草稿已保留。请检查日期和网络后重试。');
  }

  function voiceInput() {
    if (!voiceRecordingSupported) {
      setError('');
      setNotice('语音转文字即将开放，请直接使用文本输入。');
      return;
    }
  }

  if (page === 'edit') {
    return (
      <KeyboardAvoidingView style={styles.screen} behavior={Platform.OS === 'ios' ? 'padding' : undefined}>
        <ScrollView contentContainerStyle={styles.content} keyboardShouldPersistTaps="handled">
          <Button title="返回" disabled={busy} onPress={exitEditor} />
          <Text accessibilityRole="header" style={styles.title}>{active ? '编辑日记' : '新日记'}</Text>
          <Button title={busy ? '处理中…' : voiceRecordingSupported ? '语音转文字' : '语音转文字（即将开放）'} disabled={busy} onPress={voiceInput} />
          <TextInput accessibilityLabel="日记原文" placeholder="记录今天的经历" multiline
            value={text} onChangeText={setText} maxLength={16000}
            editable={!busy} style={[styles.input, styles.body]} textAlignVertical="top" />
          <Text>标题（选填）</Text>
          <TextInput accessibilityLabel="日记标题" style={styles.input} value={title}
            maxLength={120} editable={!busy} onChangeText={setTitle} />
          <Text>发生日期（选填）</Text>
          <TextInput accessibilityLabel="发生日期" placeholder="发生日期（选填，YYYY-MM-DD）"
            value={date} onChangeText={setDate} maxLength={10} editable={!busy} style={styles.input} />
          {notice ? <Text accessibilityLiveRegion="polite">{notice}</Text> : null}
          {dirty ? <Text>草稿未保存</Text> : null}
          {error ? <Text accessibilityLiveRegion="polite">{error}</Text> : null}
          <Button variant="primary" title={active ? '保存修改' : '仅记录'} disabled={busy || !text.trim()} onPress={submit} />
        </ScrollView>
      </KeyboardAvoidingView>
    );
  }

  if (page === 'detail' && active) {
    const current = active;
    const canDisplay = check?.risk === 'allowed' && analysis?.delivery === 'available' &&
      analysis.revision === current.revision && analysis.invalidationEpoch === check.invalidationEpoch &&
      (invalidationEpoch === undefined || analysis.invalidationEpoch >= invalidationEpoch);

    function confirmDeleteDiary() {
      Alert.alert('删除日记', '删除后该日记及关联分析将被失效和清理，确认删除吗？', [
        { text: '取消', style: 'cancel' },
        {
          text: '确认删除',
          style: 'destructive',
          onPress: () => void run(async signal => {
            await deleteDiary(token, signal, current.id);
            if (!signal.aborted) {
              setEntries(previous => previous.filter(item => item.id !== current.id));
              setActive(null);
              setAnalysis(null);
              setCheck(null);
              setNotice('');
              setPage('list');
            }
          }, '删除日记失败，请检查网络后重试。'),
        },
      ]);
    }

    const analysisActionLabel = analysis?.state === 'failed'
      ? '重试分析'
      : analysis?.state === 'completed'
        ? '重新分析'
        : '分析日记';

    return (
      <View style={styles.screen}>
        <DetailHeader
          title="日记详情"
          backLabel="返回日记"
          backDisabled={busy}
          menuDisabled={busy}
          onBack={() => {
            setPage('list');
            setNotice('');
            setCheck(null);
          }}
          menuItems={[
            { label: '编辑日记', disabled: busy, onPress: () => edit(current) },
            { label: '删除日记', destructive: true, disabled: busy, onPress: confirmDeleteDiary },
          ]}
        />
        <ScrollView contentContainerStyle={styles.detailContent}>
          <Text style={styles.detailMeta}>
            记录于 {new Date(current.recordedAt ?? current.savedAt).toLocaleDateString('zh-CN')}
          </Text>
          {current.title?.trim() ? (
            <Text accessibilityRole="header" style={styles.detailTitle}>{current.title.trim()}</Text>
          ) : null}
          <Text style={styles.detailMeta}>发生日期 · {current.occurredFrom ?? '未知'}</Text>
          <Text selectable style={styles.detailBody}>{current.text}</Text>
          {notice ? <Text accessibilityLiveRegion="polite" style={styles.detailMeta}>{notice}</Text> : null}

          <View style={styles.observationSection}>
            <View style={styles.observationHeader}>
              <Text accessibilityRole="header" style={styles.section}>成长观察</Text>
              {canDisplay && analysis.notice ? <Text style={styles.detailMeta}>{analysis.notice}</Text> : null}
            </View>
            {!check ? <Text accessibilityLiveRegion="polite" style={styles.detailMeta}>正在检查安全风险…</Text> : null}
            {check?.code === 'feature_coming_soon' ? (
              <Text accessibilityLiveRegion="polite" style={styles.detailMeta}>即将开放</Text>
            ) : check?.notice ? (
              <Text accessibilityLiveRegion="polite" style={styles.detailMeta}>{check.notice}</Text>
            ) : null}
            {check?.state === 'failed' && check.code !== 'feature_coming_soon' ? (
              <View style={styles.inlineRow}>
                <Text style={styles.detailMeta}>安全检查暂不可用。</Text>
                <InlineAction
                  label="重试安全检查"
                  disabled={busy}
                  onPress={() => { setCheck(null); setSafetyAttempt(value => value + 1); }}
                />
              </View>
            ) : null}
            {analysis?.state === 'pending' ? <Text accessibilityLiveRegion="polite" style={styles.detailMeta}>等待分析…</Text> : null}
            {analysis?.state === 'running' ? <Text accessibilityLiveRegion="polite" style={styles.detailMeta}>分析中…</Text> : null}
            {analysis?.state === 'failed' && analysis.code === 'feature_coming_soon' ? (
              <Text accessibilityLiveRegion="polite" style={styles.detailMeta}>即将开放</Text>
            ) : null}
            {analysis?.state === 'failed' && analysis.code !== 'feature_coming_soon' ? (
              <Text accessibilityLiveRegion="polite" style={styles.detailMeta}>分析失败，原文仍保留。</Text>
            ) : null}
            {canDisplay && analysis.observation ? (
              <Text selectable style={styles.detailBody}>{analysis.observation}</Text>
            ) : null}
            {canDisplay ? (
              <ScienceReferences citations={analysis.scienceCitations} version={analysis.knowledgeVersion} />
            ) : null}
            {analysis?.state === 'completed' && !canDisplay ? (
              <Text style={styles.detailMeta}>当前暂无可展示的普通分析。</Text>
            ) : null}
            {error ? <Text accessibilityLiveRegion="polite" style={styles.detailMeta}>{error}</Text> : null}
            {analysisLoadFailed ? (
              <Text accessibilityLiveRegion="polite" style={styles.detailMeta}>分析状态暂不可读，可返回重新打开详情。</Text>
            ) : null}
            {analysis?.state !== 'pending' && analysis?.state !== 'running' && analysis?.code !== 'feature_coming_soon' ? (
              <View style={styles.inlineRow}>
                <InlineAction label={analysisActionLabel} disabled={busy} onPress={() => startAnalysis(current.id)} />
              </View>
            ) : null}
          </View>

          <View style={styles.detailAction}>
            <Button
              variant="primary"
              title="聊聊这篇日记"
              disabled={busy}
              onPress={() => void run(async signal => {
                const conversation = await openDiaryConversation(token, signal, current.id);
                if (!signal.aborted) {
                  setCheck(null);
                  setAnalysis(null);
                  onContinue(conversation);
                }
              }, '暂时无法打开对话，请重试。')}
            />
          </View>
        </ScrollView>
      </View>
    );
  }

  return (
    <View style={styles.screen}>
      <PageHeader title="日记" />
      {loading || error ? (
        <View style={styles.listStatusBar}>
          {loading ? <Text accessibilityLiveRegion="polite" style={typography.meta}>正在读取日记…</Text> : null}
          {error ? <Text accessibilityLiveRegion="polite" style={typography.meta}>{error}</Text> : null}
          {error ? (
            <InlineAction
              label="刷新列表"
              disabled={busy}
              onPress={() => {
                setError('');
                setLoading(true);
                setReload(previous => previous + 1);
              }}
            />
          ) : null}
        </View>
      ) : null}
      <FlatList
        ref={listRef}
        contentContainerStyle={styles.diaryList}
        onContentSizeChange={() => {
          if (needsRestore.current) {
            needsRestore.current = false;
            listRef.current?.scrollToOffset({ offset: savedOffset.current, animated: false });
          }
        }}
        onScroll={event => { scrollOffset.current = event.nativeEvent.contentOffset.y; }}
        scrollEventThrottle={32}
        data={entries}
        keyExtractor={item => item.id}
        ListEmptyComponent={loading || error ? null : (
          <View style={styles.emptyDiary}>
            <Ionicons name="book-outline" size={28} color={palette.primary} />
            <Text style={typography.meta}>暂无日记记录，点下方按钮记下今天的小事</Text>
          </View>
        )}
        ListFooterComponent={hasMore ? (
          <View style={styles.loadMoreWrap}>
            <Button
              title="加载更早记录"
              disabled={busy || loading}
              onPress={() => void run(async signal => {
                const result = await listDiary(token, signal, entries.at(-1)?.id);
                if (!signal.aborted) {
                  setEntries(previous => [...previous, ...result]);
                  setHasMore(result.length === 30);
                }
              }, '加载更多失败，请重试。')}
            />
          </View>
        ) : null}
        renderItem={({ item, index }) => {
          const entryDate = new Date(item.recordedAt ?? item.savedAt);
          const day = String(entryDate.getDate());
          const month = `${entryDate.getMonth() + 1}月`;
          const entryTitle = item.title?.trim();
          return (
            <Pressable
              accessibilityRole="button"
              accessibilityState={{ disabled: busy }}
              disabled={busy}
              onPress={() => void run(async signal => {
                const result = await readDiary(token, signal, item.id);
                if (!signal.aborted) {
                  savedOffset.current = scrollOffset.current;
                  needsRestore.current = scrollOffset.current > 0;
                  setActive({ ...result, recordedAt: item.recordedAt });
                  setCheck(null);
                  setAnalysis(null);
                  setAnalysisLoadFailed(false);
                  analysisKey.current = undefined;
                  setPage('detail');
                }
              }, '读取详情失败，请重试。')}
              style={({ pressed }) => [
                styles.diaryRow,
                index > 0 && styles.diaryRowBorder,
                pressed && styles.rowPressed,
                busy && styles.rowDisabled,
              ]}
            >
              <View style={styles.calendarCol}>
                <Text style={styles.calendarDay}>{day}</Text>
                <Text style={styles.calendarMonth}>{month}</Text>
              </View>
              <View style={styles.diaryBody}>
                {entryTitle ? (
                  <Text numberOfLines={1} ellipsizeMode="tail" style={styles.diaryTitle}>{entryTitle}</Text>
                ) : null}
                <Text numberOfLines={2} ellipsizeMode="tail" style={styles.diaryExcerpt}>{item.text}</Text>
              </View>
            </Pressable>
          );
        }}
      />
      <View style={styles.writeDock}>
        <Button variant="primary" title="写日记" disabled={busy} onPress={() => edit(null)} />
      </View>
    </View>
  );
}


const styles = StyleSheet.create({
  screen: { flex: 1, backgroundColor: palette.canvas },
  content: { paddingHorizontal: 20, paddingVertical: 12, gap: 12 },
  listStatusBar: {
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'space-between',
    paddingHorizontal: 24,
    paddingBottom: 6,
    gap: 8,
  },
  diaryList: { paddingHorizontal: 24, paddingBottom: 16 },
  emptyDiary: { alignItems: 'center', paddingVertical: 48, gap: 10 },
  loadMoreWrap: { paddingVertical: 16 },
  diaryRow: {
    flexDirection: 'row',
    alignItems: 'flex-start',
    gap: 18,
    paddingVertical: 20,
  },
  diaryRowBorder: {
    borderTopWidth: StyleSheet.hairlineWidth,
    borderTopColor: palette.divider,
  },
  calendarCol: { width: 44, alignItems: 'center' },
  calendarDay: {
    color: palette.primary,
    fontSize: 28,
    lineHeight: 34,
    fontFamily: titleFont,
    fontVariant: ['tabular-nums'],
  },
  calendarMonth: { color: palette.muted, fontSize: 13, lineHeight: 20 },
  diaryBody: { flex: 1, minWidth: 0, gap: 4 },
  diaryTitle: {
    color: palette.ink,
    fontSize: 18,
    lineHeight: 26,
    fontWeight: '600',
    fontFamily: titleFont,
  },
  diaryExcerpt: { color: palette.muted, fontSize: 15, lineHeight: 24 },
  writeDock: {
    paddingHorizontal: 24,
    paddingTop: 10,
    paddingBottom: 14,
    backgroundColor: palette.canvas,
  },
  rowPressed: { opacity: 0.78 },
  rowDisabled: { opacity: 0.55 },
  detailContent: { paddingHorizontal: 24, paddingTop: 8, paddingBottom: 32, gap: 12 },
  detailTitle: { color: palette.ink, fontSize: 26, lineHeight: 36, fontWeight: '600', fontFamily: titleFont },
  detailMeta: { color: palette.muted, fontSize: 13, lineHeight: 20 },
  detailBody: { color: palette.ink, fontSize: 16, lineHeight: 28 },
  observationSection: {
    borderTopWidth: StyleSheet.hairlineWidth,
    borderTopColor: palette.divider,
    marginTop: 12,
    paddingTop: 20,
    gap: 10,
  },
  observationHeader: { flexDirection: 'row', flexWrap: 'wrap', alignItems: 'center', gap: 10 },
  inlineRow: { flexDirection: 'row', flexWrap: 'wrap', alignItems: 'center', gap: 12 },
  detailAction: { marginTop: 12 },
  section: { color: palette.ink, fontSize: 18, lineHeight: 26, fontWeight: '600' },
  title: { color: palette.ink, fontSize: 28, lineHeight: 40, fontFamily: titleFont },
  input: { padding: 12, backgroundColor: palette.surface, borderColor: palette.fieldBorder, borderWidth: 1, borderRadius: 14 },
  body: { minHeight: 140 },
});
