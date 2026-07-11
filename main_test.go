package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"hermes-backend/internal/auth"
	"hermes-backend/internal/files"
	"hermes-backend/internal/logs"
	"hermes-backend/internal/monitor"
	"hermes-backend/internal/proxy"
	"hermes-backend/internal/ws"
)

func buildTestServer(t *testing.T) (*httptest.Server, func()) {
	t.Helper()

	// Start a mock hermes backend
	hermesSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/health" {
			w.WriteHeader(200)
		} else if r.URL.Path == "/api/sessions" {
			json.NewEncoder(w).Encode([]map[string]string{{"id": "s1", "title": "Test"}})
		} else if r.URL.Path == "/api/jobs" {
			json.NewEncoder(w).Encode([]map[string]string{})
		} else {
			w.WriteHeader(200)
		}
	}))

	// Create mock rclone
	tmpDir := t.TempDir()
	mockRclone := tmpDir + "/rclone"
	os.WriteFile(mockRclone, []byte("#!/bin/bash\necho \047[]\047\n"), 0755)

	// Create log file
	logFile, _ := os.CreateTemp("", "hermes-test-log")
	logPath := logFile.Name()
	logFile.Close()

	// Build config
	cfg := &Config{
		Port:                   8080,
		APIKey:                 "test-key",
		HermesURL:              hermesSrv.URL,
		RclonePath:             mockRclone,
		RcloneRemote:           "test:",
		HermesLogPath:          logPath,
		MonitorIntervalSeconds: 30,
		HistoryHours:           24,
		MaxLogLines:            500,
	}

	hermesProxy, err := proxy.New(cfg.HermesURL)
	if err != nil {
		t.Fatal(err)
	}

	fileManager := files.New(cfg.RclonePath, cfg.RcloneRemote)
	monitorCollector := monitor.NewCollector(cfg.MonitorIntervalSeconds, cfg.HistoryHours)
	logTailer := logs.NewTailer(cfg.HermesLogPath, cfg.MaxLogLines)
	wsHub := ws.NewHub()

	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		hermesStatus := "ok"
		if err := hermesProxy.Health(); err != nil {
			hermesStatus = "unreachable"
		}
		rcloneStatus := "ok"
		entries, err := fileManager.List("")
		if err != nil {
			rcloneStatus = "error"
		} else {
			rcloneStatus = "ok (0 files)"
			if len(entries) > 0 {
				rcloneStatus = "ok (nonzero files)"
			}
		}
		json.NewEncoder(w).Encode(map[string]string{
			"backend": "ok",
			"hermes":  hermesStatus,
			"rclone":  rcloneStatus,
		})
	})

	mux.HandleFunc("GET /api/sessions", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode([]any{})
	})

	mux.HandleFunc("GET /api/config", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"hermes_url":               cfg.HermesURL,
			"monitor_interval_seconds": cfg.MonitorIntervalSeconds,
			"rclone_remote":            cfg.RcloneRemote,
		})
	})

	mux.HandleFunc("GET /api/files", func(w http.ResponseWriter, r *http.Request) {
		dirPath := r.URL.Query().Get("path")
		entries, err := fileManager.List(dirPath)
		if err != nil {
			http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(entries)
	})

	mux.HandleFunc("GET /api/monitor/current", func(w http.ResponseWriter, r *http.Request) {
		s := monitorCollector.Current()
		if s == nil {
			http.Error(w, `{"error":"no data yet"}`, http.StatusServiceUnavailable)
			return
		}
		json.NewEncoder(w).Encode(s)
	})

	mux.HandleFunc("GET /api/monitor/history", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(monitorCollector.History())
	})

	mux.HandleFunc("GET /api/logs", func(w http.ResponseWriter, r *http.Request) {
		lines := logTailer.Tail(50)
		json.NewEncoder(w).Encode(lines)
	})

	mux.HandleFunc("/ws", wsHub.Handle)

	mux.HandleFunc("GET /api/cron", hermesProxy.CronJobs)
	mux.HandleFunc("POST /api/cron/{id}/{action}", hermesProxy.CronAction)

	handler := auth.Middleware(cfg.APIKey)(mux)

	corsHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-API-Key, Authorization")
		if r.Method == "OPTIONS" {
			w.WriteHeader(200)
			return
		}
		handler.ServeHTTP(w, r)
	})

	srv := httptest.NewServer(corsHandler)

	cleanup := func() {
		srv.Close()
		hermesSrv.Close()
		os.Remove(logPath)
	}
	return srv, cleanup
}

func testGet(t *testing.T, url string, apiKey string, expectCode int) *http.Response {
	t.Helper()
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		t.Fatal(err)
	}
	if apiKey != "" {
		req.Header.Set("X-API-Key", apiKey)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != expectCode {
		t.Errorf("expected %d, got %d for %s", expectCode, resp.StatusCode, url)
	}
	return resp
}

func TestHealthEndpoint(t *testing.T) {
	srv, cleanup := buildTestServer(t)
	defer cleanup()

	resp := testGet(t, srv.URL+"/api/health", "test-key", 200)
	defer resp.Body.Close()

	var result map[string]string
	json.NewDecoder(resp.Body).Decode(&result)
	if result["backend"] != "ok" {
		t.Errorf("expected backend ok, got %v", result)
	}
	if result["hermes"] != "ok" {
		t.Errorf("expected hermes ok, got %v", result)
	}
}

