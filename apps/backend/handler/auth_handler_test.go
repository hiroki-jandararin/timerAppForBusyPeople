package handler_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/hiroki-jandararin/apps/backend/handler"
	"github.com/hiroki-jandararin/apps/backend/middleware"
	"github.com/stretchr/testify/assert"
)

type mockAuthClient struct {
	token              string
	err                error
	capturedRedirectTo string
	deletedUserID      string

	recoverErr        error
	recoverCalled     bool
	recoverEmail      string
	recoverRedirectTo string
	updateErr         error
	updateCalled      bool
	updateAccessToken string
	updateNewPassword string
}

func (m *mockAuthClient) SignIn(email, password string) (string, error) {
	return m.token, m.err
}

func (m *mockAuthClient) SignUp(email, password, redirectTo string) error {
	m.capturedRedirectTo = redirectTo
	return m.err
}

func (m *mockAuthClient) DeleteUser(userID string) error {
	m.deletedUserID = userID
	return m.err
}

func (m *mockAuthClient) RecoverPassword(email, redirectTo string) error {
	m.recoverCalled = true
	m.recoverEmail = email
	m.recoverRedirectTo = redirectTo
	return m.recoverErr
}

func (m *mockAuthClient) UpdatePassword(accessToken, newPassword string) error {
	m.updateCalled = true
	m.updateAccessToken = accessToken
	m.updateNewPassword = newPassword
	return m.updateErr
}

