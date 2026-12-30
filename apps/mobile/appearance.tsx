import { useEffect, useRef, useState, type ReactNode } from 'react';
import {
  AccessibilityInfo, Alert, Animated, Easing, Image, Modal, Platform, Pressable, StyleSheet,
  Text as NativeText, TextInput as NativeInput, View,
  type ButtonProps, type StyleProp, type TextProps, type TextInputProps, type ViewStyle,
} from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';

export const palette = {
  canvas: '#FCFBF6',
  ink: '#253F35',
  muted: '#656D64',
  primary: '#37674F',
  sage: '#E6EFE4',
  clay: '#945132',
  clayWash: '#F8EAD9',
  skyWash: '#E5EEF1',
  skyInk: '#446879',
  divider: '#E7E7DE',
  borderLight: '#EAEAE1',
  fieldBorder: '#889B8F',
  surface: '#FFFFFF',
  surfaceTint: '#F4F7F1',
  sendDisabledBg: '#E7EDE5',
  sendDisabledInk: '#58665B',
  overlay: 'rgba(24, 50, 40, 0.33)',
};

export const titleFont = Platform.select({ ios: 'Songti SC', android: 'serif' });

export const typography = StyleSheet.create({
  pageTitle: {
    color: palette.ink,
    fontSize: 28,
    lineHeight: 40,
    fontWeight: '600',
    fontFamily: titleFont,
  },
  heroTitle: {
    color: palette.ink,
    fontSize: 28,
    lineHeight: 42,
    fontWeight: '600',
    fontFamily: titleFont,
  },
  sectionTitle: {
    color: palette.ink,
    fontSize: 19,
    lineHeight: 28,
    fontWeight: '600',
  },
  meta: {
    color: palette.muted,
    fontSize: 13,
    lineHeight: 20,
  },
});

export function PageHeader({
  title,
  leading,
  trailing,
}: {
  title: string;
  leading?: ReactNode;
  trailing?: ReactNode;
}) {
  return (
    <View style={styles.pageHeader}>
      <View style={styles.pageHeaderLeft}>
        {leading}
        <Text accessibilityRole="header" numberOfLines={1} style={typography.pageTitle}>
          {title}
        </Text>
      </View>
      {trailing ? <View style={styles.pageHeaderRight}>{trailing}</View> : null}
    </View>
  );
}

export function TabFadeView({
  activeKey,
  style,
  children,
}: {
  activeKey: string;
  style?: StyleProp<ViewStyle>;
  children: ReactNode;
}) {
  const [reduceMotion, setReduceMotion] = useState(false);
  const [opacity] = useState(() => new Animated.Value(1));
  const [translateY] = useState(() => new Animated.Value(0));
  const lastKey = useRef(activeKey);

  useEffect(() => {
    let mounted = true;
    void AccessibilityInfo.isReduceMotionEnabled()
      .then(enabled => {
        if (mounted) setReduceMotion(enabled);
      })
      .catch(() => undefined);
    const subscription = AccessibilityInfo.addEventListener('reduceMotionChanged', setReduceMotion);
    return () => {
      mounted = false;
      subscription.remove();
    };
  }, []);

  useEffect(() => {
    if (lastKey.current === activeKey) return;
    lastKey.current = activeKey;
    if (reduceMotion) {
      opacity.setValue(1);
      translateY.setValue(0);
      return;
    }
    opacity.setValue(0.65);
    translateY.setValue(6);
    const animation = Animated.parallel([
      Animated.timing(opacity, {
        toValue: 1,
        duration: 200,
        easing: Easing.out(Easing.cubic),
        useNativeDriver: true,
      }),
      Animated.timing(translateY, {
        toValue: 0,
        duration: 200,
        easing: Easing.out(Easing.cubic),
        useNativeDriver: true,
      }),
    ]);
    animation.start();
    return () => animation.stop();
  }, [activeKey, opacity, reduceMotion, translateY]);

  return (
    <Animated.View style={[styles.tabFadeContainer, style, { opacity, transform: [{ translateY }] }]}>
      {children}
    </Animated.View>
  );
}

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

export function InlineAction({
  label,
  onPress,
  disabled,
  tone = 'primary',
}: {
  label: string;
  onPress: () => void;
  disabled?: boolean;
  tone?: 'primary' | 'muted' | 'danger';
}) {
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
        styles.inlineAction,
        focused && styles.inlineFocused,
        pressed && styles.pressed,
        disabled && styles.disabled,
      ]}
    >
      <Text
        style={[
          styles.inlineLabel,
          tone === 'muted' && styles.inlineMuted,
          tone === 'danger' && styles.dangerLabel,
        ]}
      >
        {label}
      </Text>
    </Pressable>
  );
}

