import { parseRecoveryUrl } from '../features/auth/recoveryLink';

const BASE = 'quickfit://auth/reset-password';

describe('parseRecoveryUrl', () => {
  it('再設定リンクのフラグメントからアクセストークンを取り出す', () => {
    expect(parseRecoveryUrl(`${BASE}#access_token=abc.def&refresh_token=r&expires_in=3600&type=recovery`)).toEqual({
      kind: 'token',
      accessToken: 'abc.def',
    });
  });

  it('開発用スキームでも取り出せる', () => {
    expect(parseRecoveryUrl('quickfit-dev://auth/reset-password#access_token=abc&type=recovery')).toEqual({
      kind: 'token',
      accessToken: 'abc',
    });
  });

  it('URL エンコードされた値をデコードする', () => {
    expect(parseRecoveryUrl(`${BASE}#access_token=a%2Bb&type=recovery`)).toEqual({
      kind: 'token',
      accessToken: 'a+b',
    });
  });

  it('期限切れ・使用済みのエラーは expired', () => {
    expect(
      parseRecoveryUrl(`${BASE}#error=access_denied&error_code=otp_expired&error_description=Email+link+is+invalid+or+has+expired`),
    ).toEqual({ kind: 'expired' });
  });

  it('その他のエラー付きの URL も expired（続行できない）', () => {
    expect(parseRecoveryUrl(`${BASE}#error=access_denied`)).toEqual({ kind: 'expired' });
  });

  it.each([
    ['null', null],
    ['空文字', ''],
    ['フラグメントなし', BASE],
    ['トークンなし', `${BASE}#type=recovery`],
    ['再設定以外の種別', `${BASE}#access_token=abc&type=signup`],
    ['種別なし', `${BASE}#access_token=abc`],
    ['トークンが空', `${BASE}#access_token=&type=recovery`],
  ])('%s は invalid', (_name, url) => {
    expect(parseRecoveryUrl(url)).toEqual({ kind: 'invalid' });
  });
});