func TestLogin_Success(t *testing.T) {
	mock := &mockAuthClient{token: "test-access-token"}
	h := handler.NewAuthHandler(mock)

	body := `{"email":"test@example.com","password":"password123"}`
	req := httptest.NewRequest("POST", "/auth/login", strings.NewReader(body))
	rr := httptest.NewRecorder()

	h.Login(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	assert.JSONEq(t, `{"accessToken":"test-access-token"}`, rr.Body.String())
}

func TestLogin_InvalidBody_Returns400(t *testing.T) {
	mock := &mockAuthClient{}
	h := handler.NewAuthHandler(mock)

	req := httptest.NewRequest("POST", "/auth/login", strings.NewReader("invalid json"))
	rr := httptest.NewRecorder()

	h.Login(rr, req)

	assert.Equal(t, http.StatusBadRequest, rr.Code)
}

func TestLogin_AuthFailed_Returns401(t *testing.T) {
	mock := &mockAuthClient{err: handler.ErrInvalidCredentials}
	h := handler.NewAuthHandler(mock)

	body := `{"email":"test@example.com","password":"wrong"}`
	req := httptest.NewRequest("POST", "/auth/login", strings.NewReader(body))
	rr := httptest.NewRecorder()

	h.Login(rr, req)

	assert.Equal(t, http.StatusUnauthorized, rr.Code)
}

func TestRegister_Success(t *testing.T) {
	mock := &mockAuthClient{}
	h := handler.NewAuthHandler(mock)

	body := `{"email":"new@example.com","password":"password123"}`
	req := httptest.NewRequest("POST", "/auth/register", strings.NewReader(body))
	rr := httptest.NewRecorder()

	h.Register(rr, req)

	assert.Equal(t, http.StatusCreated, rr.Code)
}

func TestRegister_InvalidBody_Returns400(t *testing.T) {
	mock := &mockAuthClient{}
	h := handler.NewAuthHandler(mock)

	req := httptest.NewRequest("POST", "/auth/register", strings.NewReader("invalid json"))
	rr := httptest.NewRecorder()

	h.Register(rr, req)

	assert.Equal(t, http.StatusBadRequest, rr.Code)
}

func TestRegister_EmailAlreadyExists_Returns409(t *testing.T) {
	mock := &mockAuthClient{err: handler.ErrEmailAlreadyExists}
	h := handler.NewAuthHandler(mock)

	body := `{"email":"existing@example.com","password":"password123"}`
	req := httptest.NewRequest("POST", "/auth/register", strings.NewReader(body))
	rr := httptest.NewRecorder()

	h.Register(rr, req)

	assert.Equal(t, http.StatusConflict, rr.Code)
}

func TestRegister_InvalidEmail_Returns400(t *testing.T) {
	mock := &mockAuthClient{err: handler.ErrInvalidEmail}
	h := handler.NewAuthHandler(mock)

	body := `{"email":"not-an-email","password":"password123"}`
	req := httptest.NewRequest("POST", "/auth/register", strings.NewReader(body))
	rr := httptest.NewRecorder()

	h.Register(rr, req)

	assert.Equal(t, http.StatusBadRequest, rr.Code)
}

func TestRegister_RateLimitExceeded_Returns429(t *testing.T) {
	mock := &mockAuthClient{err: handler.ErrRateLimitExceeded}
	h := handler.NewAuthHandler(mock)

	body := `{"email":"test@example.com","password":"password123"}`
	req := httptest.NewRequest("POST", "/auth/register", strings.NewReader(body))
	rr := httptest.NewRecorder()

	h.Register(rr, req)

	assert.Equal(t, http.StatusTooManyRequests, rr.Code)
}

func TestRegister_PassesRedirectTo(t *testing.T) {
	mock := &mockAuthClient{}
	h := handler.NewAuthHandler(mock)

	body := `{"email":"new@example.com","password":"password123","redirect_to":"quickfit://auth/callback"}`
	req := httptest.NewRequest("POST", "/auth/register", strings.NewReader(body))
	rr := httptest.NewRecorder()

	h.Register(rr, req)

	assert.Equal(t, http.StatusCreated, rr.Code)
	assert.Equal(t, "quickfit://auth/callback", mock.capturedRedirectTo)
}

func TestGetMe_ReturnsUserID(t *testing.T) {
	h := handler.NewAuthHandler(&mockAuthClient{})

	ctx := middleware.WithUserID(context.Background(), "user-123")
	req := httptest.NewRequest("GET", "/auth/me", nil).WithContext(ctx)
	rr := httptest.NewRecorder()

	h.GetMe(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	assert.JSONEq(t, `{"userId":"user-123"}`, rr.Body.String())
}

func TestDeleteAccount_Success(t *testing.T) {
	mock := &mockAuthClient{}
	h := handler.NewAuthHandler(mock)

	ctx := middleware.WithUserID(context.Background(), "user-123")
	req := httptest.NewRequest("DELETE", "/users/me", nil).WithContext(ctx)
	rr := httptest.NewRecorder()

	h.DeleteAccount(rr, req)

	assert.Equal(t, http.StatusNoContent, rr.Code)
	assert.Equal(t, "user-123", mock.deletedUserID)
}

func TestDeleteAccount_ServiceError_Returns500(t *testing.T) {
	mock := &mockAuthClient{err: errors.New("削除失敗")}
	h := handler.NewAuthHandler(mock)

	ctx := middleware.WithUserID(context.Background(), "user-123")
	req := httptest.NewRequest("DELETE", "/users/me", nil).WithContext(ctx)
	rr := httptest.NewRecorder()

	h.DeleteAccount(rr, req)

	assert.Equal(t, http.StatusInternalServerError, rr.Code)
}

func TestLogin_EmailNotConfirmed_Returns403(t *testing.T) {
	mock := &mockAuthClient{err: handler.ErrEmailNotConfirmed}
	h := handler.NewAuthHandler(mock)

	body := `{"email":"test@example.com","password":"password123"}`
	req := httptest.NewRequest("POST", "/auth/login", strings.NewReader(body))
	rr := httptest.NewRecorder()

	h.Login(rr, req)

	assert.Equal(t, http.StatusForbidden, rr.Code)
}

// --- パスワード再設定メールの送信要求 ---

const validRedirect = "quickfit://auth/reset-password"

func forgotPasswordRequest(body string) (*httptest.ResponseRecorder, *http.Request) {
	return httptest.NewRecorder(), httptest.NewRequest("POST", "/auth/forgot-password", strings.NewReader(body))
}

func TestForgotPassword_Success_Returns202(t *testing.T) {
	mock := &mockAuthClient{}
	h := handler.NewAuthHandler(mock)

	rr, req := forgotPasswordRequest(`{"email":"user@example.com","redirect_to":"` + validRedirect + `"}`)
	h.ForgotPassword(rr, req)

	assert.Equal(t, http.StatusAccepted, rr.Code)
	assert.True(t, mock.recoverCalled)
	assert.Equal(t, "user@example.com", mock.recoverEmail)
	assert.Equal(t, validRedirect, mock.recoverRedirectTo)
}

func TestForgotPassword_DevScheme_Returns202(t *testing.T) {
	mock := &mockAuthClient{}
	h := handler.NewAuthHandler(mock)

	rr, req := forgotPasswordRequest(`{"email":"user@example.com","redirect_to":"quickfit-dev://auth/reset-password"}`)
	h.ForgotPassword(rr, req)

	assert.Equal(t, http.StatusAccepted, rr.Code)
}

func TestForgotPassword_AddressRateLimited_Returns202(t *testing.T) {
	// アドレス単位の制限を 429 で返すと、登録有無が推測できてしまうため 202 に揃える
	mock := &mockAuthClient{recoverErr: handler.ErrAddressRateLimited}
	h := handler.NewAuthHandler(mock)

	rr, req := forgotPasswordRequest(`{"email":"user@example.com","redirect_to":"` + validRedirect + `"}`)
	h.ForgotPassword(rr, req)

	assert.Equal(t, http.StatusAccepted, rr.Code)
}

func TestForgotPassword_RateLimitExceeded_Returns429(t *testing.T) {
	mock := &mockAuthClient{recoverErr: handler.ErrRateLimitExceeded}
	h := handler.NewAuthHandler(mock)

	rr, req := forgotPasswordRequest(`{"email":"user@example.com","redirect_to":"` + validRedirect + `"}`)
	h.ForgotPassword(rr, req)

	assert.Equal(t, http.StatusTooManyRequests, rr.Code)
}

func TestForgotPassword_InvalidEmailFromAuthServer_Returns400(t *testing.T) {
	mock := &mockAuthClient{recoverErr: handler.ErrInvalidEmail}
	h := handler.NewAuthHandler(mock)

	rr, req := forgotPasswordRequest(`{"email":"user@example.com","redirect_to":"` + validRedirect + `"}`)
	h.ForgotPassword(rr, req)

	assert.Equal(t, http.StatusBadRequest, rr.Code)
}

func TestForgotPassword_UnexpectedError_Returns500(t *testing.T) {
	mock := &mockAuthClient{recoverErr: errors.New("認証サーバーエラー: 500")}
	h := handler.NewAuthHandler(mock)

	rr, req := forgotPasswordRequest(`{"email":"user@example.com","redirect_to":"` + validRedirect + `"}`)
	h.ForgotPassword(rr, req)

	assert.Equal(t, http.StatusInternalServerError, rr.Code)
}

func TestForgotPassword_BadRequests_Return400AndDoNotCallAuthServer(t *testing.T) {
	cases := map[string]string{
		"本文が不正":        `invalid json`,
		"メールが空":        `{"email":"","redirect_to":"` + validRedirect + `"}`,
		"メールに@がない":     `{"email":"not-an-email","redirect_to":"` + validRedirect + `"}`,
		"戻り先が空":        `{"email":"user@example.com"}`,
		"戻り先が外部のhttps": `{"email":"user@example.com","redirect_to":"https://evil.example/reset"}`,
		"戻り先が別スキーム":    `{"email":"user@example.com","redirect_to":"otherapp://auth/reset-password"}`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			mock := &mockAuthClient{}
			h := handler.NewAuthHandler(mock)

			rr, req := forgotPasswordRequest(body)
			h.ForgotPassword(rr, req)

			assert.Equal(t, http.StatusBadRequest, rr.Code)
			assert.False(t, mock.recoverCalled)
		})
	}
}

