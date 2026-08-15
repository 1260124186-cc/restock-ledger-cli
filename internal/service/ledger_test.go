package service

import (
	"context"
	"errors"
	"testing"

	"github.com/1260124186-cc/restock-ledger-cli/internal/domain"
)

type memoryStore struct {
	requests []domain.Request
	err      error
}

func (m memoryStore) Load(context.Context, string) ([]domain.Request, error) {
	return m.requests, m.err
}

type observingStore struct {
	received context.Context
}

func (s *observingStore) Load(ctx context.Context, _ string) ([]domain.Request, error) {
	s.received = ctx
	return nil, ctx.Err()
}

func TestLedgerGenerateBuildsReport(t *testing.T) {
	ledger := NewLedger(memoryStore{requests: []domain.Request{
		{SKU: "A-1", Requested: 10, Reserved: 3, Priority: "high"},
	}})

	report, err := ledger.Generate(context.Background(), "ignored.csv")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := report.Text(), "A-1\t7\thigh\n"; got != want {
		t.Fatalf("report = %q, want %q", got, want)
	}
}

func TestLedgerGenerateWrapsLoadError(t *testing.T) {
	ledger := NewLedger(memoryStore{err: errors.New("disk unavailable")})
	if _, err := ledger.Generate(context.Background(), "ignored.csv"); err == nil {
		t.Fatal("Generate() error = nil")
	}
}

func TestLedgerGeneratePassesCallerContextToStore(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	source := &observingStore{}
	ledger := NewLedger(source)

	if _, err := ledger.Generate(ctx, "ignored.csv"); !errors.Is(err, context.Canceled) {
		t.Fatalf("Generate() error = %v, want context.Canceled", err)
	}
	if source.received != ctx {
		t.Fatal("Generate() did not pass the caller context to the store")
	}
}
