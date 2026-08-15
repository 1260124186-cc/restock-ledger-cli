package store

import (
	"bytes"
	"errors"
	"testing"

	"github.com/1260124186-cc/restock-ledger-cli/internal/domain"
)

type closeFailingReportFile struct {
	bytes.Buffer
}

func (*closeFailingReportFile) Close() error {
	return errors.New("durability sync failed")
}

func TestWriteReportReturnsCloseError(t *testing.T) {
	originalFactory := createReportFile
	t.Cleanup(func() {
		createReportFile = originalFactory
	})
	createReportFile = func(string) (reportFile, error) {
		return &closeFailingReportFile{}, nil
	}

	err := WriteReport("ignored.csv", domain.Report{Lines: []domain.Line{
		{SKU: "A-1", Outstanding: 4, Priority: "high"},
	}})
	if err == nil {
		t.Fatal("WriteReport() error = nil, want close error")
	}
}
