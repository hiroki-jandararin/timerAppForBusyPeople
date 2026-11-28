import { Alert } from 'react-native';
import { act, fireEvent, render, screen, waitFor } from '@testing-library/react-native';
import AccountScreen from '../app/(app)/account';
import { AdsProvider } from '../features/ads/AdsProvider';
import { createMockAdsService } from '../features/ads/mockAdsService';

const mockSignOut = jest.fn();
const mockDeleteAccount = jest.fn();

jest.mock('@/contexts/AuthContext', () => ({
  useAuth: () => ({ token: 'test-token', signOut: mockSignOut }),
}));

jest.mock('@timeapp/api-client', () => ({
  authApiClient: () => ({ deleteAccount: mockDeleteAccount }),
}));
jest.mock('react-native-safe-area-context', () => ({
  useSafeAreaInsets: () => ({ top: 44, bottom: 34, left: 0, right: 0 }),
}));

jest.spyOn(Alert, 'alert');

beforeEach(() => {
  jest.clearAllMocks();
});

it('アカウント削除ボタンが表示される', () => {
  render(<AccountScreen />);
  expect(screen.getByText('アカウントを削除')).toBeTruthy();
});

it('削除ボタンを押すと確認ダイアログが表示される', () => {
  render(<AccountScreen />);
  fireEvent.press(screen.getByText('アカウントを削除'));
  expect(Alert.alert).toHaveBeenCalledWith(
    'アカウントを削除',
    expect.any(String),
    expect.arrayContaining([
      expect.objectContaining({ text: 'キャンセル' }),
      expect.objectContaining({ text: '削除する' }),
    ])
  );
});

it('確認後にAPIを呼びサインアウトする', async () => {
  mockDeleteAccount.mockResolvedValue(undefined);
  (Alert.alert as jest.Mock).mockImplementationOnce((_title, _message, buttons) => {
    const deleteButton = (buttons as any[]).find((b) => b.text === '削除する');
    deleteButton?.onPress?.();
  });

  render(<AccountScreen />);
  fireEvent.press(screen.getByText('アカウントを削除'));

  await waitFor(() => {
    expect(mockDeleteAccount).toHaveBeenCalled();
    expect(mockSignOut).toHaveBeenCalled();
  });
});

it('API失敗時にエラーアラートが表示される', async () => {
  mockDeleteAccount.mockRejectedValue(new Error('削除失敗'));
  (Alert.alert as jest.Mock).mockImplementationOnce((_title, _message, buttons) => {
    const deleteButton = (buttons as any[]).find((b) => b.text === '削除する');
    deleteButton?.onPress?.();
  });

  render(<AccountScreen />);
  fireEvent.press(screen.getByText('アカウントを削除'));

  await waitFor(() => {
    expect(Alert.alert).toHaveBeenCalledWith('エラー', expect.any(String));
  });
});

it('広告が有効なとき、画面の下部にバナーを表示する', async () => {
  render(
    <AdsProvider service={createMockAdsService()}>
      <AccountScreen />
    </AdsProvider>
  );

  expect(screen.getByText('アカウントを削除')).toBeTruthy();
  expect(await screen.findByTestId('mock-banner-view')).toBeTruthy();
});

it('広告のプロバイダーがなくてもバナーは出ず、画面は通常どおり表示される', () => {
  render(<AccountScreen />);

  expect(screen.getByText('アカウントを削除')).toBeTruthy();
  expect(screen.queryByTestId('mock-banner-view')).toBeNull();
});

describe('広告の診断表示', () => {
  it('初期化が終わるまでは「初期化中」、終わると「有効」と表示する', async () => {
    render(
      <AdsProvider service={createMockAdsService()}>
        <AccountScreen />
      </AdsProvider>
    );

    expect(screen.getByText('広告: 初期化中')).toBeTruthy();
    expect(await screen.findByText('広告: 有効')).toBeTruthy();
  });

  it('無効のときは理由と詳細を表示する', async () => {
    render(
      <AdsProvider
        service={createMockAdsService({
          initResult: { ok: false, reason: 'init-failed', detail: '同意の取得: x' },
        })}
      >
        <AccountScreen />
      </AdsProvider>
    );

    expect(await screen.findByText('広告: 無効（init-failed）')).toBeTruthy();
    expect(screen.getByText('同意の取得: x')).toBeTruthy();
  });

  it('ユニット ID がなければ、その理由を表示する', async () => {
    render(
      <AdsProvider service={createMockAdsService({ bannerUnitId: null })}>
        <AccountScreen />
      </AdsProvider>
    );

    expect(await screen.findByText('広告: 無効（unit-id-missing）')).toBeTruthy();
  });

  it('バナーの読み込みに失敗したら、その内容を表示する', async () => {
    const service = createMockAdsService();
    render(
      <AdsProvider service={service}>
        <AccountScreen />
      </AdsProvider>
    );
    await screen.findByTestId('mock-banner-view');
    expect(screen.queryByText(/^バナー読み込み失敗/)).toBeNull();

    act(() => service.emitBannerFailed('googleMobileAds/no-fill: No ad to show.'));
    expect(screen.getByText('バナー読み込み失敗: googleMobileAds/no-fill: No ad to show.')).toBeTruthy();
  });

  it('広告のプロバイダーがなければ何も表示しない', () => {
    render(<AccountScreen />);

    expect(screen.queryByText(/^広告:/)).toBeNull();
  });
});
