package api

import (
	"crypto/tls"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/corvex/panel/internal/auth"
	"github.com/corvex/panel/internal/db"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
)

func newTestRouter(t *testing.T) (*gin.Engine, *sql.DB) {
	t.Helper()
	database, err := db.Open(filepath.Join(t.TempDir(), "api.db"))
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(database); err != nil {
		database.Close()
		t.Fatal(err)
	}
	if err := auth.InitJWT("0123456789abcdef0123456789abcdef"); err != nil {
		database.Close()
		t.Fatal(err)
	}
	store := auth.NewSQLiteSessionStore(database)
	service := auth.NewService(database, store, auth.NewRateLimiter())
	router := NewRouter(Dependencies{DB: database, Auth: service, Sessions: store, Logger: zerolog.New(io.Discard)})
	t.Cleanup(func() { database.Close() })
	return router, database
}

func TestSetupStatusReflectsInitializedState(t *testing.T) {
	router, _ := newTestRouter(t)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/setup/status", nil))
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"initialized":false`) {
		t.Fatalf("before setup: status=%d body=%s", response.Code, response.Body.String())
	}

	setup := httptest.NewRequest(http.MethodPost, "/api/setup", strings.NewReader(`{"password":"a-long-secure-password"}`))
	setup.Header.Set("Content-Type", "application/json")
	setupResponse := httptest.NewRecorder()
	router.ServeHTTP(setupResponse, setup)
	if setupResponse.Code != http.StatusCreated {
		t.Fatalf("setup status=%d body=%s", setupResponse.Code, setupResponse.Body.String())
	}

	response = httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/setup/status", nil))
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"initialized":true`) {
		t.Fatalf("after setup: status=%d body=%s", response.Code, response.Body.String())
	}
}

func TestSetupRejectsSecondOwner(t *testing.T) {
	router, _ := newTestRouter(t)
	for i := 0; i < 2; i++ {
		request := httptest.NewRequest(http.MethodPost, "/api/setup", strings.NewReader(`{"password":"a-long-secure-password"}`))
		request.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		want := http.StatusCreated
		if i == 1 {
			want = http.StatusConflict
		}
		if response.Code != want {
			t.Fatalf("setup attempt %d status=%d body=%s; want %d", i+1, response.Code, response.Body.String(), want)
		}
		if i == 1 && !strings.Contains(response.Body.String(), `"error":{"code":`) {
			t.Fatalf("error envelope missing: %s", response.Body.String())
		}
	}
}

func TestLoginSetsSessionCookie(t *testing.T) {
	router, _ := newTestRouter(t)
	setup := httptest.NewRequest(http.MethodPost, "/api/setup", strings.NewReader(`{"password":"a-long-secure-password"}`))
	setup.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(httptest.NewRecorder(), setup)

	request := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(`{"password":"a-long-secure-password"}`))
	request.Header.Set("Content-Type", "application/json")
	request.TLS = &tls.ConnectionState{}
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("login status=%d body=%s", response.Code, response.Body.String())
	}
	var cookie *http.Cookie
	for _, candidate := range response.Result().Cookies() {
		if candidate.Name == "session" {
			cookie = candidate
		}
	}
	if cookie == nil {
		t.Fatal("session cookie missing")
	}
	if !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteStrictMode || cookie.Path != "/" || cookie.MaxAge != 12*60*60 {
		t.Fatalf("session cookie attributes incorrect: %+v", cookie)
	}
}

