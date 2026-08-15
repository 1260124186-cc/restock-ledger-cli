package store

import (
	"context"
	"os"
	"path/filepath"
	"strings"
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

func TestCSVStoreRejectsMalformedRequestRows(t *testing.T) {
	path := filepath.Join(t.TempDir(), "requests.csv")
	content := "sku,requested,reserved,priority\nA-1,10,3,high\nB-2,not-a-number,1,normal\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := NewCSVStore().Load(context.Background(), path); err == nil {
		t.Fatal("Load() error = nil, want malformed-row error")
	} else if !strings.Contains(err.Error(), "parse replenishment row 3: requested quantity") {
		t.Fatalf("Load() error = %q, want row-specific parse error", err)
	}
}
