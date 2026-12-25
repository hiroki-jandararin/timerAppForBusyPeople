import { render } from '@testing-library/react-native';

const mockReplace = jest.fn();
let mockSegments: string[] = [];
let mockParams: Record<string, string> = {};
let mockAuth = { token: null as string | null, isLoading: false };

jest.mock('expo-router', () => ({
  Slot: () => {
    const { Text } = require('react-native');
    return <Text>slot</Text>;
  },
  useRouter: () => ({ replace: mockReplace }),
  useSegments: () => mockSegments,
  useGlobalSearchParams: () => mockParams,
}));

jest.mock('@/contexts/AuthContext', () => ({
  AuthProvider: ({ children }: any) => children,
  useAuth: () => mockAuth,
}));

jest.mock('expo-status-bar', () => ({ StatusBar: () => null }));

import RootLayout from '../app/_layout';
import { consumePendingShareToken, setPendingShareToken } from '../features/sharing/pendingShareStore';

const SHARE_SEGMENTS = ['(app)', 'share', '[token]'];

beforeEach(() => {
  jest.clearAllMocks();
  consumePendingShareToken();
  mockSegments = [];
  mockParams = {};
  mockAuth = { token: null, isLoading: false };
});

describe('AuthGuard（共有リンクからの復帰）', () => {
  it('未ログインで共有リンクを開いたら、トークンを保存してサインイン画面へ送る', () => {
    mockSegments = SHARE_SEGMENTS;
    mockParams = { token: 'abc' };

    render(<RootLayout />);

    expect(mockReplace).toHaveBeenCalledWith('/sign-in');
    expect(consumePendingShareToken()).toBe('abc');
  });

  it('ログインが完了したら、保存したトークンの共有プレビューを表示する', () => {
    setPendingShareToken('abc');
    mockSegments = ['sign-in'];
    mockAuth = { token: 'auth', isLoading: false };

    render(<RootLayout />);

    expect(mockReplace).toHaveBeenCalledWith('/(app)/share/abc');
    expect(consumePendingShareToken()).toBeNull();
  });

  it('保存がなければ、従来どおり一覧へ移る', () => {
    mockSegments = ['sign-in'];
    mockAuth = { token: 'auth', isLoading: false };

    render(<RootLayout />);

    expect(mockReplace).toHaveBeenCalledWith('/(app)/routines');
  });

  it('ログイン済みで共有リンクを開いた場合は、そのまま表示する', () => {
    mockSegments = SHARE_SEGMENTS;
    mockParams = { token: 'abc' };
    mockAuth = { token: 'auth', isLoading: false };

    const { getByText } = render(<RootLayout />);

    expect(mockReplace).not.toHaveBeenCalled();
    expect(getByText('slot')).toBeTruthy();
  });

  it('通常の未ログインの遷移は変わらず、トークンを保存しない', () => {
    mockSegments = ['(app)', 'routines'];

    render(<RootLayout />);

    expect(mockReplace).toHaveBeenCalledWith('/sign-in');
    expect(consumePendingShareToken()).toBeNull();
  });

  it('未ログインで共有画面にいる間は、画面（広告の同意など）を描画しない', () => {
    mockSegments = SHARE_SEGMENTS;
    mockParams = { token: 'abc' };

    const { queryByText } = render(<RootLayout />);

    expect(queryByText('slot')).toBeNull();
  });

  it('読み込み中は何も遷移しない', () => {
    mockSegments = SHARE_SEGMENTS;
    mockParams = { token: 'abc' };
    mockAuth = { token: null, isLoading: true };

    render(<RootLayout />);

    expect(mockReplace).not.toHaveBeenCalled();
  });
});

describe('AuthGuard（パスワード再設定の画面）', () => {
  it.each([['forgot-password'], ['auth']])('未ログインでも %s は開ける（サインイン画面へ送らない）', (segment) => {
    mockSegments = [segment];

    render(<RootLayout />);

    expect(mockReplace).not.toHaveBeenCalled();
  });

  it('ログイン済みで再設定要求画面を開いた場合は、従来どおり一覧へ移る', () => {
    mockSegments = ['forgot-password'];
    mockAuth = { token: 'auth', isLoading: false };

    render(<RootLayout />);

    expect(mockReplace).toHaveBeenCalledWith('/(app)/routines');
  });
});
