import { fireEvent, render, screen, waitFor } from '@testing-library/react-native';

const mockForgotPassword = jest.fn();
const mockReplace = jest.fn();

jest.mock('expo-router', () => ({
  useRouter: () => ({ replace: mockReplace }),
}));
jest.mock('expo-linking', () => ({ createURL: (p: string) => `quickfit://${p}` }));
jest.mock('@timeapp/api-client', () => ({
  authApiClient: () => ({ forgotPassword: mockForgotPassword }),
  ApiError: class ApiError extends Error {
    status: number;
    constructor(status: number, message: string) {
      super(message);
      this.status = status;
    }
  },
}));

import { ApiError } from '@timeapp/api-client';
import { ForgotPasswordScreen } from '../features/auth/ForgotPasswordScreen';

const GENERIC = 'サーバーエラーが発生しました。しばらくしてからお試しください';

function submit(email: string) {
  fireEvent.changeText(screen.getByPlaceholderText('メールアドレス'), email);
  fireEvent.press(screen.getByText('メールを送信'));
}

beforeEach(() => {
  jest.clearAllMocks();
});

describe('ForgotPasswordScreen', () => {
  it('空のメールアドレスでは送信せず、入力を促す', () => {
    render(<ForgotPasswordScreen />);

    fireEvent.press(screen.getByText('メールを送信'));

    expect(mockForgotPassword).not.toHaveBeenCalled();
    expect(screen.getByText('メールアドレスを入力してください')).toBeTruthy();
  });

  it('メールアドレスと、アプリの再設定画面への戻り先を送る', async () => {
    mockForgotPassword.mockResolvedValue(undefined);
    render(<ForgotPasswordScreen />);

    submit('  a@example.com ');

    await waitFor(() =>
      expect(mockForgotPassword).toHaveBeenCalledWith({
        email: 'a@example.com',
        redirectTo: 'quickfit://auth/reset-password',
      }),
    );
  });

  it('受理されたら、登録の有無を示唆しない案内を表示する', async () => {
    mockForgotPassword.mockResolvedValue(undefined);
    render(<ForgotPasswordScreen />);

    submit('a@example.com');

    expect(await screen.findByText(/入力したアドレスが登録されている場合/)).toBeTruthy();
    expect(screen.getByText(/届かない場合は時間をおいて/)).toBeTruthy();
    expect(screen.queryByText(/登録されていません|未登録|見つかりません/)).toBeNull();
  });

  it('429 は再試行の案内を表示する', async () => {
    mockForgotPassword.mockRejectedValue(new ApiError(429, 'x'));
    render(<ForgotPasswordScreen />);

    submit('a@example.com');

    expect(await screen.findByText('しばらく時間をおいてから再試行してください')).toBeTruthy();
  });

  it('400 はメールアドレスの形式を案内する', async () => {
    mockForgotPassword.mockRejectedValue(new ApiError(400, 'x'));
    render(<ForgotPasswordScreen />);

    submit('a@example.com');

    expect(await screen.findByText('メールアドレスの形式が正しくありません')).toBeTruthy();
  });

  it('500 は一般的な失敗文言を表示し、再度送信できる状態を保つ', async () => {
    mockForgotPassword.mockRejectedValueOnce(new ApiError(500, '{"message":"Internal Server Error"}'));
    mockForgotPassword.mockResolvedValueOnce(undefined);
    render(<ForgotPasswordScreen />);

    submit('a@example.com');
    expect(await screen.findByText(GENERIC)).toBeTruthy();
    expect(screen.queryByText(/Internal Server Error/)).toBeNull();

    fireEvent.press(screen.getByText('メールを送信'));
    expect(await screen.findByText(/入力したアドレスが登録されている場合/)).toBeTruthy();
    expect(mockForgotPassword).toHaveBeenCalledTimes(2);
  });

  it('通信できないときも一般的な失敗文言を表示する', async () => {
    mockForgotPassword.mockRejectedValue(new TypeError('Network request failed'));
    render(<ForgotPasswordScreen />);

    submit('a@example.com');

    expect(await screen.findByText(GENERIC)).toBeTruthy();
  });

  it('送信中は重複して送信しない', async () => {
    let resolve: () => void = () => {};
    mockForgotPassword.mockReturnValue(new Promise<void>((r) => (resolve = r)));
    render(<ForgotPasswordScreen />);

    const input = screen.getByPlaceholderText('メールアドレス');
    fireEvent.changeText(input, 'a@example.com');
    fireEvent.press(screen.getByText('メールを送信'));
    // 送信中にキーボードの確定操作で再度送ろうとしても、重複して送らない
    fireEvent(input, 'submitEditing');

    expect(mockForgotPassword).toHaveBeenCalledTimes(1);
    resolve();
    await waitFor(() => expect(screen.getByText(/入力したアドレスが登録されている場合/)).toBeTruthy());
  });

  it('戻る操作でサインイン画面へ戻る', () => {
    render(<ForgotPasswordScreen />);

    fireEvent.press(screen.getByText('サインインに戻る'));

    expect(mockReplace).toHaveBeenCalledWith('/sign-in');
  });
});
