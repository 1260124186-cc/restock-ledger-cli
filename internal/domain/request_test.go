package domain

import (
	"reflect"
	"testing"
)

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

func TestConsolidateDoesNotMutateLoadedRequests(t *testing.T) {
	requests := []Request{
		{SKU: "A-1", Requested: 4, Reserved: 1, Priority: "normal"},
		{SKU: "A-1", Requested: 6, Reserved: 1, Priority: "high"},
	}
	original := append([]Request(nil), requests...)

	collapsed := Consolidate(requests)
	if len(collapsed) != 1 || collapsed[0].Outstanding() != 8 || collapsed[0].Priority != "high" {
		t.Fatalf("Consolidate() = %#v", collapsed)
	}
	if !reflect.DeepEqual(requests, original) {
		t.Fatalf("Consolidate() mutated input: got %#v, want %#v", requests, original)
	}
}
