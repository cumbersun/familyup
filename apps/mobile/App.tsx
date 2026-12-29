import { useEffect, useRef, useState } from 'react';
import {
  AppState,
  BackHandler,
  Button,
  KeyboardAvoidingView,
  Platform,
  Pressable,
  ScrollView,
  StyleSheet,
  Text,
  TextInput,
  View,
} from 'react-native';
import { SafeAreaProvider, SafeAreaView } from 'react-native-safe-area-context';
import { checkHealth } from './health';
import { AuthError, logout, requestProfile, type ProfileState, type Session } from './auth';
import { ProfileForm } from './ProfileForm';
import { SignIn } from './SignIn';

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

function PageFrame({ session, onSignOut }: { session: Session; onSignOut: (message: string) => void }) {
  const [profileState, setProfileState] = useState<ProfileState | null>(null);
  const [loadFailed, setLoadFailed] = useState(false);
  const [profileAttempt, setProfileAttempt] = useState(0);
  const [editing, setEditing] = useState(false);
  const [logoutState, setLogoutState] = useState<'idle' | 'busy' | 'failed'>('idle');
  const pendingLogout = useRef<AbortController | null>(null);
  const cancelProfileCheck = useRef<(() => void) | null>(null);

  useEffect(() => () => pendingLogout.current?.abort(), []);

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

  const [tab, setTab] = useState<Tab>('advisor');
  const [composing, setComposing] = useState(false);
  const setupRequired = !profileState?.consentGranted || !profileState.profile;
  const guidanceAllowed = profileState?.profile?.personalizedGuidanceAllowed === true && !loadFailed;

  useEffect(() => {
    const subscription = BackHandler.addEventListener('hardwareBackPress', () => {
      if (editing || setupRequired) return false;
      if (composing) {
        setComposing(false);
        return true;
      }
      if (tab !== 'advisor') {
        setTab('advisor');
        return true;
      }
      return false;
    });
    return () => subscription.remove();
  }, [composing, editing, setupRequired, tab]);

  return (
    <SafeAreaView style={styles.screen}>
      {!profileState ? (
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
      ) : composing && guidanceAllowed ? (
        <KeyboardAvoidingView
          behavior={Platform.OS === 'ios' ? 'padding' : undefined}
          style={styles.content}
        >
          <View style={styles.back}>
            <Button title="返回顾问" onPress={() => setComposing(false)} />
          </View>
          <ScrollView contentContainerStyle={styles.page} keyboardShouldPersistTaps="handled">
            <Text accessibilityRole="header" style={styles.title}>新咨询</Text>
            <Text>可以试填养育问题。离开后清空，内容不会发送或保存。</Text>
            <TextInput
              accessibilityLabel="养育问题"
              multiline
              placeholder="例如：孩子刚到陌生环境时，总想先在一旁观察。"
              placeholderTextColor="#57665d"
              style={styles.input}
              textAlignVertical="top"
            />
          </ScrollView>
        </KeyboardAvoidingView>
      ) : (
        <>
          <ScrollView key={tab} style={styles.content} contentContainerStyle={styles.page}>
            <Text accessibilityRole="header" style={styles.title}>
              {tabs.find(item => item.id === tab)?.label}
            </Text>
            {tab === 'advisor' && (
              <View style={styles.card}>
                <Text accessibilityRole="header" style={styles.heading}>暂无咨询记录</Text>
                {guidanceAllowed ? (
                  <Button title="新咨询" onPress={() => setComposing(true)} />
                ) : (
                  <Text>{loadFailed ? '暂时无法确认资料，请联网后再试。' : '个性化指导适用于 3–6 岁儿童。你仍可访问日记和家庭资料。'}</Text>
                )}
              </View>
            )}
            {tab === 'journal' && (
              <View style={styles.card}>
                <Text accessibilityRole="header" style={styles.heading}>暂无日记记录</Text>
              </View>
            )}
            {tab === 'profile' && (
              <>
                <View style={styles.card}>
                  <Text accessibilityRole="header" style={styles.heading}>{session.username}</Text>
                  {logoutState === 'failed' && <Text accessibilityLiveRegion="polite">退出失败，请检查网络后重试。</Text>}
                  <Button title="退出登录" disabled={logoutState === 'busy'} onPress={() => void signOut()} />
                </View>
                <View style={styles.card}>
                  <Text accessibilityRole="header" style={styles.heading}>主要儿童资料</Text>
                  <Text>{profileState.profile?.ageYears} 岁</Text>
                  {profileState.profile?.background ? <Text>{profileState.profile.background}</Text> : null}
                  <Button title="编辑资料" onPress={() => setEditing(true)} />
                </View>
                <HealthScreen />
              </>
            )}
          </ScrollView>
          <View style={styles.tabBar}>
            {tabs.map(item => (
              <Pressable
                key={item.id}
                accessibilityRole="tab"
                accessibilityState={{ selected: tab === item.id }}
                style={[styles.tab, tab === item.id && styles.selectedTab]}
                onPress={() => setTab(item.id)}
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
  const [auth, setAuth] = useState<{ session?: Session; message: string }>({ message: '' });

  return (
    <SafeAreaProvider>
      {auth.session ? (
        <PageFrame session={auth.session} onSignOut={message => setAuth(current => current.session === auth.session ? { message } : current)} />
      ) : <SignIn message={auth.message} onLogin={session => setAuth({ session, message: '' })} />}
    </SafeAreaProvider>
  );
}

const styles = StyleSheet.create({
  screen: { flex: 1, backgroundColor: '#f5f7f2' },
  content: { flex: 1 },
  page: { padding: 24, gap: 20 },
  title: { color: '#18332a', fontSize: 32, fontWeight: '700' },
  heading: { color: '#18332a', fontSize: 18, fontWeight: '600' },
  card: { padding: 20, gap: 12, borderRadius: 16, backgroundColor: '#ffffff' },
  tabBar: {
    flexDirection: 'row',
    gap: 8,
    paddingHorizontal: 16,
    paddingVertical: 8,
    borderTopWidth: StyleSheet.hairlineWidth,
    borderTopColor: '#bac8bf',
  },
  tab: {
    flex: 1,
    minHeight: 48,
    padding: 8,
    alignItems: 'center',
    justifyContent: 'center',
    borderRadius: 12,
  },
  selectedTab: { backgroundColor: '#dcebe1' },
  tabLabel: { color: '#43574d', fontSize: 16 },
  selectedLabel: { color: '#18332a', fontWeight: '700' },
  back: { alignSelf: 'flex-start', marginHorizontal: 16, marginTop: 8 },
  input: {
    minHeight: 120,
    padding: 16,
    borderWidth: 1,
    borderColor: '#889b8f',
    borderRadius: 12,
    backgroundColor: '#ffffff',
    color: '#18332a',
    fontSize: 16,
  },
});
