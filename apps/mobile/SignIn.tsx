import { Button, Text, TextInput, Landscape, palette, titleFont } from './appearance';
import { useEffect, useRef, useState } from 'react';
import { KeyboardAvoidingView, Platform, ScrollView, StyleSheet } from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';
import { DeletionStatus } from './DeletionStatus';
import { AuthError, login, register, type Session } from './auth';

export function SignIn({ onLogin, message, deletionReceipt }: { onLogin: (session: Session) => void; message: string; deletionReceipt?: string }) {
  const [showDeletionStatus, setShowDeletionStatus] = useState(Boolean(deletionReceipt));
  const [signup, setSignup] = useState(false);
  const [username, setUsername] = useState('');
  const [password, setPassword] = useState('');
  const [feedback, setFeedback] = useState(message);
  const [busy, setBusy] = useState(false);
  const pending = useRef<AbortController | null>(null);

  useEffect(() => () => pending.current?.abort(), []);

  async function submit() {
    if (pending.current) return;
    const characters = Array.from(password);
    const bytes = characters.reduce((length, character) => {
      const point = character.codePointAt(0) ?? 0;
      return length + (point <= 0x7f ? 1 : point <= 0x7ff ? 2 : point <= 0xffff ? 3 : 4);
    }, 0);
    if (!/^[a-z0-9][a-z0-9_.-]{2,31}$/i.test(username.trim()) || characters.length < 12 || bytes > 512) {
      setFeedback('账号须为 3–32 位字母、数字、点、下划线或连字符，以字母或数字开头。密码至少 12 个字符，最多 512 个 UTF-8 字节。');
      return;
    }
    const controller = new AbortController();
    pending.current = controller;
    setBusy(true);
    setFeedback('');
    const timeout = setTimeout(() => controller.abort(), 8000);
    try {
      if (signup) {
        await register(username, password, controller.signal);
        setPassword('');
        setSignup(false);
        setFeedback('账号已创建，请登录。');
      } else {
        onLogin(await login(username, password, controller.signal));
      }
    } catch (error) {
      const status = error instanceof AuthError ? error.status : 0;
      if (status === 401) {
        setFeedback('账号或密码不正确。');
      } else if (status === 409) {
        setFeedback('该账号已存在。');
      } else if (status === 400) {
        setFeedback('请检查账号格式及密码长度。');
      } else {
        setFeedback('暂时无法完成，请稍后重试。');
      }
    } finally {
      clearTimeout(timeout);
      pending.current = null;
      setBusy(false);
    }
  }

  return (
    <SafeAreaView style={styles.screen}>
      <KeyboardAvoidingView behavior={Platform.OS === 'ios' ? 'padding' : undefined} style={styles.screen}>
        <ScrollView contentContainerStyle={styles.form} keyboardShouldPersistTaps="handled">
          {showDeletionStatus ? (
            <DeletionStatus initialReceipt={deletionReceipt} onExit={() => setShowDeletionStatus(false)} />
          ) : (
            <>
              {!signup && <Landscape />}
              <Text accessibilityRole="header" style={styles.title}>{signup ? '创建账号' : '登录 FamilyUp'}</Text>
              <Text>账号</Text>
              <TextInput accessibilityLabel="账号" autoCapitalize="none" autoCorrect={false}
                autoComplete="username" maxLength={32} editable={!busy} value={username}
                onChangeText={setUsername} style={styles.input} />
              <Text>密码</Text>
              <TextInput accessibilityLabel="密码" secureTextEntry autoCapitalize="none" autoCorrect={false}
                autoComplete={signup ? 'new-password' : 'current-password'}
                editable={!busy} value={password} onChangeText={setPassword} style={styles.input} />
              {feedback ? <Text accessibilityLiveRegion="polite">{feedback}</Text> : null}
              <Button variant="primary" title={signup ? '创建账号' : '登录'} onPress={() => void submit()} disabled={busy} />
              <Button title={signup ? '返回登录' : '注册账号'} disabled={busy} onPress={() => {
                setSignup(!signup);
                setPassword('');
                setFeedback('');
              }} />
              {!signup && <Button title="查询删除状态" disabled={busy} onPress={() => setShowDeletionStatus(true)} />}
              {!signup && <Text>测试支持由项目维护者受理。登录后可在「数据与隐私管理」提交申请或举报。</Text>}
            </>
          )}
        </ScrollView>
      </KeyboardAvoidingView>
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  screen: { flex: 1, backgroundColor: palette.canvas },
  form: { padding: 24, gap: 12 },
  title: { color: palette.ink, fontSize: 28, fontFamily: titleFont },
  input: { borderWidth: 1, borderColor: palette.fieldBorder, backgroundColor: palette.surface, borderRadius: 14, padding: 12, fontSize: 16 },
});
