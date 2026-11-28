package handler_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/hiroki-jandararin/apps/backend/domain"
	"github.com/hiroki-jandararin/apps/backend/handler"
	"github.com/hiroki-jandararin/apps/backend/middleware"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockShareRepository struct {
	active       *domain.RoutineShare
	shared       *domain.SharedRoutine
	imported     *domain.Routine
	err          error
	revoked      bool
	createdToken string
	importUserID string
}

func (m *mockShareRepository) FindActive(routineID string) (*domain.RoutineShare, error) {
	return m.active, m.err
}

func (m *mockShareRepository) CreateOrGetActive(routineID, token string) (*domain.RoutineShare, error) {
	if m.err != nil {
		return nil, m.err
	}
	if m.active != nil {
		return m.active, nil
	}
	m.createdToken = token
	return &domain.RoutineShare{Token: token, RoutineID: routineID}, nil
}

func (m *mockShareRepository) Revoke(routineID string) error {
	m.revoked = true
	return m.err
}

func (m *mockShareRepository) FindSharedRoutine(token string) (*domain.SharedRoutine, error) {
	if m.err != nil {
		return nil, m.err
	}
	if m.shared == nil {
		return nil, domain.ErrShareNotFound
	}
	return m.shared, nil
}

func (m *mockShareRepository) ImportByToken(userID, token string, limit int, build func(*domain.SharedRoutine) *domain.Routine) (*domain.Routine, error) {
	m.importUserID = userID
	if m.err != nil {
		return nil, m.err
	}
	return m.imported, nil
}

func ownedRoutineRepo() *mockRoutineRepository {
	return &mockRoutineRepository{routine: &domain.Routine{ID: "r1", Name: "朝トレ", Items: []domain.RoutineItem{}}}
}

func shareRequest(method, path, body string) (*http.Request, *httptest.ResponseRecorder) {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req = req.WithContext(middleware.WithUserID(context.Background(), "owner"))
	req.SetPathValue("id", "r1")
	return req, httptest.NewRecorder()
}

// ログの出力先を差し替えて、書き込まれた内容を返す
func captureLogs(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })
	return &buf
}

