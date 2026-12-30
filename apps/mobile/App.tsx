import { Button, confirmDiscard, Text, palette, titleFont } from './appearance';
import { useEffect, useRef, useState } from 'react';
import { Alert, AppState, BackHandler, Linking, Pressable, ScrollView, StyleSheet, View } from 'react-native';
import { SafeAreaProvider, SafeAreaView } from 'react-native-safe-area-context';
import { checkHealth } from './health';
import { AuthError, logout, requestProfile, type ProfileState, type Session } from './auth';
import { ProfileForm } from './ProfileForm';
import { RightsRequests } from './RightsRequests';
import { SignIn } from './SignIn';
import { AdvisorScreen } from './AdvisorScreen';
import type { Conversation } from './advisor';
import { DiaryScreen } from './DiaryScreen';
import { CognitionScreen } from './CognitionScreen';
import { deleteAccount, revokeConsent } from './governance';

const statusText = {
  pending: '正在检查 API…',
  healthy: 'API 正常',
  unavailable: 'API 不可用，请检查服务和网络后重试。',
};

function HealthScreen() {
  const [attempt, setAttempt] = useState(0);
  const [status, setStatus] = useState<keyof typeof statusText>('pending');

  useEffect(() => {
    const controller = new AbortController();
    const timeout = setTimeout(() => {
      controller.abort();
      setStatus('unavailable');
    }, 5000);

    async function refresh() {
      try {
        const healthy = await checkHealth(controller.signal);
        if (!controller.signal.aborted) {
          setStatus(healthy ? 'healthy' : 'unavailable');
        }
      } catch {
        if (!controller.signal.aborted) {
          setStatus('unavailable');
        }
      } finally {
        clearTimeout(timeout);
      }
    }

    void refresh();
    return () => {
      clearTimeout(timeout);
      controller.abort();
    };
  }, [attempt]);

  return (
    <View style={styles.card}>
      <Text accessibilityRole="header" style={styles.heading}>服务连接</Text>
      <Text accessibilityLiveRegion="polite">{statusText[status]}</Text>
      <Button
        title="重新检查"
        disabled={status === 'pending'}
        onPress={() => {
          setStatus('pending');
          setAttempt(previous => previous + 1);
        }}
      />
    </View>
  );
}

const tabs = [
  { id: 'advisor', label: '顾问' },
  { id: 'journal', label: '日记' },
  { id: 'profile', label: '我的' },
] as const;

type Tab = typeof tabs[number]['id'];