func TestForgotPassword_ResponseDoesNotDependOnRegistration(t *testing.T) {
	// 成功時と、アドレス単位の制限時で、ステータスと本文が同一であること
	body := `{"email":"user@example.com","redirect_to":"` + validRedirect + `"}`

	okRR, okReq := forgotPasswordRequest(body)
	handler.NewAuthHandler(&mockAuthClient{}).ForgotPassword(okRR, okReq)

	limitedRR, limitedReq := forgotPasswordRequest(body)
	handler.NewAuthHandler(&mockAuthClient{recoverErr: handler.ErrAddressRateLimited}).ForgotPassword(limitedRR, limitedReq)

	assert.Equal(t, okRR.Code, limitedRR.Code)
	assert.Equal(t, okRR.Body.String(), limitedRR.Body.String())
}

// --- 新しいパスワードの更新 ---

func resetPasswordRequest(authHeader, body string) (*httptest.ResponseRecorder, *http.Request) {
	req := httptest.NewRequest("POST", "/auth/reset-password", strings.NewReader(body))
	if authHeader != "" {
		req.Header.Set("Authorization", authHeader)
	}
	return httptest.NewRecorder(), req
}

func TestResetPassword_Success_Returns204(t *testing.T) {
	mock := &mockAuthClient{}
	h := handler.NewAuthHandler(mock)

	rr, req := resetPasswordRequest("Bearer recovery-token", `{"password":"new-password-123"}`)
	h.ResetPassword(rr, req)

	assert.Equal(t, http.StatusNoContent, rr.Code)
	assert.Equal(t, "recovery-token", mock.updateAccessToken)
	assert.Equal(t, "new-password-123", mock.updateNewPassword)
}

