package uploader

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestClientUploadAndDownload(t *testing.T) {
	const apiKey = "test-api-key"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/health" {
			w.WriteHeader(http.StatusOK)
			return
		}
		if r.Header.Get("X-API-Key") != apiKey {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/files/upload":
			if err := r.ParseMultipartForm(4 << 20); err != nil {
				t.Fatalf("parse multipart: %v", err)
			}
			if got := r.FormValue("folder_path"); got != "bfsm/ecommerce/products/p1" {
				t.Fatalf("unexpected folder_path: %q", got)
			}
			f, hdr, err := r.FormFile("file")
			if err != nil {
				t.Fatalf("form file: %v", err)
			}
			defer f.Close()
			body, _ := io.ReadAll(f)
			if string(body) != "hello-image" || hdr.Filename != "pic.png" {
				t.Fatalf("unexpected upload payload: %q %q", string(body), hdr.Filename)
			}
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"success": true,
				"data": map[string]any{
					"id":         "file-123",
					"size_bytes": len(body),
				},
			})
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/files/file-123":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"success": true,
				"data": map[string]any{
					"id":           "file-123",
					"storage_path": "tenants/acme/bfsm/pic.png",
				},
			})
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/files/outside":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"success": true,
				"data": map[string]any{
					"id":           "outside",
					"storage_path": "tenants/acme/other/secret.pdf",
				},
			})
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/files/missing":
			w.WriteHeader(http.StatusNotFound)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"success": false,
				"error":   map[string]string{"code": "NOT_FOUND", "message": "File not found"},
			})
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/files/file-123/download":
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write([]byte("hello-image"))
		case r.Method == http.MethodDelete && r.URL.Path == "/api/v1/files/file-123":
			_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "data": map[string]any{}})
		default:
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	}))
	defer srv.Close()

	c := NewClient(srv.URL, apiKey, "/bfsm/")
	if c == nil {
		t.Fatal("expected non-nil client")
	}
	if err := c.Ping(context.Background()); err != nil {
		t.Fatalf("ping failed: %v", err)
	}

	rec, err := c.Upload(context.Background(), c.FolderPath("ecommerce", "products", "p1"), "pic.png", "image/png", strings.NewReader("hello-image"))
	if err != nil {
		t.Fatalf("upload failed: %v", err)
	}
	if rec.ID != "file-123" {
		t.Fatalf("expected file-123, got %q", rec.ID)
	}

	stream, ct, _, _, err := c.Download(context.Background(), "file-123")
	if err != nil {
		t.Fatalf("download failed: %v", err)
	}
	data, _ := io.ReadAll(stream)
	stream.Close()
	if ct != "image/png" || string(data) != "hello-image" {
		t.Fatalf("unexpected download: ct=%q data=%q", ct, string(data))
	}

	_, _, _, _, err = c.Download(context.Background(), "missing")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}

	_, _, _, _, err = c.Download(context.Background(), "outside")
	if !errors.Is(err, ErrOutsidePrefix) {
		t.Fatalf("expected ErrOutsidePrefix, got %v", err)
	}

	if err := c.Delete(context.Background(), "outside"); !errors.Is(err, ErrOutsidePrefix) {
		t.Fatalf("expected ErrOutsidePrefix on delete, got %v", err)
	}

	if err := c.Delete(context.Background(), "file-123"); err != nil {
		t.Fatalf("delete failed: %v", err)
	}
}

func TestClientChunkedFlow(t *testing.T) {
	const apiKey = "chunk-key"
	var gotChunks []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-API-Key") != apiKey {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/files/chunked/init":
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"success": true,
				"data":    map[string]any{"upload_id": "up-1", "total_chunks": 2},
			})
		case r.Method == http.MethodPut && strings.HasPrefix(r.URL.Path, "/api/v1/files/chunked/up-1/chunks/"):
			b, _ := io.ReadAll(r.Body)
			gotChunks = append(gotChunks, r.URL.Path+":"+string(b))
			_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "data": map[string]any{}})
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/files/chunked/up-1/complete":
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"success": true,
				"data":    map[string]any{"id": "final-1", "size_bytes": 6},
			})
		case r.Method == http.MethodDelete && r.URL.Path == "/api/v1/files/chunked/up-1":
			_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "data": map[string]any{}})
		default:
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	}))
	defer srv.Close()

	c := NewClient(srv.URL, apiKey, "bfsm")
	initResp, err := c.InitChunkedUpload(context.Background(), c.FolderPath(), "doc.pdf", "application/pdf", 6, 2)
	if err != nil || initResp.UploadID != "up-1" {
		t.Fatalf("init failed: %+v err=%v", initResp, err)
	}
	if err := c.UploadChunk(context.Background(), "up-1", 0, strings.NewReader("abc"), 3); err != nil {
		t.Fatalf("chunk 0 failed: %v", err)
	}
	if err := c.UploadChunk(context.Background(), "up-1", 1, strings.NewReader("def"), 3); err != nil {
		t.Fatalf("chunk 1 failed: %v", err)
	}
	if len(gotChunks) != 2 || gotChunks[0] != "/api/v1/files/chunked/up-1/chunks/0:abc" || gotChunks[1] != "/api/v1/files/chunked/up-1/chunks/1:def" {
		t.Fatalf("unexpected chunks: %v", gotChunks)
	}
	rec, err := c.CompleteChunkedUpload(context.Background(), "up-1")
	if err != nil || rec.ID != "final-1" || rec.SizeBytes != 6 {
		t.Fatalf("complete failed: %+v err=%v", rec, err)
	}
	if err := c.AbortChunkedUpload(context.Background(), "up-1"); err != nil {
		t.Fatalf("abort failed: %v", err)
	}
}
