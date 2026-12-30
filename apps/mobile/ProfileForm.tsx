import { Button, Text, TextInput, palette, titleFont } from './appearance';
import { useEffect, useRef, useState } from 'react';
import { BackHandler, KeyboardAvoidingView, Platform, Pressable, ScrollView, StyleSheet } from 'react-native';
import { AuthError, requestProfile, type ProfileState } from './auth';

type Props = {
  token: string;
  state: ProfileState;
  onSaved: (state: ProfileState) => void;
  onExpired: () => void;
  onPolicyChanged: () => void;
  onExit: () => void;
  exitLabel: string;
  exitDisabled: boolean;
  exitFailed: boolean;
};

export function ProfileForm({
  token, state, onSaved, onExpired, onPolicyChanged, onExit, exitLabel, exitDisabled, exitFailed,
}: Props) {
  const [age, setAge] = useState(state.profile ? String(state.profile.ageYears) : '');
  const [background, setBackground] = useState(state.profile?.background ?? '');
  const [consent, setConsent] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const pending = useRef<AbortController | null>(null);
  const needsConsent = !state.consentGranted;
  const firstProfile = state.profile === null;

  useEffect(() => () => pending.current?.abort(), []);
  useEffect(() => {
    if (firstProfile) return;
    const subscription = BackHandler.addEventListener('hardwareBackPress', () => {
      if (!pending.current && !exitDisabled) onExit();
      return true;
    });
    return () => subscription.remove();
  }, [firstProfile, exitDisabled, onExit]);

  async function save() {
    if (pending.current) return;
    if (needsConsent && !consent) {
      setError('请先阅读并确认资料授权。');
      return;
    }
    const ageChanged = firstProfile || age !== String(state.profile?.ageYears);
    if (ageChanged && (!/^\d{1,2}$/.test(age) || Number(age) > 17)) {
      setError('请输入 0–17 岁的整数年龄。');
      return;
    }

    const controller = new AbortController();
    pending.current = controller;
    setBusy(true);
    setError('');
    let timedOut = false;
    const timeout = setTimeout(() => {
      timedOut = true;
      controller.abort();
    }, 8000);
    try {
      const updated = await requestProfile(token, controller.signal, {
        ageYears: ageChanged ? Number(age) : undefined,
        background,
        consentVersion: needsConsent ? state.policyVersion : undefined,
      });
      if (!controller.signal.aborted) onSaved(updated);
    } catch (failure) {
      if (timedOut) {
        setError('保存超时，请重试。');
      } else if (!controller.signal.aborted) {
        if (failure instanceof AuthError && failure.status === 401) {
          onExpired();
        } else if (failure instanceof AuthError && [403, 409].includes(failure.status)) {
          onPolicyChanged();
        } else {
          setError('保存失败，请检查网络和输入后重试。');
        }
      }
    } finally {
      clearTimeout(timeout);
      pending.current = null;
      if (!controller.signal.aborted || timedOut) setBusy(false);
    }
  }

  return (
    <KeyboardAvoidingView behavior={Platform.OS === 'ios' ? 'padding' : undefined} style={styles.screen}>
      <ScrollView contentContainerStyle={styles.form} keyboardShouldPersistTaps="handled">
        <Text accessibilityRole="header" style={styles.title}>{firstProfile ? '首次设置' : '编辑家庭资料'}</Text>
        {needsConsent && (
          <>
            <Text accessibilityRole="header" style={styles.heading}>资料授权</Text>
            <Text>儿童年龄用于判断指导的适用范围。你可以补充家庭背景，供后续提供适龄指导。当前为开发测试，请仅填写虚构资料。</Text>
            <Pressable
              accessibilityRole="checkbox"
              accessibilityState={{ checked: consent, disabled: busy }}
              disabled={busy}
              onPress={() => setConsent(!consent)}
              style={styles.consent}
            >
              <Text>{consent ? '☑' : '☐'} 我同意按上述用途使用这些资料</Text>
            </Pressable>
          </>
        )}
        <Text>儿童年龄（周岁）</Text>
        <TextInput accessibilityLabel="儿童年龄" inputMode="numeric" maxLength={3}
          style={styles.input} value={age} editable={!busy} onChangeText={setAge} />
        <Text>家庭背景（选填）</Text>
        <TextInput accessibilityLabel="家庭背景" multiline maxLength={1000} style={[styles.input, styles.background]}
          value={background} editable={!busy} onChangeText={setBackground} />
        {error ? <Text accessibilityLiveRegion="polite">{error}</Text> : null}
        {exitFailed && <Text accessibilityLiveRegion="polite">退出失败，请检查网络后重试。</Text>}
        <Button variant="primary" title={firstProfile ? '保存并进入' : '保存资料'} onPress={() => void save()} disabled={busy || exitDisabled} />
        <Button title={exitLabel} onPress={onExit} disabled={busy || exitDisabled} />
      </ScrollView>
    </KeyboardAvoidingView>
  );
}

const styles = StyleSheet.create({
  screen: { flex: 1 },
  form: { padding: 24, gap: 12 },
  title: { color: palette.ink, fontSize: 28, fontFamily: titleFont },
  heading: { color: palette.ink, fontSize: 20, fontWeight: '600' },
  consent: { minHeight: 48, justifyContent: 'center' },
  input: { borderWidth: 1, borderColor: palette.fieldBorder, backgroundColor: palette.surface, borderRadius: 14, padding: 12, fontSize: 16 },
  background: { minHeight: 90, textAlignVertical: 'top' },
});
