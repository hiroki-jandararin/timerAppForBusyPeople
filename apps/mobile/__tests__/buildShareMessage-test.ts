import { buildShareMessage } from '../features/sharing/buildShareMessage';

describe('buildShareMessage', () => {
  it('本文にルーティン名とリンクが含まれる', () => {
    const { message, url } = buildShareMessage('朝トレ', 'quickfit://share/token-a');

    expect(message).toContain('朝トレ');
    expect(message).toContain('quickfit://share/token-a');
    expect(url).toBe('quickfit://share/token-a');
  });
});
