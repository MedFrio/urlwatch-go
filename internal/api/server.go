package api

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"urlwatch/internal/domain"
	"urlwatch/internal/pool"
)

type Server struct {
	store  domain.Store
	runner pool.Runner
	logger *slog.Logger
	mux    *http.ServeMux
}

type CheckRequest struct {
	URLs    []string       `json:"urls"`
	Options domain.Options `json:"options"`
}

type ErrorEnvelope struct {
	Error APIError `json:"error"`
}

type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func NewServer(store domain.Store, runner pool.Runner, logger *slog.Logger) *Server {
	if logger == nil {
		logger = slog.New(slog.NewJSONHandler(os.Stdout, nil))
	}

	s := &Server{
		store:  store,
		runner: runner,
		logger: logger,
		mux:    http.NewServeMux(),
	}
	s.routes()
	return s
}

func (s *Server) Handler() http.Handler {
	return s.recover(s.log(s.mux))
}

func (s *Server) routes() {
	s.mux.HandleFunc("/healthz", s.health)
	s.mux.HandleFunc("/v1/checks", s.checks)
	s.mux.HandleFunc("/v1/checks/", s.checkByID)
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) checks(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
		return
	}

	var req CheckRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid JSON body")
		return
	}

	options := domain.NormalizeOptions(req.Options)
	if err := domain.ValidateURLs(req.URLs); err != nil {
		writeValidationError(w, err)
		return
	}
	if err := domain.ValidateOptions(options); err != nil {
		writeValidationError(w, err)
		return
	}

	globalTimeout := globalTimeoutFor(len(req.URLs), options)
	ctx, cancel := context.WithTimeout(r.Context(), globalTimeout)
	defer cancel()

	batch, err := s.runner.Run(ctx, req.URLs, options)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "failed to run checks")
		return
	}
	if err := s.store.Save(r.Context(), batch); err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "failed to save batch")
		return
	}

	w.Header().Set("X-Batch-ID", batch.ID)
	writeJSON(w, http.StatusCreated, batch)
}

func (s *Server) checkByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
		return
	}

	id := strings.TrimPrefix(r.URL.Path, "/v1/checks/")
	if id == "" || strings.Contains(id, "/") {
		writeError(w, http.StatusBadRequest, "invalid_request", "invalid batch id")
		return
	}

	batch, err := s.store.Get(r.Context(), id)
	if errors.Is(err, domain.ErrBatchNotFound) {
		writeError(w, http.StatusNotFound, "batch_not_found", "aucun lot avec l'id "+id)
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "failed to read batch")
		return
	}

	w.Header().Set("X-Batch-ID", batch.ID)
	writeJSON(w, http.StatusOK, batch)
}

func globalTimeoutFor(total int, options domain.Options) time.Duration {
	waves := total / options.Concurrency
	if total%options.Concurrency != 0 {
		waves++
	}
	return time.Duration(waves*options.TimeoutMS+1000) * time.Millisecond
}

func writeValidationError(w http.ResponseWriter, err error) {
	var validation domain.ValidationError
	if errors.As(err, &validation) {
		writeError(w, http.StatusBadRequest, "invalid_request", validation.Error())
		return
	}
	writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, code string, message string) {
	writeJSON(w, status, ErrorEnvelope{
		Error: APIError{
			Code:    code,
			Message: message,
		},
	})
}

type responseRecorder struct {
	http.ResponseWriter
	status int
}

func (r *responseRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func (s *Server) log(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/healthz" {
			next.ServeHTTP(w, r)
			return
		}

		start := time.Now()
		recorder := &responseRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(recorder, r)

		attrs := []any{
			"method", r.Method,
			"path", r.URL.Path,
			"status", recorder.status,
			"duration_ms", time.Since(start).Milliseconds(),
		}
		if batchID := recorder.Header().Get("X-Batch-ID"); batchID != "" {
			attrs = append(attrs, "batch_id", batchID)
		}
		s.logger.Info("http_request", attrs...)
	})
}

func (s *Server) recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				s.logger.Error("panic_recovered", "error", err)
				writeError(w, http.StatusInternalServerError, "internal", "internal server error")
			}
		}()
		next.ServeHTTP(w, r)
	})
}
