import { Colors } from '@/constants/colors';
import { useAuth } from '@/contexts/AuthContext';
import { useShareApi } from '@/features/api/useApiClients';
import { buildShareMessage } from '@/features/sharing/buildShareMessage';
import { shareErrorMessage } from '@/features/sharing/shareErrorMessage';
import { ApiError } from '@timeapp/api-client';
import * as Linking from 'expo-linking';
import { useLocalSearchParams } from 'expo-router';
import { useCallback, useEffect, useState } from 'react';
import { ActivityIndicator, Alert, Pressable, Share, StyleSheet, Text, View } from 'react-native';

export default function ShareScreen() {
  const { signOut } = useAuth();
  const { id, name } = useLocalSearchParams<{ id: string; name?: string }>();
  const api = useShareApi();

  // null は取得中
  const [token, setToken] = useState<string | null | undefined>(undefined);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  // 401 は既存の画面と同じくサインアウトし、それ以外は失敗を表示する
  const handleError = useCallback(
    (e: unknown) => {
      if (e instanceof ApiError && e.status === 401) {
        signOut();
        return;
      }
      setError(shareErrorMessage(e));
    },
    [signOut],
  );

  useEffect(() => {
    api
      .getState(id)
      .then((state) => setToken(state.shared ? state.token : null))
      .catch((e) => {
        setToken(null);
        handleError(e);
      });
  }, [id]);

  const handleShare = async () => {
    setBusy(true);
    setError(null);
    try {
      let current = token;
      if (!current) {
        current = (await api.issue(id)).token;
        setToken(current);
      }
      const { message, url } = buildShareMessage(name ?? 'ルーティン', Linking.createURL(`share/${current}`));
      await Share.share({ message, url });
    } catch (e) {
      handleError(e);
    } finally {
      setBusy(false);
    }
  };

  const handleRevoke = () => {
    Alert.alert('共有を停止', 'このリンクを開いても、取り込めなくなります。停止しますか？', [
      { text: 'キャンセル', style: 'cancel' },
      {
        text: '共有を停止',
        style: 'destructive',
        onPress: async () => {
          setBusy(true);
          setError(null);
          try {
            await api.revoke(id);
            setToken(null);
          } catch (e) {
            handleError(e);
          } finally {
            setBusy(false);
          }
        },
      },
    ]);
  };

  if (token === undefined) {
    return (
      <View style={styles.center}>
        <ActivityIndicator color={Colors.orange} size="large" />
      </View>
    );
  }

  const shared = token !== null;

  return (
    <View style={styles.container}>
      <Text style={styles.routineName} numberOfLines={2}>
        {name}
      </Text>
      {shared ? (
        <View style={styles.badge}>
          <Text style={styles.badgeText}>共有中</Text>
        </View>
      ) : (
        <Text style={styles.sub}>リンクを送ると、受け取った人が自分のルーティンとして取り込めます</Text>
      )}

      {error && <Text style={styles.error}>{error}</Text>}

      <Pressable
        style={({ pressed }) => [styles.primaryBtn, (pressed || busy) && styles.pressed]}
        onPress={handleShare}
        disabled={busy}
      >
        <Text style={styles.primaryText}>リンクを共有</Text>
      </Pressable>

      {shared && (
        <Pressable
          style={({ pressed }) => [styles.dangerBtn, (pressed || busy) && styles.pressed]}
          onPress={handleRevoke}
          disabled={busy}
        >
          <Text style={styles.dangerText}>共有を停止</Text>
        </Pressable>
      )}
    </View>
  );
}

const styles = StyleSheet.create({
  container: { flex: 1, backgroundColor: Colors.bg, padding: 24, gap: 16 },
  center: { flex: 1, justifyContent: 'center', alignItems: 'center', backgroundColor: Colors.bg },
  routineName: { fontSize: 20, fontWeight: '700', color: Colors.text },
  sub: { fontSize: 14, color: Colors.textSub, lineHeight: 20 },
  badge: {
    alignSelf: 'flex-start',
    paddingHorizontal: 12,
    paddingVertical: 4,
    borderRadius: 12,
    borderWidth: 1,
    borderColor: Colors.green,
  },
  badgeText: { color: Colors.green, fontSize: 13, fontWeight: '700' },
  error: { color: Colors.red, fontSize: 14 },
  primaryBtn: { backgroundColor: Colors.orange, borderRadius: 12, paddingVertical: 14, alignItems: 'center' },
  primaryText: { color: Colors.text, fontSize: 16, fontWeight: '700' },
  dangerBtn: {
    borderRadius: 12,
    paddingVertical: 14,
    alignItems: 'center',
    borderWidth: 1,
    borderColor: Colors.red,
  },
  dangerText: { color: Colors.red, fontSize: 16, fontWeight: '600' },
  pressed: { opacity: 0.6 },
});
