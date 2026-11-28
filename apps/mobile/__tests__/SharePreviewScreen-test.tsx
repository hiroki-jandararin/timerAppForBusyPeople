import { fireEvent, render, screen, waitFor } from '@testing-library/react-native';
import { Alert } from 'react-native';

const mockPreview = jest.fn();
const mockImport = jest.fn();
const mockSignOut = jest.fn();
const mockReplace = jest.fn();
const mockEmitRoutineChanged = jest.fn();

jest.mock('expo-router', () => ({
  useRouter: () => ({ replace: mockReplace }),
  useLocalSearchParams: () => ({ token: 'secret-token' }),
}));

jest.mock('@timeapp/api-client', () => ({
  shareApiClient: () => ({ preview: mockPreview, importRoutine: mockImport }),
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

jest.mock('@/features/routines/routineEvents', () => ({
  emitRoutineChanged: () => mockEmitRoutineChanged(),
}));

import { ApiError } from '@timeapp/api-client';
import SharePreviewScreen from '../app/(app)/share/[token]';

const preview = {
  name: '朝トレ',
  targetDurationSec: 600,
  items: [
    { type: 'workout' as const, title: 'スクワット', durationSec: 30 },
    { type: 'interval' as const, title: '休憩', durationSec: 90 },
  ],
};

const alertSpy = jest.spyOn(Alert, 'alert');

beforeEach(() => {
  jest.clearAllMocks();
});

describe('SharePreviewScreen', () => {
  it('開いたときに内容を取得し、名前・アイテム数・合計時間・一覧を表示する', async () => {
    mockPreview.mockResolvedValue(preview);

    render(<SharePreviewScreen />);

    expect(await screen.findByText('朝トレ')).toBeTruthy();
    expect(mockPreview).toHaveBeenCalledWith('secret-token');
    expect(screen.getByText('2種目　2分')).toBeTruthy();
    expect(screen.getByText('スクワット')).toBeTruthy();
    expect(screen.getByText('休憩')).toBeTruthy();
  });

  it('操作は「取り込む」と「閉じる」のみ', async () => {
    mockPreview.mockResolvedValue(preview);

    render(<SharePreviewScreen />);

    expect(await screen.findByText('取り込む')).toBeTruthy();
    expect(screen.getByText('閉じる')).toBeTruthy();
    expect(screen.queryByText('編集')).toBeNull();
    expect(screen.queryByText('削除')).toBeNull();
  });

  it('「閉じる」で一覧へ戻る', async () => {
    mockPreview.mockResolvedValue(preview);
    render(<SharePreviewScreen />);

    fireEvent.press(await screen.findByText('閉じる'));

    expect(mockReplace).toHaveBeenCalledWith('/(app)/routines');
  });

  it('無効なリンクは、その旨を表示し、取り込みを出さない', async () => {
    mockPreview.mockRejectedValue(new ApiError(404, 'Share not found'));

    render(<SharePreviewScreen />);

    expect(await screen.findByText('このリンクは無効です')).toBeTruthy();
    expect(screen.queryByText('取り込む')).toBeNull();
    expect(screen.getByText('閉じる')).toBeTruthy();
  });

  it('通信エラーは再試行を出し、押すと再取得する', async () => {
    mockPreview.mockRejectedValueOnce(new TypeError('Network request failed')).mockResolvedValueOnce(preview);
    render(<SharePreviewScreen />);

    fireEvent.press(await screen.findByText('再試行'));

    expect(await screen.findByText('朝トレ')).toBeTruthy();
    expect(mockPreview).toHaveBeenCalledTimes(2);
  });

  it('取り込みに成功したら、一覧へ変更を通知し、完了を示す', async () => {
    mockPreview.mockResolvedValue(preview);
    mockImport.mockResolvedValue({ id: 'new', name: '朝トレ', items: [] });
    render(<SharePreviewScreen />);

    fireEvent.press(await screen.findByText('取り込む'));

    await waitFor(() => expect(mockEmitRoutineChanged).toHaveBeenCalled());
    expect(mockImport).toHaveBeenCalledWith('secret-token');
    expect(alertSpy).toHaveBeenCalledWith('取り込みました', expect.stringContaining('朝トレ'), expect.any(Array));
  });

  it('完了の確認を閉じると一覧へ移動する', async () => {
    mockPreview.mockResolvedValue(preview);
    mockImport.mockResolvedValue({ id: 'new', name: '朝トレ', items: [] });
    render(<SharePreviewScreen />);

    fireEvent.press(await screen.findByText('取り込む'));
    await waitFor(() => expect(alertSpy).toHaveBeenCalled());
    const buttons = alertSpy.mock.calls[0][2] as { onPress?: () => void }[];
    buttons[0].onPress!();

    expect(mockReplace).toHaveBeenCalledWith('/(app)/routines');
  });

  it('上限超過は理由を表示し、再試行できるよう取り込みを残す', async () => {
    mockPreview.mockResolvedValue(preview);
    mockImport.mockRejectedValue(new ApiError(422, 'ルーティンは 3 個までです'));
    render(<SharePreviewScreen />);

    fireEvent.press(await screen.findByText('取り込む'));

    expect(await screen.findByText(/ルーティンは 3 個までです/)).toBeTruthy();
    expect(screen.getByText('取り込む')).toBeTruthy();
    expect(mockEmitRoutineChanged).not.toHaveBeenCalled();
  });

  it('取り込みの失敗は理由を表示し、再試行できる', async () => {
    mockPreview.mockResolvedValue(preview);
    mockImport.mockRejectedValueOnce(new ApiError(500, 'x')).mockResolvedValueOnce({ id: 'new', name: '朝トレ', items: [] });
    render(<SharePreviewScreen />);

    fireEvent.press(await screen.findByText('取り込む'));
    expect(await screen.findByText('失敗しました。時間をおいてもう一度お試しください')).toBeTruthy();

    fireEvent.press(screen.getByText('取り込む'));
    await waitFor(() => expect(mockEmitRoutineChanged).toHaveBeenCalled());
  });

  it('プレビュー後に停止されていた場合は、無効なリンクとして扱う', async () => {
    mockPreview.mockResolvedValue(preview);
    mockImport.mockRejectedValue(new ApiError(404, 'Share not found'));
    render(<SharePreviewScreen />);

    fireEvent.press(await screen.findByText('取り込む'));

    expect(await screen.findByText('このリンクは無効です')).toBeTruthy();
    expect(screen.queryByText('取り込む')).toBeNull();
  });

  it('認証切れ（401）はサインアウトする', async () => {
    mockPreview.mockRejectedValue(new ApiError(401, 'x'));

    render(<SharePreviewScreen />);

    await waitFor(() => expect(mockSignOut).toHaveBeenCalled());
  });
});
