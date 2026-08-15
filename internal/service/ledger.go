package service

import (
	"context"
	"fmt"

	"github.com/1260124186-cc/restock-ledger-cli/internal/domain"
	"github.com/1260124186-cc/restock-ledger-cli/internal/store"
)

type Ledger struct {
	requests store.RequestStore
}

func NewLedger(requests store.RequestStore) Ledger {
	return Ledger{requests: requests}
}

func (l Ledger) Generate(ctx context.Context, inputPath string) (domain.Report, error) {
	if err := ctx.Err(); err != nil {
		return domain.Report{}, err
	}
	requests, err := l.requests.Load(ctx, inputPath)
	if err != nil {
		return domain.Report{}, fmt.Errorf("load replenishment requests: %w", err)
	}
	if len(requests) == 0 {
		return domain.Report{}, fmt.Errorf("replenishment input has no request rows")
	}
	return domain.NewReport(requests), nil
}

func (l Ledger) Export(path string, report domain.Report) error {
	if err := store.WriteReport(path, report); err != nil {
		return fmt.Errorf("export replenishment report: %w", err)
	}
	return nil
}
