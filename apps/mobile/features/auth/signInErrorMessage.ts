export const GENERIC_SERVER_ERROR_MESSAGE = 'サーバーエラーが発生しました。しばらくしてからお試しください';
export const RATE_LIMIT_MESSAGE = 'しばらく時間をおいてから再試行してください';

// 失敗理由はステータスコードだけで決める。レスポンス本文（JSON など）は画面に出さない
export function signInErrorMessage(status: number | null): string {
  switch (status) {
    case 401:
      return 'メールアドレスまたはパスワードが正しくありません';
    case 403:
      return 'メールアドレスの確認が完了していません。確認メールのリンクを開いてください';
    case 429:
      return RATE_LIMIT_MESSAGE;
    default:
      return GENERIC_SERVER_ERROR_MESSAGE;
  }
}
