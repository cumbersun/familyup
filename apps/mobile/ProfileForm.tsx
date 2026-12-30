import { Ionicons } from '@expo/vector-icons';
import { Button, DetailHeader, Text, TextInput, palette, typography } from './appearance';
import { useEffect, useRef, useState } from 'react';
import { BackHandler, KeyboardAvoidingView, Platform, Pressable, ScrollView, StyleSheet, View } from 'react-native';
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
  const initialChildNickname = state.profile?.childNickname ?? '';
  const initialParentName = state.profile?.parentName ?? '';
  const initialParentRelation = state.profile?.parentRelation ?? '';
  const initialBackground = state.profile?.background ?? '';
  const hasOptionalData = Boolean(
    initialChildNickname.trim() || initialParentName.trim() || initialParentRelation.trim() || initialBackground.trim(),
  );

  const [ageKind, setAgeKind] = useState<AgeKind>(initialKind);
  const [age, setAge] = useState(initialAge);
  const [birthMonth, setBirthMonth] = useState(initialMonth);
  const [childNickname, setChildNickname] = useState(initialChildNickname);
  const [parentName, setParentName] = useState(initialParentName);
  const [parentRelation, setParentRelation] = useState(initialParentRelation);
  const [background, setBackground] = useState(initialBackground);
  const [optionalExpanded, setOptionalExpanded] = useState(hasOptionalData);
  const [consent, setConsent] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const pending = useRef<AbortController | null>(null);
  const needsConsent = !state.consentGranted;
  const firstProfile = state.profile === null;
  const isSetup = firstProfile || needsConsent;

  useEffect(() => () => pending.current?.abort(), []);
  useEffect(() => {
    if (isSetup) return;
    const subscription = BackHandler.addEventListener('hardwareBackPress', () => {
      if (!pending.current && !exitDisabled) onExit();
      return true;
    });
    return () => subscription.remove();
  }, [isSetup, exitDisabled, onExit]);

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
        childNickname: childNickname.trim(),
        parentName: parentName.trim(),
        parentRelation: parentRelation.trim(),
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
      {!isSetup ? (
        <DetailHeader
          title="家庭资料"
          backLabel={exitLabel}
          onBack={onExit}
          backDisabled={busy || exitDisabled}
        />
      ) : null}
      <ScrollView contentContainerStyle={styles.form} keyboardShouldPersistTaps="handled">
        {isSetup ? (
          <Text accessibilityRole="header" style={typography.pageTitle}>{firstProfile ? '首次设置' : '授权与资料设置'}</Text>
        ) : (
          <Text accessibilityRole="header" style={styles.questionTitle}>孩子多大了？</Text>
        )}

        {needsConsent ? (
          <View style={styles.sectionBlock}>
            <Text accessibilityRole="header" style={typography.sectionTitle}>资料授权</Text>
            <Text style={styles.hintText}>
              儿童年龄用于判断指导的适用范围。你可以补充家庭背景，供后续提供适龄指导。当前为开发测试，请仅填写虚构资料。
            </Text>
            <Pressable
              accessibilityRole="checkbox"
              accessibilityState={{ checked: consent, disabled: busy }}
              disabled={busy}
              onPress={() => setConsent(!consent)}
              style={({ pressed }) => [styles.choiceRow, pressed && styles.pressed]}
            >
              <Ionicons
                name={consent ? 'checkbox' : 'square-outline'}
                size={22}
                color={consent ? palette.primary : palette.muted}
              />
              <Text style={styles.choiceLabel}>我同意按上述用途使用这些资料</Text>
            </Pressable>
          </View>
        ) : null}

        <View style={styles.sectionBlock}>
          <Text style={styles.fieldLabel}>年龄口径（必填）</Text>
          <View style={styles.choiceGroup}>
            {ageChoices.map(choice => {
              const selected = ageKind === choice.kind;
              return (
                <Pressable
                  key={choice.kind}
                  accessibilityRole="radio"
                  accessibilityState={{ checked: selected, disabled: busy }}
                  disabled={busy}
                  onPress={() => setAgeKind(choice.kind)}
                  style={({ pressed }) => [
                    styles.choicePill,
                    selected && styles.choicePillSelected,
                    pressed && styles.pressed,
                  ]}
                >
                  <Text style={[styles.choicePillText, selected && styles.choicePillTextSelected]}>
                    {choice.label}
                  </Text>
                </Pressable>
              );
            })}
          </View>
          {ageKind === 'birth_month' ? (
            <TextInput
              accessibilityLabel="出生年月"
              placeholder="YYYY-MM"
              maxLength={7}
              style={styles.input}
              value={birthMonth}
              editable={!busy}
              onChangeText={setBirthMonth}
            />
          ) : (
            <TextInput
              accessibilityLabel="儿童年龄"
              placeholder="请输入 0–17 岁整数"
              inputMode="numeric"
              maxLength={2}
              style={styles.input}
              value={age}
              editable={!busy}
              onChangeText={setAge}
            />
          )}
          {ageKind === 'estimated_years' ? (
            <Text style={typography.meta}>估计年龄可用于记录。顾问提供低风险通用指导及安全响应。</Text>
          ) : null}
        </View>

        <View style={styles.optionalBlock}>
          <Pressable
            accessibilityRole="button"
            accessibilityState={{ expanded: optionalExpanded }}
            onPress={() => setOptionalExpanded(previous => !previous)}
            style={({ pressed }) => [styles.collapseToggle, pressed && styles.pressed]}
          >
            <Ionicons
              name={optionalExpanded ? 'caret-down' : 'caret-forward'}
              size={14}
              color={palette.primary}
            />
            <Text style={styles.collapseLabel}>补充家庭资料（选填）</Text>
          </Pressable>

          {optionalExpanded ? (
            <View style={styles.optionalFields}>
              <View style={styles.fieldGroup}>
                <Text style={styles.fieldLabel}>孩子的昵称</Text>
                <TextInput
                  accessibilityLabel="孩子的昵称"
                  placeholder="例如：小满（不必填真实姓名）"
                  maxLength={60}
                  style={styles.input}
                  value={childNickname}
                  editable={!busy}
                  onChangeText={setChildNickname}
                />
              </View>

              <View style={styles.fieldGroup}>
                <Text style={styles.fieldLabel}>怎么称呼你</Text>
                <TextInput
                  accessibilityLabel="怎么称呼你"
                  placeholder="例如：小满妈妈"
                  maxLength={60}
                  style={styles.input}
                  value={parentName}
                  editable={!busy}
                  onChangeText={setParentName}
                />
              </View>

              <View style={styles.fieldGroup}>
                <Text style={styles.fieldLabel}>与孩子的关系</Text>
                <TextInput
                  accessibilityLabel="与孩子的关系"
                  placeholder="例如：妈妈、爸爸、外婆"
                  maxLength={40}
                  style={styles.input}
                  value={parentRelation}
                  editable={!busy}
                  onChangeText={setParentRelation}
                />
              </View>

              <View style={styles.fieldGroup}>
                <Text style={styles.fieldLabel}>家庭背景</Text>
                <TextInput
                  accessibilityLabel="家庭背景"
                  placeholder="例如：平时由爸爸妈妈一起照顾"
                  multiline
                  maxLength={1000}
                  style={[styles.input, styles.background]}
                  value={background}
                  editable={!busy}
                  onChangeText={setBackground}
                />
              </View>
            </View>
          ) : null}
        </View>

        {error ? <Text accessibilityLiveRegion="polite" style={styles.errorText}>{error}</Text> : null}
        {exitFailed ? <Text accessibilityLiveRegion="polite" style={styles.errorText}>退出失败，请检查网络后重试。</Text> : null}

        <View style={styles.actions}>
          <Button
            variant="primary"
            title={isSetup ? '保存并进入' : '保存资料'}
            onPress={() => void save()}
            disabled={busy || exitDisabled}
          />
          {isSetup ? (
            <Button title={exitLabel} onPress={onExit} disabled={busy || exitDisabled} />
          ) : null}
        </View>
      </ScrollView>
    </KeyboardAvoidingView>
  );
}

