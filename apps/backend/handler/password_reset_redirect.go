package handler

import (
	"net/url"
	"strings"
)

// 再設定リンクの戻り先として許可するアプリのスキーム（本番用・開発用）
var allowedRedirectSchemes = map[string]bool{
	"quickfit":     true,
	"quickfit-dev": true,
}

// 戻り先がアプリのスキームであるときだけ true を返す。外部サイトへの誘導を防ぐ
func IsAllowedRedirect(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	return allowedRedirectSchemes[strings.ToLower(u.Scheme)]
}
