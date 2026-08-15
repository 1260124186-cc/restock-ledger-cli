package store

import (
	"context"
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/1260124186-cc/restock-ledger-cli/internal/domain"
)

func WriteReport(ctx context.Context, path string, report domain.Report) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	file, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".tmp-*")
	if err != nil {
		return fmt.Errorf("create report: %w", err)
	}
	tempPath := file.Name()
	closed := false
	committed := false
	defer func() {
		if !closed {
			file.Close()
		}
		if !committed {
			os.Remove(tempPath)
		}
	}()

	writer := csv.NewWriter(file)
	if err := writer.Write([]string{"sku", "outstanding", "priority"}); err != nil {
		return fmt.Errorf("write report header: %w", err)
	}
	for _, line := range report.Lines {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := writer.Write([]string{line.SKU, strconv.Itoa(line.Outstanding), line.Priority}); err != nil {
			return fmt.Errorf("write report line for %s: %w", line.SKU, err)
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return fmt.Errorf("flush report: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close report: %w", err)
	}
	closed = true
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := os.Rename(tempPath, path); err != nil {
		return fmt.Errorf("publish report: %w", err)
	}
	committed = true
	return nil
}
