package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/google/uuid"
	"github.com/hiroki-jandararin/apps/backend/domain"
	"github.com/hiroki-jandararin/apps/backend/middleware"
)

type RoutineShareHandler struct {
	routines domain.RoutineRepository
	shares   domain.RoutineShareRepository
}

func NewRoutineShareHandler(routines domain.RoutineRepository, shares domain.RoutineShareRepository) *RoutineShareHandler {
	return &RoutineShareHandler{routines: routines, shares: shares}
}

// 自分のルーティンだけを対象にする。他人・不存在は同じ 404 にして、存在を明かさない
// 戻り値が false のときは、レスポンスを書き込み済み
func (h *RoutineShareHandler) requireOwnedRoutine(w http.ResponseWriter, r *http.Request) (routineID string, ok bool) {
	userID := middleware.UserIDFromContext(r.Context())
	routineID = r.PathValue("id")
	routine, err := h.routines.FindByID(userID, routineID)
	if err != nil {
		slog.Error("共有対象のルーティン取得失敗", "routineID", routineID, "error", err)
		http.Error(w, "Failed to fetch routine", http.StatusInternalServerError)
		return "", false
	}
	if routine == nil {
		http.Error(w, "Routine not found", http.StatusNotFound)
		return "", false
	}
	return routineID, true
}

func (h *RoutineShareHandler) GetShareState(w http.ResponseWriter, r *http.Request) {
	routineID, ok := h.requireOwnedRoutine(w, r)
	if !ok {
		return
	}
	share, err := h.shares.FindActive(routineID)
	if err != nil {
		slog.Error("共有状態取得失敗", "routineID", routineID, "error", err)
		http.Error(w, "Failed to fetch share state", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if share == nil {
		json.NewEncoder(w).Encode(map[string]any{"shared": false})
		return
	}
	json.NewEncoder(w).Encode(map[string]any{"shared": true, "token": share.Token})
}

func (h *RoutineShareHandler) IssueShare(w http.ResponseWriter, r *http.Request) {
	routineID, ok := h.requireOwnedRoutine(w, r)
	if !ok {
		return
	}
	token, err := domain.GenerateShareToken()
	if err != nil {
		slog.Error("共有リンク発行失敗", "routineID", routineID, "error", err)
		http.Error(w, "Failed to issue share", http.StatusInternalServerError)
		return
	}
	share, err := h.shares.CreateOrGetActive(routineID, token)
	if err != nil {
		slog.Error("共有リンク発行失敗", "routineID", routineID, "error", err)
		http.Error(w, "Failed to issue share", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"token": share.Token})
}

func (h *RoutineShareHandler) RevokeShare(w http.ResponseWriter, r *http.Request) {
	routineID, ok := h.requireOwnedRoutine(w, r)
	if !ok {
		return
	}
	if err := h.shares.Revoke(routineID); err != nil {
		slog.Error("共有リンク停止失敗", "routineID", routineID, "error", err)
		http.Error(w, "Failed to revoke share", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// 共有トークンの長さの上限（発行するトークンは 43 文字）
const maxShareTokenLength = 128

type tokenRequest struct {
	Token string `json:"token"`
}

// トークンはパスやクエリではなく、ボディで受け取る。不正なら 400 を書き込んで false を返す
func decodeToken(w http.ResponseWriter, r *http.Request) (string, bool) {
	var req tokenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Token == "" || len(req.Token) > maxShareTokenLength {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return "", false
	}
	return req.Token, true
}

// ルーティン ID・アイテム ID・所有者情報を含まない、プレビュー用の形式
type sharedRoutinePreview struct {
	Name              string              `json:"name"`
	TargetDurationSec int                 `json:"targetDurationSec"`
	Items             []sharedPreviewItem `json:"items"`
}

type sharedPreviewItem struct {
	Type        string  `json:"type"`
	Title       string  `json:"title"`
	DurationSec int     `json:"durationSec"`
	VoiceText   *string `json:"voiceText,omitempty"`
}

func (h *RoutineShareHandler) PreviewShare(w http.ResponseWriter, r *http.Request) {
	token, ok := decodeToken(w, r)
	if !ok {
		return
	}
	shared, err := h.shares.FindSharedRoutine(token)
	if err != nil {
		if errors.Is(err, domain.ErrShareNotFound) {
			http.Error(w, "Share not found", http.StatusNotFound)
			return
		}
		slog.Error("共有プレビュー取得失敗", "error", err)
		http.Error(w, "Failed to fetch shared routine", http.StatusInternalServerError)
		return
	}

	preview := sharedRoutinePreview{
		Name:              shared.Name,
		TargetDurationSec: shared.TargetDurationSec,
		Items:             make([]sharedPreviewItem, 0, len(shared.Items)),
	}
	for _, item := range shared.Items {
		preview.Items = append(preview.Items, sharedPreviewItem{
			Type:        item.Type,
			Title:       item.Title,
			DurationSec: item.DurationSec,
			VoiceText:   item.VoiceText,
		})
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(preview)
}

func (h *RoutineShareHandler) ImportShare(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserIDFromContext(r.Context())
	token, ok := decodeToken(w, r)
	if !ok {
		return
	}
	routine, err := h.shares.ImportByToken(userID, token, domain.MaxRoutinesPerUser, func(src *domain.SharedRoutine) *domain.Routine {
		return domain.NewImportedRoutine(src, uuid.NewString)
	})
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrShareNotFound):
			http.Error(w, "Share not found", http.StatusNotFound)
		case errors.Is(err, domain.ErrRoutineLimitReached):
			http.Error(w, "ルーティンは 3 個までです", http.StatusUnprocessableEntity)
		default:
			slog.Error("共有の取り込み失敗", "userID", userID, "error", err)
			http.Error(w, "Failed to import routine", http.StatusInternalServerError)
		}
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(routine)
}
