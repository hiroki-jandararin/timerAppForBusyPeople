export type RecoveryLinkResult =
  | { kind: 'token'; accessToken: string }
  | { kind: 'expired' }
  | { kind: 'invalid' };

function parseFragment(url: string): Record<string, string> {
  const hashIndex = url.indexOf('#');
  if (hashIndex < 0) return {};
  const params: Record<string, string> = {};
  for (const pair of url.slice(hashIndex + 1).split('&')) {
    if (!pair) continue;
    const eq = pair.indexOf('=');
    const rawKey = eq < 0 ? pair : pair.slice(0, eq);
    const rawValue = eq < 0 ? '' : pair.slice(eq + 1);
    try {
      params[decodeURIComponent(rawKey)] = decodeURIComponent(rawValue.replace(/\+/g, ' '));
    } catch {
      // 不正なエンコードは無視する
    }
  }
  return params;
}

// 再設定メールのリンクから開かれた URL を解析する。トークンはログや保存先に出さない
export function parseRecoveryUrl(url: string | null): RecoveryLinkResult {
  if (!url) return { kind: 'invalid' };
  const params = parseFragment(url);
  if (params.error || params.error_code) return { kind: 'expired' };
  if (params.type === 'recovery' && params.access_token) {
    return { kind: 'token', accessToken: params.access_token };
  }
  return { kind: 'invalid' };
}
