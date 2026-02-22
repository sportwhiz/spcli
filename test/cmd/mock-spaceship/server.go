package mockspaceship

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
)

type state struct {
	count int
	mu    sync.Mutex
}

type Server struct {
	server *httptest.Server
	s      *state
}

func New() *Server {
	st := &state{}
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/api/v1/domains/") && strings.HasSuffix(r.URL.Path, "/available"):
			out := []any{map[string]any{"domain": r.URL.Path, "status": "unavailable"}}
			writeJSON(w, http.StatusOK, out)
		case strings.HasPrefix(r.URL.Path, "/api/v1/domains/") && r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/available"):
			writeJSON(w, http.StatusOK, map[string]any{"domain": r.URL.Path, "status": "unavailable"})
		case strings.HasPrefix(r.URL.Path, "/api/v1/domains/") && r.Method == http.MethodPost:
			if strings.HasSuffix(r.URL.Path, "/renew") || strings.HasSuffix(r.URL.Path, "/restore") || strings.HasSuffix(r.URL.Path, "/transfer") || !strings.Contains(r.URL.Path, "/") {
				w.Header().Set("spaceship-async-operationid", "async-1")
				w.WriteHeader(http.StatusAccepted)
				_, _ = w.Write([]byte(`{}`))
				return
			}
		case strings.HasPrefix(r.URL.Path, "/api/v1/async-operations/"):
			st.mu.Lock()
			st.count++
			count := st.count
			st.mu.Unlock()
			status := "pending"
			if count > 1 {
				status = "success"
			}
			writeJSON(w, http.StatusOK, map[string]any{
				"status": status,
				"type":   "domains_create",
				"details": map[string]any{
					"state": count,
				},
			})
		default:
			writeJSON(w, http.StatusNotFound, map[string]any{"detail": "not implemented in fixture"})
		}
	})
	return &Server{
		server: httptest.NewServer(mux),
		s:      st,
	}
}

func (m *Server) URL() string { return m.server.URL }

func (m *Server) Close() { m.server.Close() }

func writeJSON(w http.ResponseWriter, code int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(payload)
}
