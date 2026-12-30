import { useState } from 'react';
import {
  Alert, Image, Platform, Pressable, StyleSheet, Text as NativeText, TextInput as NativeInput,
  type ButtonProps, type TextProps, type TextInputProps,
} from 'react-native';

export const palette = {
  canvas: '#FCFBF6',
  ink: '#253F35',
  muted: '#656D64',
  primary: '#37674F',
  sage: '#E6EFE4',
  clay: '#945132',
  divider: '#E7E7DE',
  fieldBorder: '#889B8F',
  surface: '#FFFFFF',
};

export const titleFont = Platform.select({ ios: 'Songti SC', android: 'serif' });

export function Text({ style, ...props }: TextProps) {
  return <NativeText {...props} style={[styles.body, style]} />;
}

type ActionProps = Pick<ButtonProps, 'title' | 'onPress' | 'disabled'> & {
  variant?: 'primary' | 'secondary' | 'danger';
};

export function Button({ title, onPress, disabled, variant = 'secondary' }: ActionProps) {
  const [focused, setFocused] = useState(false);
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityState={{ disabled: Boolean(disabled) }}
      disabled={disabled}
      onPress={onPress}
      onFocus={() => setFocused(true)}
      onBlur={() => setFocused(false)}
      style={({ pressed }) => [
        styles.button,
        variant === 'primary' && styles.primary,
        focused && styles.focused,
        pressed && styles.pressed,
        disabled && styles.disabled,
      ]}
    >
      <Text style={[
        styles.buttonLabel,
        variant === 'primary' && styles.primaryLabel,
        variant === 'danger' && styles.dangerLabel,
      ]}>{title}</Text>
    </Pressable>
  );
}

export function TextInput({ style, multiline, onFocus, onBlur, ...props }: TextInputProps) {
  const [focused, setFocused] = useState(false);
  return (
    <NativeInput
      placeholderTextColor={palette.muted}
      {...props}
      multiline={multiline}
      onFocus={event => { setFocused(true); onFocus?.(event); }}
      onBlur={event => { setFocused(false); onBlur?.(event); }}
      style={[styles.input, multiline && styles.multiline, style, focused && styles.focused]}
    />
  );
}

export function Landscape() {
  return <Image accessible={false} source={require('./assets/hills.webp')} style={styles.landscape} resizeMode="cover" />;
}

const styles = StyleSheet.create({
  body: { color: palette.ink, fontSize: 16, lineHeight: 26 },
  button: {
    minHeight: 44, paddingHorizontal: 14, paddingVertical: 8, justifyContent: 'center',
    borderRadius: 14, backgroundColor: palette.sage, borderWidth: 1, borderColor: 'transparent',
  },
  buttonLabel: { textAlign: 'center', fontWeight: '600' },
  primary: { backgroundColor: palette.primary },
  primaryLabel: { color: palette.surface },
  dangerLabel: { color: palette.clay },
  pressed: { opacity: 0.78 },
  focused: { borderColor: palette.primary },
  disabled: { opacity: 0.55 },
  input: { color: palette.ink, fontSize: 16, minHeight: 44, borderWidth: 1, borderRadius: 14 },
  multiline: { textAlignVertical: 'top' },
  landscape: { width: '100%', height: 112, borderRadius: 22, backgroundColor: palette.sage },
});

export function confirmDiscard(discard: () => void) {
  Alert.alert('草稿未保存', '离开后将丢弃本次编辑。', [
    { text: '继续编辑', style: 'cancel' },
    { text: '丢弃草稿', style: 'destructive', onPress: discard },
  ]);
}
