package domain

import "testing"

func TestRequestOutstanding(t *testing.T) {
	request := Request{SKU: "A-1", Requested: 10, Reserved: 12, Priority: "normal"}
	if got := request.Outstanding(); got != 0 {
		t.Fatalf("Outstanding() = %d, want 0", got)
	}
}

func TestNewReportSortsPriorityThenSKU(t *testing.T) {
	report := NewReport([]Request{
		{SKU: "B-2", Requested: 5, Reserved: 1, Priority: "normal"},
		{SKU: "C-3", Requested: 4, Reserved: 0, Priority: "high"},
		{SKU: "A-1", Requested: 9, Reserved: 5, Priority: "normal"},
	})

	if got, want := report.Text(), "C-3\t4\thigh\nA-1\t4\tnormal\nB-2\t4\tnormal\n"; got != want {
		t.Fatalf("report text = %q, want %q", got, want)
	}
}

func TestNewReportWithNilPolicyUsesDefaultSeasonalRules(t *testing.T) {
	report := NewReportWithPolicy([]Request{
		{SKU: "SEASONAL-2", Requested: 6, Reserved: 2, Priority: "normal"},
		{SKU: "SEASONAL-1", Requested: 5, Reserved: 1, Priority: "low"},
		{SKU: "SEASONAL-3", Requested: 7, Reserved: 2, Priority: "high"},
	}, nil)

	const want = "" +
		"SEASONAL-1\t4\thigh\n" +
		"SEASONAL-3\t5\thigh\n" +
		"SEASONAL-2\t4\tnormal\n"
	if got := report.Text(); got != want {
		t.Fatalf("report = %q, want %q", got, want)
	}
}
