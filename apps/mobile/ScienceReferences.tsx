import { View } from 'react-native';
import { Text } from './appearance';
import type { ScienceCitation } from './advisor';

export function ScienceReferences({ citations, version }: { citations?: ScienceCitation[]; version?: string }) {
  if (!citations?.length) return null;
  return (
    <View>
      <Text accessibilityRole="header">{version ? '科学依据 · ' + version : '科学依据'}</Text>
      {citations.map(citation => (
        <View key={citation.id}>
          <Text>{citation.title || citation.id}</Text>
          {citation.source ? <Text>{citation.source}</Text> : null}
          {citation.limitations ? <Text>{citation.limitations}</Text> : null}
        </View>
      ))}
    </View>
  );
}
