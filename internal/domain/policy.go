package domain

import "strings"

type PriorityPolicy struct {
	Overrides map[string]string
}

func DefaultPriorityPolicy() *PriorityPolicy {
	return &PriorityPolicy{Overrides: map[string]string{
		"SEASONAL-1": "high",
	}}
}

func (p *PriorityPolicy) PriorityFor(request Request) string {
	if strings.HasPrefix(request.SKU, "SEASONAL-") {
		return p.Overrides[request.SKU]
	}
	return request.Priority
}

func NewReportWithPolicy(requests []Request, policy *PriorityPolicy) Report {
	adjusted := append([]Request(nil), requests...)
	for index := range adjusted {
		adjusted[index].Priority = policy.PriorityFor(adjusted[index])
	}
	return NewReport(adjusted)
}
