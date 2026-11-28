// ログイン前に開いた共有リンクのトークンを、ログイン後まで一時的に保持する（永続化しない）
let pending: string | null = null;

export function setPendingShareToken(token: string): void {
  pending = token;
}

export function consumePendingShareToken(): string | null {
  const t = pending;
  pending = null;
  return t;
}