func TestAuthMeRequiresActiveSessionAndLogoutRevokes(t *testing.T) {
	router, _ := newTestRouter(t)
	setup := httptest.NewRequest(http.MethodPost, "/api/setup", strings.NewReader(`{"password":"a-long-secure-password"}`))
	setup.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(httptest.NewRecorder(), setup)

	login := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(`{"password":"a-long-secure-password"}`))
	login.Header.Set("Content-Type", "application/json")
	loginResponse := httptest.NewRecorder()
	router.ServeHTTP(loginResponse, login)
	var session *http.Cookie
	for _, cookie := range loginResponse.Result().Cookies() {
		if cookie.Name == "session" {
			session = cookie
		}
	}
	if session == nil {
		t.Fatalf("login missing session cookie: %s", loginResponse.Body.String())
	}

	me := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
	me.AddCookie(session)
	meResponse := httptest.NewRecorder()
	router.ServeHTTP(meResponse, me)
	if meResponse.Code != http.StatusOK {
		t.Fatalf("me status=%d body=%s", meResponse.Code, meResponse.Body.String())
	}

	csrfResponse := httptest.NewRecorder()
	router.ServeHTTP(csrfResponse, httptest.NewRequest(http.MethodGet, "/api/auth/csrf", nil))
	var body map[string]string
	if err := json.Unmarshal(csrfResponse.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	logout := httptest.NewRequest(http.MethodPost, "/api/auth/logout", nil)
	logout.AddCookie(session)
	for _, cookie := range csrfResponse.Result().Cookies() {
		if cookie.Name == "csrf_token" {
			logout.AddCookie(cookie)
		}
	}
	logout.Header.Set("X-CSRF-Token", body["token"])
	logoutResponse := httptest.NewRecorder()
	router.ServeHTTP(logoutResponse, logout)
	if logoutResponse.Code != http.StatusOK {
		t.Fatalf("logout status=%d body=%s", logoutResponse.Code, logoutResponse.Body.String())
	}

	me = httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
	me.AddCookie(session)
	meResponse = httptest.NewRecorder()
	router.ServeHTTP(meResponse, me)
	if meResponse.Code != http.StatusUnauthorized {
		t.Fatalf("revoked session status=%d, want 401", meResponse.Code)
	}
}

func TestCSRFEndpointReturnsMatchingCookieAndJSONToken(t *testing.T) {
	router, _ := newTestRouter(t)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/auth/csrf", nil))
	var body map[string]string
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	var cookie *http.Cookie
	for _, candidate := range response.Result().Cookies() {
		if candidate.Name == "csrf_token" {
			cookie = candidate
		}
	}
	if cookie == nil || cookie.Value == "" || cookie.Value != body["token"] {
		t.Fatalf("csrf token cookie/body mismatch: cookie=%v body=%v", cookie, body)
	}
	if cookie.HttpOnly || cookie.SameSite != http.SameSiteStrictMode || cookie.Path != "/" {
		t.Fatalf("csrf cookie attributes incorrect: %+v", cookie)
	}
}

func TestStateChangeRequiresCSRF(t *testing.T) {
	router, _ := newTestRouter(t)
	router.POST("/test/state", csrfMiddleware(), func(c *gin.Context) { c.Status(http.StatusNoContent) })
	cases := []struct {
		name, cookie, header string
		want                 int
	}{
		{name: "missing", want: http.StatusForbidden},
		{name: "mismatch", cookie: "expected", header: "other", want: http.StatusForbidden},
		{name: "match", cookie: "token", header: "token", want: http.StatusNoContent},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "/test/state", nil)
			if tc.cookie != "" {
				request.AddCookie(&http.Cookie{Name: "csrf_token", Value: tc.cookie})
			}
			if tc.header != "" {
				request.Header.Set("X-CSRF-Token", tc.header)
			}
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)
			if response.Code != tc.want {
				t.Fatalf("status=%d, want %d", response.Code, tc.want)
			}
		})
	}
}

func TestErrorsNeverReturnPlainText(t *testing.T) {
	router, _ := newTestRouter(t)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/does-not-exist", nil))
	if !strings.Contains(response.Header().Get("Content-Type"), "application/json") || !strings.Contains(response.Body.String(), `"error":{"code":`) {
		t.Fatalf("expected JSON error envelope, got %s %s", response.Header().Get("Content-Type"), response.Body.String())
	}
}