function PageFrame({ session, onSignOut }: { session: Session; onSignOut: (message: string, receipt?: string) => void }) {
  const [profileState, setProfileState] = useState<ProfileState | null>(null);
  const [loadFailed, setLoadFailed] = useState(false);
  const [profileAttempt, setProfileAttempt] = useState(0);
  const [editing, setEditing] = useState(false);
  const [logoutState, setLogoutState] = useState<'idle' | 'busy' | 'failed'>('idle');
  const [governanceBusy, setGovernanceBusy] = useState(false);
  const [governanceError, setGovernanceError] = useState('');
  const pendingLogout = useRef<AbortController | null>(null);
  const pendingGovernance = useRef<AbortController | null>(null);
  const cancelProfileCheck = useRef<(() => void) | null>(null);

  useEffect(() => () => {
    pendingLogout.current?.abort();
    pendingGovernance.current?.abort();
  }, []);

  useEffect(() => {
    if (editing) return;
    function verifySession() {
      cancelProfileCheck.current?.();
      const controller = new AbortController();
      const timeout = setTimeout(() => {
        setLoadFailed(true);
        controller.abort();
      }, 8000);
      cancelProfileCheck.current = () => {
        clearTimeout(timeout);
        controller.abort();
      };
      void requestProfile(session.token, controller.signal).then(result => {
        if (!controller.signal.aborted) {
          setProfileState(result);
          setLoadFailed(false);
        }
      }).catch((error: unknown) => {
        if (controller.signal.aborted) return;
        if (error instanceof AuthError && error.status === 401) {
          onSignOut('会话已失效，请重新登录。');
        } else {
          setLoadFailed(true);
        }
      }).finally(() => clearTimeout(timeout));
    }
    verifySession();
    const subscription = AppState.addEventListener('change', state => {
      if (state === 'active') verifySession();
    });
    const timer = setInterval(verifySession, 60_000);
    return () => {
      cancelProfileCheck.current?.();
      cancelProfileCheck.current = null;
      subscription.remove();
      clearInterval(timer);
    };
  }, [session, onSignOut, editing, profileAttempt]);

  async function signOut() {
    if (pendingLogout.current) return;
    const controller = new AbortController();
    pendingLogout.current = controller;
    setLogoutState('busy');
    const timeout = setTimeout(() => controller.abort(), 8000);
    try {
      await logout(session.token, controller.signal);
      onSignOut('');
    } catch (error) {
      if (error instanceof AuthError && error.status === 401) {
        onSignOut('会话已失效，请重新登录。');
      } else {
        setLogoutState('failed');
      }
    } finally {
      clearTimeout(timeout);
      pendingLogout.current = null;
    }
  }

  async function runGovernance(action: (signal: AbortSignal) => Promise<void>, failure: string) {
    if (pendingGovernance.current) return;
    const controller = new AbortController();
    pendingGovernance.current = controller;
    setGovernanceBusy(true);
    setGovernanceError('');
    const timeout = setTimeout(() => controller.abort(), 10_000);
    try {
      await action(controller.signal);
    } catch (error) {
      if (error instanceof AuthError && error.status === 401) {
        onSignOut('会话已失效，请重新登录。');
      } else if (!controller.signal.aborted) {
        setGovernanceError(failure);
      }
    } finally {
      clearTimeout(timeout);
      pendingGovernance.current = null;
      setGovernanceBusy(false);
    }
  }

  const [tab, setTab] = useState<Tab>('advisor');
  const [linkedConversation, setLinkedConversation] = useState<Conversation>();
  const [diaryDirty, setDiaryDirty] = useState(false);
  const [advisorDirty, setAdvisorDirty] = useState(false);
  const [showCognition, setShowCognition] = useState(false);
  const [showGovernance, setShowGovernance] = useState(false);
  useEffect(() => {
    let active = true;
    function openLink(url: string | null) {
      if (!active || !url) return;
      if (url === 'familyup://privacy' || url === 'familyup:///privacy') {
        setShowGovernance(true);
      }
    }
    const subscription = Linking.addEventListener('url', event => openLink(event.url));
    void Linking.getInitialURL().then(openLink, () => undefined);
    return () => {
      active = false;
      subscription.remove();
    };
  }, []);

  const setupRequired = !profileState?.consentGranted || !profileState.profile;
  const guidanceAllowed = profileState?.profile?.personalizedGuidanceAllowed === true && !loadFailed;

  useEffect(() => {
    const subscription = BackHandler.addEventListener('hardwareBackPress', () => {
      if (showGovernance) {
        setShowGovernance(false);
        return true;
      }
      if (editing || setupRequired || showCognition) return false;
      if (tab === 'profile') {
        setTab('advisor');
        return true;
      }
      return false;
    });
    return () => subscription.remove();
  }, [editing, setupRequired, showCognition, showGovernance, tab]);

  return (
    <SafeAreaView style={styles.screen}>
      {showGovernance ? (
        <ScrollView style={styles.content} contentContainerStyle={styles.page} keyboardShouldPersistTaps="handled">
          <View style={styles.card}>
            <Text accessibilityRole="header" style={styles.heading}>数据与隐私管理</Text>
            <Text>当前授权版本 {profileState?.policyVersion}</Text>
            <Text>{profileState?.consentGranted ? '已授权处理家庭资料并提供适龄指导' : '当前未授权处理家庭资料'}</Text>
            {profileState?.consentGranted && profileState.consentGrantedAt &&
              <Text>授权时间 {new Date(profileState.consentGrantedAt).toLocaleString()}</Text>}
            {!profileState?.consentGranted && <Button title="继续授权设置" onPress={() => setShowGovernance(false)} />}
            {governanceError ? <Text accessibilityLiveRegion="polite">{governanceError}</Text> : null}
            {profileState?.consentGranted && <Button title="撤回 AI 授权" disabled={governanceBusy} onPress={() => {
              Alert.alert('撤回 AI 授权', '撤回后将立即停止 AI 建议、分析与整理，确认撤回吗？', [
                { text: '取消', style: 'cancel' },
                {
                  text: '确认撤回',
                  style: 'destructive',
                  onPress: () => void runGovernance(async signal => {
                    await revokeConsent(session.token, signal);
                    if (!signal.aborted) {
                      setLinkedConversation(undefined);
                      setShowCognition(false);
                      setProfileState(previous => previous ? { ...previous, consentGranted: false } : null);
                    }
                  }, '撤回授权失败，请检查网络后重试。'),
                },
              ]);
            }} />}
            <Button title="删除账号" variant="danger" disabled={governanceBusy} onPress={() => {
              Alert.alert('删除账号', '删除后将立即登出并排入数据清理队列，不可恢复，确认删除账号吗？', [
                { text: '取消', style: 'cancel' },
                {
                  text: '确认删除账号',
                  style: 'destructive',
                  onPress: () => void runGovernance(async signal => {
                    const result = await deleteAccount(session.token, signal);
                    if (!signal.aborted) {
                      onSignOut('账号已提交删除并退出登录。', result.receipt);
                    }
                  }, '删除账号失败，请检查网络后重试。'),
                },
              ]);
            }} />
          </View>
          <RightsRequests session={session} />
          <Button title="返回" onPress={() => setShowGovernance(false)} />
        </ScrollView>
      ) : !profileState ? (
        <View style={styles.page}>
          <Text accessibilityLiveRegion="polite">{loadFailed ? '资料读取失败，请重试。' : '正在读取资料…'}</Text>
          {loadFailed && <Button title="重新读取" onPress={() => {
            setLoadFailed(false);
            setProfileAttempt(previous => previous + 1);
          }} />}
          {logoutState === 'failed' && <Text>退出失败，请检查网络后重试。</Text>}
          <Button title="退出登录" disabled={logoutState === 'busy'} onPress={() => void signOut()} />
        </View>
      ) : setupRequired || editing ? (
        <>
          {setupRequired && <View style={styles.page}>
            <Button title="数据与隐私管理" onPress={() => setShowGovernance(true)} />
          </View>}
          <ProfileForm
            key={profileState.policyVersion}
            token={session.token}
            state={profileState}
            onSaved={result => {
              cancelProfileCheck.current?.();
              setProfileState(result);
              setLoadFailed(false);
              setEditing(false);
            }}
            onExpired={() => onSignOut('会话已失效，请重新登录。')}
            onPolicyChanged={() => {
              setProfileState(null);
              setEditing(false);
              setProfileAttempt(previous => previous + 1);
            }}
            exitLabel={setupRequired ? '退出登录' : '取消编辑'}
            onExit={setupRequired ? () => void signOut() : () => setEditing(false)}
            exitDisabled={logoutState === 'busy'}
            exitFailed={logoutState === 'failed'}
          />
        </>
      ) : showCognition ? (
        <CognitionScreen token={session.token} onExit={() => setShowCognition(false)} />
      ) : (
        <>
          {tab === 'advisor' && <AdvisorScreen invalidationEpoch={profileState?.invalidationEpoch} token={session.token} guidanceAllowed={guidanceAllowed}
            initialConversation={linkedConversation} onDirtyChange={setAdvisorDirty}
            onReturnToDiary={linkedConversation ? () => {
              setLinkedConversation(undefined);
              setTab('journal');
            } : undefined} />}
          {(tab === 'journal' || linkedConversation) && (
            <View style={tab === 'journal' ? styles.content : styles.hidden}>
              <DiaryScreen invalidationEpoch={profileState?.invalidationEpoch} token={session.token} suspended={tab !== 'journal'} onDirtyChange={setDiaryDirty}
                onExit={() => { setLinkedConversation(undefined); setTab('advisor'); }}
                onContinue={conversation => { setLinkedConversation(conversation); setTab('advisor'); }} />
            </View>
          )}
          {tab === 'profile' && (
            <ScrollView key={tab} style={styles.content} contentContainerStyle={styles.page}>
                <Text accessibilityRole="header" style={styles.title}>
                  {tabs.find(item => item.id === tab)?.label}
                </Text>
                <View style={styles.card}>
                  <Text accessibilityRole="header" style={styles.heading}>{session.username}</Text>
                  {logoutState === 'failed' && <Text accessibilityLiveRegion="polite">退出失败，请检查网络后重试。</Text>}
                  <Button title="退出登录" disabled={logoutState === 'busy'} onPress={() => void signOut()} />
                </View>
                <View style={styles.card}>
                  <Text accessibilityRole="header" style={styles.heading}>主要儿童资料</Text>
                  {profileState.profile && (
                    <Text>{profileState.profile.ageKind === 'estimated_years'
                      ? '估计 ' + profileState.profile.ageYears + ' 岁'
                      : profileState.profile.ageMaxYears !== undefined && profileState.profile.ageMaxYears !== profileState.profile.ageYears
                        ? profileState.profile.ageYears + '–' + profileState.profile.ageMaxYears + ' 岁'
                        : profileState.profile.ageYears + ' 岁'}</Text>
                  )}
                  {profileState.profile?.background ? <Text>{profileState.profile.background}</Text> : null}
                  <Button title="编辑资料" onPress={() => setEditing(true)} />
                </View>
                <View style={styles.card}>
                  <Button title="家庭认知" onPress={() => setShowCognition(true)} />
                </View>
                <Button title="数据与隐私管理" onPress={() => setShowGovernance(true)} />
                <HealthScreen />
            </ScrollView>
          )}
          <View style={styles.tabBar}>
            {tabs.map(item => (
              <Pressable
                key={item.id}
                accessibilityRole="tab"
                accessibilityState={{ selected: tab === item.id }}
                style={[styles.tab, tab === item.id && styles.selectedTab]}
                onPress={() => {
                  if (item.id === tab) return;
                  const switchTab = () => { setLinkedConversation(undefined); setTab(item.id); };
                  if (diaryDirty || advisorDirty) confirmDiscard(switchTab);
                  else switchTab();
                }}
              >
                <Text style={[styles.tabLabel, tab === item.id && styles.selectedLabel]}>
                  {item.label}
                </Text>
              </Pressable>
            ))}
          </View>
        </>
      )}
    </SafeAreaView>
  );
}

