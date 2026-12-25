import { ApiError, authApiClient } from '@timeapp/api-client';

// サインイン済みのトークンが設定されていても、再設定の呼び出しには使わない
const config = { baseUrl: 'http://api.test', getToken: () => 'signed-in-token' };

function mockFetchOnce(status: number, body = '') {
  const fetchMock = jest.fn().mockResolvedValue({
    ok: status >= 200 && status < 300,
    status,
    json: async () => ({}),
    text: async () => body,
  });
  (globalThis as any).fetch = fetchMock;
  return fetchMock;
}

function lastCall(fetchMock: jest.Mock) {
  const [url, init] = fetchMock.mock.calls[0];
  return { url, init, headers: init.headers as Record<string, string> };
}

describe('authApiClient.forgotPassword', () => {
  it('POST /auth/forgot-password にメールと戻り先を送り、認証ヘッダーは付けない', async () => {
    const fetchMock = mockFetchOnce(202);

    await expect(
      authApiClient(config).forgotPassword({ email: 'a@example.com', redirectTo: 'quickfit://auth/reset-password' }),
    ).resolves.toBeUndefined();

    const { url, init, headers } = lastCall(fetchMock);
    expect(url).toBe('http://api.test/auth/forgot-password');
    expect(init.method).toBe('POST');
    expect(JSON.parse(init.body)).toEqual({ email: 'a@example.com', redirect_to: 'quickfit://auth/reset-password' });
    expect(headers.Authorization).toBeUndefined();
  });

  it('4xx / 5xx はステータス付きのエラーになる', async () => {
    mockFetchOnce(429, 'しばらく時間をおいてから再試行してください\n');

    const err = await authApiClient(config)
      .forgotPassword({ email: 'a@example.com', redirectTo: 'quickfit://x' })
      .catch((e) => e);

    expect(err).toBeInstanceOf(ApiError);
    expect(err.status).toBe(429);
  });
});

describe('authApiClient.resetPassword', () => {
  it('POST /auth/reset-password に、再設定トークンを認証ヘッダーとして付けて新パスワードを送る', async () => {
    const fetchMock = mockFetchOnce(204);

    await expect(
      authApiClient(config).resetPassword({ recoveryToken: 'recovery-token', password: 'new-password-123' }),
    ).resolves.toBeUndefined();

    const { url, init, headers } = lastCall(fetchMock);
    expect(url).toBe('http://api.test/auth/reset-password');
    expect(init.method).toBe('POST');
    expect(headers.Authorization).toBe('Bearer recovery-token');
    expect(JSON.parse(init.body)).toEqual({ password: 'new-password-123' });
  });

  it('サインイン済みのトークンは使わない', async () => {
    const fetchMock = mockFetchOnce(204);

    await authApiClient(config).resetPassword({ recoveryToken: 'recovery-token', password: 'pw' });

    expect(lastCall(fetchMock).headers.Authorization).not.toContain('signed-in-token');
  });

  it('401 / 400 はステータス付きのエラーになる', async () => {
    for (const status of [400, 401, 500]) {
      mockFetchOnce(status, 'error');
      const err = await authApiClient(config)
        .resetPassword({ recoveryToken: 't', password: 'pw' })
        .catch((e) => e);
      expect(err).toBeInstanceOf(ApiError);
      expect(err.status).toBe(status);
    }
  });
});
