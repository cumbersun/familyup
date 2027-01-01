import { Ionicons } from '@expo/vector-icons';
import { Button, confirmDiscard, InlineAction, PageHeader, TabFadeView, Text, palette, typography } from './appearance';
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
import { GrowthScreen } from './GrowthScreen';
import { PlansScreen } from './PlansScreen';
import { CompanionScreen } from './CompanionScreen';
import { FamilyCollabScreen } from './FamilyCollabScreen';
import { SettingsCommerceScreen, type SettingsSubView } from './SettingsCommerceScreen';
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
    <View style={styles.healthRow}>
      <View style={styles.healthTextWrap}>
        <Text accessibilityRole="header" style={styles.healthHeading}>服务连接</Text>
        <Text accessibilityLiveRegion="polite" style={typography.meta}>{statusText[status]}</Text>
      </View>
      <InlineAction
        label="重新检查"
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
  { id: 'advisor', label: '顾问', icon: 'chatbubble-ellipses-outline', activeIcon: 'chatbubble-ellipses' },
  { id: 'journal', label: '日记', icon: 'book-outline', activeIcon: 'book' },
  { id: 'growth', label: '成长', icon: 'sparkles-outline', activeIcon: 'sparkles' },
  { id: 'companion', label: '伙伴', icon: 'happy-outline', activeIcon: 'happy' },
  { id: 'profile', label: '我的', icon: 'person-outline', activeIcon: 'person' },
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
  const [showPlans, setShowPlans] = useState(false);
  const [collabView, setCollabView] = useState<'members' | 'children' | null>(null);
  const [settingsView, setSettingsView] = useState<SettingsSubView | null>(null);
  const [childModeActive, setChildModeActive] = useState(false);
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
      if (collabView) {
        setCollabView(null);
        return true;
      }
      if (settingsView) {
        setSettingsView(null);
        return true;
      }
      if (showPlans) {
        setShowPlans(false);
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
  }, [editing, setupRequired, showCognition, showGovernance, collabView, settingsView, showPlans, tab]);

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
      ) : showPlans ? (
        <PlansScreen
          token={session.token}
          onExpired={() => onSignOut('会话已失效，请重新登录。')}
          onExit={() => setShowPlans(false)}
        />
      ) : collabView ? (
        <FamilyCollabScreen
          token={session.token}
          initialView={collabView}
          onExpired={() => onSignOut('会话已失效，请重新登录。')}
          onChildSwitched={() => {
            setLinkedConversation(undefined);
            setProfileAttempt(previous => previous + 1);
          }}
          onExit={() => setCollabView(null)}
        />
      ) : settingsView ? (
        <SettingsCommerceScreen
          token={session.token}
          initialView={settingsView}
          onExpired={() => onSignOut('会话已失效，请重新登录。')}
          onExit={() => setSettingsView(null)}
        />
      ) : (
        <>
          <TabFadeView activeKey={tab}>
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
            {tab === 'growth' && (
              <GrowthScreen
                token={session.token}
                onExpired={() => onSignOut('会话已失效，请重新登录。')}
                onOpenCognition={() => setShowCognition(true)}
                onOpenPlans={() => setShowPlans(true)}
              />
            )}
            {tab === 'companion' && (
              <CompanionScreen
                token={session.token}
                childName={profileState.profile?.childNickname}
                onExpired={() => onSignOut('会话已失效，请重新登录。')}
                onChildModeChange={setChildModeActive}
              />
            )}
            {tab === 'profile' && (() => {
              const profile = profileState.profile;
              const ageText = profile
                ? (profile.ageKind === 'estimated_years'
                  ? `估计 ${profile.ageYears} 岁`
                  : profile.ageMaxYears !== undefined && profile.ageMaxYears !== profile.ageYears
                    ? `${profile.ageYears}–${profile.ageMaxYears} 岁`
                    : `${profile.ageYears} 岁`)
                : '';
              const displayName = profile?.parentName?.trim() || session.username;
              const childSummary = [profile?.childNickname?.trim(), ageText].filter(Boolean).join(' · ');
              return (
                <View style={styles.content}>
                  <PageHeader title="我的" />
                  <ScrollView contentContainerStyle={styles.meContent}>
                    <View style={styles.meHero}>
                      <View style={[styles.meTile, styles.meTileSage]}>
                        <Ionicons name="leaf-outline" size={22} color={palette.primary} />
                      </View>
                      <View style={styles.meHeroText}>
                        <Text accessibilityRole="header" style={styles.meName}>{displayName}</Text>
                        {childSummary ? <Text style={typography.meta}>{childSummary}</Text> : null}
                      </View>
                    </View>

                    <View style={styles.meList}>
                      <Pressable
                        accessibilityRole="button"
                        onPress={() => setEditing(true)}
                        style={({ pressed }) => [styles.meRow, pressed && styles.rowPressed]}
                      >
                        <View style={[styles.meTile, styles.meTileSage]}>
                          <Ionicons name="person-outline" size={20} color={palette.primary} />
                        </View>
                        <View style={styles.meRowBody}>
                          <Text style={styles.meRowTitle}>家庭资料</Text>
                          {profile?.background ? (
                            <Text numberOfLines={1} ellipsizeMode="tail" style={typography.meta}>{profile.background}</Text>
                          ) : null}
                        </View>
                        <Ionicons name="chevron-forward" size={18} color={palette.muted} />
                      </Pressable>

                      <Pressable
                        accessibilityRole="button"
                        onPress={() => setCollabView('children')}
                        style={({ pressed }) => [styles.meRow, styles.meRowBorder, pressed && styles.rowPressed]}
                      >
                        <View style={[styles.meTile, styles.meTileSky]}>
                          <Ionicons name="people-outline" size={20} color={palette.skyInk} />
                        </View>
                        <View style={styles.meRowBody}>
                          <Text style={styles.meRowTitle}>切换儿童档案与成员协作</Text>
                          <Text style={typography.meta}>多儿童隔离与照顾者授权管理</Text>
                        </View>
                        <Ionicons name="chevron-forward" size={18} color={palette.muted} />
                      </Pressable>

                      <Pressable
                        accessibilityRole="button"
                        onPress={() => setShowCognition(true)}
                        style={({ pressed }) => [styles.meRow, styles.meRowBorder, pressed && styles.rowPressed]}
                      >
                        <View style={[styles.meTile, styles.meTileClay]}>
                          <Ionicons name="heart-outline" size={20} color={palette.clay} />
                        </View>
                        <View style={styles.meRowBody}>
                          <Text style={styles.meRowTitle}>家庭认知</Text>
                          <Text style={typography.meta}>查看顾问的理解，随时纠正</Text>
                        </View>
                        <Ionicons name="chevron-forward" size={18} color={palette.muted} />
                      </Pressable>

                      <Pressable
                        accessibilityRole="button"
                        onPress={() => setShowGovernance(true)}
                        style={({ pressed }) => [styles.meRow, styles.meRowBorder, pressed && styles.rowPressed]}
                      >
                        <View style={[styles.meTile, styles.meTileSky]}>
                          <Ionicons name="shield-checkmark-outline" size={20} color={palette.skyInk} />
                        </View>
                        <View style={styles.meRowBody}>
                          <Text style={styles.meRowTitle}>隐私与数据管理</Text>
                        </View>
                        <Ionicons name="chevron-forward" size={18} color={palette.muted} />
                      </Pressable>

                      <Pressable
                        accessibilityRole="button"
                        onPress={() => setSettingsView('inbox')}
                        style={({ pressed }) => [styles.meRow, styles.meRowBorder, pressed && styles.rowPressed]}
                      >
                        <View style={[styles.meTile, styles.meTileSage]}>
                          <Ionicons name="notifications-outline" size={20} color={palette.primary} />
                        </View>
                        <View style={styles.meRowBody}>
                          <Text style={styles.meRowTitle}>消息与提醒</Text>
                          <Text style={typography.meta}>锁屏脱敏 · 推送默认关闭</Text>
                        </View>
                        <Ionicons name="chevron-forward" size={18} color={palette.muted} />
                      </Pressable>

                      <Pressable
                        accessibilityRole="button"
                        onPress={() => setSettingsView('commerce')}
                        style={({ pressed }) => [styles.meRow, styles.meRowBorder, pressed && styles.rowPressed]}
                      >
                        <View style={[styles.meTile, styles.meTileClay]}>
                          <Ionicons name="ribbon-outline" size={20} color={palette.clay} />
                        </View>
                        <View style={styles.meRowBody}>
                          <Text style={styles.meRowTitle}>会员与订阅</Text>
                          <Text style={typography.meta}>基础安全与数据权利永不收费</Text>
                        </View>
                        <Ionicons name="chevron-forward" size={18} color={palette.muted} />
                      </Pressable>

                      <Pressable
                        accessibilityRole="button"
                        onPress={() => setSettingsView('prefs')}
                        style={({ pressed }) => [styles.meRow, styles.meRowBorder, pressed && styles.rowPressed]}
                      >
                        <View style={[styles.meTile, styles.meTileSky]}>
                          <Ionicons name="options-outline" size={20} color={palette.skyInk} />
                        </View>
                        <View style={styles.meRowBody}>
                          <Text style={styles.meRowTitle}>偏好设置</Text>
                          <Text style={typography.meta}>字号与减少动态效果</Text>
                        </View>
                        <Ionicons name="chevron-forward" size={18} color={palette.muted} />
                      </Pressable>
                    </View>

                    <View style={styles.meFooter}>
                      <HealthScreen />
                      {logoutState === 'failed' ? (
                        <Text accessibilityLiveRegion="polite" style={styles.logoutError}>退出失败，请检查网络后重试。</Text>
                      ) : null}
                      <Button title="退出登录" disabled={logoutState === 'busy'} onPress={() => void signOut()} />
                    </View>
                  </ScrollView>
                </View>
              );
            })()}
          </TabFadeView>
          {!childModeActive && <View style={styles.tabBar}>
            {tabs.map(item => {
              const selected = tab === item.id;
              return (
                <Pressable
                  key={item.id}
                  accessibilityRole="tab"
                  accessibilityState={{ selected }}
                  style={({ pressed }) => [styles.tab, pressed && styles.rowPressed]}
                  onPress={() => {
                    if (item.id === tab) return;
                    const switchTab = () => { setLinkedConversation(undefined); setTab(item.id); };
                    if (diaryDirty || advisorDirty) confirmDiscard(switchTab);
                    else switchTab();
                  }}
                >
                  <Ionicons
                    name={selected ? item.activeIcon : item.icon}
                    size={22}
                    color={selected ? palette.primary : palette.muted}
                  />
                  <Text style={[styles.tabLabel, selected && styles.selectedLabel]}>
                    {item.label}
                  </Text>
                </Pressable>
              );
            })}
          </View>}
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
  heading: { color: palette.ink, fontSize: 18, lineHeight: 26, fontWeight: '600' },
  card: { padding: 20, gap: 12, borderRadius: 16, backgroundColor: palette.surface },
  meContent: { paddingHorizontal: 24, paddingTop: 6, paddingBottom: 32, gap: 20 },
  meHero: { flexDirection: 'row', alignItems: 'center', gap: 14, paddingVertical: 8 },
  meHeroText: { flex: 1, minWidth: 0, gap: 2 },
  meName: { color: palette.ink, fontSize: 19, lineHeight: 28, fontWeight: '600' },
  meList: { marginTop: 4 },
  meRow: { flexDirection: 'row', alignItems: 'center', gap: 14, minHeight: 74, paddingVertical: 12 },
  meRowBorder: { borderTopWidth: StyleSheet.hairlineWidth, borderTopColor: palette.divider },
  meRowBody: { flex: 1, minWidth: 0, gap: 2 },
  meRowTitle: { color: palette.ink, fontSize: 16, lineHeight: 24, fontWeight: '500' },
  meTile: { width: 44, height: 44, borderRadius: 22, alignItems: 'center', justifyContent: 'center' },
  meTileSage: { backgroundColor: palette.sage },
  meTileClay: { backgroundColor: palette.clayWash },
  meTileSky: { backgroundColor: palette.skyWash },
  meFooter: {
    borderTopWidth: StyleSheet.hairlineWidth,
    borderTopColor: palette.divider,
    paddingTop: 20,
    gap: 14,
  },
  healthRow: {
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'space-between',
    gap: 12,
  },
  healthTextWrap: { flex: 1, minWidth: 0, gap: 2 },
  healthHeading: { color: palette.ink, fontSize: 15, lineHeight: 22, fontWeight: '500' },
  logoutError: { color: palette.clay, fontSize: 14, lineHeight: 22 },
  rowPressed: { opacity: 0.78 },
  tabBar: {
    flexDirection: 'row',
    gap: 8,
    paddingHorizontal: 16,
    paddingVertical: 6,
    backgroundColor: palette.canvas,
    borderTopWidth: StyleSheet.hairlineWidth,
    borderTopColor: palette.divider,
  },
  tab: {
    flex: 1,
    minHeight: 50,
    paddingVertical: 4,
    gap: 3,
    alignItems: 'center',
    justifyContent: 'center',
  },
  tabLabel: { color: palette.muted, fontSize: 12, lineHeight: 16 },
  selectedLabel: { color: palette.primary, fontWeight: '600' },
});
