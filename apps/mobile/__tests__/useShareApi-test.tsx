import { renderHook } from '@testing-library/react-native';
import { useShareApi } from '../features/api/useApiClients';

jest.mock('@/contexts/AuthContext', () => ({
  useAuth: () => ({ token: 'auth-token' }),
}));

describe('useShareApi', () => {
  it('認証トークンを使う共有 API クライアントを返す', async () => {
    const fetchMock = jest.fn().mockResolvedValue({ ok: true, status: 200, json: async () => ({ shared: false }) });
    (globalThis as any).fetch = fetchMock;

    const { result } = renderHook(() => useShareApi());
    await result.current.getState('r1');

    const [, init] = fetchMock.mock.calls[0];
    expect(init.headers.Authorization).toBe('Bearer auth-token');
    expect(typeof result.current.issue).toBe('function');
    expect(typeof result.current.revoke).toBe('function');
    expect(typeof result.current.preview).toBe('function');
    expect(typeof result.current.importRoutine).toBe('function');
  });
});
