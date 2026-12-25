import { AuthProvider, useAuth } from '@/contexts/AuthContext';
import { consumePendingShareToken, setPendingShareToken } from '@/features/sharing/pendingShareStore';
import { Slot, useGlobalSearchParams, useRouter, useSegments } from 'expo-router';
import { useEffect } from 'react';
import { StatusBar } from 'expo-status-bar';
import { GestureHandlerRootView } from 'react-native-gesture-handler';

function Guard() {
  const { token, isLoading } = useAuth();
  const segments = useSegments();
  const { token: shareToken } = useGlobalSearchParams<{ token?: string }>();
  const router = useRouter();

  // 共有リンク（quickfit://share/{token}）で開かれたプレビュー画面
  const [first, second] = segments as string[];
  const inSharePreview = first === '(app)' && second === 'share';

  useEffect(() => {
    if (isLoading) return;
    const inAuthGroup = segments[0] === 'sign-in' || segments[0] === 'forgot-password' || segments[0] === 'auth';
    if (!token && !inAuthGroup) {
      // 未ログインで共有リンクを開いた場合は、ログイン後に戻れるようトークンを保存する
      if (inSharePreview && shareToken) setPendingShareToken(shareToken);
      router.replace('/sign-in');
    } else if (token && inAuthGroup) {
      const pending = consumePendingShareToken();
      router.replace(pending ? `/(app)/share/${pending}` : '/(app)/routines');
    }
  }, [token, isLoading, segments]);

  // 未ログインのうちは、認証後の画面（広告の同意ダイアログなど）を出さない
  if (!token && inSharePreview) return null;

  return <Slot />;
}

export default function RootLayout() {
  return (
    <GestureHandlerRootView style={{ flex: 1 }}>
      <AuthProvider>
        <StatusBar style="light" />
        <Guard />
      </AuthProvider>
    </GestureHandlerRootView>
  );
}
