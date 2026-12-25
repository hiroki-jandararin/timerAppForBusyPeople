import { Colors } from '@/constants/colors';
import { StyleSheet } from 'react-native';

// 再設定まわりの画面で共通のスタイル（サインイン画面と見た目を揃える）
export const authFormStyles = StyleSheet.create({
  container: { flex: 1, backgroundColor: Colors.bg },
  inner: { flex: 1, justifyContent: 'center', paddingHorizontal: 32 },
  title: {
    fontSize: 22,
    fontWeight: '700',
    color: Colors.text,
    textAlign: 'center',
    marginBottom: 24,
  },
  form: { gap: 12 },
  input: {
    backgroundColor: Colors.card,
    borderWidth: 1,
    borderColor: Colors.cardBorder,
    borderRadius: 12,
    paddingHorizontal: 16,
    paddingVertical: 14,
    color: Colors.text,
    fontSize: 16,
  },
  message: { color: Colors.textSub, fontSize: 14, textAlign: 'center', lineHeight: 22 },
  error: { color: Colors.red, fontSize: 13, textAlign: 'center' },
  button: {
    backgroundColor: Colors.orange,
    borderRadius: 12,
    paddingVertical: 16,
    alignItems: 'center',
    marginTop: 8,
  },
  buttonPressed: { opacity: 0.8 },
  buttonText: { color: Colors.text, fontSize: 16, fontWeight: '700' },
  linkButton: { alignItems: 'center', marginTop: 4 },
  linkText: { color: Colors.textSub, fontSize: 14 },
});
