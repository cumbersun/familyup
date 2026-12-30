import { Button, Text, TextInput, Landscape, palette, titleFont } from './appearance';
import { useEffect, useRef, useState } from 'react';
import { Alert, BackHandler, FlatList, KeyboardAvoidingView, Platform, StyleSheet, View } from 'react-native';
import {
  createConversation, listConversations, listMessages, requestReply, saveMessage,
  type Conversation, type Message,
} from './advisor';
import { readCognitionSource } from './cognition';
import { deleteConversation } from './governance';

function requestKey() {
  return Date.now().toString(36) + '-' + Math.random().toString(36).slice(2);
}

export function AdvisorScreen({
  token, guidanceAllowed, initialConversation,
}: {
  token: string;
  guidanceAllowed: boolean;
  initialConversation?: Conversation;
}) {
  const [active, setActive] = useState<Conversation | null>(initialConversation ?? null);
  const [conversations, setConversations] = useState<Conversation[]>([]);
  const [messages, setMessages] = useState<Message[]>([]);
  const [reload, setReload] = useState(0);
  const [draft, setDraft] = useState('');
  const [feedbackFor, setFeedbackFor] = useState<string>();
  const [shownSource, setShownSource] = useState<{ messageId: string; text: string; revision: number }>();
  const [busy, setBusy] = useState(false);
  const [loading, setLoading] = useState(true);
  const [hasMore, setHasMore] = useState(false);
  const [error, setError] = useState('');
  const pending = useRef<AbortController | null>(null);
  const createKey = useRef<string | undefined>(undefined);
  const draftRequest = useRef<{ text: string; key: string; feedbackFor?: string } | null>(null);
  const activeId = active?.id;

  useEffect(() => () => pending.current?.abort(), []);

  useEffect(() => {
    const controller = new AbortController();
    const timeout = setTimeout(() => {
      controller.abort();
      setError('读取超时，请重试。');
      setLoading(false);
    }, 8000);
    async function load() {
      try {
        if (activeId) {
          const result = await listMessages(token, controller.signal, activeId);
          if (!controller.signal.aborted) {
            setMessages(result);
            setHasMore(result.length === 30);
          }
        } else {
          const result = await listConversations(token, controller.signal);
          if (!controller.signal.aborted) {
            setConversations(result);
            setHasMore(result.length === 30);
          }
        }
      } catch {
        if (!controller.signal.aborted) setError('读取失败，请重试。');
      } finally {
        clearTimeout(timeout);
        if (!controller.signal.aborted) setLoading(false);
      }
    }
    void load();
    return () => {
      clearTimeout(timeout);
      controller.abort();
    };
  }, [activeId, reload, token]);

  function openConversation(item: Conversation | null) {
    setLoading(true);
    setError('');
    setMessages([]);
    setHasMore(false);
    setActive(item);
    setDraft('');
    setFeedbackFor(undefined);
    setShownSource(undefined);
    draftRequest.current = null;
  }

  useEffect(() => {
    if (!activeId) return;
    const subscription = BackHandler.addEventListener('hardwareBackPress', () => {
      if (!pending.current) {
        setLoading(true);
        setError('');
        setMessages([]);
        setHasMore(false);
        setActive(null);
        setDraft('');
        setFeedbackFor(undefined);
        setShownSource(undefined);
        draftRequest.current = null;
      }
      return true;
    });
    return () => subscription.remove();
  }, [activeId]);

  function refresh() {
    setShownSource(undefined);
    setLoading(true);
    setError('');
    setReload(previous => previous + 1);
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
    } catch {
      if (!controller.signal.aborted || controller.signal.reason === 'timeout') setError(failure);
    } finally {
      clearTimeout(timeout);
      if (!controller.signal.aborted || controller.signal.reason === 'timeout') setBusy(false);
      pending.current = null;
    }
  }

  function start() {
    void run(async signal => {
      createKey.current ??= requestKey();
      const item = await createConversation(token, signal, createKey.current);
      if (signal.aborted) return;
      createKey.current = undefined;
      openConversation(item);
    }, '新建失败，请重试。');
  }

  async function generate(item: Message, signal: AbortSignal) {
    try {
      const result = await requestReply(token, signal, item.id);
      if (!signal.aborted) {
        setMessages(previous => previous.map(message => message.id === item.id ? { ...message, result } : message));
      }
    } catch (error) {
      if (!signal.aborted || signal.reason === 'timeout') {
        setMessages(previous => previous.map(message => message.id === item.id
          ? { ...message, result: { state: 'failed' } } : message));
      }
      throw error;
    }
  }

  function send() {
    if (!activeId || !draft.trim()) return;
    const text = draft;
    void run(async signal => {
      if (draftRequest.current?.text !== text || draftRequest.current.feedbackFor !== feedbackFor) {
        draftRequest.current = { text, key: requestKey(), feedbackFor };
      }
      const item = await saveMessage(token, signal, activeId, text, draftRequest.current.key, feedbackFor);
      if (signal.aborted) return;
      draftRequest.current = null;
      setDraft('');
      setFeedbackFor(undefined);
      setMessages(previous => [{ ...item, result: { state: 'generating' } }, ...previous.filter(message => message.id !== item.id)]);
      await generate(item, signal);
    }, '请求未完成。请查看消息状态并重试。');
  }

  function loadOlder() {
    void run(async signal => {
      if (activeId) {
        const batch = await listMessages(token, signal, activeId, messages.at(-1)?.cursor);
        if (!signal.aborted) {
          setMessages(previous => [...previous, ...batch]);
          setHasMore(batch.length === 30);
        }
      } else {
        const batch = await listConversations(token, signal, conversations.at(-1)?.cursor);
        if (!signal.aborted) {
          setConversations(previous => [...previous, ...batch]);
          setHasMore(batch.length === 30);
        }
      }
    }, '加载更多失败，请重试。');
  }

  const footer = hasMore ? <Button title="加载更早记录" disabled={busy || loading} onPress={loadOlder} /> : null;
  const status = loading ? '正在读取…' : error;

  if (!active) {
    return (
      <View style={styles.screen}>
        <FlatList
          contentContainerStyle={styles.list}
          ListHeaderComponent={
            <View style={styles.homeHeader}>
              <Text accessibilityRole="header" style={styles.title}>顾问</Text>
              <Landscape />
              <Button variant="primary" title="新咨询" disabled={busy || loading} onPress={start} />
              {!guidanceAllowed && <Text>当前年龄资料适用低风险通用指导。可在「我的」更新年龄。</Text>}
              {status ? <Text accessibilityLiveRegion="polite">{status}</Text> : null}
              {error ? <Button title="重新读取" disabled={busy} onPress={refresh} /> : null}
            </View>
          }
          data={conversations}
          keyExtractor={item => item.id}
          ListEmptyComponent={loading || error ? null : <Text>暂无咨询记录</Text>}
          ListFooterComponent={footer}
          renderItem={({ item, index }) => (
            <Button title={index === 0 ? '继续最近咨询 · ' + item.title : item.title} disabled={busy || loading} onPress={() => openConversation(item)} />
          )}
        />
      </View>
    );
  }

  return (
    <KeyboardAvoidingView style={styles.screen} behavior={Platform.OS === 'ios' ? 'padding' : undefined}>
      <View style={styles.controls}>
        <Button title="返回顾问" disabled={busy} onPress={() => openConversation(null)} />
        <Text accessibilityRole="header" style={styles.title}>{active.title}</Text>
        <Button title="删除咨询" variant="danger" disabled={busy} onPress={() => {
          const targetId = active.id;
          Alert.alert('删除咨询', '删除后该咨询及关联回复将被失效和清理，确认删除吗？', [
            { text: '取消', style: 'cancel' },
            {
              text: '确认删除',
              style: 'destructive',
              onPress: () => void run(async signal => {
                await deleteConversation(token, signal, targetId);
                if (!signal.aborted) {
                  setConversations(previous => previous.filter(item => item.id !== targetId));
                  openConversation(null);
                  setReload(previous => previous + 1);
                }
              }, '删除咨询失败，请检查网络后重试。'),
            },
          ]);
        }} />
        {status ? <Text accessibilityLiveRegion="polite">{status}</Text> : null}
        {error ? <Button title="刷新消息" disabled={busy} onPress={refresh} /> : null}
      </View>
      <FlatList
        inverted
        contentContainerStyle={styles.list}
        data={messages}
        keyExtractor={item => item.id}
        ListFooterComponent={footer}
        renderItem={({ item }) => (
          <View style={styles.turn}>
            <Text style={styles.role}>{item.feedbackFor ? '你的实践反馈' : '你'}</Text>
            <Text selectable>{item.text}</Text>
            {item.result.reply ? (
              <>
                <Text selectable>顾问建议 · {item.result.reply}</Text>
                {item.result.contextSources?.map((ref, index) => (
                  <Button key={ref.id} title={'查看本轮依据 ' + (index + 1)} disabled={busy} onPress={() => void run(async signal => {
                    const source = await readCognitionSource(token, signal, ref.id);
                    if (signal.aborted) return;
                    if (source.revision !== ref.revision) {
                      setError('该来源已修改，请刷新会话。');
                    } else {
                      setShownSource({ messageId: item.id, text: source.text, revision: source.revision });
                    }
                  }, '依据暂不可读，请刷新会话。')} />
                ))}
                {shownSource?.messageId === item.id && (
                  <View>
                    <Text selectable>原文 · 版本 {shownSource.revision} · {shownSource.text}</Text>
                    <Button title="收起依据" onPress={() => setShownSource(undefined)} />
                  </View>
                )}
                <Button title="记录实践反馈" disabled={busy || !!draft.trim()} onPress={() => setFeedbackFor(item.id)} />
              </>
            ) : null}
            {item.result.notice ? <Text>{item.result.notice}</Text> : null}
            {item.result.state === 'generating' && <Text accessibilityLiveRegion="polite">回复生成中…</Text>}
            {item.result.state === 'generating' && !busy && <Button title="刷新消息" onPress={refresh} />}
            {item.result.state === 'pending' || item.result.state === 'failed' ? (
              <Button title={item.result.state === 'failed' ? '重试回复' : '生成回复'}
                disabled={busy || loading} onPress={() => void run(signal => generate(item, signal), '原文已保存，暂时无法生成回复。')} />
            ) : null}
          </View>
        )}
      />
      <View style={styles.controls}>
        {feedbackFor ? (
          <View>
            <Text>实践反馈</Text>
            <Button title="切回咨询" disabled={busy} onPress={() => setFeedbackFor(undefined)} />
          </View>
        ) : null}
        <TextInput accessibilityLabel={feedbackFor ? '实践反馈' : '养育问题'} value={draft} onChangeText={setDraft} maxLength={16000}
          editable={!busy} multiline style={styles.input} placeholder={feedbackFor ? '记录实际尝试及孩子的反应' : '输入养育问题'} />
        <Button variant="primary" title={feedbackFor ? '发送反馈' : '发送'} disabled={busy || loading || !draft.trim()} onPress={send} />
      </View>
    </KeyboardAvoidingView>
  );
}

const styles = StyleSheet.create({
  screen: { flex: 1 },
  controls: { paddingHorizontal: 20, paddingVertical: 12, gap: 8 },
  homeHeader: { gap: 12, paddingVertical: 8 },
  list: { paddingHorizontal: 20, paddingVertical: 8, gap: 12 },
  title: { color: palette.ink, fontSize: 28, fontFamily: titleFont },
  role: { color: palette.ink, fontWeight: '700' },
  turn: { padding: 16, gap: 8, borderRadius: 16, backgroundColor: palette.surface },
  input: { minHeight: 48, maxHeight: 120, padding: 12, backgroundColor: palette.surface, borderColor: palette.fieldBorder, borderWidth: 1, borderRadius: 14 },
});
