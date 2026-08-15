package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/1260124186-cc/restock-ledger-cli/internal/service"
	"github.com/1260124186-cc/restock-ledger-cli/internal/store"
)

func main() {
	inputPath := flag.String("input", "", "path to a replenishment CSV file")
	outputPath := flag.String("output", "", "optional path for the generated report CSV")
	timeout := flag.Duration("timeout", 0, "optional processing timeout")
	flag.Parse()

	if *inputPath == "" {
		fmt.Fprintln(os.Stderr, "-input is required")
		os.Exit(2)
	}

	ctx := context.Background()
	if *timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, *timeout)
		defer cancel()
	}

	app := service.NewLedger(store.NewCSVStore())
	report, err := app.Generate(ctx, *inputPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := ctx.Err(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if *outputPath != "" {
		if err := store.WriteReport(ctx, *outputPath, report); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}

	if err := ctx.Err(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Print(report.Text())
}