func TestResetPassword_MissingOrMalformedToken_Returns401(t *testing.T) {
	for name, header := range map[string]string{
		"ヘッダーなし":     "",
		"Bearerではない": "Basic abc",
		"トークンが空":     "Bearer ",
	} {
		t.Run(name, func(t *testing.T) {
			mock := &mockAuthClient{}
			h := handler.NewAuthHandler(mock)

			rr, req := resetPasswordRequest(header, `{"password":"new-password-123"}`)
			h.ResetPassword(rr, req)

			assert.Equal(t, http.StatusUnauthorized, rr.Code)
			assert.False(t, mock.updateCalled)
		})
	}
}

func TestResetPassword_InvalidToken_Returns401(t *testing.T) {
	mock := &mockAuthClient{updateErr: handler.ErrInvalidRecoveryToken}
	h := handler.NewAuthHandler(mock)

	rr, req := resetPasswordRequest("Bearer expired", `{"password":"new-password-123"}`)
	h.ResetPassword(rr, req)

	assert.Equal(t, http.StatusUnauthorized, rr.Code)
}

func TestResetPassword_WeakPassword_Returns400(t *testing.T) {
	mock := &mockAuthClient{updateErr: handler.ErrWeakPassword}
	h := handler.NewAuthHandler(mock)

	rr, req := resetPasswordRequest("Bearer recovery-token", `{"password":"123"}`)
	h.ResetPassword(rr, req)

	assert.Equal(t, http.StatusBadRequest, rr.Code)
}

func TestResetPassword_BadBody_Returns400AndDoesNotCallAuthServer(t *testing.T) {
	for name, body := range map[string]string{
		"本文が不正":   `invalid json`,
		"パスワードが空": `{"password":""}`,
	} {
		t.Run(name, func(t *testing.T) {
			mock := &mockAuthClient{}
			h := handler.NewAuthHandler(mock)

			rr, req := resetPasswordRequest("Bearer recovery-token", body)
			h.ResetPassword(rr, req)

			assert.Equal(t, http.StatusBadRequest, rr.Code)
			assert.False(t, mock.updateCalled)
		})
	}
}

func TestResetPassword_UnexpectedError_Returns500(t *testing.T) {
	mock := &mockAuthClient{updateErr: errors.New("認証サーバーエラー: 500")}
	h := handler.NewAuthHandler(mock)

	rr, req := resetPasswordRequest("Bearer recovery-token", `{"password":"new-password-123"}`)
	h.ResetPassword(rr, req)

	assert.Equal(t, http.StatusInternalServerError, rr.Code)
}

// --- ログに機密情報を出さない ---

func TestForgotPassword_DoesNotLogSensitiveValues(t *testing.T) {
	logs := captureLogs(t)
	mock := &mockAuthClient{recoverErr: errors.New("認証サーバーエラー: 500")}
	h := handler.NewAuthHandler(mock)

	rr, req := forgotPasswordRequest(`{"email":"secret-user@example.com","redirect_to":"` + validRedirect + `"}`)
	h.ForgotPassword(rr, req)

	assert.Equal(t, http.StatusInternalServerError, rr.Code)
	assert.NotEmpty(t, logs.String(), "失敗はログに残す")
	assert.NotContains(t, logs.String(), "secret-user@example.com")
}

func TestResetPassword_DoesNotLogSensitiveValues(t *testing.T) {
	logs := captureLogs(t)
	mock := &mockAuthClient{updateErr: errors.New("認証サーバーエラー: 500")}
	h := handler.NewAuthHandler(mock)

	rr, req := resetPasswordRequest("Bearer secret-recovery-token", `{"password":"secret-new-password"}`)
	h.ResetPassword(rr, req)

	assert.Equal(t, http.StatusInternalServerError, rr.Code)
	assert.NotEmpty(t, logs.String(), "失敗はログに残す")
	assert.NotContains(t, logs.String(), "secret-recovery-token")
	assert.NotContains(t, logs.String(), "secret-new-password")
}
