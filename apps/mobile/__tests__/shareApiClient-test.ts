import { ApiError, shareApiClient } from '@timeapp/api-client';

const config = { baseUrl: 'http://api.test', getToken: () => 'auth-token' };

function mockFetchOnce(status: number, body?: unknown) {
  const fetchMock = jest.fn().mockResolvedValue({
    ok: status >= 200 && status < 300,
    status,
    json: async () => body,
    text: async () => (typeof body === 'string' ? body : ''),
  });
  (globalThis as any).fetch = fetchMock;
  return fetchMock;
}

function lastCall(fetchMock: jest.Mock) {
  const [url, init] = fetchMock.mock.calls[0];
  return { url, init, headers: init.headers as Record<string, string> };
}

describe('shareApiClient', () => {
  it('getState は GET /routines/{id}/share を呼ぶ', async () => {
    const fetchMock = mockFetchOnce(200, { shared: true, token: 't1' });

    const state = await shareApiClient(config).getState('r1');

    const { url, init, headers } = lastCall(fetchMock);
    expect(url).toBe('http://api.test/routines/r1/share');
    expect(init.method ?? 'GET').toBe('GET');
    expect(headers.Authorization).toBe('Bearer auth-token');
    expect(state).toEqual({ shared: true, token: 't1' });
  });

  it('issue は POST /routines/{id}/share を呼ぶ', async () => {
    const fetchMock = mockFetchOnce(200, { token: 't1' });

    const result = await shareApiClient(config).issue('r1');

    const { url, init } = lastCall(fetchMock);
    expect(url).toBe('http://api.test/routines/r1/share');
    expect(init.method).toBe('POST');
    expect(result).toEqual({ token: 't1' });
  });

  it('revoke は DELETE /routines/{id}/share を呼ぶ', async () => {
    const fetchMock = mockFetchOnce(204);

    await expect(shareApiClient(config).revoke('r1')).resolves.toBeUndefined();

    const { url, init } = lastCall(fetchMock);
    expect(url).toBe('http://api.test/routines/r1/share');
    expect(init.method).toBe('DELETE');
  });

  it('preview はトークンをパスではなくボディで送る', async () => {
    const preview = { name: '朝トレ', targetDurationSec: 600, items: [] };
    const fetchMock = mockFetchOnce(200, preview);

    const result = await shareApiClient(config).preview('secret-token');

    const { url, init } = lastCall(fetchMock);
    expect(url).toBe('http://api.test/shares/preview');
    expect(url).not.toContain('secret-token');
    expect(init.method).toBe('POST');
    expect(JSON.parse(init.body)).toEqual({ token: 'secret-token' });
    expect(result).toEqual(preview);
  });

  it('importRoutine はトークンをボディで送る', async () => {
    const routine = { id: 'new', name: '朝トレ', items: [] };
    const fetchMock = mockFetchOnce(200, routine);

    const result = await shareApiClient(config).importRoutine('secret-token');

    const { url, init } = lastCall(fetchMock);
    expect(url).toBe('http://api.test/shares/import');
    expect(url).not.toContain('secret-token');
    expect(JSON.parse(init.body)).toEqual({ token: 'secret-token' });
    expect(result).toEqual(routine);
  });

  it('エラー時はステータスつきの ApiError を投げる', async () => {
    mockFetchOnce(404, 'Share not found');

    const error = await shareApiClient(config).preview('x').catch((e) => e);

    expect(error).toBeInstanceOf(ApiError);
    expect(error.status).toBe(404);
  });
});
