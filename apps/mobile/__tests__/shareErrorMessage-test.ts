import { ApiError } from '@timeapp/api-client';
import { shareErrorMessage } from '../features/sharing/shareErrorMessage';

describe('shareErrorMessage', () => {
  it('404 は無効なリンク', () => {
    expect(shareErrorMessage(new ApiError(404, 'Share not found'))).toBe('このリンクは無効です');
  });

  it('422 は上限の文言', () => {
    expect(shareErrorMessage(new ApiError(422, 'x'))).toBe('ルーティンは 3 個までです。不要なルーティンを削除してから取り込んでください');
  });

  it('その他のステータスは失敗の文言', () => {
    expect(shareErrorMessage(new ApiError(500, 'x'))).toBe('失敗しました。時間をおいてもう一度お試しください');
  });

  it('ApiError 以外（通信エラーなど）も失敗の文言', () => {
    expect(shareErrorMessage(new TypeError('Network request failed'))).toBe('失敗しました。時間をおいてもう一度お試しください');
  });
});
