package logstore

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"testing"
)

func TestListPaginationAndTruncate(t *testing.T) {
	store, err := Open(t.TempDir() + "/logs.sqlite")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := store.Close(); err != nil {
			t.Errorf("close log store: %v", err)
		}
	}()

	for i := 1; i <= 3; i++ {
		record := fmt.Sprintf(`{"time":"2026-01-02T03:04:0%dZ","level":"INFO","msg":"entry %d"}`+"\n", i, i)
		if _, err := store.Write([]byte(record)); err != nil {
			t.Fatalf("write log entry: %v", err)
		}
	}

	page, err := store.List(context.Background(), 2, 1)
	if err != nil {
		t.Fatalf("list log entries: %v", err)
	}
	if page.Total != 3 || page.Limit != 2 || page.Offset != 1 || len(page.Items) != 2 {
		t.Fatalf("unexpected page metadata: %+v", page)
	}
	var record map[string]any
	if err := json.Unmarshal(page.Items[0].Record, &record); err != nil {
		t.Fatalf("decode returned log record: %v", err)
	}
	if record["msg"] != "entry 2" {
		t.Fatalf("expected second-newest entry, got %v", record["msg"])
	}

	if err := store.Truncate(context.Background()); err != nil {
		t.Fatalf("truncate log entries: %v", err)
	}
	page, err = store.List(context.Background(), 50, 0)
	if err != nil {
		t.Fatalf("list after truncation: %v", err)
	}
	if page.Total != 0 || len(page.Items) != 0 {
		t.Fatalf("expected empty log store after truncation, got %+v", page)
	}
}

func TestConcurrentWritesArePersisted(t *testing.T) {
	store, err := Open(t.TempDir() + "/logs.sqlite")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := store.Close(); err != nil {
			t.Errorf("close log store: %v", err)
		}
	}()

	const writers = 8
	const recordsPerWriter = 50
	var writersDone sync.WaitGroup
	for writer := 0; writer < writers; writer++ {
		writersDone.Add(1)
		go func() {
			defer writersDone.Done()
			for i := 0; i < recordsPerWriter; i++ {
				if _, err := store.Write([]byte(`{"time":"2026-01-02T03:04:05Z","level":"INFO","msg":"concurrent"}`)); err != nil {
					t.Errorf("write log entry: %v", err)
				}
			}
		}()
	}
	writersDone.Wait()

	page, err := store.List(context.Background(), 1, 0)
	if err != nil {
		t.Fatalf("list concurrent log entries: %v", err)
	}
	if want := int64(writers * recordsPerWriter); page.Total != want {
		t.Fatalf("expected %d stored entries, got %d (dropped=%d writeErrors=%d)", want, page.Total, page.Dropped, page.WriteErrors)
	}
}
