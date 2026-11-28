import { Colors } from '@/constants/colors';
import { useAuth } from '@/contexts/AuthContext';
import { useShareApi } from '@/features/api/useApiClients';
import { emitRoutineChanged } from '@/features/routines/routineEvents';
import { INVALID_SHARE_MESSAGE, shareErrorMessage } from '@/features/sharing/shareErrorMessage';
import { ApiError, type SharedRoutinePreview } from '@timeapp/api-client';
import { useLocalSearchParams, useRouter } from 'expo-router';
import { useCallback, useEffect, useState } from 'react';
import { ActivityIndicator, Alert, Pressable, ScrollView, StyleSheet, Text, View } from 'react-native';

function formatDuration(sec: number): string {
  const m = Math.floor(sec / 60);
  const s = sec % 60;
  if (m === 0) return `${s}秒`;
  return s === 0 ? `${m}分` : `${m}分${s}秒`;
}

type LoadState =
  | { status: 'loading' }
  | { status: 'ready'; preview: SharedRoutinePreview }
  | { status: 'invalid' }
  | { status: 'error' };

export default function SharePreviewScreen() {
  const { signOut } = useAuth();
  const { token } = useLocalSearchParams<{ token: string }>();
  const router = useRouter();
  const api = useShareApi();

  const [state, setState] = useState<LoadState>({ status: 'loading' });
  const [importing, setImporting] = useState(false);
  const [importError, setImportError] = useState<string | null>(null);

  const close = () => router.replace('/(app)/routines');

  const load = useCallback(() => {
    setState({ status: 'loading' });
    api
      .preview(token)
      .then((preview) => setState({ status: 'ready', preview }))
      .catch((e) => {
        if (e instanceof ApiError && e.status === 401) {
          signOut();
        } else if (e instanceof ApiError && e.status === 404) {
          setState({ status: 'invalid' });
        } else {
          setState({ status: 'error' });
        }
      });
  }, [token]);

  useEffect(load, [load]);

  const handleImport = async () => {
    if (state.status !== 'ready') return;
    const { preview } = state;
    setImporting(true);
    setImportError(null);
    try {
      await api.importRoutine(token);
      emitRoutineChanged();
      Alert.alert('取り込みました', `「${preview.name}」をマイルーティンに追加しました`, [
        { text: 'OK', onPress: close },
      ]);
    } catch (e) {
      if (e instanceof ApiError && e.status === 401) {
        signOut();
      } else if (e instanceof ApiError && e.status === 404) {
        // プレビュー後に作成者が停止した場合
        setState({ status: 'invalid' });
      } else {
        setImportError(shareErrorMessage(e));
      }
    } finally {
      setImporting(false);
    }
  };

  if (state.status === 'loading') {
    return (
      <View style={styles.center}>
        <ActivityIndicator color={Colors.orange} size="large" />
      </View>
    );
  }

  if (state.status === 'invalid' || state.status === 'error') {
    return (
      <View style={styles.center}>
        <Text style={styles.message}>
          {state.status === 'invalid' ? INVALID_SHARE_MESSAGE : '取得できませんでした'}
        </Text>
        {state.status === 'error' && (
          <Pressable style={styles.secondaryBtn} onPress={load}>
            <Text style={styles.secondaryText}>再試行</Text>
          </Pressable>
        )}
        <Pressable style={styles.secondaryBtn} onPress={close}>
          <Text style={styles.secondaryText}>閉じる</Text>
        </Pressable>
      </View>
    );
  }

  const { preview } = state;
  const total = preview.items.reduce((sum, item) => sum + item.durationSec, 0);

  return (
    <View style={styles.container}>
      <ScrollView contentContainerStyle={styles.content}>
        <Text style={styles.name}>{preview.name}</Text>
        <Text style={styles.meta}>
          {preview.items.length}種目　{formatDuration(total)}
        </Text>

        <View style={styles.list}>
          {preview.items.map((item, index) => (
            <View key={index} style={styles.item}>
              <Text style={styles.itemTitle}>{item.title}</Text>
              <Text style={styles.itemDuration}>{formatDuration(item.durationSec)}</Text>
            </View>
          ))}
        </View>
      </ScrollView>

      <View style={styles.footer}>
        {importError && <Text style={styles.error}>{importError}</Text>}
        <Pressable
          style={({ pressed }) => [styles.primaryBtn, (pressed || importing) && styles.pressed]}
          onPress={handleImport}
          disabled={importing}
        >
          <Text style={styles.primaryText}>取り込む</Text>
        </Pressable>
        <Pressable style={styles.secondaryBtn} onPress={close} disabled={importing}>
          <Text style={styles.secondaryText}>閉じる</Text>
        </Pressable>
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  container: { flex: 1, backgroundColor: Colors.bg },
  center: { flex: 1, justifyContent: 'center', alignItems: 'center', backgroundColor: Colors.bg, gap: 12, padding: 24 },
  content: { padding: 24, gap: 8 },
  name: { fontSize: 22, fontWeight: '700', color: Colors.text },
  meta: { fontSize: 14, color: Colors.textSub },
  list: { marginTop: 16, gap: 8 },
  item: {
    flexDirection: 'row',
    justifyContent: 'space-between',
    backgroundColor: Colors.card,
    borderRadius: 12,
    borderWidth: 1,
    borderColor: Colors.cardBorder,
    padding: 14,
  },
  itemTitle: { color: Colors.text, fontSize: 15, flexShrink: 1 },
  itemDuration: { color: Colors.textSub, fontSize: 14 },
  footer: { padding: 24, gap: 12 },
  error: { color: Colors.red, fontSize: 14, textAlign: 'center' },
  message: { color: Colors.textSub, fontSize: 16, textAlign: 'center' },
  primaryBtn: { backgroundColor: Colors.orange, borderRadius: 12, paddingVertical: 14, alignItems: 'center' },
  primaryText: { color: Colors.text, fontSize: 16, fontWeight: '700' },
  secondaryBtn: {
    paddingHorizontal: 24,
    paddingVertical: 12,
    borderRadius: 12,
    borderWidth: 1,
    borderColor: Colors.cardBorder,
    backgroundColor: Colors.card,
    alignItems: 'center',
  },
  secondaryText: { color: Colors.orange, fontSize: 15, fontWeight: '600' },
  pressed: { opacity: 0.6 },
});
