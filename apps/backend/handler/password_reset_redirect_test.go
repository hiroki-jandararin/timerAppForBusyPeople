package handler_test

import (
	"testing"

	"github.com/hiroki-jandararin/apps/backend/handler"
	"github.com/stretchr/testify/assert"
)

func TestIsAllowedRedirect(t *testing.T) {
	cases := []struct {
		name string
		url  string
		want bool
	}{
		{"本番スキーム", "quickfit://auth/reset-password", true},
		{"開発スキーム", "quickfit-dev://auth/reset-password", true},
		{"空", "", false},
		{"外部のhttps", "https://evil.example/reset", false},
		{"別アプリのスキーム", "otherapp://auth/reset-password", false},
		{"スキームなし", "auth/reset-password", false},
		{"不正な形式", "://", false},
		{"大文字のスキームも許可", "QuickFit://auth/reset-password", true},
		{"スキームを装う文字列", "https://quickfit://evil", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.want, handler.IsAllowedRedirect(c.url))
		})
	}
}
