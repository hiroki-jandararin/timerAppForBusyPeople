package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/hiroki-jandararin/apps/backend/handler"
	"github.com/hiroki-jandararin/apps/backend/middleware"
	"github.com/hiroki-jandararin/apps/backend/repository"
)

const (
	ownerA = "aaaaaaaa-0000-0000-0000-00000000000a"
	userB  = "bbbbbbbb-0000-0000-0000-00000000000b"
	userC  = "cccccccc-0000-0000-0000-00000000000c"
)

// 実 DB のリポジトリと本物のハンドラーをつなぐ。認証だけ、X-Test-User ヘッダーでユーザーを差し替える
func newShareFlowServer(t *testing.T) http.Handler {
	t.Helper()
	godotenv.Load(".env")
	db, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	require.NoError(t, err)

	cleanup := func() {
		for _, u := range []string{ownerA, userB, userC} {
			db.Exec(`DELETE FROM routines WHERE user_id = $1`, u)
		}
	}
	cleanup()
	t.Cleanup(func() {
		cleanup()
		db.Close()
	})

	routineRepo := repository.NewPostgresRoutineRepository(db)
	routineHandler := handler.NewRoutineHandler(routineRepo)
	shareHandler := handler.NewRoutineShareHandler(routineRepo, repository.NewPostgresRoutineShareRepository(db))

	asUser := func(next http.HandlerFunc) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := middleware.WithUserID(r.Context(), r.Header.Get("X-Test-User"))
			next(w, r.WithContext(ctx))
		})
	}

	mux := http.NewServeMux()
	mux.Handle("GET /routines", asUser(routineHandler.GetRoutines))
	mux.Handle("POST /routines", asUser(routineHandler.CreateRoutine))
	mux.Handle("PUT /routines/{id}", asUser(routineHandler.UpdateRoutine))
	mux.Handle("GET /routines/{id}", asUser(routineHandler.GetRoutineByID))
	mux.Handle("DELETE /routines/{id}", asUser(routineHandler.DeleteRoutine))
	mux.Handle("GET /routines/{id}/share", asUser(shareHandler.GetShareState))
	mux.Handle("POST /routines/{id}/share", asUser(shareHandler.IssueShare))
	mux.Handle("DELETE /routines/{id}/share", asUser(shareHandler.RevokeShare))
	mux.Handle("POST /shares/preview", asUser(shareHandler.PreviewShare))
	mux.Handle("POST /shares/import", asUser(shareHandler.ImportShare))
	return mux
}

func call(t *testing.T, h http.Handler, user, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("X-Test-User", user)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	return rr
}

func decode[T any](t *testing.T, rr *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &v), rr.Body.String())
	return v
}

func tokenBody(token string) string { return `{"token":"` + token + `"}` }