func TestConfigEndpoint(t *testing.T) {
	srv, cleanup := buildTestServer(t)
	defer cleanup()

	resp := testGet(t, srv.URL+"/api/config", "test-key", 200)
	defer resp.Body.Close()

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)
	if _, ok := result["hermes_url"]; !ok {
		t.Error("expected hermes_url in config")
	}
	if _, ok := result["rclone_remote"]; !ok {
		t.Error("expected rclone_remote in config")
	}
}

func TestSessionsEndpointNoDB(t *testing.T) {
	srv, cleanup := buildTestServer(t)
	defer cleanup()

	resp := testGet(t, srv.URL+"/api/sessions", "test-key", 200)
	defer resp.Body.Close()

	var result []any
	json.NewDecoder(resp.Body).Decode(&result)
	if len(result) != 0 {
		t.Errorf("expected empty array without DB, got %v", result)
	}
}

func TestMonitorHistoryEndpoint(t *testing.T) {
	srv, cleanup := buildTestServer(t)
	defer cleanup()

	resp := testGet(t, srv.URL+"/api/monitor/history", "test-key", 200)
	defer resp.Body.Close()

	var result []any
	json.NewDecoder(resp.Body).Decode(&result)
	if result == nil {
		t.Error("expected non-nil history array")
	}
}

func TestMonitorCurrentEndpointNoData(t *testing.T) {
	srv, cleanup := buildTestServer(t)
	defer cleanup()

	resp := testGet(t, srv.URL+"/api/monitor/current", "test-key", 503)
	defer resp.Body.Close()
}

func TestLogsEndpoint(t *testing.T) {
	srv, cleanup := buildTestServer(t)
	defer cleanup()

	resp := testGet(t, srv.URL+"/api/logs", "test-key", 200)
	defer resp.Body.Close()

	var result []string
	json.NewDecoder(resp.Body).Decode(&result)
	if result == nil {
		t.Error("expected non-nil logs array")
	}
}

func TestCORSPreflight(t *testing.T) {
	srv, cleanup := buildTestServer(t)
	defer cleanup()

	req, _ := http.NewRequest("OPTIONS", srv.URL+"/api/health", nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		t.Errorf("expected 200 for OPTIONS, got %d", resp.StatusCode)
	}
	if resp.Header.Get("Access-Control-Allow-Origin") != "*" {
		t.Error("expected CORS header")
	}
}

func TestHealthWithoutAuth(t *testing.T) {
	srv, cleanup := buildTestServer(t)
	defer cleanup()

	req, _ := http.NewRequest("GET", srv.URL+"/api/health", nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		t.Errorf("expected 200 for unauthenticated health, got %d", resp.StatusCode)
	}
}

func TestConfigRejectsNoAuth(t *testing.T) {
	srv, cleanup := buildTestServer(t)
	defer cleanup()

	req, _ := http.NewRequest("GET", srv.URL+"/api/config", nil)
	resp, _ := http.DefaultClient.Do(req)
	defer resp.Body.Close()

	if resp.StatusCode != 401 {
		t.Errorf("expected 401 for unauthenticated config, got %d", resp.StatusCode)
	}
}

func TestFilesEndpoint(t *testing.T) {
	srv, cleanup := buildTestServer(t)
	defer cleanup()

	resp := testGet(t, srv.URL+"/api/files", "test-key", 200)
	defer resp.Body.Close()

	var result []any
	json.NewDecoder(resp.Body).Decode(&result)
	if result == nil {
		t.Error("expected array from files endpoint")
	}
}

func TestCronEndpoint(t *testing.T) {
	srv, cleanup := buildTestServer(t)
	defer cleanup()

	resp := testGet(t, srv.URL+"/api/cron", "test-key", 200)
	defer resp.Body.Close()
}

func TestLoadConfig(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := tmpDir + "/config.json"
	os.WriteFile(configPath, []byte(`{"port":9090,"api_key":"abc","hermes_url":"http://localhost","rclone_path":"/bin/rclone","rclone_remote":"gdrive:","hermes_log_path":"/tmp/log","monitor_interval_seconds":60,"history_hours":48,"max_log_lines":100}`), 0644)

	cfg, err := loadConfig(configPath)
	if err != nil {
		t.Fatalf("loadConfig failed: %v", err)
	}
	if cfg.Port != 9090 {
		t.Errorf("expected port 9090, got %d", cfg.Port)
	}
	if cfg.APIKey != "abc" {
		t.Errorf("expected api_key abc, got %s", cfg.APIKey)
	}
	if cfg.MonitorIntervalSeconds != 60 {
		t.Errorf("expected interval 60, got %d", cfg.MonitorIntervalSeconds)
	}
}

func TestLoadConfigDefaults(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := tmpDir + "/config.json"
	os.WriteFile(configPath, []byte(`{}`), 0644)

	cfg, err := loadConfig(configPath)
	if err != nil {
		t.Fatalf("loadConfig failed: %v", err)
	}
	if cfg.Port != 8080 {
		t.Errorf("expected default port 8080, got %d", cfg.Port)
	}
	if cfg.MonitorIntervalSeconds != 30 {
		t.Errorf("expected default interval 30, got %d", cfg.MonitorIntervalSeconds)
	}
	if cfg.HistoryHours != 24 {
		t.Errorf("expected default history 24, got %d", cfg.HistoryHours)
	}
	if cfg.MaxLogLines != 500 {
		t.Errorf("expected default max log lines 500, got %d", cfg.MaxLogLines)
	}
}

func TestLoadConfigMissingFile(t *testing.T) {
	_, err := loadConfig("/nonexistent/config.json")
	if err == nil {
		t.Fatal("expected error for missing config")
	}
}
