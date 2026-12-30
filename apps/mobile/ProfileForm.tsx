import { Button, Text, TextInput, palette, titleFont } from './appearance';
import { useEffect, useRef, useState } from 'react';
import { BackHandler, KeyboardAvoidingView, Platform, Pressable, ScrollView, StyleSheet } from 'react-native';
import { AuthError, requestProfile, type AgeKind, type ProfileState } from './auth';

const ageChoices: { kind: AgeKind; label: string }[] = [
  { kind: 'completed_years', label: '已满周岁' },
  { kind: 'estimated_years', label: '估计年龄' },
  { kind: 'birth_month', label: '出生年月' },
];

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
  const initialKind = state.profile?.ageKind ?? 'completed_years';
  const initialAge = state.profile ? String(state.profile.reportedAgeYears ?? state.profile.ageYears) : '';
  const initialMonth = state.profile?.birthMonth ?? '';
  const [ageKind, setAgeKind] = useState<AgeKind>(initialKind);
  const [age, setAge] = useState(initialAge);
  const [birthMonth, setBirthMonth] = useState(initialMonth);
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
    const useBirthMonth = ageKind === 'birth_month';
    const ageChanged = firstProfile || ageKind !== initialKind ||
      (useBirthMonth ? birthMonth !== initialMonth : age !== initialAge);
    if (ageChanged && useBirthMonth && !/^\d{4}-(0[1-9]|1[0-2])$/.test(birthMonth)) {
      setError('请输入有效出生年月，格式为 YYYY-MM。');
      return;
    }
    if (ageChanged && !useBirthMonth && (!/^\d{1,2}$/.test(age) || Number(age) > 17)) {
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
        ageKind: ageChanged ? ageKind : undefined,
        ageYears: ageChanged && !useBirthMonth ? Number(age) : undefined,
        birthMonth: ageChanged && useBirthMonth ? birthMonth : undefined,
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
        <Text accessibilityRole="header" style={styles.heading}>儿童年龄填写方式</Text>
        {ageChoices.map(choice => (
          <Pressable key={choice.kind} accessibilityRole="radio"
            accessibilityState={{ checked: ageKind === choice.kind, disabled: busy }}
            disabled={busy} onPress={() => setAgeKind(choice.kind)} style={styles.consent}>
            <Text>{ageKind === choice.kind ? '◉' : '○'} {choice.label}</Text>
          </Pressable>
        ))}
        {ageKind === 'birth_month'
          ? <TextInput accessibilityLabel="出生年月" placeholder="YYYY-MM" maxLength={7}
              style={styles.input} value={birthMonth} editable={!busy} onChangeText={setBirthMonth} />
          : <TextInput accessibilityLabel="儿童年龄" inputMode="numeric" maxLength={2}
              style={styles.input} value={age} editable={!busy} onChangeText={setAge} />}
        {ageKind === 'estimated_years' && <Text>估计年龄可用于记录。顾问提供低风险通用指导及安全响应。</Text>}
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