const styles = StyleSheet.create({
  screen: { flex: 1, backgroundColor: palette.canvas },
  form: { paddingHorizontal: 24, paddingTop: 12, paddingBottom: 32, gap: 18 },
  questionTitle: { color: palette.ink, fontSize: 22, lineHeight: 32, fontWeight: '600' },
  sectionBlock: { gap: 10 },
  hintText: { fontSize: 15, lineHeight: 24, color: palette.muted },
  choiceRow: { flexDirection: 'row', alignItems: 'center', gap: 10, minHeight: 44 },
  choiceLabel: { flex: 1, fontSize: 15, lineHeight: 22, color: palette.ink },
  choiceGroup: { flexDirection: 'row', flexWrap: 'wrap', gap: 8 },
  choicePill: {
    minHeight: 44,
    paddingHorizontal: 14,
    borderRadius: 14,
    borderWidth: 1,
    borderColor: palette.divider,
    backgroundColor: palette.surface,
    justifyContent: 'center',
  },
  choicePillSelected: {
    borderColor: palette.primary,
    backgroundColor: palette.sage,
  },
  choicePillText: { fontSize: 14, lineHeight: 20, color: palette.muted },
  choicePillTextSelected: { color: palette.primary, fontWeight: '600' },
  fieldGroup: { gap: 6 },
  fieldLabel: { fontSize: 14, lineHeight: 20, color: palette.muted },
  input: {
    borderWidth: 1,
    borderColor: palette.divider,
    backgroundColor: palette.surface,
    borderRadius: 14,
    paddingHorizontal: 14,
    paddingVertical: 12,
    fontSize: 16,
    lineHeight: 24,
  },
  background: { minHeight: 96, textAlignVertical: 'top' },
  optionalBlock: { gap: 10 },
  collapseToggle: {
    minHeight: 44,
    flexDirection: 'row',
    alignItems: 'center',
    gap: 8,
    alignSelf: 'flex-start',
  },
  collapseLabel: { fontSize: 15, lineHeight: 22, color: palette.primary, fontWeight: '500' },
  optionalFields: { gap: 14 },
  errorText: { fontSize: 14, lineHeight: 22, color: palette.clay },
  actions: { gap: 10, marginTop: 4 },
  pressed: { opacity: 0.78 },
});
