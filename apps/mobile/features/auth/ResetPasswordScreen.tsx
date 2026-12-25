import { Colors } from '@/constants/colors';
import { ApiError, authApiClient } from '@timeapp/api-client';
import * as Linking from 'expo-linking';
import { useRouter } from 'expo-router';
import { useMemo, useRef, useState } from 'react';
import { ActivityIndicator, KeyboardAvoidingView, Platform, Pressable, Text, TextInput, View } from 'react-native';
import { authFormStyles as styles } from './authFormStyles';
import { parseRecoveryUrl } from './recoveryLink';
import { GENERIC_SERVER_ERROR_MESSAGE } from './signInErrorMessage';

const API_BASE_URL = process.env.EXPO_PUBLIC_API_BASE_URL ?? '';

const INVALID_LINK_MESSAGE = 'このリンクは無効か、期限が切れています';
const WEAK_PASSWORD_MESSAGE = 'パスワードが要件を満たしていません。別のパスワードをお試しください';

// 再設定トークンはこの画面の状態にだけ保持する。サインイン状態や端末には保存しない
export function ResetPasswordScreen() {
  const router = useRouter();
  const url = Linking.useLinkingURL();
  const link = useMemo(() => parseRecoveryUrl(url), [url]);

  const [password, setPassword] = useState('');
  const [confirm, setConfirm] = useState('');
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);
  const [done, setDone] = useState(false);
  const [tokenRejected, setTokenRejected] = useState(false);
  const inFlight = useRef(false);

  const requestAgain = () => router.replace('/forgot-password');

  if (done) {
    return (
      <View style={styles.container}>
        <View style={styles.inner}>
          <Text style={styles.title}>パスワードを更新しました</Text>
          <Text style={styles.message}>新しいパスワードでサインインしてください。</Text>
          <Pressable
            style={({ pressed }) => [styles.button, pressed && styles.buttonPressed]}
            onPress={() => router.replace('/sign-in')}
          >
            <Text style={styles.buttonText}>サインインへ</Text>
          </Pressable>
        </View>
      </View>
    );
  }

  if (link.kind !== 'token' || tokenRejected) {
    return (
      <View style={styles.container}>
        <View style={styles.inner}>
          <Text style={styles.title}>{INVALID_LINK_MESSAGE}</Text>
          <Pressable
            style={({ pressed }) => [styles.button, pressed && styles.buttonPressed]}
            onPress={requestAgain}
          >
            <Text style={styles.buttonText}>再設定メールをもう一度送る</Text>
          </Pressable>
        </View>
      </View>
    );
  }

  const handleSubmit = async () => {
    if (inFlight.current) return;
    if (!password) {
      setError('パスワードを入力してください');
      return;
    }
    if (password !== confirm) {
      setError('パスワードが一致しません');
      return;
    }
    inFlight.current = true;
    setError('');
    setLoading(true);
    try {
      await authApiClient({ baseUrl: API_BASE_URL, getToken: () => null }).resetPassword({
        recoveryToken: link.accessToken,
        password,
      });
      setPassword('');
      setConfirm('');
      setDone(true);
    } catch (e) {
      if (e instanceof ApiError && e.status === 401) {
        setTokenRejected(true);
      } else if (e instanceof ApiError && e.status === 400) {
        setError(WEAK_PASSWORD_MESSAGE);
      } else {
        setError(GENERIC_SERVER_ERROR_MESSAGE);
      }
    } finally {
      inFlight.current = false;
      setLoading(false);
    }
  };

  return (
    <KeyboardAvoidingView style={styles.container} behavior={Platform.OS === 'ios' ? 'padding' : 'height'}>
      <View style={styles.inner}>
        <Text style={styles.title}>新しいパスワードを設定</Text>
        <View style={styles.form}>
          <TextInput
            style={styles.input}
            placeholder="新しいパスワード"
            placeholderTextColor={Colors.textMuted}
            value={password}
            onChangeText={setPassword}
            secureTextEntry
            returnKeyType="next"
          />
          <TextInput
            style={styles.input}
            placeholder="新しいパスワード（確認）"
            placeholderTextColor={Colors.textMuted}
            value={confirm}
            onChangeText={setConfirm}
            secureTextEntry
            returnKeyType="done"
            onSubmitEditing={handleSubmit}
          />
          {error ? <Text style={styles.error}>{error}</Text> : null}
          <Pressable
            style={({ pressed }) => [styles.button, pressed && styles.buttonPressed]}
            onPress={handleSubmit}
            disabled={loading}
          >
            {loading ? <ActivityIndicator color={Colors.text} /> : <Text style={styles.buttonText}>パスワードを更新</Text>}
          </Pressable>
        </View>
      </View>
    </KeyboardAvoidingView>
  );
}
