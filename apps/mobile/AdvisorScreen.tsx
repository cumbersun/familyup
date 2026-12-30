import { Ionicons } from '@expo/vector-icons';
import { ScienceReferences } from './ScienceReferences';
import {
  Button, confirmDiscard, DetailHeader, InlineAction, Landscape, MicIcon, PageHeader, palette,
  SendArrowIcon, Text, TextInput, typography,
} from './appearance';
import { useEffect, useEffectEvent, useRef, useState } from 'react';
import {
  Alert, BackHandler, FlatList, KeyboardAvoidingView, Platform, Pressable, StyleSheet,
  TextInput as NativeTextInput, View,
} from 'react-native';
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
  const [composerFocused, setComposerFocused] = useState(false);
  const [voiceHint, setVoiceHint] = useState(false);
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
    setVoiceHint(false);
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

  const today = new Date();
  const weekdays = ['周日', '周一', '周二', '周三', '周四', '周五', '周六'];
  const todayLabel = `${today.getMonth() + 1}月${today.getDate()}日${weekdays[today.getDay()]}`;

  if (!active) {
    return (
      <KeyboardAvoidingView style={styles.screen} behavior={Platform.OS === 'ios' ? 'padding' : undefined}>
        <PageHeader
          title="顾问"
          leading={<Ionicons name="leaf-outline" size={24} color={palette.primary} />}
          trailing={<Text style={typography.meta}>{todayLabel}</Text>}
        />
        <FlatList
          ref={listRef}
          contentContainerStyle={styles.homeList}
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
              <Text style={typography.heroTitle}>今天，{'\n'}想聊点什么？</Text>
              <Landscape />
              <View style={styles.homeComposeCard}>
                <TextInput
                  accessibilityLabel="咨询标题"
                  placeholder="说说今天和孩子相处的小事（标题选填）…"
                  value={title}
                  onChangeText={setTitle}
                  maxLength={120}
                  editable={!busy}
                  style={styles.homeComposeInput}
                />
                <View style={styles.homeComposeFooter}>
                  <Text style={typography.meta}>直接开始新对话</Text>
                  <Button variant="primary" title="新咨询" disabled={busy || loading} onPress={start} />
                </View>
              </View>
              {!guidanceAllowed ? (
                <Text style={typography.meta}>当前年龄资料适用低风险通用指导。可在「我的」更新年龄。</Text>
              ) : null}
              {status ? (
                <View style={styles.homeStatusRow}>
                  <Text accessibilityLiveRegion="polite" style={typography.meta}>{status}</Text>
                  {error ? <InlineAction label="重新读取" disabled={busy} onPress={refresh} /> : null}
                </View>
              ) : null}
              {conversations.length > 0 ? (
                <Text accessibilityRole="header" style={styles.homeSectionTitle}>最近聊过</Text>
              ) : null}
            </View>
          }
          data={conversations}
          keyExtractor={item => item.id}
          ListEmptyComponent={loading || error ? null : (
            <View style={styles.emptyBox}>
              <Ionicons name="chatbubble-ellipses-outline" size={28} color={palette.primary} />
              <Text style={typography.meta}>暂无咨询记录，可以从上面直接开始</Text>
            </View>
          )}
          ListFooterComponent={footer}
          renderItem={({ item, index }) => {
            const tileTone = index % 3 === 1 ? styles.tileClay : index % 3 === 2 ? styles.tileSky : styles.tileSage;
            const iconName = index % 3 === 1 ? 'sunny-outline' : index % 3 === 2 ? 'moon-outline' : 'leaf-outline';
            const iconColor = index % 3 === 1 ? palette.clay : index % 3 === 2 ? palette.skyInk : palette.primary;
            return (
              <Pressable
                accessibilityRole="button"
                accessibilityState={{ disabled: busy || loading }}
                disabled={busy || loading}
                onPress={() => openConversation(item)}
                style={({ pressed }) => [
                  styles.convRow,
                  index > 0 && styles.convRowBorder,
                  pressed && styles.iconPressed,
                  (busy || loading) && styles.iconDisabled,
                ]}
              >
                <View style={[styles.convTile, tileTone]}>
                  <Ionicons name={iconName} size={20} color={iconColor} />
                </View>
                <View style={styles.convBody}>
                  <Text numberOfLines={1} ellipsizeMode="tail" style={styles.convTitle}>{item.title}</Text>
                  {index === 0 ? <Text style={typography.meta}>继续最近咨询</Text> : null}
                </View>
                <Ionicons name="chevron-forward" size={18} color={palette.muted} />
              </Pressable>
            );
          }}
        />
      </KeyboardAvoidingView>
    );
  }

  const canSend = !busy && !loading && Boolean(draft.trim());

  function confirmDeleteConversation() {
    if (!active) return;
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
  }

  return (
    <KeyboardAvoidingView style={styles.screen} behavior={Platform.OS === 'ios' ? 'padding' : undefined}>
      <DetailHeader
        title={active.title}
        backLabel={onReturnToDiary ? '返回日记' : '返回顾问'}
        onBack={leaveConversation}
        backDisabled={busy}
        menuDisabled={busy}
        menuItems={[{ label: '删除咨询', destructive: true, disabled: busy, onPress: confirmDeleteConversation }]}
      />
      {status ? (
        <View style={styles.statusBar}>
          <Text accessibilityLiveRegion="polite" style={styles.statusText}>{status}</Text>
          {error ? <InlineAction label="刷新" disabled={busy} onPress={refresh} /> : null}
        </View>
      ) : null}
      <FlatList
        inverted
        keyboardShouldPersistTaps="handled"
        contentContainerStyle={styles.chatList}
        data={loadedEpoch === invalidationEpoch ? messages : []}
        keyExtractor={item => item.id}
        ListFooterComponent={footer}
        renderItem={({ item }) => {
          const canRetry = ['pending', 'failed', 'cancelled', 'invalidated'].includes(item.result.state)
            && item.result.code !== 'feature_coming_soon';
          const retryLabel = item.result.state === 'pending'
            ? '生成回复'
            : item.result.state === 'invalidated'
              ? '重新生成'
              : '重试';

          return (
            <View style={styles.turnGroup}>
              <View style={styles.parentBlock}>
                {item.feedbackFor ? <Text style={styles.feedbackTag}>实践反馈</Text> : null}
                <View style={styles.parentBubble}>
                  <Text selectable style={styles.parentText}>{item.text}</Text>
                </View>
              </View>

              {item.result.reply ? (
                <View style={styles.advisorBlock}>
                  <View style={styles.advisorHeader}>
                    <Text style={styles.advisorRole}>顾问</Text>
                    {item.result.notice ? <Text style={styles.advisorNotice}>{item.result.notice}</Text> : null}
                  </View>
                  <Text selectable style={styles.advisorReply}>{item.result.reply}</Text>

                  <View style={styles.inlineRow}>
                    {item.result.contextSources?.map((ref, index) => (
                      <InlineAction
                        key={ref.id}
                        label={item.result.contextSources && item.result.contextSources.length > 1
                          ? `查看本轮依据 ${index + 1} ›`
                          : '查看本轮依据 ›'}
                        disabled={busy}
                        onPress={() => void run(async signal => {
                          let source;
                          try {
                            source = await readCognitionSource(token, signal, ref.id);
                          } catch (failure) {
                            if (signal.aborted || !(failure instanceof AuthError) || ![403, 404, 409].includes(failure.status)) throw failure;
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
                        }, '依据暂不可读，请刷新会话。')}
                      />
                    ))}
                    <InlineAction
                      label="记录实践反馈"
                      tone="muted"
                      disabled={busy || Boolean(draft.trim())}
                      onPress={() => setFeedbackFor(item.id)}
                    />
                  </View>

                  {shownSource?.messageId === item.id ? (
                    <View style={styles.sourcePanel}>
                      <Text style={styles.sourceMeta}>原文 · 版本 {shownSource.revision}</Text>
                      <Text selectable style={styles.sourceText}>{shownSource.text}</Text>
                      <InlineAction label="收起依据" tone="muted" onPress={() => setShownSource(undefined)} />
                    </View>
                  ) : null}

                  <ScienceReferences citations={item.result.scienceCitations} version={item.result.knowledgeVersion} />
                </View>
              ) : null}

              {!item.result.reply && (item.result.code === 'feature_coming_soon' || item.result.notice) ? (
                <Text style={styles.stateText}>
                  {item.result.code === 'feature_coming_soon' ? '即将开放' : item.result.notice}
                </Text>
              ) : null}

              {item.result.state === 'generating' ? (
                <View style={styles.stateRow}>
                  <Text accessibilityLiveRegion="polite" style={styles.stateText}>正在整理回应…</Text>
                  {generation?.id === item.id ? (
                    <InlineAction label="取消" tone="muted" onPress={() => void stopReply(item)} />
                  ) : null}
                  {!busy ? <InlineAction label="刷新" onPress={refresh} /> : null}
                </View>
              ) : null}

              {(item.result.state === 'cancelled' || item.result.state === 'invalidated' || item.result.state === 'pending'
                || (item.result.state === 'failed' && item.result.code !== 'feature_coming_soon')) ? (
                <View style={styles.stateRow}>
                  <Text style={styles.stateText}>
                    {item.result.state === 'cancelled'
                      ? '回复已取消，原文已保留。'
                      : item.result.state === 'invalidated'
                        ? '此前的回复已失效，可基于当前有效来源重新生成。'
                        : item.result.state === 'pending'
                          ? '尚未生成回应'
                          : '回应未完成'}
                  </Text>
                  {canRetry ? (
                    <InlineAction
                      label={retryLabel}
                      disabled={busy || loading}
                      onPress={() => void run(signal => generate(item, signal), '原文已保存，暂时无法生成回复。', 55000)}
                    />
                  ) : null}
                </View>
              ) : null}
            </View>
          );
        }}
      />

      <View style={styles.composerBar}>
        {feedbackFor ? (
          <View style={styles.feedbackBar}>
            <Text style={styles.feedbackBarText}>正在记录实践反馈</Text>
            <InlineAction label="切回咨询" tone="muted" disabled={busy} onPress={() => setFeedbackFor(undefined)} />
          </View>
        ) : null}
        {voiceHint ? (
          <View style={styles.voiceHintBar}>
            <Text accessibilityLiveRegion="polite" style={styles.voiceHintText}>语音输入即将开放，请先用文字表达。</Text>
            <InlineAction label="知道了" tone="muted" onPress={() => setVoiceHint(false)} />
          </View>
        ) : null}
        <View style={[styles.composerCapsule, composerFocused && styles.composerCapsuleFocused]}>
          <NativeTextInput
            accessibilityLabel={feedbackFor ? '实践反馈' : '养育问题'}
            placeholderTextColor={palette.muted}
            value={draft}
            onChangeText={value => {
              setDraft(value);
              if (voiceHint) setVoiceHint(false);
            }}
            onFocus={() => setComposerFocused(true)}
            onBlur={() => setComposerFocused(false)}
            maxLength={16000}
            editable={!busy}
            multiline
            style={styles.capsuleInput}
            placeholder={feedbackFor ? '记录实际尝试及孩子的反应…' : '说说你的想法…'}
          />
          <Pressable
            accessibilityRole="button"
            accessibilityLabel="语音输入（即将开放）"
            disabled={busy}
            onPress={() => setVoiceHint(previous => !previous)}
            style={({ pressed }) => [styles.voiceBtn, pressed && styles.iconPressed, busy && styles.iconDisabled]}
          >
            <MicIcon color={palette.primary} />
          </Pressable>
          <Pressable
            accessibilityRole="button"
            accessibilityLabel={feedbackFor ? '发送反馈' : '发送'}
            accessibilityState={{ disabled: !canSend }}
            disabled={!canSend}
            onPress={send}
            style={({ pressed }) => [
              styles.sendBtn,
              !canSend && styles.sendBtnDisabled,
              pressed && canSend && styles.iconPressed,
            ]}
          >
            <SendArrowIcon color={canSend ? palette.surface : palette.sendDisabledInk} />
          </Pressable>
        </View>
      </View>
    </KeyboardAvoidingView>
  );
}

