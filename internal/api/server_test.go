package api

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"urlwatch/internal/domain"
	"urlwatch/internal/pool"
	"urlwatch/internal/store"
)

type apiMockChecker struct{}

func (apiMockChecker) Check(ctx context.Context, rawURL string) domain.CheckResult {
	return domain.CheckResult{
		URL:        rawURL,
		StatusCode: http.StatusOK,
		OK:         true,
		LatencyMS:  1,
	}
}

func testServer() *Server {
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	runner := pool.Runner{
		Checker: apiMockChecker{},
		NewID:   func() string { return "b_test" },
	}
	return NewServer(store.NewMemoryStore(), runner, logger)
}

func TestPostChecksSuccess(t *testing.T) {
	server := testServer()
	body := []byte(`{"urls":["https://go.dev"],"options":{"concurrency":1,"timeout_ms":1000}}`)
	req := httptest.NewRequest(http.MethodPost, "/v1/checks", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	server.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}

	var batch domain.Batch
	if err := json.NewDecoder(rec.Body).Decode(&batch); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if batch.ID != "b_test" || batch.Summary.Total != 1 || !batch.Results[0].OK {
		t.Fatalf("unexpected batch: %+v", batch)
	}
}

func TestGetChecksNotFound(t *testing.T) {
	server := testServer()
	req := httptest.NewRequest(http.MethodGet, "/v1/checks/b_missing", nil)
	rec := httptest.NewRecorder()

	server.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}

	var body ErrorEnvelope
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.Error.Code != "batch_not_found" {
		t.Fatalf("unexpected error code: %+v", body)
	}
}

func TestPostChecksInvalidURL(t *testing.T) {
	server := testServer()
	body := []byte(`{"urls":["ftp://example.com"],"options":{"concurrency":1,"timeout_ms":1000}}`)
	req := httptest.NewRequest(http.MethodPost, "/v1/checks", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	server.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}

	var bodyResponse ErrorEnvelope
	if err := json.NewDecoder(rec.Body).Decode(&bodyResponse); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if bodyResponse.Error.Code != "invalid_request" {
		t.Fatalf("unexpected error code: %+v", bodyResponse)
	}
}
