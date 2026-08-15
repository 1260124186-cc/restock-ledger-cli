package store

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"

	"github.com/1260124186-cc/restock-ledger-cli/internal/domain"
)

func WriteReport(path string, report domain.Report) error {
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create report: %w", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	if err := writer.Write([]string{"sku", "outstanding", "priority"}); err != nil {
		return fmt.Errorf("write report header: %w", err)
	}
	for _, line := range report.Lines {
		if err := writer.Write([]string{line.SKU, strconv.Itoa(line.Outstanding), line.Priority}); err != nil {
			return fmt.Errorf("write report line for %s: %w", line.SKU, err)
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return fmt.Errorf("flush report: %w", err)
	}
	return nil
}