export default function App() {
  const [auth, setAuth] = useState<{ session?: Session; message: string; receipt?: string }>({ message: '' });

  return (
    <SafeAreaProvider>
      {auth.session ? (
        <PageFrame session={auth.session} onSignOut={(message, receipt) => setAuth(current => current.session === auth.session ? { message, receipt } : current)} />
      ) : <SignIn message={auth.message} deletionReceipt={auth.receipt} onLogin={session => setAuth({ session, message: '' })} />}
    </SafeAreaProvider>
  );
}

const styles = StyleSheet.create({
  screen: { flex: 1, backgroundColor: palette.canvas },
  content: { flex: 1 },
  hidden: { display: 'none' },
  page: { padding: 24, gap: 20 },
  title: { color: palette.ink, fontSize: 28, fontFamily: titleFont },
  heading: { color: palette.ink, fontSize: 18, fontWeight: '600' },
  card: { padding: 20, gap: 12, borderRadius: 16, backgroundColor: palette.surface },
  tabBar: {
    flexDirection: 'row',
    gap: 8,
    paddingHorizontal: 16,
    paddingVertical: 8,
    borderTopWidth: StyleSheet.hairlineWidth,
    borderTopColor: palette.divider,
  },
  tab: {
    flex: 1,
    minHeight: 48,
    padding: 8,
    alignItems: 'center',
    justifyContent: 'center',
    borderRadius: 14,
  },
  selectedTab: { backgroundColor: palette.sage },
  tabLabel: { color: palette.muted, fontSize: 16 },
  selectedLabel: { color: palette.ink, fontWeight: '700' },
});
