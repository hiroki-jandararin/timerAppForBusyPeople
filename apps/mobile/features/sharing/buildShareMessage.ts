// 共有シートに渡す本文とリンク。リンクを含めた本文を、LINE などにそのまま送れるようにする
export function buildShareMessage(routineName: string, url: string): { message: string; url: string } {
  return {
    message: `QuickFit のルーティン「${routineName}」を共有します。\n${url}`,
    url,
  };
}
