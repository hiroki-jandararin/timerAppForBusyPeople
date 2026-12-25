package handler_test

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/hiroki-jandararin/apps/backend/handler"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// 実際の認証基盤（staging 等）に接続して確認するテスト。通常の実行ではスキップする。
//
//	SUPABASE_LIVE_TEST=1 SUPABASE_URL=... SUPABASE_ANON_KEY=... go test ./handler -run Live -v
//
// 追加で次の環境変数があれば、対応するテストも実行する。
//
//	LIVE_REGISTERED_EMAIL         … 登録済みのアドレス
//	LIVE_UNCONFIRMED_EMAIL / LIVE_UNCONFIRMED_PASSWORD … メール未認証のアカウント
//
// 再設定メールが実際に送信されるため、自分が受信できるアドレスだけを指定すること。
func liveClient(t *testing.T) *handler.SupabaseAuthClient {
	t.Helper()
	if os.Getenv("SUPABASE_LIVE_TEST") != "1" {
		t.Skip("SUPABASE_LIVE_TEST=1 のときだけ実行する")
	}
	url, anon := os.Getenv("SUPABASE_URL"), os.Getenv("SUPABASE_ANON_KEY")
	require.NotEmpty(t, url, "SUPABASE_URL が必要")
	require.NotEmpty(t, anon, "SUPABASE_ANON_KEY が必要")
	return handler.NewSupabaseAuthClient(url, anon, "")
}

const liveRedirect = "quickfit-dev://auth/reset-password"

func TestLive_Recover_未登録アドレスでも成功と同じ扱いになる(t *testing.T) {
	c := liveClient(t)
	unknown := fmt.Sprintf("no-such-user-%d@example.com", time.Now().UnixNano())

	err := c.RecoverPassword(unknown, liveRedirect)

	assert.NoError(t, err)
}

func TestLive_Recover_登録済みアドレスは成功かアドレス単位の制限のどちらか(t *testing.T) {
	c := liveClient(t)
	email := os.Getenv("LIVE_REGISTERED_EMAIL")
	if email == "" {
		t.Skip("LIVE_REGISTERED_EMAIL が未設定")
	}

	err := c.RecoverPassword(email, liveRedirect)

	// どちらも API 側では 202 に揃えるため、未登録の場合と区別できない
	if err != nil {
		assert.ErrorIs(t, err, handler.ErrAddressRateLimited)
	}
}

func TestLive_SignIn_メール未認証なら専用のエラーになる(t *testing.T) {
	c := liveClient(t)
	email, password := os.Getenv("LIVE_UNCONFIRMED_EMAIL"), os.Getenv("LIVE_UNCONFIRMED_PASSWORD")
	if email == "" || password == "" {
		t.Skip("LIVE_UNCONFIRMED_EMAIL / LIVE_UNCONFIRMED_PASSWORD が未設定")
	}

	_, err := c.SignIn(email, password)

	assert.ErrorIs(t, err, handler.ErrEmailNotConfirmed)
}