export function BackIcon({ color = palette.primary }: { color?: string }) {
  return (
    <View style={styles.iconBox}>
      <View style={[styles.chevronLeft, { borderColor: color }]} />
    </View>
  );
}

export function MoreIcon({ color = palette.primary }: { color?: string }) {
  return (
    <View style={styles.dotsRow}>
      <View style={[styles.dot, { backgroundColor: color }]} />
      <View style={[styles.dot, { backgroundColor: color }]} />
      <View style={[styles.dot, { backgroundColor: color }]} />
    </View>
  );
}

export function SendArrowIcon({ color = palette.surface }: { color?: string }) {
  return (
    <View style={styles.iconBox}>
      <View style={[styles.arrowHead, { borderColor: color }]} />
      <View style={[styles.arrowShaft, { backgroundColor: color }]} />
    </View>
  );
}

export function MicIcon({ color = palette.primary }: { color?: string }) {
  return (
    <View style={styles.micBox}>
      <View style={[styles.micCapsule, { borderColor: color }]} />
      <View style={[styles.micArc, { borderColor: color }]} />
      <View style={[styles.micStem, { backgroundColor: color }]} />
    </View>
  );
}

export type DetailMenuItem = {
  label: string;
  destructive?: boolean;
  disabled?: boolean;
  onPress: () => void;
};

