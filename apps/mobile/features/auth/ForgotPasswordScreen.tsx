import { Colors } from '@/constants/colors';
import { ApiError, authApiClient } from '@timeapp/api-client';
import * as Linking from 'expo-linking';
import { useRouter } from 'expo-router';
import { useRef, useState } from 'react';
import { ActivityIndicator, KeyboardAvoidingView, Platform, Pressable, Text, TextInput, View } from 'react-native';
import { authFormStyles as styles } from './authFormStyles';
import { GENERIC_SERVER_ERROR_MESSAGE, RATE_LIMIT_MESSAGE } from './signInErrorMessage';

const API_BASE_URL = process.env.EXPO_PUBLIC_API_BASE_URL ?? '';

function errorMessage(error: unknown): string {
  if (error instanceof ApiError) {
    if (error.status === 400) return 'メールアドレスの形式が正しくありません';
    if (error.status === 429) return RATE_LIMIT_MESSAGE;
  }
  return GENERIC_SERVER_ERROR_MESSAGE;
}

export function ForgotPasswordScreen() {
  const router = useRouter();
  const [email, setEmail] = useState('');
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);
  const [done, setDone] = useState(false);
  const inFlight = useRef(false);

  const handleSubmit = async () => {
    if (inFlight.current) return;
    const trimmed = email.trim();
    if (!trimmed) {
      setError('メールアドレスを入力してください');
      return;
    }
    inFlight.current = true;
    setError('');
    setLoading(true);
    try {
      await authApiClient({ baseUrl: API_BASE_URL, getToken: () => null }).forgotPassword({
        email: trimmed,
        redirectTo: Linking.createURL('auth/reset-password'),
      });
      setDone(true);
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      inFlight.current = false;
      setLoading(false);
    }
  };

  const backToSignIn = () => router.replace('/sign-in');

  return (
    <KeyboardAvoidingView style={styles.container} behavior={Platform.OS === 'ios' ? 'padding' : 'height'}>
      <View style={styles.inner}>
        <Text style={styles.title}>パスワードの再設定</Text>
        <View style={styles.form}>
          {done ? (
            <Text style={styles.message}>
              入力したアドレスが登録されている場合、再設定メールを送信しました。{'\n'}
              メール内のリンクを開いてください。届かない場合は時間をおいて再度お試しください。
            </Text>
          ) : (
            <>
              <Text style={styles.message}>登録したメールアドレスを入力してください。再設定用のリンクをお送りします。</Text>
              <TextInput
                style={styles.input}
                placeholder="メールアドレス"
                placeholderTextColor={Colors.textMuted}
                value={email}
                onChangeText={setEmail}
                autoCapitalize="none"
                keyboardType="email-address"
                returnKeyType="done"
                onSubmitEditing={handleSubmit}
              />
              {error ? <Text style={styles.error}>{error}</Text> : null}
              <Pressable
                style={({ pressed }) => [styles.button, pressed && styles.buttonPressed]}
                onPress={handleSubmit}
                disabled={loading}
              >
                {loading ? <ActivityIndicator color={Colors.text} /> : <Text style={styles.buttonText}>メールを送信</Text>}
              </Pressable>
            </>
          )}
          <Pressable onPress={backToSignIn} style={styles.linkButton}>
            <Text style={styles.linkText}>サインインに戻る</Text>
          </Pressable>
        </View>
      </View>
    </KeyboardAvoidingView>
  );
}
