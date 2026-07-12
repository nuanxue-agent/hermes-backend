package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"

	"hermes-backend/internal/auth"
	"hermes-backend/internal/db"
	"hermes-backend/internal/fcm"
	"hermes-backend/internal/files"
	"hermes-backend/internal/logs"
	"hermes-backend/internal/monitor"
	"hermes-backend/internal/notion"
	"hermes-backend/internal/proxy"
	"hermes-backend/internal/ws"
)

type Config struct {
	Port                   int    `json:"port"`
	APIKey                 string `json:"api_key"`
	HermesURL              string `json:"hermes_url"`
	RclonePath             string `json:"rclone_path"`
	RcloneRemote           string `json:"rclone_remote"`
	StateDBPath            string `json:"state_db_path"`
	HermesLogPath          string `json:"hermes_log_path"`
	MonitorIntervalSeconds int    `json:"monitor_interval_seconds"`
	HistoryHours           int    `json:"history_hours"`
	MaxLogLines            int    `json:"max_log_lines"`

	// Notion integration for curated digests
	NotionAPIKey         string `json:"notion_api_key"`
	NotionKotlinParent   string `json:"notion_kotlin_parent"`
	NotionAndroidParent  string `json:"notion_android_parent"`

	// FCM push notifications
	FCMServiceAccountJSON string `json:"fcm_service_account_json"`
	FCMServerKey          string `json:"fcm_server_key"`
}

func loadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config: %w", err)
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}
	if cfg.Port == 0 {
		cfg.Port = 8080
	}
	if cfg.MonitorIntervalSeconds == 0 {
		cfg.MonitorIntervalSeconds = 30
	}
	if cfg.HistoryHours == 0 {
		cfg.HistoryHours = 24
	}
	if cfg.MaxLogLines == 0 {
		cfg.MaxLogLines = 500
	}
	return &cfg, nil
}

