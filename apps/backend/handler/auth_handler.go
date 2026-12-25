package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/hiroki-jandararin/apps/backend/middleware"
)

var ErrInvalidCredentials = errors.New("認証情報が正しくありません")
var ErrEmailAlreadyExists = errors.New("メールアドレスはすでに登録されています")
var ErrInvalidEmail = errors.New("メールアドレスの形式が正しくありません")
var ErrRateLimitExceeded = errors.New("しばらく時間をおいてから再試行してください")
var ErrEmailNotConfirmed = errors.New("メールアドレスの確認が完了していません")
var ErrInvalidRecoveryToken = errors.New("再設定リンクが無効または期限切れです")
var ErrWeakPassword = errors.New("パスワードが要件を満たしていません")

// 同じアドレスへの再設定要求が多い場合のエラー。登録有無を推測されないよう、呼び出し側は成功と同じ応答にする
var ErrAddressRateLimited = errors.New("同じアドレスへの再設定要求が多すぎます")

type AuthClient interface {
	SignIn(email, password string) (string, error)
	SignUp(email, password, redirectTo string) error
	DeleteUser(userID string) error
	RecoverPassword(email, redirectTo string) error
	UpdatePassword(accessToken, newPassword string) error
}

type AuthHandler struct {
	client AuthClient
}

func NewAuthHandler(client AuthClient) *AuthHandler {
	return &AuthHandler{client: client}
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "リクエストの形式が正しくありません", http.StatusBadRequest)
		return
	}

	token, err := h.client.SignIn(req.Email, req.Password)
	if err != nil {
		if errors.Is(err, ErrInvalidCredentials) {
			http.Error(w, "メールアドレスまたはパスワードが正しくありません", http.StatusUnauthorized)
			return
		}
		if errors.Is(err, ErrEmailNotConfirmed) {
			http.Error(w, "メールアドレスの確認が完了していません", http.StatusForbidden)
			return
		}
		http.Error(w, "サーバーエラーが発生しました", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"accessToken": token})
}

func (h *AuthHandler) GetMe(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"userId": userID})
}

func (h *AuthHandler) DeleteAccount(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())
	if err := h.client.DeleteUser(userID); err != nil {
		http.Error(w, "サーバーエラーが発生しました", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email      string `json:"email"`
		Password   string `json:"password"`
		RedirectTo string `json:"redirect_to"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "リクエストの形式が正しくありません", http.StatusBadRequest)
		return
	}

	if err := h.client.SignUp(req.Email, req.Password, req.RedirectTo); err != nil {
		if errors.Is(err, ErrEmailAlreadyExists) {
			http.Error(w, "このメールアドレスはすでに登録されています", http.StatusConflict)
			return
		}
		if errors.Is(err, ErrInvalidEmail) {
			http.Error(w, "メールアドレスの形式が正しくありません", http.StatusBadRequest)
			return
		}
		if errors.Is(err, ErrRateLimitExceeded) {
			http.Error(w, "しばらく時間をおいてから再試行してください", http.StatusTooManyRequests)
			return
		}
		http.Error(w, "サーバーエラーが発生しました", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

// 再設定メールの送信を要求する。登録の有無によらず、受理したら同じ 202 を返す
func (h *AuthHandler) ForgotPassword(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email      string `json:"email"`
		RedirectTo string `json:"redirect_to"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "リクエストの形式が正しくありません", http.StatusBadRequest)
		return
	}

	email := strings.TrimSpace(req.Email)
	if email == "" || !strings.Contains(email, "@") {
		http.Error(w, "メールアドレスの形式が正しくありません", http.StatusBadRequest)
		return
	}
	if !IsAllowedRedirect(req.RedirectTo) {
		http.Error(w, "リクエストの形式が正しくありません", http.StatusBadRequest)
		return
	}

	err := h.client.RecoverPassword(email, req.RedirectTo)
	switch {
	case err == nil, errors.Is(err, ErrAddressRateLimited):
		w.WriteHeader(http.StatusAccepted)
	case errors.Is(err, ErrRateLimitExceeded):
		http.Error(w, "しばらく時間をおいてから再試行してください", http.StatusTooManyRequests)
	case errors.Is(err, ErrInvalidEmail):
		http.Error(w, "メールアドレスの形式が正しくありません", http.StatusBadRequest)
	default:
		slog.Error("再設定メールの送信に失敗しました", "error", err)
		http.Error(w, "サーバーエラーが発生しました", http.StatusInternalServerError)
	}
}

// 再設定リンクで得たトークンを使って、新しいパスワードに更新する
func (h *AuthHandler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	authHeader := r.Header.Get("Authorization")
	if !strings.HasPrefix(authHeader, "Bearer ") || strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer ")) == "" {
		http.Error(w, "再設定リンクが無効または期限切れです", http.StatusUnauthorized)
		return
	}
	token := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))

	var req struct {
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Password == "" {
		http.Error(w, "リクエストの形式が正しくありません", http.StatusBadRequest)
		return
	}

	err := h.client.UpdatePassword(token, req.Password)
	switch {
	case err == nil:
		w.WriteHeader(http.StatusNoContent)
	case errors.Is(err, ErrInvalidRecoveryToken):
		http.Error(w, "再設定リンクが無効または期限切れです", http.StatusUnauthorized)
	case errors.Is(err, ErrWeakPassword):
		http.Error(w, "パスワードが要件を満たしていません", http.StatusBadRequest)
	default:
		slog.Error("パスワードの更新に失敗しました", "error", err)
		http.Error(w, "サーバーエラーが発生しました", http.StatusInternalServerError)
	}
}
