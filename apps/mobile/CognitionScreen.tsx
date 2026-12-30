import { Button, Text, TextInput, palette, titleFont } from './appearance';
import { useEffect, useRef, useState } from 'react';
import { BackHandler, FlatList, KeyboardAvoidingView, Platform, ScrollView, StyleSheet, View } from 'react-native';
import { AuthError } from './auth';
import {
  addCognitionObservation, correctCognition, readCognition, readCognitionSource,
  type Cognition, type CognitionBlock, type CognitionSource, type CorrectionKind,
} from './cognition';

const label = {
  observation: '家长报告的观察',
  practice: '家长报告的实践',
  feedback: '家长报告的反馈',
  correction_fact: '家长更正的事实报告',
  correction_interpretation: '家长补充的解释',
};

export function CognitionScreen({ token, onExit }: { token: string; onExit: () => void }) {
  const [document, setDocument] = useState<Cognition | null>(null);
  const [full, setFull] = useState(false);
  const [loadVersion, setLoadVersion] = useState(0);
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [notice, setNotice] = useState('');
  const [source, setSource] = useState<{ text: string; revision: number } | null>(null);
  const [correction, setCorrection] = useState<{ block: CognitionBlock; kind: CorrectionKind | 'observation' } | null>(null);
  const [draft, setDraft] = useState('');
  const [date, setDate] = useState('');
  const action = useRef<AbortController | null>(null);
  const lastDraft = useRef<{ text: string; date: string; key: string } | null>(null);

  useEffect(() => () => action.current?.abort(), []);

  useEffect(() => {
    const controller = new AbortController();
    const timeout = setTimeout(() => {
      controller.abort();
      setError('读取超时，请重试。');
      setLoading(false);
    }, 8000);
    void readCognition(token, controller.signal).then(result => {
      if (!controller.signal.aborted) setDocument(result);
    }).catch(() => {
      if (!controller.signal.aborted) setError('暂时无法读取家庭认知，请重试。');
    }).finally(() => {
      clearTimeout(timeout);
      if (!controller.signal.aborted) setLoading(false);
    });
    return () => {
      clearTimeout(timeout);
      controller.abort();
    };
  }, [loadVersion, token]);

  useEffect(() => {
    const subscription = BackHandler.addEventListener('hardwareBackPress', () => {
      if (action.current) return true;
      if (correction) {
        setCorrection(null);
        setError('');
      } else if (source) {
        setSource(null);
      } else {
        onExit();
      }
      return true;
    });
    return () => subscription.remove();
  }, [correction, onExit, source]);

  function refresh() {
    setError('');
    setLoading(true);
    setLoadVersion(previous => previous + 1);
  }

  async function run(work: (signal: AbortSignal) => Promise<void>, failure: string) {
    if (action.current) return;
    const controller = new AbortController();
    action.current = controller;
    setBusy(true);
    setNotice('');
    setError('');
    const timeout = setTimeout(() => controller.abort('timeout'), 8000);
    try {
      await work(controller.signal);
    } catch (reason) {
      if (!controller.signal.aborted || controller.signal.reason === 'timeout') {
        setError(reason instanceof AuthError && (reason.status === 404 || reason.status === 409)
          ? '该段落或来源已变化，请刷新后查看。' : failure);
      }
    } finally {
      clearTimeout(timeout);
      if (!controller.signal.aborted || controller.signal.reason === 'timeout') setBusy(false);
      action.current = null;
    }
  }

  function showSource(block: CognitionBlock, ref: CognitionSource) {
    if (block.kind.startsWith('correction_')) {
      setSource({ text: block.text, revision: ref.revision });
      return;
    }
    void run(async signal => {
      const current = await readCognitionSource(token, signal, ref.id);
      if (signal.aborted) return;
      if (current.revision !== ref.revision) {
        setError('该来源已修改，请刷新家庭认知。');
        return;
      }
      setSource(current);
    }, '来源读取失败，请重试。');
  }

  function startCorrection(block: CognitionBlock, kind: CorrectionKind | 'observation') {
    lastDraft.current = null;
    setDraft('');
    setDate('');
    setError('');
    setNotice('');
    setCorrection({ block, kind });
  }

  function submit() {
    if (!correction || !draft.trim()) return;
    const { block, kind } = correction;
    if (kind === 'observation' && date && !/^\d{4}-\d{2}-\d{2}$/.test(date)) {
      setError('请按 YYYY-MM-DD 填写日期，或留空。');
      return;
    }
    void run(async signal => {
      if (lastDraft.current?.text !== draft || lastDraft.current.date !== date) {
        lastDraft.current = { text: draft, date, key: Date.now().toString(36) + '-' + Math.random().toString(36).slice(2) };
      }
      if (kind === 'observation') {
        await addCognitionObservation(token, signal, block.id, draft, lastDraft.current.key, date);
      } else {
        await correctCognition(token, signal, block.id, kind, draft, lastDraft.current.key);
      }
      if (signal.aborted) return;
      setCorrection(null);
      setNotice(kind === 'observation' ? '新观察已保存，可在日记中查看。' : '更正已生效。');
      refresh();
    }, '保存未确认，输入已保留，请重试。');
  }

  if (correction) {
    return (
      <KeyboardAvoidingView style={styles.screen} behavior={Platform.OS === 'ios' ? 'padding' : undefined}>
        <ScrollView contentContainerStyle={styles.content} keyboardShouldPersistTaps="handled">
          <Button title="返回家庭认知" disabled={busy} onPress={() => {
            setCorrection(null);
            setError('');
          }} />
          <Text accessibilityRole="header" style={styles.title}>
            {correction.kind === 'observation' ? '补充观察' : correction.kind === 'fact' ? '更正事实' : '补充解释'}
          </Text>
          <Text>{correction.block.text}</Text>
          <TextInput accessibilityLabel={correction.kind === 'observation' ? '观察原文' : '更正内容'} multiline maxLength={16000}
            value={draft} onChangeText={setDraft} editable={!busy} style={styles.input} />
          {correction.kind === 'observation' && <TextInput accessibilityLabel="观察发生日期"
            placeholder="发生日期（选填，YYYY-MM-DD）" maxLength={10} value={date} onChangeText={setDate} editable={!busy} />}
          {error ? <Text accessibilityLiveRegion="polite">{error}</Text> : null}
          <Button variant="primary" title={correction.kind === 'observation' ? '保存观察' : '保存更正'} disabled={busy || !draft.trim()} onPress={submit} />
        </ScrollView>
      </KeyboardAvoidingView>
    );
  }

  if (source) {
    return (
      <ScrollView contentContainerStyle={styles.content}>
        <Button title="返回家庭认知" onPress={() => setSource(null)} />
        <Text accessibilityRole="header" style={styles.title}>来源</Text>
        <Text>版本 {source.revision}</Text>
        <Text selectable>{source.text}</Text>
      </ScrollView>
    );
  }

  const manifest = document?.manifest ?? [];
  return (
    <View style={styles.screen}>
      <View style={styles.content}>
        <Button title="返回我的" disabled={busy} onPress={onExit} />
        <Text accessibilityRole="header" style={styles.title}>家庭认知</Text>
        {notice ? <Text accessibilityLiveRegion="polite">{notice}</Text> : null}
        {loading ? <Text accessibilityLiveRegion="polite">正在读取…</Text> : null}
        {error ? <Text accessibilityLiveRegion="polite">{error}</Text> : null}
        <Button title="刷新认知" disabled={loading || busy} onPress={refresh} />
        {manifest.length > 0 && <Button title={full ? '查看摘要' : '查看全文'} onPress={() => setFull(value => !value)} />}
      </View>
      <FlatList
        contentContainerStyle={styles.content}
        data={loading || error ? [] : full ? manifest : manifest.slice(-3)}
        keyExtractor={item => item.id}
        ListEmptyComponent={loading || error ? null : <Text>暂无已整理的成长记录。</Text>}
        renderItem={({ item }) => (
          <View style={styles.card}>
            <Text style={styles.label}>{label[item.kind]}</Text>
            <Text selectable>{item.text}</Text>
            {item.sources.map((ref, index) => (
              <Button key={ref.id} title={item.sources.length > 1 ? '查看来源 ' + (index + 1) : '查看来源'}
                disabled={busy} onPress={() => showSource(item, ref)} />
            ))}
            {!item.kind.startsWith('correction_') && (
              <>
                <Button title="补充观察" disabled={busy} onPress={() => startCorrection(item, 'observation')} />
                <Button title="补充解释" disabled={busy} onPress={() => startCorrection(item, 'interpretation')} />
                <Button title="更正事实" disabled={busy} onPress={() => startCorrection(item, 'fact')} />
              </>
            )}
          </View>
        )}
      />
    </View>
  );
}

const styles = StyleSheet.create({
  screen: { flex: 1 },
  content: { paddingHorizontal: 20, paddingVertical: 12, gap: 12 },
  title: { color: palette.ink, fontSize: 28, fontFamily: titleFont },
  label: { color: palette.ink, fontWeight: '700' },
  card: { padding: 16, gap: 8, borderRadius: 16, backgroundColor: palette.surface },
  input: { padding: 12, minHeight: 100, borderColor: palette.fieldBorder, backgroundColor: palette.surface, borderWidth: 1, borderRadius: 14 },
});
