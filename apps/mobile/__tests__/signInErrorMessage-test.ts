import { signInErrorMessage } from '../features/auth/signInErrorMessage';

describe('signInErrorMessage', () => {
  it('401 は認証情報の誤り', () => {
    expect(signInErrorMessage(401)).toBe('メールアドレスまたはパスワードが正しくありません');
  });

  it('403 はメール未認証', () => {
    expect(signInErrorMessage(403)).toBe('メールアドレスの確認が完了していません。確認メールのリンクを開いてください');
  });

  it('429 は再試行の案内', () => {
    expect(signInErrorMessage(429)).toBe('しばらく時間をおいてから再試行してください');
  });

  it.each([500, 502, 400, null])('%s は一般的な失敗文言（本文は使わない）', (status) => {
    const message = signInErrorMessage(status);
    expect(message).toBe('サーバーエラーが発生しました。しばらくしてからお試しください');
    expect(message).not.toContain('{');
    expect(message).not.toContain('Internal Server Error');
  });
});
