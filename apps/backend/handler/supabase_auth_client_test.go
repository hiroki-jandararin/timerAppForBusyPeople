package handler_test

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hiroki-jandararin/apps/backend/handler"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type capturedRequest struct {
	method string
	path   string
	query  map[string][]string
	header http.Header
	body   map[string]any
}

// 認証基盤の模擬サーバー。指定した応答を返し、受け取ったリクエストを記録する
func newFakeSupabase(t *testing.T, status int, respBody string) (*handler.SupabaseAuthClient, *capturedRequest) {
	t.Helper()
	captured := &capturedRequest{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		captured.method = r.Method
		captured.path = r.URL.Path
		captured.query = r.URL.Query()
		captured.header = r.Header.Clone()
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &captured.body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(respBody))
	}))
	t.Cleanup(srv.Close)
	return handler.NewSupabaseAuthClient(srv.URL, "anon-key", "service-key"), captured
}

// --- SignIn ---

func TestSupabaseSignIn_Success(t *testing.T) {
	c, _ := newFakeSupabase(t, 200, `{"access_token":"tok"}`)

	token, err := c.SignIn("a@example.com", "pw")

	require.NoError(t, err)
	assert.Equal(t, "tok", token)
}

func TestSupabaseSignIn_EmailNotConfirmed(t *testing.T) {
	c, _ := newFakeSupabase(t, 400, `{"code":400,"error_code":"email_not_confirmed","msg":"Email not confirmed"}`)

	_, err := c.SignIn("a@example.com", "pw")

	assert.ErrorIs(t, err, handler.ErrEmailNotConfirmed)
}

func TestSupabaseSignIn_InvalidCredentials(t *testing.T) {
	c, _ := newFakeSupabase(t, 400, `{"code":400,"error_code":"invalid_credentials","msg":"Invalid login credentials"}`)

	_, err := c.SignIn("a@example.com", "pw")

	assert.ErrorIs(t, err, handler.ErrInvalidCredentials)
	assert.False(t, errors.Is(err, handler.ErrEmailNotConfirmed))
}

func TestSupabaseSignIn_UnparsableBadRequestIsInvalidCredentials(t *testing.T) {
	c, _ := newFakeSupabase(t, 400, `not json`)

	_, err := c.SignIn("a@example.com", "pw")

	assert.ErrorIs(t, err, handler.ErrInvalidCredentials)
}

// --- RecoverPassword ---

func TestSupabaseRecoverPassword_Success(t *testing.T) {
	c, got := newFakeSupabase(t, 200, `{}`)

	err := c.RecoverPassword("a@example.com", "quickfit://auth/reset-password")

	require.NoError(t, err)
	assert.Equal(t, "POST", got.method)
	assert.Equal(t, "/auth/v1/recover", got.path)
	assert.Equal(t, []string{"quickfit://auth/reset-password"}, got.query["redirect_to"])
	assert.Equal(t, "anon-key", got.header.Get("apikey"))
	assert.Equal(t, "a@example.com", got.body["email"])
}

func TestSupabaseRecoverPassword_ErrorMapping(t *testing.T) {
	cases := []struct {
		name   string
		status int
		body   string
		want   error
	}{
		{"アドレス単位の制限", 429, `{"error_code":"over_email_send_rate_limit","msg":"..."}`, handler.ErrAddressRateLimited},
		{"IP単位の制限", 429, `{"error_code":"over_request_rate_limit","msg":"..."}`, handler.ErrRateLimitExceeded},
		{"コード不明の429はIP単位扱い", 429, `{}`, handler.ErrRateLimitExceeded},
		{"メール形式不正", 400, `{"error_code":"email_address_invalid","msg":"..."}`, handler.ErrInvalidEmail},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			client, _ := newFakeSupabase(t, c.status, c.body)

			err := client.RecoverPassword("a@example.com", "quickfit://auth/reset-password")

			assert.ErrorIs(t, err, c.want)
		})
	}
}

func TestSupabaseRecoverPassword_ServerError(t *testing.T) {
	c, _ := newFakeSupabase(t, 500, `{"msg":"boom"}`)

	err := c.RecoverPassword("a@example.com", "quickfit://auth/reset-password")

	require.Error(t, err)
	for _, typed := range []error{handler.ErrAddressRateLimited, handler.ErrRateLimitExceeded, handler.ErrInvalidEmail} {
		assert.False(t, errors.Is(err, typed))
	}
}

func TestSupabaseRecoverPassword_Unreachable(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	url := srv.URL
	srv.Close() // 接続不能の状態を作る
	c := handler.NewSupabaseAuthClient(url, "anon-key", "service-key")

	err := c.RecoverPassword("a@example.com", "quickfit://auth/reset-password")

	assert.Error(t, err)
}

// --- UpdatePassword ---

func TestSupabaseUpdatePassword_Success(t *testing.T) {
	c, got := newFakeSupabase(t, 200, `{"id":"u1"}`)

	err := c.UpdatePassword("recovery-token", "new-password-123")

	require.NoError(t, err)
	assert.Equal(t, "PUT", got.method)
	assert.Equal(t, "/auth/v1/user", got.path)
	assert.Equal(t, "Bearer recovery-token", got.header.Get("Authorization"))
	assert.Equal(t, "anon-key", got.header.Get("apikey"))
	assert.Equal(t, "new-password-123", got.body["password"])
}

func TestSupabaseUpdatePassword_ErrorMapping(t *testing.T) {
	cases := []struct {
		name   string
		status int
		body   string
		want   error
	}{
		{"トークン無効(401)", 401, `{"error_code":"bad_jwt"}`, handler.ErrInvalidRecoveryToken},
		{"トークン無効(403)", 403, `{"error_code":"session_not_found"}`, handler.ErrInvalidRecoveryToken},
		{"弱いパスワード", 422, `{"error_code":"weak_password"}`, handler.ErrWeakPassword},
		{"現パスワードと同じ", 422, `{"error_code":"same_password"}`, handler.ErrWeakPassword},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			client, _ := newFakeSupabase(t, c.status, c.body)

			err := client.UpdatePassword("recovery-token", "pw")

			assert.ErrorIs(t, err, c.want)
		})
	}
}

func TestSupabaseUpdatePassword_ServerError(t *testing.T) {
	c, _ := newFakeSupabase(t, 500, `{"msg":"boom"}`)

	err := c.UpdatePassword("recovery-token", "pw")

	require.Error(t, err)
	assert.False(t, errors.Is(err, handler.ErrInvalidRecoveryToken))
	assert.False(t, errors.Is(err, handler.ErrWeakPassword))
}
