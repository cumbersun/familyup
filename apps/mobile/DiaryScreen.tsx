import { useEffect, useRef, useState } from 'react';
import { Alert, BackHandler, Button, FlatList, KeyboardAvoidingView, Platform, ScrollView, StyleSheet, Text, TextInput, View } from 'react-native';
import type { Reply } from './advisor';
import { AuthError } from './auth';
import { checkDiary, listDiary, readDiary, saveDiary, type DiaryEntry } from './diary';

export function DiaryScreen({
  token, onDirtyChange, onExit,
}: {
  token: string;
  onDirtyChange: (dirty: boolean) => void;
  onExit: () => void;
}) {
  const [page, setPage] = useState<'list' | 'detail' | 'edit'>('list');
  const [entries, setEntries] = useState<DiaryEntry[]>([]);
  const [active, setActive] = useState<DiaryEntry | null>(null);
  const [text, setText] = useState('');
  const [date, setDate] = useState('');
  const [error, setError] = useState('');
  const [check, setCheck] = useState<Reply | null>(null);
  const [notice, setNotice] = useState('');
  const [busy, setBusy] = useState(false);
  const [loading, setLoading] = useState(true);
  const [hasMore, setHasMore] = useState(false);
  const [reload, setReload] = useState(0);
  const pending = useRef<AbortController | null>(null);
  const draftRequest = useRef<{ text: string; date: string; key: string } | null>(null);

  const dirty = page === 'edit' && (text !== (active?.text ?? '') || date !== (active?.occurredFrom ?? ''));

  useEffect(() => {
    onDirtyChange(dirty);
    return () => onDirtyChange(false);
  }, [dirty, onDirtyChange]);

  useEffect(() => () => pending.current?.abort(), []);

  useEffect(() => {
    if (page !== 'list') return;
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
    }).catch(() => {
      if (!controller.signal.aborted) setError('历史读取失败，请重试。');
    }).finally(() => {
      clearTimeout(timeout);
      if (!controller.signal.aborted) setLoading(false);
    });
    return () => {
      clearTimeout(timeout);
      controller.abort();
    };
  }, [page, reload, token]);

  useEffect(() => {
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
        setLoading(true);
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
  }, [page, active, dirty, onExit]);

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
    setActive(entry);
    setText(entry?.text ?? '');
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
        setLoading(true);
        setPage('list');
      }
    }
    if (dirty) confirmDiscard(leave);
    else leave();
  }

  async function assess(entry: DiaryEntry, signal: AbortSignal) {
    setCheck({ state: 'generating' });
    try {
      const result = await checkDiary(token, signal, entry.id);
      if (!signal.aborted) setCheck(result);
    } catch {
      if (!signal.aborted || signal.reason === 'timeout') setCheck({ state: 'failed' });
    }
  }

  function submit() {
    if (!text.trim()) return;
    if (date && !/^\d{4}-\d{2}-\d{2}$/.test(date)) {
      setError('请按 YYYY-MM-DD 填写日期，或留空。');
      return;
    }
    void run(async signal => {
      if (draftRequest.current?.text !== text || draftRequest.current.date !== date) {
        draftRequest.current = { text, date, key: Date.now().toString(36) + '-' + Math.random().toString(36).slice(2) };
      }
      const result = await saveDiary(token, signal, text, date, active, draftRequest.current.key);
      if (signal.aborted) return;
      setActive(result);
      setPage('detail');
      setNotice('原文已保存。');
      draftRequest.current = null;
      await assess(result, signal);
    }, '保存失败，草稿已保留。请检查日期和网络后重试。');
  }

  if (page === 'edit') {
    return (
      <KeyboardAvoidingView style={styles.screen} behavior={Platform.OS === 'ios' ? 'padding' : undefined}>
        <ScrollView contentContainerStyle={styles.content} keyboardShouldPersistTaps="handled">
          <Button title="返回" disabled={busy} onPress={exitEditor} />
          <Text accessibilityRole="header" style={styles.title}>{active ? '编辑日记' : '新日记'}</Text>
          <TextInput accessibilityLabel="日记原文" placeholder="记录今天的经历" multiline
            value={text} onChangeText={setText} maxLength={16000}
            editable={!busy} style={[styles.input, styles.body]} textAlignVertical="top" />
          <TextInput accessibilityLabel="发生日期" placeholder="发生日期（选填，YYYY-MM-DD）"
            value={date} onChangeText={setDate} maxLength={10} editable={!busy} style={styles.input} />
          {dirty ? <Text>草稿未保存</Text> : null}
          {error ? <Text accessibilityLiveRegion="polite">{error}</Text> : null}
          <Button title={active ? '保存修改' : '仅记录'} disabled={busy || !text.trim()} onPress={submit} />
        </ScrollView>
      </KeyboardAvoidingView>
    );
  }

  if (page === 'detail' && active) {
    const current = active;
    return (
      <ScrollView contentContainerStyle={styles.content}>
        <Button title="返回日记" disabled={busy} onPress={() => {
          setLoading(true);
          setPage('list');
          setNotice('');
          setCheck(null);
        }} />
        <Text accessibilityRole="header" style={styles.title}>日记详情</Text>
        <Text>{current.occurredFrom ?? new Date(current.savedAt).toLocaleDateString('zh-CN')}</Text>
        <Text selectable>{current.text}</Text>
        {notice ? <Text accessibilityLiveRegion="polite">{notice}</Text> : null}
        {check?.state === 'generating' ? <Text accessibilityLiveRegion="polite">正在检查安全风险…</Text> : null}
        {check?.notice ? <Text accessibilityLiveRegion="polite">{check.notice}</Text> : null}
        {check?.state === 'completed' && !check.notice ? <Text>安全检查已完成。</Text> : null}
        {check?.state === 'failed' ? <Text>安全检查暂不可用。</Text> : null}
        {check?.state === 'failed' ? <Button title="重试安全检查" disabled={busy}
          onPress={() => void run(signal => assess(current, signal), '检查失败，请重试。')} /> : null}
        <Button title="编辑日记" disabled={busy} onPress={() => edit(current)} />
      </ScrollView>
    );
  }

  return (
    <View style={styles.screen}>
      <View style={styles.content}>
        <Text accessibilityRole="header" style={styles.title}>日记</Text>
        <Button title="新日记" disabled={busy} onPress={() => edit(null)} />
        {loading ? <Text accessibilityLiveRegion="polite">正在读取日记…</Text> : null}
        {error ? <Text accessibilityLiveRegion="polite">{error}</Text> : null}
        {error ? <Button title="刷新列表" disabled={busy} onPress={() => {
          setError('');
          setLoading(true);
          setReload(previous => previous + 1);
        }} /> : null}
      </View>
      <FlatList
        contentContainerStyle={styles.content}
        data={entries}
        keyExtractor={item => item.id}
        ListEmptyComponent={loading || error ? null : <Text>暂无日记记录</Text>}
        ListFooterComponent={hasMore ? <Button title="加载更早记录" disabled={busy || loading} onPress={() => void run(async signal => {
          const result = await listDiary(token, signal, entries.at(-1)?.id);
          if (!signal.aborted) {
            setEntries(previous => [...previous, ...result]);
            setHasMore(result.length === 30);
          }
        }, '加载更多失败，请重试。')} /> : null}
        renderItem={({ item }) => (
          <View style={styles.card}>
            <Text>{new Date(item.recordedAt ?? item.savedAt).toLocaleDateString('zh-CN')}</Text>
            <Text numberOfLines={2}>{item.text}</Text>
            <Button title="查看日记" disabled={busy} onPress={() => void run(async signal => {
              const result = await readDiary(token, signal, item.id);
              if (!signal.aborted) {
                setActive(result);
                setCheck(null);
                setPage('detail');
              }
            }, '读取详情失败，请重试。')} />
          </View>
        )}
      />
    </View>
  );
}

export function confirmDiscard(discard: () => void) {
  Alert.alert('草稿未保存', '离开后将丢弃本次编辑。', [
    { text: '继续编辑', style: 'cancel' },
    { text: '丢弃草稿', style: 'destructive', onPress: discard },
  ]);
}

const styles = StyleSheet.create({
  screen: { flex: 1 },
  content: { paddingHorizontal: 24, paddingVertical: 12, gap: 12 },
  title: { color: '#18332a', fontSize: 24, fontWeight: '700' },
  input: { padding: 12, backgroundColor: '#ffffff', borderColor: '#889b8f', borderWidth: 1, borderRadius: 12 },
  body: { minHeight: 140 },
  card: { padding: 16, gap: 8, borderRadius: 16, backgroundColor: '#ffffff' },
});
