package handler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
)

type SupabaseAuthClient struct {
	supabaseURL    string
	anonKey        string
	serviceRoleKey string
	httpClient     *http.Client
}

func NewSupabaseAuthClient(supabaseURL, anonKey, serviceRoleKey string) *SupabaseAuthClient {
	return &SupabaseAuthClient{
		supabaseURL:    supabaseURL,
		anonKey:        anonKey,
		serviceRoleKey: serviceRoleKey,
		httpClient:     &http.Client{},
	}
}

func (c *SupabaseAuthClient) SignIn(email, password string) (string, error) {
	body, _ := json.Marshal(map[string]string{"email": email, "password": password})
	req, err := http.NewRequest("POST", fmt.Sprintf("%s/auth/v1/token?grant_type=password", c.supabaseURL), bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("apikey", c.anonKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusBadRequest || resp.StatusCode == http.StatusUnauthorized {
		respBody, _ := io.ReadAll(resp.Body)
		if supabaseErrorCode(respBody) == "email_not_confirmed" {
			return "", ErrEmailNotConfirmed
		}
		return "", ErrInvalidCredentials
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("認証サーバーエラー: %d", resp.StatusCode)
	}

	var result struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}
	return result.AccessToken, nil
}

func (c *SupabaseAuthClient) DeleteUser(userID string) error {
	url := fmt.Sprintf("%s/auth/v1/admin/users/%s", c.supabaseURL, userID)
	req, err := http.NewRequest("DELETE", url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.serviceRoleKey)
	req.Header.Set("apikey", c.serviceRoleKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		respBody, _ := io.ReadAll(resp.Body)
		slog.Error("Supabaseユーザー削除エラー", "status", resp.StatusCode, "body", string(respBody))
		return fmt.Errorf("ユーザー削除エラー: %d", resp.StatusCode)
	}
	return nil
}

func (c *SupabaseAuthClient) SignUp(email, password, redirectTo string) error {
	payload := map[string]any{"email": email, "password": password}
	if redirectTo != "" {
		payload["options"] = map[string]string{"email_redirect_to": redirectTo}
	}
	body, _ := json.Marshal(payload)
	req, err := http.NewRequest("POST", fmt.Sprintf("%s/auth/v1/signup", c.supabaseURL), bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("apikey", c.anonKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	// Supabaseはメール重複時に422を返す
	if resp.StatusCode == http.StatusUnprocessableEntity {
		return ErrEmailAlreadyExists
	}
	if resp.StatusCode == http.StatusBadRequest && supabaseErrorCode(respBody) == "email_address_invalid" {
		return ErrInvalidEmail
	}
	if resp.StatusCode == http.StatusTooManyRequests {
		return ErrRateLimitExceeded
	}
	if resp.StatusCode != http.StatusOK {
		slog.Error("Supabaseサインアップエラー", "status", resp.StatusCode, "body", string(respBody))
		return fmt.Errorf("認証サーバーエラー: %d", resp.StatusCode)
	}
	return nil
}

// 認証基盤のエラー応答から error_code を取り出す。読み取れなければ空文字を返す
func supabaseErrorCode(body []byte) string {
	var e struct {
		ErrorCode string `json:"error_code"`
	}
	if json.Unmarshal(body, &e) != nil {
		return ""
	}
	return e.ErrorCode
}

// 再設定メールの送信を依頼する。未登録のアドレスでも認証基盤は成功を返すため、nil になる
func (c *SupabaseAuthClient) RecoverPassword(email, redirectTo string) error {
	body, _ := json.Marshal(map[string]string{"email": email})
	endpoint := fmt.Sprintf("%s/auth/v1/recover?redirect_to=%s", c.supabaseURL, url.QueryEscape(redirectTo))
	req, err := http.NewRequest("POST", endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("apikey", c.anonKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	code := supabaseErrorCode(respBody)

	switch {
	case resp.StatusCode == http.StatusOK:
		return nil
	case resp.StatusCode == http.StatusTooManyRequests && code == "over_email_send_rate_limit":
		return ErrAddressRateLimited
	case resp.StatusCode == http.StatusTooManyRequests:
		return ErrRateLimitExceeded
	case resp.StatusCode == http.StatusBadRequest && code == "email_address_invalid":
		return ErrInvalidEmail
	}
	// 本文にはメールアドレスが含まれ得るため、ログにはステータスとエラーコードだけを残す
	slog.Error("Supabase再設定メール送信エラー", "status", resp.StatusCode, "error_code", code)
	return fmt.Errorf("認証サーバーエラー: %d", resp.StatusCode)
}

// 再設定リンクで得たトークンを使って、新しいパスワードに更新する
func (c *SupabaseAuthClient) UpdatePassword(accessToken, newPassword string) error {
	body, _ := json.Marshal(map[string]string{"password": newPassword})
	req, err := http.NewRequest("PUT", fmt.Sprintf("%s/auth/v1/user", c.supabaseURL), bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("apikey", c.anonKey)
	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	switch resp.StatusCode {
	case http.StatusOK:
		return nil
	case http.StatusUnauthorized, http.StatusForbidden:
		return ErrInvalidRecoveryToken
	case http.StatusUnprocessableEntity:
		return ErrWeakPassword
	}
	slog.Error("Supabaseパスワード更新エラー", "status", resp.StatusCode, "error_code", supabaseErrorCode(respBody))
	return fmt.Errorf("認証サーバーエラー: %d", resp.StatusCode)
}
