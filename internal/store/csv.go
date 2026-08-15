package store

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/1260124186-cc/restock-ledger-cli/internal/domain"
)

type RequestStore interface {
	Load(context.Context, string) ([]domain.Request, error)
}

type CSVStore struct{}

func NewCSVStore() CSVStore {
	return CSVStore{}
}

func (CSVStore) Load(ctx context.Context, path string) ([]domain.Request, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open replenishment input: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.TrimLeadingSpace = true
	header, err := reader.Read()
	if ctxErr := ctx.Err(); ctxErr != nil {
		return nil, ctxErr
	}
	if err != nil {
		return nil, fmt.Errorf("read replenishment header: %w", err)
	}
	if err := validateHeader(header); err != nil {
		return nil, err
	}

	var requests []domain.Request
	for row := 2; ; row++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		record, err := reader.Read()
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read replenishment row %d: %w", row, err)
		}
		request, err := parseRequest(record)
		if err != nil {
			return nil, fmt.Errorf("invalid replenishment row %d: %w", row, err)
		}
		requests = append(requests, request)
	}
	return requests, nil
}

func validateHeader(header []string) error {
	if len(header) != 4 || header[0] != "sku" || header[1] != "requested" || header[2] != "reserved" || header[3] != "priority" {
		return fmt.Errorf("input header must be sku,requested,reserved,priority")
	}
	return nil
}

func parseRequest(record []string) (domain.Request, error) {
	if len(record) != 4 {
		return domain.Request{}, fmt.Errorf("expected 4 columns, got %d", len(record))
	}
	requested, err := strconv.Atoi(strings.TrimSpace(record[1]))
	if err != nil {
		return domain.Request{}, fmt.Errorf("requested quantity: %w", err)
	}
	reserved, err := strconv.Atoi(strings.TrimSpace(record[2]))
	if err != nil {
		return domain.Request{}, fmt.Errorf("reserved quantity: %w", err)
	}
	request := domain.Request{
		SKU:       strings.TrimSpace(record[0]),
		Requested: requested,
		Reserved:  reserved,
		Priority:  strings.TrimSpace(record[3]),
	}
	return request, request.Validate()
}
