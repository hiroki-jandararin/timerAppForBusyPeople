import { fireEvent, render, screen, waitFor } from '@testing-library/react-native';

const mockPush = jest.fn();
const mockSignIn = jest.fn();

jest.mock('expo-router', () => ({
  useRouter: () => ({ push: mockPush, replace: jest.fn() }),
}));
jest.mock('expo-linking', () => ({ createURL: (p: string) => `quickfit://${p}` }));
jest.mock('@/contexts/AuthContext', () => ({
  useAuth: () => ({ signIn: mockSignIn }),
}));

import SignInScreen from '../app/sign-in';

function mockFetchOnce(status: number, body: string) {
  (globalThis as any).fetch = jest.fn().mockResolvedValue({
    ok: status >= 200 && status < 300,
    status,
    text: async () => body,
    json: async () => JSON.parse(body),
  });
}

async function submitSignIn() {
  fireEvent.changeText(screen.getByPlaceholderText('メールアドレス'), 'a@example.com');
  fireEvent.changeText(screen.getByPlaceholderText('パスワード'), 'password');
  fireEvent.press(screen.getByText('サインイン'));
}

beforeEach(() => {
  jest.clearAllMocks();
});

describe('SignInScreen（失敗理由の表示）', () => {
  it('サーバーエラー時に、レスポンスの JSON をそのまま表示しない', async () => {
    mockFetchOnce(500, '{"message":"Internal Server Error"}');
    render(<SignInScreen />);

    await submitSignIn();

    expect(await screen.findByText('サーバーエラーが発生しました。しばらくしてからお試しください')).toBeTruthy();
    expect(screen.queryByText(/Internal Server Error/)).toBeNull();
  });

  it('401 はメールアドレスまたはパスワードの誤りを案内する', async () => {
    mockFetchOnce(401, 'メールアドレスまたはパスワードが正しくありません');
    render(<SignInScreen />);

    await submitSignIn();

    expect(await screen.findByText('メールアドレスまたはパスワードが正しくありません')).toBeTruthy();
  });

  it('403 はメール未認証を案内し、「パスワードを忘れた方」も残す', async () => {
    mockFetchOnce(403, 'メールアドレスの確認が完了していません');
    render(<SignInScreen />);

    await submitSignIn();

    expect(
      await screen.findByText('メールアドレスの確認が完了していません。確認メールのリンクを開いてください'),
    ).toBeTruthy();
    expect(screen.getByText('パスワードを忘れた方')).toBeTruthy();
  });

  it('通信できないときも一般的な失敗文言を表示する', async () => {
    (globalThis as any).fetch = jest.fn().mockRejectedValue(new TypeError('Network request failed'));
    render(<SignInScreen />);

    await submitSignIn();

    expect(await screen.findByText('サーバーエラーが発生しました。しばらくしてからお試しください')).toBeTruthy();
  });

  it('成功したらトークンでサインインする', async () => {
    mockFetchOnce(200, '{"accessToken":"tok"}');
    render(<SignInScreen />);

    await submitSignIn();

    await waitFor(() => expect(mockSignIn).toHaveBeenCalledWith('tok'));
  });
});

describe('SignInScreen（パスワードを忘れた方）', () => {
  it('サインインモードでは導線を表示し、押すと再設定要求画面へ遷移する', () => {
    render(<SignInScreen />);

    fireEvent.press(screen.getByText('パスワードを忘れた方'));

    expect(mockPush).toHaveBeenCalledWith('/forgot-password');
  });

  it('アカウント作成モードでは表示しない', () => {
    render(<SignInScreen />);

    fireEvent.press(screen.getByText('アカウントをお持ちでない方はこちら'));

    expect(screen.queryByText('パスワードを忘れた方')).toBeNull();
  });
});
