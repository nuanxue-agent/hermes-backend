package proxy

import (
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"
)

func TestNewValidURL(t *testing.T) {
    p, err := New("http://localhost:8080")
    if err != nil {
        t.Fatalf("expected no error, got: %v", err)
    }
    if p == nil {
        t.Fatal("expected proxy, got nil")
    }
}

func TestNewInvalidURL(t *testing.T) {
    _, err := New("://invalid")
    if err == nil {
        t.Fatal("expected error for invalid URL")
    }
}

func TestHealthOK(t *testing.T) {
    srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        if r.URL.Path == "/health" {
            w.WriteHeader(200)
            w.Write([]byte("ok"))
        } else {
            w.WriteHeader(404)
        }
    }))
    defer srv.Close()

    p, err := New(srv.URL)
    if err != nil {
        t.Fatal(err)
    }

    if err := p.Health(); err != nil {
        t.Fatalf("expected health ok, got: %v", err)
    }
}

func TestHealthNon200(t *testing.T) {
    srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(500)
    }))
    defer srv.Close()

    p, err := New(srv.URL)
    if err != nil {
        t.Fatal(err)
    }

    if err := p.Health(); err == nil {
        t.Fatal("expected error for non-200 response")
    }
}

func TestHealthUnreachable(t *testing.T) {
    p, err := New("http://127.0.0.1:19999")
    if err != nil {
        t.Fatal(err)
    }

    if err := p.Health(); err == nil {
        t.Fatal("expected error for unreachable server")
    }
}

func TestSessionsProxy(t *testing.T) {
    srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(200)
        json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
    }))
    defer srv.Close()

    p, err := New(srv.URL)
    if err != nil {
        t.Fatal(err)
    }

    req := httptest.NewRequest("GET", "/api/sessions", nil)
    rec := httptest.NewRecorder()
    p.Sessions(rec, req)

    if rec.Code != 200 {
        t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
    }

    var result map[string]string
    json.NewDecoder(rec.Body).Decode(&result)
    if result["status"] != "ok" {
        t.Errorf("expected status ok, got %v", result)
    }
}

func TestCronJobsProxy(t *testing.T) {
    srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        json.NewEncoder(w).Encode([]map[string]string{})
    }))
    defer srv.Close()

    p, err := New(srv.URL)
    if err != nil {
        t.Fatal(err)
    }

    req := httptest.NewRequest("GET", "/api/cron", nil)
    rec := httptest.NewRecorder()
    p.CronJobs(rec, req)

    if rec.Code != 200 {
        t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
    }
}

func TestCronActionProxy(t *testing.T) {
    srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        json.NewEncoder(w).Encode(map[string]string{"result": "paused"})
    }))
    defer srv.Close()

    p, err := New(srv.URL)
    if err != nil {
        t.Fatal(err)
    }

    req := httptest.NewRequest("POST", "/api/cron/job1/pause", nil)
    req.SetPathValue("id", "job1")
    req.SetPathValue("action", "pause")
    rec := httptest.NewRecorder()
    p.CronAction(rec, req)

    if rec.Code != 200 {
        t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
    }
}
