import type { ApiClientConfig } from './types';
import { ApiError } from './types';

async function request(config: ApiClientConfig, path: string, options: RequestInit = {}): Promise<void> {
  const token = config.getToken();
  const res = await fetch(`${config.baseUrl}${path}`, {
    ...options,
    headers: {
      'Content-Type': 'application/json',
      ...(token ? { Authorization: `Bearer ${token}` } : {}),
      ...options.headers,
    },
  });

  if (!res.ok) {
    const message = await res.text();
    throw new ApiError(res.status, message.trim());
  }
}

export function authApiClient(config: ApiClientConfig) {
  return {
    deleteAccount(): Promise<void> {
      return request(config, '/users/me', { method: 'DELETE' });
    },

    // 未サインインで呼ぶ API のため、サインイン済みのトークンは付けない
    forgotPassword(input: { email: string; redirectTo: string }): Promise<void> {
      return request({ ...config, getToken: () => null }, '/auth/forgot-password', {
        method: 'POST',
        body: JSON.stringify({ email: input.email, redirect_to: input.redirectTo }),
      });
    },

    // 認証ヘッダーには、サインイン済みのトークンではなく再設定リンクのトークンを付ける
    resetPassword(input: { recoveryToken: string; password: string }): Promise<void> {
      return request({ ...config, getToken: () => input.recoveryToken }, '/auth/reset-password', {
        method: 'POST',
        body: JSON.stringify({ password: input.password }),
      });
    },
  };
}
