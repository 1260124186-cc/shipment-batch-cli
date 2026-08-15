package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/1260124186-cc/shipment-batch-cli/internal/service"
	"github.com/1260124186-cc/shipment-batch-cli/internal/store"
)

func main() {
	inputPath := flag.String("input", "", "path to a shipment batch JSON file")
	timeout := flag.Duration("timeout", 5*time.Second, "maximum processing time")
	flag.Parse()

	if *inputPath == "" {
		fmt.Fprintln(os.Stderr, "input is required")
		os.Exit(2)
	}

	file, err := os.Open(*inputPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "open input: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	batch, err := store.DecodeBatch(file)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()
	planner := service.NewPlanner(store.NewMemoryManifestStore())
	if _, err := planner.BuildAndStore(ctx, batch); err != nil {
		fmt.Fprintf(os.Stderr, "build dispatches: %v\n", err)
		os.Exit(1)
	}
	report, err := planner.RenderReport(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "render dispatches: %v\n", err)
		os.Exit(1)
	}
	fmt.Print(report)
}
