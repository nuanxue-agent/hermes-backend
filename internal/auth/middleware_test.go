package auth

import (
    "net/http"
    "net/http/httptest"
    "testing"
)

func TestMiddlewareAllowsHealthWithoutKey(t *testing.T) {
    handler := Middleware("secret")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(200)
        w.Write([]byte("ok"))
    }))
    req := httptest.NewRequest("GET", "/api/health", nil)
    rec := httptest.NewRecorder()
    handler.ServeHTTP(rec, req)
    if rec.Code != 200 { t.Errorf("expected 200 for health, got %d", rec.Code) }
}

func TestMiddlewareRejectsNoKey(t *testing.T) {
    handler := Middleware("secret")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        t.Error("handler should not be reached")
    }))
    req := httptest.NewRequest("GET", "/api/sessions", nil)
    rec := httptest.NewRecorder()
    handler.ServeHTTP(rec, req)
    if rec.Code != 401 { t.Errorf("expected 401, got %d", rec.Code) }
}

func TestMiddlewareRejectsWrongKey(t *testing.T) {
    handler := Middleware("secret")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        t.Error("handler should not be reached")
    }))
    req := httptest.NewRequest("GET", "/api/sessions", nil)
    req.Header.Set("X-API-Key", "wrong-key")
    rec := httptest.NewRecorder()
    handler.ServeHTTP(rec, req)
    if rec.Code != 401 { t.Errorf("expected 401, got %d", rec.Code) }
}

func TestMiddlewareAllowsCorrectKey(t *testing.T) {
    handler := Middleware("secret")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(200)
        w.Write([]byte("data"))
    }))
    req := httptest.NewRequest("GET", "/api/sessions", nil)
    req.Header.Set("X-API-Key", "secret")
    rec := httptest.NewRecorder()
    handler.ServeHTTP(rec, req)
    if rec.Code != 200 { t.Errorf("expected 200, got %d", rec.Code) }
    if rec.Body.String() != "data" { t.Errorf("expected 'data', got '%s'", rec.Body.String()) }
}

func TestMiddlewareAllowsKeyViaQueryParam(t *testing.T) {
    handler := Middleware("secret")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(200)
    }))
    req := httptest.NewRequest("GET", "/api/sessions?api_key=secret", nil)
    rec := httptest.NewRecorder()
    handler.ServeHTTP(rec, req)
    if rec.Code != 200 { t.Errorf("expected 200 for query param, got %d", rec.Code) }
}
