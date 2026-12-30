import { ScienceReferences } from './ScienceReferences';
import { Button, confirmDiscard, Text, TextInput, Landscape, palette, titleFont } from './appearance';
import { useEffect, useEffectEvent, useRef, useState } from 'react';
import { Alert, BackHandler, FlatList, KeyboardAvoidingView, Platform, StyleSheet, View } from 'react-native';
import {
  cancelReply, createConversation, listConversations, listMessages, requestReply, saveMessage,
  type Conversation, type Message,
} from './advisor';
import { AuthError } from './auth';
import { readCognitionSource } from './cognition';
import { deleteConversation } from './governance';

function requestKey() {
  return Date.now().toString(36) + '-' + Math.random().toString(36).slice(2);
}

export function AdvisorScreen({
  token, invalidationEpoch, guidanceAllowed, initialConversation, onReturnToDiary, onDirtyChange,
}: {
  token: string;
  invalidationEpoch?: number;
  guidanceAllowed: boolean;
  initialConversation?: Conversation;
  onReturnToDiary?: () => void;
  onDirtyChange?: (dirty: boolean) => void;
}) {
  const [active, setActive] = useState<Conversation | null>(initialConversation ?? null);
  const [conversations, setConversations] = useState<Conversation[]>([]);
  const [messages, setMessages] = useState<Message[]>([]);
  const [reload, setReload] = useState(0);
  const [draft, setDraft] = useState('');
  const [title, setTitle] = useState('');
  const [feedbackFor, setFeedbackFor] = useState<string>();
  const [shownSource, setShownSource] = useState<{ messageId: string; text: string; revision: number }>();
  const [busy, setBusy] = useState(false);
  const [loading, setLoading] = useState(true);
  const [hasMore, setHasMore] = useState(false);
  const [moreConversations, setMoreConversations] = useState(false);
  const listRef = useRef<FlatList<Conversation>>(null);
  const savedOffset = useRef(0);
  const needsRestore = useRef(false);
  const scrollOffset = useRef(0);
  const listLoaded = useRef(false);
  const [error, setError] = useState('');
  const pending = useRef<AbortController | null>(null);
  const cancelling = useRef<AbortController | null>(null);
  const [generation, setGeneration] = useState<{ id: string; key: string }>();
  const createRequest = useRef<{ title: string; key: string } | undefined>(undefined);
  const draftRequest = useRef<{ text: string; key: string; feedbackFor?: string } | null>(null);
  const activeId = active?.id;

  useEffect(() => () => {
    pending.current?.abort();
    cancelling.current?.abort();
  }, []);

  const [loadedEpoch, setLoadedEpoch] = useState(invalidationEpoch);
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
            setLoadedEpoch(invalidationEpoch);
            setHasMore(result.length === 30);
          }
        } else if (!listLoaded.current) {
          const result = await listConversations(token, controller.signal);
          if (!controller.signal.aborted) {
            setConversations(result);
            setMoreConversations(result.length === 30);
            listLoaded.current = true;
          }
        }
      } catch (failure) {
        if (!controller.signal.aborted) {
          if (failure instanceof AuthError && [401, 403, 404].includes(failure.status)) {
            setMessages([]);
            if (!activeId) setConversations([]);
            setError('当前无法访问此咨询。请检查登录和授权状态，或返回顾问。');
          } else {
            setError('读取失败，请重试。');
          }
        }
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
  }, [activeId, invalidationEpoch, reload, token]);

  function openConversation(item: Conversation | null) {
    if (item) {
      savedOffset.current = scrollOffset.current;
      needsRestore.current = scrollOffset.current > 0;
    }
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

  const dirty = Boolean(draft.trim() || (!activeId && title.trim()));
  useEffect(() => {
    onDirtyChange?.(dirty);
    return () => onDirtyChange?.(false);
  }, [dirty, onDirtyChange]);

  function leaveConversation() {
    const leave = onReturnToDiary ?? (() => openConversation(null));
    if (dirty) confirmDiscard(leave);
    else leave();
  }

  const leaveWithBackButton = useEffectEvent(() => {
    if (!pending.current) leaveConversation();
  });
  useEffect(() => {
    if (!activeId) return;
    const subscription = BackHandler.addEventListener('hardwareBackPress', () => {
      leaveWithBackButton();
      return true;
    });
    return () => subscription.remove();
  }, [activeId]);
  function refresh() {
    if (!activeId) listLoaded.current = false;
    setShownSource(undefined);
    setLoading(true);
    setError('');
    setReload(previous => previous + 1);
  }

  async function run(action: (signal: AbortSignal) => Promise<void>, failure: string, timeoutMs = 12000) {
    if (pending.current) return;
    const controller = new AbortController();
    pending.current = controller;
    setBusy(true);
    setError('');
    const timeout = setTimeout(() => controller.abort('timeout'), timeoutMs);
    try {
      await action(controller.signal);
    } catch {
      if (!controller.signal.aborted || controller.signal.reason === 'timeout') setError(failure);
    } finally {
      clearTimeout(timeout);
      if (!controller.signal.aborted || controller.signal.reason === 'timeout' || controller.signal.reason === 'cancelled') setBusy(false);
      pending.current = null;
    }
  }

  function start() {
    void run(async signal => {
      if (createRequest.current?.title !== title) {
        createRequest.current = { title, key: requestKey() };
      }
      const item = await createConversation(token, signal, createRequest.current.key, title);
      if (signal.aborted) return;
      createRequest.current = undefined;
      setTitle('');
      setConversations(current => [item, ...current.filter(previous => previous.id !== item.id)]);
      scrollOffset.current = 0;
      openConversation(item);
    }, '新建失败，请重试。');
  }

  async function generate(item: Message, signal: AbortSignal) {
    const key = requestKey();
    setGeneration({ id: item.id, key });
    setMessages(previous => previous.map(message => message.id === item.id
      ? { ...message, result: { state: 'generating' } } : message));
    try {
      const result = await requestReply(token, signal, item.id, key);
      if (!signal.aborted) {
        setMessages(previous => previous.map(message => message.id === item.id ? { ...message, result } : message));
      }
    } catch (error) {
      if (!signal.aborted || signal.reason === 'timeout') {
        const state = error instanceof AuthError && [404, 409].includes(error.status) ? 'invalidated' : 'failed';
        setMessages(previous => previous.map(message => message.id === item.id
          ? { ...message, result: { state } } : message));
      }
      throw error;
    } finally {
      if (!signal.aborted || ['timeout', 'cancelled'].includes(signal.reason)) setGeneration(undefined);
    }
  }

  async function stopReply(item: Message) {
    if (!generation || generation.id !== item.id || cancelling.current) return;
    const controller = new AbortController();
    cancelling.current = controller;
    const original = pending.current;
    const timeout = setTimeout(() => controller.abort('timeout'), 8000);
    try {
      const cancelled = await cancelReply(token, controller.signal, item.id, generation.key);
      if (controller.signal.aborted) return;
      if (cancelled) {
        original?.abort('cancelled');
        setMessages(previous => previous.map(message => message.id === item.id
          ? { ...message, result: { state: 'cancelled' } } : message));
      } else {
        setError('回复状态已变化，请刷新消息。');
      }
    } catch {
      if (!controller.signal.aborted || controller.signal.reason === 'timeout') {
        setError('未能确认取消，请刷新消息。');
      }
    } finally {
      clearTimeout(timeout);
      cancelling.current = null;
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
    }, '请求未完成。请查看消息状态并重试。', 60000);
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
          setMoreConversations(batch.length === 30);
        }
      }
    }, '加载更多失败，请重试。');
  }

  const footer = (active ? hasMore : moreConversations) ? <Button title="加载更早记录" disabled={busy || loading} onPress={loadOlder} /> : null;
  const status = loading ? '正在读取…' : error;

  if (!active) {
    return (
      <KeyboardAvoidingView style={styles.screen} behavior={Platform.OS === 'ios' ? 'padding' : undefined}>
        <FlatList
          ref={listRef}
          contentContainerStyle={styles.list}
          onContentSizeChange={() => {
            if (needsRestore.current) {
              needsRestore.current = false;
              listRef.current?.scrollToOffset({ offset: savedOffset.current, animated: false });
            }
          }}
          onScroll={event => { scrollOffset.current = event.nativeEvent.contentOffset.y; }}
          scrollEventThrottle={32}
          keyboardShouldPersistTaps="handled"
          ListHeaderComponent={
            <View style={styles.homeHeader}>
              <Text accessibilityRole="header" style={styles.title}>顾问</Text>
              <Landscape />
              <Text>咨询标题（选填）</Text>
              <TextInput accessibilityLabel="咨询标题" value={title} onChangeText={setTitle} maxLength={120} editable={!busy} />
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
      </KeyboardAvoidingView>
    );
  }

  return (
    <KeyboardAvoidingView style={styles.screen} behavior={Platform.OS === 'ios' ? 'padding' : undefined}>
      <View style={styles.controls}>
        <Button title={onReturnToDiary ? '返回日记' : '返回顾问'} disabled={busy}
          onPress={leaveConversation} />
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
                  if (onReturnToDiary) onReturnToDiary();
                  else openConversation(null);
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
        data={loadedEpoch === invalidationEpoch ? messages : []}
        keyExtractor={item => item.id}
        ListFooterComponent={footer}
        renderItem={({ item }) => (
          <View style={styles.turn}>
            <Text style={styles.role}>{item.feedbackFor ? '你的实践反馈' : '你'}</Text>
            <Text selectable>{item.text}</Text>
            {item.result.reply ? (
              <>
                <Text selectable>顾问建议 · {item.result.reply}</Text>
                <ScienceReferences citations={item.result.scienceCitations} version={item.result.knowledgeVersion} />
                {item.result.contextSources?.map((ref, index) => (
                  <Button key={ref.id} title={'查看本轮依据 ' + (index + 1)} disabled={busy} onPress={() => void run(async signal => {
                    let source;
                    try {
                      source = await readCognitionSource(token, signal, ref.id);
                    } catch (error) {
                      if (signal.aborted || !(error instanceof AuthError) || ![403, 404, 409].includes(error.status)) throw error;
                      setMessages(previous => previous.map(message => message.id === item.id ? { ...message, result: { state: 'invalidated' } } : message));
                      setShownSource(undefined);
                      return;
                    }
                    if (signal.aborted) return;
                    if (source.revision !== ref.revision) {
                      setMessages(previous => previous.map(message => message.id === item.id ? { ...message, result: { state: 'invalidated' } } : message));
                      setShownSource(undefined);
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
            {item.result.code === 'feature_coming_soon' ? <Text>即将开放</Text> : item.result.notice ? <Text>{item.result.notice}</Text> : null}
            {item.result.state === 'generating' && <Text accessibilityLiveRegion="polite">回复生成中…</Text>}
            {item.result.state === 'generating' && generation?.id === item.id &&
              <Button title="取消回复" onPress={() => void stopReply(item)} />}
            {item.result.state === 'generating' && !busy && <Button title="刷新消息" onPress={refresh} />}
            {item.result.state === 'cancelled' && <Text>回复已取消，原文已保留。</Text>}
            {item.result.state === 'invalidated' && <Text>此前的回复已失效。可基于当前有效来源重新生成。</Text>}
            {['pending', 'failed', 'cancelled', 'invalidated'].includes(item.result.state) && item.result.code !== 'feature_coming_soon' ? (
              <Button title={item.result.state === 'pending' ? '生成回复' : item.result.state === 'invalidated' ? '重新生成' : '重试回复'}
                disabled={busy || loading} onPress={() => void run(signal => generate(item, signal), '原文已保存，暂时无法生成回复。', 55000)} />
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
