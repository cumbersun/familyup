import { useState } from 'react';
import { Pressable, StyleSheet, View } from 'react-native';
import { Text, palette } from './appearance';
import type { ScienceCitation } from './advisor';

export function ScienceReferences({ citations, version }: { citations?: ScienceCitation[]; version?: string }) {
  const [expanded, setExpanded] = useState(false);
  if (!citations?.length) return null;

  const summary = version
    ? `科学参考（${citations.length}）· ${version}`
    : `科学参考（${citations.length}）`;

  return (
    <View style={styles.container}>
      <Pressable
        accessibilityRole="button"
        accessibilityState={{ expanded }}
        onPress={() => setExpanded(previous => !previous)}
        style={({ pressed }) => [styles.toggle, pressed && styles.pressed]}
      >
        <Text style={styles.toggleLabel}>{summary} {expanded ? '收起' : '展开'}</Text>
      </Pressable>
      {expanded ? (
        <View style={styles.panel}>
          {citations.map(citation => (
            <View key={citation.id} style={styles.item}>
              <Text style={styles.title}>{citation.title || citation.id}</Text>
              {citation.source ? <Text style={styles.meta}>{citation.source}</Text> : null}
              {citation.limitations ? <Text style={styles.meta}>{citation.limitations}</Text> : null}
            </View>
          ))}
        </View>
      ) : null}
    </View>
  );
}

const styles = StyleSheet.create({
  container: { marginTop: 2 },
  toggle: { minHeight: 44, justifyContent: 'center', alignSelf: 'flex-start', paddingRight: 8 },
  toggleLabel: { fontSize: 14, lineHeight: 20, color: palette.primary, fontWeight: '500' },
  pressed: { opacity: 0.75 },
  panel: {
    borderLeftWidth: 2,
    borderLeftColor: palette.divider,
    paddingLeft: 12,
    paddingVertical: 4,
    gap: 8,
  },
  item: { gap: 2 },
  title: { fontSize: 14, lineHeight: 22, color: palette.ink, fontWeight: '500' },
  meta: { fontSize: 13, lineHeight: 20, color: palette.muted },
});
