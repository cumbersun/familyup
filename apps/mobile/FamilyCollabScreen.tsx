import { useEffect, useRef, useState } from 'react';
import { Alert, KeyboardAvoidingView, Platform, Pressable, ScrollView, StyleSheet, Switch, TextInput, View } from 'react-native';
import { Button, InlineAction, PageHeader, Text, palette, typography } from './appearance';
import {
  AuthError,
  activateChild,
  createChild,
  inviteMember,
  listChildren,
  listMembers,
  updateMember,
  type FamilyChild,
  type FamilyMember,
  type MemberStatus,
  type ShareScope,
} from './collab';

const SCOPE_LABELS: Record<ShareScope, string> = {
  child_observations: '仅共享儿童日常观察',
  observations_and_plans: '共享儿童观察与实践计划',
  observations_timeline_review: '共享观察、时间线与成长复盘',
};

const STATUS_LABELS: Record<MemberStatus, string> = {
  pending: '待接受（无访问权）',
  active: '有效',
  revoked: '已撤销',
  frozen_custody_dispute: '监护争议冻结',
  cancelled: '已取消',
};

export function FamilyCollabScreen({
  token,
  initialView,
  onExpired,
  onChildSwitched,
  onExit,
}: {
  token: string;
  initialView: 'members' | 'children';
  onExpired: () => void;
  onChildSwitched: () => void;
  onExit: () => void;
}) {
  const [view, setView] = useState<'members' | 'children'>(initialView);
  const [members, setMembers] = useState<FamilyMember[]>([]);
  const [isolationNotice, setIsolationNotice] = useState('');
  const [childrenList, setChildrenList] = useState<FamilyChild[]>([]);
  const [reloadSeq, setReloadSeq] = useState(0);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');

  // Invite form
  const [inviteNick, setInviteNick] = useState('');
  const [inviteScope, setInviteScope] = useState<ShareScope>('observations_and_plans');

  // Add child form
  const [childNick, setChildNick] = useState('');
  const [childAge, setChildAge] = useState('');
  const [childConsent, setChildConsent] = useState(false);

  const onExpiredRef = useRef(onExpired);
  useEffect(() => {
    onExpiredRef.current = onExpired;
  }, [onExpired]);
  const actionRef = useRef<AbortController | null>(null);
  const mountedRef = useRef(true);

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
        if (view === 'members') {
          const res = await listMembers(token, controller.signal);
          if (active) {
            setMembers(res.members);
            setIsolationNotice(res.isolationNotice);
            setError('');
          }
        } else {
          const list = await listChildren(token, controller.signal);
          if (active) {
            setChildrenList(list);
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
  }, [token, view, reloadSeq]);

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

  function confirmMemberStatus(member: FamilyMember, next: MemberStatus) {
    const label = STATUS_LABELS[next];
    Alert.alert(
      `确认将「${member.nickname}」设为${label}`,
      next === 'revoked'
        ? '撤销后将立即阻断访问与在途共享发布，并推进家庭失效版本。'
        : next === 'frozen_custody_dispute'
          ? '冻结后将暂停争议授权，交由专业人工流程核验，不由 AI 判定。'
          : `确认变更成员状态为「${label}」吗？`,
      [
        { text: '取消', style: 'cancel' },
        {
          text: '确认',
          onPress: () =>
            void runAction(
              signal => updateMember(token, member.id, { status: next }, signal),
              () => setReloadSeq(n => n + 1),
              '成员状态更新失败，请重试。',
            ),
        },
      ],
    );
  }

  function submitInvite() {
    if (!inviteNick.trim()) return;
    void runAction(
      signal => inviteMember(token, { nickname: inviteNick.trim(), shareScope: inviteScope, expiresHours: 168 }, signal),
      () => {
        setInviteNick('');
        setReloadSeq(n => n + 1);
      },
      '发送邀请失败，请重试。',
    );
  }

  function submitChild() {
    const ageNum = Number(childAge);
    if (!Number.isInteger(ageNum) || ageNum < 0 || ageNum > 17 || !childConsent) return;
    void runAction(
      signal =>
        createChild(
          token,
          { nickname: childNick.trim(), ageYears: ageNum, guardianConsentConfirmed: true, activate: true },
          signal,
        ),
      () => {
        setChildNick('');
        setChildAge('');
        setChildConsent(false);
        setReloadSeq(n => n + 1);
        onChildSwitched();
      },
      '新增儿童档案失败，请检查年龄与监护授权后重试。',
    );
  }

  return (
    <KeyboardAvoidingView style={styles.container} behavior={Platform.OS === 'ios' ? 'padding' : undefined}>
      <ScrollView style={styles.container} contentContainerStyle={styles.page} keyboardShouldPersistTaps="handled">
        <PageHeader
          title={view === 'members' ? '家庭成员与协作' : '切换儿童档案'}
          leading={<InlineAction label="返回" onPress={onExit} />}
        />

        <View style={styles.chipRow}>
          <Pressable onPress={() => setView('members')} style={[styles.chip, view === 'members' && styles.chipActive]}>
            <Text style={view === 'members' ? styles.chipTextActive : styles.chipText}>成员与权限</Text>
          </Pressable>
          <Pressable onPress={() => setView('children')} style={[styles.chip, view === 'children' && styles.chipActive]}>
            <Text style={view === 'children' ? styles.chipTextActive : styles.chipText}>儿童档案切换</Text>
          </Pressable>
        </View>

        {error ? (
          <View style={styles.errorRow}>
            <Text style={styles.error}>{error}</Text>
            <InlineAction label="重试" onPress={() => setReloadSeq(n => n + 1)} />
          </View>
        ) : null}

        {view === 'members' ? (
          <>
            <Text style={styles.notice}>
              {isolationNotice || '逻辑隔离三类范围：家庭共享 / 儿童个体 / 家长私人。私人来源默认仅作者可见，绝不自动共享。'}
            </Text>

            {members.map(m => (
              <View key={m.id} style={styles.card}>
                <Text style={styles.rowTitle}>{m.nickname}</Text>
                <Text style={typography.meta}>
                  {STATUS_LABELS[m.status]} · {SCOPE_LABELS[m.shareScope]}
                </Text>
                <View style={styles.chipRow}>
                  {m.status === 'pending' ? (
                    <>
                      <InlineAction label="模拟接受邀请" onPress={() => confirmMemberStatus(m, 'active')} />
                      <InlineAction label="取消邀请" onPress={() => confirmMemberStatus(m, 'cancelled')} />
                    </>
                  ) : m.status === 'active' ? (
                    <>
                      <InlineAction label="监护争议冻结" onPress={() => confirmMemberStatus(m, 'frozen_custody_dispute')} />
                      <InlineAction label="撤销访问" onPress={() => confirmMemberStatus(m, 'revoked')} />
                    </>
                  ) : m.status === 'frozen_custody_dispute' ? (
                    <InlineAction label="撤销访问" onPress={() => confirmMemberStatus(m, 'revoked')} />
                  ) : null}
                </View>
              </View>
            ))}

            <View style={styles.card}>
              <Text style={styles.sectionTitle}>邀请家庭照顾者（接受前零访问权）</Text>
              <TextInput
                style={styles.input}
                placeholder="成员称呼（必填，例如：爸爸、外婆）"
                value={inviteNick}
                onChangeText={setInviteNick}
              />
              <View style={styles.chipRow}>
                {(Object.keys(SCOPE_LABELS) as ShareScope[]).map(sc => (
                  <Pressable key={sc} onPress={() => setInviteScope(sc)} style={[styles.chip, inviteScope === sc && styles.chipActive]}>
                    <Text style={inviteScope === sc ? styles.chipTextActive : styles.chipText}>{SCOPE_LABELS[sc]}</Text>
                  </Pressable>
                ))}
              </View>
              <Button title={busy ? '发送中…' : '发送协作邀请'} disabled={!inviteNick.trim() || busy} onPress={submitInvite} />
            </View>
          </>
        ) : (
          <>
            <Text style={styles.notice}>
              跨儿童资料严格隔离。切换儿童后将自动推进家庭失效版本并清理未提交上下文，避免跨儿童混用。
            </Text>
            {childrenList.map(c => (
              <View key={c.id} style={styles.card}>
                <Text style={styles.rowTitle}>
                  {c.nickname || '未命名儿童'} · {c.ageYears} 岁 {c.isActive ? '（当前）' : ''}
                </Text>
                <Text style={typography.meta}>
                  {c.ageYears < 3 || c.ageYears > 6 ? '非 3–6 岁适龄指导范围 · 保留记录与数据权利' : c.background || '3–6 岁适龄儿童档案'}
                </Text>
                {!c.isActive ? (
                  <InlineAction
                    label="切换为当前儿童"
                    onPress={() =>
                      void runAction(
                        signal => activateChild(token, c.id, signal),
                        () => {
                          setReloadSeq(n => n + 1);
                          onChildSwitched();
                        },
                        '切换儿童档案失败，请重试。',
                      )
                    }
                  />
                ) : null}
              </View>
            ))}

            <View style={styles.card}>
              <Text style={styles.sectionTitle}>新增经授权儿童档案</Text>
              <TextInput style={styles.input} placeholder="儿童昵称（选填）" value={childNick} onChangeText={setChildNick} />
              <TextInput
                style={styles.input}
                placeholder="儿童年龄（必填，0–17 整数）"
                keyboardType="number-pad"
                value={childAge}
                onChangeText={setChildAge}
              />
              <View style={styles.switchRow}>
                <Text style={styles.switchLabel}>确认具有该儿童的合法监护与资料处理授权</Text>
                <Switch value={childConsent} onValueChange={setChildConsent} />
              </View>
              <Button
                title={busy ? '保存中…' : '新增并切换'}
                disabled={!childAge.trim() || !childConsent || busy}
                onPress={submitChild}
              />
            </View>
          </>
        )}
      </ScrollView>
    </KeyboardAvoidingView>
  );
}

const styles = StyleSheet.create({
  container: { flex: 1, backgroundColor: palette.canvas },
  page: { padding: 24, gap: 14, paddingBottom: 32 },
  sectionTitle: { fontSize: 17, fontWeight: '600', color: palette.ink },
  rowTitle: { fontSize: 15, fontWeight: '600', color: palette.ink },
  card: {
    backgroundColor: palette.surface,
    borderRadius: 16,
    borderWidth: 1,
    borderColor: palette.divider,
    padding: 16,
    gap: 10,
  },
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
  switchRow: { flexDirection: 'row', alignItems: 'center', justifyContent: 'space-between', gap: 12 },
  switchLabel: { flex: 1, fontSize: 14, color: palette.ink },
});