func main() {
	cfg, err := loadConfig("config.json")
	if err != nil {
		log.Fatalf("Config error: %v", err)
	}

	hermesProxy, err := proxy.New(cfg.HermesURL)
	if err != nil {
		log.Fatalf("Hermes proxy error: %v", err)
	}

	fileManager := files.New(cfg.RclonePath, cfg.RcloneRemote)
	monitorCollector := monitor.NewCollector(cfg.MonitorIntervalSeconds, cfg.HistoryHours)
	logTailer := logs.NewTailer(cfg.HermesLogPath, cfg.MaxLogLines)
	wsHub := ws.NewHub()

	monitorCollector.Start()
	logTailer.Start()
	log.Printf("Monitor collector started (interval: %ds)", cfg.MonitorIntervalSeconds)

	var sessionsReader *db.SessionsReader
	if cfg.StateDBPath != "" {
		sessionsReader, _ = db.NewSessionsReader(cfg.StateDBPath)
	}

	notionClient := notion.NewClient(cfg.NotionAPIKey, cfg.NotionKotlinParent, cfg.NotionAndroidParent)
	fcmClient, _ := fcm.NewClient(cfg.FCMServiceAccountJSON, cfg.FCMServerKey)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		hermesStatus := "ok"
		if err := hermesProxy.Health(); err != nil {
			hermesStatus = "unreachable"
		}
		rcloneStatus := "ok"
		entries, err := fileManager.List("")
		if err != nil {
			rcloneStatus = fmt.Sprintf("error: %v", err)
		} else {
			rcloneStatus = fmt.Sprintf("ok (%d files)", len(entries))
		}
		json.NewEncoder(w).Encode(map[string]string{
			"backend": "ok",
			"hermes":  hermesStatus,
			"rclone":  rcloneStatus,
		})
	})

	mux.HandleFunc("POST /api/chat", hermesProxy.Chat)

	mux.HandleFunc("GET /api/sessions", func(w http.ResponseWriter, r *http.Request) {
		if sessionsReader == nil {
			json.NewEncoder(w).Encode([]any{})
			return
		}
		limit := 50
		if l := r.URL.Query().Get("limit"); l != "" {
			if n, err := strconv.Atoi(l); err == nil && n > 0 {
				limit = n
			}
		}
		sessions, err := sessionsReader.List(limit)
		if err != nil {
			json.NewEncoder(w).Encode([]any{})
			return
		}
		json.NewEncoder(w).Encode(sessions)
	})

	mux.HandleFunc("GET /api/sessions/{id}", func(w http.ResponseWriter, r *http.Request) {
		if sessionsReader == nil {
			http.Error(w, `{"error":"sessions DB not available"}`, http.StatusServiceUnavailable)
			return
		}
		id := r.PathValue("id")
		session, err := sessionsReader.Get(id)
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"error":"not found: %v"}`, err), http.StatusNotFound)
			return
		}
		messages, _ := sessionsReader.Messages(id, 100)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"session":  session,
			"messages": messages,
		})
	})

	mux.HandleFunc("GET /api/cron", hermesProxy.CronJobs)
	mux.HandleFunc("POST /api/cron/{id}/{action}", hermesProxy.CronAction)

	mux.HandleFunc("GET /api/files", func(w http.ResponseWriter, r *http.Request) {
		dirPath := r.URL.Query().Get("path")
		entries, err := fileManager.List(dirPath)
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"error":"%v"}`, err), http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(entries)
	})

	mux.HandleFunc("GET /api/files/download", func(w http.ResponseWriter, r *http.Request) {
		filePath := r.URL.Query().Get("path")
		if filePath == "" {
			http.Error(w, `{"error":"path required"}`, http.StatusBadRequest)
			return
		}
		parts := strings.Split(filePath, "/")
		filename := parts[len(parts)-1]
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
		w.Header().Set("Content-Type", "application/octet-stream")
		if err := fileManager.Download(filePath, w); err != nil {
			log.Printf("Download error: %v", err)
		}
	})

	mux.HandleFunc("GET /api/files/link", func(w http.ResponseWriter, r *http.Request) {
		filePath := r.URL.Query().Get("path")
		if filePath == "" {
			http.Error(w, `{"error":"path required"}`, http.StatusBadRequest)
			return
		}
		link, err := fileManager.Link(filePath)
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"error":"%v"}`, err), http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(map[string]string{"url": link})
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
		tail := 50
		if t := r.URL.Query().Get("tail"); t != "" {
			if n, err := strconv.Atoi(t); err == nil && n > 0 {
				tail = n
			}
		}
		lines := logTailer.Tail(tail)
		json.NewEncoder(w).Encode(lines)
	})

	// ── Notion curated documents ──
	mux.HandleFunc("GET /api/notion/documents", func(w http.ResponseWriter, r *http.Request) {
		section := r.URL.Query().Get("section")
		if section == "" {
			section = "kotlin"
		}
		docs, err := notionClient.Documents(section)
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"error":"%v"}`, err), http.StatusBadGateway)
			return
		}
		json.NewEncoder(w).Encode(docs)
	})

	mux.HandleFunc("GET /api/notion/documents/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		doc, err := notionClient.Document(id)
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"error":"%v"}`, err), http.StatusNotFound)
			return
		}
		json.NewEncoder(w).Encode(doc)
	})

	// ── Cron notification hook ──
	mux.HandleFunc("POST /api/notify/cron", func(w http.ResponseWriter, r *http.Request) {
		var result fcm.CronResult
		if err := json.NewDecoder(r.Body).Decode(&result); err != nil {
			http.Error(w, fmt.Sprintf(`{"error":"invalid body: %v"}`, err), http.StatusBadRequest)
			return
		}
		log.Printf("Cron completed: section=%s status=%s items=%d url=%s",
			result.Section, result.Status, result.Items, result.URL)

		if fcmClient != nil {
			if err := fcmClient.CronCompleted(result); err != nil {
				log.Printf("FCM notify failed: %v", err)
			}
		}
		w.WriteHeader(http.StatusAccepted)
		json.NewEncoder(w).Encode(map[string]string{"status": "accepted"})
	})

	mux.HandleFunc("/ws", wsHub.Handle)

	mux.HandleFunc("GET /api/config", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"hermes_url":               cfg.HermesURL,
			"monitor_interval_seconds": cfg.MonitorIntervalSeconds,
			"rclone_remote":            cfg.RcloneRemote,
			"notion_configured":        cfg.NotionAPIKey != "",
			"fcm_configured":           cfg.FCMServerKey != "" || cfg.FCMServiceAccountJSON != "",
		})
	})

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

	addr := fmt.Sprintf(":%d", cfg.Port)
	log.Printf("Hermes Backend starting on %s", addr)
	log.Printf("  Hermes proxy: %s", cfg.HermesURL)
	log.Printf("  Rclone remote: %s", cfg.RcloneRemote)
	log.Printf("  Notion configured: %v", cfg.NotionAPIKey != "")
	log.Printf("  FCM configured: %v", cfg.FCMServerKey != "" || cfg.FCMServiceAccountJSON != "")

	if err := http.ListenAndServe(addr, corsHandler); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
