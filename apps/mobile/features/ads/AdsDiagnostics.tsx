import { Colors } from '@/constants/colors';
import { StyleSheet, Text, View } from 'react-native';
import { useAds } from './AdsProvider';

// 本番ビルドで広告が出ない原因を実機で確認するための一時的な診断表示。原因が分かったら削除する
export function AdsDiagnostics() {
  const { state, bannerFailure } = useAds();

  if (state.status === 'disabled' && state.reason === 'no-provider') return null;

  const summary =
    state.status === 'initializing'
      ? '広告: 初期化中'
      : state.status === 'ready'
        ? '広告: 有効'
        : `広告: 無効（${state.reason}）`;

  return (
    <View style={styles.container}>
      <Text style={styles.text}>{summary}</Text>
      {state.status === 'disabled' && state.detail ? <Text style={styles.text}>{state.detail}</Text> : null}
      {bannerFailure ? <Text style={styles.text}>{`バナー読み込み失敗: ${bannerFailure}`}</Text> : null}
    </View>
  );
}

const styles = StyleSheet.create({
  container: {
    marginTop: 16,
  },
  text: {
    color: Colors.text,
    fontSize: 12,
    opacity: 0.6,
  },
});
