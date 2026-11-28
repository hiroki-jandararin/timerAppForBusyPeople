import { ApiError } from '@timeapp/api-client';

export const INVALID_SHARE_MESSAGE = 'このリンクは無効です';
export const ROUTINE_LIMIT_MESSAGE = 'ルーティンは 3 個までです。不要なルーティンを削除してから取り込んでください';
export const GENERIC_SHARE_ERROR_MESSAGE = '失敗しました。時間をおいてもう一度お試しください';

export function shareErrorMessage(error: unknown): string {
  if (error instanceof ApiError) {
    if (error.status === 404) return INVALID_SHARE_MESSAGE;
    if (error.status === 422) return ROUTINE_LIMIT_MESSAGE;
  }
  return GENERIC_SHARE_ERROR_MESSAGE;
}