func TestShareFlow_発行からプレビュー_取り込み_停止_再発行_削除まで(t *testing.T) {
	h := newShareFlowServer(t)

	created := call(t, h, ownerA, "POST", "/routines", `{"name":"朝トレ","targetDurationSec":600,"items":[{"id":"i1","type":"workout","title":"スクワット","durationSec":30,"voiceText":"いち"}]}`)
	require.Equal(t, http.StatusOK, created.Code, created.Body.String())
	routineID := decode[struct{ ID string }](t, created).ID

	// 発行は繰り返しても同じリンク
	first := decode[struct{ Token string }](t, call(t, h, ownerA, "POST", "/routines/"+routineID+"/share", ""))
	again := decode[struct{ Token string }](t, call(t, h, ownerA, "POST", "/routines/"+routineID+"/share", ""))
	require.NotEmpty(t, first.Token)
	assert.Equal(t, first.Token, again.Token)

	state := call(t, h, ownerA, "GET", "/routines/"+routineID+"/share", "")
	assert.JSONEq(t, `{"shared":true,"token":"`+first.Token+`"}`, state.Body.String())

	// 受け取り手: プレビューは ID を含まない
	preview := call(t, h, userB, "POST", "/shares/preview", tokenBody(first.Token))
	require.Equal(t, http.StatusOK, preview.Code)
	assert.JSONEq(t, `{"name":"朝トレ","targetDurationSec":600,"items":[{"type":"workout","title":"スクワット","durationSec":30,"voiceText":"いち"}]}`, preview.Body.String())

	// 取り込み: 受け取り手の所有で、新しい ID の独立したルーティンができる
	imported := call(t, h, userB, "POST", "/shares/import", tokenBody(first.Token))
	require.Equal(t, http.StatusOK, imported.Code, imported.Body.String())
	importedID := decode[struct{ ID string }](t, imported).ID
	assert.NotEqual(t, routineID, importedID)
	assert.Equal(t, http.StatusOK, call(t, h, userB, "GET", "/routines/"+importedID, "").Code)
	assert.Equal(t, http.StatusNotFound, call(t, h, ownerA, "GET", "/routines/"+importedID, "").Code)

	// 他のユーザーは、他人のルーティンの共有を操作できない（存在も明かさない）
	for _, req := range [][2]string{
		{"GET", "/routines/" + routineID + "/share"},
		{"POST", "/routines/" + routineID + "/share"},
		{"DELETE", "/routines/" + routineID + "/share"},
		{"GET", "/routines/" + routineID},
		{"DELETE", "/routines/" + routineID},
	} {
		rr := call(t, h, userC, req[0], req[1], "")
		assert.Equal(t, http.StatusNotFound, rr.Code, req[0]+" "+req[1])
		assert.NotContains(t, rr.Body.String(), first.Token)
	}
	put := call(t, h, userC, "PUT", "/routines/"+routineID, `{"name":"乗っ取り","targetDurationSec":1,"items":[{"type":"workout","title":"x","durationSec":1}]}`)
	assert.Equal(t, http.StatusNotFound, put.Code)
	assert.Contains(t, call(t, h, ownerA, "GET", "/routines/"+routineID, "").Body.String(), "朝トレ")

	// 停止: 以後のプレビュー・取り込みは 404、停止の繰り返しも成功
	assert.Equal(t, http.StatusNoContent, call(t, h, ownerA, "DELETE", "/routines/"+routineID+"/share", "").Code)
	assert.Equal(t, http.StatusNoContent, call(t, h, ownerA, "DELETE", "/routines/"+routineID+"/share", "").Code)
	assert.Equal(t, http.StatusNotFound, call(t, h, userC, "POST", "/shares/preview", tokenBody(first.Token)).Code)
	assert.Equal(t, http.StatusNotFound, call(t, h, userC, "POST", "/shares/import", tokenBody(first.Token)).Code)

	// 再発行は別のトークン。以前のトークンは使えないまま
	reissued := decode[struct{ Token string }](t, call(t, h, ownerA, "POST", "/routines/"+routineID+"/share", ""))
	assert.NotEqual(t, first.Token, reissued.Token)
	assert.Equal(t, http.StatusOK, call(t, h, userC, "POST", "/shares/preview", tokenBody(reissued.Token)).Code)
	assert.Equal(t, http.StatusNotFound, call(t, h, userC, "POST", "/shares/preview", tokenBody(first.Token)).Code)

	// ルーティンを削除すると、共有リンクも無効になる
	require.Equal(t, http.StatusNoContent, call(t, h, ownerA, "DELETE", "/routines/"+routineID, "").Code)
	assert.Equal(t, http.StatusNotFound, call(t, h, userC, "POST", "/shares/preview", tokenBody(reissued.Token)).Code)
}

func TestShareFlow_取り込みはルーティンが3個あると422(t *testing.T) {
	h := newShareFlowServer(t)
	body := `{"name":"トレ","targetDurationSec":60,"items":[{"type":"workout","title":"x","durationSec":10}]}`

	created := call(t, h, ownerA, "POST", "/routines", body)
	require.Equal(t, http.StatusOK, created.Code)
	token := decode[struct{ Token string }](t, call(t, h, ownerA, "POST", "/routines/"+decode[struct{ ID string }](t, created).ID+"/share", "")).Token

	for range 3 {
		require.Equal(t, http.StatusOK, call(t, h, userB, "POST", "/routines", body).Code)
	}

	rr := call(t, h, userB, "POST", "/shares/import", tokenBody(token))

	assert.Equal(t, http.StatusUnprocessableEntity, rr.Code)
	assert.Contains(t, rr.Body.String(), "ルーティンは 3 個までです")
}
