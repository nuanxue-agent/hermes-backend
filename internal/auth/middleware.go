package auth

import "net/http"

func Middleware(apiKey string) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            if r.URL.Path == "/api/health" {
                next.ServeHTTP(w, r)
                return
            }
            key := r.Header.Get("X-API-Key")
            if key == "" { key = r.URL.Query().Get("api_key") }
            if key != apiKey || key == "" {
                http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
                return
            }
            next.ServeHTTP(w, r)
        })
    }
}
