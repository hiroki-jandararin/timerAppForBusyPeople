import { fireEvent, render, screen, waitFor } from '@testing-library/react-native';

const mockResetPassword = jest.fn();
const mockReplace = jest.fn();
const mockSignIn = jest.fn();
let mockUrl: string | null = null;

jest.mock('expo-router', () => ({
  useRouter: () => ({ replace: mockReplace }),
}));
jest.mock('expo-linking', () => ({ useLinkingURL: () => mockUrl }));
jest.mock('expo-secure-store', () => ({
  setItemAsync: jest.fn(),
  getItemAsync: jest.fn(),
  deleteItemAsync: jest.fn(),
}));
jest.mock('@/contexts/AuthContext', () => ({
  useAuth: () => ({ signIn: mockSignIn }),
}));
jest.mock('@timeapp/api-client', () => ({
  authApiClient: () => ({ resetPassword: mockResetPassword }),
  ApiError: class ApiError extends Error {
    status: number;
    constructor(status: number, message: string) {
      super(message);
      this.status = status;
    }
  },
}));

import * as SecureStore from 'expo-secure-store';
import { ApiError } from '@timeapp/api-client';
import { ResetPasswordScreen } from '../features/auth/ResetPasswordScreen';

const VALID_URL = 'quickfit://auth/reset-password#access_token=recovery-token&type=recovery';
const EXPIRED_URL = 'quickfit://auth/reset-password#error=access_denied&error_code=otp_expired';
const INVALID_LINK_MESSAGE = 'このリンクは無効か、期限が切れています';

function fill(password: string, confirm: string) {
  fireEvent.changeText(screen.getByPlaceholderText('新しいパスワード'), password);
  fireEvent.changeText(screen.getByPlaceholderText('新しいパスワード（確認）'), confirm);
  fireEvent.press(screen.getByText('パスワードを更新'));
}

beforeEach(() => {
  jest.clearAllMocks();
  mockUrl = VALID_URL;
});

describe('ResetPasswordScreen（リンクの状態）', () => {
  it('有効なリンクなら、新しいパスワードの入力欄を表示する', () => {
    render(<ResetPasswordScreen />);

    expect(screen.getByPlaceholderText('新しいパスワード')).toBeTruthy();
    expect(screen.getByPlaceholderText('新しいパスワード（確認）')).toBeTruthy();
  });

  it.each([
    ['期限切れ', EXPIRED_URL],
    ['情報なし', null],
  ])('%s のリンクでは続行できない旨と再要求への導線を表示する', (_n, url) => {
    mockUrl = url;
    render(<ResetPasswordScreen />);

    expect(screen.getByText(INVALID_LINK_MESSAGE)).toBeTruthy();
    expect(screen.queryByPlaceholderText('新しいパスワード')).toBeNull();

    fireEvent.press(screen.getByText('再設定メールをもう一度送る'));
    expect(mockReplace).toHaveBeenCalledWith('/forgot-password');
  });
});

describe('ResetPasswordScreen（パスワードの更新）', () => {
  it('入力が空なら送信しない', () => {
    render(<ResetPasswordScreen />);

    fill('', '');

    expect(mockResetPassword).not.toHaveBeenCalled();
    expect(screen.getByText('パスワードを入力してください')).toBeTruthy();
  });

  it('確認用と一致しなければ送信せず、不一致を表示する', () => {
    render(<ResetPasswordScreen />);

    fill('new-password-123', 'different');

    expect(mockResetPassword).not.toHaveBeenCalled();
    expect(screen.getByText('パスワードが一致しません')).toBeTruthy();
  });

  it('再設定トークンと新しいパスワードを送り、成功したら完了を表示してサインイン画面へ誘導する', async () => {
    mockResetPassword.mockResolvedValue(undefined);
    render(<ResetPasswordScreen />);

    fill('new-password-123', 'new-password-123');

    await waitFor(() =>
      expect(mockResetPassword).toHaveBeenCalledWith({
        recoveryToken: 'recovery-token',
        password: 'new-password-123',
      }),
    );
    expect(await screen.findByText('パスワードを更新しました')).toBeTruthy();
    expect(screen.queryByPlaceholderText('新しいパスワード')).toBeNull();

    fireEvent.press(screen.getByText('サインインへ'));
    expect(mockReplace).toHaveBeenCalledWith('/sign-in');
  });

  it('再設定トークンをサインイン状態にも端末にも保存しない', async () => {
    mockResetPassword.mockResolvedValue(undefined);
    render(<ResetPasswordScreen />);

    fill('new-password-123', 'new-password-123');
    await screen.findByText('パスワードを更新しました');

    expect(mockSignIn).not.toHaveBeenCalled();
    expect(SecureStore.setItemAsync).not.toHaveBeenCalled();
  });

  it('400 はパスワードが要件を満たさない旨を表示し、入力欄を残す', async () => {
    mockResetPassword.mockRejectedValue(new ApiError(400, 'x'));
    render(<ResetPasswordScreen />);

    fill('123', '123');

    expect(await screen.findByText('パスワードが要件を満たしていません。別のパスワードをお試しください')).toBeTruthy();
    expect(screen.getByPlaceholderText('新しいパスワード')).toBeTruthy();
  });

  it('401 はリンクが無効な旨と再要求への導線を表示する', async () => {
    mockResetPassword.mockRejectedValue(new ApiError(401, 'x'));
    render(<ResetPasswordScreen />);

    fill('new-password-123', 'new-password-123');

    expect(await screen.findByText(INVALID_LINK_MESSAGE)).toBeTruthy();
    fireEvent.press(screen.getByText('再設定メールをもう一度送る'));
    expect(mockReplace).toHaveBeenCalledWith('/forgot-password');
  });

  it('500 は一般的な失敗文言を表示する', async () => {
    mockResetPassword.mockRejectedValue(new ApiError(500, '{"message":"Internal Server Error"}'));
    render(<ResetPasswordScreen />);

    fill('new-password-123', 'new-password-123');

    expect(await screen.findByText('サーバーエラーが発生しました。しばらくしてからお試しください')).toBeTruthy();
    expect(screen.queryByText(/Internal Server Error/)).toBeNull();
  });
});