export function DetailHeader({
  title,
  backLabel,
  onBack,
  backDisabled,
  menuItems,
  menuDisabled,
}: {
  title: string;
  backLabel: string;
  onBack: () => void;
  backDisabled?: boolean;
  menuItems?: DetailMenuItem[];
  menuDisabled?: boolean;
}) {
  const [menuOpen, setMenuOpen] = useState(false);
  const pendingAction = useRef<(() => void) | null>(null);
  const insets = useSafeAreaInsets();
  const hasMenu = Boolean(menuItems && menuItems.length > 0);

  return (
    <View style={styles.detailHeader}>
      <Pressable
        accessibilityRole="button"
        accessibilityLabel={backLabel}
        accessibilityState={{ disabled: Boolean(backDisabled) }}
        disabled={backDisabled}
        onPress={onBack}
        style={({ pressed }) => [styles.headerIconBtn, pressed && styles.pressed, backDisabled && styles.disabled]}
      >
        <BackIcon color={backDisabled ? palette.muted : palette.primary} />
      </Pressable>
      <Text accessibilityRole="header" numberOfLines={1} ellipsizeMode="tail" style={styles.headerTitle}>
        {title}
      </Text>
      {hasMenu ? (
        <Pressable
          accessibilityRole="button"
          accessibilityLabel="更多操作"
          accessibilityState={{ disabled: Boolean(menuDisabled), expanded: menuOpen }}
          disabled={menuDisabled}
          onPress={() => setMenuOpen(true)}
          style={({ pressed }) => [styles.headerIconBtn, pressed && styles.pressed, menuDisabled && styles.disabled]}
        >
          <MoreIcon color={menuDisabled ? palette.muted : palette.primary} />
        </Pressable>
      ) : (
        <View style={styles.headerSpacer} />
      )}
      {hasMenu ? (
        <Modal
          visible={menuOpen}
          transparent
          animationType="fade"
          onRequestClose={() => setMenuOpen(false)}
          onDismiss={() => {
            const next = pendingAction.current;
            pendingAction.current = null;
            next?.();
          }}
        >
          <View style={styles.menuOverlay}>
            <Pressable
              accessibilityRole="button"
              accessibilityLabel="关闭菜单"
              style={styles.menuBackdrop}
              onPress={() => setMenuOpen(false)}
            />
            <View style={[styles.menuSheet, { paddingBottom: Math.max(insets.bottom, 16) + 12 }]}>
              {menuItems?.map(item => (
                <Pressable
                  key={item.label}
                  accessibilityRole="button"
                  accessibilityState={{ disabled: Boolean(item.disabled) }}
                  disabled={item.disabled}
                  onPress={() => {
                    if (Platform.OS === 'ios') {
                      pendingAction.current = item.onPress;
                      setMenuOpen(false);
                    } else {
                      setMenuOpen(false);
                      item.onPress();
                    }
                  }}
                  style={({ pressed }) => [
                    styles.menuItem,
                    pressed && styles.pressed,
                    item.disabled && styles.disabled,
                  ]}
                >
                  <Text style={[styles.menuItemLabel, item.destructive && styles.dangerLabel]}>
                    {item.label}
                  </Text>
                </Pressable>
              ))}
              <View style={styles.menuDivider} />
              <Pressable
                accessibilityRole="button"
                onPress={() => setMenuOpen(false)}
                style={({ pressed }) => [styles.menuItem, pressed && styles.pressed]}
              >
                <Text style={styles.menuCancelLabel}>取消</Text>
              </Pressable>
            </View>
          </View>
        </Modal>
      ) : null}
    </View>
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
  pageHeader: {
    minHeight: 60,
    paddingHorizontal: 24,
    paddingTop: 14,
    paddingBottom: 10,
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'space-between',
    gap: 12,
    backgroundColor: palette.canvas,
  },
  pageHeaderLeft: {
    flex: 1,
    flexDirection: 'row',
    alignItems: 'center',
    gap: 8,
    minWidth: 0,
  },
  pageHeaderRight: {
    flexShrink: 0,
    alignItems: 'flex-end',
  },
  tabFadeContainer: { flex: 1 },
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
  inlineAction: {
    minWidth: 44,
    minHeight: 44,
    paddingHorizontal: 4,
    justifyContent: 'center',
    borderRadius: 8,
    borderWidth: 1,
    borderColor: 'transparent',
  },
  inlineFocused: { borderColor: palette.primary },
  inlineLabel: { fontSize: 14, lineHeight: 20, color: palette.primary, fontWeight: '500' },
  inlineMuted: { color: palette.muted },
  detailHeader: {
    minHeight: 56,
    paddingHorizontal: 12,
    paddingVertical: 6,
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'space-between',
    gap: 8,
    backgroundColor: palette.canvas,
  },
  headerIconBtn: {
    minWidth: 44,
    minHeight: 44,
    alignItems: 'center',
    justifyContent: 'center',
    borderRadius: 22,
  },
  headerSpacer: { width: 44, height: 44 },
  headerTitle: {
    flex: 1,
    textAlign: 'center',
    fontSize: 17,
    lineHeight: 24,
    fontWeight: '600',
    color: palette.ink,
  },
  iconBox: { width: 20, height: 20, alignItems: 'center', justifyContent: 'center' },
  chevronLeft: {
    width: 10,
    height: 10,
    borderLeftWidth: 2,
    borderBottomWidth: 2,
    transform: [{ rotate: '45deg' }, { translateX: 2 }],
  },
  dotsRow: { flexDirection: 'row', alignItems: 'center', gap: 4 },
  dot: { width: 3.5, height: 3.5, borderRadius: 2 },
  arrowHead: {
    width: 8,
    height: 8,
    borderLeftWidth: 2,
    borderTopWidth: 2,
    transform: [{ rotate: '45deg' }, { translateY: 2 }],
  },
  arrowShaft: { width: 2, height: 11, marginTop: -5, borderRadius: 1 },
  micBox: { width: 20, height: 22, alignItems: 'center', justifyContent: 'center' },
  micCapsule: { width: 7, height: 11, borderWidth: 1.7, borderRadius: 4 },
  micArc: {
    width: 13,
    height: 7,
    marginTop: -4,
    borderLeftWidth: 1.7,
    borderRightWidth: 1.7,
    borderBottomWidth: 1.7,
    borderBottomLeftRadius: 7,
    borderBottomRightRadius: 7,
  },
  micStem: { width: 1.7, height: 3.5 },
  menuOverlay: { flex: 1, justifyContent: 'flex-end', backgroundColor: palette.overlay },
  menuBackdrop: { flex: 1 },
  menuSheet: {
    backgroundColor: palette.canvas,
    borderTopLeftRadius: 24,
    borderTopRightRadius: 24,
    paddingHorizontal: 20,
    paddingTop: 12,
    paddingBottom: 28,
  },
  menuItem: { minHeight: 50, justifyContent: 'center', alignItems: 'center', borderRadius: 12 },
  menuItemLabel: { fontSize: 16, fontWeight: '500', color: palette.ink },
  menuCancelLabel: { fontSize: 16, color: palette.muted },
  menuDivider: { height: StyleSheet.hairlineWidth, backgroundColor: palette.divider, marginVertical: 8 },
});

export function confirmDiscard(discard: () => void) {
  Alert.alert('草稿未保存', '离开后将丢弃本次编辑。', [
    { text: '继续编辑', style: 'cancel' },
    { text: '丢弃草稿', style: 'destructive', onPress: discard },
  ]);
}