const styles = StyleSheet.create({
  screen: { flex: 1, backgroundColor: palette.canvas },
  homeList: { paddingHorizontal: 24, paddingTop: 4, paddingBottom: 28 },
  homeHeader: { gap: 14, paddingBottom: 8 },
  homeComposeCard: {
    backgroundColor: palette.surface,
    borderRadius: 22,
    borderWidth: 1,
    borderColor: palette.borderLight,
    padding: 16,
    gap: 12,
  },
  homeComposeInput: {
    borderWidth: 0,
    paddingHorizontal: 2,
    paddingVertical: 4,
    minHeight: 44,
    backgroundColor: 'transparent',
  },
  homeComposeFooter: {
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'space-between',
    gap: 12,
  },
  homeStatusRow: {
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'space-between',
    gap: 8,
  },
  homeSectionTitle: {
    color: palette.ink,
    fontSize: 18,
    lineHeight: 26,
    fontWeight: '600',
    marginTop: 8,
  },
  emptyBox: {
    alignItems: 'center',
    paddingVertical: 32,
    gap: 8,
  },
  convRow: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: 14,
    minHeight: 72,
    paddingVertical: 12,
  },
  convRowBorder: {
    borderTopWidth: StyleSheet.hairlineWidth,
    borderTopColor: palette.divider,
  },
  convTile: {
    width: 44,
    height: 44,
    borderRadius: 22,
    alignItems: 'center',
    justifyContent: 'center',
  },
  tileSage: { backgroundColor: palette.sage },
  tileClay: { backgroundColor: palette.clayWash },
  tileSky: { backgroundColor: palette.skyWash },
  convBody: { flex: 1, minWidth: 0, gap: 2 },
  convTitle: { fontSize: 16, lineHeight: 24, color: palette.ink, fontWeight: '500' },
  statusBar: {
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'space-between',
    paddingHorizontal: 20,
    gap: 8,
  },
  statusText: { flex: 1, fontSize: 13, lineHeight: 20, color: palette.muted },
  chatList: { paddingHorizontal: 20, paddingTop: 12, paddingBottom: 20, gap: 22 },
  turnGroup: { gap: 14 },
  parentBlock: { alignItems: 'flex-end', gap: 4 },
  feedbackTag: { fontSize: 12, lineHeight: 18, color: palette.muted, paddingRight: 4 },
  parentBubble: {
    maxWidth: '86%',
    backgroundColor: palette.sage,
    borderRadius: 18,
    borderBottomRightRadius: 4,
    paddingHorizontal: 16,
    paddingVertical: 12,
  },
  parentText: { fontSize: 16, lineHeight: 26, color: palette.ink },
  advisorBlock: { gap: 8 },
  advisorHeader: { flexDirection: 'row', flexWrap: 'wrap', alignItems: 'center', gap: 8 },
  advisorRole: { fontSize: 13, lineHeight: 18, color: palette.muted, fontWeight: '500' },
  advisorNotice: { fontSize: 12, lineHeight: 18, color: palette.muted },
  advisorReply: { fontSize: 16, lineHeight: 27, color: palette.ink },
  inlineRow: { flexDirection: 'row', flexWrap: 'wrap', alignItems: 'center', gap: 16 },
  sourcePanel: {
    backgroundColor: palette.surfaceTint,
    borderLeftWidth: 2,
    borderLeftColor: palette.primary,
    borderRadius: 8,
    paddingHorizontal: 12,
    paddingVertical: 10,
    gap: 4,
  },
  sourceMeta: { fontSize: 12, lineHeight: 18, color: palette.muted },
  sourceText: { fontSize: 14, lineHeight: 22, color: palette.ink },
  stateRow: { flexDirection: 'row', flexWrap: 'wrap', alignItems: 'center', gap: 12 },
  stateText: { fontSize: 14, lineHeight: 22, color: palette.muted },
  composerBar: {
    backgroundColor: palette.canvas,
    borderTopWidth: StyleSheet.hairlineWidth,
    borderTopColor: palette.divider,
    paddingHorizontal: 16,
    paddingVertical: 10,
    gap: 8,
  },
  feedbackBar: {
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'space-between',
    backgroundColor: palette.sage,
    borderRadius: 12,
    paddingLeft: 14,
    paddingRight: 10,
  },
  feedbackBarText: { fontSize: 13, lineHeight: 20, color: palette.ink, fontWeight: '500' },
  voiceHintBar: {
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'space-between',
    paddingHorizontal: 6,
    gap: 8,
  },
  voiceHintText: { flex: 1, fontSize: 13, lineHeight: 20, color: palette.muted },
  composerCapsule: {
    flexDirection: 'row',
    alignItems: 'flex-end',
    backgroundColor: palette.surface,
    borderRadius: 24,
    borderWidth: 1,
    borderColor: palette.borderLight,
    paddingLeft: 16,
    paddingRight: 6,
    paddingVertical: 6,
    gap: 4,
  },
  composerCapsuleFocused: { borderColor: palette.fieldBorder },
  capsuleInput: {
    flex: 1,
    color: palette.ink,
    fontSize: 16,
    lineHeight: 24,
    minHeight: 44,
    maxHeight: 112,
    paddingVertical: 8,
    textAlignVertical: 'center',
  },
  voiceBtn: {
    width: 44,
    height: 44,
    borderRadius: 22,
    alignItems: 'center',
    justifyContent: 'center',
  },
  sendBtn: {
    width: 44,
    height: 44,
    borderRadius: 22,
    backgroundColor: palette.primary,
    alignItems: 'center',
    justifyContent: 'center',
  },
  sendBtnDisabled: { backgroundColor: palette.sendDisabledBg },
  iconPressed: { opacity: 0.78 },
  iconDisabled: { opacity: 0.5 },
});
