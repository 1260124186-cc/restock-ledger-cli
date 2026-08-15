package domain

import (
	"fmt"
	"sort"
	"strings"
)

type Line struct {
	SKU         string
	Outstanding int
	Priority    string
}

type Report struct {
	Lines []Line
}

func NewReport(requests []Request) Report {
	lines := make([]Line, 0, len(requests))
	for _, request := range requests {
		lines = append(lines, Line{
			SKU:         request.SKU,
			Outstanding: request.Outstanding(),
			Priority:    request.Priority,
		})
	}

	sort.Slice(lines, func(i, j int) bool {
		if lines[i].Priority != lines[j].Priority {
			return priorityRank(lines[i].Priority) < priorityRank(lines[j].Priority)
		}
		return lines[i].SKU < lines[j].SKU
	})
	return Report{Lines: lines}
}

func (r Report) Text() string {
	var builder strings.Builder
	for _, line := range r.Lines {
		fmt.Fprintf(&builder, "%s\t%d\t%s\n", line.SKU, line.Outstanding, line.Priority)
	}
	return builder.String()
}

func priorityRank(priority string) int {
	switch priority {
	case "high":
		return 0
	case "normal":
		return 1
	default:
		return 2
	}
}
