package store

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"

	"github.com/1260124186-cc/restock-ledger-cli/internal/domain"
)

type reportFile interface {
	io.Writer
	Close() error
}

var createReportFile = func(path string) (reportFile, error) {
	return os.Create(path)
}

func WriteReport(path string, report domain.Report) (err error) {
	file, err := createReportFile(path)
	if err != nil {
		return fmt.Errorf("create report: %w", err)
	}
	defer func() {
		if closeErr := file.Close(); err == nil && closeErr != nil {
			err = fmt.Errorf("close report: %w", closeErr)
		}
	}()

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
