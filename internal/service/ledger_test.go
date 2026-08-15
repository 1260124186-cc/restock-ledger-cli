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

type cancellingStore struct {
	cancel context.CancelFunc
}

func (s cancellingStore) Load(context.Context, string) ([]domain.Request, error) {
	s.cancel()
	return []domain.Request{
		{SKU: "A-1", Requested: 10, Reserved: 3, Priority: "high"},
	}, nil
}

type cancelDuringBuildContext struct {
	context.Context
	cancel context.CancelFunc
	checks int
}

func (c *cancelDuringBuildContext) Err() error {
	c.checks++
	if c.checks == 3 {
		c.cancel()
	}
	return c.Context.Err()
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

func TestLedgerGenerateStopsWhenContextIsCancelledAfterLoad(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	ledger := NewLedger(cancellingStore{cancel: cancel})

	if _, err := ledger.Generate(ctx, "ignored.csv"); !errors.Is(err, context.Canceled) {
		t.Fatalf("Generate() error = %v, want context.Canceled", err)
	}
}

func TestLedgerGenerateStopsWhenContextIsCancelledDuringReportBuild(t *testing.T) {
	base, cancel := context.WithCancel(context.Background())
	ctx := &cancelDuringBuildContext{Context: base, cancel: cancel}
	ledger := NewLedger(memoryStore{requests: []domain.Request{
		{SKU: "A-1", Requested: 10, Reserved: 3, Priority: "high"},
		{SKU: "B-2", Requested: 5, Reserved: 1, Priority: "normal"},
	}})

	report, err := ledger.Generate(ctx, "ignored.csv")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Generate() error = %v, want context.Canceled", err)
	}
	if len(report.Lines) != 0 {
		t.Fatalf("Generate() report = %#v, want empty report", report)
	}
}
