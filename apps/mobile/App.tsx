import { useEffect, useState } from 'react';
import { Button, StyleSheet, Text } from 'react-native';
import { SafeAreaProvider, SafeAreaView } from 'react-native-safe-area-context';
import { checkHealth } from './health';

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
    <SafeAreaView style={styles.screen}>
      <Text accessibilityRole="header" style={styles.title}>FamilyUp</Text>
      <Text accessibilityLiveRegion="polite">{statusText[status]}</Text>
      <Button
        title="重新检查"
        disabled={status === 'pending'}
        onPress={() => {
          setStatus('pending');
          setAttempt(previous => previous + 1);
        }}
      />
    </SafeAreaView>
  );
}

export default function App() {
  return (
    <SafeAreaProvider>
      <HealthScreen />
    </SafeAreaProvider>
  );
}

const styles = StyleSheet.create({
  screen: { flex: 1, justifyContent: 'center', padding: 24, gap: 16 },
  title: { fontSize: 28, fontWeight: '600' },
});
