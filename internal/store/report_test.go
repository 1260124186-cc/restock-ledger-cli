package store

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/1260124186-cc/restock-ledger-cli/internal/domain"
)

func TestWriteReportDoesNotPublishWhenContextIsCancelled(t *testing.T) {
	path := filepath.Join(t.TempDir(), "report.csv")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := WriteReport(ctx, path, domain.Report{Lines: []domain.Line{
		{SKU: "A-1", Outstanding: 7, Priority: "high"},
	}})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("WriteReport() error = %v, want context.Canceled", err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("report file exists after cancellation, stat error = %v", err)
	}
}

func TestWriteReportWritesReport(t *testing.T) {
	path := filepath.Join(t.TempDir(), "report.csv")
	report := domain.Report{Lines: []domain.Line{
		{SKU: "A-1", Outstanding: 7, Priority: "high"},
	}}

	if err := WriteReport(context.Background(), path, report); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(content), "sku,outstanding,priority\nA-1,7,high\n"; got != want {
		t.Fatalf("report content = %q, want %q", got, want)
	}
}
