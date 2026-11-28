import { consumePendingShareToken, setPendingShareToken } from '../features/sharing/pendingShareStore';

describe('pendingShareStore', () => {
  it('保存したトークンを取り出せる', () => {
    setPendingShareToken('token-a');

    expect(consumePendingShareToken()).toBe('token-a');
  });

  it('取り出せるのは1回だけ', () => {
    setPendingShareToken('token-a');
    consumePendingShareToken();

    expect(consumePendingShareToken()).toBeNull();
  });

  it('何も保存していなければ null', () => {
    expect(consumePendingShareToken()).toBeNull();
  });

  it('あとから保存した値で上書きされる', () => {
    setPendingShareToken('token-a');
    setPendingShareToken('token-b');

    expect(consumePendingShareToken()).toBe('token-b');
  });
});