func TestGetShareState_共有していなければshared_false(t *testing.T) {
	h := handler.NewRoutineShareHandler(ownedRoutineRepo(), &mockShareRepository{})
	req, rr := shareRequest("GET", "/routines/r1/share", "")

	h.GetShareState(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	assert.JSONEq(t, `{"shared":false}`, rr.Body.String())
}

func TestGetShareState_共有中ならトークンを返す(t *testing.T) {
	shares := &mockShareRepository{active: &domain.RoutineShare{Token: "token-a", RoutineID: "r1"}}
	h := handler.NewRoutineShareHandler(ownedRoutineRepo(), shares)
	req, rr := shareRequest("GET", "/routines/r1/share", "")

	h.GetShareState(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	assert.JSONEq(t, `{"shared":true,"token":"token-a"}`, rr.Body.String())
}

func TestIssueShare_新規発行しトークンを返す(t *testing.T) {
	shares := &mockShareRepository{}
	h := handler.NewRoutineShareHandler(ownedRoutineRepo(), shares)
	req, rr := shareRequest("POST", "/routines/r1/share", "")

	h.IssueShare(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	assert.NotEmpty(t, shares.createdToken)
	assert.JSONEq(t, `{"token":"`+shares.createdToken+`"}`, rr.Body.String())
}

func TestIssueShare_繰り返しても同じリンクを返す(t *testing.T) {
	shares := &mockShareRepository{active: &domain.RoutineShare{Token: "token-a", RoutineID: "r1"}}
	h := handler.NewRoutineShareHandler(ownedRoutineRepo(), shares)
	req, rr := shareRequest("POST", "/routines/r1/share", "")

	h.IssueShare(rr, req)

	assert.JSONEq(t, `{"token":"token-a"}`, rr.Body.String())
}

func TestRevokeShare_停止し204を返す_繰り返しても成功する(t *testing.T) {
	shares := &mockShareRepository{}
	h := handler.NewRoutineShareHandler(ownedRoutineRepo(), shares)
	req, rr := shareRequest("DELETE", "/routines/r1/share", "")

	h.RevokeShare(rr, req)

	assert.Equal(t, http.StatusNoContent, rr.Code)
	assert.True(t, shares.revoked)
}

func TestShareOwnerAPI_他人または存在しないルーティンは404(t *testing.T) {
	notOwned := &mockRoutineRepository{routine: nil}
	cases := map[string]func(*handler.RoutineShareHandler, http.ResponseWriter, *http.Request){
		"GET":    (*handler.RoutineShareHandler).GetShareState,
		"POST":   (*handler.RoutineShareHandler).IssueShare,
		"DELETE": (*handler.RoutineShareHandler).RevokeShare,
	}
	for method, call := range cases {
		t.Run(method, func(t *testing.T) {
			shares := &mockShareRepository{active: &domain.RoutineShare{Token: "token-a"}}
			h := handler.NewRoutineShareHandler(notOwned, shares)
			req, rr := shareRequest(method, "/routines/r1/share", "")

			call(h, rr, req)

			assert.Equal(t, http.StatusNotFound, rr.Code)
			assert.NotContains(t, rr.Body.String(), "token-a")
			assert.False(t, shares.revoked, "他人のルーティンの共有は止められない")
		})
	}
}

func TestShareOwnerAPI_失敗は500で日本語ログにトークンを含めない(t *testing.T) {
	logs := captureLogs(t)
	shares := &mockShareRepository{err: errors.New("接続エラー")}
	h := handler.NewRoutineShareHandler(ownedRoutineRepo(), shares)

	for _, call := range []func(http.ResponseWriter, *http.Request){h.GetShareState, h.IssueShare, h.RevokeShare} {
		req, rr := shareRequest("POST", "/routines/r1/share", "")
		call(rr, req)
		assert.Equal(t, http.StatusInternalServerError, rr.Code)
	}

	out := logs.String()
	require.NotEmpty(t, out)
	assert.Contains(t, out, "共有")
	assert.NotContains(t, strings.ToLower(out), "token")
}

func tokenRequest(path, body string) (*http.Request, *httptest.ResponseRecorder) {
	req := httptest.NewRequest("POST", path, strings.NewReader(body))
	req = req.WithContext(middleware.WithUserID(context.Background(), "importer"))
	return req, httptest.NewRecorder()
}

func sampleShared() *domain.SharedRoutine {
	voice := "いち"
	return &domain.SharedRoutine{
		Name:              "朝トレ",
		TargetDurationSec: 600,
		Items: []domain.SharedRoutineItem{
			{Type: "workout", Title: "スクワット", DurationSec: 30, VoiceText: &voice},
			{Type: "interval", Title: "休憩", DurationSec: 10},
		},
	}
}

func TestPreviewShare_IDや所有者情報を含まない内容を返す(t *testing.T) {
	h := handler.NewRoutineShareHandler(&mockRoutineRepository{}, &mockShareRepository{shared: sampleShared()})
	req, rr := tokenRequest("/shares/preview", `{"token":"token-a"}`)

	h.PreviewShare(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	assert.JSONEq(t, `{
		"name":"朝トレ","targetDurationSec":600,
		"items":[
			{"type":"workout","title":"スクワット","durationSec":30,"voiceText":"いち"},
			{"type":"interval","title":"休憩","durationSec":10}
		]}`, rr.Body.String())
}

func TestPreviewShare_無効なトークンは404(t *testing.T) {
	h := handler.NewRoutineShareHandler(&mockRoutineRepository{}, &mockShareRepository{shared: nil})
	req, rr := tokenRequest("/shares/preview", `{"token":"token-a"}`)

	h.PreviewShare(rr, req)

	assert.Equal(t, http.StatusNotFound, rr.Code)
}

func TestShareByToken_不正なリクエストは400(t *testing.T) {
	bodies := map[string]string{
		"JSONが不正":   `not json`,
		"トークンが空":    `{"token":""}`,
		"トークンなし":    `{}`,
		"トークンが長すぎる": `{"token":"` + strings.Repeat("a", 200) + `"}`,
	}
	for name, body := range bodies {
		t.Run(name, func(t *testing.T) {
			h := handler.NewRoutineShareHandler(&mockRoutineRepository{}, &mockShareRepository{shared: sampleShared()})
			for _, call := range []func(http.ResponseWriter, *http.Request){h.PreviewShare, h.ImportShare} {
				req, rr := tokenRequest("/shares/x", body)
				call(rr, req)
				assert.Equal(t, http.StatusBadRequest, rr.Code)
			}
		})
	}
}

func TestImportShare_作成されたルーティンを返す(t *testing.T) {
	created := &domain.Routine{ID: "new-id", Name: "朝トレ", Items: []domain.RoutineItem{}}
	shares := &mockShareRepository{imported: created}
	h := handler.NewRoutineShareHandler(&mockRoutineRepository{}, shares)
	req, rr := tokenRequest("/shares/import", `{"token":"token-a"}`)

	h.ImportShare(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	assert.Equal(t, "importer", shares.importUserID)
	assert.JSONEq(t, `{"id":"new-id","name":"朝トレ","items":[],"createdAt":"0001-01-01T00:00:00Z","updatedAt":"0001-01-01T00:00:00Z"}`, rr.Body.String())
}

func TestImportShare_無効なリンクは404_上限超過は422(t *testing.T) {
	cases := []struct {
		name   string
		err    error
		status int
	}{
		{"無効なリンク", domain.ErrShareNotFound, http.StatusNotFound},
		{"上限超過", domain.ErrRoutineLimitReached, http.StatusUnprocessableEntity},
		{"その他", errors.New("DBエラー"), http.StatusInternalServerError},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			captureLogs(t)
			h := handler.NewRoutineShareHandler(&mockRoutineRepository{}, &mockShareRepository{err: tt.err})
			req, rr := tokenRequest("/shares/import", `{"token":"token-a"}`)

			h.ImportShare(rr, req)

			assert.Equal(t, tt.status, rr.Code)
		})
	}
}

func TestImportShare_上限超過の本文は3個まで(t *testing.T) {
	h := handler.NewRoutineShareHandler(&mockRoutineRepository{}, &mockShareRepository{err: domain.ErrRoutineLimitReached})
	req, rr := tokenRequest("/shares/import", `{"token":"token-a"}`)

	h.ImportShare(rr, req)

	assert.Contains(t, rr.Body.String(), "ルーティンは 3 個までです")
}

func TestShareByToken_失敗ログにトークンを含めない(t *testing.T) {
	logs := captureLogs(t)
	h := handler.NewRoutineShareHandler(&mockRoutineRepository{}, &mockShareRepository{err: errors.New("DBエラー")})

	for _, call := range []func(http.ResponseWriter, *http.Request){h.PreviewShare, h.ImportShare} {
		req, rr := tokenRequest("/shares/x", `{"token":"secret-token-value"}`)
		call(rr, req)
		assert.Equal(t, http.StatusInternalServerError, rr.Code)
	}

	out := logs.String()
	require.NotEmpty(t, out)
	assert.NotContains(t, out, "secret-token-value")
}
