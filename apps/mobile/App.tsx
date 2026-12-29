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
import { AuthError, checkSession, logout, type Session } from './auth';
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
  const [logoutState, setLogoutState] = useState<'idle' | 'busy' | 'failed'>('idle');
  const pendingLogout = useRef<AbortController | null>(null);

  useEffect(() => () => pendingLogout.current?.abort(), []);

  useEffect(() => {
    let cancelCheck: (() => void) | undefined;
    function verifySession() {
      cancelCheck?.();
      const controller = new AbortController();
      const timeout = setTimeout(() => controller.abort(), 8000);
      cancelCheck = () => {
        clearTimeout(timeout);
        controller.abort();
      };
      void checkSession(session.token, controller.signal).catch((error: unknown) => {
        if (!controller.signal.aborted && error instanceof AuthError && error.status === 401) {
          onSignOut('会话已失效，请重新登录。');
        }
      }).finally(() => clearTimeout(timeout));
    }
    const subscription = AppState.addEventListener('change', state => {
      if (state === 'active') verifySession();
    });
    const timer = setInterval(verifySession, 60_000);
    return () => {
      cancelCheck?.();
      subscription.remove();
      clearInterval(timer);
    };
  }, [session, onSignOut]);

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
    }
  }

  const [tab, setTab] = useState<Tab>('advisor');
  const [composing, setComposing] = useState(false);

  useEffect(() => {
    const subscription = BackHandler.addEventListener('hardwareBackPress', () => {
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
  }, [composing, tab]);

  return (
    <SafeAreaView style={styles.screen}>
      {composing ? (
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
                <Button title="新咨询" onPress={() => setComposing(true)} />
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
