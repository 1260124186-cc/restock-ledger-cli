package domain

import (
	"fmt"
	"strings"
)

type Request struct {
	SKU       string
	Requested int
	Reserved  int
	Priority  string
}

func (r Request) Validate() error {
	if strings.TrimSpace(r.SKU) == "" {
		return fmt.Errorf("sku is required")
	}
	if r.Requested < 0 {
		return fmt.Errorf("requested quantity for %s cannot be negative", r.SKU)
	}
	if r.Reserved < 0 {
		return fmt.Errorf("reserved quantity for %s cannot be negative", r.SKU)
	}
	switch r.Priority {
	case "low", "normal", "high":
		return nil
	default:
		return fmt.Errorf("priority for %s must be low, normal, or high", r.SKU)
	}
}

func (r Request) Outstanding() int {
	if r.Requested <= r.Reserved {
		return 0
	}
	return r.Requested - r.Reserved
}
