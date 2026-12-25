package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBuildHandler_共有ルートは認証なしで401(t *testing.T) {
	jwks := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"keys":[]}`))
	}))
	defer jwks.Close()

	t.Setenv("DATABASE_URL", "postgres://user:pass@127.0.0.1:1/db?sslmode=disable")
	t.Setenv("SUPABASE_URL", jwks.URL)
	t.Setenv("SUPABASE_ANON_KEY", "anon")
	t.Setenv("SUPABASE_SERVICE_ROLE_KEY", "service")

	h := buildHandler()

	routes := []struct{ method, path string }{
		{"GET", "/routines/r1/share"},
		{"POST", "/routines/r1/share"},
		{"DELETE", "/routines/r1/share"},
		{"POST", "/shares/preview"},
		{"POST", "/shares/import"},
	}
	for _, rt := range routes {
		t.Run(rt.method+" "+rt.path, func(t *testing.T) {
			req := httptest.NewRequest(rt.method, rt.path, strings.NewReader(`{"token":"x"}`))
			rr := httptest.NewRecorder()

			h.ServeHTTP(rr, req)

			assert.Equal(t, http.StatusUnauthorized, rr.Code)
		})
	}
}

func TestBuildHandler_再設定ルートは認証なしで到達できる(t *testing.T) {
	jwks := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"keys":[]}`))
	}))
	defer jwks.Close()

	t.Setenv("DATABASE_URL", "postgres://user:pass@127.0.0.1:1/db?sslmode=disable")
	t.Setenv("SUPABASE_URL", jwks.URL)
	t.Setenv("SUPABASE_ANON_KEY", "anon")
	t.Setenv("SUPABASE_SERVICE_ROLE_KEY", "service")

	h := buildHandler()

	t.Run("forgot-password は認証ミドルウェアではなくハンドラが応答する(本文不正で400)", func(t *testing.T) {
		req := httptest.NewRequest("POST", "/auth/forgot-password", strings.NewReader("invalid json"))
		rr := httptest.NewRecorder()

		h.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusBadRequest, rr.Code)
	})

	t.Run("reset-password は認証ミドルウェアを通らない(不正なBearerでも本文検証まで進み400)", func(t *testing.T) {
		req := httptest.NewRequest("POST", "/auth/reset-password", strings.NewReader("invalid json"))
		req.Header.Set("Authorization", "Bearer not-a-valid-jwt")
		rr := httptest.NewRecorder()

		h.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusBadRequest, rr.Code)
	})
}
