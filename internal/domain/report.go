package domain

import (
	"context"
	"fmt"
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
	report, _ := NewReportContext(context.Background(), requests)
	return report
}

func NewReportContext(ctx context.Context, requests []Request) (Report, error) {
	if err := ctx.Err(); err != nil {
		return Report{}, err
	}

	lines := make([]Line, 0, len(requests))
	for _, request := range requests {
		if err := ctx.Err(); err != nil {
			return Report{}, err
		}
		lines = append(lines, Line{
			SKU:         request.SKU,
			Outstanding: request.Outstanding(),
			Priority:    request.Priority,
		})
	}

	if err := sortLines(ctx, lines); err != nil {
		return Report{}, err
	}
	return Report{Lines: lines}, nil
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

func sortLines(ctx context.Context, lines []Line) error {
	if len(lines) < 2 {
		return ctx.Err()
	}

	buffer := make([]Line, len(lines))
	source := lines
	destination := buffer
	inBuffer := false

	// Check cancellation throughout merge passes so large reports stop promptly.
	for width := 1; width < len(lines); width *= 2 {
		for start := 0; start < len(lines); start += 2 * width {
			if err := ctx.Err(); err != nil {
				return err
			}
			middle := min(start+width, len(lines))
			end := min(start+2*width, len(lines))
			if err := mergeLines(ctx, source, destination, start, middle, end); err != nil {
				return err
			}
		}
		source, destination = destination, source
		inBuffer = !inBuffer
	}
	if inBuffer {
		copy(lines, source)
	}
	return ctx.Err()
}

func mergeLines(ctx context.Context, source, destination []Line, start, middle, end int) error {
	left, right, output := start, middle, start
	for left < middle && right < end {
		if err := ctx.Err(); err != nil {
			return err
		}
		if lineLess(source[right], source[left]) {
			destination[output] = source[right]
			right++
		} else {
			destination[output] = source[left]
			left++
		}
		output++
	}
	for left < middle {
		if err := ctx.Err(); err != nil {
			return err
		}
		destination[output] = source[left]
		left++
		output++
	}
	for right < end {
		if err := ctx.Err(); err != nil {
			return err
		}
		destination[output] = source[right]
		right++
		output++
	}
	return nil
}

func lineLess(left, right Line) bool {
	if left.Priority != right.Priority {
		return priorityRank(left.Priority) < priorityRank(right.Priority)
	}
	return left.SKU < right.SKU
}

func min(left, right int) int {
	if left < right {
		return left
	}
	return right
}
