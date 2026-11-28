import { fireEvent, render, screen, waitFor } from '@testing-library/react-native';
import { Alert, Share } from 'react-native';

const mockGetState = jest.fn();
const mockIssue = jest.fn();
const mockRevoke = jest.fn();
const mockSignOut = jest.fn();

jest.mock('expo-router', () => ({
  useRouter: () => ({ back: jest.fn() }),
  useLocalSearchParams: () => ({ id: 'r1', name: '朝トレ' }),
}));

jest.mock('expo-linking', () => ({
  createURL: (path: string) => `quickfit://${path}`,
}));

jest.mock('@timeapp/api-client', () => ({
  shareApiClient: () => ({ getState: mockGetState, issue: mockIssue, revoke: mockRevoke }),
  ApiError: class ApiError extends Error {
    status: number;
    constructor(status: number, message: string) {
      super(message);
      this.status = status;
    }
  },
}));

jest.mock('@/contexts/AuthContext', () => ({
  useAuth: () => ({ token: 'auth-token', signOut: mockSignOut }),
}));

import { ApiError } from '@timeapp/api-client';
import ShareScreen from '../app/(app)/routines/[id]/share';

const shareSpy = jest.spyOn(Share, 'share').mockResolvedValue({ action: 'sharedAction' } as any);
const alertSpy = jest.spyOn(Alert, 'alert');

// 確認ダイアログの「共有を停止」ボタンを押したことにする
function confirmAlert() {
  const buttons = alertSpy.mock.calls[0][2] as { text: string; onPress?: () => void }[];
  buttons.find((b) => b.text === '共有を停止')!.onPress!();
}

beforeEach(() => {
  jest.clearAllMocks();
  shareSpy.mockResolvedValue({ action: 'sharedAction' } as any);
});

describe('ShareScreen', () => {
  it('共有していないときは「リンクを共有」だけを表示する', async () => {
    mockGetState.mockResolvedValue({ shared: false });

    render(<ShareScreen />);

    expect(await screen.findByText('リンクを共有')).toBeTruthy();
    expect(screen.queryByText('共有中')).toBeNull();
    expect(screen.queryByText('共有を停止')).toBeNull();
    expect(mockGetState).toHaveBeenCalledWith('r1');
  });

  it('共有中のときは「共有中」と「共有を停止」を表示する', async () => {
    mockGetState.mockResolvedValue({ shared: true, token: 'token-a' });

    render(<ShareScreen />);

    expect(await screen.findByText('共有中')).toBeTruthy();
    expect(screen.getByText('共有を停止')).toBeTruthy();
  });

  it('未発行なら発行してから、リンクを含む本文を共有シートへ渡す', async () => {
    mockGetState.mockResolvedValue({ shared: false });
    mockIssue.mockResolvedValue({ token: 'token-a' });
    render(<ShareScreen />);

    fireEvent.press(await screen.findByText('リンクを共有'));

    await waitFor(() => expect(shareSpy).toHaveBeenCalled());
    expect(mockIssue).toHaveBeenCalledWith('r1');
    const content = shareSpy.mock.calls[0][0] as { message: string };
    expect(content.message).toContain('quickfit://share/token-a');
    expect(content.message).toContain('朝トレ');
    expect(await screen.findByText('共有中')).toBeTruthy();
  });

  it('共有中なら発行し直さずに共有シートを開く', async () => {
    mockGetState.mockResolvedValue({ shared: true, token: 'token-a' });
    render(<ShareScreen />);

    fireEvent.press(await screen.findByText('リンクを共有'));

    await waitFor(() => expect(shareSpy).toHaveBeenCalled());
    expect(mockIssue).not.toHaveBeenCalled();
  });

  it('停止は確認のあと revoke し、共有中の表示を解除する', async () => {
    mockGetState.mockResolvedValue({ shared: true, token: 'token-a' });
    mockRevoke.mockResolvedValue(undefined);
    render(<ShareScreen />);

    fireEvent.press(await screen.findByText('共有を停止'));
    expect(alertSpy).toHaveBeenCalled();
    expect(mockRevoke).not.toHaveBeenCalled();
    confirmAlert();

    await waitFor(() => expect(mockRevoke).toHaveBeenCalledWith('r1'));
    await waitFor(() => expect(screen.queryByText('共有中')).toBeNull());
    expect(screen.queryByText('共有を停止')).toBeNull();
  });

  it('停止に失敗したら、共有中のまま失敗を表示する', async () => {
    mockGetState.mockResolvedValue({ shared: true, token: 'token-a' });
    mockRevoke.mockRejectedValue(new ApiError(500, 'x'));
    render(<ShareScreen />);

    fireEvent.press(await screen.findByText('共有を停止'));
    confirmAlert();

    expect(await screen.findByText('失敗しました。時間をおいてもう一度お試しください')).toBeTruthy();
    expect(screen.getByText('共有中')).toBeTruthy();
  });

  it('発行に失敗したら、共有状態を変えず共有シートも開かない', async () => {
    mockGetState.mockResolvedValue({ shared: false });
    mockIssue.mockRejectedValue(new ApiError(500, 'x'));
    render(<ShareScreen />);

    fireEvent.press(await screen.findByText('リンクを共有'));

    expect(await screen.findByText('失敗しました。時間をおいてもう一度お試しください')).toBeTruthy();
    expect(shareSpy).not.toHaveBeenCalled();
    expect(screen.queryByText('共有中')).toBeNull();
  });

  it('認証切れ（401）はサインアウトする', async () => {
    mockGetState.mockRejectedValue(new ApiError(401, 'x'));

    render(<ShareScreen />);

    await waitFor(() => expect(mockSignOut).toHaveBeenCalled());
  });
});
