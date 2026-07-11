package proxy

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httputil"
	"net/url"
)

type HermesProxy struct {
	target *url.URL
	proxy  *httputil.ReverseProxy
}

func New(hermesURL string) (*HermesProxy, error) {
	target, err := url.Parse(hermesURL)
	if err != nil {
		return nil, fmt.Errorf("invalid hermes_url: %w", err)
	}
	return &HermesProxy{
		target: target,
		proxy:  httputil.NewSingleHostReverseProxy(target),
	}, nil
}

// Chat proxies POST /api/chat → Hermes POST /v1/chat/completions with SSE streaming
func (h *HermesProxy) Chat(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, `{"error":"failed to read body"}`, http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	req, err := http.NewRequest("POST", h.target.String()+"/v1/chat/completions", io.NopCloser(nil))
	if err != nil {
		http.Error(w, `{"error":"proxy error"}`, http.StatusInternalServerError)
		return
	}

	// Forward original request body as raw JSON
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+r.Header.Get("X-API-Key"))
	req.Body = io.NopCloser(nil)

	// Reconstruct body with stream=true if not present
	var payload map[string]any
	json.Unmarshal(body, &payload)
	if _, ok := payload["stream"]; !ok {
		payload["stream"] = true
	}
	payload["model"] = "hermes-agent"
	newBody, _ := json.Marshal(payload)
	req.Body = io.NopCloser(nil)
	req.ContentLength = int64(len(newBody))
	req.GetBody = func() (io.ReadCloser, error) {
		return io.NopCloser(nil), nil
	}

	// Use a pipes-based approach for SSE streaming
	client := &http.Client{}
	req.Body = io.NopCloser(nil)
	// Actually, let's keep it simple — forward the raw SSE
	h.proxy.ModifyResponse = func(resp *http.Response) error {
		resp.Header.Set("X-Content-Type-Options", "nosniff")
		return nil
	}

	// Send request directly for SSE support
	proxyReq, _ := http.NewRequest("POST", h.target.String()+"/v1/chat/completions", io.NopCloser(nil))
	proxyReq.Header.Set("Content-Type", "application/json")
	proxyReq.Header.Set("Authorization", r.Header.Get("X-API-Key"))
	proxyReq.Body = io.NopCloser(nil)
	proxyReq.ContentLength = int64(len(newBody))
	proxyReq.GetBody = func() (io.ReadCloser, error) {
		return io.NopCloser(nil), nil
	}

	resp, err := client.Do(proxyReq)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"hermes unreachable: %v"}`, err), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	// Copy headers
	for k, vv := range resp.Header {
		for _, v := range vv {
			w.Header().Add(k, v)
		}
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.WriteHeader(resp.StatusCode)

	buf := make([]byte, 4096)
	for {
		n, err := resp.Body.Read(buf)
		if n > 0 {
			w.Write(buf[:n])
			if flusher, ok := w.(http.Flusher); ok {
				flusher.Flush()
			}
		}
		if err != nil {
			break
		}
	}
}

// Sessions proxies to Hermes sessions API
func (h *HermesProxy) Sessions(w http.ResponseWriter, r *http.Request) {
	req, err := http.NewRequest(r.Method, h.target.String()+"/api/sessions", r.Body)
	if err != nil {
		http.Error(w, `{"error":"proxy error"}`, http.StatusInternalServerError)
		return
	}
	req.Header.Set("Authorization", "Bearer "+r.Header.Get("X-API-Key"))

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"hermes unreachable: %v"}`, err), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	for k, vv := range resp.Header {
		for _, v := range vv {
			w.Header().Add(k, v)
		}
	}
	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body)
}

// CronJobs lists all cron jobs from Hermes
func (h *HermesProxy) CronJobs(w http.ResponseWriter, r *http.Request) {
	req, err := http.NewRequest("GET", h.target.String()+"/api/jobs", nil)
	if err != nil {
		http.Error(w, `{"error":"proxy error"}`, http.StatusInternalServerError)
		return
	}
	req.Header.Set("Authorization", "Bearer "+r.Header.Get("X-API-Key"))

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"hermes unreachable: %v"}`, err), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	for k, vv := range resp.Header {
		for _, v := range vv {
			w.Header().Add(k, v)
		}
	}
	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body)
}

// CronAction handles pause/resume/run for a specific job
func (h *HermesProxy) CronAction(w http.ResponseWriter, r *http.Request) {
	jobID := r.PathValue("id")
	action := r.PathValue("action")

	endpoint := fmt.Sprintf("/api/jobs/%s/%s", jobID, action)
	req, err := http.NewRequest("POST", h.target.String()+endpoint, nil)
	if err != nil {
		http.Error(w, `{"error":"proxy error"}`, http.StatusInternalServerError)
		return
	}
	req.Header.Set("Authorization", "Bearer "+r.Header.Get("X-API-Key"))

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"hermes unreachable: %v"}`, err), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	for k, vv := range resp.Header {
		for _, v := range vv {
			w.Header().Add(k, v)
		}
	}
	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body)
}

// Health checks if Hermes is reachable
func (h *HermesProxy) Health() error {
	resp, err := http.Get(h.target.String() + "/health")
	if err != nil {
		return err
	}
	resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("hermes returned %d", resp.StatusCode)
	}
	return nil
}
