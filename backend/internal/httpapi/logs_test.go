package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v5"
	"schemeapp/backend/internal/logstore"
)

func TestListLogsIsPaginatedAndRejectsOutOfRangeLimit(t *testing.T) {
	store, err := logstore.Open(t.TempDir() + "/logs.sqlite")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := store.Close(); err != nil {
			t.Errorf("close log store: %v", err)
		}
	}()
	for _, record := range []string{
		`{"time":"2026-01-02T03:04:05Z","level":"INFO","msg":"older"}`,
		`{"time":"2026-01-02T03:04:06Z","level":"INFO","msg":"newer"}`,
	} {
		if _, err := store.Write([]byte(record)); err != nil {
			t.Fatalf("write log entry: %v", err)
		}
	}

	e := echo.New()
	api := &API{logStore: store}
	request := httptest.NewRequest(http.MethodGet, "/api/v1/logs?limit=1&offset=0", nil)
	response := httptest.NewRecorder()
	if err := api.listLogs(e.NewContext(request, response)); err != nil {
		t.Fatalf("list logs: %v", err)
	}
	var page logstore.Page
	if err := json.Unmarshal(response.Body.Bytes(), &page); err != nil {
		t.Fatalf("decode log page: %v", err)
	}
	if response.Code != http.StatusOK || page.Total != 2 || len(page.Items) != 1 || page.Limit != 1 {
		t.Fatalf("unexpected paginated response: status=%d page=%+v", response.Code, page)
	}

	request = httptest.NewRequest(http.MethodGet, "/api/v1/logs?limit=101", nil)
	response = httptest.NewRecorder()
	err = api.listLogs(e.NewContext(request, response))
	httpErr, ok := err.(*echo.HTTPError)
	if !ok || httpErr.Code != http.StatusBadRequest {
		t.Fatalf("expected bad-request error for invalid limit, got %v", err)
	}
}

func TestTruncateLogsClearsPendingAndStoredEntries(t *testing.T) {
	store, err := logstore.Open(t.TempDir() + "/logs.sqlite")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := store.Close(); err != nil {
			t.Errorf("close log store: %v", err)
		}
	}()
	if _, err := store.Write([]byte(`{"time":"2026-01-02T03:04:05Z","level":"INFO","msg":"entry"}`)); err != nil {
		t.Fatal(err)
	}

	e := echo.New()
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodDelete, "/api/v1/logs", nil)
	if err := (&API{logStore: store}).truncateLogs(e.NewContext(request, response)); err != nil {
		t.Fatalf("truncate logs: %v", err)
	}
	if response.Code != http.StatusNoContent {
		t.Fatalf("expected no-content response, got %d", response.Code)
	}
	page, err := store.List(context.Background(), 50, 0)
	if err != nil {
		t.Fatalf("read truncated logs: %v", err)
	}
	if page.Total != 0 {
		t.Fatalf("expected truncation to clear all entries, got total=%d", page.Total)
	}
}
