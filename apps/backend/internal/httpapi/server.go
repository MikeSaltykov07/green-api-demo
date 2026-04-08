package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"green-api-demo/backend/internal/config"
	"green-api-demo/backend/internal/greenapi"
)

type Server struct {
	cfg       config.Config
	client    *greenapi.Client
	staticDir string
}

func NewServer(cfg config.Config) (*Server, error) {
	staticDir, err := filepath.Abs(cfg.FrontendDir)
	if err != nil {
		return nil, fmt.Errorf("resolve frontend dir: %w", err)
	}

	if _, err := os.Stat(staticDir); err != nil {
		return nil, fmt.Errorf("frontend dir: %w", err)
	}

	httpClient := &http.Client{Timeout: cfg.RequestTimeout}

	return &Server{
		cfg:       cfg,
		client:    greenapi.NewClient(cfg.GreenAPIBaseURL, httpClient),
		staticDir: staticDir,
	}, nil
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/healthz", s.handleHealth)
	mux.HandleFunc("/api/instance/settings", s.handleGetSettings)
	mux.HandleFunc("/api/instance/state", s.handleGetStateInstance)
	mux.HandleFunc("/api/message/send", s.handleSendMessage)
	mux.HandleFunc("/api/file/send", s.handleSendFileByURL)
	mux.Handle("/", s.staticHandler())

	return logRequests(mux)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status": "ok",
	})
}

func (s *Server) handleGetSettings(w http.ResponseWriter, r *http.Request) {
	creds, ok := s.decodeCredentials(w, r)
	if !ok {
		return
	}

	raw, err := s.client.GetSettings(r.Context(), creds)
	if err != nil {
		s.writeVendorError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"ok":   true,
		"data": json.RawMessage(raw),
	})
}

func (s *Server) handleGetStateInstance(w http.ResponseWriter, r *http.Request) {
	creds, ok := s.decodeCredentials(w, r)
	if !ok {
		return
	}

	raw, err := s.client.GetStateInstance(r.Context(), creds)
	if err != nil {
		s.writeVendorError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"ok":   true,
		"data": json.RawMessage(raw),
	})
}

func (s *Server) handleSendMessage(w http.ResponseWriter, r *http.Request) {
	var payload greenapi.SendMessageRequest
	if !decodeJSON(w, r, &payload) {
		return
	}

	// Тут хватает простой валидации, усложнять незачем.
	validation := validateCredentials(payload.Credentials)
	payload.ChatID = greenapi.NormalizeChatID(payload.ChatID)
	if payload.ChatID == "" {
		validation = append(validation, "chatId is required")
	}
	if strings.TrimSpace(payload.Message) == "" {
		validation = append(validation, "message is required")
	}
	if len(validation) > 0 {
		writeError(w, http.StatusBadRequest, "validation_error", strings.Join(validation, "; "), nil)
		return
	}

	raw, err := s.client.SendMessage(r.Context(), payload)
	if err != nil {
		s.writeVendorError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"ok":   true,
		"data": json.RawMessage(raw),
	})
}

func (s *Server) handleSendFileByURL(w http.ResponseWriter, r *http.Request) {
	var payload greenapi.SendFileByURLRequest
	if !decodeJSON(w, r, &payload) {
		return
	}

	validation := validateCredentials(payload.Credentials)
	payload.ChatID = greenapi.NormalizeChatID(payload.ChatID)
	if payload.ChatID == "" {
		validation = append(validation, "chatId is required")
	}
	if strings.TrimSpace(payload.URLFile) == "" {
		validation = append(validation, "urlFile is required")
	} else if _, err := url.ParseRequestURI(payload.URLFile); err != nil {
		validation = append(validation, "urlFile must be a valid absolute URL")
	}

	payload.FileName = strings.TrimSpace(payload.FileName)
	if payload.FileName == "" {
		payload.FileName = greenapi.DeriveFileName(payload.URLFile)
	}
	if payload.FileName == "" {
		validation = append(validation, "fileName is required when it cannot be derived from urlFile")
	}

	if len(validation) > 0 {
		writeError(w, http.StatusBadRequest, "validation_error", strings.Join(validation, "; "), nil)
		return
	}

	raw, err := s.client.SendFileByURL(r.Context(), payload)
	if err != nil {
		s.writeVendorError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"ok":   true,
		"data": json.RawMessage(raw),
	})
}

func (s *Server) decodeCredentials(w http.ResponseWriter, r *http.Request) (greenapi.Credentials, bool) {
	var creds greenapi.Credentials
	if !decodeJSON(w, r, &creds) {
		return greenapi.Credentials{}, false
	}
	validation := validateCredentials(creds)
	if len(validation) > 0 {
		writeError(w, http.StatusBadRequest, "validation_error", strings.Join(validation, "; "), nil)
		return greenapi.Credentials{}, false
	}
	return creds, true
}

func validateCredentials(creds greenapi.Credentials) []string {
	var issues []string
	if strings.TrimSpace(creds.IDInstance) == "" {
		issues = append(issues, "idInstance is required")
	}
	if strings.TrimSpace(creds.APITokenInstance) == "" {
		issues = append(issues, "apiTokenInstance is required")
	}
	return issues
}

func (s *Server) writeVendorError(w http.ResponseWriter, err error) {
	var httpErr *greenapi.HTTPError
	if errors.As(err, &httpErr) {
		writeError(w, httpErr.StatusCode, "vendor_http_error", httpErr.Error(), httpErr.Body)
		return
	}

	// Сетевые фейлы держим отдельно, так потом легче читать логи.
	writeError(w, http.StatusBadGateway, "vendor_request_error", err.Error(), nil)
}

func (s *Server) staticHandler() http.Handler {
	files := http.FileServer(http.Dir(s.staticDir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.ServeFile(w, r, filepath.Join(s.staticDir, "index.html"))
			return
		}
		files.ServeHTTP(w, r)
	})
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "use POST", nil)
		return false
	}

	defer r.Body.Close()
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(dst); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", err.Error(), nil)
		return false
	}

	return true
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, code, message string, details any) {
	writeJSON(w, status, map[string]any{
		"ok": false,
		"error": map[string]any{
			"code":    code,
			"message": message,
			"details": details,
		},
	})
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		fmt.Printf("%s %s %s\n", r.Method, r.URL.Path, time.Since(start).Round(time.Millisecond))
	})
}
