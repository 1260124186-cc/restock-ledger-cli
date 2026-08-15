package store

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestCSVStoreLoadsRequests(t *testing.T) {
	path := filepath.Join(t.TempDir(), "requests.csv")
	if err := os.WriteFile(path, []byte("sku,requested,reserved,priority\nA-1,10,3,high\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	requests, err := NewCSVStore().Load(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	if len(requests) != 1 || requests[0].Outstanding() != 7 {
		t.Fatalf("requests = %#v", requests)
	}
}

func TestCSVStoreRejectsBadHeader(t *testing.T) {
	path := filepath.Join(t.TempDir(), "requests.csv")
	if err := os.WriteFile(path, []byte("id,requested,reserved,priority\nA-1,10,3,high\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := NewCSVStore().Load(context.Background(), path); err == nil {
		t.Fatal("Load() error = nil, want header error")
	}
}

func TestCSVStoreStopsWhenContextIsCancelled(t *testing.T) {
	path := filepath.Join(t.TempDir(), "requests.csv")
	if err := os.WriteFile(path, []byte("sku,requested,reserved,priority\nA-1,10,3,high\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := NewCSVStore().Load(ctx, path); err != context.Canceled {
		t.Fatalf("Load() error = %v, want context.Canceled", err)
	}
}
